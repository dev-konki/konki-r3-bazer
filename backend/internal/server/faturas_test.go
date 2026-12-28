package server

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"sync"
	"testing"

	"konkilojaslocais/backend/internal/avisos"
	"konkilojaslocais/backend/internal/faturas"
	"konkilojaslocais/backend/internal/licencas"
)

const (
	rotaFaturas  = "/admin/faturas"
	faturasLoja  = "/lojas/" + loja + "/faturas"
	rotaCobranca = rotaConfig + "/cobranca"
)

func (c *cenario) gerar(quer int) {
	c.t.Helper()
	if n, err := c.servidor.Faturas.Gerar(context.Background()); n != quer || err != nil {
		c.t.Errorf("Gerar = %d, %v, esperado %d", n, err, quer)
	}
}

func (c *cenario) faturas(filtro string) (p faturas.Pagina) {
	c.t.Helper()
	rec := c.tentar(admin, "GET", rotaFaturas+filtro, "")
	if err := json.Unmarshal(rec.Body.Bytes(), &p); rec.Code != 200 || err != nil || p.Itens == nil {
		c.t.Fatalf("faturas%s = %d, %v: %s", filtro, rec.Code, err, rec.Body)
	}
	return p
}

// cenarioFaturas tem a loja com um plano mensal de R$ 99,90 que termina em 15 dias. A outra está longe do fim.
func cenarioFaturas(t *testing.T) (c *cenario, plano string) {
	c, plano = cenarioLicencas(t)
	c.executar(`UPDATE planos SET preco_centavos = 9990; UPDATE licencas SET preco_centavos = 5000;
		UPDATE licencas SET fim = ` + hojeSQL + ` + 200 WHERE loja_id = '` + outra + `'`)
	c.venceEm(15)
	return c, plano
}

func pedido(loja, plano, vencimento string) string {
	return fmt.Sprintf(`{"lojaId":%q,"planoId":%q,"vencimento":%q}`, loja, plano, vencimento)
}

func pagamento(data string) string {
	return fmt.Sprintf(`{"data":%q,"forma":"pix","observacao":"  nota interna "}`, data)
}

func (c *cenario) pagar(id string, quer int) {
	c.t.Helper()
	c.pedir(admin, "POST", rotaFaturas+"/"+id+"/pagamento", pagamento(dia(0)), quer)
}

func (c *cenario) cancelar(id string, quer int) {
	c.t.Helper()
	c.pedir(admin, "POST", rotaFaturas+"/"+id+"/cancelamento", "", quer)
}

func TestQuemMexeNasFaturas(t *testing.T) {
	c := cenarioModeracao(t)
	plano := c.planos()[0].ID
	c.executar(`UPDATE planos SET preco_centavos = 9990`)
	c.venceEm(15)
	c.gerar(1)
	id := c.faturas("").Itens[0].ID
	for _, r := range [][3]string{
		{"GET", rotaFaturas, ""},
		{"POST", rotaFaturas, pedido(outra, plano, dia(5))},
		{"PATCH", rotaFaturas + "/" + id, `{"vencimento":"` + dia(30) + `"}`},
		{"POST", rotaFaturas + "/" + id + "/pagamento", pagamento(dia(0))},
		{"POST", rotaFaturas + "/" + id + "/cancelamento", ""},
		{"GET", rotaCobranca, ""},
		{"PUT", rotaCobranca, `{"diasFatura":1,"comoPagar":""}`},
	} {
		c.pedir("", r[0], r[1], r[2], 401)
		c.pedir(dona, r[0], r[1], r[2], 403) // nem a dona, na própria fatura
		c.pedir(noa, r[0], r[1], r[2], 403)  // quem só modera
	}
	if p := c.faturas(""); p.Total != 1 || p.Itens[0].Situacao != faturas.Aberta || p.Itens[0].Vencimento != dia(15) {
		t.Errorf("faturas = %+v", p)
	}
}

func TestQuemVeAsFaturasDaLoja(t *testing.T) {
	c, _ := cenarioFaturas(t)
	c.gerar(1)
	c.pagar(c.faturas("").Itens[0].ID, 204)
	c.pedir(admin, "PUT", rotaCobranca, `{"diasFatura":10,"comoPagar":"Pix: abc"}`, 204)
	c.pedir("", "GET", faturasLoja, "", 401)
	c.pedir(outroDon, "GET", faturasLoja, "", 404)
	c.pedir(editor, "GET", faturasLoja, "", 403)
	r := c.pedir(dona, "GET", faturasLoja, "", 200)
	lista := r["faturas"].([]any)
	if len(lista) != 1 || r["comoPagar"] != "Pix: abc" {
		t.Fatalf("= %v", r)
	}
	f := lista[0].(map[string]any)
	if f["valorCentavos"] != 9990.0 || f["situacao"] != "paga" || f["pagoEm"] != dia(0) || f["licencaInicio"] != dia(16) {
		t.Errorf("fatura = %v", f)
	}
	for _, x := range []string{"observacao", "licencaId", "podeDesfazer"} {
		if _, tem := f[x]; tem {
			t.Errorf("a loja vê %s", x)
		}
	}
	// Quem edita os dados da loja também vê. E a outra loja, só as dela.
	c.pedir(dona, "PATCH", equipe+"/"+editor, `{"permissoes":["loja.editar"]}`, 200)
	c.pedir(editor, "GET", faturasLoja, "", 200)
	if r := c.pedir(outroDon, "GET", "/lojas/"+outra+"/faturas", "", 200); len(r["faturas"].([]any)) != 0 {
		t.Errorf("a outra loja vê %v", r)
	}
	// Como pagar não é público.
	if s := c.tentar("", "GET", rotaPlataforma, "").Body.String(); strings.Contains(s, "Pix") {
		t.Errorf("no site: %s", s)
	}
}

func TestGerarFaturas(t *testing.T) {
	c, _ := cenarioFaturas(t)
	c.venceEm(16)
	c.gerar(0)
	c.venceEm(15)
	c.gerar(1)
	c.gerar(0)
	p := c.faturas("")
	if f := p.Itens[0]; p.Total != 1 || f.LojaID != loja || f.ValorCentavos != 9990 || f.PeriodoMeses != 1 || f.Vencimento != dia(15) || f.DiasParaVencer != 15 || f.Numero != 1 {
		t.Errorf("fatura = %+v", p)
	}
	// Sai em nome do sistema.
	if n := c.contar(`SELECT count(*) FROM auditoria WHERE acao = 'fatura.emitiu' AND usuario_id IS NULL AND loja_id = '` + loja + `'`); n != 1 {
		t.Errorf("%d na auditoria", n)
	}
	if r := resumoDa(c.auditoria("assunto", "licencas")); r != "fatura.emitiu nº 1" {
		t.Errorf("auditoria = %q", r)
	}

	// Cancelada, não volta sozinha. Com outro fim, a cobrança recomeça.
	c.cancelar(p.Itens[0].ID, 204)
	c.gerar(0)
	c.venceEm(10)
	c.gerar(1)
}

func TestQuemNaoRecebeFatura(t *testing.T) {
	c, plano := cenarioFaturas(t)
	for nome, x := range map[string][2]string{
		"plano gratuito":       {`UPDATE planos SET preco_centavos = 0`, `UPDATE planos SET preco_centavos = 9990`},
		"loja desativada":      {`UPDATE lojas SET ativa = false`, `UPDATE lojas SET ativa = true`},
		"depois da tolerância": {`UPDATE licencas SET fim = ` + hojeSQL + ` - 8 WHERE ` + todasDaLoja, `UPDATE licencas SET fim = ` + hojeSQL + ` + 15 WHERE ` + todasDaLoja},
		"prazo menor":          {`UPDATE configuracoes SET dias_fatura = 14`, `UPDATE configuracoes SET dias_fatura = 15`},
	} {
		c.executar(x[0])
		if n, err := c.servidor.Faturas.Gerar(t.Context()); n != 0 || err != nil {
			t.Errorf("%s: %d, %v", nome, n, err)
		}
		c.executar(x[1])
	}
	c.pedir(admin, "POST", licencasLoja, contrato(plano, ""), 201)
	c.gerar(0) // já renovada
}

// Na tolerância, a fatura não nasce atrasada. Um plano desativado continua valendo para quem o tem.
func TestFaturaNaToleranciaDePlanoDesativado(t *testing.T) {
	c, _ := cenarioFaturas(t)
	c.venceEm(-3)
	c.executar(`UPDATE planos SET ativo = false`)
	c.gerar(1)
	f := c.faturas("").Itens[0]
	if f.Vencimento != dia(0) || f.Situacao != faturas.Aberta {
		t.Errorf("fatura = %+v", f)
	}
	c.pagar(f.ID, 204)
	if h := c.historico(); len(h) != 2 || h[0].Inicio != dia(-2) {
		t.Errorf("licenças = %+v", h)
	}
}

func TestGerarAoMesmoTempo(t *testing.T) {
	c, _ := cenarioFaturas(t)
	var wg sync.WaitGroup
	for range 5 {
		wg.Go(func() {
			if _, err := c.servidor.Faturas.Gerar(context.Background()); err != nil {
				t.Error(err)
			}
		})
	}
	wg.Wait()
	if n := c.faturas("").Total; n != 1 {
		t.Errorf("%d faturas", n)
	}
}

func TestPagarRenovaALicenca(t *testing.T) {
	c, _ := cenarioFaturas(t)
	c.gerar(1)
	id := c.faturas("").Itens[0].ID
	rota := rotaFaturas + "/" + id + "/pagamento"
	for _, corpo := range []string{
		pagamento(dia(1)), pagamento(dia(-366)), pagamento(""), pagamento("ontem"),
		strings.Replace(pagamento(dia(0)), "pix", "cheque", 1),
		strings.Replace(pagamento(dia(0)), "nota", strings.Repeat("a", 301), 1),
	} {
		c.pedir(admin, "POST", rota, corpo, 422)
	}
	c.pedir(admin, "POST", rotaFaturas+"/nao-existe/pagamento", pagamento(dia(0)), 404)
	if len(c.historico()) != 1 {
		t.Fatal("contratou sem pagamento")
	}
	// Vale o que foi cobrado, mesmo com o plano já mudado e desativado.
	c.executar(`UPDATE planos SET preco_centavos = 20000, periodo_meses = 12, ativo = false`)
	c.pedir(admin, "POST", rota, pagamento(dia(-1)), 204)
	h := c.historico()
	if len(h) != 2 || h[0].Inicio != dia(16) || h[0].PrecoCentavos != 9990 || h[0].PeriodoMeses != 1 || h[0].Situacao != licencas.Futura {
		t.Fatalf("licenças = %+v", h)
	}
	f := c.faturas("").Itens[0]
	if f.Situacao != faturas.Paga || *f.PagoEm != dia(-1) || *f.Forma != "pix" || f.Observacao != "nota interna" || *f.LicencaID != h[0].ID || !f.PodeDesfazer {
		t.Errorf("fatura = %+v", f)
	}
	if n := c.contar(`SELECT count(*) FROM auditoria WHERE dados::text LIKE '%nota interna%'`); n != 0 {
		t.Error("a observação foi para o histórico, que a empresa recebe na cópia")
	}
	// Paga, não muda mais.
	c.pagar(id, 422)
	c.cancelar(id, 422)
	c.pedir(admin, "PATCH", rotaFaturas+"/"+id, `{"vencimento":"`+dia(20)+`"}`, 422)
	c.gerar(0)
}

func TestPagarDepoisDaTolerancia(t *testing.T) {
	c, _ := cenarioFaturas(t)
	c.gerar(1)
	c.executar(`UPDATE licencas SET inicio = ` + hojeSQL + ` - 60, fim = ` + hojeSQL + ` - 20 WHERE ` + todasDaLoja)
	c.pagar(c.faturas("").Itens[0].ID, 204)
	if h := c.historico(); h[0].Inicio != dia(0) || !c.verLoja(loja).NaVitrine {
		t.Errorf("licenças = %+v", h)
	}
}

func TestDoisCliquesPagamUmaVez(t *testing.T) {
	c, _ := cenarioFaturas(t)
	c.gerar(1)
	id := c.faturas("").Itens[0].ID
	var wg sync.WaitGroup
	for range 5 {
		wg.Go(func() { c.tentar(admin, "POST", rotaFaturas+"/"+id+"/pagamento", pagamento(dia(0))) })
	}
	wg.Wait()
	if h := c.historico(); len(h) != 2 {
		t.Errorf("%d licenças", len(h))
	}
}

func TestDesfazerOPagamento(t *testing.T) {
	c, plano := cenarioFaturas(t)
	c.executar(semLicencaSQL)
	c.pedir(admin, "POST", rotaFaturas, pedido(loja, plano, dia(5)), 201)
	id := c.faturas("").Itens[0].ID
	c.pagar(id, 204)
	licenca := c.historico()[0].ID

	// Outra aberta impediria a primeira de voltar.
	c.pedir(admin, "POST", rotaFaturas, pedido(loja, plano, dia(5)), 201)
	c.pedir(admin, "DELETE", rotaLicencas+"/"+licenca, "", 422)
	if len(c.historico()) != 1 || c.faturas("?situacao=pagas").Total != 1 {
		t.Error("a recusa mudou alguma coisa")
	}
	c.cancelar(c.faturas("?situacao=abertas").Itens[0].ID, 204)

	c.pedir(admin, "DELETE", rotaLicencas+"/"+licenca, "", 204)
	f := c.faturas("?situacao=abertas").Itens[0]
	if f.ID != id || f.PagoEm != nil || f.Forma != nil || f.LicencaID != nil || f.Observacao != "" || len(c.historico()) != 0 {
		t.Errorf("fatura = %+v", f)
	}
	if n := c.contar(`SELECT count(*) FROM auditoria WHERE acao = 'fatura.reabriu' AND alvo_id = '` + id + `'`); n != 1 {
		t.Error("a auditoria não guardou")
	}
	c.pagar(id, 204)
}

func TestEmitirFatura(t *testing.T) {
	c, plano := cenarioFaturas(t)
	gratis := c.pedir(admin, "POST", rotaPlanos, strings.Replace(strings.Replace(planoBom, "Vitrine", "Grátis", 1), "9990", "0", 1), 201)["id"].(string)
	desativado := c.pedir(admin, "POST", rotaPlanos, planoBom, 201)["id"].(string)
	c.pedir(admin, "PATCH", rotaPlanos+"/"+desativado, `{"ativo":false}`, 204)
	for nome, corpo := range map[string]string{
		"plano inexistente": pedido(loja, "nao-existe", dia(5)),
		"plano gratuito":    pedido(loja, gratis, dia(5)),
		"plano desativado":  pedido(loja, desativado, dia(5)),
		"vencimento antes":  pedido(loja, plano, dia(-1)),
		"vencimento longe":  pedido(loja, plano, dia(91)),
		"sem vencimento":    pedido(loja, plano, ""),
	} {
		if rec := c.tentar(admin, "POST", rotaFaturas, corpo); rec.Code != 422 {
			t.Errorf("%s = %d: %s", nome, rec.Code, rec.Body)
		}
	}
	c.pedir(admin, "POST", rotaFaturas, pedido("nao-existe", plano, dia(5)), 404)

	// Em outro plano: a do sistema não sai por cima.
	c.pedir(admin, "PATCH", rotaPlanos+"/"+desativado, `{"ativo":true,"precoCentavos":19990}`, 204)
	id := c.pedir(admin, "POST", rotaFaturas, pedido(loja, desativado, dia(5)), 201)["id"].(string)
	c.pedir(admin, "POST", rotaFaturas, pedido(loja, plano, dia(5)), 422)
	c.pedir(admin, "POST", licencasLoja, contrato(plano, ""), 422) // renovar por fora deixaria a fatura solta
	c.gerar(0)
	c.pagar(id, 204)
	if h := c.historico(); h[0].Plano != "Vitrine" || h[0].PrecoCentavos != 19990 || h[0].Inicio != dia(16) {
		t.Errorf("licença = %+v", h[0])
	}
	c.pedir(admin, "POST", rotaFaturas, pedido(loja, plano, dia(5)), 422) // já tem a próxima
}

func TestVencimentoDaFatura(t *testing.T) {
	c, _ := cenarioFaturas(t)
	c.gerar(1)
	id := c.faturas("").Itens[0].ID
	licenca := c.historico()[0].ID
	vence := func(quando string, quer string) {
		t.Helper()
		if v := c.faturas("").Itens[0].Vencimento; v != quer {
			t.Errorf("%s: vence em %s, esperado %s", quando, v, quer)
		}
	}
	// Acompanha o fim da licença.
	c.pedir(admin, "PATCH", rotaLicencas+"/"+licenca, `{"fim":"`+dia(25)+`"}`, 204)
	vence("licença estendida", dia(25))
	c.pedir(admin, "PATCH", rotaLicencas+"/"+licenca, `{"fim":"`+dia(-1)+`"}`, 204)
	vence("licença encerrada", dia(0))

	rota := rotaFaturas + "/" + id
	c.pedir(admin, "PATCH", rota, `{"vencimento":"`+dia(-1)+`"}`, 422)
	c.pedir(admin, "PATCH", rota, `{"vencimento":"31/12/2026"}`, 422)
	c.pedir(admin, "PATCH", rotaFaturas+"/nao-existe", `{"vencimento":"`+dia(3)+`"}`, 404)
	c.pedir(admin, "PATCH", rota, `{"vencimento":"`+dia(3)+`"}`, 204)
	c.pedir(admin, "PATCH", rota, `{"vencimento":"`+dia(3)+`"}`, 204) // nada mudou
	vence("à mão", dia(3))
	if n := c.contar(`SELECT count(*) FROM auditoria WHERE acao = 'fatura.mudou'`); n != 1 {
		t.Errorf("%d na auditoria", n)
	}
	// O que foi combinado à mão não muda com a licença.
	c.pedir(admin, "PATCH", rotaLicencas+"/"+licenca, `{"fim":"`+dia(10)+`"}`, 204)
	vence("combinada à mão", dia(3))
}

func TestFiltrosEResumoDasFaturas(t *testing.T) {
	c, plano := cenarioFaturas(t)
	c.executar(`INSERT INTO faturas (loja_id, plano_id, valor_centavos, periodo_meses, vencimento, situacao, pago_em, forma) VALUES
		('` + loja + `', '` + plano + `', 100, 1, '2026-01-10', 'paga', date_trunc('month', ` + hojeSQL + `::timestamp)::date, 'pix'),
		('` + loja + `', '` + plano + `', 1000, 1, '2026-01-10', 'paga', date_trunc('month', ` + hojeSQL + `::timestamp)::date - 1, 'boleto'),
		('` + loja + `', '` + plano + `', 10, 1, '2026-01-10', 'cancelada', NULL, NULL),
		('` + loja + `', '` + plano + `', 20000, 1, ` + hojeSQL + `, 'aberta', NULL, NULL),
		('` + outra + `', '` + plano + `', 3000, 1, ` + hojeSQL + ` - 1, 'aberta', NULL, NULL)`)
	for filtro, quer := range map[string]string{
		"": "[5 4 3 2 1]", "?situacao=abertas": "[5 4]", "?situacao=atrasadas": "[5]", "?situacao=pagas": "[2 1]", "?situacao=canceladas": "[3]",
		"?loja=" + loja: "[4 3 2 1]", "?situacao=abertas&loja=" + loja: "[4]", "?pagina=2": "[]",
	} {
		numeros := []int64{}
		p := c.faturas(filtro)
		for _, f := range p.Itens {
			numeros = append(numeros, f.Numero)
		}
		if s := fmt.Sprint(numeros); s != quer {
			t.Errorf("%q = %s, esperado %s", filtro, s, quer)
		}
		if r := (faturas.Resumo{AVencer: faturas.Soma{Quantas: 1, Centavos: 20000}, Atrasadas: faturas.Soma{Quantas: 1, Centavos: 3000}, Recebidas: faturas.Soma{Quantas: 1, Centavos: 100}}); p.Resumo != r {
			t.Errorf("resumo = %+v", p.Resumo)
		}
	}
	if f := c.faturas("?situacao=atrasadas").Itens[0]; f.Situacao != faturas.Atrasada || f.DiasParaVencer != -1 {
		t.Errorf("atrasada = %+v", f)
	}
	c.pedir(admin, "GET", rotaFaturas+"?situacao=x", "", 422)
	c.pedir(admin, "GET", rotaFaturas+"?loja=x", "", 422)
}

func TestAvisoDaFatura(t *testing.T) {
	c := cenarioAvisos(t)
	c.executar(`UPDATE planos SET preco_centavos = 123450; UPDATE licencas SET preco_centavos = 100`)
	texto := func() string {
		t.Helper()
		var lista []avisos.Aviso
		c.listarComo(dona, rotaAvisos, &lista)
		if len(lista) != 1 {
			t.Fatalf("avisos = %+v", lista)
		}
		return lista[0].Tipo + ": " + lista[0].Titulo + ". " + lista[0].Texto
	}
	conferir := func(quando string, trechos ...string) {
		t.Helper()
		s := texto()
		for _, x := range trechos {
			if !strings.Contains(s, x) {
				t.Errorf("%s = %q, sem %q", quando, s, x)
			}
		}
	}
	c.venceEm(30)
	conferir("antes da fatura", "licenca:", "A fatura da renovação sai antes disso")
	c.venceEm(15)
	c.gerar(1)
	x := &caixa{}
	conferir("emitida", "fatura: A fatura de R$ 1.234,50 vence em 15 dias")
	c.conferir("quem publica", c.avisos(gerente)) // só o dono
	c.conferir("emitida, por e-mail", c.enviarAvisos(x), "dona@x.com")
	if m := x.recebidos[0]; !strings.Contains(m.Texto, "https://site/painel/loja/faturas\n") || strings.Contains(m.Texto, "licença") {
		t.Errorf("e-mail = %s", m.Texto)
	}
	c.passarUmDia()
	c.conferir("no dia seguinte", c.enviarAvisos(x))

	vence := func(dias int) {
		t.Helper()
		c.venceEm(dias)
		c.executar(fmt.Sprintf(`UPDATE faturas SET vencimento = %s + (%d)`, hojeSQL, dias))
	}
	for _, p := range []struct {
		dias   int
		titulo string
		texto  string
	}{{7, "vence em 7 dias", ""}, {0, "vence hoje", "no ar até"}, {-1, "está atrasada", "no ar até"}} {
		vence(p.dias)
		conferir(p.titulo, p.titulo, p.texto)
		c.conferir(p.titulo, c.enviarAvisos(x), "dona@x.com")
		c.passarUmDia()
	}
	vence(-8)
	conferir("fora do ar", "está atrasada", "depois do pagamento")
	c.pagar(c.faturas("").Itens[0].ID, 204)
	c.conferir("paga", c.avisos(dona))
}
