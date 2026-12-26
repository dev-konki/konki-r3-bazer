package server

import (
	"errors"
	"fmt"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"testing"

	"konkilojaslocais/backend/internal/empresas"
)

const rotaFotosDaLoja = "/lojas/" + loja + "/fotos"

func (c *cenario) enviarFotoDaLoja() string {
	c.t.Helper()
	id, _ := c.pedir(dona, "POST", rotaFotosDaLoja, umPNG(c.t), 201)["id"].(string)
	return id
}

func (c *cenario) fotosDaLoja() (r []string) {
	c.t.Helper()
	for _, x := range c.pedir(dona, "GET", rotaDados, "", 200)["fotos"].([]any) {
		r = append(r, x.(map[string]any)["id"].(string))
	}
	return r
}

func ordemDasFotos(x ...string) string {
	itens := []string{}
	for _, id := range x {
		itens = append(itens, fmt.Sprintf(`{"id":%q}`, id))
	}
	return `{"fotos":[` + strings.Join(itens, ",") + `]}`
}

func TestQuemMexeNasFotosDaLoja(t *testing.T) {
	c := cenarioAdmin(t)
	foto := c.enviarFotoDaLoja()
	for _, r := range [][3]string{{"POST", "", umPNG(t)}, {"PUT", "", ordemDasFotos(foto)}, {"DELETE", "/" + foto, ""}} {
		c.pedir("", r[0], rotaFotosDaLoja+r[1], r[2], 401)
		c.pedir(editor, r[0], rotaFotosDaLoja+r[1], r[2], 403)
		c.pedir(outroDon, r[0], rotaFotosDaLoja+r[1], r[2], 404)
	}
	// Pela rota da própria loja, a foto não existe.
	outraRota := "/lojas/" + outra + "/fotos"
	c.pedir(outroDon, "PUT", outraRota, ordemDasFotos(foto), 422)
	c.pedir(outroDon, "DELETE", outraRota+"/"+foto, "", 404)
	if n := c.fotosDaLoja(); !slices.Equal(n, []string{foto}) || len(c.armazem.arquivos) != 3 {
		t.Errorf("fotos = %v, %d arquivos", n, len(c.armazem.arquivos))
	}
}

func TestFotosDaLoja(t *testing.T) {
	c := cenarioAdmin(t)
	if n := c.fotosDaLoja(); len(n) != 0 {
		t.Errorf("no início = %v", n)
	}
	a, b := c.enviarFotoDaLoja(), c.enviarFotoDaLoja()
	c.pedir(dona, "PUT", rotaFotosDaLoja, ordemDasFotos(b, a), 204)
	c.pedir(dona, "PUT", rotaFotosDaLoja, ordemDasFotos(b, a), 204) // igual, não registra
	for _, corpo := range []string{ordemDasFotos(), ordemDasFotos(a), ordemDasFotos(a, a), ordemDasFotos(a, "nao-existe"), ordemDasFotos(a, b, a)} {
		c.pedir(dona, "PUT", rotaFotosDaLoja, corpo, 422)
	}
	if n := c.fotosDaLoja(); !slices.Equal(n, []string{b, a}) {
		t.Errorf("fotos = %v", n)
	}
	c.pedir(dona, "DELETE", rotaFotosDaLoja+"/"+b, "", 204)
	c.pedir(dona, "DELETE", rotaFotosDaLoja+"/"+b, "", 404)
	if n := c.fotosDaLoja(); !slices.Equal(n, []string{a}) || len(c.armazem.arquivos) != 3 {
		t.Errorf("depois de tirar = %v, %d arquivos", n, len(c.armazem.arquivos))
	}
	if n := c.contar(`SELECT count(*) FROM auditoria WHERE acao = 'loja.mudou_fotos'`); n != 4 {
		t.Errorf("%d na auditoria, esperado 4", n)
	}
}

func TestLimiteDeFotosDaLoja(t *testing.T) {
	c := cenarioAdmin(t)
	c.pedir(dona, "POST", rotaFotosDaLoja, "não é imagem", 422)
	c.armazem.falha = errors.New("fora do ar")
	c.pedir(dona, "POST", rotaFotosDaLoja, umPNG(t), 422)
	c.armazem.falha = nil
	for range empresas.MaximoFotos - 1 {
		c.enviarFotoDaLoja()
	}
	foto := umPNG(t)
	var g sync.WaitGroup
	for range 3 {
		g.Go(func() {
			req := httptest.NewRequest("POST", rotaFotosDaLoja, strings.NewReader(foto))
			req.Header.Set("Authorization", "Bearer "+dona)
			c.api.ServeHTTP(httptest.NewRecorder(), req)
		})
	}
	g.Wait()
	if n := c.fotosDaLoja(); len(n) != empresas.MaximoFotos || len(c.armazem.arquivos) != 3*empresas.MaximoFotos {
		t.Errorf("%d fotos, %d arquivos", len(n), len(c.armazem.arquivos))
	}
	c.pedir(dona, "POST", rotaFotosDaLoja, umPNG(t), 422)
}
