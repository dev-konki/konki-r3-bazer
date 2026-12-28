package configuracoes

import (
	"context"
	"net/mail"
	"strings"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"

	"konkilojaslocais/backend/internal/auditoria"
	"konkilojaslocais/backend/internal/empresas"
	"konkilojaslocais/backend/internal/regras"
)

// Empresa que opera o site. Tudo é público: aparece no rodapé e nos textos legais. Vazio até ser informado.
type Empresa struct {
	RazaoSocial      string `json:"razaoSocial"`
	CNPJ             string `json:"cnpj"`
	Endereco         string `json:"endereco"`
	Telefone         string `json:"telefone"`
	EmailAtendimento string `json:"emailAtendimento"`
	// Vazios, valem o de atendimento.
	EmailDenuncias   string `json:"emailDenuncias"`
	EmailPrivacidade string `json:"emailPrivacidade"`
}

func (e *Empresa) conferir() error {
	for _, c := range []struct {
		valor  *string
		maximo int
		recusa regras.Recusa
	}{
		{&e.RazaoSocial, 200, "A razão social pode ter até 200 letras."},
		{&e.Endereco, 300, "O endereço pode ter até 300 letras."},
		{&e.Telefone, 20, "Informe um telefone válido, com DDD."},
	} {
		*c.valor = strings.Join(strings.Fields(*c.valor), " ")
		if utf8.RuneCountInString(*c.valor) > c.maximo {
			return c.recusa
		}
	}
	if e.Telefone != "" && !empresas.TelefoneValido(e.Telefone) {
		return regras.Recusa("Informe um telefone válido, com DDD.")
	}
	var ok bool
	if e.CNPJ, ok = empresas.ConferirCNPJ(e.CNPJ); !ok {
		return regras.Recusa("O CNPJ não é válido.")
	}
	for _, c := range []struct {
		valor *string
		nome  string
	}{{&e.EmailAtendimento, "atendimento"}, {&e.EmailDenuncias, "denúncias"}, {&e.EmailPrivacidade, "privacidade"}} {
		*c.valor = strings.ToLower(strings.TrimSpace(*c.valor))
		if *c.valor == "" {
			continue
		}
		if x, err := mail.ParseAddress(*c.valor); err != nil || x.Address != *c.valor || len(*c.valor) > 200 {
			return regras.Recusa("O e-mail de " + c.nome + " não é válido.")
		}
	}
	return nil
}

const consultaEmpresa = `SELECT razao_social, cnpj, endereco, telefone, email_atendimento, email_denuncias, email_privacidade FROM configuracoes`

func lerEmpresa(l pgx.Row) (e Empresa, err error) {
	return e, l.Scan(&e.RazaoSocial, &e.CNPJ, &e.Endereco, &e.Telefone, &e.EmailAtendimento, &e.EmailDenuncias, &e.EmailPrivacidade)
}

func (c *Configuracoes) Empresa(ctx context.Context) (Empresa, error) {
	return lerEmpresa(c.db.QueryRow(ctx, consultaEmpresa))
}

func (c *Configuracoes) MudarEmpresa(ctx context.Context, ator string, e Empresa) error {
	if err := e.conferir(); err != nil {
		return err
	}
	return pgx.BeginFunc(ctx, c.db, func(tx pgx.Tx) error {
		de, err := lerEmpresa(tx.QueryRow(ctx, consultaEmpresa+` FOR UPDATE`))
		if err != nil {
			return err
		}
		antes, depois, err := auditoria.Diferencas(de, e)
		if err != nil || len(depois) == 0 {
			return err
		}
		if _, err := tx.Exec(ctx, `
			UPDATE configuracoes SET razao_social = $1, cnpj = $2, endereco = $3, telefone = $4,
				email_atendimento = $5, email_denuncias = $6, email_privacidade = $7`,
			e.RazaoSocial, e.CNPJ, e.Endereco, e.Telefone, e.EmailAtendimento, e.EmailDenuncias, e.EmailPrivacidade); err != nil {
			return err
		}
		return auditoria.Registrar(ctx, tx, auditoria.Registro{Usuario: ator, Acao: "configuracao.mudou", De: antes, Para: depois})
	})
}

// Publico é o que o site mostra a qualquer visitante.
type Publico struct {
	Empresa
	Cidade         string `json:"cidade"`
	UF             string `json:"uf"`
	DiasTolerancia int    `json:"diasTolerancia"`
}

func (c *Configuracoes) Publico(ctx context.Context) (p Publico, err error) {
	d, err := c.Ver(ctx)
	if err != nil {
		return p, err
	}
	p.Cidade, p.UF, p.DiasTolerancia = d.Cidade, d.UF, *d.DiasTolerancia
	if p.Empresa, err = c.Empresa(ctx); err != nil {
		return p, err
	}
	for _, x := range []*string{&p.EmailDenuncias, &p.EmailPrivacidade} {
		if *x == "" {
			*x = p.EmailAtendimento
		}
	}
	return p, nil
}

// ResponderA diz para onde vão as respostas aos e-mails que o sistema manda.
func (c *Configuracoes) ResponderA(ctx context.Context) (string, error) {
	e, err := c.Empresa(ctx)
	return e.EmailAtendimento, err
}
