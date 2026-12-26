package server

import (
	"fmt"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"konkilojaslocais/backend/internal/licencas"
)

const (
	rotaLicencas  = "/admin/licencas"
	licencasLoja  = rotaLojas + "/" + loja + "/licencas"
	hojeSQL       = `(now() AT TIME ZONE 'America/Sao_Paulo')::date`
	todasDaLoja   = `loja_id = '` + loja + `'`
	semLicencaSQL = `DELETE FROM licencas WHERE ` + todasDaLoja
)

// dia devolve a data no Brasil daqui a n dias.
func dia(n int) string {
	return time.Now().UTC().Add(-3*time.Hour).AddDate(0, 0, n).Format(time.DateOnly)
}

func (c *cenario) historico() (lista []licencas.Licenca) {
	c.t.Helper()
	c.listar(licencasLoja, &lista)
	return lista
}

// cenarioLicencas tem a loja com uma licença que começou há 10 dias e vai até daqui a 19.
func cenarioLicencas(t *testing.T) (c *cenario, plano string) {
	c = cenarioAdmin(t)
	c.executar(`UPDATE licencas SET inicio = ` + hojeSQL + ` - 10, fim = ` + hojeSQL + ` + 19, criado_em = now() - interval '10 days' WHERE ` + todasDaLoja)
	return c, c.planos()[0].ID
}

func contrato(plano, inicio string) string {
	return fmt.Sprintf(`{"planoId":%q,"inicio":%q}`, plano, inicio)
}

func TestSoAdminMexeNasLicencas(t *testing.T) {
	c, plano := cenarioLicencas(t)
	id := c.historico()[0].ID
	for _, r := range [][3]string{
		{"GET", rotaLicencas, ""},
		{"GET", licencasLoja, ""},
		{"POST", licencasLoja, contrato(plano, "")},
		{"PATCH", rotaLicencas + "/" + id, `{"diasTolerancia":30}`},
		{"DELETE", rotaLicencas + "/" + id, ""},
	} {
		c.pedir("", r[0], r[1], r[2], 401)
		c.pedir(dona, r[0], r[1], r[2], 403) // nem a dona, na própria loja
	}
	if h := c.historico(); len(h) != 1 || h[0].DiasTolerancia != 7 {
		t.Errorf("licenças = %+v", h)
	}
}

func TestPrimeiraLicencaPoeALojaNoAr(t *testing.T) {
	c, plano := cenarioLicencas(t)
	c.executar(semLicencaSQL)
	if c.verLoja(loja).NaVitrine || len(c.historico()) != 0 {
		t.Fatal("a loja devia começar sem licença")
	}
	c.pedir(admin, "PATCH", rotaPlanos+"/"+plano, `{"precoCentavos":9990}`, 204)
	c.pedir(admin, "POST", licencasLoja, contrato(plano, ""), 201)
	h := c.historico()[0]
	if h.Inicio != dia(0) || h.Situacao != licencas.Vigente || h.PrecoCentavos != 9990 || h.PeriodoMeses != 1 || h.DiasTolerancia != 7 || !h.PodeDesfazer {
		t.Errorf("licença = %+v", h)
	}
	if !c.verLoja(loja).NaVitrine {
		t.Error("com licença, a loja devia estar na vitrine")
	}
	if n := c.contar(`SELECT count(*) FROM auditoria WHERE acao = 'licenca.contratou' AND ` + todasDaLoja); n != 1 {
		t.Errorf("%d registros na auditoria", n)
	}
}

func TestInicioDaPrimeiraLicenca(t *testing.T) {
	c, plano := cenarioLicencas(t)
	c.executar(semLicencaSQL)
	for _, inicio := range []string{dia(-1), dia(400), "31/12/2026", "2026-02-30"} {
		c.pedir(admin, "POST", licencasLoja, contrato(plano, inicio), 422)
	}
	c.pedir(admin, "POST", licencasLoja, contrato("nao-existe", ""), 422)
	c.pedir(admin, "POST", rotaLojas+"/nao-existe/licencas", contrato(plano, ""), 404)
	c.pedir(admin, "GET", rotaLojas+"/nao-existe/licencas", "", 404)

	c.pedir(admin, "POST", licencasLoja, contrato(plano, dia(5)), 201)
	if h := c.historico()[0]; h.Inicio != dia(5) || h.Situacao != licencas.Futura {
		t.Errorf("licença = %+v", h)
	}
	if c.verLoja(loja).NaVitrine {
		t.Error("a loja foi ao ar antes do início")
	}
}

// Um mês a partir de 31 de janeiro termina antes do fim de fevereiro, sem invadir março.
func TestFimEmMesCurto(t *testing.T) {
	c, plano := cenarioLicencas(t)
	c.executar(semLicencaSQL)
	ano := time.Now().UTC().Add(-3 * time.Hour).Year()
	if dia(0) > fmt.Sprintf("%d-01-31", ano) {
		ano++
	}
	c.pedir(admin, "POST", licencasLoja, contrato(plano, fmt.Sprintf("%d-01-31", ano)), 201)
	quer := time.Date(ano, 3, 1, 0, 0, 0, 0, time.UTC).AddDate(0, 0, -2).Format(time.DateOnly)
	if h := c.historico()[0]; h.Fim != quer {
		t.Errorf("fim = %s, esperado %s", h.Fim, quer)
	}
}

func TestRenovar(t *testing.T) {
	c, plano := cenarioLicencas(t)
	c.pedir(admin, "PATCH", rotaPlanos+"/"+plano, `{"precoCentavos":19990,"periodoMeses":12}`, 204)
	c.pedir(admin, "POST", licencasLoja, contrato(plano, dia(3)), 422) // a data não se escolhe
	c.pedir(admin, "POST", licencasLoja, contrato(plano, ""), 201)
	c.pedir(admin, "POST", licencasLoja, contrato(plano, ""), 422) // já renovada

	h := c.historico()
	if len(h) != 2 {
		t.Fatalf("%d licenças", len(h))
	}
	if n := h[0]; n.Inicio != dia(20) || n.Situacao != licencas.Futura || n.PrecoCentavos != 19990 || n.PeriodoMeses != 12 {
		t.Errorf("nova = %+v", n)
	}
	// A atual mantém o preço contratado até o fim.
	if a := h[1]; a.Situacao != licencas.Vigente || a.PrecoCentavos != 0 || a.PeriodoMeses != 1 || a.Ultima || a.PodeDesfazer {
		t.Errorf("atual = %+v", a)
	}
	if n := c.contar(`SELECT count(*) FROM auditoria WHERE acao = 'licenca.renovou'`); n != 1 {
		t.Errorf("%d renovações na auditoria", n)
	}
}

func TestRenovarNaToleranciaEDepois(t *testing.T) {
	c, plano := cenarioLicencas(t)
	vencer := func(dias int) {
		c.executar(fmt.Sprintf(`UPDATE licencas SET inicio = %s - 40, fim = %s - %d WHERE %s`, hojeSQL, hojeSQL, dias, todasDaLoja))
	}
	vencer(7) // último dia da tolerância
	if h := c.historico()[0]; h.Situacao != licencas.Tolerancia || !c.verLoja(loja).NaVitrine {
		t.Errorf("no último dia da tolerância: %+v", h)
	}
	c.pedir(admin, "POST", licencasLoja, contrato(plano, ""), 201)
	h := c.historico()
	if h[0].Inicio != dia(-6) || h[0].Situacao != licencas.Vigente || h[1].Situacao != licencas.Encerrada {
		t.Errorf("na tolerância = %+v", h)
	}
	c.pedir(admin, "DELETE", rotaLicencas+"/"+h[0].ID, "", 204)

	vencer(8)
	if h := c.historico()[0]; h.Situacao != licencas.Encerrada || c.verLoja(loja).NaVitrine {
		t.Errorf("depois da tolerância: %+v", h)
	}
	c.pedir(admin, "POST", licencasLoja, contrato(plano, ""), 201)
	if h := c.historico()[0]; h.Inicio != dia(0) {
		t.Errorf("começou em %s, esperado hoje", h.Inicio)
	}
}

func TestPlanoDesativadoSoRenovaQuemTem(t *testing.T) {
	c, plano := cenarioLicencas(t)
	outro := c.pedir(admin, "POST", rotaPlanos, planoBom, 201)["id"].(string)
	c.pedir(admin, "PATCH", rotaPlanos+"/"+outro, `{"ativo":false}`, 204)
	c.pedir(admin, "PATCH", rotaPlanos+"/"+plano, `{"ativo":false}`, 204)
	c.pedir(admin, "POST", licencasLoja, contrato(outro, ""), 422)
	c.pedir(admin, "POST", licencasLoja, contrato(plano, ""), 201)
	c.executar(semLicencaSQL)
	c.pedir(admin, "POST", licencasLoja, contrato(plano, ""), 422)
}

func TestMudarLicenca(t *testing.T) {
	c, plano := cenarioLicencas(t)
	id := c.historico()[0].ID
	rota := rotaLicencas + "/" + id
	c.pedir(admin, "PATCH", rota, `{"diasTolerancia":0}`, 204)
	c.pedir(admin, "PATCH", rota, `{"diasTolerancia":0}`, 204) // nada mudou
	c.pedir(admin, "PATCH", rota, fmt.Sprintf(`{"fim":%q}`, dia(-1)), 204)
	if c.verLoja(loja).NaVitrine {
		t.Error("encerrada e sem tolerância, a loja devia sair da vitrine")
	}
	for _, corpo := range []string{
		`{"diasTolerancia":-1}`, `{"diasTolerancia":31}`, `{"fim":""}`,
		fmt.Sprintf(`{"fim":%q}`, dia(-11)), fmt.Sprintf(`{"fim":%q}`, dia(2000)),
	} {
		c.pedir(admin, "PATCH", rota, corpo, 422)
	}
	c.pedir(admin, "PATCH", rotaLicencas+"/nao-existe", `{"diasTolerancia":1}`, 404)
	if n := c.contar(`SELECT count(*) FROM auditoria WHERE acao = 'licenca.mudou' AND ` + todasDaLoja); n != 2 {
		t.Errorf("%d mudanças na auditoria, esperado 2", n)
	}
	c.pedir(admin, "POST", licencasLoja, contrato(plano, ""), 201)
	c.pedir(admin, "PATCH", rota, `{"diasTolerancia":5}`, 422) // já não é a última
}

func TestDesfazerLicenca(t *testing.T) {
	c, plano := cenarioLicencas(t)
	antiga := rotaLicencas + "/" + c.historico()[0].ID
	c.pedir(admin, "DELETE", antiga, "", 422) // começou há 10 dias
	nova := c.pedir(admin, "POST", licencasLoja, contrato(plano, ""), 201)["id"].(string)
	c.pedir(admin, "DELETE", antiga, "", 422) // nem é a última
	c.pedir(admin, "DELETE", rotaLicencas+"/"+nova, "", 204)
	c.pedir(admin, "DELETE", rotaLicencas+"/"+nova, "", 404)
	if h := c.historico(); len(h) != 1 || !h[0].Ultima {
		t.Errorf("licenças = %+v", h)
	}
	if n := c.contar(`SELECT count(*) FROM auditoria WHERE acao = 'licenca.desfez' AND dados->'de'->>'plano' = 'P'`); n != 1 {
		t.Error("a auditoria não guardou a licença desfeita")
	}
}

func TestDoisCliquesRenovamUmaVez(t *testing.T) {
	c, plano := cenarioLicencas(t)
	var g sync.WaitGroup
	for range 5 {
		g.Go(func() {
			req := httptest.NewRequest("POST", licencasLoja, strings.NewReader(contrato(plano, "")))
			req.Header.Set("Authorization", "Bearer "+admin)
			c.api.ServeHTTP(httptest.NewRecorder(), req)
		})
	}
	g.Wait()
	if h := c.historico(); len(h) != 2 {
		t.Errorf("%d licenças, esperado 2", len(h))
	}
}

func TestListaDeLicencas(t *testing.T) {
	c, plano := cenarioLicencas(t)
	c.executar(`UPDATE licencas SET fim = ` + hojeSQL + ` + 25 WHERE loja_id = '` + outra + `'`)
	c.pedir(admin, "POST", rotaLojas, lojaNova(naEmpresaA, "Sem licença"), 201)
	ordem := func() (nomes string) {
		t.Helper()
		var lista []licencas.DaLoja
		c.listar(rotaLicencas, &lista)
		for _, l := range lista {
			nomes += l.Loja + ";"
			if l.Loja == "Sem licença" && (l.Atual != nil || l.Proxima != nil) {
				t.Errorf("loja sem licença = %+v", l)
			}
		}
		return nomes
	}
	antes := ordem()
	c.pedir(admin, "POST", licencasLoja, contrato(plano, ""), 201)
	depois := ordem()
	// Vence antes quem não foi renovada.
	if !strings.HasPrefix(antes, "Sem licença;") || !strings.HasPrefix(depois, "Sem licença;") || antes == depois {
		t.Errorf("antes = %s depois = %s", antes, depois)
	}
}
