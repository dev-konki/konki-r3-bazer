package server

import (
	"fmt"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"testing"
)

const (
	rotaPublicar = "/lojas/" + loja + "/vitrine/publicar"
	rotaTirar    = "/lojas/" + loja + "/vitrine/tirar"
	rotaConfig   = "/admin/configuracoes"
)

func ids(x ...string) string { return `{"ids":["` + strings.Join(x, `","`) + `"]}` }

// cenarioVitrine tem um plano com 2 vagas.
func cenarioVitrine(t *testing.T) *cenario {
	c := cenarioTags(t)
	c.executar(`UPDATE planos SET limite_produtos = 2`)
	return c
}

func (c *cenario) comFoto(nome string) string {
	c.t.Helper()
	id := c.criarProduto(nome, "")
	c.enviarFoto(id)
	return id
}

// publicar devolve "publicados renovados semFoto semVaga cedo".
func (c *cenario) publicar(x ...string) string {
	c.t.Helper()
	r := c.pedir(dona, "POST", rotaPublicar, ids(x...), 200)
	return fmt.Sprint(r["publicados"], r["renovados"], r["semFoto"], r["semVaga"], r["cedo"])
}

// situacao devolve "publicado diasRestantes podeRenovar".
func (c *cenario) situacao(id string) string {
	c.t.Helper()
	p := c.pedir(dona, "GET", rotaProdutos+"/"+id, "", 200)
	return fmt.Sprint(p["publicado"], " ", p["diasRestantes"], " ", p["podeRenovar"])
}

// faltam muda o fim do prazo para daqui a tantos dias, no fuso do Brasil.
func (c *cenario) faltam(id string, dias int) {
	c.t.Helper()
	c.executar(fmt.Sprintf(`UPDATE produtos SET publicado_ate = (now() AT TIME ZONE 'America/Sao_Paulo')::date + (%d) WHERE id = '%s'`, dias, id))
}

func TestQuemPublica(t *testing.T) {
	c := cenarioVitrine(t)
	id := c.comFoto("A")
	for _, rota := range []string{rotaPublicar, rotaTirar} {
		c.pedir("", "POST", rota, ids(id), 401)
		c.pedir(editor, "POST", rota, ids(id), 403) // edita, mas não publica
		c.pedir(outroDon, "POST", rota, ids(id), 404)
		// Pela rota da própria loja, o produto não existe.
		c.pedir(outroDon, "POST", strings.Replace(rota, loja, outra, 1), ids(id), 422)
		c.pedir(dona, "POST", rota, ids("nao-existe"), 422)
		c.pedir(dona, "POST", rota, `{"ids":[]}`, 422)
		c.pedir(dona, "POST", rota, ids(slices.Repeat([]string{id}, 101)...), 422)
	}
	if s := c.situacao(id); s != "false <nil> false" {
		t.Errorf("situação = %s", s)
	}
}

func TestPublicarETirar(t *testing.T) {
	c := cenarioVitrine(t)
	a, b, d, semFoto := c.comFoto("A"), c.comFoto("B"), c.comFoto("D"), c.criarProduto("Sem foto", "")
	// Duas vagas: a ordem pedida decide, e o repetido conta uma vez.
	if r := c.publicar(semFoto, a, a, b, d); r != "2 0 1 1 0" {
		t.Errorf("resultado = %s", r)
	}
	if s := c.situacao(a); s != "true 60 false" {
		t.Errorf("publicado = %s", s)
	}
	if s := c.situacao(d); s != "false <nil> false" {
		t.Errorf("sem vaga = %s", s)
	}
	p := c.pedir(dona, "GET", rotaProdutos, "", 200)
	if p["publicados"] != 2.0 || p["limite"] != 2.0 || p["vencendo"] != 0.0 {
		t.Errorf("uso = %v de %v, %v vencendo", p["publicados"], p["limite"], p["vencendo"])
	}
	// Tirar libera a vaga.
	if r := c.pedir(dona, "POST", rotaTirar, ids(a, d), 200); r["tirados"] != 1.0 {
		t.Errorf("tirados = %v", r)
	}
	if r := c.publicar(d); r != "1 0 0 0 0" {
		t.Errorf("com a vaga livre = %s", r)
	}
	if n := c.contar(`SELECT count(*) FROM auditoria WHERE acao IN ('produto.publicou', 'produto.tirou_da_vitrine')`); n != 4 {
		t.Errorf("%d na auditoria, esperado 4", n)
	}
}

func TestPrazoNaVitrine(t *testing.T) {
	c := cenarioVitrine(t)
	a, b, d := c.comFoto("A"), c.comFoto("B"), c.comFoto("D")
	c.publicar(a, b)
	for dias, quer := range map[int]string{8: "true 8 false", 7: "true 7 true", 0: "true 0 true", -1: "false -1 false"} {
		if c.faltam(a, dias); c.situacao(a) != quer {
			t.Errorf("a %d dias = %s, esperado %s", dias, c.situacao(a), quer)
		}
	}
	c.faltam(a, -1)
	// Encerrado, sai sozinho, libera a vaga e aparece no filtro dele.
	if r := c.publicar(d); r != "1 0 0 0 0" {
		t.Errorf("na vaga do encerrado = %s", r)
	}
	for filtro, quer := range map[string][]string{"publicados": {"D", "B"}, "encerrados": {"A"}, "rascunhos": nil, "vencendo": nil} {
		if n := c.nomesDosProdutos("?situacao=" + filtro); !slices.Equal(n, quer) {
			t.Errorf("%s = %v", filtro, n)
		}
	}
	if r := c.publicar(a); r != "0 0 0 1 0" {
		t.Errorf("encerrado sem vaga = %s", r)
	}
	// Renovar não gasta vaga, mas só nos últimos dias.
	c.faltam(b, 7)
	if n := c.nomesDosProdutos("?situacao=vencendo"); !slices.Equal(n, []string{"B"}) {
		t.Errorf("vencendo = %v", n)
	}
	if r := c.publicar(b, d); r != "0 1 0 0 1" || c.situacao(b) != "true 60 false" {
		t.Errorf("renovação = %s, %s", r, c.situacao(b))
	}
	// Editar não estende.
	c.faltam(b, 20)
	c.pedir(dona, "PUT", rotaProdutos+"/"+b, produto("B novo", ""), 204)
	if s := c.situacao(b); s != "true 20 false" {
		t.Errorf("depois de editar = %s", s)
	}
}

func TestPublicarSemLicenca(t *testing.T) {
	c := cenarioVitrine(t)
	a, b := c.comFoto("A"), c.comFoto("B")
	c.publicar(a)
	c.executar(semLicencaSQL)
	c.pedir(dona, "POST", rotaPublicar, ids(b), 422)
	if p := c.pedir(dona, "GET", rotaProdutos, "", 200); p["limite"] != nil {
		t.Errorf("limite = %v", p["limite"])
	}
	c.pedir(dona, "POST", rotaTirar, ids(a), 200)
}

func TestUltimaVagaNaoSaiDuasVezes(t *testing.T) {
	c := cenarioVitrine(t)
	c.publicar(c.comFoto("A"))
	x := []string{c.comFoto("B"), c.comFoto("C"), c.comFoto("D")}
	var g sync.WaitGroup
	for _, id := range x {
		g.Go(func() {
			// Editar ao mesmo tempo não pode travar quem publica.
			for _, r := range [][3]string{{"PUT", rotaProdutos + "/" + id, produto("Novo", "")}, {"POST", rotaPublicar, ids(id)}} {
				req := httptest.NewRequest(r[0], r[1], strings.NewReader(r[2]))
				req.Header.Set("Authorization", "Bearer "+dona)
				rec := httptest.NewRecorder()
				if c.api.ServeHTTP(rec, req); rec.Code >= 300 {
					t.Errorf("%s = %d: %s", r[1], rec.Code, rec.Body)
				}
			}
		})
	}
	g.Wait()
	if n := c.contar(`SELECT count(*) FROM produtos WHERE publicado_ate IS NOT NULL`); n != 2 {
		t.Errorf("%d publicados com 2 vagas", n)
	}
}

func TestPublicadoNaoFicaSemFoto(t *testing.T) {
	c := cenarioVitrine(t)
	id := c.criarProduto("A", "")
	foto := c.enviarFoto(id)
	c.publicar(id)
	rota := rotaProdutos + "/" + id + "/fotos/"
	c.pedir(dona, "DELETE", rota+foto, "", 422)
	c.enviarFoto(id)
	c.pedir(dona, "DELETE", rota+foto, "", 204)
	c.pedir(dona, "POST", rotaTirar, ids(id), 200)
	c.pedir(dona, "DELETE", rota+strings.TrimSuffix(c.fotos(id)[0], ":"), "", 204)
}

func TestPrazoDaPlataforma(t *testing.T) {
	c := cenarioVitrine(t)
	for _, r := range [][2]string{{"GET", ""}, {"PUT", `{"diasPublicacao":30,"diasTolerancia":7,"cidade":"Campinas","uf":"sp"}`}} {
		c.pedir("", r[0], rotaConfig, r[1], 401)
		c.pedir(dona, r[0], rotaConfig, r[1], 403)
	}
	a, b := c.comFoto("A"), c.comFoto("B")
	c.publicar(a)
	for _, dias := range []string{"14", "366", "0"} {
		c.pedir(admin, "PUT", rotaConfig, `{"diasPublicacao":`+dias+`,"diasTolerancia":7,"cidade":"Campinas","uf":"SP"}`, 422)
	}
	c.pedir(admin, "PUT", rotaConfig, `{"diasPublicacao":30,"diasTolerancia":7,"cidade":"Campinas","uf":"sp"}`, 204)
	c.pedir(admin, "PUT", rotaConfig, `{"diasPublicacao":30,"diasTolerancia":7,"cidade":"Campinas","uf":"sp"}`, 204)
	if x := c.pedir(admin, "GET", rotaConfig, "", 200); x["diasPublicacao"] != 30.0 || x["cidade"] != "Campinas" || x["uf"] != "SP" {
		t.Errorf("configurações = %v", x)
	}
	// Quem já estava na vitrine mantém a data.
	if c.publicar(b); c.situacao(a) != "true 60 false" || c.situacao(b) != "true 30 false" {
		t.Errorf("antes = %s, depois = %s", c.situacao(a), c.situacao(b))
	}
	if n := c.contar(`SELECT count(*) FROM auditoria WHERE acao = 'configuracao.mudou'`); n != 1 {
		t.Errorf("%d na auditoria, esperado 1", n)
	}
}
