package server

import (
	"bytes"
	"context"
	"errors"
	"image"
	"image/png"
	"io"
	"net/http/httptest"
	"sync"
	"testing"

	"konkilojaslocais/backend/internal/regras"
)

const rotaLogo = "/lojas/" + loja + "/logo"

type armazem struct {
	sync.Mutex
	arquivos map[string][]byte
	falha    error
}

func (a *armazem) Guardar(_ context.Context, chave string, b []byte) error {
	a.Lock()
	defer a.Unlock()
	if a.falha == nil {
		a.arquivos[chave] = b
	}
	return a.falha
}

func (a *armazem) Abrir(_ context.Context, chave string) (io.ReadCloser, error) {
	a.Lock()
	defer a.Unlock()
	if b, ok := a.arquivos[chave]; ok {
		return io.NopCloser(bytes.NewReader(b)), nil
	}
	return nil, regras.ErrNaoEncontrado
}

func (a *armazem) Apagar(_ context.Context, chave string) error {
	a.Lock()
	defer a.Unlock()
	delete(a.arquivos, chave)
	return nil
}

func umPNG(t *testing.T) string {
	t.Helper()
	var b bytes.Buffer
	if err := png.Encode(&b, image.NewGray(image.Rect(0, 0, 30, 20))); err != nil {
		t.Fatal(err)
	}
	return b.String()
}

func (c *cenario) logo() string {
	c.t.Helper()
	return c.pedir(dona, "GET", rotaDados, "", 200)["logo"].(string)
}

func TestQuemTrocaOLogo(t *testing.T) {
	c := cenarioAdmin(t)
	for _, metodo := range []string{"PUT", "DELETE"} {
		c.pedir("", metodo, rotaLogo, umPNG(t), 401)
		c.pedir(editor, metodo, rotaLogo, umPNG(t), 403)
		c.pedir(outroDon, metodo, rotaLogo, umPNG(t), 404)
	}
	if len(c.armazem.arquivos) != 0 || c.logo() != "" {
		t.Errorf("%d arquivos guardados por quem não podia", len(c.armazem.arquivos))
	}
}

func TestLogoDaLoja(t *testing.T) {
	c := cenarioAdmin(t)
	primeiro := c.pedir(dona, "PUT", rotaLogo, umPNG(t), 200)["logo"].(string)
	if primeiro == "" || c.logo() != primeiro {
		t.Errorf("logo = %q, enviado %q", c.logo(), primeiro)
	}

	// Qualquer pessoa vê, sem entrar.
	rec := httptest.NewRecorder()
	c.api.ServeHTTP(rec, httptest.NewRequest("GET", "/imagens/"+primeiro+"/400.jpg", nil))
	if rec.Code != 200 || rec.Header().Get("Content-Type") != "image/jpeg" || rec.Header().Get("X-Content-Type-Options") != "nosniff" || rec.Body.Len() == 0 {
		t.Errorf("imagem = %d, %v", rec.Code, rec.Header())
	}
	c.pedir("", "GET", "/imagens/outra/coisa.jpg", "", 404)

	// O novo substitui o anterior, que é apagado.
	segundo := c.pedir(dona, "PUT", rotaLogo, umPNG(t), 200)["logo"].(string)
	if segundo == primeiro || len(c.armazem.arquivos) != 1 {
		t.Errorf("logo = %q, %d arquivos", segundo, len(c.armazem.arquivos))
	}
	c.pedir("", "GET", "/imagens/"+primeiro+"/400.jpg", "", 404)

	// Uma recusa não perde o que já havia.
	c.pedir(dona, "PUT", rotaLogo, "não é imagem", 422)
	c.armazem.falha = errors.New("fora do ar")
	c.pedir(dona, "PUT", rotaLogo, umPNG(t), 422)
	if c.logo() != segundo || len(c.armazem.arquivos) != 1 {
		t.Error("o logo anterior se perdeu")
	}

	c.pedir(dona, "DELETE", rotaLogo, "", 204)
	c.pedir(dona, "DELETE", rotaLogo, "", 204) // já não tem
	if c.logo() != "" || len(c.armazem.arquivos) != 0 {
		t.Errorf("depois de tirar: %q, %d arquivos", c.logo(), len(c.armazem.arquivos))
	}
	if n := c.contar(`SELECT count(*) FROM auditoria WHERE acao = 'loja.mudou_logo' AND loja_id = '` + loja + `'`); n != 3 {
		t.Errorf("%d registros na auditoria, esperado 3", n)
	}
}
