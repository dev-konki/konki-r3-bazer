package contas

import (
	"context"
	"net/mail"
	"strings"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"

	"konkilojaslocais/backend/internal/regras"
)

// Pessoa que tem, ou vai ter, uma conta.
type Pessoa struct {
	ID              string `json:"id"`
	Nome            string `json:"nome"`
	Email           string `json:"email"`
	ConvitePendente bool   `json:"convitePendente"`
}

// ConferirPessoa arruma e valida o nome e o e-mail digitados.
func ConferirPessoa(nome, email *string) error {
	*nome = strings.Join(strings.Fields(*nome), " ")
	*email = strings.ToLower(strings.TrimSpace(*email))
	if *nome == "" || utf8.RuneCountInString(*nome) > 100 {
		return regras.Recusa("Informe o nome, com até 100 letras.")
	}
	if e, err := mail.ParseAddress(*email); err != nil || e.Address != *email || len(*email) > 200 {
		return regras.Recusa("Informe um e-mail válido.")
	}
	return nil
}

// AcharOuCriar reconhece a pessoa pelo e-mail. O nome de quem já tem conta não muda.
func AcharOuCriar(ctx context.Context, tx pgx.Tx, nome, email string) (Pessoa, error) {
	var p Pessoa
	if _, err := tx.Exec(ctx, `
		INSERT INTO usuarios (nome, email) VALUES ($1, $2) ON CONFLICT (lower(email)) DO NOTHING`, nome, email); err != nil {
		return p, err
	}
	err := tx.QueryRow(ctx, `
		SELECT id, nome, email, primeiro_acesso_em IS NULL FROM usuarios WHERE lower(email) = lower($1)`, email).
		Scan(&p.ID, &p.Nome, &p.Email, &p.ConvitePendente)
	return p, err
}
