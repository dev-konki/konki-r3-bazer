package server

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync"
	"testing"

	"konkilojaslocais/backend/internal/moderacao"
)

const (
	noa             = "01900000-0000-7000-8000-000000000021"
	rui             = "01900000-0000-7000-8000-000000000022"
	rotaDenuncias   = "/vitrine/denuncias"
	rotaCasos       = "/moderacao/casos"
	rotaModerador   = "/admin/moderadores"
	rotaDaLoja      = "/lojas/" + loja + "/moderacao"
	rotaDaOutra     = "/lojas/" + outra + "/moderacao"
	paginaVestido   = "/vitrine/lojas/atelie-aurora/produtos/vestido-midi"
	umDiaUtilDepois = `(SELECT min(d)::date FROM generate_series(` + hojeSQL + ` + 1, ` + hojeSQL + ` + 4, interval '1 day') d WHERE extract(isodow FROM d) < 6)`
)

// cenarioModeracao tem dois moderadores, Noa e Rui, que não são de loja nenhuma e nunca aceitaram os termos.
func cenarioModeracao(t *testing.T) *cenario {
	c := cenarioCampanhas(t)
	c.executar(`
		INSERT INTO usuarios (id, nome, email, moderador, primeiro_acesso_em) VALUES ('` + noa + `', 'Noa', 'noa@x.com', true, now()), ('` + rui + `', 'Rui', 'rui@x.com', true, now());
		INSERT INTO identidades (emissor, sujeito, usuario_id) SELECT 'https://provedor', 'sub-' || id, id FROM usuarios WHERE moderador;
		UPDATE usuarios SET primeiro_acesso_em = now() WHERE admin_plataforma;
		UPDATE usuarios SET primeiro_acesso_em = now() WHERE id = '` + vendedora + `';
		INSERT INTO produto_imagens (produto_id, arquivo) SELECT id, 'foto' FROM produtos;
		-- Longe dos vencimentos, para os únicos avisos serem os da moderação.
		UPDATE licencas SET fim = current_date + 20;
		UPDATE produtos SET publicado_ate = publicado_ate + 15 WHERE slug <> 'encerrada'`)
	return c
}

func denuncia(produto, motivo, texto, email string) string {
	return fmt.Sprintf(`{"loja":"atelie-aurora","produto":%q,"motivo":%q,"texto":%q,"email":%q}`, produto, motivo, texto, email)
}

// denunciar o vestido e devolver o id do caso.
func (c *cenario) denunciado() string {
	c.t.Helper()
	c.pedir("", "POST", rotaDenuncias, denuncia("vestido-midi", "falsificado", "", "ana@x.com"), 204)
	return c.texto(`SELECT id FROM casos WHERE produto_nome = 'Vestido Midi' AND situacao <> 'encerrado'`)
}

func (c *cenario) agir(quem, caso, acao, texto string, quer int) string {
	c.t.Helper()
	r := c.pedir(quem, "POST", rotaCasos+"/"+caso+"/acoes", fmt.Sprintf(`{"acao":%q,"texto":%q}`, acao, texto), quer)
	erro, _ := r["erro"].(string)
	return erro
}

func (c *cenario) passar(quem, caso, para string, quer int) {
	c.t.Helper()
	c.pedir(quem, "POST", rotaCasos+"/"+caso+"/acoes", fmt.Sprintf(`{"acao":"passar","para":%q}`, para), quer)
}

// casos devolve os nomes de uma lista, na ordem.
func (c *cenario) casos(quem, lista string) string {
	c.t.Helper()
	nomes := []string{}
	for _, x := range c.pedir(quem, "GET", rotaCasos+"?lista="+lista, "", 200)["casos"].([]any) {
		m := x.(map[string]any)
		nome := m["produto"].(string)
		if nome == "" {
			nome = m["loja"].(string)
		}
		nomes = append(nomes, nome)
	}
	return strings.Join(nomes, ",")
}

func (c *cenario) acoes(quem, caso string) string {
	c.t.Helper()
	return fmt.Sprint(c.pedir(quem, "GET", rotaCasos+"/"+caso, "", 200)["acoes"])
}

// estadoDo caso: "situação responsável decisão", com um traço no que falta.
func (c *cenario) estadoDo(caso, quer string) {
	c.t.Helper()
	if tem := c.texto(`SELECT concat_ws(' ', situacao, COALESCE((SELECT nome FROM usuarios WHERE id = responsavel_id), '-'), COALESCE(decisao, '-')) FROM casos WHERE id = '` + caso + `'`); tem != quer {
		c.t.Errorf("caso = %q, esperado %q", tem, quer)
	}
}

func TestQuemModera(t *testing.T) {
	c := cenarioModeracao(t)
	caso := c.denunciado()
	for _, r := range [][3]string{
		{"GET", "/moderacao/contagens", ""}, {"GET", rotaCasos + "/" + caso + "/colegas", ""}, {"GET", rotaCasos + "?lista=fila", ""}, {"GET", rotaCasos + "/" + caso, ""},
		{"POST", rotaCasos, `{}`}, {"POST", rotaCasos + "/" + caso + "/acoes", `{"acao":"assumir"}`}, {"GET", "/moderacao/produtos", ""}, {"POST", "/moderacao/produtos/conferidos", `{}`},
	} {
		c.pedir("", r[0], r[1], r[2], 401)
		c.pedir(dona, r[0], r[1], r[2], 403)
	}
	// Quem só modera não administra, nem cuida da própria equipe.
	for _, r := range [][2]string{{"GET", "/admin/lojas"}, {"GET", "/admin/clientes"}, {"GET", rotaModerador}, {"POST", rotaModerador}, {"DELETE", rotaModerador + "/" + rui}, {"POST", rotaModerador + "/" + rui + "/convite"}} {
		c.pedir(noa, r[0], r[1], "", 403)
		c.pedir(dona, r[0], r[1], "", 403)
	}
	c.pedir(noa, "GET", "/lojas/"+loja+"/produtos", "", 403) // nem entra no painel das lojas
	for _, quem := range []string{noa, admin} {
		if n := c.casos(quem, "fila"); n != "Vestido Midi" {
			t.Errorf("fila = %q", n)
		}
	}
	c.pedir(noa, "GET", rotaCasos+"?lista=encaminhados", "", 403)
	c.pedir(noa, "GET", rotaCasos+"?lista=nada", "", 404)
	c.pedir(noa, "GET", rotaCasos+"/nao-existe", "", 404)
	if eu := c.pedir(noa, "GET", "/eu", "", 200); eu["moderador"] != true || eu["adminPlataforma"] != false {
		t.Errorf("eu = %v", eu)
	}
	c.executar(`UPDATE usuarios SET moderador = false WHERE id = '` + noa + `'`)
	c.pedir(noa, "GET", rotaCasos+"?lista=fila", "", 403)
}

func TestDenunciar(t *testing.T) {
	c := cenarioModeracao(t)
	for corpo, quer := range map[string]int{
		denuncia("vestido-midi", "feio", "", ""): 422, denuncia("vestido-midi", "outro", " ", ""): 422, denuncia("vestido-midi", "imagem", "", "sem-arroba"): 422,
		denuncia("vestido-midi", "imagem", strings.Repeat("a", 1001), ""): 422, denuncia("nao-existe", "imagem", "", ""): 404,
		`{"loja":"nao-existe","motivo":"imagem"}`: 404, `{"loja":"trilho","produto":"encerrada","motivo":"imagem"}`: 404, `{"loja":"trilho","produto":"saia","motivo":"imagem"}`: 404,
	} {
		c.pedir("", "POST", rotaDenuncias, corpo, quer)
	}
	if n := c.contar(`SELECT count(*) FROM casos`); n != 0 {
		t.Fatalf("%d casos", n)
	}

	// O mesmo produto, a qualquer momento, é um caso só. A loja é outro.
	c.pedir("", "POST", rotaDenuncias, denuncia("vestido-midi", "imagem", "A foto é minha", "ana@x.com"), 204)
	c.pedir("", "POST", rotaDenuncias, denuncia("vestido-midi", "enganoso", "", "ANA@x.com"), 204) // a mesma pessoa
	c.pedir("", "POST", rotaDenuncias, denuncia("vestido-midi", "enganoso", "", ""), 204)
	c.pedir("", "POST", rotaDenuncias, denuncia("", "enganoso", "", ""), 204)
	if n := c.texto(`SELECT string_agg(alvo || ' ' || (SELECT count(*) FROM denuncias WHERE caso_id = c.id) || ' ' || urgente, ', ' ORDER BY numero) FROM casos c`); n != "produto 2 false, loja 1 false" {
		t.Errorf("casos = %q", n)
	}

	// Uma denúncia urgente adianta o caso.
	c.pedir("", "POST", rotaDenuncias, denuncia("", "exposicao", "", ""), 204)
	if n := c.casos(noa, "fila"); n != "Ateliê Aurora,Vestido Midi" {
		t.Errorf("fila = %q", n)
	}
	if n := c.contar(`SELECT count(*) FROM casos WHERE alvo = 'loja' AND urgente AND motivo = 'exposicao' AND prazo = ` + umDiaUtilDepois); n != 1 {
		t.Error("o prazo não mudou")
	}

	// Quem modera não vê o e-mail.
	corpo := c.tentar(noa, "GET", rotaCasos+"/"+c.texto(`SELECT id FROM casos WHERE alvo = 'produto'`), "").Body.String()
	if !strings.Contains(corpo, "A foto é minha") || strings.Contains(corpo, "ana@x.com") {
		t.Error(corpo)
	}

	// Uma loja escondida não existe para quem denuncia.
	c.executar(`UPDATE lojas SET exibir = false WHERE id = '` + loja + `'`)
	c.pedir("", "POST", rotaDenuncias, denuncia("", "imagem", "", ""), 404)
}

func TestDenunciasDemais(t *testing.T) {
	c := cenarioModeracao(t)
	c.denunciado()
	c.executar(`INSERT INTO denuncias (caso_id, motivo) SELECT id, 'imagem' FROM casos, generate_series(1, 99)`)
	c.pedir("", "POST", rotaDenuncias, denuncia("vestido-midi", "imagem", "", ""), 204)
	if n := c.contar(`SELECT count(*) FROM denuncias`); n != 100 {
		t.Errorf("%d denúncias", n)
	}
}

func TestDenunciasSimultaneas(t *testing.T) {
	c := cenarioModeracao(t)
	var wg sync.WaitGroup
	for range 8 {
		wg.Go(func() { c.tentar("", "POST", rotaDenuncias, denuncia("vestido-midi", "imagem", "", "")) })
	}
	wg.Wait()
	if n := c.texto(`SELECT (SELECT count(*) FROM casos) || ' ' || (SELECT count(*) FROM denuncias)`); n != "1 8" {
		t.Errorf("casos e denúncias = %s", n)
	}
}

func TestUmaPessoaPorCaso(t *testing.T) {
	c := cenarioModeracao(t)
	caso := c.denunciado()
	c.agir(noa, caso, "retirar", "Falso", 422) // antes, precisa assumir
	var wg sync.WaitGroup
	var certos sync.Map
	for _, quem := range []string{noa, rui, admin} {
		wg.Go(func() {
			if c.tentar(quem, "POST", rotaCasos+"/"+caso+"/acoes", `{"acao":"assumir"}`).Code == 204 {
				certos.Store(quem, true)
			}
		})
	}
	wg.Wait()
	n := 0
	certos.Range(func(any, any) bool { n++; return true })
	if n != 1 {
		t.Fatalf("%d pessoas assumiram", n)
	}
	c.executar(`UPDATE casos SET responsavel_id = '` + noa + `'`)

	if m := c.casos(noa, "meus") + "|" + c.casos(rui, "meus") + "|" + c.casos(rui, "andamento") + "|" + c.casos(rui, "fila"); m != "Vestido Midi||Vestido Midi|" {
		t.Errorf("listas = %q", m)
	}
	if a := c.acoes(rui, caso); a != "[anotar]" {
		t.Errorf("ações de quem não é responsável = %s", a)
	}
	if a := c.acoes(noa, caso); a != "[anotar corrigido devolver encaminhar passar pedir_correcao retirar sem_problema]" {
		t.Errorf("ações da responsável = %s", a)
	}
	c.agir(rui, caso, "sem_problema", "", 422)
	c.agir(rui, caso, "devolver", "", 422)
	c.agir(noa, caso, "desativar_loja", "Motivo", 422) // só quem administra
	c.agir(noa, caso, "anotar", " ", 422)
	c.agir(noa, caso, "nada", "", 422)
	c.agir(rui, caso, "anotar", "Já vi esta foto em outra loja", 204)

	// Passar: só para quem modera, e não para si.
	for _, para := range []string{noa, dona, "", "nao-existe"} {
		c.passar(noa, caso, para, 422)
	}
	c.passar(noa, caso, rui, 204)
	c.estadoDo(caso, "analise Rui -")
	c.passar(admin, caso, noa, 204) // quem administra redistribui
	c.agir(noa, caso, "devolver", "", 204)
	c.estadoDo(caso, "fila - -")
	if n := c.contar(`SELECT count(*) FROM auditoria WHERE acao LIKE 'moderacao.%'`); n != 5 {
		t.Errorf("%d registros no histórico", n)
	}
}

func TestEncaminharParaAAdministracao(t *testing.T) {
	c := cenarioModeracao(t)
	caso := c.denunciado()
	c.agir(noa, caso, "assumir", "", 204)
	c.agir(noa, caso, "encaminhar", "", 422)
	c.agir(noa, caso, "encaminhar", "A loja insiste", 204)
	if n := c.casos(noa, "fila") + "|" + c.casos(admin, "encaminhados"); n != "|Vestido Midi" {
		t.Errorf("listas = %q", n)
	}
	for quem, quer := range map[string]string{noa: "map[atrasados:0 conferir:2 encaminhados:0 fila:0 meus:0]", admin: "map[atrasados:0 conferir:2 encaminhados:1 fila:0 meus:0]"} {
		if n := fmt.Sprint(c.pedir(quem, "GET", "/moderacao/contagens", "", 200)); n != quer {
			t.Errorf("contagens = %s, esperado %s", n, quer)
		}
	}
	c.agir(noa, caso, "assumir", "", 422)
	c.agir(admin, caso, "assumir", "", 204)
	c.passar(admin, caso, noa, 422) // continua só da administração
	c.agir(admin, caso, "desativar_loja", "", 422)
	c.agir(admin, caso, "desativar_loja", "Vendeu produto falso de novo", 204)
	c.estadoDo(caso, "encerrado Admin loja_desativada")
	c.pedir("", "GET", naPaginaDaLoja, "", 404)
	c.agir(noa, caso, "reabrir", "Engano", 422)

	// Avisa quem cuida da loja, também por e-mail, e aceita uma contestação, que volta para a administração.
	if n := c.avisos(dona); !slices.Equal(n, []string{"moderacao"}) {
		t.Errorf("avisos = %v", n)
	}
	x := &caixa{}
	c.conferir("e-mails", c.enviarAvisos(x), "dona@x.com", "v@x.com")
	if m := x.recebidos[0]; !strings.Contains(m.Texto, "Vendeu produto falso de novo. Nada foi apagado.") || !strings.Contains(m.Texto, "https://site/painel/atelie-aurora/moderacao") {
		t.Errorf("mensagem = %+v", m)
	}
	c.pedir(dona, "POST", rotaDaLoja+"/"+caso+"/resposta", `{"texto":"Temos a nota"}`, 204)
	if n := c.casos(noa, "fila") + "|" + c.casos(admin, "encaminhados"); n != "|Vestido Midi" {
		t.Errorf("listas = %q", n)
	}
	c.agir(admin, caso, "assumir", "", 204)
	c.agir(admin, caso, "devolver", "", 204) // ou para todos
	if n := c.casos(noa, "fila"); n != "Vestido Midi" {
		t.Errorf("fila = %q", n)
	}
}

func TestPedirCorrecao(t *testing.T) {
	c := cenarioModeracao(t)
	caso := c.denunciado()
	c.agir(noa, caso, "assumir", "", 204)
	c.agir(noa, caso, "anotar", "Segredo da equipe", 204)
	if n := c.tentar(dona, "GET", rotaDaLoja, "").Body.String(); strings.TrimSpace(n) != "[]" {
		t.Errorf("a loja vê antes da hora: %s", n)
	}
	c.pedir(dona, "POST", rotaDaLoja+"/"+caso+"/resposta", `{"texto":"Oi"}`, 404)
	c.agir(noa, caso, "pedir_correcao", "", 422)
	c.agir(noa, caso, "pedir_correcao", "Troque a foto", 204)
	c.estadoDo(caso, "loja Noa -")

	// O produto continua na vitrine enquanto isso, e o editor, que não publica, não vê o caso.
	c.pedir("", "GET", paginaVestido, "", 200)
	var lista []moderacao.CasoDaLoja
	c.listarComo(vendedora, rotaDaLoja, &lista)
	if len(lista) != 1 || lista[0].Pode != "responder" || len(lista[0].Conversas) != 1 || lista[0].Conversas[0].Texto != "Troque a foto" {
		t.Fatalf("da loja = %+v", lista)
	}
	for _, segredo := range []string{"Noa", "Segredo", "ana@x.com"} {
		if s := c.tentar(dona, "GET", rotaDaLoja, "").Body.String(); strings.Contains(s, segredo) {
			t.Errorf("a loja vê %q", segredo)
		}
	}
	c.listarComo(editor, rotaDaLoja, &lista)
	if len(lista) != 0 {
		t.Error("o editor vê o caso")
	}
	rota := rotaDaLoja + "/" + caso + "/resposta"
	c.pedir("", "GET", rotaDaLoja, "", 401)
	c.pedir("", "POST", rota, `{"texto":"Troquei"}`, 401)
	c.pedir(editor, "POST", rota, `{"texto":"Troquei"}`, 403)
	c.pedir(outroDon, "GET", rotaDaLoja, "", 404)
	c.pedir(outroDon, "POST", rotaDaOutra+"/"+caso+"/resposta", `{"texto":"Troquei"}`, 404)
	c.conferir("avisos", c.avisos(vendedora), "moderacao")
	c.conferir("avisos do editor", c.avisos(editor))

	c.pedir(vendedora, "POST", rota, `{"texto":" "}`, 422)
	c.pedir(vendedora, "POST", rota, `{"texto":"Troquei"}`, 204)
	c.pedir(vendedora, "POST", rota, `{"texto":"Troquei"}`, 422)
	c.estadoDo(caso, "analise Noa -") // volta para quem pediu
	c.conferir("avisos depois", c.avisos(vendedora))
	c.agir(noa, caso, "corrigido", "Obrigada", 204)
	c.estadoDo(caso, "encerrado Noa corrigido")
	c.listarComo(dona, rotaDaLoja, &lista)
	if len(lista) != 1 || *lista[0].Decisao != "corrigido" || lista[0].Pode != "" || len(lista[0].Conversas) != 3 {
		t.Errorf("da loja = %+v", lista)
	}
}

func TestRetirarProduto(t *testing.T) {
	c := cenarioModeracao(t)
	vestido := c.produtoID("vestido-midi")
	caso := c.denunciado()
	c.agir(noa, caso, "assumir", "", 204)
	c.agir(noa, caso, "retirar", "", 422)
	c.agir(noa, caso, "retirar", "É uma réplica.", 204)
	c.estadoDo(caso, "encerrado Noa retirado")

	// Os casos anteriores da loja não incluem este.
	if n := c.pedir(noa, "GET", rotaCasos+"/"+caso, "", 200)["dadosDaLoja"].(map[string]any)["procedentes"]; n != 0.0 {
		t.Errorf("anteriores = %v", n)
	}
	c.pedir("", "POST", rotaDenuncias, denuncia("", "imagem", "", ""), 204)
	daLoja := c.texto(`SELECT id FROM casos WHERE alvo = 'loja'`)
	if n := c.pedir(noa, "GET", rotaCasos+"/"+daLoja, "", 200)["dadosDaLoja"].(map[string]any)["procedentes"]; n != 1.0 {
		t.Errorf("anteriores = %v", n)
	}

	// Some para os clientes, e a loja não consegue publicar de novo.
	if n := c.buscar(""); n != "Saia,Camisa" {
		t.Errorf("busca = %q", n)
	}
	if p := c.pedir("", "GET", paginaVestido, "", 200)["produto"]; p != nil {
		t.Error("a página ainda mostra o produto")
	}
	r := c.pedir(dona, "POST", rotaPublicar, ids(vestido), 200)
	if r["retirados"] != 1.0 || r["publicados"] != 0.0 {
		t.Errorf("publicar = %v", r)
	}
	for filtro, quer := range map[string]string{"retirados": "Vestido Midi", "rascunhos": ""} {
		if n := strings.Join(c.nomesDosProdutos("?situacao="+filtro), ","); n != quer {
			t.Errorf("%s = %q", filtro, n)
		}
	}
	if p := c.pedir(dona, "GET", rotaProdutos+"/"+vestido, "", 200); p["retirado"] != true {
		t.Error("o painel não diz que foi retirado")
	}
	c.conferir("avisos", c.avisos(dona), "moderacao")

	// A loja contesta uma vez, e outra pessoa pode analisar.
	rota := rotaDaLoja + "/" + caso + "/resposta"
	c.pedir(dona, "POST", rota, `{"texto":"Tenho a nota fiscal"}`, 204)
	c.estadoDo(caso, "fila - retirado")
	c.agir(rui, caso, "assumir", "", 204)
	c.agir(rui, caso, "retirar", "A nota é de outro produto.", 204)
	c.pedir(dona, "POST", rota, `{"texto":"De novo"}`, 422)

	// Um engano: ao reabrir e liberar, a loja volta a poder publicar.
	c.agir(noa, caso, "reabrir", "", 422)
	c.agir(noa, caso, "reabrir", "A marca confirmou", 204)
	c.estadoDo(caso, "analise Noa retirado")
	c.agir(noa, caso, "sem_problema", "Confirmamos com a marca.", 204)
	c.conferir("avisos do liberado", c.avisos(dona), "moderacao")
	if r := c.pedir(dona, "POST", rotaPublicar, ids(vestido), 200); r["publicados"] != 1.0 {
		t.Errorf("publicar = %v", r)
	}
	c.conferir("avisos depois", c.avisos(dona))
}

func TestProdutoExcluidoDuranteOCaso(t *testing.T) {
	c := cenarioModeracao(t)
	caso := c.denunciado()
	c.agir(noa, caso, "assumir", "", 204)
	c.pedir(dona, "DELETE", rotaProdutos+"/"+c.produtoID("vestido-midi"), "", 204)
	r := c.pedir(noa, "GET", rotaCasos+"/"+caso, "", 200)
	if r["dadosDoProduto"] != nil || r["produto"] != "Vestido Midi" {
		t.Errorf("caso = %v", r)
	}
	c.agir(noa, caso, "retirar", "Falso", 422)
	c.agir(noa, caso, "corrigido", "", 204)
	if n := c.tentar(dona, "GET", rotaDaLoja, "").Body.String(); strings.TrimSpace(n) != "[]" {
		t.Errorf("a loja soube de um caso em que ninguém falou com ela: %s", n)
	}
}

func TestNinguemModeraAPropriaLoja(t *testing.T) {
	c := cenarioModeracao(t)
	c.executar(`UPDATE usuarios SET moderador = true WHERE id IN ('` + editor + `', '` + dona + `')`)
	caso := c.denunciado()
	for _, quem := range []string{editor, dona} {
		// Sabe que existe, mas não abre nem trata.
		x := c.pedir(quem, "GET", rotaCasos+"?lista=fila", "", 200)["casos"].([]any)[0].(map[string]any)
		if x["daMinhaLoja"] != true {
			t.Errorf("caso = %v", x)
		}
		c.pedir(quem, "GET", rotaCasos+"/"+caso, "", 422)
		c.agir(quem, caso, "assumir", "", 422)
		c.agir(quem, caso, "anotar", "Não é nada", 422)
		if n := c.pedir(quem, "GET", "/moderacao/produtos", "", 200); n["total"] != 1.0 { // só o da outra loja
			t.Errorf("para conferir = %v", n["total"])
		}
		c.pedir(quem, "POST", rotaCasos, `{"produtoId":"`+c.produtoID("saia")+`","motivo":"imagem"}`, 422)
	}
	c.agir(noa, caso, "assumir", "", 204)
	c.passar(noa, caso, editor, 422)
	c.passar(noa, caso, dona, 422)
	colegas := func() string {
		var lista []moderacao.Colega
		c.listarComo(noa, rotaCasos+"/"+caso+"/colegas", &lista)
		nomes := []string{}
		for _, x := range lista {
			nomes = append(nomes, x.Nome)
		}
		return strings.Join(nomes, ",")
	}
	if n := colegas(); n != "Admin,Rui" {
		t.Errorf("podem receber = %q", n)
	}
	c.agir(noa, caso, "encaminhar", "Decidam", 204)
	if n := colegas(); n != "Admin" {
		t.Errorf("podem receber o encaminhado = %q", n)
	}
}

func TestConferirProdutos(t *testing.T) {
	c := cenarioModeracao(t)
	espera := func(quer string) (vistos map[string]string) {
		t.Helper()
		vistos = map[string]string{}
		nomes := []string{}
		for _, x := range c.pedir(noa, "GET", "/moderacao/produtos", "", 200)["produtos"].([]any) {
			p := x.(map[string]any)
			nomes = append(nomes, p["nome"].(string))
			vistos[p["nome"].(string)] = fmt.Sprintf(`{"id":%q,"versao":%q}`, p["id"], p["versao"])
		}
		if n := strings.Join(nomes, ","); n != quer {
			t.Errorf("para conferir = %q, esperado %q", n, quer)
		}
		return vistos
	}
	conferir := func(quer float64, vistos ...string) {
		t.Helper()
		if r := c.pedir(noa, "POST", "/moderacao/produtos/conferidos", `{"produtos":[`+strings.Join(vistos, ",")+`]}`, 200); r["conferidos"] != quer {
			t.Errorf("conferidos = %v, esperado %v", r["conferidos"], quer)
		}
	}
	// Os que esperam há mais tempo primeiro. O encerrado não está na vitrine.
	v := espera("Camisa,Saia,Vestido Midi")
	c.pedir(noa, "POST", "/moderacao/produtos/conferidos", `{"produtos":[]}`, 422)

	// O que a loja mudou enquanto a pessoa olhava continua esperando.
	mudar := func(slug, nome string) {
		t.Helper()
		c.pedir(dona, "PUT", rotaProdutos+"/"+c.produtoID(slug), produto(nome, ""), 204)
	}
	mudar("saia", "Saia nova")
	conferir(1, v["Camisa"], v["Saia"])
	conferir(0, v["Camisa"], `{"id":"x","versao":"y"}`)
	v = espera("Saia nova,Vestido Midi")
	conferir(2, v["Saia nova"], v["Vestido Midi"])
	espera("")

	// Nome, texto ou foto novos pedem outra conferência. O preço, não.
	c.pedir(dona, "PUT", rotaProdutos+"/"+c.produtoID("saia"), strings.Replace(produto("Saia nova", ""), "18990", "100", 1), 204)
	espera("")
	c.enviarFoto(c.produtoID("saia"))
	mudar("vestido-midi", "Vestido curto")
	espera("Saia nova,Vestido curto")

	// Quem confere pode abrir um caso, que já fica com a pessoa.
	saia := c.produtoID("saia")
	c.pedir(noa, "POST", rotaCasos, `{"produtoId":"`+saia+`","motivo":"nada"}`, 422)
	c.pedir(noa, "POST", rotaCasos, `{"produtoId":"nao-existe","motivo":"imagem"}`, 404)
	caso := c.pedir(noa, "POST", rotaCasos, `{"produtoId":"`+saia+`","motivo":"imagem","texto":"Tem a marca de outra loja"}`, 201)["id"].(string)
	c.estadoDo(caso, "analise Noa -")
	espera("Vestido curto")
	c.pedir(rui, "POST", rotaCasos, `{"produtoId":"`+saia+`","motivo":"imagem"}`, 422) // já tem
	c.agir(noa, caso, "sem_problema", "", 204)
	espera("Vestido curto")
}

func TestReabrirComOutroCasoAberto(t *testing.T) {
	c := cenarioModeracao(t)
	antigo := c.denunciado()
	c.agir(noa, antigo, "assumir", "", 204)
	c.agir(noa, antigo, "sem_problema", "", 204)
	if c.denunciado() == antigo {
		t.Fatal("a denúncia nova entrou no caso encerrado")
	}
	c.agir(noa, antigo, "reabrir", "Engano", 422)
	if n := c.casos(noa, "encerrados"); n != "Vestido Midi" {
		t.Errorf("encerrados = %q", n)
	}
	for filtro, quer := range map[string]float64{"&decisao=sem_problema": 1, "&decisao=retirado": 0, "&motivo=imagem": 0, "&busca=vest": 1, "&busca=%231": 1, "&busca=aurora": 1, "&busca=trilho": 0} {
		if n := c.pedir(noa, "GET", rotaCasos+"?lista=encerrados"+filtro, "", 200)["total"]; n != quer {
			t.Errorf("%s = %v", filtro, n)
		}
	}
}

func TestRespostaAQuemDenunciou(t *testing.T) {
	c := cenarioModeracao(t)
	c.pedir("", "POST", rotaDenuncias, denuncia("vestido-midi", "imagem", "", ""), 204)
	caso := c.denunciado()
	mandar := func(x *caixa, quer int) {
		t.Helper()
		n, err := moderacao.Nova(c.db).ResponderDenuncias(context.Background(), x)
		if n != quer || (err != nil) != (len(x.falha) > 0) {
			t.Errorf("ResponderDenuncias = %d, %v", n, err)
		}
	}
	x := &caixa{}
	mandar(x, 0) // ainda sem decisão
	c.agir(noa, caso, "assumir", "", 204)
	c.agir(noa, caso, "retirar", "Réplica", 204)
	mandar(&caixa{falha: map[string]error{"ana@x.com": errors.New("recusado")}}, 0) // tenta de novo depois
	mandar(x, 1)
	mandar(x, 0)
	if m := x.recebidos[0]; m.Email != "ana@x.com" || !strings.Contains(m.Texto, "Vestido Midi, da loja Ateliê Aurora") || !strings.Contains(m.Texto, "o produto foi tirado do ar") || strings.Contains(m.Texto, "Réplica") {
		t.Errorf("mensagem = %+v", m)
	}
	if n := c.contar(`SELECT count(*) FROM denuncias WHERE email <> ''`); n != 0 {
		t.Error("o e-mail ficou guardado")
	}
}

func TestPrazoDeGuardaDaModeracao(t *testing.T) {
	c := cenarioModeracao(t)
	c.executar(`
		INSERT INTO casos (loja_id, alvo, produto_id, produto_nome, origem, motivo, prazo, situacao, decisao, encerrado_em)
			SELECT loja_id, 'produto', id, slug, 'denuncia', 'imagem', current_date, 'encerrado', 'retirado', now() - CASE slug WHEN 'camisa' THEN interval '31 days' ELSE interval '25 months' END FROM produtos WHERE slug <> 'encerrada';
		UPDATE produtos SET retirado = true, publicado_ate = NULL WHERE slug = 'saia';
		INSERT INTO denuncias (caso_id, motivo, email) SELECT id, 'imagem', 'ana@x.com' FROM casos`)
	if n, err := moderacao.Nova(c.db).ApagarAntigos(context.Background()); n != 1 || err != nil {
		t.Errorf("ApagarAntigos = %d, %v", n, err)
	}
	// O da saia fica: ela continua retirada, e o motivo está nele.
	if n := c.texto(`SELECT string_agg(produto_nome, ',' ORDER BY produto_nome) FROM casos`); n != "camisa,saia" {
		t.Errorf("casos = %q", n)
	}
	if n := c.contar(`SELECT count(*) FROM denuncias WHERE email <> ''`); n != 0 {
		t.Errorf("%d e-mails guardados", n)
	}
}

func TestEquipeDeModeracao(t *testing.T) {
	c := cenarioModeracao(t)
	r := c.pedir(admin, "POST", rotaModerador, `{"nome":"Lia","email":" LIA@x.com "}`, 201)
	if r["conviteEnviado"] != true || r["email"] != "lia@x.com" {
		t.Errorf("convite = %v", r)
	}
	lia := r["id"].(string)
	c.pedir(admin, "POST", rotaModerador, `{"nome":"Lia","email":"lia@x.com"}`, 422)
	c.pedir(admin, "POST", rotaModerador, `{"nome":"Admin","email":"admin@x.com"}`, 422)
	c.pedir(admin, "POST", rotaModerador, `{"nome":"","email":"x@x.com"}`, 422)
	c.pedir(admin, "POST", rotaModerador+"/"+lia+"/convite", "", 200)
	caso := c.denunciado()
	c.agir(noa, caso, "assumir", "", 204)
	c.passar(noa, caso, lia, 422) // ainda não entrou
	c.pedir(lia, "GET", "/eu", "", 200)
	c.pedir(admin, "POST", rotaModerador+"/"+lia+"/convite", "", 422)
	c.passar(noa, caso, lia, 204)

	var lista []moderacao.Moderador
	c.listar(rotaModerador, &lista)
	resumo := ""
	for _, m := range lista {
		resumo += fmt.Sprintln(m.Nome, m.Admin, m.Abertos)
	}
	if resumo != "Lia false 1\nNoa false 0\nRui false 0\nAdmin true 0\n" {
		t.Errorf("equipe = %q", resumo)
	}

	// Enquanto modera, não é apagada como lojista. Ao sair, o caso volta para a fila e o acesso acaba na hora.
	c.pedir(admin, "DELETE", rotaLojistas+"/"+lia, "", 422)
	if n := c.pedir(admin, "GET", rotaLojistas+"?busca=lia@", "", 200)["total"]; n != 0.0 {
		t.Error("quem só modera aparece como lojista")
	}
	c.pedir(admin, "DELETE", rotaModerador+"/"+lia, "", 204)
	c.pedir(admin, "DELETE", rotaModerador+"/"+lia, "", 404)
	c.pedir(admin, "DELETE", rotaModerador+"/"+admin, "", 404)
	c.pedir(lia, "GET", rotaCasos+"?lista=fila", "", 403)
	c.estadoDo(caso, "fila - -")
	c.pedir(admin, "DELETE", rotaLojistas+"/"+lia, "", 204)

	// O que esperava a loja também volta para a fila, sem a loja perder a vez de responder.
	c.agir(noa, caso, "assumir", "", 204)
	c.agir(noa, caso, "pedir_correcao", "Troque a foto", 204)
	c.pedir(admin, "DELETE", rotaModerador+"/"+noa, "", 204)
	c.estadoDo(caso, "loja - -")
	if n := c.casos(rui, "fila"); n != "Vestido Midi" {
		t.Errorf("fila = %q", n)
	}
	c.agir(rui, caso, "assumir", "", 204)
	c.estadoDo(caso, "loja Rui -")
}

func TestModeracaoNaCopiaDaEmpresa(t *testing.T) {
	c := cenarioModeracao(t)
	caso := c.denunciado()
	c.agir(noa, caso, "assumir", "", 204)
	c.agir(noa, caso, "anotar", "Segredo da equipe", 204)
	c.agir(noa, caso, "retirar", "É uma réplica", 204)
	dados := c.baixar()["dados.json"]
	if !strings.Contains(dados, "É uma réplica") {
		t.Error("a cópia não tem a decisão")
	}
	for _, x := range []string{"Noa", "Segredo", "ana@x.com", "moderacao.retirar"} {
		if strings.Contains(dados, x) {
			t.Errorf("a cópia tem %q", x)
		}
	}
	// Excluir a empresa leva os casos junto.
	c.executar(`DELETE FROM cupom_usos; DELETE FROM promocoes`)
	c.pedir(admin, "DELETE", rotaEmpresas+"/"+empresaA, "", 200)
	if n := c.contar(`SELECT count(*) FROM casos`); n != 0 {
		t.Errorf("%d casos", n)
	}
}
