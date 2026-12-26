package server

import (
	"fmt"
	"slices"
	"testing"

	"konkilojaslocais/backend/internal/catalogo"
)

const rotaTags = "/admin/tags"

func cenarioTags(t *testing.T) *cenario {
	c := cenarioProdutos(t)
	c.executar(`INSERT INTO usuarios (id, nome, email, admin_plataforma) VALUES ('` + admin + `', 'Admin', 'admin@x.com', true);
		INSERT INTO identidades (emissor, sujeito, usuario_id) VALUES ('https://provedor', 'sub-` + admin + `', '` + admin + `')`)
	return c
}

func (c *cenario) tags() (r []string) {
	c.t.Helper()
	var lista []catalogo.Tag
	c.listar(rotaTags, &lista)
	for _, t := range lista {
		r = append(r, fmt.Sprint(t.Nome, " ", t.Sugerida, " ", t.Produtos))
	}
	return r
}

func TestSoAPlataformaMexeNasSugestoes(t *testing.T) {
	c := cenarioTags(t)
	for _, r := range [][3]string{{"GET", rotaTags, ""}, {"PUT", rotaTags, `{"nome":"x"}`}, {"DELETE", rotaTags + "/x", ""}} {
		c.pedir("", r[0], r[1], r[2], 401)
		c.pedir(dona, r[0], r[1], r[2], 403)
	}
	if n := c.tags(); len(n) != 0 {
		t.Errorf("tags = %v", n)
	}
}

func TestTagsSugeridasPelaPlataforma(t *testing.T) {
	c := cenarioTags(t)
	a := c.criarProduto("A", `"croche","verao"`)
	c.criarProduto("B", `"verao"`)
	if n := c.tags(); !slices.Equal(n, []string{"verao false 2", "croche false 1"}) {
		t.Errorf("usadas = %v", n)
	}
	for _, nome := range []string{"", "!!", "uma tag que passa bastante do limite"} {
		c.pedir(admin, "PUT", rotaTags, fmt.Sprintf(`{"nome":%q}`, nome), 422)
	}
	// Repetir a mesma não registra de novo.
	c.pedir(admin, "PUT", rotaTags, `{"nome":" #Verão "}`, 204)
	c.pedir(admin, "PUT", rotaTags, `{"nome":"verão"}`, 204)
	c.pedir(admin, "PUT", rotaTags, `{"nome":"Linho"}`, 204)
	if n := c.tags(); !slices.Equal(n, []string{"linho true 0", "verão true 2", "croche false 1"}) {
		t.Errorf("com sugestões = %v", n)
	}
	if n := c.contar(`SELECT count(*) FROM auditoria WHERE acao = 'tag.sugeriu'`); n != 2 {
		t.Errorf("%d na auditoria, esperado 2", n)
	}
	// A correção chega aos produtos que já usavam a tag.
	if n := c.tagsDe(a); !slices.Equal(n, []string{"croche", "verão"}) {
		t.Errorf("no produto = %v", n)
	}
	// Uma sugerida pode ser corrigida.
	c.pedir(admin, "PUT", rotaTags, `{"nome":"verao"}`, 204)
	if n := c.tagsDe(a); n[1] != "verao" {
		t.Errorf("corrigida = %v", n)
	}
}

func TestDeixarDeSugerirNaoTiraDosProdutos(t *testing.T) {
	c := cenarioTags(t)
	a := c.criarProduto("A", `"linho"`)
	c.pedir(admin, "PUT", rotaTags, `{"nome":"linho"}`, 204)
	c.pedir(admin, "DELETE", rotaTags+"/linho", "", 204)
	c.pedir(admin, "DELETE", rotaTags+"/linho", "", 404)
	c.pedir(admin, "DELETE", rotaTags+"/nao-existe", "", 404)
	if n := c.tagsDe(a); !slices.Equal(n, []string{"linho"}) {
		t.Errorf("no produto = %v", n)
	}
	var tags []string
	if c.listarComo(outroDon, "/lojas/"+outra+"/tags", &tags); len(tags) != 0 {
		t.Errorf("a outra loja ainda vê %v", tags)
	}
}
