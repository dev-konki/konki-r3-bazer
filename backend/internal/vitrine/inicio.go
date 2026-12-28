package vitrine

import (
	"context"

	"github.com/jackc/pgx/v5"
)

const (
	recentesNoInicio = 8
	recentesPorLoja  = 2 // para uma loja só não ocupar tudo
	lojasNoInicio    = 6
)

type Inicio struct {
	Secoes   []Secao       `json:"secoes"`
	Recentes []Cartao      `json:"recentes"`
	Lojas    []LojaNaLista `json:"lojas"`
	// Campanhas do site, nos dois espaços da página.
	NoTopo   []Faixa   `json:"noTopo"`
	NoMeio   []Faixa   `json:"noMeio"`
	Colecoes []Colecao `json:"colecoes"`
}

// Inicio traz as lojas que publicaram ou renovaram mais recentemente. As que não têm produtos ficam só na lista de lojas.
func (v *Vitrine) Inicio(ctx context.Context) (i Inicio, err error) {
	if i.Secoes, err = v.secoes(ctx, ""); err != nil {
		return i, err
	}
	if i.NoTopo, err = v.faixas(ctx, "", "inicio-topo"); err != nil {
		return i, err
	}
	if i.NoMeio, err = v.faixas(ctx, "", "inicio-meio"); err != nil {
		return i, err
	}
	if i.Colecoes, err = v.colecoesRecentes(ctx); err != nil {
		return i, err
	}
	linhas, err := v.db.Query(ctx, `
		WITH n AS (SELECT p.id, row_number() OVER (PARTITION BY p.loja_id`+recentes+`) AS posicao `+origem+`)
		SELECT `+cartao+` FROM n JOIN produtos p USING (id) JOIN lojas l ON l.id = p.loja_id `+promocao+`
		WHERE n.posicao <= $1`+recentes+`LIMIT $2`, recentesPorLoja, recentesNoInicio)
	if err != nil {
		return i, err
	}
	if i.Recentes, err = pgx.CollectRows(linhas, pgx.RowToStructByPos[Cartao]); err != nil {
		return i, err
	}
	linhas, err = v.db.Query(ctx, `
		WITH n AS (SELECT p.loja_id, count(*) AS produtos, max(p.publicado_em) AS ultimo `+origem+` GROUP BY p.loja_id)
		SELECT `+cartaoDaLoja+` FROM lojas_visiveis l JOIN n ON n.loja_id = l.id
		ORDER BY n.ultimo DESC NULLS LAST, l.id LIMIT $1`, lojasNoInicio)
	if err != nil {
		return i, err
	}
	i.Lojas, err = pgx.CollectRows(linhas, pgx.RowToStructByPos[LojaNaLista])
	return i, err
}
