// Package configuracoes guarda o que a plataforma ajusta para o site inteiro.
package configuracoes

import (
	"context"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"konkilojaslocais/backend/internal/auditoria"
	"konkilojaslocais/backend/internal/regras"
)

type Dados struct {
	// Prazo das próximas publicações e renovações. Uma mudança não mexe no que já está na vitrine.
	DiasPublicacao int `json:"diasPublicacao"`
	// Tolerância das próximas licenças. Obrigatória: zero é um valor válido, e não pode vir por esquecimento.
	DiasTolerancia *int `json:"diasTolerancia"`
	// A única cidade atendida. Vazia até a plataforma informar.
	Cidade string `json:"cidade"`
	UF     string `json:"uf"`
}

var estados = strings.Fields("AC AL AP AM BA CE DF ES GO MA MT MS MG PA PB PR PE PI RJ RN RS RO RR SC SP SE TO")

func (d *Dados) conferir() error {
	d.Cidade = strings.Join(strings.Fields(d.Cidade), " ")
	d.UF = strings.ToUpper(strings.TrimSpace(d.UF))
	switch {
	case d.DiasPublicacao < 15 || d.DiasPublicacao > 365:
		return regras.Recusa("O prazo deve ficar entre 15 e 365 dias.")
	case d.DiasTolerancia == nil || *d.DiasTolerancia < 0 || *d.DiasTolerancia > 30:
		return regras.Recusa("A tolerância deve ficar entre 0 e 30 dias.")
	case d.Cidade == "" || utf8.RuneCountInString(d.Cidade) > 100:
		return regras.Recusa("Informe a cidade.")
	case !slices.Contains(estados, d.UF):
		return regras.Recusa("Informe o estado com duas letras, como SP.")
	}
	return nil
}

type Configuracoes struct{ db *pgxpool.Pool }

func Novas(db *pgxpool.Pool) *Configuracoes { return &Configuracoes{db} }

const consulta = `SELECT dias_publicacao, dias_tolerancia, cidade, uf FROM configuracoes`

func (c *Configuracoes) Ver(ctx context.Context) (d Dados, err error) {
	err = c.db.QueryRow(ctx, consulta).Scan(&d.DiasPublicacao, &d.DiasTolerancia, &d.Cidade, &d.UF)
	return d, err
}

func (c *Configuracoes) Mudar(ctx context.Context, ator string, d Dados) error {
	if err := d.conferir(); err != nil {
		return err
	}
	return pgx.BeginFunc(ctx, c.db, func(tx pgx.Tx) error {
		var de Dados
		if err := tx.QueryRow(ctx, consulta+` FOR UPDATE`).Scan(&de.DiasPublicacao, &de.DiasTolerancia, &de.Cidade, &de.UF); err != nil {
			return err
		}
		antes, depois, err := auditoria.Diferencas(de, d)
		if err != nil || len(depois) == 0 {
			return err
		}
		if _, err := tx.Exec(ctx, `UPDATE configuracoes SET dias_publicacao = $1, dias_tolerancia = $2, cidade = $3, uf = $4`, d.DiasPublicacao, d.DiasTolerancia, d.Cidade, d.UF); err != nil {
			return err
		}
		return auditoria.Registrar(ctx, tx, auditoria.Registro{Usuario: ator, Acao: "configuracao.mudou", De: antes, Para: depois})
	})
}
