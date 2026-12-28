// Package colecoes cuida dos grupos de produtos que a loja monta, sem período e com página própria.
package colecoes

import (
	"context"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"konkilojaslocais/backend/internal/auditoria"
	"konkilojaslocais/backend/internal/database"
	"konkilojaslocais/backend/internal/descontos"
	"konkilojaslocais/backend/internal/regras"
	"konkilojaslocais/backend/internal/slug"
)

const maximoProdutos = 200

type Campos struct {
	Nome      string   `json:"nome"`
	Descricao string   `json:"descricao"`
	Produtos  []string `json:"produtos"` // ids
}

func (c *Campos) conferir() error {
	c.Nome, c.Descricao = strings.Join(strings.Fields(c.Nome), " "), strings.Join(strings.Fields(c.Descricao), " ")
	c.Produtos = append([]string{}, c.Produtos...)
	slices.Sort(c.Produtos)
	c.Produtos = slices.Compact(c.Produtos)
	switch {
	case c.Nome == "" || utf8.RuneCountInString(c.Nome) > 60:
		return regras.Recusa("Informe o nome, com até 60 letras.")
	case utf8.RuneCountInString(c.Descricao) > 120:
		return regras.Recusa("A descrição pode ter até 120 letras.")
	case len(c.Produtos) == 0:
		return regras.Recusa("Escolha pelo menos um produto.")
	case len(c.Produtos) > maximoProdutos:
		return regras.Recusa("Escolha até 200 produtos.")
	}
	return nil
}

type Colecao struct {
	ID         string              `json:"id"`
	Slug       string              `json:"slug"`
	Nome       string              `json:"nome"`
	Descricao  string              `json:"descricao"`
	Publica    bool                `json:"publica"`
	Escolhidos []descontos.Produto `json:"escolhidos"`
}

type Lista struct {
	// Zero se o plano não inclui coleções. Nulo sem licença.
	Limite   *int      `json:"limite"`
	Colecoes []Colecao `json:"colecoes"`
}

type Colecoes struct{ db *pgxpool.Pool }

func Novas(db *pgxpool.Pool) *Colecoes { return &Colecoes{db} }

// Listar traz as mais novas primeiro, como na página da loja.
func (c *Colecoes) Listar(ctx context.Context, loja string) (l Lista, err error) {
	if err := c.db.QueryRow(ctx, `SELECT limite_de_colecoes($1)`, loja).Scan(&l.Limite); err != nil {
		return l, err
	}
	linhas, err := c.db.Query(ctx, `
		SELECT r.id, r.slug, r.nome, r.descricao, r.publica, (SELECT COALESCE(jsonb_agg(`+descontos.ProdutoJSON+` ORDER BY lower(p.nome), p.id), '[]')
			FROM colecao_produtos x JOIN produtos p ON p.id = x.produto_id WHERE x.colecao_id = r.id)
		FROM colecoes r WHERE r.loja_id = $1 ORDER BY r.id DESC`, loja)
	if err != nil {
		return l, err
	}
	l.Colecoes, err = pgx.CollectRows(linhas, pgx.RowToStructByPos[Colecao])
	return l, err
}

// conferirVaga é chamada com a loja travada: duas coleções ao mesmo tempo não podem passar do limite.
func conferirVaga(ctx context.Context, tx pgx.Tx, loja string) error {
	var limite *int
	var emUso int
	if err := tx.QueryRow(ctx, `SELECT limite_de_colecoes($1), (SELECT count(*) FROM colecoes WHERE loja_id = $1)`, loja).Scan(&limite, &emUso); err != nil {
		return err
	}
	switch {
	case limite == nil:
		return regras.Recusa("A loja está sem licença. Para criar coleções, fale com a plataforma.")
	case *limite == 0:
		return regras.Recusa("O plano da loja não inclui coleções.")
	case emUso >= *limite:
		return regras.Recusa("A loja chegou ao limite de coleções do plano. Para criar outra, exclua uma.")
	}
	return nil
}

// enderecoLivre cria o fim do endereço da página: "verao", ou "verao-2" se já houver outra na loja.
func enderecoLivre(ctx context.Context, tx pgx.Tx, loja, nome string) (string, error) {
	base := slug.Criar(nome)
	if base == "" {
		base = "colecao"
	}
	linhas, err := tx.Query(ctx, `SELECT slug FROM colecoes WHERE loja_id = $1 AND (slug = $2 OR slug LIKE $2 || '-%')`, loja, base)
	if err != nil {
		return "", err
	}
	usados, err := pgx.CollectRows(linhas, pgx.RowTo[string])
	return slug.Livre(base, usados), err
}

func gravarProdutos(ctx context.Context, tx pgx.Tx, loja, id string, produtos []string) error {
	if _, err := tx.Exec(ctx, `DELETE FROM colecao_produtos WHERE colecao_id = $1`, id); err != nil {
		return err
	}
	t, err := tx.Exec(ctx, `INSERT INTO colecao_produtos (colecao_id, produto_id) SELECT $1, id FROM produtos WHERE id::text = ANY ($2) AND loja_id = $3`, id, produtos, loja)
	if err != nil {
		return err
	}
	if int(t.RowsAffected()) != len(produtos) {
		return regras.Recusa("Algum produto escolhido não existe mais. Recarregue a página.")
	}
	return nil
}

// Criar já mostra a coleção na página da loja.
func (c *Colecoes) Criar(ctx context.Context, ator, loja string, x Campos) (id string, err error) {
	if err := x.conferir(); err != nil {
		return "", err
	}
	err = pgx.BeginFunc(ctx, c.db, func(tx pgx.Tx) error {
		if err := descontos.TravarLoja(ctx, tx, loja); err != nil {
			return err
		}
		if err := conferirVaga(ctx, tx, loja); err != nil {
			return err
		}
		endereco, err := enderecoLivre(ctx, tx, loja, x.Nome)
		if err != nil {
			return err
		}
		if err := tx.QueryRow(ctx, `INSERT INTO colecoes (loja_id, nome, slug, descricao) VALUES ($1, $2, $3, $4) RETURNING id`, loja, x.Nome, endereco, x.Descricao).Scan(&id); err != nil {
			return err
		}
		if err := gravarProdutos(ctx, tx, loja, id, x.Produtos); err != nil {
			return err
		}
		return auditoria.Registrar(ctx, tx, auditoria.Registro{Usuario: ator, Loja: loja, Acao: "colecao.criou", Alvo: id, Para: x})
	})
	return id, database.Traduzir(err, "", "")
}

// abrir trava a coleção, que precisa ser da loja.
func abrir(ctx context.Context, tx pgx.Tx, loja, id string) (x Campos, publica bool, err error) {
	if err := descontos.TravarLoja(ctx, tx, loja); err != nil {
		return x, false, err
	}
	err = tx.QueryRow(ctx, `
		SELECT r.nome, r.descricao, r.publica, ARRAY(SELECT x.produto_id::text FROM colecao_produtos x WHERE x.colecao_id = r.id ORDER BY 1)
		FROM colecoes r WHERE r.loja_id = $1 AND r.id::text = $2`, loja, id).Scan(&x.Nome, &x.Descricao, &publica, &x.Produtos)
	return x, publica, err
}

// Mudar não mexe no endereço: o link já pode ter sido divulgado.
func (c *Colecoes) Mudar(ctx context.Context, ator, loja, id string, x Campos) error {
	if err := x.conferir(); err != nil {
		return err
	}
	err := pgx.BeginFunc(ctx, c.db, func(tx pgx.Tx) error {
		de, _, err := abrir(ctx, tx, loja, id)
		if err != nil {
			return err
		}
		antes, depois, err := auditoria.Diferencas(de, x)
		if err != nil || len(depois) == 0 {
			return err
		}
		if _, err := tx.Exec(ctx, `UPDATE colecoes SET nome = $2, descricao = $3 WHERE id = $1`, id, x.Nome, x.Descricao); err != nil {
			return err
		}
		if err := gravarProdutos(ctx, tx, loja, id, x.Produtos); err != nil {
			return err
		}
		return auditoria.Registrar(ctx, tx, auditoria.Registro{Usuario: ator, Loja: loja, Acao: "colecao.mudou", Alvo: id, De: antes, Para: depois})
	})
	return database.Traduzir(err, "", "")
}

// Mostrar ou esconder vale na hora. Escondida, ela continua contando no plano.
func (c *Colecoes) Mostrar(ctx context.Context, ator, loja, id string, publica bool) error {
	err := pgx.BeginFunc(ctx, c.db, func(tx pgx.Tx) error {
		_, antes, err := abrir(ctx, tx, loja, id)
		if err != nil || antes == publica {
			return err
		}
		if _, err := tx.Exec(ctx, `UPDATE colecoes SET publica = $2 WHERE id = $1`, id, publica); err != nil {
			return err
		}
		return auditoria.Registrar(ctx, tx, auditoria.Registro{Usuario: ator, Loja: loja, Acao: "colecao.mudou", Alvo: id,
			De: map[string]any{"publica": antes}, Para: map[string]any{"publica": publica}})
	})
	return database.Traduzir(err, "", "")
}

// Excluir não mexe nos produtos: eles só deixam de estar na coleção.
func (c *Colecoes) Excluir(ctx context.Context, ator, loja, id string) error {
	err := pgx.BeginFunc(ctx, c.db, func(tx pgx.Tx) error {
		de, _, err := abrir(ctx, tx, loja, id)
		if err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `DELETE FROM colecoes WHERE id = $1`, id); err != nil {
			return err
		}
		return auditoria.Registrar(ctx, tx, auditoria.Registro{Usuario: ator, Loja: loja, Acao: "colecao.excluiu", Alvo: id, De: de})
	})
	return database.Traduzir(err, "", "")
}
