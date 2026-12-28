// Package banners cuida dos avisos que a loja põe no topo da página dela.
package banners

import (
	"context"
	"strings"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"konkilojaslocais/backend/internal/auditoria"
	"konkilojaslocais/backend/internal/database"
	"konkilojaslocais/backend/internal/descontos"
	"konkilojaslocais/backend/internal/regras"
)

type Campos struct {
	Titulo string `json:"titulo"`
	Texto  string `json:"texto"`
}

func (c *Campos) conferir() error {
	c.Titulo, c.Texto = strings.Join(strings.Fields(c.Titulo), " "), strings.Join(strings.Fields(c.Texto), " ")
	switch {
	case c.Titulo == "" || utf8.RuneCountInString(c.Titulo) > 60:
		return regras.Recusa("Informe o título, com até 60 letras.")
	case utf8.RuneCountInString(c.Texto) > 120:
		return regras.Recusa("O texto pode ter até 120 letras.")
	}
	return nil
}

type Banner struct {
	ID string `json:"id"`
	Campos
	Imagem string `json:"imagem"` // chave, ou vazio
	Ativo  bool   `json:"ativo"`
}

type Lista struct {
	// Zero se o plano não inclui banners. Nulo sem licença.
	Limite  *int     `json:"limite"`
	Banners []Banner `json:"banners"`
}

type Banners struct{ db *pgxpool.Pool }

func Novos(db *pgxpool.Pool) *Banners { return &Banners{db} }

// Listar traz os mais novos primeiro, como na página da loja.
func (b *Banners) Listar(ctx context.Context, loja string) (l Lista, err error) {
	if err := b.db.QueryRow(ctx, `SELECT limite_de_banners($1)`, loja).Scan(&l.Limite); err != nil {
		return l, err
	}
	linhas, err := b.db.Query(ctx, `SELECT id, titulo, texto, COALESCE(imagem, ''), ativo FROM banners WHERE loja_id = $1 ORDER BY id DESC`, loja)
	if err != nil {
		return l, err
	}
	l.Banners, err = pgx.CollectRows(linhas, func(x pgx.CollectableRow) (r Banner, err error) {
		return r, x.Scan(&r.ID, &r.Titulo, &r.Texto, &r.Imagem, &r.Ativo)
	})
	return l, err
}

// Criar já mostra o banner.
func (b *Banners) Criar(ctx context.Context, ator, loja string, c Campos) (id string, err error) {
	if err := c.conferir(); err != nil {
		return "", err
	}
	err = pgx.BeginFunc(ctx, b.db, func(tx pgx.Tx) error {
		// Travada: dois banners ao mesmo tempo não podem passar do limite.
		if err := descontos.TravarLoja(ctx, tx, loja); err != nil {
			return err
		}
		var limite *int
		var emUso int
		if err := tx.QueryRow(ctx, `SELECT limite_de_banners($1), (SELECT count(*) FROM banners WHERE loja_id = $1)`, loja).Scan(&limite, &emUso); err != nil {
			return err
		}
		switch {
		case limite == nil:
			return regras.Recusa("A loja está sem licença. Para criar banners, fale com a plataforma.")
		case *limite == 0:
			return regras.Recusa("O plano da loja não inclui banners.")
		case emUso >= *limite:
			return regras.Recusa("A loja chegou ao limite de banners do plano. Para criar outro, exclua um.")
		}
		if err := tx.QueryRow(ctx, `INSERT INTO banners (loja_id, titulo, texto) VALUES ($1, $2, $3) RETURNING id`, loja, c.Titulo, c.Texto).Scan(&id); err != nil {
			return err
		}
		return auditoria.Registrar(ctx, tx, auditoria.Registro{Usuario: ator, Loja: loja, Acao: "banner.criou", Alvo: id, Para: c})
	})
	return id, database.Traduzir(err, "", "")
}

// alterar trava o banner da loja, faz a mudança e a registra. Se fn não devolver um registro, nada mudou.
func (b *Banners) alterar(ctx context.Context, ator, loja, id string, fn func(tx pgx.Tx, de Banner) (*auditoria.Registro, error)) error {
	err := pgx.BeginFunc(ctx, b.db, func(tx pgx.Tx) error {
		var de Banner
		if err := tx.QueryRow(ctx, `SELECT id, titulo, texto, COALESCE(imagem, ''), ativo FROM banners WHERE loja_id = $1 AND id::text = $2 FOR UPDATE`, loja, id).
			Scan(&de.ID, &de.Titulo, &de.Texto, &de.Imagem, &de.Ativo); err != nil {
			return err
		}
		r, err := fn(tx, de)
		if err != nil || r == nil {
			return err
		}
		r.Usuario, r.Loja, r.Alvo = ator, loja, id
		if r.Acao == "" {
			r.Acao = "banner.mudou"
		}
		return auditoria.Registrar(ctx, tx, *r)
	})
	return database.Traduzir(err, "", "")
}

func (b *Banners) Mudar(ctx context.Context, ator, loja, id string, c Campos) error {
	if err := c.conferir(); err != nil {
		return err
	}
	return b.alterar(ctx, ator, loja, id, func(tx pgx.Tx, de Banner) (*auditoria.Registro, error) {
		if de.Campos == c {
			return nil, nil
		}
		_, err := tx.Exec(ctx, `UPDATE banners SET titulo = $2, texto = $3 WHERE id = $1`, id, c.Titulo, c.Texto)
		return &auditoria.Registro{De: de.Campos, Para: c}, err
	})
}

// Mostrar ou esconder vale na hora. Escondido, ele continua contando no plano.
func (b *Banners) Mostrar(ctx context.Context, ator, loja, id string, ativo bool) error {
	return b.alterar(ctx, ator, loja, id, func(tx pgx.Tx, de Banner) (*auditoria.Registro, error) {
		if de.Ativo == ativo {
			return nil, nil
		}
		_, err := tx.Exec(ctx, `UPDATE banners SET ativo = $2 WHERE id = $1`, id, ativo)
		return &auditoria.Registro{De: map[string]any{"ativo": de.Ativo}, Para: map[string]any{"ativo": ativo}}, err
	})
}

// TrocarImagem grava a chave nova, ou nenhuma se ela vier vazia. Devolve a anterior, que precisa ser apagada do armazém.
func (b *Banners) TrocarImagem(ctx context.Context, ator, loja, id, chave string) (anterior string, err error) {
	err = b.alterar(ctx, ator, loja, id, func(tx pgx.Tx, de Banner) (*auditoria.Registro, error) {
		if de.Imagem == chave {
			return nil, nil
		}
		anterior = de.Imagem
		_, err := tx.Exec(ctx, `UPDATE banners SET imagem = NULLIF($2, '') WHERE id = $1`, id, chave)
		return &auditoria.Registro{De: map[string]any{"imagem": de.Imagem}, Para: map[string]any{"imagem": chave}}, err
	})
	return anterior, err
}

// Excluir devolve a imagem, que precisa ser apagada do armazém.
func (b *Banners) Excluir(ctx context.Context, ator, loja, id string) (imagem string, err error) {
	err = b.alterar(ctx, ator, loja, id, func(tx pgx.Tx, de Banner) (*auditoria.Registro, error) {
		imagem = de.Imagem
		_, err := tx.Exec(ctx, `DELETE FROM banners WHERE id = $1`, id)
		return &auditoria.Registro{Acao: "banner.excluiu", De: de.Campos}, err
	})
	return imagem, err
}
