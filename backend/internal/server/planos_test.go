package server

import (
	"slices"
	"testing"

	"konkilojaslocais/backend/internal/planos"
)

const rotaPlanos = "/admin/planos"

const planoBom = `{"nome":"Vitrine","limiteProdutos":50,"limiteUsuarios":5,"precoCentavos":9990,"periodoMeses":1}`

func (c *cenario) planos() (lista []planos.Plano) {
	c.t.Helper()
	c.listar(rotaPlanos, &lista)
	return lista
}

func TestSoAdminMexeNosPlanos(t *testing.T) {
	c := cenarioAdmin(t)
	p := c.planos()[0] // o "P" do cenário
	for _, r := range [][3]string{
		{"GET", rotaPlanos, ""},
		{"POST", rotaPlanos, planoBom},
		{"PATCH", rotaPlanos + "/" + p.ID, `{"limiteUsuarios":99}`},
	} {
		c.pedir("", r[0], r[1], r[2], 401)
		c.pedir(dona, r[0], r[1], r[2], 403)
		c.pedir(gerente, r[0], r[1], r[2], 403)
	}
	if lista := c.planos(); len(lista) != 1 || lista[0] != p {
		t.Errorf("planos = %+v", lista)
	}
}

func TestPlanos(t *testing.T) {
	c := cenarioAdmin(t)
	id, _ := c.pedir(admin, "POST", rotaPlanos, planoBom, 201)["id"].(string)
	quer := planos.Plano{ID: id, Dados: planos.Dados{
		Nome: "Vitrine", LimiteProdutos: 50, LimiteUsuarios: 5, PrecoCentavos: 9990, PeriodoMeses: 1, Ativo: true,
	}}
	if p := c.planos()[1]; p != quer {
		t.Errorf("plano = %+v, esperado %+v", p, quer)
	}
	c.pedir(admin, "POST", rotaPlanos, `{"nome":"VITRINE","limiteProdutos":1,"limiteUsuarios":1,"precoCentavos":1,"periodoMeses":1}`, 422)
	c.pedir(admin, "POST", rotaPlanos, `{"nome":"Sem limites","precoCentavos":1,"periodoMeses":1}`, 422)
	c.pedir(admin, "POST", rotaPlanos, `{"nome":"Quebrado","limiteProdutos":1.5,"limiteUsuarios":1,"precoCentavos":1,"periodoMeses":1}`, 422)

	rota := rotaPlanos + "/" + id
	c.pedir(admin, "PATCH", rota, `{"precoCentavos":19990,"limiteProdutos":80}`, 204)
	c.pedir(admin, "PATCH", rota, `{"ativo":false}`, 204)
	c.pedir(admin, "PATCH", rota, `{"nome":"p"}`, 422) // já é o nome de outro
	c.pedir(admin, "PATCH", rota, `{"limiteProdutos":0}`, 422)
	c.pedir(admin, "PATCH", rota, `{"nome":"Vitrine"}`, 204) // nada mudou
	c.pedir(admin, "PATCH", rotaPlanos+"/nao-existe", `{"ativo":false}`, 404)
	quer.PrecoCentavos, quer.LimiteProdutos, quer.Ativo = 19990, 80, false
	if p := c.planos()[1]; p != quer {
		t.Errorf("plano = %+v, esperado %+v", p, quer)
	}

	if n := c.contar(`SELECT count(*) FROM auditoria WHERE acao LIKE 'plano.%'`); n != 3 {
		t.Errorf("%d registros na auditoria, esperado 3", n)
	}
	if n := c.contar(`SELECT count(*) FROM auditoria WHERE dados->'de'->>'precoCentavos' = '9990' AND dados->'para'->>'precoCentavos' = '19990'`); n != 1 {
		t.Error("a auditoria não guardou o preço anterior e o novo")
	}
}

// Um ano a R$ 600 sai mais barato por mês que um mês a R$ 60.
func TestPlanosEmOrdemDePrecoPorMes(t *testing.T) {
	c := cenarioAdmin(t)
	c.pedir(admin, "POST", rotaPlanos, `{"nome":"Mensal","limiteProdutos":1,"limiteUsuarios":0,"precoCentavos":6000,"periodoMeses":1}`, 201)
	c.pedir(admin, "POST", rotaPlanos, `{"nome":"Anual","limiteProdutos":1,"limiteUsuarios":0,"precoCentavos":60000,"periodoMeses":12}`, 201)
	var nomes []string
	for _, p := range c.planos() {
		nomes = append(nomes, p.Nome)
	}
	if !slices.Equal(nomes, []string{"P", "Anual", "Mensal"}) {
		t.Errorf("ordem = %v", nomes)
	}
}

func TestLojasDoPlano(t *testing.T) {
	c := cenarioAdmin(t)
	conferir := func(quando string, quer int) {
		t.Helper()
		if n := c.planos()[0].Lojas; n != quer {
			t.Errorf("%s: %d lojas, esperado %d", quando, n, quer)
		}
	}
	conferir("licenças vigentes", 2)
	c.executar(`UPDATE licencas SET inicio = current_date - 40, fim = current_date - 3 WHERE loja_id = '` + loja + `'`)
	conferir("uma na tolerância", 2)
	c.executar(`INSERT INTO licencas (loja_id, plano_id, preco_centavos, periodo_meses, inicio, fim) SELECT '` + loja + `', id, preco_centavos, periodo_meses, current_date - 2, current_date + 30 FROM planos`)
	conferir("renovada durante a tolerância", 2)
	c.executar(`DELETE FROM licencas WHERE loja_id = '` + loja + `' AND inicio > current_date - 40;
		UPDATE licencas SET fim = current_date - 20 WHERE loja_id = '` + loja + `'`)
	conferir("uma vencida", 1)
}

func TestMudarOLimiteValeNaHora(t *testing.T) {
	c := cenarioAdmin(t)
	rota := rotaPlanos + "/" + c.planos()[0].ID
	c.pedir(admin, "PATCH", rota, `{"limiteUsuarios":1}`, 204)
	// A equipe de 2 continua inteira, mas não cresce.
	if e := c.pedir(dona, "GET", equipe, "", 200); len(e["membros"].([]any)) != 2 || e["limite"] != 1.0 {
		t.Errorf("equipe = %v", e)
	}
	c.pedir(dona, "POST", equipe, convite("nova@x.com", ""), 422)
	c.pedir(admin, "PATCH", rota, `{"limiteUsuarios":3}`, 204)
	c.pedir(dona, "POST", equipe, convite("nova@x.com", ""), 201)
}

func TestPrecoContratadoNaoMudaComOPlano(t *testing.T) {
	c := cenarioAdmin(t)
	c.pedir(admin, "PATCH", rotaPlanos+"/"+c.planos()[0].ID, `{"precoCentavos":5000,"periodoMeses":12}`, 204)
	// As duas licenças foram contratadas de graça, por mês.
	if n := c.contar(`SELECT count(*) FROM licencas WHERE preco_centavos = 0 AND periodo_meses = 1`); n != 2 {
		t.Errorf("%d licenças com o preço contratado, esperado 2", n)
	}
}
