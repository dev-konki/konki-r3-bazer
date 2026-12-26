// Package config lê a configuração da API a partir do ambiente.
package config

import (
	"fmt"
	"os"
)

type Config struct {
	Port        string
	DatabaseURL string
}

// Zitadel é gravada por `task identidade:configurar` em .env.zitadel.
type Zitadel struct {
	Issuer string
	// Opcional: onde a API alcança o Zitadel quando não é pelo endereço público.
	URLInterna string
	LoginURL   string
	OrgID      string
	ProjectID  string
	APIToken   string
}

// Armazem é o serviço S3 das imagens.
type Armazem struct{ URL, Chave, Segredo, Balde string }

func LoadArmazem() (Armazem, error) {
	var a Armazem
	err := obrigatorias(map[string]*string{
		"S3_URL": &a.URL, "S3_ACCESS_KEY": &a.Chave, "S3_SECRET_KEY": &a.Segredo, "S3_BUCKET": &a.Balde,
	})
	return a, err
}

func Load() (Config, error) {
	cfg := Config{Port: os.Getenv("API_PORT")}
	if cfg.Port == "" {
		cfg.Port = "8080"
	}
	err := obrigatorias(map[string]*string{"DATABASE_URL": &cfg.DatabaseURL})
	return cfg, err
}

func LoadZitadel() (Zitadel, error) {
	z := Zitadel{URLInterna: os.Getenv("ZITADEL_URL_INTERNA")}
	err := obrigatorias(map[string]*string{
		"ZITADEL_ISSUER":     &z.Issuer,
		"ZITADEL_LOGIN_URL":  &z.LoginURL,
		"ZITADEL_ORG_ID":     &z.OrgID,
		"ZITADEL_PROJECT_ID": &z.ProjectID,
		"ZITADEL_API_TOKEN":  &z.APIToken,
	})
	return z, err
}

func obrigatorias(campos map[string]*string) error {
	for nome, destino := range campos {
		if *destino = os.Getenv(nome); *destino == "" {
			return fmt.Errorf("%s não definida", nome)
		}
	}
	return nil
}
