package server

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"sync"
	"testing"

	"konkilojaslocais/backend/internal/banners"
)

const (
	rotaBanners      = "/lojas/" + loja + "/banners"
	rotaBannersOutra = "/lojas/" + outra + "/banners"
)

// cenarioBanners tem 2 banners no plano. Só a dona cuida deles: o editor não tem loja.editar.
func cenarioBanners(t *testing.T) *cenario {
	c := cenarioCampanhas(t)
	c.executar(`UPDATE planos SET limite_banners = 2`)
	return c
}

func banner(titulo string) string { return fmt.Sprintf(`{"titulo":%q,"texto":"Para já"}`, titulo) }

func (c *cenario) criarBanner(quem, rota, titulo string) string {
	c.t.Helper()
	id, _ := c.pedir(quem, "POST", rota, banner(titulo), 201)["id"].(string)
	return id
}

func (c *cenario) banners() (l banners.Lista) {
	c.t.Helper()
	if err := json.Unmarshal(c.tentar(dona, "GET", rotaBanners, "").Body.Bytes(), &l); err != nil {
		c.t.Fatal(err)
	}
	return l
}

// bannersNaLoja é o que o cliente vê: "título/texto/imagem".
func (c *cenario) bannersNaLoja(slug string) string {
	c.t.Helper()
	r := []string{}
	for _, x := range c.pedir("", "GET", "/vitrine/lojas/"+slug, "", 200)["banners"].([]any) {
		b := x.(map[string]any)
		r = append(r, fmt.Sprintf("%v/%v/%v", b["titulo"], b["texto"], b["imagem"]))
	}
	return strings.Join(r, ",")
}

func TestQuemCuidaDosBanners(t *testing.T) {
	c := cenarioBanners(t)
	id := c.criarBanner(dona, rotaBanners, "Chegou")
	c.pedir(dona, "PUT", rotaBanners+"/"+id+"/imagem", umPNG(t), 204)
	imagem, guardados := c.banners().Banners[0].Imagem, len(c.armazem.arquivos)
	for _, r := range [][3]string{
		{"GET", "", ""}, {"POST", "", banner("X")}, {"PUT", "/" + id, banner("X")}, {"PATCH", "/" + id, `{"ativo":false}`}, {"DELETE", "/" + id, ""},
		{"PUT", "/" + id + "/imagem", umPNG(t)}, {"DELETE", "/" + id + "/imagem", ""},
	} {
		c.pedir("", r[0], rotaBanners+r[1], r[2], 401)
		c.pedir(editor, r[0], rotaBanners+r[1], r[2], 403)
		c.pedir(outroDon, r[0], rotaBanners+r[1], r[2], 404)
		if r[1] != "" { // nem pela rota da própria loja
			c.pedir(outroDon, r[0], rotaBannersOutra+r[1], r[2], 404)
		}
	}
	c.pedir(dona, "POST", rotaBanners, banner(" "), 422)
	c.pedir(dona, "PUT", rotaBanners+"/"+id, banner(""), 422)
	c.pedir(dona, "PATCH", rotaBanners+"/"+id, `{}`, 422)
	c.pedir(dona, "PUT", rotaBanners+"/nada", banner("X"), 404)
	if l := c.banners(); *l.Limite != 2 || len(l.Banners) != 1 || l.Banners[0].Titulo != "Chegou" || !l.Banners[0].Ativo || l.Banners[0].Imagem != imagem {
		t.Errorf("banners = %+v", l)
	}
	if n := len(c.armazem.arquivos); n != guardados {
		t.Errorf("%d arquivos, antes %d", n, guardados)
	}
	if n := c.contar(`SELECT count(*) FROM auditoria WHERE acao LIKE 'banner.%'`); n != 2 {
		t.Errorf("%d registros na auditoria, esperado 2", n)
	}
}

func TestLimiteDeBanners(t *testing.T) {
	c := cenarioBanners(t)
	var g sync.WaitGroup
	for range 5 {
		g.Go(func() { c.tentar(dona, "POST", rotaBanners, banner("Oi")) })
	}
	g.Wait()
	l := c.banners()
	if len(l.Banners) != 2 {
		t.Fatalf("banners = %+v", l)
	}
	rota := rotaBanners + "/" + l.Banners[0].ID
	c.pedir(dona, "PATCH", rota, `{"ativo":false}`, 204)
	c.pedir(dona, "POST", rotaBanners, banner("Esconder não abre vaga"), 422)
	c.criarBanner(outroDon, rotaBannersOutra, "Da outra")
	c.pedir(dona, "DELETE", rota, "", 204)
	c.pedir(dona, "DELETE", rota, "", 404)
	c.criarBanner(dona, rotaBanners, "Novo")

	c.executar(`UPDATE planos SET limite_banners = 0; DELETE FROM banners`)
	c.pedir(dona, "POST", rotaBanners, banner("Sem plano"), 422)
	c.executar(`DELETE FROM licencas`)
	c.pedir(dona, "POST", rotaBanners, banner("Sem licença"), 422)
	if l := c.banners(); l.Limite != nil {
		t.Errorf("limite sem licença = %d", *l.Limite)
	}
}

func TestBannerNaVitrine(t *testing.T) {
	c := cenarioBanners(t)
	antigo := c.criarBanner(dona, rotaBanners, "Antigo")
	c.criarBanner(dona, rotaBanners, "Novo")
	confere := func(quando, quer string) {
		t.Helper()
		if x := c.bannersNaLoja("atelie-aurora"); x != quer {
			t.Errorf("%s = %q, esperado %q", quando, x, quer)
		}
	}
	confere("os dois", "Novo/Para já/,Antigo/Para já/")
	if x := c.bannersNaLoja("trilho"); x != "" {
		t.Errorf("em outra loja = %q", x)
	}
	rota := rotaBanners + "/" + antigo
	c.pedir(dona, "PATCH", rota, `{"ativo":false}`, 204)
	confere("escondido", "Novo/Para já/")
	c.pedir(dona, "PATCH", rota, `{"ativo":true}`, 204)
	c.pedir(dona, "PUT", rota, `{"titulo":"Mudou","texto":""}`, 204)
	confere("editado", "Novo/Para já/,Mudou//")
	c.executar(`UPDATE planos SET limite_banners = 0`)
	confere("fora do plano", "")
	c.executar(`UPDATE planos SET limite_banners = 1`)
	confere("com limite menor", "Novo/Para já/,Mudou//") // diminuir não tira nada do ar
}

func TestImagemDoBanner(t *testing.T) {
	c := cenarioBanners(t)
	id := c.criarBanner(dona, rotaBanners, "Chegou")
	rota, antes := rotaBanners+"/"+id+"/imagem", len(c.armazem.arquivos)
	c.pedir(dona, "PUT", rota, umPNG(t), 204)
	primeira, porImagem := c.banners().Banners[0].Imagem, len(c.armazem.arquivos)-antes
	if primeira == "" || porImagem < 1 || c.bannersNaLoja("atelie-aurora") != "Chegou/Para já/"+primeira {
		t.Fatalf("imagem = %q, %d arquivos", primeira, porImagem)
	}
	c.pedir("", "GET", "/imagens/"+primeira+"/1600.jpg", "", 200)

	// A nova substitui a anterior, que é apagada. Editar o texto não mexe nela.
	c.pedir(dona, "PUT", rota, umPNG(t), 204)
	segunda := c.banners().Banners[0].Imagem
	c.pedir(dona, "PUT", rotaBanners+"/"+id, banner("Outro"), 204)
	if segunda == primeira || c.banners().Banners[0].Imagem != segunda || len(c.armazem.arquivos) != antes+porImagem {
		t.Errorf("imagem = %q, %d arquivos", segunda, len(c.armazem.arquivos))
	}

	// Uma recusa não perde o que já havia, nem deixa arquivo solto.
	c.pedir(dona, "PUT", rota, "não é imagem", 422)
	c.pedir(dona, "PUT", rotaBanners+"/nada/imagem", umPNG(t), 404)
	c.armazem.falha = errors.New("fora do ar")
	c.pedir(dona, "PUT", rota, umPNG(t), 422)
	c.armazem.falha = nil
	if c.banners().Banners[0].Imagem != segunda || len(c.armazem.arquivos) != antes+porImagem {
		t.Error("a imagem anterior se perdeu, ou sobrou arquivo")
	}

	c.pedir(dona, "DELETE", rota, "", 204)
	c.pedir(dona, "DELETE", rota, "", 204) // já não tem
	if c.banners().Banners[0].Imagem != "" || len(c.armazem.arquivos) != antes {
		t.Errorf("depois de tirar: %d arquivos, antes %d", len(c.armazem.arquivos), antes)
	}
	c.pedir(dona, "PUT", rota, umPNG(t), 204)
	c.pedir(dona, "DELETE", rotaBanners+"/"+id, "", 204)
	if len(c.armazem.arquivos) != antes {
		t.Error("excluir o banner deixou a imagem")
	}
}

func TestBannersNoPlanoNoUsoENaCopia(t *testing.T) {
	c := cenarioBanners(t)
	rota := rotaPlanos + "/" + c.planos()[0].ID
	c.pedir(admin, "PATCH", rota, `{"limiteBanners":-1}`, 422)
	c.pedir(admin, "PATCH", rota, `{"limiteBanners":21}`, 422)
	c.pedir(admin, "PATCH", rota, `{"limiteBanners":7}`, 204)
	id := c.criarBanner(dona, rotaBanners, "Chegou")
	c.pedir(dona, "PUT", rotaBanners+"/"+id+"/imagem", umPNG(t), 204)
	c.criarBanner(dona, rotaBanners, "Sem imagem")
	alheio := c.criarBanner(outroDon, rotaBannersOutra, "Alheio")
	c.pedir(outroDon, "PUT", rotaBannersOutra+"/"+alheio+"/imagem", umPNG(t), 204)
	var usos []struct {
		Banners int
		Atual   struct{ LimiteBanners int }
	}
	c.listarComo(dona, "/eu/lojas", &usos)
	if len(usos) != 1 || usos[0].Banners != 2 || usos[0].Atual.LimiteBanners != 7 {
		t.Errorf("uso = %+v", usos)
	}

	caminho := "imagens/atelie-aurora/banners/" + id + ".jpg"
	z := c.baixar()
	if d := z["dados.json"]; !strings.Contains(d, `"titulo": "Chegou"`) || !strings.Contains(d, `"imagem": "`+caminho+`"`) || !strings.Contains(d, `"imagem": null`) || strings.Contains(d, "Alheio") {
		t.Error("a cópia não traz os banners da loja, ou traz os de outra")
	}
	if z[caminho] == "" {
		t.Error("a cópia não traz a imagem do banner")
	}

	minha, dela := c.banners().Banners[1].Imagem, c.texto(`SELECT imagem FROM banners WHERE id = '`+alheio+`'`)
	c.pedir(admin, "DELETE", rotaEmpresas+"/"+empresaA, "", 200)
	c.pedir("", "GET", "/imagens/"+minha+"/1600.jpg", "", 404)
	c.pedir("", "GET", "/imagens/"+dela+"/1600.jpg", "", 200)
	if n := c.contar(`SELECT count(*) FROM banners`); n != 1 {
		t.Errorf("%d banners, esperado só o da outra loja", n)
	}
}

func TestLancamento(t *testing.T) {
	c := cenarioBanners(t)
	marcado := strings.Replace(produto("Jaqueta", ""), `"disponivel":true`, `"disponivel":true,"lancamento":true`, 1)
	id := c.pedir(dona, "POST", rotaProdutos, marcado, 201)["id"].(string)
	if x := c.pedir(dona, "GET", rotaProdutos+"/"+id, "", 200)["lancamento"]; x != true {
		t.Errorf("criado como lançamento = %v", x)
	}
	c.executar(`UPDATE produtos SET publicado_ate = ` + hojeSQL + ` + 5, publicado_em = now() WHERE id = '` + id + `'`)
	confere := func(quer bool) {
		t.Helper()
		slug := c.texto(`SELECT slug FROM produtos WHERE id = '` + id + `'`)
		if x := c.pedir("", "GET", naPaginaDaLoja+"/produtos/"+slug, "", 200)["produto"].(map[string]any)["lancamento"]; x != quer {
			t.Errorf("na página do produto = %v, esperado %v", x, quer)
		}
		for _, x := range c.pedir("", "GET", naPaginaDaLoja+"/produtos", "", 200)["produtos"].([]any) {
			p := x.(map[string]any)
			if p["lancamento"] != (quer && p["slug"] == slug) {
				t.Errorf("%v na lista = %v", p["slug"], p["lancamento"])
			}
		}
	}
	confere(true)
	c.pedir(editor, "PUT", rotaProdutos+"/"+id, produto("Jaqueta", ""), 204)
	confere(false)
}
