package catalogo

import (
	"context"
	"strings"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"

	"konkilojaslocais/backend/internal/auditoria"
	"konkilojaslocais/backend/internal/regras"
	"konkilojaslocais/backend/internal/slug"
)

type Tag struct {
	Chave    string `json:"chave"`
	Nome     string `json:"nome"`
	Sugerida bool   `json:"sugerida"`
	Produtos int    `json:"produtos"`
}

// ConferirTag devolve o nome em minúsculas e a chave, igual para todas as grafias da mesma tag.
func ConferirTag(texto string) (nome, chave string, err error) {
	nome = strings.ToLower(strings.TrimPrefix(strings.Join(strings.Fields(texto), " "), "#"))
	nome = strings.TrimSpace(nome)
	chave = slug.Criar(nome)
	if chave == "" || utf8.RuneCountInString(nome) > 30 {
		return "", "", regras.Recusa("Cada tag precisa de letras ou números, com até 30 no total.")
	}
	return nome, chave, nil
}

// Tags devolve as sugeridas e, depois, as 30 mais usadas pelas lojas entre as outras.
func (c *Catalogo) Tags(ctx context.Context) ([]Tag, error) {
	linhas, err := c.db.Query(ctx, `
		WITH usos AS (SELECT unnest(tags) AS chave, count(*) AS n FROM produtos GROUP BY 1),
		todas AS (
			SELECT chave, nome, sugerida, COALESCE(n, 0) AS n,
				row_number() OVER (PARTITION BY sugerida ORDER BY COALESCE(n, 0) DESC, chave) AS posicao
			FROM tags LEFT JOIN usos USING (chave))
		SELECT chave, nome, sugerida, n FROM todas WHERE sugerida OR (n > 0 AND posicao <= 30)
		ORDER BY sugerida DESC, CASE WHEN sugerida THEN 0 ELSE posicao END, chave`)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(linhas, pgx.RowToStructByPos[Tag])
}

// SugerirTag passa a sugerir a tag com esta grafia, que vale também nos produtos que já a usam.
func (c *Catalogo) SugerirTag(ctx context.Context, ator, texto string) error {
	nome, chave, err := ConferirTag(texto)
	if err != nil {
		return err
	}
	return pgx.BeginFunc(ctx, c.db, func(tx pgx.Tx) error {
		r, err := tx.Exec(ctx, `
			INSERT INTO tags (chave, nome, sugerida) VALUES ($1, $2, true)
			ON CONFLICT (chave) DO UPDATE SET nome = excluded.nome, sugerida = true
			WHERE NOT tags.sugerida OR tags.nome <> excluded.nome`, chave, nome)
		if err != nil || r.RowsAffected() == 0 {
			return err
		}
		return auditoria.Registrar(ctx, tx, auditoria.Registro{Usuario: ator, Acao: "tag.sugeriu", Para: dados{"chave": chave, "nome": nome}})
	})
}

// EsquecerTag deixa de sugerir. Os produtos que a usam continuam com ela.
func (c *Catalogo) EsquecerTag(ctx context.Context, ator, chave string) error {
	return pgx.BeginFunc(ctx, c.db, func(tx pgx.Tx) error {
		r, err := tx.Exec(ctx, `UPDATE tags SET sugerida = false WHERE chave = $1 AND sugerida`, chave)
		if err != nil {
			return err
		}
		if r.RowsAffected() == 0 {
			return regras.ErrNaoEncontrado
		}
		return auditoria.Registrar(ctx, tx, auditoria.Registro{Usuario: ator, Acao: "tag.esqueceu", De: dados{"chave": chave}})
	})
}
