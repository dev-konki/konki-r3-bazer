// Package auditoria registra quem alterou o quê.
package auditoria

import (
	"context"
	"encoding/json"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Registro de uma alteração. Loja e Alvo podem ficar vazios.
type Registro struct {
	Usuario, Loja, Acao, Alvo string
	De, Para                  any
}

// Registrar grava na transação da própria alteração: ou ficam as duas, ou nenhuma.
func Registrar(ctx context.Context, tx pgx.Tx, r Registro) error {
	dados := map[string]any{}
	if r.De != nil {
		dados["de"] = r.De
	}
	if r.Para != nil {
		dados["para"] = r.Para
	}
	texto, err := json.Marshal(dados)
	if err != nil {
		return err
	}
	_, err = tx.Exec(ctx, `
		INSERT INTO auditoria (usuario_id, loja_id, acao, alvo_id, dados)
		VALUES (NULLIF($1, '')::uuid, NULLIF($2, '')::uuid, $3, NULLIF($4, '')::uuid, $5)`,
		r.Usuario, r.Loja, r.Acao, r.Alvo, string(texto))
	return err
}

// ApagarAntigos tira o que passou de 2 anos, o prazo prometido na política de privacidade, e diz quantos eram.
func ApagarAntigos(ctx context.Context, db *pgxpool.Pool) (int64, error) {
	x, err := db.Exec(ctx, `DELETE FROM auditoria WHERE criado_em < now() - interval '2 years'`)
	return x.RowsAffected(), err
}
