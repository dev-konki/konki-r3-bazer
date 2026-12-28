package server

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"konkilojaslocais/backend/internal/estatisticas"
)

const rotaRelatorios = "/admin/relatorios"

func (c *cenario) relatorio(dias int) (r estatisticas.Relatorio) {
	c.t.Helper()
	rec := c.tentar(admin, "GET", fmt.Sprintf("%s?dias=%d", rotaRelatorios, dias), "")
	if err := json.Unmarshal(rec.Body.Bytes(), &r); rec.Code != 200 || err != nil {
		c.t.Fatalf("%d, %v: %s", rec.Code, err, rec.Body)
	}
	return r
}

func TestSoAdminVeOsRelatorios(t *testing.T) {
	c := cenarioEstatisticas(t)
	c.pedir("", "GET", rotaRelatorios+"?dias=7", "", 401)
	for _, quem := range []string{dona, editor, vendedora, outroDon} { // ver os relatórios da loja não basta
		c.pedir(quem, "GET", rotaRelatorios+"?dias=7", "", 403)
	}
	c.pedir(admin, "GET", rotaRelatorios+"?dias=7", "", 200)
	c.pedir(admin, "GET", rotaRelatorios, "", 422)
	c.pedir(admin, "GET", rotaRelatorios+"?dias=8", "", 422)
}

func TestAcessosNosRelatorios(t *testing.T) {
	c := cenarioEstatisticas(t)
	c.guardar(0, "visita", "", 4)
	c.guardar(6, "visita", "saia", 3)
	c.guardar(1, "contato", "", 1)
	c.guardar(1, "whatsapp", "saia", 1)
	c.guardar(7, "visita", "", 1000) // antes do período
	c.executar(`INSERT INTO acessos_por_dia SELECT loja_id, id, ` + hojeSQL + `, 'visita', 5 FROM produtos WHERE slug = 'camisa';
		INSERT INTO acessos_por_dia VALUES ('` + outra + `', NULL, ` + hojeSQL + `, 'whatsapp', 9);
		INSERT INTO cupons (loja_id, codigo, tipo, quanto, alcance, publico, com_promocao, inicio, fim)
			SELECT l::uuid, c, 'percentual', 10, 'loja', true, false, ` + hojeSQL + `, ` + hojeSQL + ` FROM (VALUES ('` + loja + `', 'VERAO'), (NULL, 'TODAS')) x (l, c);
		INSERT INTO cupom_usos (cupom_id, loja_id, valor_centavos, desconto_centavos)
			SELECT id, l::uuid, 100, 10 FROM cupons JOIN (VALUES ('VERAO', '` + loja + `'), ('TODAS', '` + loja + `'), ('TODAS', '` + outra + `')) x (c, l) ON c = codigo`)

	r := c.relatorio(7)
	if quer := (estatisticas.Numeros{VisitasLoja: 4, VisitasProdutos: 8, WhatsApp: 10, Contatos: 1, Cupons: 3}); r.Agora != quer {
		t.Errorf("números = %+v, esperado %+v", r.Agora, quer)
	}
	if len(r.PorDia) != 7 || r.PorDia[0] != 3 || r.PorDia[6] != 9 || r.Antes != nil {
		t.Errorf("por dia = %v, antes %v", r.PorDia, r.Antes)
	}
	lista := func(x []estatisticas.DeLoja) string {
		t := []string{}
		for _, i := range x {
			t = append(t, fmt.Sprintf("%s %d", i.Nome, i.Quantos))
		}
		return strings.Join(t, "; ")
	}
	for nome, x := range map[string][2]string{
		"visitadas":  {lista(r.Visitadas), "Ateliê Aurora 7; Trilho 5"},
		"contatadas": {lista(r.Contatadas), "Trilho 9; Ateliê Aurora 2"},
		"produtos":   {lista(r.Produtos), "Camisa, Trilho 5; Saia, Ateliê Aurora 3"},
		"cupons":     {fmt.Sprint(r.Cupons), "[{TODAS 2}]"}, // só os da plataforma
	} {
		if x[0] != x[1] {
			t.Errorf("%s = %q, esperado %q", nome, x[0], x[1])
		}
	}
	if r.Visitadas[0].LojaID != loja {
		t.Errorf("loja = %s", r.Visitadas[0].LojaID)
	}
}

func TestNumerosDeHojeNosRelatorios(t *testing.T) {
	c := cenarioEstatisticas(t)
	c.executar(`DELETE FROM licencas; DELETE FROM planos;
		INSERT INTO planos (nome, limite_produtos, limite_usuarios, preco_centavos, periodo_meses) VALUES ('Mensal', 9, 9, 1000, 1), ('Anual', 9, 9, 60000, 12), ('Vazio', 9, 9, 100, 1);
		INSERT INTO clientes (nome, email) VALUES ('Carla', 'carla@x.com')`)
	licenca := func(loja, plano string, preco, meses, de, ate int) {
		c.executar(fmt.Sprintf(`INSERT INTO licencas (loja_id, plano_id, preco_centavos, periodo_meses, inicio, fim, dias_tolerancia)
			SELECT '%s', id, %d, %d, %s + %d, %s + %d, 7 FROM planos WHERE nome = '%s'`, loja, preco, meses, hojeSQL, de, hojeSQL, ate, plano))
	}
	confere := func(quando string, hoje estatisticas.Hoje, planos string) {
		t.Helper()
		r := c.relatorio(7)
		if r.Hoje != hoje {
			t.Errorf("%s: %+v, esperado %+v", quando, r.Hoje, hoje)
		}
		if x := fmt.Sprint(r.Planos); x != planos {
			t.Errorf("%s: planos = %s, esperado %s", quando, x, planos)
		}
	}
	confere("sem licenças", estatisticas.Hoje{Lojas: 2, Clientes: 1}, "[{Vazio 0} {Mensal 0} {Anual 0} {Sem licença 2}]")

	// Na conta entra o preço contratado, e não o do plano hoje.
	licenca(loja, "Mensal", 900, 1, -5, 30)
	licenca(outra, "Anual", 10000, 12, -5, 31)
	confere("duas em vigor", estatisticas.Hoje{Lojas: 2, LojasNaVitrine: 2, ProdutosNaVitrine: 3, Clientes: 1, Vencendo: 1, ReceitaCentavos: 1733}, "[{Vazio 0} {Mensal 1} {Anual 1} {Sem licença 0}]")
	licenca(loja, "Anual", 60000, 12, 31, 395)
	confere("renovada", estatisticas.Hoje{Lojas: 2, LojasNaVitrine: 2, ProdutosNaVitrine: 3, Clientes: 1, ReceitaCentavos: 1733}, "[{Vazio 0} {Mensal 1} {Anual 1} {Sem licença 0}]")

	// Na tolerância a loja continua no ar, mas não há receita contratada.
	c.executar(`DELETE FROM licencas; UPDATE lojas SET exibir = false WHERE id = '` + outra + `'`)
	licenca(loja, "Mensal", 900, 1, -40, -1)
	licenca(outra, "Mensal", 900, 1, -40, -8)
	confere("vencidas", estatisticas.Hoje{Lojas: 2, LojasNaVitrine: 1, ProdutosNaVitrine: 2, Clientes: 1}, "[{Vazio 0} {Mensal 1} {Anual 0} {Sem licença 1}]")
}

func TestCrescimentoNosRelatorios(t *testing.T) {
	c := cenarioEstatisticas(t)
	// Vira o mês no horário de Brasília: o primeiro instante deste mês ainda não conta no anterior.
	c.executar(`UPDATE lojas SET criado_em = date_trunc('month', ` + hojeSQL + `::timestamp) AT TIME ZONE 'America/Sao_Paulo';
		UPDATE lojas SET criado_em = criado_em - interval '1 second' WHERE id = '` + outra + `';
		UPDATE produtos SET criado_em = now() - interval '3 years'`)
	m := c.relatorio(30).Meses
	if len(m) != 12 || m[11].Mes != c.texto(`SELECT to_char(`+hojeSQL+`, 'YYYY-MM')`) || m[11].Lojas != 2 || m[10].Lojas != 1 || m[9].Lojas != 0 {
		t.Errorf("meses = %+v", m)
	}
	if todos := c.contar(`SELECT count(*) FROM produtos`); m[0].Produtos != todos || m[11].Produtos != todos || m[11].Clientes != 0 {
		t.Errorf("meses = %+v, com %d produtos", m, todos)
	}
}
