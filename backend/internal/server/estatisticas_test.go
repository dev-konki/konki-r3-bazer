package server

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"sync"
	"testing"

	"konkilojaslocais/backend/internal/estatisticas"
)

const (
	rotaEstatisticas = "/lojas/" + loja + "/estatisticas"
	rotaAcessos      = naPaginaDaLoja + "/acessos"
)

// cenarioEstatisticas: a vendedora só vê os relatórios.
func cenarioEstatisticas(t *testing.T) *cenario {
	c := cenarioCampanhas(t)
	c.executar(`UPDATE loja_usuarios SET permissoes = '{relatorios.ver}' WHERE usuario_id = '` + vendedora + `'`)
	return c
}

func acesso(tipo, produto string) string {
	return fmt.Sprintf(`{"tipo":%q,"produto":%q}`, tipo, produto)
}

func (c *cenario) estatisticas(dias int) (r estatisticas.Resumo) {
	c.t.Helper()
	rec := c.tentar(vendedora, "GET", fmt.Sprintf("%s?dias=%d", rotaEstatisticas, dias), "")
	if err := json.Unmarshal(rec.Body.Bytes(), &r); rec.Code != 200 || err != nil {
		c.t.Fatalf("%d, %v: %s", rec.Code, err, rec.Body)
	}
	return r
}

// guardar soma direto no banco, há tantos dias. Produto vazio é a página da loja.
func (c *cenario) guardar(haDias int, tipo, produto string, quantos int) {
	c.t.Helper()
	c.executar(fmt.Sprintf(`INSERT INTO acessos_por_dia (loja_id, produto_id, dia, tipo, quantos)
		VALUES ('%s', (SELECT id FROM produtos WHERE slug = '%s'), %s - %d, '%s', %d)`, loja, produto, hojeSQL, haDias, tipo, quantos))
}

func TestQuemVeAsEstatisticas(t *testing.T) {
	c := cenarioEstatisticas(t)
	rota := rotaEstatisticas + "?dias=7"
	c.pedir("", "GET", rota, "", 401)
	c.pedir(editor, "GET", rota, "", 403)
	c.pedir(outroDon, "GET", rota, "", 404)
	c.pedir(dona, "GET", rota, "", 200)
	c.pedir(vendedora, "GET", rota, "", 200)
	for _, dias := range []string{"", "?dias=0", "?dias=8", "?dias=x", "?dias=-7"} {
		c.pedir(dona, "GET", rotaEstatisticas+dias, "", 422)
	}
}

func TestContarAcessos(t *testing.T) {
	c := cenarioEstatisticas(t)
	var g sync.WaitGroup
	for range 10 { // ao mesmo tempo, sem perder nenhum
		g.Go(func() { c.tentar("", "POST", rotaAcessos, acesso("visita", "")) })
	}
	g.Wait()
	for _, tipo := range []string{"visita", "visita", "whatsapp", "contato", "compartilhamento"} {
		c.pedir("", "POST", rotaAcessos, acesso(tipo, "saia"), 204)
	}
	c.pedir("", "POST", rotaAcessos, acesso("whatsapp", ""), 204)
	c.pedir("", "POST", "/vitrine/lojas/trilho/acessos", acesso("visita", "camisa"), 204)

	c.pedir("", "POST", rotaAcessos, acesso("outro", ""), 422)
	c.pedir("", "POST", rotaAcessos, acesso("visita", "camisa"), 404) // de outra loja
	c.pedir("", "POST", rotaAcessos, acesso("visita", "nada"), 404)
	c.pedir("", "POST", "/vitrine/lojas/nada/acessos", acesso("visita", ""), 404)
	c.pedir("", "POST", "/vitrine/lojas/trilho/acessos", acesso("visita", "encerrada"), 404) // fora da vitrine

	r := c.estatisticas(7)
	if quer := (estatisticas.Numeros{VisitasLoja: 10, VisitasProdutos: 2, WhatsApp: 2, Contatos: 1, Compartilhamentos: 1}); r.Agora != quer {
		t.Errorf("números = %+v, esperado %+v", r.Agora, quer)
	}
	if hoje := c.dia(0); r.Desde == nil || *r.Desde != hoje || r.Inicio != c.dia(-6) || r.Antes != nil || !slices.Equal(r.PorDia, []int{0, 0, 0, 0, 0, 0, 12}) {
		t.Errorf("resumo = %+v", r)
	}
	// Uma linha por dia, tipo e produto, e nada mais: não há registro de cada visita.
	if n := c.contar(`SELECT count(*) FROM acessos_por_dia`); n != 7 {
		t.Errorf("%d linhas, esperado 7", n)
	}

	c.executar(`UPDATE categorias SET ativa = false WHERE slug = 'feminino'`)
	c.pedir("", "POST", rotaAcessos, acesso("visita", "saia"), 404)
	c.executar(`UPDATE lojas SET exibir = false WHERE id = '` + loja + `'`)
	c.pedir("", "POST", rotaAcessos, acesso("visita", ""), 404)
}

func TestPeriodosDasEstatisticas(t *testing.T) {
	c := cenarioEstatisticas(t)
	if r := c.estatisticas(30); r.Desde != nil || r.Antes != nil || len(r.PorDia) != 30 || r.Agora != (estatisticas.Numeros{}) || len(r.Produtos["visita"]) != 0 || r.Cupons == nil {
		t.Errorf("sem nada = %+v", r)
	}
	c.guardar(0, "visita", "", 1)
	c.guardar(6, "visita", "", 10)
	c.guardar(6, "visita", "saia", 5)
	c.guardar(7, "visita", "", 100)
	c.guardar(12, "whatsapp", "saia", 3)

	// O período anterior só aparece quando a contagem o cobre inteiro.
	if r := c.estatisticas(7); r.Antes != nil || r.Agora.VisitasLoja != 11 || r.Agora.VisitasProdutos != 5 || !slices.Equal(r.PorDia, []int{15, 0, 0, 0, 0, 0, 1}) {
		t.Errorf("7 dias = %+v", r)
	}
	c.guardar(13, "visita", "", 1000)
	c.guardar(14, "visita", "", 10000)
	if r := c.estatisticas(7); r.Antes == nil || *r.Antes != (estatisticas.Numeros{VisitasLoja: 1100, WhatsApp: 3}) || r.Agora.VisitasLoja != 11 {
		t.Errorf("7 dias, com os anteriores = %+v, %+v", r.Agora, r.Antes)
	}
	r := c.estatisticas(91)
	soma := 0
	for _, n := range r.PorDia {
		soma += n
	}
	if len(r.PorDia) != 91 || soma != 11116 || r.Agora.VisitasLoja+r.Agora.VisitasProdutos != soma {
		t.Errorf("91 dias: %d dias, soma %d, números %+v", len(r.PorDia), soma, r.Agora)
	}
}

func TestMaisVistosEMaisUsados(t *testing.T) {
	c := cenarioEstatisticas(t)
	c.guardar(1, "visita", "saia", 3)
	c.guardar(2, "visita", "saia", 3)
	c.guardar(1, "visita", "vestido-midi", 5)
	c.guardar(1, "whatsapp", "vestido-midi", 2)
	c.guardar(8, "whatsapp", "saia", 9) // antes do período
	for i := range 5 {
		id := c.criarProduto(fmt.Sprintf("Blusa %d", i), "")
		c.executar(`INSERT INTO acessos_por_dia VALUES ('` + loja + `', '` + id + `', ` + hojeSQL + `, 'visita', 1)`)
	}
	c.executar(`INSERT INTO acessos_por_dia SELECT loja_id, id, ` + hojeSQL + `, 'visita', 50 FROM produtos WHERE slug = 'camisa'`) // de outra loja
	c.executar(`INSERT INTO cupons (loja_id, codigo, tipo, quanto, alcance, publico, com_promocao, inicio, fim)
			SELECT l::uuid, c, 'percentual', 10, 'loja', true, false, ` + hojeSQL + `, ` + hojeSQL + ` FROM (VALUES ('` + loja + `', 'VERAO'), (NULL, 'TODAS')) x (l, c);
		INSERT INTO cupom_usos (cupom_id, loja_id, valor_centavos, desconto_centavos, criado_em)
			SELECT id, l::uuid, 100, 10, now() - d * interval '1 day' FROM cupons JOIN (VALUES
				('VERAO', '` + loja + `', 0), ('TODAS', '` + loja + `', 0), ('TODAS', '` + loja + `', 1), ('TODAS', '` + outra + `', 0), ('VERAO', '` + loja + `', 20)) x (c, l, d) ON c = codigo`)

	r := c.estatisticas(7)
	lista := func(x []estatisticas.Item) string {
		t := []string{}
		for _, i := range x {
			t = append(t, fmt.Sprintf("%s %d", i.Nome, i.Quantos))
		}
		return strings.Join(t, ", ")
	}
	for nome, x := range map[string][2]string{
		"visitas":  {lista(r.Produtos["visita"]), "Saia 6, Vestido Midi 5, Blusa 0 1, Blusa 1 1, Blusa 2 1"},
		"whatsapp": {lista(r.Produtos["whatsapp"]), "Vestido Midi 2"},
		"contatos": {lista(r.Produtos["contato"]), ""},
		"cupons":   {lista(r.Cupons), "TODAS 2, VERAO 1"},
	} {
		if x[0] != x[1] {
			t.Errorf("%s = %q, esperado %q", nome, x[0], x[1])
		}
	}
	if r.Agora.Cupons != 3 || r.Agora.VisitasProdutos != 16 {
		t.Errorf("números = %+v", r.Agora)
	}
}

func TestEstatisticasNaCopiaENaExclusao(t *testing.T) {
	c := cenarioEstatisticas(t)
	c.guardar(1, "visita", "", 4321)
	c.guardar(1, "whatsapp", "saia", 2)
	c.pedir("", "POST", "/vitrine/lojas/trilho/acessos", acesso("visita", ""), 204)
	if d := c.baixar()["dados.json"]; !strings.Contains(d, `"quantos": 4321`) || strings.Count(d, `"quantos"`) != 2 {
		t.Error("a cópia não traz os acessos da loja, ou traz os de outra")
	}
	c.pedir(dona, "DELETE", rotaProdutos+"/"+c.produtoID("saia"), "", 204)
	if n := c.contar(`SELECT count(*) FROM acessos_por_dia`); n != 2 {
		t.Errorf("depois de excluir o produto: %d linhas, esperado 2", n)
	}
	c.pedir(admin, "DELETE", rotaEmpresas+"/"+empresaA, "", 200)
	if n := c.contar(`SELECT count(*) FROM acessos_por_dia`); n != 1 {
		t.Errorf("depois de excluir a empresa: %d linhas, esperado só a da outra", n)
	}
}
