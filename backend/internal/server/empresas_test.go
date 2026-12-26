package server

import (
	"errors"
	"fmt"
	"slices"
	"testing"

	"konkilojaslocais/backend/internal/empresas"
)

const (
	rotaEmpresas = "/admin/empresas"
	rotaLojas    = "/admin/lojas"
	empresaA     = "01900000-0000-7000-8000-0000000000e1" // da dona, com a loja do cenário
)

func lojaNova(empresa, nome string) string {
	return fmt.Sprintf(`{%s,"nome":%q,"whatsapp":"11988887777","endereco":"Rua A, 1","cidade":"Campinas","uf":"SP"}`, empresa, nome)
}

func empresaNova(email string) string {
	return fmt.Sprintf(`"empresa":{"nome":"Moda Sul","dono":{"nome":"Ana Lima","email":%q}}`, email)
}

const naEmpresaA = `"empresaId":"` + empresaA + `"`

func (c *cenario) verLoja(id string) (l empresas.Loja) {
	c.t.Helper()
	var lojas []empresas.Loja
	c.listar(rotaLojas, &lojas)
	i := slices.IndexFunc(lojas, func(l empresas.Loja) bool { return l.ID == id })
	if i < 0 {
		c.t.Fatalf("loja %s não está na lista", id)
	}
	return lojas[i]
}

// lojasDe devolve os slugs das lojas que a pessoa acessa.
func (c *cenario) lojasDe(pessoa string) (r []string) {
	c.t.Helper()
	for _, l := range c.pedir(pessoa, "GET", "/eu", "", 200)["lojas"].([]any) {
		r = append(r, l.(map[string]any)["slug"].(string))
	}
	return r
}

func TestSoAdminMexeEmEmpresasELojas(t *testing.T) {
	c := cenarioAdmin(t)
	for _, p := range [][3]string{
		{"GET", rotaEmpresas, ""},
		{"PUT", rotaEmpresas + "/" + empresaA + "/dono", `{"nome":"X","email":"x@x.com"}`},
		{"POST", rotaEmpresas + "/" + empresaA + "/convite", ""},
		{"GET", rotaLojas, ""},
		{"GET", rotaLojas + "/" + loja, ""},
		{"POST", rotaLojas, lojaNova(naEmpresaA, "X")},
		{"PATCH", rotaLojas + "/" + loja, `{"ativa":false}`},
	} {
		c.pedir("", p[0], p[1], p[2], 401)
		c.pedir(dona, p[0], p[1], p[2], 403) // nem a dona, na própria loja
	}
	if n := c.contar(`SELECT count(*) FROM lojas WHERE ativa`); n != 2 {
		t.Errorf("%d lojas ativas, esperado 2", n)
	}
}

func TestLojaComDonoNovo(t *testing.T) {
	c := cenarioAdmin(t)
	r := c.pedir(admin, "POST", rotaLojas, lojaNova(empresaNova("Ana@X.com"), "Bella Moda"), 201)
	id, ana := r["id"].(string), r["dono"].(map[string]any)["id"].(string)
	if r["conviteEnviado"] != true || !slices.Equal(c.correio.enviados, []string{"ana@x.com"}) {
		t.Errorf("resposta = %v, e-mails = %v", r, c.correio.enviados)
	}
	l := c.verLoja(id)
	if l.Slug != "bella-moda" || l.Whatsapp != "5511988887777" || !l.Ativa || l.Empresa.Nome != "Moda Sul" || !l.Empresa.Dono.ConvitePendente {
		t.Errorf("loja = %+v", l)
	}
	if l.NaVitrine {
		t.Error("sem licença, a loja não pode aparecer na vitrine")
	}
	// A dona entra, vê a loja e deixa de estar pendente.
	if s := c.lojasDe(ana); !slices.Equal(s, []string{"bella-moda"}) {
		t.Errorf("lojas da Ana = %v", s)
	}
	c.pedir(admin, "GET", rotaLojas+"/"+id, "", 200)
	if c.verLoja(id).Empresa.Dono.ConvitePendente {
		t.Error("convite ainda pendente depois do primeiro acesso")
	}
	if n := c.contar(`SELECT count(*) FROM auditoria WHERE acao IN ('empresa.criou', 'loja.criou') AND usuario_id = '` + admin + `'`); n != 2 {
		t.Errorf("%d registros na auditoria, esperado 2", n)
	}
}

func TestLojaComDonoQueJaTemConta(t *testing.T) {
	c := cenarioAdmin(t)
	// O editor trabalha na loja da dona e agora abre a própria.
	r := c.pedir(admin, "POST", rotaLojas, lojaNova(empresaNova("editor@x.com"), "Bella Moda"), 201)
	if dono := r["dono"].(map[string]any); dono["id"] != editor || dono["nome"] != "Editor" || r["conviteEnviado"] != false {
		t.Errorf("resposta = %v", r)
	}
	if len(c.correio.enviados) != 0 {
		t.Errorf("e-mails = %v", c.correio.enviados)
	}
	if s := c.lojasDe(editor); !slices.Equal(s, []string{"bella-moda", "loja"}) {
		t.Errorf("lojas do editor = %v", s)
	}
	if n := c.contar(`SELECT count(*) FROM usuarios WHERE email = 'editor@x.com'`); n != 1 {
		t.Errorf("%d contas com o mesmo e-mail", n)
	}
}

func TestLojaEmEmpresaExistente(t *testing.T) {
	c := cenarioAdmin(t)
	c.pedir(admin, "POST", rotaLojas, lojaNova(naEmpresaA, "Filial"), 201)
	if s := c.lojasDe(dona); !slices.Equal(s, []string{"filial", "loja"}) {
		t.Errorf("lojas da dona = %v", s)
	}
	if s := c.lojasDe(outroDon); !slices.Equal(s, []string{"outra"}) {
		t.Errorf("lojas do outro dono = %v", s)
	}
	c.pedir(admin, "POST", rotaLojas, lojaNova(`"empresaId":"nao-existe"`, "X"), 404)
}

func TestCadastroRecusadoNaoGravaNada(t *testing.T) {
	c := cenarioAdmin(t)
	// O endereço da página é conferido por último, depois de gravar dono e empresa.
	c.pedir(admin, "POST", rotaLojas, lojaNova(empresaNova("ana@x.com"), "LOJA"), 422)
	c.pedir(admin, "POST", rotaLojas, lojaNova(empresaNova("sem-arroba"), "Nova"), 422)
	if n := c.contar(`SELECT (SELECT count(*) FROM usuarios WHERE email = 'ana@x.com') + (SELECT count(*) FROM empresas WHERE nome = 'Moda Sul')
		+ (SELECT count(*) FROM auditoria)`); n != 0 {
		t.Errorf("sobraram %d registros", n)
	}
	if len(c.correio.enviados) != 0 {
		t.Errorf("e-mails = %v", c.correio.enviados)
	}
}

func TestConviteDoDonoFalhaEEReenviado(t *testing.T) {
	c := cenarioAdmin(t)
	c.correio.falha = errors.New("fora do ar")
	r := c.pedir(admin, "POST", rotaLojas, lojaNova(empresaNova("ana@x.com"), "Bella Moda"), 201)
	if r["conviteEnviado"] != false {
		t.Errorf("resposta = %v", r)
	}
	empresa := c.verLoja(r["id"].(string)).Empresa
	rota := rotaEmpresas + "/" + empresa.ID + "/convite"
	c.correio.falha = nil
	if r := c.pedir(admin, "POST", rota, "", 200); r["conviteEnviado"] != true || len(c.correio.enviados) != 1 {
		t.Errorf("reenvio = %v, e-mails = %v", r, c.correio.enviados)
	}
	c.pedir(empresa.Dono.ID, "GET", "/eu", "", 200)
	c.pedir(admin, "POST", rota, "", 422) // já entrou
	c.pedir(admin, "POST", rotaEmpresas+"/nao-existe/convite", "", 404)
}

func TestTrocarDono(t *testing.T) {
	c := cenarioAdmin(t)
	rota := rotaEmpresas + "/" + empresaA + "/dono"
	c.pedir(admin, "PUT", rota, `{"nome":"Dona","email":"DONA@x.com"}`, 422) // já é
	c.pedir(admin, "PUT", rota, `{"nome":"","email":"a@x.com"}`, 422)
	c.pedir(admin, "PUT", rotaEmpresas+"/nao-existe/dono", `{"nome":"A","email":"a@x.com"}`, 404)

	// O gerente sai da equipe, porque passa a ter acesso total.
	c.pedir(admin, "PUT", rota, `{"nome":"Outro Nome","email":"gerente@x.com"}`, 200)
	if s := c.lojasDe(dona); len(s) != 0 {
		t.Errorf("a antiga dona ainda vê %v", s)
	}
	e := c.pedir(gerente, "GET", equipe, "", 200)
	if m := e["membros"].([]any); e["dono"] != "Gerente" || len(m) != 1 {
		t.Errorf("equipe = %v", e)
	}
	if len(c.correio.enviados) != 0 {
		t.Errorf("e-mails = %v", c.correio.enviados)
	}
	if r := c.pedir(admin, "PUT", rota, `{"nome":"Nova Dona","email":"nova@x.com"}`, 200); r["conviteEnviado"] != true {
		t.Errorf("resposta = %v", r)
	}
	if n := c.contar(`SELECT count(*) FROM auditoria WHERE acao = 'empresa.trocou_dono' AND dados->'de'->>'dono' = 'dona@x.com'
		AND dados->'para'->>'dono' = 'gerente@x.com'`); n != 1 {
		t.Error("a auditoria não guardou a troca")
	}
}

func TestDesativarLoja(t *testing.T) {
	c := cenarioAdmin(t)
	rota := rotaLojas + "/" + loja
	if !c.verLoja(loja).NaVitrine {
		t.Fatal("a loja do cenário devia estar na vitrine")
	}
	c.pedir(admin, "PATCH", rota, `{"ativa":false}`, 204)
	c.pedir(admin, "PATCH", rota, `{"ativa":false}`, 204) // repetido, não registra de novo
	if l := c.verLoja(loja); l.Ativa || l.NaVitrine {
		t.Errorf("loja = %+v", l)
	}
	c.pedir(dona, "GET", equipe, "", 200) // o painel continua aberto
	c.pedir(admin, "PATCH", rota, `{"ativa":true}`, 204)
	if !c.verLoja(loja).NaVitrine {
		t.Error("a loja não voltou à vitrine")
	}
	if n := c.contar(`SELECT count(*) FROM auditoria WHERE acao = 'loja.mudou' AND loja_id = '` + loja + `'`); n != 2 {
		t.Errorf("%d registros na auditoria, esperado 2", n)
	}
	c.pedir(admin, "PATCH", rotaLojas+"/nao-existe", `{"ativa":true}`, 404)
	c.pedir(admin, "GET", rotaLojas+"/nao-existe", "", 404)
}
