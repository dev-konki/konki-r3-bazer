package database

import (
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"konkilojaslocais/backend/internal/regras"
)

// Traduzir troca as recusas do banco pelas nossas: registro inexistente, repetido ou em uso por outros.
// Um texto vazio deixa passar o erro original.
func Traduzir(err error, repetido, emUso regras.Recusa) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return regras.ErrNaoEncontrado
	}
	var pg *pgconn.PgError
	if errors.As(err, &pg) {
		switch {
		case pg.Code == "23505" && repetido != "": // unique_violation
			return repetido
		case pg.Code == "23503" && emUso != "": // foreign_key_violation
			return emUso
		}
	}
	return err
}
