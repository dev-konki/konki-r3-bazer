package server

import (
	"errors"
	"fmt"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"testing"

	"konkilojaslocais/backend/internal/produtos"
)

func (c *cenario) enviarFoto(produto string) string {
	c.t.Helper()
	id, _ := c.pedir(dona, "POST", rotaProdutos+"/"+produto+"/fotos", umPNG(c.t), 201)["id"].(string)
	return id
}

// fotos resume as do produto: "id:opção".
func (c *cenario) fotos(produto string) (r []string) {
	c.t.Helper()
	for _, x := range c.pedir(dona, "GET", rotaProdutos+"/"+produto, "", 200)["fotos"].([]any) {
		f := x.(map[string]any)
		r = append(r, fmt.Sprint(f["id"], ":", f["opcao"]))
	}
	return r
}

func arrumacao(fotos ...string) string {
	itens := []string{}
	for _, f := range fotos {
		id, opcao, _ := strings.Cut(f, ":")
		itens = append(itens, fmt.Sprintf(`{"id":%q,"opcao":%q}`, id, opcao))
	}
	return `{"fotos":[` + strings.Join(itens, ",") + `]}`
}

func TestQuemMexeNasFotos(t *testing.T) {
	c := cenarioProdutos(t)
	id := c.criarProduto("Vestido", "")
	foto := c.enviarFoto(id)
	c.executar(`UPDATE loja_usuarios SET permissoes = '{loja.editar}' WHERE usuario_id = '` + editor + `'`)
	for _, r := range [][3]string{{"POST", "", umPNG(t)}, {"PUT", "", arrumacao(foto + ":")}, {"DELETE", "/" + foto, ""}} {
		c.pedir("", r[0], rotaProdutos+"/"+id+"/fotos"+r[1], r[2], 401)
		c.pedir(editor, r[0], rotaProdutos+"/"+id+"/fotos"+r[1], r[2], 403)
		c.pedir(outroDon, r[0], rotaProdutos+"/"+id+"/fotos"+r[1], r[2], 404)
		// Pela rota da própria loja também não.
		c.pedir(outroDon, r[0], "/lojas/"+outra+"/produtos/"+id+"/fotos"+r[1], r[2], 404)
	}
	if n := c.fotos(id); len(n) != 1 || len(c.armazem.arquivos) != 3 {
		t.Errorf("fotos = %v, %d arquivos", n, len(c.armazem.arquivos))
	}
	c.executar(`UPDATE loja_usuarios SET permissoes = '{produtos.editar}' WHERE usuario_id = '` + editor + `'`)
	c.pedir(editor, "POST", rotaProdutos+"/"+id+"/fotos", umPNG(t), 201)
}

func TestFotosDoProduto(t *testing.T) {
	c := cenarioProdutos(t)
	com := func(valores string) string {
		return strings.Replace(produto("Vestido", ""), `"variacoes":[]`, `"variacoes":[{"nome":"Cor","valores":[`+valores+`]}]`, 1)
	}
	id := c.pedir(dona, "POST", rotaProdutos, com(`"Azul","Preto"`), 201)["id"].(string)
	rota := rotaProdutos + "/" + id + "/fotos"
	a, b := c.enviarFoto(id), c.enviarFoto(id)
	if n := c.fotos(id); !slices.Equal(n, []string{a + ":", b + ":"}) {
		t.Errorf("ordem de envio = %v", n)
	}
	c.pedir(dona, "PUT", rota, arrumacao(b+":Azul", a+":Preto"), 204)
	c.pedir(dona, "PUT", rota, arrumacao(b+":Azul", a+":Preto"), 204) // igual, não registra
	quer := []string{b + ":Azul", a + ":Preto"}
	for _, corpo := range []string{
		arrumacao(b + ":"), arrumacao(), arrumacao(a+":", a+":"), arrumacao(a+":", "nao-existe:"), arrumacao(a+":", b+":", a+":"), arrumacao(a+":Verde", b+":"),
	} {
		c.pedir(dona, "PUT", rota, corpo, 422)
	}
	if n := c.fotos(id); !slices.Equal(n, quer) {
		t.Errorf("fotos = %v, esperado %v", n, quer)
	}
	// A lista mostra a principal.
	principal := c.pedir(dona, "GET", rotaProdutos+"/"+id, "", 200)["fotos"].([]any)[0].(map[string]any)["arquivo"]
	if lista := c.pedir(dona, "GET", rotaProdutos, "", 200)["produtos"].([]any); principal == "" || lista[0].(map[string]any)["foto"] != principal {
		t.Errorf("lista = %v, principal %v", lista, principal)
	}
	// Uma opção que sai do produto sai também da foto.
	c.pedir(dona, "PUT", rotaProdutos+"/"+id, com(`"Azul"`), 204)
	if n := c.fotos(id); !slices.Equal(n, []string{b + ":Azul", a + ":"}) {
		t.Errorf("sem a opção Preto = %v", n)
	}
	c.pedir(dona, "DELETE", rota+"/"+b, "", 204)
	c.pedir(dona, "DELETE", rota+"/"+b, "", 404)
	if n := c.fotos(id); !slices.Equal(n, []string{a + ":"}) || len(c.armazem.arquivos) != 3 {
		t.Errorf("depois de tirar = %v, %d arquivos", n, len(c.armazem.arquivos))
	}
	if n := c.contar(`SELECT count(*) FROM auditoria WHERE acao IN ('produto.adicionou_foto', 'produto.arrumou_fotos', 'produto.tirou_foto')`); n != 4 {
		t.Errorf("%d na auditoria, esperado 4", n)
	}
	// Excluir o produto apaga os arquivos.
	c.pedir(dona, "DELETE", rotaProdutos+"/"+id, "", 204)
	if len(c.armazem.arquivos) != 0 {
		t.Errorf("%d arquivos sem dono", len(c.armazem.arquivos))
	}
}

func TestLimiteDeFotos(t *testing.T) {
	c := cenarioProdutos(t)
	id := c.criarProduto("Vestido", "")
	c.pedir(dona, "POST", rotaProdutos+"/"+id+"/fotos", "não é imagem", 422)
	c.armazem.falha = errors.New("fora do ar")
	c.pedir(dona, "POST", rotaProdutos+"/"+id+"/fotos", umPNG(t), 422)
	c.armazem.falha = nil
	for range produtos.MaximoFotos - 1 {
		c.enviarFoto(id)
	}
	// Três ao mesmo tempo para a última vaga.
	foto := umPNG(t)
	var g sync.WaitGroup
	for range 3 {
		g.Go(func() {
			req := httptest.NewRequest("POST", rotaProdutos+"/"+id+"/fotos", strings.NewReader(foto))
			req.Header.Set("Authorization", "Bearer "+dona)
			c.api.ServeHTTP(httptest.NewRecorder(), req)
		})
	}
	g.Wait()
	if n := c.fotos(id); len(n) != produtos.MaximoFotos || len(c.armazem.arquivos) != 3*produtos.MaximoFotos {
		t.Errorf("%d fotos, %d arquivos", len(n), len(c.armazem.arquivos))
	}
	c.pedir(dona, "POST", rotaProdutos+"/"+id+"/fotos", umPNG(t), 422)
}
