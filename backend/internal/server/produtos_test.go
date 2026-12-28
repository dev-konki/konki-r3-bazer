package server

import (
	"fmt"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"testing"

	"konkilojaslocais/backend/internal/produtos"
)

const (
	rotaProdutos = "/lojas/" + loja + "/produtos"
	vestidos     = "01900000-0000-7000-8000-0000000000c1"
	desligada    = "01900000-0000-7000-8000-0000000000c2"
)

func cenarioProdutos(t *testing.T) *cenario {
	c := novoCenario(t)
	c.executar(`
		INSERT INTO categorias (nome, slug, ativa) VALUES ('Feminino', 'feminino', true), ('Antiga', 'antiga', false);
		INSERT INTO subcategorias (id, categoria_id, nome, slug) SELECT '` + vestidos + `', id, 'Vestidos', 'vestidos' FROM categorias WHERE ativa;
		INSERT INTO subcategorias (id, categoria_id, nome, slug) SELECT '` + desligada + `', id, 'Velhos', 'velhos' FROM categorias WHERE NOT ativa`)
	return c
}

func produto(nome, tags string) string {
	return fmt.Sprintf(`{"nome":%q,"descricao":"","marca":"","referencia":"","subcategoriaId":%q,"precoCentavos":18990,"disponivel":true,"aceitaPromocao":true,"aceitaCupom":true,
		"tags":[%s],"caracteristicas":[],"variacoes":[]}`, nome, vestidos, tags)
}

func (c *cenario) criarProduto(nome, tags string) string {
	c.t.Helper()
	id, _ := c.pedir(dona, "POST", rotaProdutos, produto(nome, tags), 201)["id"].(string)
	return id
}

func (c *cenario) tagsDe(id string) (r []string) {
	c.t.Helper()
	for _, x := range c.pedir(dona, "GET", rotaProdutos+"/"+id, "", 200)["tags"].([]any) {
		r = append(r, x.(string))
	}
	return r
}

func (c *cenario) nomesDosProdutos(filtro string) (r []string) {
	c.t.Helper()
	for _, x := range c.pedir(dona, "GET", rotaProdutos+filtro, "", 200)["produtos"].([]any) {
		r = append(r, x.(map[string]any)["nome"].(string))
	}
	return r
}

func TestQuemMexeNosProdutos(t *testing.T) {
	c := cenarioProdutos(t)
	id := c.criarProduto("Vestido", "")
	c.executar(`INSERT INTO usuarios (id, nome, email) VALUES ('01900000-0000-7000-8000-000000000008', 'V', 'v@x.com');
		INSERT INTO identidades (emissor, sujeito, usuario_id) SELECT 'https://provedor', 'sub-' || id, id FROM usuarios WHERE email = 'v@x.com';
		INSERT INTO loja_usuarios (loja_id, usuario_id, cargo, permissoes) VALUES ('` + loja + `', '01900000-0000-7000-8000-000000000008', 'V', '{loja.editar}')`)
	for _, r := range [][3]string{
		{"GET", rotaProdutos, ""}, {"POST", rotaProdutos, produto("X", "")}, {"GET", rotaProdutos + "/" + id, ""},
		{"PUT", rotaProdutos + "/" + id, produto("X", "")}, {"DELETE", rotaProdutos + "/" + id, ""}, {"GET", "/lojas/" + loja + "/tags", ""},
	} {
		c.pedir("", r[0], r[1], r[2], 401)
		c.pedir("01900000-0000-7000-8000-000000000008", r[0], r[1], r[2], 403)
		c.pedir(outroDon, r[0], r[1], r[2], 404)
	}
	// O dono de outra loja também não chega ao produto pela rota da loja dele.
	outraRota := "/lojas/" + outra + "/produtos/" + id
	c.pedir(outroDon, "GET", outraRota, "", 404)
	c.pedir(outroDon, "PUT", outraRota, produto("X", ""), 404)
	c.pedir(outroDon, "DELETE", outraRota, "", 404)
	c.pedir(editor, "PUT", rotaProdutos+"/"+id, produto("Vestido novo", ""), 204)
	if n := c.nomesDosProdutos(""); !slices.Equal(n, []string{"Vestido novo"}) {
		t.Errorf("produtos = %v", n)
	}
}

func TestCadastroDeProduto(t *testing.T) {
	c := cenarioProdutos(t)
	id, _ := c.pedir(dona, "POST", rotaProdutos, `{"nome":" Vestido  Midi ","descricao":"Leve","marca":"Aurora","referencia":"V-1","subcategoriaId":"`+vestidos+`",
		"precoCentavos":null,"disponivel":true,"tags":["Verão"],"caracteristicas":[{"nome":"Tecido","valor":"Linho"}],"variacoes":[{"nome":"Cor","valores":["Azul","Preto"]}]}`, 201)["id"].(string)
	p := c.pedir(dona, "GET", rotaProdutos+"/"+id, "", 200)
	if p["nome"] != "Vestido Midi" || p["slug"] != "vestido-midi" || p["precoCentavos"] != nil || p["publicado"] != false ||
		fmt.Sprint(p["variacoes"], p["caracteristicas"], p["tags"]) != "[map[nome:Cor valores:[Azul Preto]]] [map[nome:Tecido valor:Linho]] [verão]" {
		t.Errorf("produto = %v", p)
	}
	for _, corpo := range []string{
		produto("", ""), strings.Replace(produto("X", ""), vestidos, "nao-existe", 1), strings.Replace(produto("X", ""), vestidos, desligada, 1),
		strings.Replace(produto("X", ""), "18990", "0", 1), strings.Replace(produto("X", ""), "18990", "1.5", 1), `{"publicado":true}`,
	} {
		c.pedir(dona, "POST", rotaProdutos, corpo, 422)
	}
	c.pedir(dona, "GET", rotaProdutos+"/nao-existe", "", 404)

	// Salvar sem mudar nada não registra.
	b := c.criarProduto("Saia", `"linho"`)
	c.pedir(dona, "PUT", rotaProdutos+"/"+b, produto("Saia", `"Linho"`), 204)
	c.pedir(dona, "PUT", rotaProdutos+"/"+b, strings.Replace(produto("Saia", `"linho"`), "18990", "9990", 1), 204)
	if n := c.contar(`SELECT count(*) FROM auditoria WHERE acao = 'produto.mudou'`); n != 1 {
		t.Errorf("%d mudanças na auditoria, esperado 1", n)
	}
	if n := c.contar(`SELECT count(*) FROM auditoria WHERE dados = '{"de": {"precoCentavos": 18990}, "para": {"precoCentavos": 9990}}'`); n != 1 {
		t.Error("a auditoria não guardou só o preço")
	}
}

func TestCategoriaDesligadaNaoImpedeDeEditar(t *testing.T) {
	c := cenarioProdutos(t)
	id := c.criarProduto("Vestido", "")
	c.executar(`UPDATE categorias SET ativa = NOT ativa`)
	c.pedir(dona, "PUT", rotaProdutos+"/"+id, produto("Vestido longo", ""), 204)
	c.pedir(dona, "POST", rotaProdutos, produto("Outro", ""), 422)
}

func TestTagsNaoViramVariacoes(t *testing.T) {
	c := cenarioProdutos(t)
	a := c.criarProduto("A", `"verao","Festa Junina"`)
	b := c.criarProduto("B", `"VERÃO","festa-junina","#verao"`)
	// A grafia com acento vale para todos, inclusive para quem digitou sem.
	for _, id := range []string{a, b} {
		if tags := c.tagsDe(id); !slices.Equal(tags, []string{"verão", "festa junina"}) {
			t.Errorf("tags = %v", tags)
		}
	}
	d := c.criarProduto("C", `"verao"`)
	if tags := c.tagsDe(d); !slices.Equal(tags, []string{"verão"}) {
		t.Errorf("sem acento depois = %v", tags)
	}
	if n := c.contar(`SELECT count(*) FROM tags`); n != 2 {
		t.Errorf("%d tags, esperado 2", n)
	}
	// A escolha da plataforma não muda pelo que se digita.
	c.executar(`INSERT INTO tags (chave, nome, sugerida) VALUES ('croche', 'croche', true)`)
	if tags := c.tagsDe(c.criarProduto("D", `"crochê"`)); !slices.Equal(tags, []string{"croche"}) {
		t.Errorf("sugerida = %v", tags)
	}
}

func TestSugestoesDeTags(t *testing.T) {
	c := cenarioProdutos(t)
	c.criarProduto("A", `"minha"`)
	c.executar(`INSERT INTO tags (chave, nome, sugerida) VALUES ('verao', 'verão', true), ('de-outra-loja', 'de outra loja', false)`)
	var tags []string
	c.listarComo(dona, "/lojas/"+loja+"/tags", &tags)
	if !slices.Equal(tags, []string{"minha", "verão"}) {
		t.Errorf("sugestões = %v", tags)
	}
	c.listarComo(outroDon, "/lojas/"+outra+"/tags", &tags)
	if !slices.Equal(tags, []string{"verão"}) {
		t.Errorf("sugestões da outra loja = %v", tags)
	}
}

func TestEnderecoDoProduto(t *testing.T) {
	c := cenarioProdutos(t)
	endereco := func(id string) string {
		t.Helper()
		return c.pedir(dona, "GET", rotaProdutos+"/"+id, "", 200)["slug"].(string)
	}
	a, b := c.criarProduto("Vestido", ""), c.criarProduto("Vestído!", "")
	if endereco(a) != "vestido" || endereco(b) != "vestido-2" {
		t.Errorf("endereços = %s, %s", endereco(a), endereco(b))
	}
	c.pedir(dona, "PUT", rotaProdutos+"/"+b, produto("Saia", ""), 204)
	if endereco(b) != "saia" {
		t.Errorf("rascunho renomeado = %s", endereco(b))
	}
	// Já esteve na vitrine: alguém pode ter o link.
	c.executar(`UPDATE produtos SET publicado_em = now() WHERE id = '` + b + `'`)
	c.pedir(dona, "PUT", rotaProdutos+"/"+b, produto("Bermuda", ""), 204)
	if endereco(b) != "saia" {
		t.Errorf("publicado e renomeado = %s", endereco(b))
	}
	// Dois iguais ao mesmo tempo.
	var g sync.WaitGroup
	for range 5 {
		g.Go(func() {
			req := httptest.NewRequest("POST", rotaProdutos, strings.NewReader(produto("Blusa", `"b","a"`)))
			req.Header.Set("Authorization", "Bearer "+dona)
			c.api.ServeHTTP(httptest.NewRecorder(), req)
		})
	}
	g.Wait()
	if n := c.contar(`SELECT count(DISTINCT slug) FROM produtos WHERE nome = 'Blusa'`); n != 5 {
		t.Errorf("%d blusas, esperado 5", n)
	}
}

func TestListaDeProdutos(t *testing.T) {
	c := cenarioProdutos(t)
	c.criarProduto("Camisa de Verão", "")
	saia := c.criarProduto("Saia", "")
	c.executar(`UPDATE produtos SET publicado_ate = current_date + 5, disponivel = false WHERE id = '` + saia + `'`)
	for filtro, quer := range map[string][]string{
		"": {"Saia", "Camisa de Verão"}, "?busca=VERAO+camisa": {"Camisa de Verão"}, "?busca=%25": {"Saia", "Camisa de Verão"}, "?busca=nada": nil,
		"?situacao=publicados": {"Saia"}, "?situacao=rascunhos": {"Camisa de Verão"}, "?situacao=indisponiveis": {"Saia"}, "?pagina=2": nil, "?pagina=-1": {"Saia", "Camisa de Verão"},
	} {
		if n := c.nomesDosProdutos(filtro); !slices.Equal(n, quer) {
			t.Errorf("%q = %v, esperado %v", filtro, n, quer)
		}
	}
	c.executar(`INSERT INTO produtos (loja_id, subcategoria_id, nome, slug) SELECT '` + loja + `', '` + vestidos + `', 'P' || n, 'p' || n FROM generate_series(1, 60) n`)
	if p := c.pedir(dona, "GET", rotaProdutos, "", 200); p["total"] != 62.0 || p["porPagina"] != 50.0 || len(p["produtos"].([]any)) != produtos.PorPagina {
		t.Errorf("total = %v, na página %d", p["total"], len(p["produtos"].([]any)))
	}
	if n := c.nomesDosProdutos("?pagina=2"); len(n) != 12 {
		t.Errorf("segunda página com %d", len(n))
	}
}

func TestExcluirProduto(t *testing.T) {
	c := cenarioProdutos(t)
	a, b := c.criarProduto("A", ""), c.criarProduto("B", "")
	c.executar(`UPDATE produtos SET publicado_ate = current_date + 5 WHERE id = '` + b + `'`)
	c.pedir(editor, "DELETE", rotaProdutos+"/"+a, "", 204)
	c.pedir(editor, "DELETE", rotaProdutos+"/"+b, "", 422) // o editor do cenário não publica
	c.pedir(dona, "DELETE", rotaProdutos+"/"+b, "", 204)
	c.pedir(dona, "DELETE", rotaProdutos+"/"+b, "", 404)
	if n := c.contar(`SELECT count(*) FROM auditoria WHERE acao = 'produto.excluiu' AND dados->'de'->>'nome' IN ('A', 'B')`); n != 2 {
		t.Errorf("%d exclusões na auditoria", n)
	}
}

func TestCategoriasParaLojas(t *testing.T) {
	c := cenarioProdutos(t)
	c.pedir("", "GET", "/categorias", "", 401)
	var lista []map[string]any
	c.listarComo(editor, "/categorias", &lista)
	if len(lista) != 2 || lista[0]["nome"] == nil || strings.Contains(fmt.Sprint(lista), "produtos") {
		t.Errorf("categorias = %v", lista)
	}
}
