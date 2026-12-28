// Package moderacao organiza o que a plataforma precisa verificar: denúncias e produtos publicados.
// Cada assunto é um caso, com prazo e uma pessoa responsável por vez.
package moderacao

import (
	"context"
	"errors"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"konkilojaslocais/backend/internal/contas"
	"konkilojaslocais/backend/internal/database"
	"konkilojaslocais/backend/internal/regras"
)

const outroMotivo = "outro"

// Motivos de uma denúncia. Os urgentes passam na frente. Os nomes estão em frontend/app/utils/moderacao.ts.
var Motivos = map[string]struct{ Urgente bool }{
	"falsificado": {}, "imagem": {}, "enganoso": {}, outroMotivo: {},
	"proibido": {true}, "ofensivo": {true}, "exposicao": {true},
}

const (
	diasUteis        = 5 // para tratar um caso, e para a loja corrigir
	diasUteisUrgente = 1
	porPagina        = 30
	maximoTexto      = 1000
)

type Moderacao struct{ db *pgxpool.Pool }

func Nova(db *pgxpool.Pool) *Moderacao { return &Moderacao{db} }

// uteis soma dias de segunda a sexta. Feriados contam como dia útil.
func uteis(de time.Time, dias int) time.Time {
	for dias > 0 {
		de = de.AddDate(0, 0, 1)
		if d := de.Weekday(); d != time.Saturday && d != time.Sunday {
			dias--
		}
	}
	return de
}

type consultavel interface {
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

// prazo devolve a data, como 2026-12-31, daqui a tantos dias úteis.
func prazo(ctx context.Context, db consultavel, dias int) (string, error) {
	var hoje time.Time
	err := db.QueryRow(ctx, `SELECT `+database.Hoje).Scan(&hoje)
	return uteis(hoje, dias).Format(time.DateOnly), err
}

func conferirMotivo(motivo, texto string) error {
	if _, ok := Motivos[motivo]; !ok {
		return regras.Recusa("Escolha um motivo da lista.")
	}
	if motivo == outroMotivo && texto == "" {
		return regras.Recusa("Explique o motivo.")
	}
	return nil
}

func arrumarTexto(texto *string) error {
	*texto = strings.TrimSpace(*texto)
	if utf8.RuneCountInString(*texto) > maximoTexto {
		return regras.Recusa("O texto pode ter até 1.000 letras.")
	}
	return nil
}

// daLoja diz se a pessoa trabalha na loja. Ninguém modera a própria loja, nem quem administra a plataforma.
func daLoja(u contas.Usuario, loja string) bool {
	return slices.ContainsFunc(u.Lojas, func(l contas.Acesso) bool { return l.ID == loja })
}

func minhasLojas(u contas.Usuario) []string {
	r := []string{}
	for _, l := range u.Lojas {
		r = append(r, l.ID)
	}
	return r
}

// alvo é uma loja ou um produto dela.
type alvo struct{ loja, produto, nome string } // produto vazio: a própria loja

// abrir junta ao caso aberto do mesmo alvo ou cria um. A loja precisa estar travada por quem chama.
func abrir(ctx context.Context, tx pgx.Tx, a alvo, origem, motivo string) (id string, numero int, novo bool, err error) {
	urgente := Motivos[motivo].Urgente
	err = tx.QueryRow(ctx, `
		SELECT id, numero FROM casos WHERE situacao <> 'encerrado' AND loja_id = $1
			AND CASE WHEN $2 = '' THEN alvo = 'loja' ELSE produto_id::text = $2 END FOR UPDATE`, a.loja, a.produto).Scan(&id, &numero)
	if err == nil {
		if !urgente {
			return id, numero, false, nil
		}
		ate, err := prazo(ctx, tx, diasUteisUrgente)
		if err != nil {
			return "", 0, false, err
		}
		// Com a loja, vale o prazo dado a ela.
		_, err = tx.Exec(ctx, `
			UPDATE casos SET urgente = true, motivo = $2, prazo = CASE WHEN situacao = 'loja' THEN prazo ELSE LEAST(prazo, $3::text::date) END
			WHERE id = $1 AND NOT urgente`, id, motivo, ate)
		return id, numero, false, err
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return "", 0, false, err
	}
	dias := diasUteis
	if urgente {
		dias = diasUteisUrgente
	}
	ate, err := prazo(ctx, tx, dias)
	if err != nil {
		return "", 0, false, err
	}
	err = tx.QueryRow(ctx, `
		INSERT INTO casos (loja_id, alvo, produto_id, produto_nome, origem, motivo, urgente, prazo)
		VALUES ($1, CASE WHEN $2 = '' THEN 'loja' ELSE 'produto' END, NULLIF($2, '')::uuid, $3, $4, $5, $6, $7::text::date) RETURNING id, numero`,
		a.loja, a.produto, a.nome, origem, motivo, urgente, ate).Scan(&id, &numero)
	return id, numero, true, err
}

// ApagarAntigos tira os casos encerrados há 2 anos, o mesmo prazo do histórico. Os de produtos ainda retirados ficam.
// Também esquece o e-mail de quem denunciou se a resposta não pôde ser entregue em 30 dias.
func (m *Moderacao) ApagarAntigos(ctx context.Context) (int64, error) {
	if _, err := m.db.Exec(ctx, `
		UPDATE denuncias d SET email = '' FROM casos c
		WHERE c.id = d.caso_id AND d.email <> '' AND c.encerrado_em < now() - interval '30 days'`); err != nil {
		return 0, err
	}
	x, err := m.db.Exec(ctx, `
		DELETE FROM casos c WHERE encerrado_em < now() - interval '2 years'
			AND NOT EXISTS (SELECT 1 FROM produtos p WHERE p.id = c.produto_id AND p.retirado)`)
	return x.RowsAffected(), err
}
