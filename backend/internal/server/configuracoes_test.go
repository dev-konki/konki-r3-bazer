package server

import (
	"context"
	"strings"
	"testing"
)

const (
	rotaConfigEmpresa = rotaConfig + "/empresa"
	rotaPlataforma    = "/vitrine/plataforma"
	empresaDoSite     = `{"razaoSocial":" Konki  Ltda ","cnpj":"11.222.333/0001-81","endereco":"Rua A, 1","telefone":"(11) 3333-4444","emailAtendimento":"Oi@Konki.com","emailDenuncias":"","emailPrivacidade":"dados@konki.com"}`
)

func regrasDoSite(tolerancia string) string {
	return `{"diasPublicacao":60,"diasTolerancia":` + tolerancia + `,"cidade":"Campinas","uf":"SP"}`
}

func TestSoAdminMudaAsConfiguracoes(t *testing.T) {
	c := cenarioModeracao(t)
	antes := c.texto(`SELECT configuracoes::text FROM configuracoes`)
	for _, r := range [][3]string{
		{"GET", rotaConfig, ""}, {"PUT", rotaConfig, regrasDoSite("10")},
		{"GET", rotaConfigEmpresa, ""}, {"PUT", rotaConfigEmpresa, empresaDoSite},
	} {
		c.pedir("", r[0], r[1], r[2], 401)
		c.pedir(dona, r[0], r[1], r[2], 403)
		c.pedir(noa, r[0], r[1], r[2], 403) // quem só modera
	}
	if x := c.texto(`SELECT configuracoes::text FROM configuracoes`); x != antes {
		t.Errorf("configurações = %s, antes %s", x, antes)
	}
}

func TestToleranciaDasNovasLicencas(t *testing.T) {
	c, plano := cenarioLicencas(t)
	for _, dias := range []string{"-1", "31", "null"} {
		c.pedir(admin, "PUT", rotaConfig, regrasDoSite(dias), 422)
	}
	c.pedir(admin, "PUT", rotaConfig, `{"diasPublicacao":60,"cidade":"Campinas","uf":"SP"}`, 422) // sem a tolerância
	c.pedir(admin, "PUT", rotaConfig, regrasDoSite("0"), 204)
	c.pedir(admin, "POST", licencasLoja, contrato(plano, ""), 201)
	// A que já existia não muda.
	if h := c.historico(); len(h) != 2 || h[0].DiasTolerancia != 0 || h[1].DiasTolerancia != 7 {
		t.Errorf("licenças = %+v", h)
	}
	if x := c.pedir("", "GET", rotaPlataforma, "", 200); x["diasTolerancia"] != 0.0 || x["cidade"] != "Campinas" || x["uf"] != "SP" {
		t.Errorf("no site = %v", x)
	}
}

func TestEmpresaQueOperaOSite(t *testing.T) {
	c := cenarioAdmin(t)
	para := func() string {
		t.Helper()
		x, err := c.servidor.Configuracoes.ResponderA(context.Background())
		if err != nil {
			t.Fatal(err)
		}
		return x
	}
	if x := c.pedir("", "GET", rotaPlataforma, "", 200); x["razaoSocial"] != "" || x["emailDenuncias"] != "" || para() != "" {
		t.Errorf("antes de informar = %v", x)
	}
	for _, troca := range [][2]string{
		{"11.222.333/0001-81", "11.222.333/0001-82"},
		{"(11) 3333-4444", "123"},
		{"(11) 3333-4444", "ligue para a gente"},
		{"Oi@Konki.com", "oi"},
		{"Oi@Konki.com", `Oi <oi@konki.com>`},
		{"dados@konki.com", `a@x.com\r\nBcc: b@x.com`},
		{"Rua A, 1", strings.Repeat("a", 301)},
		{" Konki  Ltda ", strings.Repeat("a", 201)},
	} {
		c.pedir(admin, "PUT", rotaConfigEmpresa, strings.Replace(empresaDoSite, troca[0], troca[1], 1), 422)
	}
	c.pedir(admin, "PUT", rotaConfigEmpresa, empresaDoSite, 204)
	c.pedir(admin, "PUT", rotaConfigEmpresa, empresaDoSite, 204) // nada mudou
	if n := c.contar(`SELECT count(*) FROM auditoria WHERE acao = 'configuracao.mudou'`); n != 1 {
		t.Errorf("%d na auditoria, esperado 1", n)
	}
	if x := c.pedir(admin, "GET", rotaConfigEmpresa, "", 200); x["razaoSocial"] != "Konki Ltda" || x["cnpj"] != "11222333000181" || x["emailDenuncias"] != "" {
		t.Errorf("no painel = %v", x)
	}
	// Sem um e-mail próprio, as denúncias vão para o atendimento.
	if x := c.pedir("", "GET", rotaPlataforma, "", 200); x["emailDenuncias"] != "oi@konki.com" || x["emailPrivacidade"] != "dados@konki.com" || para() != "oi@konki.com" {
		t.Errorf("no site = %v", x)
	}
	// Mudar as regras não mexe na empresa, e tudo pode voltar a ficar vazio.
	c.pedir(admin, "PUT", rotaConfig, regrasDoSite("7"), 204)
	if x := c.pedir("", "GET", rotaPlataforma, "", 200); x["razaoSocial"] != "Konki Ltda" {
		t.Errorf("depois das regras = %v", x)
	}
	c.pedir(admin, "PUT", rotaConfigEmpresa, `{}`, 204)
	if x := c.pedir("", "GET", rotaPlataforma, "", 200); x["razaoSocial"] != "" || x["cidade"] != "Campinas" {
		t.Errorf("vazio = %v", x)
	}
}
