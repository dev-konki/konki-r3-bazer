package server

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"testing"

	"konkilojaslocais/backend/internal/produtos"
)

const rotaRevisao = "/lojas/" + loja + "/vitrine/revisao"

// cenarioPlanoMenor tem A, B, C e D publicados, nesta ordem, e uma licença com 2 vagas que começa em 20 dias.
func cenarioPlanoMenor(t *testing.T) (c *cenario, licenca string, p []string) {
	c = cenarioTags(t)
	c.executar(`UPDATE planos SET limite_produtos = 4;
		UPDATE licencas SET inicio = ` + hojeSQL + ` - 10, fim = ` + hojeSQL + ` + 19, criado_em = now() - interval '10 days' WHERE ` + todasDaLoja)
	for i, nome := range []string{"A", "B", "C", "D"} {
		p = append(p, c.comFoto(nome))
		c.publicar(p[i])
		c.executar(fmt.Sprintf(`UPDATE produtos SET publicado_em = now() - interval '%d hours' WHERE id = '%s'`, 10-i, p[i]))
	}
	c.ajustar(0) // a licença atual, já com tudo dentro do limite
	menor := c.pedir(admin, "POST", "/admin/planos", `{"nome":"Menor","limiteProdutos":2,"limiteUsuarios":4,"precoCentavos":100,"periodoMeses":1}`, 201)["id"].(string)
	c.pedir(admin, "POST", licencasLoja, contrato(menor, ""), 201)
	return c, c.pedir(dona, "GET", rotaRevisao, "", 200)["licencaId"].(string), p
}

func (c *cenario) ajustar(quer int) {
	c.t.Helper()
	if n, err := produtos.Novos(c.db).AjustarAoPlano(context.Background()); err != nil || n != quer {
		c.t.Errorf("AjustarAoPlano = %d, %v; esperado %d", n, err, quer)
	}
}

// comecar faz a próxima licença começar hoje.
func (c *cenario) comecar(licenca string) {
	c.t.Helper()
	c.executar(`UPDATE licencas SET fim = ` + hojeSQL + ` - 1 WHERE ` + todasDaLoja + ` AND id <> '` + licenca + `';
		UPDATE licencas SET inicio = ` + hojeSQL + ` WHERE id = '` + licenca + `'`)
}

func (c *cenario) naVitrine() []string { return c.nomesDosProdutos("?situacao=publicados") }

func (c *cenario) ficam() (r []string) {
	c.t.Helper()
	for _, x := range c.pedir(dona, "GET", rotaRevisao, "", 200)["produtos"].([]any) {
		if p := x.(map[string]any); p["fica"] == true {
			r = append(r, p["nome"].(string))
		}
	}
	return r
}

func escolha(licenca string, x ...string) string {
	return fmt.Sprintf(`{"licencaId":%q,"ids":["%s"]}`, licenca, strings.Join(x, `","`))
}

func TestQuemEscolheOsQueFicam(t *testing.T) {
	c, licenca, p := cenarioPlanoMenor(t)
	for _, r := range [][2]string{{"GET", ""}, {"PUT", escolha(licenca, p[0])}} {
		c.pedir("", r[0], rotaRevisao, r[1], 401)
		c.pedir(editor, r[0], rotaRevisao, r[1], 403)
		c.pedir(outroDon, r[0], rotaRevisao, r[1], 404)
	}
	c.pedir(outroDon, "PUT", strings.Replace(rotaRevisao, loja, outra, 1), escolha(licenca, p[0]), 422)
	for _, corpo := range []string{
		`{"ids":[]}`, escolha(licenca), escolha("outra", p[0]), escolha(licenca, p[0], p[1], p[2]), escolha(licenca, "nao-existe"),
	} {
		c.pedir(dona, "PUT", rotaRevisao, corpo, 422)
	}
	if r := c.pedir(dona, "GET", rotaRevisao, "", 200); r["escolheu"] != false || r["necessaria"] != true || r["limite"] != 2.0 || r["plano"] != "Menor" || r["inicio"] != dia(20) {
		t.Errorf("revisão = %v", r)
	}
}

func TestSemEscolhaFicamOsMaisRecentes(t *testing.T) {
	c, licenca, _ := cenarioPlanoMenor(t)
	if f := c.ficam(); !slices.Equal(f, []string{"D", "C"}) {
		t.Errorf("ficam = %v", f)
	}
	c.ajustar(0) // ainda não começou
	c.comecar(licenca)
	c.ajustar(2)
	c.ajustar(0)
	if n := c.naVitrine(); !slices.Equal(n, []string{"D", "C"}) {
		t.Errorf("na vitrine = %v", n)
	}
	// Voltam a rascunho, sem perder nada.
	if n := c.nomesDosProdutos("?situacao=rascunhos"); !slices.Equal(n, []string{"B", "A"}) {
		t.Errorf("rascunhos = %v", n)
	}
	if n := c.contar(`SELECT count(*) FROM auditoria WHERE acao = 'produto.saiu_pelo_plano' AND usuario_id IS NULL AND ` + todasDaLoja); n != 2 {
		t.Errorf("%d na auditoria, esperado 2", n)
	}
	if r := c.pedir(dona, "GET", rotaRevisao, "", 200); r["necessaria"] != false {
		t.Errorf("depois de começar = %v", r)
	}
}

func TestFicamOsEscolhidos(t *testing.T) {
	c, licenca, p := cenarioPlanoMenor(t)
	c.pedir(dona, "PUT", rotaRevisao, escolha(licenca, p[1], p[2]), 204)
	c.pedir(dona, "PUT", rotaRevisao, escolha(licenca, p[0], p[0]), 204) // trocou: B e C deixam de ser escolhidos
	if f := c.ficam(); !slices.Equal(f, []string{"D", "A"}) {
		t.Errorf("ficam = %v", f)
	}
	c.comecar(licenca)
	c.ajustar(2)
	if n := c.naVitrine(); !slices.Equal(n, []string{"D", "A"}) {
		t.Errorf("na vitrine = %v", n)
	}
}

func TestSoContaQuemChegaAoNovoPlano(t *testing.T) {
	c, licenca, p := cenarioPlanoMenor(t)
	c.faltam(p[2], 19)
	c.faltam(p[3], 19) // saem na véspera
	r := c.pedir(dona, "GET", rotaRevisao, "", 200)
	if r["necessaria"] != false || len(r["produtos"].([]any)) != 2 {
		t.Errorf("revisão = %v", r)
	}
	c.pedir(dona, "PUT", rotaRevisao, escolha(licenca, p[3]), 422)
}

func TestDesfazerALicencaDesfazAEscolha(t *testing.T) {
	c, licenca, p := cenarioPlanoMenor(t)
	c.pedir(dona, "PUT", rotaRevisao, escolha(licenca, p[0]), 204)
	c.pedir(admin, "DELETE", rotaLicencas+"/"+licenca, "", 204)
	if r := c.pedir(dona, "GET", rotaRevisao, "", 200); r["necessaria"] != false || r["licencaId"] != "" || len(r["produtos"].([]any)) != 0 {
		t.Errorf("revisão = %v", r)
	}
	c.ajustar(0)
	if n := c.naVitrine(); len(n) != 4 {
		t.Errorf("na vitrine = %v", n)
	}
}

func TestDiminuirOLimiteDoPlanoNaoTiraProdutos(t *testing.T) {
	c, _, _ := cenarioPlanoMenor(t)
	c.executar(`UPDATE planos SET limite_produtos = 1`)
	c.ajustar(0)
	if n := c.naVitrine(); len(n) != 4 {
		t.Errorf("na vitrine = %v", n)
	}
}
