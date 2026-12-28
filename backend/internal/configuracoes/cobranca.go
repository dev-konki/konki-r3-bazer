package configuracoes

import (
	"context"
	"strings"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"

	"konkilojaslocais/backend/internal/auditoria"
	"konkilojaslocais/backend/internal/regras"
)

// Cobranca das licenças. Não é pública: só as lojas veem como pagar.
type Cobranca struct {
	// Quantos dias antes do fim da licença sai a fatura da renovação.
	DiasFatura int `json:"diasFatura"`
	// Como a loja paga, com a chave Pix, por exemplo. Texto livre, mostrado junto da fatura.
	ComoPagar string `json:"comoPagar"`
}

func (d *Cobranca) conferir() error {
	d.ComoPagar = strings.TrimSpace(strings.ReplaceAll(d.ComoPagar, "\r\n", "\n"))
	switch {
	// Com mais de 20, o plano mensal receberia a fatura seguinte logo depois de pagar.
	case d.DiasFatura < 1 || d.DiasFatura > 20:
		return regras.Recusa("A fatura deve sair de 1 a 20 dias antes do fim da licença.")
	case utf8.RuneCountInString(d.ComoPagar) > 1000:
		return regras.Recusa("As instruções de pagamento podem ter até 1.000 letras.")
	}
	return nil
}

const consultaCobranca = `SELECT dias_fatura, como_pagar FROM configuracoes`

func (c *Configuracoes) Cobranca(ctx context.Context) (d Cobranca, err error) {
	return d, c.db.QueryRow(ctx, consultaCobranca).Scan(&d.DiasFatura, &d.ComoPagar)
}

func (c *Configuracoes) MudarCobranca(ctx context.Context, ator string, d Cobranca) error {
	if err := d.conferir(); err != nil {
		return err
	}
	return pgx.BeginFunc(ctx, c.db, func(tx pgx.Tx) error {
		var de Cobranca
		if err := tx.QueryRow(ctx, consultaCobranca+` FOR UPDATE`).Scan(&de.DiasFatura, &de.ComoPagar); err != nil {
			return err
		}
		antes, depois, err := auditoria.Diferencas(de, d)
		if err != nil || len(depois) == 0 {
			return err
		}
		if _, err := tx.Exec(ctx, `UPDATE configuracoes SET dias_fatura = $1, como_pagar = $2`, d.DiasFatura, d.ComoPagar); err != nil {
			return err
		}
		return auditoria.Registrar(ctx, tx, auditoria.Registro{Usuario: ator, Acao: "configuracao.mudou", De: antes, Para: depois})
	})
}
