package config

import (
	"strings"
	"testing"
)

func TestLoad(t *testing.T) {
	t.Setenv("API_PORT", "")
	t.Setenv("DATABASE_URL", "")
	if _, err := Load(); err == nil || !strings.Contains(err.Error(), "DATABASE_URL") {
		t.Errorf("erro = %v, esperado um que cite DATABASE_URL", err)
	}
	t.Setenv("DATABASE_URL", "postgres://x")
	if c, err := Load(); err != nil || c != (Config{Port: "8080", DatabaseURL: "postgres://x"}) {
		t.Errorf("Load() = %+v, %v", c, err)
	}
	t.Setenv("API_PORT", "9000")
	if c, _ := Load(); c.Port != "9000" {
		t.Errorf("porta = %s, esperada 9000", c.Port)
	}
}

func TestLoadZitadel(t *testing.T) {
	obrigatorias := []string{"ZITADEL_ISSUER", "ZITADEL_LOGIN_URL", "ZITADEL_ORG_ID", "ZITADEL_ORG_CLIENTES", "ZITADEL_PROJECT_ID", "ZITADEL_API_TOKEN", "REGISTROS_CHAVE"}
	t.Setenv("ZITADEL_URL_INTERNA", "")
	for _, nome := range obrigatorias {
		t.Setenv(nome, "valor de "+nome)
	}
	z, err := LoadZitadel()
	quer := Zitadel{
		Issuer: "valor de ZITADEL_ISSUER", LoginURL: "valor de ZITADEL_LOGIN_URL", OrgID: "valor de ZITADEL_ORG_ID", OrgClientes: "valor de ZITADEL_ORG_CLIENTES",
		ProjectID: "valor de ZITADEL_PROJECT_ID", APIToken: "valor de ZITADEL_API_TOKEN", ChaveDoSite: "valor de REGISTROS_CHAVE",
	}
	if err != nil || z != quer {
		t.Errorf("LoadZitadel() = %+v, %v", z, err)
	}
	for _, nome := range obrigatorias {
		t.Run("sem "+nome, func(t *testing.T) {
			t.Setenv(nome, "")
			if _, err := LoadZitadel(); err == nil || !strings.Contains(err.Error(), nome) {
				t.Errorf("erro = %v, esperado um que cite %s", err, nome)
			}
		})
	}
}

func TestLoadAdminArmazem(t *testing.T) {
	t.Setenv("RUSTFS_ADMIN_KEY", "a")
	t.Setenv("RUSTFS_ADMIN_SECRET", "b")
	if c, s, err := LoadAdminArmazem(); err != nil || c != "a" || s != "b" {
		t.Errorf("= %q %q %v", c, s, err)
	}
	t.Setenv("RUSTFS_ADMIN_SECRET", "")
	if _, _, err := LoadAdminArmazem(); err == nil || !strings.Contains(err.Error(), "RUSTFS_ADMIN_SECRET") {
		t.Errorf("sem segredo = %v", err)
	}
}

func TestLoadArmazem(t *testing.T) {
	nomes := []string{"S3_URL", "S3_ACCESS_KEY", "S3_SECRET_KEY", "S3_BUCKET"}
	for _, nome := range nomes {
		t.Setenv(nome, nome)
	}
	if a, err := LoadArmazem(); err != nil || a != (Armazem{"S3_URL", "S3_ACCESS_KEY", "S3_SECRET_KEY", "S3_BUCKET"}) {
		t.Errorf("LoadArmazem() = %+v, %v", a, err)
	}
	for _, nome := range nomes {
		t.Run("sem "+nome, func(t *testing.T) {
			t.Setenv(nome, "")
			if _, err := LoadArmazem(); err == nil || !strings.Contains(err.Error(), nome) {
				t.Errorf("erro = %v, esperado um que cite %s", err, nome)
			}
		})
	}
}

func TestLoadEmail(t *testing.T) {
	nomes := []string{"SMTP_ENDERECO", "EMAIL_REMETENTE", "APP_URL"}
	for _, nome := range append(nomes, "SMTP_USUARIO", "SMTP_SENHA") {
		t.Setenv(nome, nome)
	}
	if _, err := LoadEmail(); err == nil {
		t.Error("aceitou um remetente sem e-mail")
	}
	t.Setenv("EMAIL_REMETENTE", "Konki <avisos@x.com>")
	e, err := LoadEmail()
	if err != nil || e.Remetente.Name != "Konki" || e.Remetente.Address != "avisos@x.com" || e.Endereco != "SMTP_ENDERECO" || e.Senha != "SMTP_SENHA" {
		t.Errorf("LoadEmail() = %+v, %v", e, err)
	}
	for _, nome := range nomes {
		t.Run("sem "+nome, func(t *testing.T) {
			t.Setenv(nome, "")
			if _, err := LoadEmail(); err == nil || !strings.Contains(err.Error(), nome) {
				t.Errorf("erro = %v, esperado um que cite %s", err, nome)
			}
		})
	}
}

func TestLoadBackup(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://a:b@localhost:5432/konki?sslmode=disable")
	t.Setenv("ZITADEL_DATABASE_URL", "postgres://c:d@localhost:5432/zitadel")
	t.Setenv("BACKUP_PASTA", "/copias")
	b, err := LoadBackup()
	if err != nil || strings.Join(b.Bancos, " ") != "konki zitadel" || b.Pasta != "/copias" {
		t.Errorf("LoadBackup() = %+v, %v", b, err)
	}
	for nome, valor := range map[string]string{"DATABASE_URL": "", "BACKUP_PASTA": "", "ZITADEL_DATABASE_URL": "postgres://localhost"} {
		t.Run(nome, func(t *testing.T) {
			t.Setenv(nome, valor)
			if _, err := LoadBackup(); err == nil || !strings.Contains(err.Error(), nome) {
				t.Errorf("erro = %v, esperado um que cite %s", err, nome)
			}
		})
	}
}

func TestLoadPagamentos(t *testing.T) {
	segredo := strings.Repeat("s", 32)
	for nome, x := range map[string]struct{ gateway, chave, segredo, erro string }{
		"desligado":            {"", "", "", ""},
		"ligado":               {"asaas", "$aact_hmlg_x", segredo, ""},
		"só as antigas":        {"", "$aact_hmlg_x", segredo, ""},
		"gateway desconhecido": {"outro", "", "", "PAGAMENTO_GATEWAY"},
		"sem chave":            {"asaas", "", segredo, "ASAAS_API_KEY"},
		"sem segredo":          {"asaas", "$aact_hmlg_x", "", "ASAAS_WEBHOOK_TOKEN"},
		"segredo fácil demais": {"asaas", "$aact_hmlg_x", "curto", "ASAAS_WEBHOOK_TOKEN"},
	} {
		t.Setenv("PAGAMENTO_GATEWAY", x.gateway)
		t.Setenv("ASAAS_API_KEY", x.chave)
		t.Setenv("ASAAS_WEBHOOK_TOKEN", x.segredo)
		p, err := LoadPagamentos()
		if x.erro == "" && (err != nil || p.Gateway != x.gateway || p.Asaas.Chave != x.chave) || x.erro != "" && (err == nil || !strings.Contains(err.Error(), x.erro)) {
			t.Errorf("%s = %+v, %v", nome, p, err)
		}
	}
}
