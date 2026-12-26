package server

import (
	"fmt"
	"slices"
	"strings"
	"testing"
)

const naVitrine = "/vitrine/lojas/loja"

// ver lê como quem não entrou.
func (c *cenario) ver(caminho string) map[string]any {
	c.t.Helper()
	return c.pedir("", "GET", naVitrine+caminho, "", 200)
}

func nomesEm(lista any) (r []string) {
	for _, x := range lista.([]any) {
		r = append(r, x.(map[string]any)["nome"].(string))
	}
	return r
}

func TestVitrineMostraALojaERespeitaOQueElaEsconde(t *testing.T) {
	c := cenarioVitrine(t)
	c.executar(`UPDATE lojas SET whatsapp = '5511900000000', telefone = '1133', instagram = 'perfil', site = 'https://x.com', endereco = 'Rua 1', bairro = 'Centro',
		cnpj = '11222333000181', razao_social = 'Segredo Ltda.' WHERE id = '` + loja + `'`)
	foto := c.enviarFotoDaLoja()
	l := c.ver("")["loja"].(map[string]any)
	if l["whatsapp"] != "5511900000000" || l["telefone"] != "1133" || l["instagram"] != "perfil" || l["site"] != "https://x.com" || l["endereco"] != "Rua 1" || l["bairro"] != "Centro" {
		t.Errorf("loja = %v", l)
	}
	if n := l["fotos"].([]any); foto == "" || len(n) != 1 || !strings.HasPrefix(n[0].(string), "lojas/") {
		t.Errorf("fotos = %v", n)
	}
	if s := fmt.Sprint(c.ver("")); strings.Contains(s, "Segredo") || strings.Contains(s, "11222333000181") {
		t.Errorf("mostrou dados da empresa: %s", s)
	}
	c.executar(`UPDATE lojas SET ocultos = '{precos,whatsapp,telefone,instagram,site,endereco}'`)
	l = c.ver("")["loja"].(map[string]any)
	for _, campo := range []string{"whatsapp", "telefone", "instagram", "site", "endereco", "bairro"} {
		if l[campo] != "" {
			t.Errorf("%s escondido = %v", campo, l[campo])
		}
	}
	if l["cidade"] != "" {
		t.Errorf("cidade ainda não configurada = %v", l["cidade"])
	}
	c.executar(`UPDATE configuracoes SET cidade = 'Vila Serena', uf = 'SP'`)
	if l = c.ver("")["loja"].(map[string]any); l["cidade"] != "Vila Serena" || l["uf"] != "SP" {
		t.Errorf("cidade = %v, %v", l["cidade"], l["uf"])
	}
	c.publicar(c.comFoto("A"))
	if p := c.ver("/produtos/a")["produto"].(map[string]any); p["precoCentavos"] != nil {
		t.Errorf("preço escondido no produto = %v", p["precoCentavos"])
	}
	if p := c.ver("/produtos")["produtos"].([]any)[0].(map[string]any); p["precoCentavos"] != nil {
		t.Errorf("preço escondido na lista = %v", p["precoCentavos"])
	}
}

func TestVitrineSoDeLojaVisivel(t *testing.T) {
	c := cenarioVitrine(t)
	c.publicar(c.comFoto("A"))
	c.pedir("", "GET", "/vitrine/lojas/nao-existe", "", 404)
	for _, sql := range []string{
		`UPDATE lojas SET exibir = false`, `UPDATE lojas SET exibir = true, ativa = false`, `UPDATE lojas SET ativa = true; ` + semLicencaSQL,
	} {
		c.executar(sql)
		for _, caminho := range []string{"", "/produtos", "/produtos/a"} {
			c.pedir("", "GET", naVitrine+caminho, "", 404)
		}
	}
}

func TestVitrineSoDeProdutoPublicado(t *testing.T) {
	c := cenarioVitrine(t)
	a, b := c.comFoto("A"), c.comFoto("B")
	c.comFoto("Rascunho")
	c.publicar(a, b)
	c.executar(`UPDATE produtos SET publicado_em = now() - interval '1 day' WHERE id = '` + a + `'`)
	ver := func() []string { t.Helper(); return nomesEm(c.ver("/produtos")["produtos"]) }
	if n := ver(); !slices.Equal(n, []string{"B", "A"}) {
		t.Errorf("produtos = %v", n)
	}
	p := c.ver("/produtos/a")
	if x := p["produto"].(map[string]any); x["nome"] != "A" || x["precoCentavos"] != 18990.0 || len(x["fotos"].([]any)) != 1 || x["foto"] == "" ||
		x["secao"].(map[string]any)["sub"] != "vestidos" || !slices.Equal(nomesEm(p["outros"]), []string{"B"}) {
		t.Errorf("produto = %v", p)
	}
	c.pedir("", "GET", naVitrine+"/produtos/nao-existe", "", 404)
	c.pedir("", "GET", naVitrine+"/produtos/rascunho", "", 404) // não conta que existe
	c.pedir("", "GET", "/vitrine/lojas/outra/produtos/a", "", 404)

	// Prazo encerrado: o endereço avisa e leva à loja, sem mostrar o produto.
	c.faltam(a, -1)
	if p := c.ver("/produtos/a"); p["produto"] != nil || p["loja"].(map[string]any)["nome"] == "" || !slices.Equal(nomesEm(p["outros"]), []string{"B"}) {
		t.Errorf("encerrado = %v", p)
	}
	if n := ver(); !slices.Equal(n, []string{"B"}) {
		t.Errorf("com um encerrado = %v", n)
	}
	// O último dia ainda conta.
	c.faltam(a, 0)
	if n := ver(); len(n) != 2 {
		t.Errorf("no último dia = %v", n)
	}
	// Categoria desligada pela plataforma.
	c.executar(`UPDATE categorias SET ativa = false`)
	if n := ver(); len(n) != 0 || len(c.ver("")["secoes"].([]any)) != 0 {
		t.Errorf("categoria desligada = %v", n)
	}
}

func TestVitrineFiltraEPagina(t *testing.T) {
	c := cenarioVitrine(t)
	c.executar(`
		INSERT INTO subcategorias (categoria_id, nome, slug, ordem) SELECT id, 'Saias', 'saias', 2 FROM categorias WHERE slug = 'feminino';
		INSERT INTO produtos (loja_id, subcategoria_id, nome, slug, publicado_ate, publicado_em)
			SELECT '` + loja + `', s.id, s.nome || n, s.slug || n, ` + hojeSQL + ` + 5, now() FROM subcategorias s, generate_series(1, 25) n
			WHERE s.slug = 'vestidos' OR (s.slug = 'saias' AND n <= 3)`)
	total := func(filtro string) string {
		t.Helper()
		p := c.ver("/produtos" + filtro)
		return fmt.Sprint(p["total"], " ", len(p["produtos"].([]any)))
	}
	for filtro, quer := range map[string]string{
		"": "28 24", "?pagina=2": "28 4", "?pagina=9": "28 0", "?pagina=x": "28 24", "?categoria=feminino": "28 24",
		"?categoria=feminino&sub=saias": "3 3", "?categoria=masculino": "0 0", "?sub=nada": "0 0",
	} {
		if n := total(filtro); n != quer {
			t.Errorf("%q = %s, esperado %s", filtro, n, quer)
		}
	}
	secoes := c.ver("")["secoes"].([]any)
	if n := nomesEm(secoes); !slices.Equal(n, []string{"Vestidos", "Saias"}) || secoes[1].(map[string]any)["produtos"] != 3.0 {
		t.Errorf("seções = %v", secoes)
	}
}
