package database

import (
	"errors"
	"fmt"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"konkilojaslocais/backend/internal/regras"
)

func TestTraduzir(t *testing.T) {
	repetido, emUso := &pgconn.PgError{Code: "23505"}, &pgconn.PgError{Code: "23503"}
	outro := errors.New("fora do ar")
	for nome, tt := range map[string]struct {
		err             error
		repetido, emUso regras.Recusa
		quer            error
	}{
		"sem erro":           {nil, "r", "u", nil},
		"não encontrado":     {fmt.Errorf("ler: %w", pgx.ErrNoRows), "r", "u", regras.ErrNaoEncontrado},
		"repetido":           {fmt.Errorf("gravar: %w", repetido), "r", "u", regras.Recusa("r")},
		"em uso":             {emUso, "r", "u", regras.Recusa("u")},
		"repetido sem texto": {repetido, "", "u", repetido},
		"em uso sem texto":   {emUso, "r", "", emUso},
		"outro erro":         {outro, "r", "u", outro},
	} {
		t.Run(nome, func(t *testing.T) {
			if err := Traduzir(tt.err, tt.repetido, tt.emUso); err != tt.quer {
				t.Errorf("= %v, esperado %v", err, tt.quer)
			}
		})
	}
}
