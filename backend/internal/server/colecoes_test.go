package server

import (
	"encoding/json"
	"fmt"
	"strings"
	"sync"
	"testing"

	"konkilojaslocais/backend/internal/colecoes"
)

const (
	rotaColecoes      = "/lojas/" + loja + "/colecoes"
	rotaColecoesOutra = "/lojas/" + outra + "/colecoes"
)

// cenarioColecoes tem 2 coleções no plano. O editor edita produtos; a vendedora só os publica.
func cenarioColecoes(t *testing.T) *cenario {
	c := cenarioCampanhas(t)
	c.executar(`UPDATE planos SET limite_colecoes = 2`)
	return c
}

func colecao(nome string, produtos ...string) string {
	b, _ := json.Marshal(map[string]any{"nome": nome, "descricao": "Para já", "produtos": append([]string{}, produtos...)})
	return string(b)
}

func (c *cenario) criarColecao(quem, rota, corpo string) string {
	c.t.Helper()
	id, _ := c.pedir(quem, "POST", rota, corpo, 201)["id"].(string)
	return id
}

func (c *cenario) colecoes() (l colecoes.Lista) {
	c.t.Helper()
	if err := json.Unmarshal(c.tentar(editor, "GET", rotaColecoes, "").Body.Bytes(), &l); err != nil {
		c.t.Fatal(err)
	}
	return l
}

func (c *cenario) nomesDasColecoes(caminho string) string {
	c.t.Helper()
	return strings.Join(nomesEm(c.pedir("", "GET", caminho, "", 200)["colecoes"]), ",")
}

func TestQuemCuidaDasColecoes(t *testing.T) {
	c := cenarioColecoes(t)
	saia, camisa := c.produtoID("saia"), c.produtoID("camisa")
	id := c.criarColecao(editor, rotaColecoes, colecao("Verão", saia))
	for _, r := range [][3]string{
		{"GET", "", ""}, {"GET", "/produtos", ""}, {"POST", "", colecao("X", saia)}, {"PUT", "/" + id, colecao("X", saia)}, {"PATCH", "/" + id, `{"publica":false}`}, {"DELETE", "/" + id, ""},
	} {
		c.pedir("", r[0], rotaColecoes+r[1], r[2], 401)
		c.pedir(vendedora, r[0], rotaColecoes+r[1], r[2], 403)
		c.pedir(outroDon, r[0], rotaColecoes+r[1], r[2], 404)
	}
	// Nem pela rota da própria loja se chega à coleção, ou aos produtos, de outra.
	c.pedir(outroDon, "PUT", rotaColecoesOutra+"/"+id, colecao("Minha", camisa), 404)
	c.pedir(outroDon, "PATCH", rotaColecoesOutra+"/"+id, `{"publica":false}`, 404)
	c.pedir(outroDon, "DELETE", rotaColecoesOutra+"/"+id, "", 404)
	c.pedir(editor, "POST", rotaColecoes, colecao("Camisas", saia, camisa), 422)
	c.pedir(editor, "PUT", rotaColecoes+"/"+id, colecao("Camisas", camisa), 422)
	c.pedir(editor, "PATCH", rotaColecoes+"/"+id, `{}`, 422)
	c.pedir(editor, "PUT", rotaColecoes+"/nada", colecao("X", saia), 404)
	if l := c.colecoes(); *l.Limite != 2 || len(l.Colecoes) != 1 || l.Colecoes[0].Nome != "Verão" || !l.Colecoes[0].Publica || len(l.Colecoes[0].Escolhidos) != 1 || l.Colecoes[0].Escolhidos[0].Nome != "Saia" {
		t.Errorf("coleções = %+v", l)
	}
	if n := c.contar(`SELECT count(*) FROM auditoria WHERE acao LIKE 'colecao.%'`); n != 1 {
		t.Errorf("%d registros na auditoria, esperado 1", n)
	}
}

func TestLimiteDeColecoes(t *testing.T) {
	c := cenarioColecoes(t)
	saia := c.produtoID("saia")
	var g sync.WaitGroup
	for range 5 {
		g.Go(func() { c.tentar(editor, "POST", rotaColecoes, colecao("Verão", saia)) })
	}
	g.Wait()
	l := c.colecoes()
	if len(l.Colecoes) != 2 || l.Colecoes[0].Slug != "verao-2" || l.Colecoes[1].Slug != "verao" {
		t.Fatalf("coleções = %+v", l)
	}
	rota := rotaColecoes + "/" + l.Colecoes[0].ID
	c.pedir(editor, "PATCH", rota, `{"publica":false}`, 204)
	c.pedir(editor, "POST", rotaColecoes, colecao("Esconder não abre vaga", saia), 422)
	c.criarColecao(outroDon, rotaColecoesOutra, colecao("Verão", c.produtoID("camisa")))
	c.pedir(editor, "DELETE", rota, "", 204)
	c.pedir(editor, "DELETE", rota, "", 404)
	c.criarColecao(editor, rotaColecoes, colecao("!!!", saia))
	if x := c.colecoes().Colecoes[0].Slug; x != "colecao" {
		t.Errorf("endereço sem letras = %s", x)
	}

	c.executar(`UPDATE planos SET limite_colecoes = 0; DELETE FROM colecoes`)
	c.pedir(editor, "POST", rotaColecoes, colecao("Sem plano", saia), 422)
	c.executar(`DELETE FROM licencas`)
	c.pedir(editor, "POST", rotaColecoes, colecao("Sem licença", saia), 422)
	if l := c.colecoes(); l.Limite != nil {
		t.Errorf("limite sem licença = %d", *l.Limite)
	}
}

func TestColecaoNaVitrine(t *testing.T) {
	c := cenarioColecoes(t)
	vestido, saia := c.produtoID("vestido-midi"), c.produtoID("saia")
	c.executar(`INSERT INTO produto_imagens (produto_id, arquivo, ordem) VALUES ('` + vestido + `', 'foto', 1)`)
	id := c.criarColecao(editor, rotaColecoes, colecao("Verão", vestido, saia))
	rota, pagina := rotaColecoes+"/"+id, naPaginaDaLoja+"/colecoes/verao"
	mostra := func(quando string, quer bool) {
		t.Helper()
		nomes, status := "", 404
		if quer {
			nomes, status = "Verão", 200
		}
		if x, y := c.nomesDasColecoes(naPaginaDaLoja), c.nomesDasColecoes("/vitrine/inicio"); x != nomes || y != nomes {
			t.Errorf("%s: na loja = %q, no início = %q", quando, x, y)
		}
		c.pedir("", "GET", pagina, "", status)
	}
	mostra("nova", true)
	x := c.pedir("", "GET", naPaginaDaLoja, "", 200)["colecoes"].([]any)[0].(map[string]any)
	if fmt.Sprintln(x["slug"], x["descricao"], x["fotos"], x["produtos"], x["loja"], x["nomeLoja"]) != "verao Para já [foto] 2 atelie-aurora Ateliê Aurora\n" {
		t.Errorf("cartão = %v", x)
	}
	p := c.pedir("", "GET", pagina, "", 200)
	if p["titulo"] != "Verão" || p["texto"] != "Para já" || p["loja"] != "Ateliê Aurora" || p["fim"] != "" || p["total"] != 2.0 || fmt.Sprint(nomesEm(p["produtos"])) != "[Vestido Midi Saia]" {
		t.Errorf("página = %v", p)
	}
	c.pedir("", "GET", "/vitrine/lojas/trilho/colecoes/verao", "", 404)
	if n := c.nomesDasColecoes("/vitrine/lojas/trilho"); n != "" {
		t.Errorf("em outra loja = %s", n)
	}

	c.pedir(editor, "PATCH", rota, `{"publica":false}`, 204)
	mostra("escondida", false)
	c.pedir(editor, "PATCH", rota, `{"publica":true}`, 204)
	c.executar(`UPDATE planos SET limite_colecoes = 0`)
	mostra("fora do plano", false)
	c.executar(`UPDATE planos SET limite_colecoes = 2; UPDATE lojas SET exibir = false WHERE id = '` + loja + `'`)
	if n := c.nomesDasColecoes("/vitrine/inicio"); n != "" {
		t.Errorf("de loja escondida = %s", n)
	}
	c.pedir("", "GET", pagina, "", 404)
	c.executar(`UPDATE lojas SET exibir = true`)

	// O nome muda, o link continua. Sem produto na vitrine, só o link abre.
	c.pedir(editor, "PUT", rota, colecao("Inverno", vestido), 204)
	c.executar(`UPDATE produtos SET publicado_ate = NULL WHERE slug = 'vestido-midi'`)
	if n := c.nomesDasColecoes(naPaginaDaLoja) + c.nomesDasColecoes("/vitrine/inicio"); n != "" {
		t.Errorf("sem produtos = %s", n)
	}
	if p := c.pedir("", "GET", pagina, "", 200); p["titulo"] != "Inverno" || p["total"] != 0.0 {
		t.Errorf("sem produtos = %v", p)
	}
}

func TestColecoesNoInicio(t *testing.T) {
	c := cenarioColecoes(t)
	c.criarColecao(editor, rotaColecoes, colecao("Antiga", c.produtoID("saia")))
	c.criarColecao(outroDon, rotaColecoesOutra, colecao("Camisas", c.produtoID("camisa")))
	c.criarColecao(editor, rotaColecoes, colecao("Nova", c.produtoID("saia")))
	if n := c.nomesDasColecoes("/vitrine/inicio"); n != "Nova,Camisas" { // uma por loja
		t.Errorf("no início = %s", n)
	}
	if n := c.nomesDasColecoes(naPaginaDaLoja); n != "Nova,Antiga" {
		t.Errorf("na loja = %s", n)
	}
}

func TestColecoesNoPlanoNoUsoENaCopia(t *testing.T) {
	c := cenarioColecoes(t)
	rota := rotaPlanos + "/" + c.planos()[0].ID
	c.pedir(admin, "PATCH", rota, `{"limiteColecoes":-1}`, 422)
	c.pedir(admin, "PATCH", rota, `{"limiteColecoes":7}`, 204)
	c.criarColecao(editor, rotaColecoes, colecao("Verão", c.produtoID("saia")))
	c.criarColecao(outroDon, rotaColecoesOutra, colecao("Alheia", c.produtoID("camisa")))
	var usos []struct {
		Colecoes int
		Atual    struct{ LimiteColecoes int }
	}
	c.listarComo(dona, "/eu/lojas", &usos)
	if len(usos) != 1 || usos[0].Colecoes != 1 || usos[0].Atual.LimiteColecoes != 7 {
		t.Errorf("uso = %+v", usos)
	}
	if d := c.baixar()["dados.json"]; !strings.Contains(d, `"nome": "Verão"`) || strings.Contains(d, "Alheia") {
		t.Error("a cópia não traz as coleções da loja, ou traz as de outra")
	}
	c.pedir(admin, "DELETE", rotaEmpresas+"/"+empresaA, "", 200)
	if n := c.contar(`SELECT (SELECT count(*) FROM colecoes) * 10 + (SELECT count(*) FROM colecao_produtos)`); n != 11 {
		t.Errorf("sobrou %d, esperado só a da outra loja", n)
	}
}
