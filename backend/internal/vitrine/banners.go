package vitrine

import (
	"context"

	"github.com/jackc/pgx/v5"
)

type Banner struct {
	Titulo string `json:"titulo"`
	Texto  string `json:"texto"`
	Imagem string `json:"imagem"` // chave, ou vazio
}

func (v *Vitrine) banners(ctx context.Context, loja string) ([]Banner, error) {
	linhas, err := v.db.Query(ctx, `
		SELECT titulo, texto, COALESCE(imagem, '') FROM banners WHERE loja_id = $1 AND ativo AND limite_de_banners($1) > 0 ORDER BY id DESC`, loja)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(linhas, pgx.RowToStructByPos[Banner])
}
