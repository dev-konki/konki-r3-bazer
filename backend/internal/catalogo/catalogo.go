// Package catalogo cuida das categorias e subcategorias, definidas pela plataforma para todas as lojas.
package catalogo

import (
	"context"
	"errors"
	"maps"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/text/unicode/norm"

	"konkilojaslocais/backend/internal/auditoria"
	"konkilojaslocais/backend/internal/regras"
)

type Subcategoria struct {
	ID       string `json:"id"`
	Nome     string `json:"nome"`
	Produtos int    `json:"produtos"`
}

type Categoria struct {
	ID            string         `json:"id"`
	Nome          string         `json:"nome"`
	Ativa         bool           `json:"ativa"`
	Subcategorias []Subcategoria `json:"subcategorias"`
}

type Catalogo struct{ db *pgxpool.Pool }

func Novo(db *pgxpool.Pool) *Catalogo { return &Catalogo{db} }

const (
	categoriaRepetida    = regras.Recusa("Já existe uma categoria com esse nome.")
	subcategoriaRepetida = regras.Recusa("Já existe uma subcategoria com esse nome nesta categoria.")
)

// Listar devolve todas, inclusive as desligadas, na ordem da vitrine.
func (c *Catalogo) Listar(ctx context.Context) ([]Categoria, error) {
	lista := []Categoria{}
	posicao := map[string]int{}
	linhas, err := c.db.Query(ctx, `
		SELECT c.id, c.nome, c.ativa, s.id, s.nome, (SELECT count(*) FROM produtos p WHERE p.subcategoria_id = s.id)
		FROM categorias c LEFT JOIN subcategorias s ON s.categoria_id = c.id
		ORDER BY c.ordem, c.id, s.ordem, s.id`)
	if err != nil {
		return nil, err
	}
	defer linhas.Close()
	for linhas.Next() {
		cat := Categoria{Subcategorias: []Subcategoria{}}
		var id, nome *string // nulos na categoria ainda sem subcategorias
		var produtos int
		if err := linhas.Scan(&cat.ID, &cat.Nome, &cat.Ativa, &id, &nome, &produtos); err != nil {
			return nil, err
		}
		i, ja := posicao[cat.ID]
		if !ja {
			i = len(lista)
			posicao[cat.ID] = i
			lista = append(lista, cat)
		}
		if id != nil {
			lista[i].Subcategorias = append(lista[i].Subcategorias, Subcategoria{*id, *nome, produtos})
		}
	}
	return lista, linhas.Err()
}

func (c *Catalogo) CriarCategoria(ctx context.Context, ator, nome string) (id string, err error) {
	nome, slug, err := conferirNome(nome)
	if err != nil {
		return "", err
	}
	err = pgx.BeginFunc(ctx, c.db, func(tx pgx.Tx) error {
		if err := tx.QueryRow(ctx, `
			INSERT INTO categorias (nome, slug, ordem) SELECT $1, $2, COALESCE(max(ordem), 0) + 1 FROM categorias
			RETURNING id`, nome, slug).Scan(&id); err != nil {
			return err
		}
		return auditoria.Registrar(ctx, tx, auditoria.Registro{Usuario: ator, Acao: "categoria.criou", Alvo: id, Para: dados{"nome": nome}})
	})
	return id, traduzir(err, categoriaRepetida, "")
}

// MudancaCategoria altera só os campos informados.
type MudancaCategoria struct {
	Nome  *string `json:"nome"`
	Ativa *bool   `json:"ativa"`
}

func (c *Catalogo) MudarCategoria(ctx context.Context, ator, id string, m MudancaCategoria) error {
	err := pgx.BeginFunc(ctx, c.db, func(tx pgx.Tx) error {
		var nome, slug string
		var ativa bool
		if err := tx.QueryRow(ctx, `SELECT nome, slug, ativa FROM categorias WHERE id::text = $1 FOR UPDATE`, id).
			Scan(&nome, &slug, &ativa); err != nil {
			return err
		}
		de := dados{"nome": nome, "ativa": ativa}
		if m.Nome != nil {
			var err error
			if nome, slug, err = conferirNome(*m.Nome); err != nil {
				return err
			}
		}
		if m.Ativa != nil {
			ativa = *m.Ativa
		}
		if _, err := tx.Exec(ctx, `UPDATE categorias SET nome = $2, slug = $3, ativa = $4 WHERE id = $1`, id, nome, slug, ativa); err != nil {
			return err
		}
		para := dados{"nome": nome, "ativa": ativa}
		if maps.Equal(de, para) {
			return nil
		}
		return auditoria.Registrar(ctx, tx, auditoria.Registro{Usuario: ator, Acao: "categoria.mudou", Alvo: id, De: de, Para: para})
	})
	return traduzir(err, categoriaRepetida, "")
}

func (c *Catalogo) ExcluirCategoria(ctx context.Context, ator, id string) error {
	return c.excluir(ctx, ator, id, "categoria", `DELETE FROM categorias WHERE id::text = $1 RETURNING nome`,
		"Exclua as subcategorias antes.")
}

// OrdenarCategorias recebe todos os ids, na ordem nova.
func (c *Catalogo) OrdenarCategorias(ctx context.Context, ator string, ids []string) error {
	return pgx.BeginFunc(ctx, c.db, func(tx pgx.Tx) error {
		linhas, err := tx.Query(ctx, `SELECT id::text FROM categorias ORDER BY id FOR UPDATE`)
		if err != nil {
			return err
		}
		atuais, err := pgx.CollectRows(linhas, pgx.RowTo[string])
		if err != nil {
			return err
		}
		if pedidos := slices.Sorted(slices.Values(ids)); !slices.Equal(pedidos, slices.Sorted(slices.Values(atuais))) {
			return regras.Recusa("As categorias mudaram enquanto você ordenava. Confira e tente de novo.")
		}
		if _, err := tx.Exec(ctx, `
			UPDATE categorias c SET ordem = n.ordem FROM unnest($1::uuid[]) WITH ORDINALITY n (id, ordem) WHERE c.id = n.id`, ids); err != nil {
			return err
		}
		return auditoria.Registrar(ctx, tx, auditoria.Registro{Usuario: ator, Acao: "categoria.ordenou", Para: dados{"ids": ids}})
	})
}

func (c *Catalogo) CriarSubcategoria(ctx context.Context, ator, categoria, nome string) (id string, err error) {
	nome, slug, err := conferirNome(nome)
	if err != nil {
		return "", err
	}
	err = pgx.BeginFunc(ctx, c.db, func(tx pgx.Tx) error {
		if err := tx.QueryRow(ctx, `
			INSERT INTO subcategorias (categoria_id, nome, slug, ordem)
			SELECT c.id, $2, $3, (SELECT COALESCE(max(ordem), 0) + 1 FROM subcategorias WHERE categoria_id = c.id)
			FROM categorias c WHERE c.id::text = $1
			RETURNING id`, categoria, nome, slug).Scan(&id); err != nil {
			return err
		}
		return auditoria.Registrar(ctx, tx, auditoria.Registro{Usuario: ator, Acao: "subcategoria.criou", Alvo: id,
			Para: dados{"nome": nome, "categoriaId": categoria}})
	})
	return id, traduzir(err, subcategoriaRepetida, "")
}

// MudancaSubcategoria altera só os campos informados. Os produtos acompanham a subcategoria.
type MudancaSubcategoria struct {
	Nome        *string `json:"nome"`
	CategoriaID *string `json:"categoriaId"`
}

func (c *Catalogo) MudarSubcategoria(ctx context.Context, ator, id string, m MudancaSubcategoria) error {
	err := pgx.BeginFunc(ctx, c.db, func(tx pgx.Tx) error {
		var nome, slug, categoria string
		if err := tx.QueryRow(ctx, `SELECT nome, slug, categoria_id FROM subcategorias WHERE id::text = $1 FOR UPDATE`, id).
			Scan(&nome, &slug, &categoria); err != nil {
			return err
		}
		de := dados{"nome": nome, "categoriaId": categoria}
		if m.Nome != nil {
			var err error
			if nome, slug, err = conferirNome(*m.Nome); err != nil {
				return err
			}
		}
		if m.CategoriaID != nil && *m.CategoriaID != categoria {
			categoria = *m.CategoriaID
			// Na categoria nova, entra no fim.
			if err := tx.QueryRow(ctx, `
				UPDATE subcategorias SET ordem = (SELECT COALESCE(max(ordem), 0) + 1 FROM subcategorias WHERE categoria_id = c.id)
				FROM categorias c WHERE subcategorias.id = $1 AND c.id::text = $2 RETURNING c.id`, id, categoria).Scan(&categoria); err != nil {
				return err
			}
		}
		if _, err := tx.Exec(ctx, `UPDATE subcategorias SET nome = $2, slug = $3, categoria_id = $4 WHERE id = $1`, id, nome, slug, categoria); err != nil {
			return err
		}
		para := dados{"nome": nome, "categoriaId": categoria}
		if maps.Equal(de, para) {
			return nil
		}
		return auditoria.Registrar(ctx, tx, auditoria.Registro{Usuario: ator, Acao: "subcategoria.mudou", Alvo: id, De: de, Para: para})
	})
	return traduzir(err, subcategoriaRepetida, "")
}

func (c *Catalogo) ExcluirSubcategoria(ctx context.Context, ator, id string) error {
	return c.excluir(ctx, ator, id, "subcategoria", `DELETE FROM subcategorias WHERE id::text = $1 RETURNING nome`,
		"Mova os produtos para outra subcategoria antes de excluir.")
}

type dados = map[string]any

// excluir deixa o próprio banco recusar o que está em uso, mesmo que o uso comece no mesmo instante.
func (c *Catalogo) excluir(ctx context.Context, ator, id, tipo, sql string, emUso regras.Recusa) error {
	err := pgx.BeginFunc(ctx, c.db, func(tx pgx.Tx) error {
		var nome string
		if err := tx.QueryRow(ctx, sql, id).Scan(&nome); err != nil {
			return err
		}
		return auditoria.Registrar(ctx, tx, auditoria.Registro{Usuario: ator, Acao: tipo + ".excluiu", Alvo: id, De: dados{"nome": nome}})
	})
	return traduzir(err, "", emUso)
}

// traduzir troca as recusas do banco pelas nossas.
func traduzir(err error, repetido, emUso regras.Recusa) error {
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

// conferirNome devolve o nome sem espaços sobrando e o slug, que não deixa dois nomes iguais a menos de acentos.
func conferirNome(nome string) (string, string, error) {
	nome = strings.Join(strings.Fields(nome), " ")
	slug := criarSlug(nome)
	if slug == "" || utf8.RuneCountInString(nome) > 60 {
		return "", "", regras.Recusa("Informe o nome, com até 60 letras.")
	}
	return nome, slug, nil
}

func criarSlug(texto string) string {
	var b strings.Builder
	for _, r := range norm.NFD.String(strings.ToLower(texto)) {
		switch {
		case r >= 'a' && r <= 'z' || r >= '0' && r <= '9':
			b.WriteRune(r)
		case !unicode.Is(unicode.Mn, r): // os acentos somem; o resto separa
			b.WriteByte(' ')
		}
	}
	return strings.Join(strings.Fields(b.String()), "-")
}
