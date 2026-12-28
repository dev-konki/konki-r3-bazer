package server

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"sync"
	"testing"

	"konkilojaslocais/backend/internal/avisos"
	"konkilojaslocais/backend/internal/cupons"
	"konkilojaslocais/backend/internal/descontos"
)

const (
	rotaCupons      = "/lojas/" + loja + "/cupons"
	rotaCuponsOutra = "/lojas/" + outra + "/cupons"
	rotaCuponsAdmin = "/admin/cupons"
	noVestido       = "/vitrine/lojas/atelie-aurora/produtos/vestido-midi/cupom?codigo="
)

// cenarioCupons é o das promoções, com 2 cupons no plano e uma administradora.
func cenarioCupons(t *testing.T) *cenario {
	c := cenarioPromocoes(t)
	c.executar(`UPDATE planos SET limite_cupons = 2;
		INSERT INTO usuarios (id, nome, email, admin_plataforma) VALUES ('` + admin + `', 'Admin', 'admin@x.com', true);
		INSERT INTO identidades (emissor, sujeito, usuario_id) VALUES ('https://provedor', 'sub-` + admin + `', '` + admin + `')`)
	return c
}

// cupom de 10%, público, na loja toda, valendo por 5 dias. As mudanças trocam pares de textos.
func (c *cenario) cupom(codigo string, mudancas ...string) string {
	c.t.Helper()
	return strings.NewReplacer(mudancas...).Replace(fmt.Sprintf(`{"codigo":%q,"tipo":"percentual","quanto":10,"alcance":"loja","categorias":[],"subcategorias":[],"produtos":[],
		"inicio":%q,"fim":%q,"minimoCentavos":null,"limiteUsos":null,"limitePorPessoa":null,"publico":true,"comPromocao":false}`, codigo, c.texto(`SELECT `+hojeSQL), c.texto(`SELECT `+hojeSQL+` + 5`)))
}

func (c *cenario) criarCupom(quem, rota, corpo string) string {
	c.t.Helper()
	id, _ := c.pedir(quem, "POST", rota, corpo, 201)["id"].(string)
	return id
}

func (c *cenario) cupons() (l cupons.Lista) {
	c.t.Helper()
	if err := json.Unmarshal(c.tentar(vendedora, "GET", rotaCupons, "").Body.Bytes(), &l); err != nil {
		c.t.Fatal(err)
	}
	return l
}

func compra(codigo string, valor int, telefone string) string {
	return fmt.Sprintf(`{"codigo":%q,"valorCentavos":%d,"telefone":%q}`, codigo, valor, telefone)
}

// problema de conferir a compra, ou o total a cobrar.
func (c *cenario) problema(rota, corpo string) string {
	c.t.Helper()
	r := c.pedir(quemConfere(rota), "POST", rota+"/conferir", corpo, 200)
	if r["problema"] != "" {
		return r["problema"].(string)
	}
	return fmt.Sprint(r["totalCentavos"])
}

// Conferir e registrar cabem a qualquer pessoa da equipe.
func quemConfere(rota string) string {
	if rota == rotaCupons {
		return editor
	}
	return outroDon
}

func TestQuemCuidaDosCupons(t *testing.T) {
	c := cenarioCupons(t)
	corpo := c.cupom("BEMVINDO")
	id := c.criarCupom(vendedora, rotaCupons, corpo)
	daPlataforma := c.criarCupom(admin, rotaCuponsAdmin, c.cupom("KONKI10"))
	for _, r := range [][3]string{
		{"POST", "", corpo}, {"PUT", "/" + id, corpo}, {"PATCH", "/" + id, `{"ativa":false}`}, {"DELETE", "/" + id, ""},
		{"PUT", "/" + daPlataforma + "/resposta", `{"aceita":true}`},
	} {
		c.pedir("", r[0], rotaCupons+r[1], r[2], 401)
		c.pedir(editor, r[0], rotaCupons+r[1], r[2], 403)
		c.pedir(outroDon, r[0], rotaCupons+r[1], r[2], 404)
	}
	for _, r := range [][3]string{{"GET", "", ""}, {"POST", "/conferir", compra("BEMVINDO", 1000, "")}, {"POST", "/usos", compra("BEMVINDO", 1000, "")}} {
		c.pedir("", r[0], rotaCupons+r[1], r[2], 401)
		c.pedir(outroDon, r[0], rotaCupons+r[1], r[2], 404)
	}
	for _, r := range [][3]string{
		{"GET", rotaCuponsAdmin, ""}, {"GET", "/admin/descontos", ""}, {"POST", rotaCuponsAdmin, corpo}, {"PUT", rotaCuponsAdmin + "/" + daPlataforma, corpo},
		{"PATCH", rotaCuponsAdmin + "/" + daPlataforma, `{"ativa":false}`}, {"DELETE", rotaCuponsAdmin + "/" + daPlataforma, ""},
	} {
		c.pedir("", r[0], r[1], r[2], 401)
		c.pedir(dona, r[0], r[1], r[2], 403)
	}
	// Pela própria rota, nem o de outra loja, nem o da plataforma. E a plataforma não mexe nos das lojas.
	for _, x := range [][3]string{{outroDon, rotaCuponsOutra, id}, {vendedora, rotaCupons, daPlataforma}, {admin, rotaCuponsAdmin, id}} {
		c.pedir(x[0], "PUT", x[1]+"/"+x[2], corpo, 404)
		c.pedir(x[0], "PATCH", x[1]+"/"+x[2], `{"ativa":false}`, 404)
		c.pedir(x[0], "DELETE", x[1]+"/"+x[2], "", 404)
	}
	c.pedir(vendedora, "PUT", rotaCupons+"/"+id+"/resposta", `{"aceita":true}`, 404) // só os da plataforma têm resposta
	c.pedir(outroDon, "POST", rotaCuponsOutra+"/conferir", compra("BEMVINDO", 1000, ""), 422)
	c.pedir(outroDon, "POST", rotaCuponsOutra+"/usos", compra("BEMVINDO", 1000, ""), 422)
	c.pedir(outroDon, "POST", rotaCuponsOutra, c.cupom("X10", so("produtos", "produtos", c.produtoID("vestido-midi"))...), 422)
	if n := c.contar(`SELECT count(*) FROM cupons WHERE ativa`); n != 2 {
		t.Errorf("%d cupons", n)
	}
	c.pedir(editor, "GET", rotaCupons, "", 200)
	c.pedir(editor, "POST", rotaCupons+"/usos", compra("BEMVINDO", 1000, ""), 201)
}

func TestDadosDoCupom(t *testing.T) {
	c := cenarioCupons(t)
	c.executar(`UPDATE produtos SET aceita_cupom = false WHERE slug = 'saia'`)
	for nome, corpo := range map[string]string{
		"código curto":           c.cupom("A 1"),
		"código longo":           c.cupom("ABCDEFGHIJKLMNOPQRSTU"),
		"100%":                   c.cupom("AAA", `"quanto":10`, `"quanto":100`),
		"reais sem mínimo":       c.cupom("AAA", "percentual", "valor"),
		"mínimo igual":           c.cupom("AAA", "percentual", "valor", `"minimoCentavos":null`, `"minimoCentavos":10`),
		"mínimo zero":            c.cupom("AAA", `"minimoCentavos":null`, `"minimoCentavos":0`),
		"sem usos":               c.cupom("AAA", `"limiteUsos":null`, `"limiteUsos":0`),
		"sem usos por pessoa":    c.cupom("AAA", `"limitePorPessoa":null`, `"limitePorPessoa":0`),
		"só o que não aceita":    c.cupom("AAA", so("produtos", "produtos", c.produtoID("saia"))...),
		"categoria sem produtos": c.cupom("AAA", so("categorias", "categorias", c.texto(`SELECT id FROM categorias WHERE slug = 'masculino'`))...),
	} {
		if r := c.pedir(vendedora, "POST", rotaCupons, corpo, 422); r["erro"] == nil {
			t.Errorf("%s: %v", nome, r)
		}
	}
	c.pedir(admin, "POST", rotaCuponsAdmin, c.cupom("AAA", so("produtos", "produtos", c.produtoID("vestido-midi"))...), 422)

	id := c.criarCupom(vendedora, rotaCupons, c.cupom("verão 10"))
	// O código não se repete na loja nem com os da plataforma. Entre lojas, pode.
	c.pedir(vendedora, "POST", rotaCupons, c.cupom("VERAO10"), 422)
	c.pedir(admin, "POST", rotaCuponsAdmin, c.cupom("VERAO10"), 422)
	c.criarCupom(outroDon, rotaCuponsOutra, c.cupom("VERAO10"))
	site := c.criarCupom(admin, rotaCuponsAdmin, c.cupom("KONKI"))
	c.pedir(vendedora, "POST", rotaCupons, c.cupom("KONKI"), 422)
	c.pedir(vendedora, "PUT", rotaCupons+"/"+id, c.cupom("KONKI"), 422)
	c.pedir(admin, "PUT", rotaCuponsAdmin+"/"+site, c.cupom("VERAO10"), 422)

	rota := rotaCupons + "/" + id
	c.pedir(vendedora, "PUT", rota, c.cupom("VERAO10"), 204) // nada mudou
	c.pedir(vendedora, "PUT", rota, c.cupom("VERAO20", `"quanto":10`, `"quanto":20`), 204)
	c.pedir(vendedora, "PATCH", rota, `{}`, 422)
	for range 2 {
		c.pedir(vendedora, "PATCH", rota, `{"ativa":false}`, 204)
	}
	if l := c.cupons().Cupons; len(l) != 1 || l[0].Codigo != "VERAO20" || l[0].Situacao != "pausado" || l[0].NaoAceitam != 1 {
		t.Errorf("cupons = %+v", l)
	}
	c.pedir(vendedora, "DELETE", rota, "", 204)
	if x := c.texto(`SELECT string_agg(acao, ',' ORDER BY id) FROM auditoria WHERE loja_id = '` + loja + `'`); x != "cupom.criou,cupom.mudou,cupom.mudou,cupom.excluiu" {
		t.Errorf("auditoria = %s", x)
	}
	if n := c.contar(`SELECT count(*) FROM auditoria WHERE loja_id IS NULL AND acao = 'cupom.criou' AND usuario_id = '` + admin + `'`); n != 1 {
		t.Error("a auditoria não guardou o da plataforma")
	}
}

func TestLimiteDeCuponsNoPlano(t *testing.T) {
	c := cenarioCupons(t)
	var g sync.WaitGroup
	for i := range 5 {
		corpo := c.cupom(fmt.Sprint("CUPOM", i))
		g.Go(func() { _ = c.tentar(vendedora, "POST", rotaCupons, corpo) }) // só dois cabem
	}
	g.Wait()
	l := c.cupons()
	if len(l.Cupons) != 2 || l.EmUso != 2 || *l.Limite != 2 {
		t.Fatalf("lista = %+v", l)
	}
	a, b := l.Cupons[0], l.Cupons[1]
	// Os da plataforma não ocupam vaga.
	site := c.criarCupom(admin, rotaCuponsAdmin, c.cupom("KONKI"))
	c.pedir(vendedora, "PUT", rotaCupons+"/"+site+"/resposta", `{"aceita":true}`, 204)

	c.executar(`UPDATE cupons SET inicio = inicio - 10, fim = fim - 10 WHERE id = '` + a.ID + `'`)
	nova := c.criarCupom(vendedora, rotaCupons, c.cupom("NOVO"))
	c.pedir(vendedora, "PUT", rotaCupons+"/"+a.ID, c.cupom(a.Codigo), 422) // sem vaga para voltar
	c.pedir(vendedora, "DELETE", rotaCupons+"/"+nova, "", 204)
	c.pedir(vendedora, "PUT", rotaCupons+"/"+a.ID, c.cupom(a.Codigo), 204)

	c.executar(`UPDATE planos SET limite_cupons = 0`)
	for _, codigo := range []string{a.Codigo, b.Codigo, "KONKI"} {
		if p := c.problema(rotaCupons, compra(codigo, 1000, "")); !strings.Contains(p, "não inclui") {
			t.Errorf("%s fora do plano = %q", codigo, p)
		}
	}
	c.pedir(editor, "POST", rotaCupons+"/usos", compra("KONKI", 1000, ""), 422)
	c.pedir("", "GET", noVestido+"KONKI", "", 422)
	if l := c.cupons(); len(l.Cupons) != 2 || *l.Limite != 0 {
		t.Errorf("fora do plano = %+v", l)
	}
	c.executar(`DELETE FROM licencas WHERE loja_id = '` + loja + `'`)
	c.pedir(vendedora, "POST", rotaCupons, c.cupom("MAIS"), 422)
	if p := c.problema(rotaCupons, compra("KONKI", 1000, "")); !strings.Contains(p, "sem licença") {
		t.Errorf("sem licença = %q", p)
	}
}

func TestConferirCupom(t *testing.T) {
	c := cenarioCupons(t)
	c.criarCupom(vendedora, rotaCupons, c.cupom("DEZ", `"minimoCentavos":null`, `"minimoCentavos":5000`))
	c.criarCupom(vendedora, rotaCupons, c.cupom("REAIS", "percentual", "valor", `"quanto":10`, `"quanto":1500`, `"minimoCentavos":null`, `"minimoCentavos":1501`))
	for corpo, quer := range map[string]string{
		compra("d é z", 10000, ""): "9000", compra("DEZ", 5000, ""): "4500", compra("DEZ", 4999, ""): "A compra mínima é R$ 50,00.",
		compra("DEZ", 0, ""): "Informe o valor da compra.", compra("DEZ", -5, ""): "Informe o valor da compra.",
		compra("REAIS", 1501, ""): "1",
	} {
		if r := c.problema(rotaCupons, corpo); r != quer {
			t.Errorf("%s = %q, esperado %q", corpo, r, quer)
		}
	}
	for _, corpo := range []string{compra("NADA", 1000, ""), compra("", 1000, "")} {
		c.pedir(editor, "POST", rotaCupons+"/conferir", corpo, 422)
	}
	situacao := func(sql, quer string) {
		t.Helper()
		c.executar(`UPDATE cupons SET ` + sql + ` WHERE codigo = 'DEZ'`)
		if r := c.problema(rotaCupons, compra("DEZ", 5000, "")); !strings.Contains(r, quer) {
			t.Errorf("%s = %q", sql, r)
		}
		c.pedir(editor, "POST", rotaCupons+"/usos", compra("DEZ", 5000, ""), 422)
	}
	situacao(`ativa = false`, "pausado")
	situacao(`ativa = true, inicio = fim`, "começa a valer em "+c.texto(`SELECT to_char(`+hojeSQL+` + 5, 'DD/MM/YYYY')`))
	situacao(`inicio = `+hojeSQL+` - 3, fim = `+hojeSQL+` - 1`, "já encerrou")
	if n := c.contar(`SELECT count(*) FROM cupom_usos`); n != 0 {
		t.Errorf("%d usos", n)
	}
}

func TestLimiteDeUsos(t *testing.T) {
	c := cenarioCupons(t)
	c.criarCupom(vendedora, rotaCupons, c.cupom("TRES", `"limiteUsos":null`, `"limiteUsos":3`))
	var g sync.WaitGroup
	for range 8 {
		g.Go(func() { _ = c.tentar(editor, "POST", rotaCupons+"/usos", compra("TRES", 1000, "")) })
	}
	g.Wait()
	if n := c.contar(`SELECT count(*) FROM cupom_usos WHERE valor_centavos = 1000 AND desconto_centavos = 100`); n != 3 {
		t.Errorf("%d usos, esperado 3", n)
	}
	if x := c.cupons().Cupons[0]; x.Usos != 3 || x.Situacao != "esgotado" {
		t.Errorf("cupom = %+v", x)
	}
	if n := c.contar(`SELECT count(*) FROM auditoria WHERE acao = 'cupom.usou' AND usuario_id = '` + editor + `' AND dados->'para' = '{"codigo":"TRES","valorCentavos":1000,"descontoCentavos":100}'`); n != 3 {
		t.Errorf("%d usos na auditoria", n)
	}
}

func TestTelefonesDoCupom(t *testing.T) {
	c := cenarioCupons(t)
	id := c.criarCupom(vendedora, rotaCupons, c.cupom("UMAVEZ", `"limitePorPessoa":null`, `"limitePorPessoa":1`))
	c.criarCupom(vendedora, rotaCupons, c.cupom("LIVRE"))
	usar := func(codigo, telefone string, quer int) {
		t.Helper()
		c.pedir(editor, "POST", rotaCupons+"/usos", compra(codigo, 1000, telefone), quer)
	}
	usar("UMAVEZ", "", 422)
	usar("UMAVEZ", "123", 422)
	usar("UMAVEZ", "(11) 98765-4321", 201)
	usar("UMAVEZ", "+55 11 98765 4321", 422) // a mesma pessoa
	usar("UMAVEZ", "11 98765-0000", 201)
	usar("LIVRE", "11 98765-4321", 201) // sem limite por pessoa, o telefone não é guardado
	telefones := func(quando string, quer int) {
		t.Helper()
		if n := c.contar(`SELECT count(telefone) FROM cupom_usos`); n != quer {
			t.Errorf("%s: %d telefones, esperado %d", quando, n, quer)
		}
	}
	telefones("depois de usar", 2)
	if n := c.contar(`SELECT count(*) FROM auditoria WHERE dados::text LIKE '%98765%'`); n != 0 {
		t.Error("o telefone foi parar na auditoria")
	}
	for _, corpo := range []string{c.tentar(vendedora, "GET", rotaCupons, "").Body.String(), c.baixar()["dados.json"]} {
		if strings.Contains(corpo, "98765") {
			t.Error("o telefone saiu do sistema")
		}
	}

	apagar := func(quer int64) {
		t.Helper()
		if n, err := cupons.ApagarTelefones(context.Background(), c.db); n != quer || err != nil {
			t.Errorf("apagados = %d, %v, esperado %d", n, err, quer)
		}
	}
	c.executar(`UPDATE cupons SET fim = ` + hojeSQL)
	apagar(0) // no último dia ainda valem
	c.executar(`UPDATE cupons SET inicio = inicio - 1, fim = fim - 1`)
	apagar(2)
	telefones("depois de vencer", 0)
	if n := c.contar(`SELECT count(*) FROM cupom_usos`); n != 3 {
		t.Errorf("%d usos, esperado 3", n)
	}

	// Sem o limite por pessoa, o telefone perde o motivo.
	c.pedir(vendedora, "PUT", rotaCupons+"/"+id, c.cupom("UMAVEZ", `"limitePorPessoa":null`, `"limitePorPessoa":1`), 204)
	usar("UMAVEZ", "11 98765-4321", 201)
	telefones("de volta", 1)
	c.pedir(vendedora, "PUT", rotaCupons+"/"+id, c.cupom("UMAVEZ"), 204)
	telefones("sem limite por pessoa", 0)
}

func TestCupomDaPlataforma(t *testing.T) {
	c := cenarioCupons(t)
	// Nenhum outro aviso.
	c.executar(`UPDATE planos SET limite_produtos = 50; UPDATE licencas SET fim = fim + 200, periodo_meses = 12; UPDATE produtos SET publicado_ate = publicado_ate + 30`)
	id := c.criarCupom(admin, rotaCuponsAdmin, c.cupom("KONKI", `"limiteUsos":null`, `"limiteUsos":2`))
	resposta := rotaCupons + "/" + id + "/resposta"
	c.conferir("avisos da dona", c.avisos(dona), "cupom")
	c.conferir("de quem cuida dos cupons", c.avisos(vendedora), "cupom")
	c.conferir("dos outros", c.avisos(editor))
	x := &caixa{}
	c.executar(`UPDATE usuarios SET primeiro_acesso_em = now() WHERE id = '` + vendedora + `'`)
	c.conferir("por e-mail", c.enviarAvisos(x), "dona@x.com", "outro@x.com", "v@x.com")

	// Só vale onde foi aceito.
	c.pedir(editor, "POST", rotaCupons+"/conferir", compra("KONKI", 1000, ""), 422)
	c.pedir("", "GET", noVestido+"KONKI", "", 422)
	c.pedir(vendedora, "PUT", resposta, `{}`, 422)
	for range 2 {
		c.pedir(vendedora, "PUT", resposta, `{"aceita":true}`, 204)
	}
	c.conferir("depois de responder", c.avisos(dona))
	c.pedir(outroDon, "PUT", rotaCuponsOutra+"/"+id+"/resposta", `{"aceita":true}`, 204)

	// O limite soma as lojas, e cada uma só vê os próprios usos.
	c.pedir(editor, "POST", rotaCupons+"/usos", compra("KONKI", 1000, ""), 201)
	c.pedir(outroDon, "POST", rotaCuponsOutra+"/usos", compra("KONKI", 1000, ""), 201)
	c.pedir(editor, "POST", rotaCupons+"/usos", compra("KONKI", 1000, ""), 422)
	if p := c.cupons().DaPlataforma; len(p) != 1 || p[0].Usos != 1 || !*p[0].Aceita || p[0].Situacao != "esgotado" {
		t.Errorf("para a loja = %+v", p)
	}
	var lista []cupons.NaPlataforma
	c.listar(rotaCuponsAdmin, &lista)
	if len(lista) != 1 || lista[0].Usos != 2 || fmt.Sprint(lista[0].Lojas) != "[{Ateliê Aurora 1} {Trilho 1}]" {
		t.Errorf("para a plataforma = %+v", lista)
	}

	// Trocar o código não pede nova resposta. Mudar o desconto, sim: é a loja que paga.
	aceitam := func(quando string, quer int) {
		t.Helper()
		if n := c.contar(`SELECT count(*) FROM cupom_lojas WHERE aceita`); n != quer {
			t.Errorf("%s: %d lojas, esperado %d", quando, n, quer)
		}
	}
	rota := rotaCuponsAdmin + "/" + id
	c.pedir(admin, "PUT", rota, c.cupom("KONKI5", `"limiteUsos":null`, `"limiteUsos":2`, `"publico":true`, `"publico":false`), 204)
	c.pedir(admin, "PATCH", rota, `{"ativa":false}`, 204)
	c.pedir(admin, "PATCH", rota, `{"ativa":true}`, 204)
	aceitam("código novo", 2)
	c.executar(`DELETE FROM avisos_por_email WHERE usuario_id <> '` + dona + `'`)
	c.pedir(admin, "PUT", rota, c.cupom("KONKI5", `"quanto":10`, `"quanto":50`), 204)
	aceitam("desconto maior", 0)
	c.pedir(editor, "POST", rotaCupons+"/conferir", compra("KONKI5", 1000, ""), 422)
	c.conferir("de novo", c.avisos(dona), "cupom")
	c.passarUmDia()
	c.conferir("por e-mail, de novo", c.enviarAvisos(x), "dona@x.com", "outro@x.com", "v@x.com")

	c.pedir(vendedora, "PUT", resposta, `{"aceita":false}`, 204)
	c.conferir("recusado", c.avisos(dona))
	c.executar(`UPDATE planos SET limite_cupons = 0`)
	var deLa []avisos.Aviso
	c.listarComo(outroDon, "/lojas/"+outra+"/avisos", &deLa)
	if len(deLa) != 0 {
		t.Errorf("avisos fora do plano = %+v", deLa)
	}
	c.pedir(vendedora, "PUT", resposta, `{"aceita":true}`, 422)
	c.executar(`UPDATE planos SET limite_cupons = 1; UPDATE cupons SET inicio = inicio - 9, fim = fim - 9`)
	c.pedir(vendedora, "PUT", resposta, `{"aceita":true}`, 422)
	c.pedir(admin, "DELETE", rota, "", 204)
	if n := c.contar(`SELECT count(*) FROM cupom_usos`); n != 0 {
		t.Errorf("ficaram %d usos", n)
	}
	if n := c.contar(`SELECT count(*) FROM auditoria WHERE acao IN ('cupom.aceitou', 'cupom.recusou') AND loja_id = '` + loja + `'`); n != 2 {
		t.Errorf("%d respostas na auditoria", n)
	}
}

func TestCupomNaVitrine(t *testing.T) {
	c := cenarioCupons(t)
	c.executar(`UPDATE planos SET limite_cupons = 9`)
	aceita := func(quando string, quer bool) {
		t.Helper()
		if x := c.pedir("", "GET", "/vitrine/lojas/atelie-aurora/produtos/vestido-midi", "", 200)["produto"].(map[string]any)["aceitaCupom"]; x != quer {
			t.Errorf("%s: aceitaCupom = %v", quando, x)
		}
	}
	recusa := func(codigo, quer string) {
		t.Helper()
		if r := fmt.Sprint(c.pedir("", "GET", noVestido+codigo, "", 422)["erro"]); !strings.Contains(r, quer) {
			t.Errorf("%s = %q, esperado %q", codigo, r, quer)
		}
	}
	preco := func(codigo string) any {
		t.Helper()
		return c.pedir("", "GET", noVestido+codigo, "", 200)["precoCentavos"]
	}
	aceita("sem cupons", false)
	saias := so("categorias", "subcategorias", c.texto(`SELECT id FROM subcategorias WHERE slug = 'saias'`))
	c.criarCupom(vendedora, rotaCupons, c.cupom("SAIAS", saias...))
	aceita("só para saias", false)
	c.criarCupom(vendedora, rotaCupons, c.cupom("SECRETO", `"publico":true`, `"publico":false`))
	c.criarCupom(vendedora, rotaCupons, c.cupom("GRANDE", `"minimoCentavos":null`, `"minimoCentavos":30000`))
	c.criarCupom(vendedora, rotaCupons, c.cupom("SOMA", `"comPromocao":false`, `"comPromocao":true`))
	aceita("com um secreto", true)

	var codigos []string
	for _, x := range c.pedir("", "GET", "/vitrine/lojas/atelie-aurora", "", 200)["cupons"].([]any) {
		codigos = append(codigos, x.(map[string]any)["codigo"].(string))
	}
	if x := strings.Join(codigos, ","); x != "SAIAS,GRANDE,SOMA" {
		t.Errorf("na página da loja = %s", x)
	}
	if p := preco("secreto"); p != 18000.0 {
		t.Errorf("secreto = %v", p)
	}
	if p := preco("GRANDE"); p != nil { // sozinho, o vestido não chega à compra mínima
		t.Errorf("compra mínima = %v", p)
	}
	recusa("NADA", "não encontrado")
	recusa("SAIAS", "não vale para este produto")
	c.pedir("", "GET", "/vitrine/lojas/trilho/produtos/camisa/cupom?codigo=SECRETO", "", 422)
	c.pedir("", "GET", "/vitrine/lojas/trilho/produtos/encerrada/cupom?codigo=SECRETO", "", 404)

	// Com promoção, só o que soma.
	c.criarPromocao(c.promocao("percentual", 50, 0, 5))
	recusa("SECRETO", "em promoção")
	if p := preco("SOMA"); p != 9000.0 {
		t.Errorf("com a promoção = %v", p)
	}
	c.executar(`UPDATE lojas SET ocultos = '{precos}' WHERE id = '` + loja + `'`)
	if p := preco("SOMA"); p != nil {
		t.Errorf("o cupom revelou o preço: %v", p)
	}
	recusa("SECRETO", "não vale para este produto") // não conta que há promoção
	c.executar(`UPDATE cupons SET ativa = false WHERE codigo = 'SOMA'`)
	aceita("só os que não somam", false)
	c.executar(`UPDATE cupons SET ativa = true; UPDATE produtos SET aceita_cupom = false`)
	aceita("o produto recusa", false)
	recusa("SOMA", "não aceita cupons")
}

func TestConsultaDosDescontosDasLojas(t *testing.T) {
	c := cenarioCupons(t)
	c.criarPromocao(c.promocao("percentual", 10, 0, 5))
	c.criarCupom(vendedora, rotaCupons, c.cupom("DEZ"))
	c.criarCupom(admin, rotaCuponsAdmin, c.cupom("KONKI")) // não é de loja nenhuma
	var r descontos.DasLojas
	if err := json.Unmarshal(c.tentar(admin, "GET", "/admin/descontos", "").Body.Bytes(), &r); err != nil {
		t.Fatal(err)
	}
	if len(r.Promocoes) != 1 || r.Promocoes[0].Nome != "Verão" || r.Promocoes[0].Situacao != "noAr" || r.Promocoes[0].Loja != "Ateliê Aurora" ||
		len(r.Cupons) != 1 || r.Cupons[0].Nome != "DEZ" || r.Cupons[0].Situacao != "valendo" {
		t.Errorf("descontos = %+v", r)
	}
	c.executar(`UPDATE cupons SET inicio = inicio - 9, fim = fim - 9`)
	if n := strings.Count(c.tentar(admin, "GET", "/admin/descontos", "").Body.String(), "encerrad"); n != 0 {
		t.Error("os encerrados aparecem")
	}
}

func TestCuponsNoPlanoNoUsoENaCopia(t *testing.T) {
	c := cenarioCupons(t)
	rota := rotaPlanos + "/" + c.planos()[0].ID
	c.pedir(admin, "PATCH", rota, `{"limiteCupons":-1}`, 422)
	c.pedir(admin, "PATCH", rota, `{"limiteCupons":7}`, 204)
	if p := c.planos()[0]; p.LimiteCupons != 7 || p.LimitePromocoes != 2 {
		t.Errorf("plano = %+v", p)
	}
	c.criarCupom(vendedora, rotaCupons, c.cupom("DEZ"))
	site := c.criarCupom(admin, rotaCuponsAdmin, c.cupom("KONKI"))
	c.pedir(vendedora, "PUT", rotaCupons+"/"+site+"/resposta", `{"aceita":true}`, 204)
	c.pedir(editor, "POST", rotaCupons+"/usos", compra("DEZ", 1234, ""), 201)
	c.pedir(editor, "POST", rotaCupons+"/usos", compra("KONKI", 5678, ""), 201)
	var usos []struct {
		Cupons int
		Atual  struct{ LimiteCupons int }
	}
	c.listarComo(dona, "/eu/lojas", &usos)
	if len(usos) != 1 || usos[0].Cupons != 1 || usos[0].Atual.LimiteCupons != 7 {
		t.Errorf("uso = %+v", usos)
	}
	d := c.baixar()["dados.json"]
	for _, x := range []string{`"codigo": "DEZ"`, `"codigo": "KONKI"`, "1234", "5678"} {
		if !strings.Contains(d, x) {
			t.Errorf("a cópia não tem %s", x)
		}
	}
	c.pedir(admin, "DELETE", rotaEmpresas+"/"+empresaA, "", 200)
	if n := c.contar(`SELECT (SELECT count(*) FROM cupons) + (SELECT count(*) FROM cupom_usos) + (SELECT count(*) FROM cupom_lojas)`); n != 1 {
		t.Errorf("ficaram %d linhas, esperado só o cupom da plataforma", n)
	}
}
