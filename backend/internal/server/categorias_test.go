package server

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"konkilojaslocais/backend/internal/catalogo"
)

const rotaCategorias = "/admin/categorias"

// admin é quem administra a plataforma. Não tem lojas.
const admin = "01900000-0000-7000-8000-000000000009"

func cenarioAdmin(t *testing.T) *cenario {
	c := novoCenario(t)
	c.executar(`INSERT INTO usuarios (id, nome, email, admin_plataforma) VALUES ('` + admin + `', 'Admin', 'admin@x.com', true);
		INSERT INTO identidades (emissor, sujeito, usuario_id) VALUES ('https://provedor', 'sub-` + admin + `', '` + admin + `')`)
	return c
}

func (c *cenario) executar(sql string) {
	c.t.Helper()
	if _, err := c.db.Exec(context.Background(), sql); err != nil {
		c.t.Fatal(err)
	}
}

func (c *cenario) criar(caminho, nome string) string {
	c.t.Helper()
	id, _ := c.pedir(admin, "POST", caminho, fmt.Sprintf(`{"nome":%q}`, nome), 201)["id"].(string)
	return id
}

// listar lê como admin uma rota que devolve uma lista.
func (c *cenario) listar(rota string, destino any) {
	c.t.Helper()
	c.listarComo(admin, rota, destino)
}

func (c *cenario) listarComo(quem, rota string, destino any) {
	c.t.Helper()
	req := httptest.NewRequest("GET", rota, nil)
	req.Header.Set("Authorization", "Bearer "+quem)
	rec := httptest.NewRecorder()
	c.api.ServeHTTP(rec, req)
	// Vazia, tem de ser [] e não null.
	if err := json.Unmarshal(rec.Body.Bytes(), destino); err != nil || rec.Code != 200 || rec.Body.Bytes()[0] != '[' {
		c.t.Fatalf("GET %s = %d, %v: %s", rota, rec.Code, err, rec.Body)
	}
}

func (c *cenario) categorias() (lista []catalogo.Categoria) {
	c.t.Helper()
	c.listar(rotaCategorias, &lista)
	return lista
}

// nomes resume a lista: "Feminino(Blusas,Saias)".
func (c *cenario) nomes() []string {
	c.t.Helper()
	var r []string
	for _, cat := range c.categorias() {
		var subs []string
		for _, s := range cat.Subcategorias {
			subs = append(subs, s.Nome)
		}
		r = append(r, cat.Nome+"("+strings.Join(subs, ",")+")")
	}
	return r
}

func (c *cenario) conferirNomes(quer ...string) {
	c.t.Helper()
	if n := c.nomes(); !slices.Equal(n, quer) {
		c.t.Errorf("categorias = %v, esperado %v", n, quer)
	}
}

func TestSoAdminMexeNasCategorias(t *testing.T) {
	c := cenarioAdmin(t)
	cat := c.criar(rotaCategorias, "Feminino")
	sub := c.criar(rotaCategorias+"/"+cat+"/subcategorias", "Saias")
	for _, p := range [][3]string{
		{"GET", rotaCategorias, ""},
		{"POST", rotaCategorias, `{"nome":"X"}`},
		{"PUT", rotaCategorias + "/ordem", `{"ids":["` + cat + `"]}`},
		{"PATCH", rotaCategorias + "/" + cat, `{"ativa":false}`},
		{"DELETE", rotaCategorias + "/" + cat, ""},
		{"POST", rotaCategorias + "/" + cat + "/subcategorias", `{"nome":"X"}`},
		{"PATCH", "/admin/subcategorias/" + sub, `{"nome":"X"}`},
		{"DELETE", "/admin/subcategorias/" + sub, ""},
	} {
		c.pedir("", p[0], p[1], p[2], 401)
		c.pedir(dona, p[0], p[1], p[2], 403)
		c.pedir(gerente, p[0], p[1], p[2], 403)
	}
	c.conferirNomes("Feminino(Saias)")
	if !c.categorias()[0].Ativa {
		t.Error("a categoria foi desligada por quem não podia")
	}
}

func TestCategorias(t *testing.T) {
	c := cenarioAdmin(t)
	c.conferirNomes()
	fem := c.criar(rotaCategorias, "  Feminino ")
	masc := c.criar(rotaCategorias, "Masculino")
	c.conferirNomes("Feminino()", "Masculino()")

	c.pedir(admin, "POST", rotaCategorias, `{"nome":"FEMÍNINO"}`, 422)
	c.pedir(admin, "POST", rotaCategorias, `{"nome":" "}`, 422)
	c.pedir(admin, "POST", rotaCategorias, `{"titulo":"X"}`, 422)

	c.pedir(admin, "PATCH", rotaCategorias+"/"+masc, `{"nome":"Feminino"}`, 422)
	c.pedir(admin, "PATCH", rotaCategorias+"/"+masc, `{"nome":"Homem"}`, 204)
	c.pedir(admin, "PATCH", rotaCategorias+"/"+masc, `{"ativa":false}`, 204)
	if cat := c.categorias()[1]; cat.Nome != "Homem" || cat.Ativa {
		t.Errorf("categoria = %+v", cat)
	}
	// O nome antigo fica livre.
	c.criar(rotaCategorias, "Masculino")

	c.pedir(admin, "PATCH", rotaCategorias+"/nao-existe", `{"nome":"X"}`, 404)
	c.pedir(admin, "DELETE", rotaCategorias+"/nao-existe", "", 404)
	c.pedir(admin, "DELETE", rotaCategorias+"/"+masc, "", 204)
	c.pedir(admin, "DELETE", rotaCategorias+"/"+masc, "", 404)
	c.conferirNomes("Feminino()", "Masculino()")

	c.pedir(admin, "PATCH", rotaCategorias+"/"+fem, `{"nome":"Feminino","ativa":true}`, 204) // nada mudou

	// 3 criações, 2 mudanças e 1 exclusão. As recusas não deixam registro.
	if n := c.contar(`SELECT count(*) FROM auditoria WHERE acao LIKE 'categoria.%' AND usuario_id = '` + admin + `'`); n != 6 {
		t.Errorf("%d registros na auditoria, esperado 6", n)
	}
	if n := c.contar(`SELECT count(*) FROM auditoria WHERE dados->'de'->>'nome' = 'Masculino' AND dados->'para'->>'nome' = 'Homem'`); n != 1 {
		t.Error("a auditoria não guardou o nome anterior e o novo")
	}
}

func TestOrdenarCategorias(t *testing.T) {
	c := cenarioAdmin(t)
	a, b, d := c.criar(rotaCategorias, "A"), c.criar(rotaCategorias, "B"), c.criar(rotaCategorias, "D")
	ordenar := func(quer int, ids ...string) {
		t.Helper()
		corpo, _ := json.Marshal(map[string]any{"ids": ids})
		c.pedir(admin, "PUT", rotaCategorias+"/ordem", string(corpo), quer)
	}
	ordenar(204, d, a, b)
	c.conferirNomes("D()", "A()", "B()")
	ordenar(422, a, b)       // falta uma
	ordenar(422, a, a, b)    // repetida
	ordenar(422, a, b, "zz") // desconhecida
	c.conferirNomes("D()", "A()", "B()")
	c.criar(rotaCategorias, "E")
	c.conferirNomes("D()", "A()", "B()", "E()")
}

func TestSubcategorias(t *testing.T) {
	c := cenarioAdmin(t)
	fem, masc := c.criar(rotaCategorias, "Feminino"), c.criar(rotaCategorias, "Masculino")
	calcas := c.criar(rotaCategorias+"/"+fem+"/subcategorias", "Calças")
	saias := c.criar(rotaCategorias+"/"+fem+"/subcategorias", "Saias")
	c.criar(rotaCategorias+"/"+masc+"/subcategorias", "Calças") // o nome só não repete na mesma categoria
	c.conferirNomes("Feminino(Calças,Saias)", "Masculino(Calças)")

	c.pedir(admin, "POST", rotaCategorias+"/"+fem+"/subcategorias", `{"nome":"calcas"}`, 422)
	c.pedir(admin, "POST", rotaCategorias+"/nao-existe/subcategorias", `{"nome":"X"}`, 404)
	c.pedir(admin, "PATCH", "/admin/subcategorias/"+saias, `{"nome":"Calcas"}`, 422)
	c.pedir(admin, "PATCH", "/admin/subcategorias/"+saias, `{"nome":"Saias e shorts"}`, 204)

	c.pedir(admin, "PATCH", "/admin/subcategorias/"+calcas, `{"categoriaId":"`+masc+`"}`, 422) // já há uma lá
	c.pedir(admin, "PATCH", "/admin/subcategorias/"+saias, `{"categoriaId":"nao-existe"}`, 404)
	c.pedir(admin, "PATCH", "/admin/subcategorias/"+saias, `{"categoriaId":"`+masc+`"}`, 204)
	c.conferirNomes("Feminino(Calças)", "Masculino(Calças,Saias e shorts)")

	c.pedir(admin, "DELETE", rotaCategorias+"/"+fem, "", 422) // ainda tem subcategorias
	c.pedir(admin, "DELETE", "/admin/subcategorias/"+calcas, "", 204)
	c.pedir(admin, "DELETE", "/admin/subcategorias/"+calcas, "", 404)
	c.pedir(admin, "DELETE", rotaCategorias+"/"+fem, "", 204)
	c.conferirNomes("Masculino(Calças,Saias e shorts)")
}

func TestSubcategoriaComProdutos(t *testing.T) {
	c := cenarioAdmin(t)
	fem, masc := c.criar(rotaCategorias, "Feminino"), c.criar(rotaCategorias, "Masculino")
	sub := c.criar(rotaCategorias+"/"+fem+"/subcategorias", "Calças")
	c.executar(`INSERT INTO produtos (loja_id, subcategoria_id, nome, slug) VALUES
		('` + loja + `', '` + sub + `', 'P1', 'p1'), ('` + outra + `', '` + sub + `', 'P2', 'p2')`)

	c.pedir(admin, "DELETE", "/admin/subcategorias/"+sub, "", 422)
	// Mudar de categoria leva os produtos junto.
	c.pedir(admin, "PATCH", "/admin/subcategorias/"+sub, `{"categoriaId":"`+masc+`"}`, 204)
	if s := c.categorias()[1].Subcategorias; len(s) != 1 || s[0].Produtos != 2 {
		t.Errorf("subcategorias = %+v", s)
	}
}
