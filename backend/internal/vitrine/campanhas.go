package vitrine

import (
	"context"

	"github.com/jackc/pgx/v5"

	"konkilojaslocais/backend/internal/database"
	"konkilojaslocais/backend/internal/descontos"
)

const fotosNaFaixa = 3

// Faixa é o convite para a página de uma campanha.
type Faixa struct {
	Slug   string   `json:"slug"`
	Titulo string   `json:"titulo"`
	Texto  string   `json:"texto"`
	Fotos  []string `json:"fotos"` // dos primeiros produtos
}

// PaginaDoGrupo é a página de uma campanha ou de uma coleção.
type PaginaDoGrupo struct {
	Titulo string `json:"titulo"`
	Texto  string `json:"texto"`
	Fim    string `json:"fim"`  // vazio nas coleções
	Loja   string `json:"loja"` // nome; vazio nas campanhas do site
	Lista
}

// faixas de um espaço do site ou de uma loja. Sem produto na vitrine, a campanha não aparece.
func (v *Vitrine) faixas(ctx context.Context, loja, espaco string) ([]Faixa, error) {
	linhas, err := v.db.Query(ctx, `
		SELECT r.slug, r.titulo, r.texto, array_remove(n.fotos, '') FROM campanhas_no_ar r, LATERAL (
			SELECT array_agg(y.foto) AS fotos FROM (
				SELECT `+primeiraFoto+` AS foto `+origem+` AND p.id IN (SELECT produto_id FROM campanha_produtos WHERE campanha_id = r.id)
				`+recentes+`LIMIT $3) y) n
		WHERE r.loja_id IS NOT DISTINCT FROM NULLIF($1, '')::uuid AND ($2 = '' OR r.espaco = $2) AND n.fotos IS NOT NULL`+descontos.Ordem, loja, espaco, fotosNaFaixa)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(linhas, pgx.RowToStructByPos[Faixa])
}

// CampanhasDoSite traz as que estão no ar, em qualquer espaço. As das lojas só aparecem na página de cada uma.
func (v *Vitrine) CampanhasDoSite(ctx context.Context) ([]Faixa, error) {
	return v.faixas(ctx, "", "")
}

// Campanha do site ou, com o slug de uma loja, dela. Só enquanto está no ar.
func (v *Vitrine) Campanha(ctx context.Context, slugLoja, slug string, pagina int) (p PaginaDoGrupo, err error) {
	var loja string
	if slugLoja != "" {
		id, l, err := v.loja(ctx, slugLoja)
		if err != nil {
			return p, err
		}
		loja, p.Loja = id, l.Nome
	}
	var id string
	if err := v.db.QueryRow(ctx, `SELECT id, titulo, texto, fim::text FROM campanhas_no_ar WHERE loja_id IS NOT DISTINCT FROM NULLIF($1, '')::uuid AND slug = $2`, loja, slug).
		Scan(&id, &p.Titulo, &p.Texto, &p.Fim); err != nil {
		return p, database.Traduzir(err, "", "")
	}
	p.Lista, err = v.Buscar(ctx, Filtro{Grupo: id, Pagina: pagina})
	return p, err
}
