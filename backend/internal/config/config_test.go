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
	obrigatorias := []string{"ZITADEL_ISSUER", "ZITADEL_LOGIN_URL", "ZITADEL_ORG_ID", "ZITADEL_PROJECT_ID", "ZITADEL_API_TOKEN"}
	t.Setenv("ZITADEL_URL_INTERNA", "")
	for _, nome := range obrigatorias {
		t.Setenv(nome, "valor de "+nome)
	}
	z, err := LoadZitadel()
	quer := Zitadel{
		Issuer: "valor de ZITADEL_ISSUER", LoginURL: "valor de ZITADEL_LOGIN_URL", OrgID: "valor de ZITADEL_ORG_ID",
		ProjectID: "valor de ZITADEL_PROJECT_ID", APIToken: "valor de ZITADEL_API_TOKEN",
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
