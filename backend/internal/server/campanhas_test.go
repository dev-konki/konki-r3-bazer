package server

import (
	"encoding/json"
	"fmt"
	"strings"
	"sync"
	"testing"

	"konkilojaslocais/backend/internal/campanhas"
)

const (
	rotaCampanhas      = "/lojas/" + loja + "/campanhas"
	rotaCampanhasOutra = "/lojas/" + outra + "/campanhas"
	rotaCampanhasAdmin = "/admin/campanhas"
	naPaginaDaLoja     = "/vitrine/lojas/atelie-aurora"
)

// cenarioCampanhas tem 2 campanhas no plano e nenhum cupom. A vendedora só publica produtos.
func cenarioCampanhas(t *testing.T) *cenario {
	c := cenarioCupons(t)
	c.executar(`UPDATE planos SET limite_campanhas = 2, limite_cupons = 0, limite_produtos = 50;
		UPDATE loja_usuarios SET permissoes = '{produtos.publicar}' WHERE usuario_id = '` + vendedora + `'`)
	return c
}

func (c *cenario) dia(n int) string {
	c.t.Helper()
	return c.texto(fmt.Sprintf(`SELECT %s + (%d)`, hojeSQL, n))
}

func (c *cenario) campanha(titulo string, de, ate int, produtos ...string) string {
	c.t.Helper()
	ids, _ := json.Marshal(append([]string{}, produtos...))
	return fmt.Sprintf(`{"titulo":%q,"texto":"Vem ver","inicio":%q,"fim":%q,"produtos":%s}`, titulo, c.dia(de), c.dia(ate), ids)
}

func (c *cenario) campanhaDoSite(titulo, espaco string, maximo, de, ate int) string {
	c.t.Helper()
	return fmt.Sprintf(`{"titulo":%q,"texto":"Das lojas","inicio":%q,"fim":%q,"espaco":%q,"maximoPorLoja":%d}`, titulo, c.dia(de), c.dia(ate), espaco, maximo)
}

func (c *cenario) criarCampanha(quem, rota, corpo string) string {
	c.t.Helper()
	id, _ := c.pedir(quem, "POST", rota, corpo, 201)["id"].(string)
	return id
}

func (c *cenario) campanhas(quem, rota string) (l campanhas.Lista) {
	c.t.Helper()
	if err := json.Unmarshal(c.tentar(quem, "GET", rota, "").Body.Bytes(), &l); err != nil {
		c.t.Fatal(err)
	}
	return l
}

func (c *cenario) consulta() (q campanhas.Consulta) {
	c.t.Helper()
	if err := json.Unmarshal(c.tentar(admin, "GET", rotaCampanhasAdmin, "").Body.Bytes(), &q); err != nil {
		c.t.Fatal(err)
	}
	return q
}

func indicar(ids ...string) string {
	b, _ := json.Marshal(map[string]any{"produtos": append([]string{}, ids...)})
	return string(b)
}

// faixas junta os títulos de um campo da resposta pública.
func (c *cenario) faixas(caminho, campo string) string {
	c.t.Helper()
	var r []string
	for _, x := range c.pedir("", "GET", caminho, "", 200)[campo].([]any) {
		r = append(r, x.(map[string]any)["titulo"].(string))
	}
	return strings.Join(r, ",")
}

func TestQuemCuidaDasCampanhas(t *testing.T) {
	c := cenarioCampanhas(t)
	saia := c.produtoID("saia")
	corpo := c.campanha("Verão", 0, 5, saia)
	id := c.criarCampanha(vendedora, rotaCampanhas, corpo)
	site := c.criarCampanha(admin, rotaCampanhasAdmin, c.campanhaDoSite("Festas", "busca", 2, 0, 5))
	for _, r := range [][3]string{
		{"GET", "", ""}, {"GET", "/produtos", ""}, {"POST", "", corpo}, {"PUT", "/" + id, corpo}, {"PATCH", "/" + id, `{"ativa":false}`},
		{"DELETE", "/" + id, ""}, {"PUT", "/" + site + "/produtos", indicar(saia)},
	} {
		c.pedir("", r[0], rotaCampanhas+r[1], r[2], 401)
		c.pedir(editor, r[0], rotaCampanhas+r[1], r[2], 403)
		c.pedir(outroDon, r[0], rotaCampanhas+r[1], r[2], 404)
	}
	for _, r := range [][3]string{{"GET", "", ""}, {"POST", "", c.campanhaDoSite("X", "busca", 1, 0, 1)}, {"PUT", "/" + site, c.campanhaDoSite("X", "busca", 1, 0, 1)}, {"PATCH", "/" + site, `{"ativa":false}`}, {"DELETE", "/" + site, ""}} {
		c.pedir("", r[0], rotaCampanhasAdmin+r[1], r[2], 401)
		c.pedir(dona, r[0], rotaCampanhasAdmin+r[1], r[2], 403)
	}
	// Cada rota só chega às campanhas dela.
	camisa := c.produtoID("camisa")
	for _, alvo := range []string{rotaCampanhasOutra + "/" + id, rotaCampanhasOutra + "/" + site} {
		c.pedir(outroDon, "PUT", alvo, c.campanha("Minha", 0, 5, camisa), 404)
		c.pedir(outroDon, "PATCH", alvo, `{"ativa":false}`, 404)
		c.pedir(outroDon, "DELETE", alvo, "", 404)
	}
	c.pedir(admin, "PUT", rotaCampanhasAdmin+"/"+id, c.campanhaDoSite("X", "busca", 1, 0, 1), 404)
	c.pedir(admin, "DELETE", rotaCampanhasAdmin+"/"+id, "", 404)
	c.pedir(vendedora, "PUT", rotaCampanhas+"/"+id+"/produtos", indicar(saia), 404) // não é do site
	c.pedir(vendedora, "PATCH", rotaCampanhas+"/"+id, `{}`, 422)
	// Nem aos produtos das outras.
	c.pedir(vendedora, "POST", rotaCampanhas, c.campanha("Camisas", 0, 5, saia, camisa), 422)
	c.pedir(vendedora, "PUT", rotaCampanhas+"/"+id, c.campanha("Camisas", 0, 5, camisa), 422)
	c.pedir(vendedora, "PUT", rotaCampanhas+"/"+site+"/produtos", indicar(camisa), 422)
	if l := c.campanhas(vendedora, rotaCampanhas); len(l.Campanhas) != 1 || l.Campanhas[0].Titulo != "Verão" || len(l.Campanhas[0].Escolhidos) != 1 {
		t.Errorf("campanhas = %+v", l.Campanhas)
	}
	var opcoes []struct{ Nome string }
	c.listarComo(vendedora, rotaCampanhas+"/produtos?busca=mid", &opcoes)
	if fmt.Sprint(opcoes) != "[{Vestido Midi}]" {
		t.Errorf("opções = %v", opcoes)
	}
}

func TestCampanhaDaLojaNaVitrine(t *testing.T) {
	c := cenarioCampanhas(t)
	vestido, saia := c.produtoID("vestido-midi"), c.produtoID("saia")
	c.executar(`INSERT INTO produto_imagens (produto_id, arquivo, ordem) VALUES ('` + vestido + `', 'foto', 1)`)
	id := c.criarCampanha(vendedora, rotaCampanhas, c.campanha("Verão!", 0, 5, vestido, saia))
	rota, pagina := rotaCampanhas+"/"+id, naPaginaDaLoja+"/campanhas/verao"
	mostra := func(quando string, quer bool) {
		t.Helper()
		titulos, status := "", 404
		if quer {
			titulos, status = "Verão!", 200
		}
		if x := c.faixas(naPaginaDaLoja, "campanhas"); x != titulos {
			t.Errorf("%s: na loja = %q", quando, x)
		}
		c.pedir("", "GET", pagina, "", status)
	}
	mostra("no ar", true)
	p := c.pedir("", "GET", pagina, "", 200)
	if p["titulo"] != "Verão!" || p["texto"] != "Vem ver" || p["loja"] != "Ateliê Aurora" || p["fim"] != c.dia(5) || p["total"] != 2.0 ||
		fmt.Sprint(nomesEm(p["produtos"])) != "[Vestido Midi Saia]" {
		t.Errorf("página = %v", p)
	}
	if f := c.pedir("", "GET", naPaginaDaLoja, "", 200)["campanhas"].([]any)[0].(map[string]any); f["slug"] != "verao" || fmt.Sprint(f["fotos"]) != "[foto]" {
		t.Errorf("faixa = %v", f)
	}
	if n := nomesEm(c.pedir("", "GET", pagina+"?pagina=2", "", 200)["produtos"]); len(n) != 0 {
		t.Errorf("segunda página = %v", n)
	}

	// Não aparece no resto do site, nem com o endereço de outra loja.
	if x := c.faixas("/vitrine/inicio", "noTopo") + c.faixas("/vitrine/inicio", "noMeio") + c.faixas("/vitrine/filtros", "campanhas") + c.faixas("/vitrine/lojas/trilho", "campanhas"); x != "" {
		t.Errorf("fora da loja = %q", x)
	}
	c.pedir("", "GET", "/vitrine/campanhas/verao", "", 404)
	c.pedir("", "GET", "/vitrine/lojas/trilho/campanhas/verao", "", 404)

	c.pedir(vendedora, "PATCH", rota, `{"ativa":false}`, 204)
	mostra("pausada", false)
	c.pedir(vendedora, "PATCH", rota, `{"ativa":true}`, 204)
	c.executar(`UPDATE planos SET limite_campanhas = 0`)
	mostra("fora do plano", false)
	c.executar(`UPDATE planos SET limite_campanhas = 2; UPDATE campanhas SET inicio = inicio + 1`)
	mostra("antes do começo", false)
	c.executar(`UPDATE campanhas SET inicio = inicio - 5, fim = ` + hojeSQL)
	mostra("no último dia", true)
	c.executar(`UPDATE campanhas SET fim = fim - 1`)
	mostra("depois do fim", false)
	c.executar(`UPDATE campanhas SET fim = fim + 5; UPDATE lojas SET exibir = false WHERE id = '` + loja + `'`)
	c.pedir("", "GET", pagina, "", 404)
	c.executar(`UPDATE lojas SET exibir = true`)

	// Sem produto na vitrine, ninguém é convidado, mas o link divulgado continua abrindo.
	c.executar(`UPDATE produtos SET publicado_ate = NULL WHERE slug = 'vestido-midi'`)
	mostra("só com a saia", true)
	c.pedir(vendedora, "PUT", rota, c.campanha("Verão!", 0, 5, vestido), 204)
	if x := c.faixas(naPaginaDaLoja, "campanhas"); x != "" {
		t.Errorf("sem produtos = %q", x)
	}
	if p := c.pedir("", "GET", pagina, "", 200); p["total"] != 0.0 {
		t.Errorf("sem produtos = %v", p)
	}
	if l := c.campanhas(vendedora, rotaCampanhas).Campanhas[0]; l.Situacao != "noAr" || l.Escolhidos[0].Publicado {
		t.Errorf("no painel = %+v", l)
	}
	c.pedir(vendedora, "DELETE", rota, "", 204)
	c.pedir("", "GET", pagina, "", 404)
	if n := c.contar(`SELECT count(*) FROM auditoria WHERE acao LIKE 'campanha.%' AND loja_id = '` + loja + `'`); n != 5 {
		t.Errorf("%d registros na auditoria, esperado 5", n)
	}
}

func TestMenuDeCampanhas(t *testing.T) {
	c := cenarioCampanhas(t)
	c.executar(`UPDATE licencas SET fim = fim + 200, periodo_meses = 12`)
	saia := c.produtoID("saia")
	quer := func(quando, titulos string) {
		t.Helper()
		if x := c.faixas("/vitrine/campanhas", "campanhas"); x != titulos {
			t.Errorf("%s: %q, esperado %q", quando, x, titulos)
		}
	}
	quer("sem campanhas", "")
	c.criarCampanha(vendedora, rotaCampanhas, c.campanha("Da loja", 0, 5, saia))
	quer("só da loja", "")

	for _, espaco := range []string{"inicio-topo", "inicio-meio", "busca"} {
		id := c.criarCampanha(admin, rotaCampanhasAdmin, c.campanhaDoSite(espaco, espaco, 1, 0, 5))
		quer(espaco+" sem produtos", "")
		c.pedir(vendedora, "PUT", rotaCampanhas+"/"+id+"/produtos", indicar(saia), 204)
		quer("no ar", espaco)
		c.pedir(admin, "PATCH", rotaCampanhasAdmin+"/"+id, `{"ativa":false}`, 204)
		quer("pausada", "")
		c.pedir(admin, "PATCH", rotaCampanhasAdmin+"/"+id, `{"ativa":true}`, 204)
		c.executar(`UPDATE campanhas SET inicio = inicio + 1 WHERE id = '` + id + `'`)
		quer("antes do começo", "")
		c.executar(`UPDATE campanhas SET inicio = inicio - 9, fim = fim - 6 WHERE id = '` + id + `'`)
		quer("depois do fim", "")
	}
}

func TestEnderecoDaCampanha(t *testing.T) {
	c := cenarioCampanhas(t)
	c.executar(`UPDATE planos SET limite_campanhas = 9`)
	saia := c.produtoID("saia")
	endereco := func(id string) string { return c.texto(`SELECT slug FROM campanhas WHERE id = '` + id + `'`) }
	quer := func(id, x string) {
		t.Helper()
		if e := endereco(id); e != x {
			t.Errorf("endereço = %q, esperado %q", e, x)
		}
	}
	noAr := c.criarCampanha(vendedora, rotaCampanhas, c.campanha("Verão", 0, 5, saia))
	agendada := c.criarCampanha(vendedora, rotaCampanhas, c.campanha("Verao", 2, 5, saia))
	quer(noAr, "verao")
	quer(agendada, "verao-2")
	quer(c.criarCampanha(outroDon, rotaCampanhasOutra, c.campanha("Verão", 0, 5, c.produtoID("camisa"))), "verao") // cada loja tem os seus
	quer(c.criarCampanha(admin, rotaCampanhasAdmin, c.campanhaDoSite("Verão", "busca", 1, 0, 5)), "verao")
	quer(c.criarCampanha(admin, rotaCampanhasAdmin, c.campanhaDoSite("Verão", "busca", 1, 0, 5)), "verao-2")
	quer(c.criarCampanha(vendedora, rotaCampanhas, c.campanha("!!!", 0, 5, saia)), "campanha")

	c.pedir(vendedora, "PUT", rotaCampanhas+"/"+noAr, c.campanha("Inverno", 0, 5, saia), 204)
	quer(noAr, "verao") // o link já pode ter sido divulgado
	c.pedir(vendedora, "PUT", rotaCampanhas+"/"+agendada, c.campanha("Inverno", 2, 5, saia), 204)
	quer(agendada, "inverno")
}

func TestLimiteDeCampanhas(t *testing.T) {
	c := cenarioCampanhas(t)
	saia := c.produtoID("saia")
	id := c.criarCampanha(vendedora, rotaCampanhas, c.campanha("Uma", 0, 5, saia))
	var g sync.WaitGroup
	for range 5 {
		corpo := c.campanha("Outra", 3, 5, saia)
		g.Go(func() { c.tentar(vendedora, "POST", rotaCampanhas, corpo) })
	}
	g.Wait()
	if l := c.campanhas(vendedora, rotaCampanhas); l.EmUso != 2 || *l.Limite != 2 || len(l.Campanhas) != 2 {
		t.Errorf("em uso = %+v", l)
	}
	c.pedir(vendedora, "PATCH", rotaCampanhas+"/"+id, `{"ativa":false}`, 204)
	c.pedir(vendedora, "POST", rotaCampanhas, c.campanha("Pausar não abre vaga", 0, 5, saia), 422)
	c.criarCampanha(outroDon, rotaCampanhasOutra, c.campanha("De outra loja", 0, 5, c.produtoID("camisa")))

	c.executar(`UPDATE campanhas SET inicio = inicio - 9, fim = fim - 9 WHERE id = '` + id + `'`)
	nova := c.criarCampanha(vendedora, rotaCampanhas, c.campanha("No lugar da encerrada", 0, 5, saia))
	c.pedir(vendedora, "PUT", rotaCampanhas+"/"+id, c.campanha("Uma", 0, 5, saia), 422) // reabrir ocupa vaga
	c.pedir(vendedora, "PUT", rotaCampanhas+"/"+nova, c.campanha("Ainda edita", 0, 5, saia), 204)
	c.pedir(vendedora, "PUT", rotaCampanhas+"/"+nova, c.campanha("Já passou", -3, -1, saia), 422)
	c.pedir(vendedora, "DELETE", rotaCampanhas+"/"+nova, "", 204)
	c.pedir(vendedora, "PUT", rotaCampanhas+"/"+id, c.campanha("Uma", 0, 5, saia), 204)

	c.executar(`UPDATE planos SET limite_campanhas = 0; DELETE FROM campanhas`)
	c.pedir(vendedora, "POST", rotaCampanhas, c.campanha("Sem plano", 0, 5, saia), 422)
	c.executar(`DELETE FROM licencas`)
	c.pedir(vendedora, "POST", rotaCampanhas, c.campanha("Sem licença", 0, 5, saia), 422)
	if l := c.campanhas(vendedora, rotaCampanhas); l.Limite != nil {
		t.Errorf("limite sem licença = %d", *l.Limite)
	}
}

func TestCampanhaDoSite(t *testing.T) {
	c := cenarioCampanhas(t)
	vestido, saia, camisa := c.produtoID("vestido-midi"), c.produtoID("saia"), c.produtoID("camisa")
	c.executar(`UPDATE planos SET limite_campanhas = 0; UPDATE licencas SET fim = fim + 200, periodo_meses = 12; UPDATE produtos SET publicado_ate = publicado_ate + 30 WHERE publicado_ate >= ` + hojeSQL)
	id := c.criarCampanha(admin, rotaCampanhasAdmin, c.campanhaDoSite("Festas", "inicio-topo", 1, 0, 5))
	produtos, rota := "/"+id+"/produtos", rotaCampanhasAdmin+"/"+id
	pagina := func() string {
		t.Helper()
		return strings.Join(nomesEm(c.pedir("", "GET", "/vitrine/campanhas/festas", "", 200)["produtos"]), ",")
	}
	participa := func(quer string) {
		t.Helper()
		x := "nada"
		if l := c.campanhas(vendedora, rotaCampanhas).DoSite; len(l) == 1 {
			x = "sem resposta"
			if l[0].Participa != nil {
				x = fmt.Sprint(*l[0].Participa)
			}
		}
		if x != quer {
			t.Errorf("participa = %s, esperado %s", x, quer)
		}
	}
	if x := c.faixas("/vitrine/inicio", "noTopo"); x != "" || pagina() != "" {
		t.Errorf("sem participantes = %q", x)
	}
	participa("sem resposta")
	c.conferir("avisos da dona", c.avisos(dona), "campanha")
	c.conferir("de quem publica", c.avisos(vendedora), "campanha")
	c.conferir("dos outros", c.avisos(editor))

	// Participar é livre, mesmo sem campanhas no plano.
	c.pedir(vendedora, "PUT", rotaCampanhas+produtos, `{}`, 422)
	c.pedir(vendedora, "PUT", rotaCampanhas+produtos, indicar(vestido, saia), 422) // o máximo é 1
	c.pedir(vendedora, "PUT", rotaCampanhas+produtos, indicar(saia, saia), 204)
	c.pedir(outroDon, "PUT", rotaCampanhasOutra+produtos, indicar(camisa), 204)
	participa("true")
	c.conferir("depois de participar", c.avisos(dona))
	if x := pagina(); x != "Saia,Camisa" {
		t.Errorf("produtos = %s", x)
	}
	if x := c.faixas("/vitrine/inicio", "noTopo") + "|" + c.faixas("/vitrine/inicio", "noMeio") + "|" + c.faixas("/vitrine/filtros", "campanhas") + "|" + c.faixas(naPaginaDaLoja, "campanhas"); x != "Festas|||" {
		t.Errorf("espaços = %s", x)
	}
	if q := c.consulta(); len(q.DoSite) != 1 || fmt.Sprint(q.DoSite[0].Lojas) != "[{Ateliê Aurora [Saia]} {Trilho [Camisa]}]" || len(q.DoSite[0].Escolhidos) != 0 || len(q.DasLojas) != 0 {
		t.Errorf("para a plataforma = %+v", q)
	}
	if e := c.campanhas(vendedora, rotaCampanhas).DoSite[0].Escolhidos; len(e) != 1 || e[0].Nome != "Saia" {
		t.Errorf("para a loja = %+v", e) // não vê os das outras
	}

	// Trocar mexe só nos produtos da loja. O máximo menor não tira o que já está.
	c.pedir(admin, "PUT", rota, c.campanhaDoSite("Festas", "busca", 2, 0, 5), 204)
	c.pedir(vendedora, "PUT", rotaCampanhas+produtos, indicar(vestido, saia), 204)
	c.pedir(admin, "PUT", rota, c.campanhaDoSite("Festas", "inicio-meio", 1, 0, 5), 204)
	if x := pagina(); x != "Vestido Midi,Saia,Camisa" {
		t.Errorf("depois de trocar = %s", x)
	}
	if x := c.faixas("/vitrine/inicio", "noTopo") + "|" + c.faixas("/vitrine/inicio", "noMeio"); x != "|Festas" {
		t.Errorf("no meio = %s", x)
	}

	// Sair, ou recusar, vale até a loja mudar de ideia.
	for range 2 {
		c.pedir(vendedora, "PUT", rotaCampanhas+produtos, indicar(), 204)
	}
	participa("false")
	c.conferir("depois de sair", c.avisos(dona))
	if x := pagina(); x != "Camisa" {
		t.Errorf("depois de sair = %s", x)
	}
	if n := c.contar(`SELECT count(*) FROM auditoria WHERE acao = 'campanha.indicou' AND loja_id = '` + loja + `'`); n != 3 {
		t.Errorf("%d registros na auditoria, esperado 3", n)
	}
	c.pedir(vendedora, "PUT", rotaCampanhas+produtos, indicar(saia), 204)
	participa("true")

	// Pausada, some do site e continua com quem participa.
	c.pedir(admin, "PATCH", rota, `{"ativa":false}`, 204)
	c.pedir("", "GET", "/vitrine/campanhas/festas", "", 404)
	participa("true")
	c.pedir(vendedora, "PUT", rotaCampanhas+produtos, indicar(), 204)
	participa("nada")
	c.pedir(admin, "PATCH", rota, `{"ativa":true}`, 204)
	c.executar(`UPDATE campanhas SET inicio = inicio - 9, fim = fim - 9`)
	participa("nada")
	c.pedir(vendedora, "PUT", rotaCampanhas+produtos, indicar(saia), 422)
	c.pedir(admin, "DELETE", rota, "", 204)
	c.pedir(vendedora, "PUT", rotaCampanhas+produtos, indicar(saia), 404)
}

func TestAvisoDeCampanhaPorEmail(t *testing.T) {
	c := cenarioCampanhas(t)
	c.executar(`UPDATE licencas SET fim = fim + 200, periodo_meses = 12; UPDATE produtos SET publicado_ate = publicado_ate + 30;
		UPDATE usuarios SET primeiro_acesso_em = now() WHERE id = '` + vendedora + `'`)
	id := c.criarCampanha(admin, rotaCampanhasAdmin, c.campanhaDoSite("Festas", "busca", 2, 3, 9)) // agendada já chama as lojas
	x := &caixa{}
	c.conferir("uma vez", c.enviarAvisos(x), "dona@x.com", "outro@x.com", "v@x.com")
	c.passarUmDia()
	c.pedir(admin, "PUT", rotaCampanhasAdmin+"/"+id, c.campanhaDoSite("Fim de ano", "busca", 3, 3, 9), 204)
	c.conferir("mudar não repete", c.enviarAvisos(x))
	c.pedir(admin, "PATCH", rotaCampanhasAdmin+"/"+id, `{"ativa":false}`, 204)
	c.conferir("pausada", c.avisos(dona))
}

func TestCampanhasNoPlanoNoUsoENaCopia(t *testing.T) {
	c := cenarioCampanhas(t)
	saia, camisa := c.produtoID("saia"), c.produtoID("camisa")
	rota := rotaPlanos + "/" + c.planos()[0].ID
	c.pedir(admin, "PATCH", rota, `{"limiteCampanhas":-1}`, 422)
	c.pedir(admin, "PATCH", rota, `{"limiteCampanhas":7}`, 204)
	c.criarCampanha(vendedora, rotaCampanhas, c.campanha("Própria", 0, 5, saia))
	site := c.criarCampanha(admin, rotaCampanhasAdmin, c.campanhaDoSite("Festas", "busca", 2, 0, 5))
	c.pedir(vendedora, "PUT", rotaCampanhas+"/"+site+"/produtos", indicar(saia), 204)
	c.pedir(outroDon, "PUT", rotaCampanhasOutra+"/"+site+"/produtos", indicar(camisa), 204)
	var usos []struct {
		Campanhas int
		Atual     struct{ LimiteCampanhas int }
	}
	c.listarComo(dona, "/eu/lojas", &usos)
	if len(usos) != 1 || usos[0].Campanhas != 1 || usos[0].Atual.LimiteCampanhas != 7 {
		t.Errorf("uso = %+v", usos)
	}
	if q := c.consulta().DasLojas; len(q) != 1 || q[0].Titulo != "Própria" || q[0].Loja != "Ateliê Aurora" || q[0].Produtos != 1 || q[0].Situacao != "noAr" {
		t.Errorf("das lojas = %+v", q)
	}
	d := c.baixar()["dados.json"]
	if !strings.Contains(d, `"titulo": "Própria"`) || !strings.Contains(d, `"titulo": "Festas"`) || strings.Contains(d, "Camisa") {
		t.Error("a cópia não traz as campanhas da loja, ou traz produtos de outra")
	}
	c.pedir(admin, "DELETE", rotaEmpresas+"/"+empresaA, "", 200)
	if n := c.contar(`SELECT (SELECT count(*) FROM campanhas) * 10 + (SELECT count(*) FROM campanha_produtos)`); n != 11 {
		t.Errorf("sobrou %d, esperado só a do site com o produto da outra loja", n)
	}
}
