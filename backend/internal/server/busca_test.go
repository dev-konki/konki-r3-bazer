package server

import (
	"fmt"
	"slices"
	"strings"
	"testing"
)

const rotaBusca = "/vitrine/produtos"

// cenarioBusca tem um vestido e uma saia na primeira loja, no Centro, e uma camisa na outra, no Jardim.
func cenarioBusca(t *testing.T) *cenario {
	c := cenarioProdutos(t)
	c.executar(`
		UPDATE lojas SET nome = 'Ateliê Aurora', slug = 'atelie-aurora', bairro = 'Centro' WHERE id = '` + loja + `';
		UPDATE lojas SET nome = 'Trilho', slug = 'trilho', bairro = 'Jardim' WHERE id = '` + outra + `';
		INSERT INTO subcategorias (categoria_id, nome, slug, ordem) SELECT id, 'Saias', 'saias', 2 FROM categorias WHERE slug = 'feminino';
		INSERT INTO categorias (nome, slug, ordem) VALUES ('Masculino', 'masculino', 9);
		INSERT INTO subcategorias (categoria_id, nome, slug) SELECT id, 'Camisas', 'camisas' FROM categorias WHERE slug = 'masculino';
		INSERT INTO tags (chave, nome) VALUES ('verao', 'verão'), ('festa-junina', 'festa junina'), ('rascunho', 'rascunho');
		INSERT INTO produtos (loja_id, subcategoria_id, nome, slug, busca, preco_centavos, tags, publicado_ate, publicado_em)
			SELECT x.loja::uuid, s.id, x.nome, x.slug, x.busca, x.preco, x.tags, ` + hojeSQL + ` + x.dias, now() - x.n * interval '1 hour'
			FROM (VALUES
				(1, '` + loja + `', 'vestidos', 'Vestido Midi', 'vestido-midi', 'vestido midi aurora v 10', 20000, '{verao}'::text[], 5),
				(2, '` + loja + `', 'saias', 'Saia', 'saia', 'saia', NULL, '{festa-junina}', 5),
				(3, '` + outra + `', 'camisas', 'Camisa', 'camisa', 'camisa trilho', 10000, '{verao}', 5),
				(4, '` + outra + `', 'camisas', 'Encerrada', 'encerrada', 'encerrada', 10000, '{rascunho}', -1)
			) x (n, loja, sub, nome, slug, busca, preco, tags, dias) JOIN subcategorias s ON s.slug = x.sub`)
	return c
}

func (c *cenario) buscar(filtro string) string {
	c.t.Helper()
	return strings.Join(nomesEm(c.pedir("", "GET", rotaBusca+filtro, "", 200)["produtos"]), ",")
}

func TestBuscaDeProdutos(t *testing.T) {
	c := cenarioBusca(t)
	for filtro, quer := range map[string]string{
		"": "Vestido Midi,Saia,Camisa", "?q=MIDI": "Vestido Midi", "?q=mid%C3%AD+vestido": "Vestido Midi", "?q=midi+saia": "",
		"?q=V-10": "Vestido Midi", "?q=ver%C3%A3o": "Vestido Midi,Camisa", "?q=festa+junina": "Saia", "?q=feminino": "Vestido Midi,Saia",
		"?q=ateli%C3%AA": "Vestido Midi,Saia", "?q=%25": "Vestido Midi,Saia,Camisa", "?q=_": "Vestido Midi,Saia,Camisa",
		"?loja=trilho": "Camisa", "?categoria=feminino": "Vestido Midi,Saia", "?categoria=feminino&sub=saias": "Saia", "?bairro=CENTRO": "Vestido Midi,Saia",
		"?tag=verao": "Vestido Midi,Camisa", "?tag=verao&loja=trilho": "Camisa", "?tag=nada": "",
		"?min=10001": "Vestido Midi", "?max=10000": "Camisa", "?min=10000&max=20000": "Vestido Midi,Camisa", "?min=x&max=-5": "Vestido Midi,Saia,Camisa",
	} {
		if n := c.buscar(filtro); n != quer {
			t.Errorf("%s = %q, esperado %q", filtro, n, quer)
		}
	}
	p := c.pedir("", "GET", rotaBusca+"?q=camisa", "", 200)["produtos"].([]any)[0].(map[string]any)
	if p["loja"] != "trilho" || p["nomeLoja"] != "Trilho" {
		t.Errorf("cartão = %v", p)
	}
}

func TestBuscaNaoRevelaOQueALojaEsconde(t *testing.T) {
	c := cenarioBusca(t)
	c.executar(`UPDATE lojas SET ocultos = '{precos,endereco}' WHERE id = '` + loja + `'`)
	if n := c.buscar("?min=1"); n != "Camisa" {
		t.Errorf("por preço = %q", n)
	}
	if n := c.buscar("?bairro=Centro"); n != "" {
		t.Errorf("por bairro = %q", n)
	}
	if n := c.buscar("?q=vestido"); n != "Vestido Midi" {
		t.Errorf("por nome = %q", n)
	}
	if o := fmt.Sprint(c.pedir("", "GET", "/vitrine/filtros", "", 200)["bairros"]); strings.Contains(o, "Centro") {
		t.Errorf("bairros = %s", o)
	}
	var lojas []map[string]any
	if c.listarComo("", "/vitrine/lojas", &lojas); lojas[0]["bairro"] != "" {
		t.Errorf("loja = %v", lojas[0])
	}
	c.executar(`UPDATE lojas SET exibir = false WHERE id = '` + loja + `'`)
	if n := c.buscar(""); n != "Camisa" {
		t.Errorf("com uma loja escondida = %q", n)
	}
}

func TestOpcoesDosFiltros(t *testing.T) {
	c := cenarioBusca(t)
	c.executar(`UPDATE lojas SET bairro = 'centro' WHERE id = '` + outra + `'`)
	o := c.pedir("", "GET", "/vitrine/filtros", "", 200)
	for campo, quer := range map[string][]string{
		"secoes": {"Vestidos", "Saias", "Camisas"}, "lojas": {"Ateliê Aurora", "Trilho"}, "tags": {"festa junina", "verão"},
	} {
		if n := nomesEm(o[campo]); !slices.Equal(n, quer) {
			t.Errorf("%s = %v, esperado %v", campo, n, quer)
		}
	}
	if n := nomesEm(o["bairros"]); len(n) != 1 {
		t.Errorf("bairros = %v", n)
	}
}

func TestListaDeLojas(t *testing.T) {
	c := cenarioBusca(t)
	var lojas []map[string]any
	c.listarComo("", "/vitrine/lojas", &lojas)
	if len(lojas) != 2 || lojas[0]["nome"] != "Ateliê Aurora" || lojas[0]["produtos"] != 2.0 || lojas[1]["produtos"] != 1.0 || lojas[1]["bairro"] != "Jardim" {
		t.Errorf("lojas = %v", lojas)
	}
	// Sem produtos ela continua na lista.
	c.executar(`UPDATE produtos SET publicado_ate = NULL; UPDATE lojas SET ativa = false WHERE id = '` + outra + `'`)
	c.listarComo("", "/vitrine/lojas", &lojas)
	if len(lojas) != 1 || lojas[0]["produtos"] != 0.0 {
		t.Errorf("sem produtos = %v", lojas)
	}
}
