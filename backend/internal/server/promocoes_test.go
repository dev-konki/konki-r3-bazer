package server

import (
	"encoding/json"
	"fmt"
	"strings"
	"sync"
	"testing"

	"konkilojaslocais/backend/internal/descontos"
	"konkilojaslocais/backend/internal/promocoes"
)

const (
	rotaPromocoes = "/lojas/" + loja + "/promocoes"
	rotaDescontos = "/lojas/" + loja + "/descontos"
	vendedora     = "01900000-0000-7000-8000-00000000000a" // só cuida de promoções e cupons
)

// cenarioPromocoes é o da busca, com 2 promoções no plano. A Saia não tem preço.
func cenarioPromocoes(t *testing.T) *cenario {
	c := cenarioBusca(t)
	c.executar(`UPDATE planos SET limite_promocoes = 2;
		INSERT INTO usuarios (id, nome, email) VALUES ('` + vendedora + `', 'V', 'v@x.com');
		INSERT INTO identidades (emissor, sujeito, usuario_id) VALUES ('https://provedor', 'sub-` + vendedora + `', '` + vendedora + `');
		INSERT INTO aceites_dos_termos (usuario_id, versao) SELECT '` + vendedora + `', versao FROM aceites_dos_termos LIMIT 1;
		INSERT INTO loja_usuarios (loja_id, usuario_id, cargo, permissoes) VALUES ('` + loja + `', '` + vendedora + `', 'V', '{descontos.gerenciar}')`)
	return c
}

func (c *cenario) texto(sql string) (r string) {
	c.t.Helper()
	if err := c.db.QueryRow(c.t.Context(), `SELECT (`+sql+`)::text`).Scan(&r); err != nil {
		c.t.Fatal(err)
	}
	return r
}

func (c *cenario) produtoID(slug string) string {
	return c.texto(`SELECT id FROM produtos WHERE slug = '` + slug + `'`)
}

// promocao na loja toda, de tantos dias a tantos dias de hoje. As mudanças trocam pares de textos.
func (c *cenario) promocao(tipo string, quanto, de, ate int, mudancas ...string) string {
	c.t.Helper()
	dia := func(n int) string { return c.texto(fmt.Sprintf(`SELECT %s + (%d)`, hojeSQL, n)) }
	return strings.NewReplacer(mudancas...).Replace(fmt.Sprintf(`{"nome":"Verão","tipo":%q,"quanto":%d,"alcance":"loja","categorias":[],"subcategorias":[],"produtos":[],"inicio":%q,"fim":%q}`,
		tipo, quanto, dia(de), dia(ate)))
}

func so(alcance, lista string, ids ...string) []string {
	return []string{`"alcance":"loja"`, `"alcance":"` + alcance + `"`, `"` + lista + `":[]`, `"` + lista + `":["` + strings.Join(ids, `","`) + `"]`}
}

func (c *cenario) criarPromocao(corpo string) string {
	c.t.Helper()
	id, _ := c.pedir(vendedora, "POST", rotaPromocoes, corpo, 201)["id"].(string)
	return id
}

func (c *cenario) promocoes() (l promocoes.Lista) {
	c.t.Helper()
	if err := json.Unmarshal(c.tentar(vendedora, "GET", rotaPromocoes, "").Body.Bytes(), &l); err != nil {
		c.t.Fatal(err)
	}
	return l
}

// preco do Vestido Midi na busca: agora, antes e até quando.
func (c *cenario) preco() string {
	c.t.Helper()
	for _, x := range c.pedir("", "GET", rotaBusca, "", 200)["produtos"].([]any) {
		if p := x.(map[string]any); p["nome"] == "Vestido Midi" {
			return fmt.Sprint(p["precoCentavos"], p["precoAntesCentavos"])
		}
	}
	return "fora da busca"
}

const cheio = "20000 <nil>"

func (c *cenario) querPreco(quando, quer string) {
	c.t.Helper()
	if p := c.preco(); p != quer {
		c.t.Errorf("%s: %s, esperado %s", quando, p, quer)
	}
}

func TestQuemCuidaDasPromocoes(t *testing.T) {
	c := cenarioPromocoes(t)
	corpo := c.promocao("percentual", 10, 0, 5)
	id := c.criarPromocao(corpo)
	for _, r := range [][3]string{
		{"GET", "", ""}, {"POST", "", corpo},
		{"PUT", "/" + id, corpo}, {"PATCH", "/" + id, `{"ativa":false}`}, {"DELETE", "/" + id, ""},
	} {
		c.pedir("", r[0], rotaPromocoes+r[1], r[2], 401)
		c.pedir(editor, r[0], rotaPromocoes+r[1], r[2], 403)
		c.pedir(outroDon, r[0], rotaPromocoes+r[1], r[2], 404)
	}
	for _, x := range []string{"/categorias", "/produtos"} {
		c.pedir("", "GET", rotaDescontos+x, "", 401)
		c.pedir(editor, "GET", rotaDescontos+x, "", 403)
		c.pedir(outroDon, "GET", rotaDescontos+x, "", 404)
	}
	// O dono de outra loja também não chega a ela pela rota da loja dele.
	daOutra := "/lojas/" + outra + "/promocoes/" + id
	c.pedir(outroDon, "PUT", daOutra, corpo, 404)
	c.pedir(outroDon, "PATCH", daOutra, `{"ativa":false}`, 404)
	c.pedir(outroDon, "DELETE", daOutra, "", 404)
	// Nem com um produto desta loja.
	c.pedir(outroDon, "POST", "/lojas/"+outra+"/promocoes", c.promocao("percentual", 10, 0, 5, so("produtos", "produtos", c.produtoID("vestido-midi"))...), 422)
	if n := c.contar(`SELECT count(*) FROM promocoes WHERE ativa`); n != 1 {
		t.Errorf("%d promoções", n)
	}
	c.querPreco("no fim", "18000 20000")
}

func TestDadosDaPromocao(t *testing.T) {
	c := cenarioPromocoes(t)
	for nome, corpo := range map[string]string{
		"sem nome":           c.promocao("percentual", 10, 0, 5, "Verão", " "),
		"tipo":               c.promocao("metade", 10, 0, 5),
		"0%":                 c.promocao("percentual", 0, 0, 5),
		"100%":               c.promocao("percentual", 100, 0, 5),
		"sem valor":          c.promocao("valor", 0, 0, 5),
		"alcance":            c.promocao("percentual", 10, 0, 5, `"loja"`, `"cidade"`),
		"sem categoria":      c.promocao("percentual", 10, 0, 5, `"loja"`, `"categorias"`),
		"sem produto":        c.promocao("percentual", 10, 0, 5, `"loja"`, `"produtos"`),
		"produto que não há": c.promocao("percentual", 10, 0, 5, so("produtos", "produtos", "x")...),
		"só sem preço":       c.promocao("percentual", 10, 0, 5, so("produtos", "produtos", c.produtoID("saia"))...),
		"maior que o preço":  c.promocao("valor", 20000, 0, 5),
		"fim antes":          c.promocao("percentual", 10, 5, 4),
		"já passou":          c.promocao("percentual", 10, -5, -1),
		"mais de um ano":     c.promocao("percentual", 10, 0, 400),
		"data inválida":      c.promocao("percentual", 10, 0, 5, `"inicio":"2`, `"inicio":"x`),
	} {
		if r := c.pedir(vendedora, "POST", rotaPromocoes, corpo, 422); r["erro"] == nil {
			t.Errorf("%s: %v", nome, r)
		}
	}
	if n := c.contar(`SELECT count(*) FROM promocoes`) + c.contar(`SELECT count(*) FROM auditoria`); n != 0 {
		t.Errorf("ficaram %d restos", n)
	}

	id := c.criarPromocao(c.promocao("valor", 5000, 0, 0))
	c.querPreco("no único dia", "15000 20000")
	rota := rotaPromocoes + "/" + id
	c.pedir(vendedora, "PUT", rota, c.promocao("valor", 5000, 0, 0), 204) // nada mudou
	c.pedir(vendedora, "PUT", rota, c.promocao("percentual", 25, 0, 0, "Verão", "Liquida"), 204)
	c.querPreco("depois de mudar", "15000 20000")
	c.pedir(vendedora, "PATCH", rota, `{}`, 422)
	for range 2 {
		c.pedir(vendedora, "PATCH", rota, `{"ativa":false}`, 204)
	}
	c.querPreco("pausada", cheio)
	c.pedir(vendedora, "DELETE", rota, "", 204)
	c.pedir(vendedora, "DELETE", rota, "", 404)
	if x := c.texto(`SELECT string_agg(acao, ',' ORDER BY id) FROM auditoria WHERE loja_id = '` + loja + `'`); x != "promocao.criou,promocao.mudou,promocao.mudou,promocao.excluiu" {
		t.Errorf("auditoria = %s", x)
	}
	if n := c.contar(`SELECT count(*) FROM auditoria WHERE dados->'de' = '{"nome":"Verão","tipo":"valor","quanto":5000}' AND dados->'para' = '{"nome":"Liquida","tipo":"percentual","quanto":25}'`); n != 1 {
		t.Error("a auditoria não guardou só o que mudou")
	}
}

func TestLimiteDePromocoes(t *testing.T) {
	c := cenarioPromocoes(t)
	corpo := c.promocao("percentual", 10, 0, 5)
	var g sync.WaitGroup
	for range 6 {
		g.Go(func() {
			// Só duas cabem, e as outras são recusadas.
			_ = c.tentar(vendedora, "POST", rotaPromocoes, corpo)
		})
	}
	g.Wait()
	l := c.promocoes()
	if len(l.Promocoes) != 2 || l.EmUso != 2 || *l.Limite != 2 {
		t.Fatalf("lista = %+v", l)
	}
	a, b := l.Promocoes[0].ID, l.Promocoes[1].ID

	// Pausada, ainda ocupa a vaga. Encerrada, não.
	c.pedir(vendedora, "PATCH", rotaPromocoes+"/"+a, `{"ativa":false}`, 204)
	c.pedir(vendedora, "POST", rotaPromocoes, corpo, 422)
	c.executar(`UPDATE promocoes SET inicio = inicio - 10, fim = fim - 10 WHERE id = '` + a + `'`)
	nova := c.criarPromocao(corpo)
	c.pedir(vendedora, "PUT", rotaPromocoes+"/"+a, corpo, 422) // sem vaga para voltar

	// Um limite menor não tira as que existem, e elas ainda podem mudar.
	c.executar(`UPDATE planos SET limite_promocoes = 1`)
	c.pedir(vendedora, "PUT", rotaPromocoes+"/"+b, c.promocao("percentual", 50, 0, 5), 204)
	c.querPreco("com limite menor", "10000 20000")
	c.pedir(vendedora, "DELETE", rotaPromocoes+"/"+nova, "", 204)
	c.pedir(vendedora, "DELETE", rotaPromocoes+"/"+b, "", 204)
	c.pedir(vendedora, "PUT", rotaPromocoes+"/"+a, corpo, 204) // agora há vaga

	// Fora do plano, param de valer sem ser apagadas.
	c.pedir(vendedora, "PATCH", rotaPromocoes+"/"+a, `{"ativa":true}`, 204)
	c.querPreco("no plano", "18000 20000")
	c.executar(`UPDATE planos SET limite_promocoes = 0`)
	c.querPreco("fora do plano", cheio)
	if l := c.promocoes(); len(l.Promocoes) != 1 || *l.Limite != 0 {
		t.Errorf("fora do plano = %+v", l)
	}
	c.executar(`UPDATE planos SET limite_promocoes = 1; DELETE FROM promocoes; DELETE FROM licencas WHERE loja_id = '` + loja + `'`)
	c.pedir(vendedora, "POST", rotaPromocoes, corpo, 422)
	if l := c.promocoes(); l.Limite != nil {
		t.Errorf("sem licença = %+v", l)
	}
}

func TestPeriodoDaPromocao(t *testing.T) {
	c := cenarioPromocoes(t)
	c.executar(`UPDATE planos SET limite_promocoes = 9`)
	c.criarPromocao(c.promocao("percentual", 10, 1, 5, "Verão", "Amanhã"))
	c.querPreco("agendada", cheio)
	ontem := c.criarPromocao(c.promocao("percentual", 10, 0, 1, "Verão", "Ontem"))
	c.executar(`UPDATE promocoes SET inicio = inicio - 2, fim = fim - 2 WHERE id = '` + ontem + `'`)
	c.querPreco("encerrada", cheio)
	c.criarPromocao(c.promocao("percentual", 10, -3, 0, "Verão", "Hoje"))
	c.querPreco("no último dia", "18000 20000")
	pausada := c.criarPromocao(c.promocao("percentual", 90, 0, 9, "Verão", "Pausada"))
	c.pedir(vendedora, "PATCH", rotaPromocoes+"/"+pausada, `{"ativa":false}`, 204)
	c.querPreco("com outra pausada", "18000 20000")
	c.criarPromocao(c.promocao("valor", 5000, 0, 9, "Verão", "Maior"))
	c.querPreco("com duas, vale a menor e não somam", "15000 20000")

	var tem []string
	for _, p := range c.promocoes().Promocoes {
		tem = append(tem, p.Nome+" "+p.Situacao)
	}
	if x := strings.Join(tem, ", "); x != "Hoje noAr, Amanhã agendada, Pausada pausada, Maior noAr, Ontem encerrada" {
		t.Errorf("lista = %s", x)
	}
	if x := c.pedir("", "GET", "/vitrine/lojas/atelie-aurora/produtos/vestido-midi", "", 200)["produto"].(map[string]any); x["promocaoAte"] != c.texto(`SELECT `+hojeSQL+` + 9`) {
		t.Errorf("até = %v", x["promocaoAte"])
	}
}

func TestAlcanceDaPromocao(t *testing.T) {
	c := cenarioPromocoes(t)
	c.executar(`UPDATE planos SET limite_promocoes = 9; UPDATE produtos SET preco_centavos = 9000 WHERE slug = 'saia'`)
	feminino, saias, masculino := c.texto(`SELECT id FROM categorias WHERE slug = 'feminino'`), c.texto(`SELECT id FROM subcategorias WHERE slug = 'saias'`), c.texto(`SELECT id FROM categorias WHERE slug = 'masculino'`)
	emPromocao := func(que, quer string) {
		t.Helper()
		if n := c.buscar("?promocao=1"); n != quer {
			t.Errorf("%s: %q, esperado %q", que, n, quer)
		}
		c.executar(`DELETE FROM promocoes`)
	}
	c.criarPromocao(c.promocao("percentual", 10, 0, 5))
	emPromocao("loja toda, sem a de outra loja", "Vestido Midi,Saia")
	c.criarPromocao(c.promocao("percentual", 10, 0, 5, so("categorias", "categorias", feminino)...))
	emPromocao("categoria", "Vestido Midi,Saia")
	c.criarPromocao(c.promocao("percentual", 10, 0, 5, so("categorias", "subcategorias", saias)...))
	emPromocao("subcategoria", "Saia")
	c.criarPromocao(c.promocao("percentual", 10, 0, 5, so("produtos", "produtos", c.produtoID("vestido-midi"))...))
	emPromocao("produto", "Vestido Midi")
	c.criarPromocao(c.promocao("valor", 9000, 0, 5))
	emPromocao("o desconto zera a Saia", "Vestido Midi")
	c.pedir(vendedora, "POST", rotaPromocoes, c.promocao("percentual", 10, 0, 5, so("categorias", "categorias", masculino)...), 422) // a loja não tem nada lá

	// Quem entra depois na categoria também vale. Quem recusa promoções, não.
	id := c.criarPromocao(c.promocao("percentual", 10, 0, 5, so("categorias", "categorias", feminino)...))
	c.executar(`UPDATE produtos SET aceita_promocao = false WHERE slug = 'vestido-midi';
		INSERT INTO produtos (loja_id, subcategoria_id, nome, slug, preco_centavos, publicado_ate, publicado_em) VALUES
			('` + loja + `', '` + saias + `', 'Nova', 'nova', 5000, ` + hojeSQL + `, now()), ('` + loja + `', '` + saias + `', 'Sem preço', 'sem-preco', NULL, ` + hojeSQL + `, now())`)
	p := c.promocoes().Promocoes[0]
	if p.ID != id || p.Entram != 2 || p.NaoAceitam != 1 || p.SemPreco != 1 || strings.Join(p.Onde, ",") != "Feminino" {
		t.Errorf("contagem = %+v", p)
	}
	emPromocao("depois", "Nova,Saia")

	c.criarPromocao(c.promocao("percentual", 10, 0, 5, so("produtos", "produtos", c.produtoID("saia"), c.produtoID("vestido-midi"))...))
	e := c.promocoes().Promocoes[0].Escolhidos
	if len(e) != 2 || *e[0].PrecoNaPromocao != 8100 || *e[0].PrecoCentavos != 9000 || !e[0].Publicado || e[1].PrecoNaPromocao != nil || e[1].AceitaPromocao {
		t.Errorf("escolhidos = %+v", e)
	}
	// Excluir um produto o tira da promoção.
	c.pedir(dona, "DELETE", rotaProdutos+"/"+c.produtoID("saia"), "", 204)
	if e := c.promocoes().Promocoes[0].Escolhidos; len(e) != 1 {
		t.Errorf("depois de excluir = %+v", e)
	}
}

func TestArredondamentoDoDesconto(t *testing.T) {
	c := cenarioPromocoes(t)
	for x, quer := range map[string]string{
		"9990, 'percentual', 15": "8492", // 8491,5
		"1, 'percentual', 99":    "nada", "1, 'percentual', 1": "nada", "500, 'valor', 500": "nada", "500, 'valor', 499": "1", "NULL, 'valor', 1": "nada",
	} {
		if r := c.texto(`SELECT COALESCE(preco_com_desconto(` + x + `)::text, 'nada')`); r != quer {
			t.Errorf("%s = %s, esperado %s", x, r, quer)
		}
	}
}

func TestPrecoComDescontoNaVitrine(t *testing.T) {
	c := cenarioPromocoes(t)
	c.criarPromocao(c.promocao("percentual", 60, 0, 5)) // o vestido vai de R$ 200 a R$ 80
	for filtro, quer := range map[string]string{
		"?max=8000": "Vestido Midi", "?min=20000": "", "?promocao=1": "Vestido Midi", "?promocao=0": "Vestido Midi,Saia,Camisa",
		"?ordem=menor-preco": "Vestido Midi,Camisa,Saia", "?ordem=maior-preco": "Camisa,Vestido Midi,Saia", "?ordem=x": "Vestido Midi,Saia,Camisa",
	} {
		if n := c.buscar(filtro); n != quer {
			t.Errorf("%s = %q, esperado %q", filtro, n, quer)
		}
	}
	conferir := func(onde string, x any, quer string) {
		t.Helper()
		p := x.(map[string]any)
		if tem := fmt.Sprintf("%v %v %v %v", p["nome"], p["precoCentavos"], p["precoAntesCentavos"], p["promocaoAte"] != nil); tem != quer {
			t.Errorf("%s = %s, esperado %s", onde, tem, quer)
		}
	}
	const quer = "Vestido Midi 8000 20000 true"
	conferir("busca", c.pedir("", "GET", "/vitrine/produtos", "", 200)["produtos"].([]any)[0], quer)
	conferir("página", c.pedir("", "GET", "/vitrine/lojas/atelie-aurora/produtos/vestido-midi", "", 200)["produto"], quer)
	conferir("loja", c.pedir("", "GET", "/vitrine/lojas/atelie-aurora/produtos", "", 200)["produtos"].([]any)[0], quer)
	c.pedir(carla, "POST", "/cliente/entrada", "", 200)
	c.pedir(carla, "PUT", "/cliente/termos", aceite, 204)
	c.pedir(carla, "PUT", favProdutos+midi, "", 204)
	favorito := func() any { return c.pedir(carla, "GET", "/cliente/favoritos", "", 200)["produtos"].([]any)[0] }
	conferir("favorito", favorito(), quer)

	// Quem esconde os preços não revela a promoção, nem pelos filtros.
	c.executar(`UPDATE lojas SET ocultos = '{precos}' WHERE id = '` + loja + `'`)
	const nada = "Vestido Midi <nil> <nil> false"
	conferir("favorito sem preço", favorito(), nada)
	conferir("página sem preço", c.pedir("", "GET", "/vitrine/lojas/atelie-aurora/produtos/vestido-midi", "", 200)["produto"], nada)
	if n := c.buscar("?promocao=1") + c.buscar("?max=8000"); n != "" {
		t.Errorf("os filtros revelaram %q", n)
	}
	c.executar(`UPDATE lojas SET ocultos = '{}'; UPDATE produtos SET publicado_ate = NULL WHERE slug = 'vestido-midi'`)
	conferir("favorito fora da vitrine", favorito(), nada)
}

func TestEscolherParaAPromocao(t *testing.T) {
	c := cenarioPromocoes(t)
	var produtos []descontos.Produto
	c.listarComo(vendedora, rotaDescontos+"/produtos", &produtos)
	if len(produtos) != 2 || produtos[1].Nome != "Vestido Midi" || *produtos[1].PrecoCentavos != 20000 || produtos[0].PrecoCentavos != nil {
		t.Errorf("produtos = %+v", produtos)
	}
	c.listarComo(vendedora, rotaDescontos+"/produtos?busca=nada", &produtos)
	if len(produtos) != 0 {
		t.Errorf("busca = %+v", produtos)
	}
	var categorias []descontos.Categoria
	c.listarComo(vendedora, rotaDescontos+"/categorias", &categorias)
	if len(categorias) != 1 || categorias[0].Nome != "Feminino" || categorias[0].Produtos != 2 || len(categorias[0].Subcategorias) != 2 {
		t.Errorf("categorias = %+v", categorias)
	}
	// A que já foi escolhida continua na lista, mesmo sem produtos, para dar para tirar.
	c.criarPromocao(c.promocao("percentual", 10, 0, 5, so("categorias", "subcategorias", vestidos)...))
	c.executar(`DELETE FROM produtos WHERE loja_id = '` + loja + `' AND subcategoria_id = '` + vestidos + `'`)
	c.listarComo(vendedora, rotaDescontos+"/categorias", &categorias)
	if len(categorias) != 1 || len(categorias[0].Subcategorias) != 2 || categorias[0].Produtos != 1 {
		t.Errorf("depois de excluir = %+v", categorias)
	}
}

func TestProdutoQueRecusaPromocao(t *testing.T) {
	c := cenarioPromocoes(t)
	id := c.criarProduto("Blusa", "")
	rota := rotaProdutos + "/" + id
	if p := c.pedir(dona, "GET", rota, "", 200); p["aceitaPromocao"] != true {
		t.Errorf("produto = %v", p)
	}
	c.pedir(dona, "PUT", rota, strings.Replace(produto("Blusa", ""), `"aceitaPromocao":true`, `"aceitaPromocao":false`, 1), 204)
	if p := c.pedir(dona, "GET", rota, "", 200); p["aceitaPromocao"] != false {
		t.Errorf("depois = %v", p)
	}
	if n := c.contar(`SELECT count(*) FROM auditoria WHERE dados = '{"de":{"aceitaPromocao":true},"para":{"aceitaPromocao":false}}'`); n != 1 {
		t.Error("a auditoria não guardou a mudança")
	}
}

func TestPromocoesNoPlanoENoUso(t *testing.T) {
	c := cenarioPromocoes(t)
	c.executar(`INSERT INTO usuarios (id, nome, email, admin_plataforma) VALUES ('` + admin + `', 'Admin', 'admin@x.com', true);
		INSERT INTO identidades (emissor, sujeito, usuario_id) VALUES ('https://provedor', 'sub-` + admin + `', '` + admin + `')`)
	rota := rotaPlanos + "/" + c.planos()[0].ID
	c.pedir(admin, "PATCH", rota, `{"limitePromocoes":-1}`, 422)
	c.pedir(admin, "PATCH", rota, `{"limitePromocoes":1001}`, 422)
	c.pedir(admin, "PATCH", rota, `{"limitePromocoes":7}`, 204)
	if p := c.planos()[0]; p.LimitePromocoes != 7 || p.LimiteUsuarios != 4 {
		t.Errorf("plano = %+v", p)
	}
	c.criarPromocao(c.promocao("percentual", 10, 0, 5))
	var usos []struct {
		Promocoes int
		Atual     struct{ LimitePromocoes int }
	}
	c.listarComo(dona, "/eu/lojas", &usos)
	if len(usos) != 1 || usos[0].Promocoes != 1 || usos[0].Atual.LimitePromocoes != 7 {
		t.Errorf("uso = %+v", usos)
	}
	// A empresa sai com as promoções, e a cópia as leva.
	if z := c.baixar(); !strings.Contains(z["dados.json"], `"nome": "Verão"`) {
		t.Error("a cópia não tem a promoção")
	}
	c.pedir(admin, "DELETE", rotaEmpresas+"/"+empresaA, "", 200)
	if n := c.contar(`SELECT count(*) FROM promocoes`); n != 0 {
		t.Errorf("ficaram %d promoções", n)
	}
}
