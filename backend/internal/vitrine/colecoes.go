package vitrine

import (
	"context"

	"github.com/jackc/pgx/v5"

	"konkilojaslocais/backend/internal/database"
)

const colecoesNoInicio = 4

// Colecao é o cartão que leva à página de uma coleção.
type Colecao struct {
	Slug      string   `json:"slug"`
	Nome      string   `json:"nome"`
	Descricao string   `json:"descricao"`
	Fotos     []string `json:"fotos"` // dos primeiros produtos
	Produtos  int      `json:"produtos"`
	Loja      string   `json:"loja"` // slug
	NomeLoja  string   `json:"nomeLoja"`
}

// Sem produto na vitrine, a coleção não aparece.
const colunasDaColecao = `r.id, r.loja_id, r.slug, r.nome, r.descricao, array_remove(n.fotos, '') AS fotos, n.total, v.slug AS loja, v.nome AS nome_loja
	FROM colecoes r JOIN lojas_visiveis v ON v.id = r.loja_id, LATERAL (
		SELECT array_agg(y.foto ORDER BY y.posicao) FILTER (WHERE y.posicao <= 3) AS fotos, count(*) AS total FROM (
			SELECT ` + primeiraFoto + ` AS foto, row_number() OVER (` + recentes + `) AS posicao ` + origem + `
			AND p.id IN (SELECT produto_id FROM colecao_produtos WHERE colecao_id = r.id)) y) n
	WHERE r.publica AND n.total > 0 AND limite_de_colecoes(r.loja_id) > 0`

// colecoesDaLoja traz as mais novas primeiro.
func (v *Vitrine) colecoesDaLoja(ctx context.Context, loja string) ([]Colecao, error) {
	return v.colecoes(ctx, `SELECT slug, nome, descricao, fotos, total, loja, nome_loja FROM (SELECT `+colunasDaColecao+` AND r.loja_id = $1) x ORDER BY id DESC`, loja)
}

// colecoesRecentes traz só a mais nova de cada loja, para uma só não ocupar tudo.
func (v *Vitrine) colecoesRecentes(ctx context.Context) ([]Colecao, error) {
	return v.colecoes(ctx, `
		SELECT slug, nome, descricao, fotos, total, loja, nome_loja FROM (
			SELECT DISTINCT ON (loja_id) * FROM (SELECT `+colunasDaColecao+`) x ORDER BY loja_id, id DESC) y
		ORDER BY id DESC LIMIT $1`, colecoesNoInicio)
}

func (v *Vitrine) colecoes(ctx context.Context, sql string, args ...any) ([]Colecao, error) {
	linhas, err := v.db.Query(ctx, sql, args...)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(linhas, pgx.RowToStructByPos[Colecao])
}

// Colecao de uma loja, com uma página de produtos.
func (v *Vitrine) Colecao(ctx context.Context, slugLoja, slug string, pagina int) (p PaginaDoGrupo, err error) {
	loja, l, err := v.loja(ctx, slugLoja)
	if err != nil {
		return p, err
	}
	p.Loja = l.Nome
	var id string
	if err := v.db.QueryRow(ctx, `SELECT id, nome, descricao FROM colecoes WHERE loja_id = $1 AND slug = $2 AND publica AND limite_de_colecoes(loja_id) > 0`, loja, slug).
		Scan(&id, &p.Titulo, &p.Texto); err != nil {
		return p, database.Traduzir(err, "", "")
	}
	p.Lista, err = v.Buscar(ctx, Filtro{Grupo: id, Pagina: pagina})
	return p, err
}
