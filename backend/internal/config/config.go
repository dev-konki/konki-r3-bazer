// Package config lê a configuração da API a partir do ambiente.
package config

import (
	"errors"
	"fmt"
	"net/mail"
	"net/url"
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
	URLInterna  string
	LoginURL    string
	OrgID       string
	OrgClientes string
	ProjectID   string
	APIToken    string
	// Com ela, o site prova que é ele quem manda os registros de acesso.
	ChaveDoSite string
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

// LoadAdminArmazem lê a credencial de administração do RustFS. Só a preparação usa; a API nunca a recebe.
func LoadAdminArmazem() (chave, segredo string, err error) {
	err = obrigatorias(map[string]*string{"RUSTFS_ADMIN_KEY": &chave, "RUSTFS_ADMIN_SECRET": &segredo})
	return chave, segredo, err
}

// Email é o servidor SMTP dos avisos. Usuario e Senha são opcionais.
type Email struct {
	Endereco, Usuario, Senha string
	Remetente                mail.Address
	Site                     string // para os links
}

func LoadEmail() (Email, error) {
	e := Email{Usuario: os.Getenv("SMTP_USUARIO"), Senha: os.Getenv("SMTP_SENHA")}
	var remetente string
	if err := obrigatorias(map[string]*string{"SMTP_ENDERECO": &e.Endereco, "EMAIL_REMETENTE": &remetente, "APP_URL": &e.Site}); err != nil {
		return e, err
	}
	r, err := mail.ParseAddress(remetente)
	if err != nil {
		return e, fmt.Errorf("EMAIL_REMETENTE inválido, use Nome <email>: %w", err)
	}
	e.Remetente = *r
	return e, nil
}

// Pagamentos online. Sem Gateway, ficam desligados, e as faturas são pagas por fora.
type Pagamentos struct {
	Gateway string // o das cobranças novas
	Asaas   Asaas
}

// Asaas pode estar configurado sem ser o gateway atual, para terminar as cobranças que nasceram nele.
type Asaas struct {
	Chave, Segredo string
	URL            string // só para falar com um Asaas de mentira
}

func LoadPagamentos() (Pagamentos, error) {
	p := Pagamentos{os.Getenv("PAGAMENTO_GATEWAY"), Asaas{os.Getenv("ASAAS_API_KEY"), os.Getenv("ASAAS_WEBHOOK_TOKEN"), os.Getenv("ASAAS_URL")}}
	switch {
	case p.Gateway != "" && p.Gateway != "asaas":
		return p, fmt.Errorf("PAGAMENTO_GATEWAY desconhecido: %q", p.Gateway)
	case p.Gateway == "asaas" && p.Asaas.Chave == "":
		return p, errors.New("ASAAS_API_KEY não definida")
	case p.Asaas.Chave != "" && len(p.Asaas.Segredo) < 32:
		// Quem adivinhasse o segredo poderia inventar avisos.
		return p, errors.New("ASAAS_WEBHOOK_TOKEN precisa ter pelo menos 32 caracteres")
	}
	return p, nil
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
		"ZITADEL_ISSUER":       &z.Issuer,
		"ZITADEL_LOGIN_URL":    &z.LoginURL,
		"ZITADEL_ORG_ID":       &z.OrgID,
		"ZITADEL_ORG_CLIENTES": &z.OrgClientes,
		"ZITADEL_PROJECT_ID":   &z.ProjectID,
		"ZITADEL_API_TOKEN":    &z.APIToken,
		"REGISTROS_CHAVE":      &z.ChaveDoSite,
	})
	return z, err
}

// LoadBancoZitadel lê o endereço do banco do Zitadel. Só a limpeza das contas excluídas usa; a API nunca o recebe.
func LoadBancoZitadel() (endereco string, err error) {
	err = obrigatorias(map[string]*string{"ZITADEL_DATABASE_URL": &endereco})
	return endereco, err
}

func obrigatorias(campos map[string]*string) error {
	for nome, destino := range campos {
		if *destino = os.Getenv(nome); *destino == "" {
			return fmt.Errorf("%s não definida", nome)
		}
	}
	return nil
}

// Backup diz o que copiar e onde guardar as cópias.
type Backup struct {
	DatabaseURL, Pasta string
	Bancos             []string // o nosso e o do Zitadel
}

func LoadBackup() (Backup, error) {
	var b Backup
	var zitadel string
	if err := obrigatorias(map[string]*string{"DATABASE_URL": &b.DatabaseURL, "ZITADEL_DATABASE_URL": &zitadel, "BACKUP_PASTA": &b.Pasta}); err != nil {
		return b, err
	}
	for _, x := range []string{b.DatabaseURL, zitadel} {
		u, err := url.Parse(x)
		if err != nil || len(u.Path) < 2 {
			return b, errors.New("DATABASE_URL e ZITADEL_DATABASE_URL precisam dizer o nome do banco")
		}
		b.Bancos = append(b.Bancos, u.Path[1:])
	}
	return b, nil
}
