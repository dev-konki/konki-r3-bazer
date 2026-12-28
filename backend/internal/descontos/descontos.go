package descontos

import (
	"context"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"konkilojaslocais/backend/internal/database"
	"konkilojaslocais/backend/internal/slug"
)

const (
	porBusca         = 30
	maximoNaConsulta = 200

	Publicado = `COALESCE(p.publicado_ate >= ` + database.Hoje + `, false)`
)

// Produto escolhido um a um, ou oferecido para escolher.
type Produto struct {
	ID             string `json:"id"`
	Nome           string `json:"nome"`
	PrecoCentavos  *int64 `json:"precoCentavos"`
	Publicado      bool   `json:"publicado"`
	AceitaPromocao bool   `json:"aceitaPromocao"`
	AceitaCupom    bool   `json:"aceitaCupom"`
}

// ProdutoJSON é um Produto a partir do p da consulta.
const ProdutoJSON = `jsonb_build_object('id', p.id, 'nome', p.nome, 'precoCentavos', p.preco_centavos, 'publicado', ` + Publicado + `,
	'aceitaPromocao', p.aceita_promocao, 'aceitaCupom', p.aceita_cupom)`

type Subcategoria struct {
	ID       string `json:"id"`
	Nome     string `json:"nome"`
	Produtos int    `json:"produtos"`
}

type Categoria struct {
	Subcategoria
	Subcategorias []Subcategoria `json:"subcategorias"`
}

type Descontos struct{ db *pgxpool.Pool }

func Novos(db *pgxpool.Pool) *Descontos { return &Descontos{db} }

// Categorias em que a loja tem produtos, mais as que algum desconto dela já usa.
func (d *Descontos) Categorias(ctx context.Context, loja string) ([]Categoria, error) {
	linhas, err := d.db.Query(ctx, `
		WITH usadas AS (
			SELECT x.subcategoria_id AS id FROM promocao_subcategorias x JOIN promocoes r ON r.id = x.promocao_id WHERE r.loja_id = $1
			UNION SELECT x.subcategoria_id FROM cupom_subcategorias x JOIN cupons r ON r.id = x.cupom_id WHERE r.loja_id = $1
			UNION SELECT s.id FROM promocao_categorias x JOIN promocoes r ON r.id = x.promocao_id JOIN subcategorias s USING (categoria_id) WHERE r.loja_id = $1
			UNION SELECT s.id FROM cupom_categorias x JOIN cupons r ON r.id = x.cupom_id JOIN subcategorias s USING (categoria_id) WHERE r.loja_id = $1)
		SELECT c.id, c.nome, sum(s.n)::int, jsonb_agg(jsonb_build_object('id', s.id, 'nome', s.nome, 'produtos', s.n) ORDER BY s.ordem, s.nome)
		FROM categorias c JOIN (
			SELECT s.id, s.nome, s.ordem, s.categoria_id, count(p.id) AS n FROM subcategorias s
			LEFT JOIN produtos p ON p.subcategoria_id = s.id AND p.loja_id = $1
			WHERE p.id IS NOT NULL OR s.id IN (SELECT id FROM usadas)
			GROUP BY s.id) s ON s.categoria_id = c.id
		GROUP BY c.id ORDER BY c.ordem, c.nome`, loja)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(linhas, func(l pgx.CollectableRow) (c Categoria, err error) {
		return c, l.Scan(&c.ID, &c.Nome, &c.Produtos, &c.Subcategorias)
	})
}

// Produtos que a loja pode escolher. Traz os 30 primeiros que combinam com a busca.
func (d *Descontos) Produtos(ctx context.Context, loja, busca string) ([]Produto, error) {
	// Só sobram letras, números e espaços: nada que o LIKE interprete.
	termos := []string{}
	for _, t := range strings.FieldsFunc(slug.Criar(busca), func(r rune) bool { return r == '-' }) {
		termos = append(termos, "%"+t+"%")
	}
	linhas, err := d.db.Query(ctx, `
		SELECT p.id, p.nome, p.preco_centavos, `+Publicado+`, p.aceita_promocao, p.aceita_cupom FROM produtos p
		WHERE p.loja_id = $1 AND p.busca LIKE ALL ($2::text[])
		ORDER BY `+Publicado+` DESC, lower(p.nome), p.id LIMIT $3`, loja, termos, porBusca)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(linhas, pgx.RowToStructByPos[Produto])
}

// DaLoja é um desconto de uma loja, para a plataforma consultar.
type DaLoja struct {
	Loja     string   `json:"loja"`
	Nome     string   `json:"nome"` // ou o código do cupom
	Tipo     string   `json:"tipo"`
	Quanto   int64    `json:"quanto"`
	Alcance  string   `json:"alcance"`
	Onde     []string `json:"onde"`
	Inicio   string   `json:"inicio"`
	Fim      string   `json:"fim"`
	Situacao string   `json:"situacao"`
}

type DasLojas struct {
	Promocoes []DaLoja `json:"promocoes"`
	Cupons    []DaLoja `json:"cupons"`
}

// DasLojas traz os não encerrados que acabam antes, até 200 de cada.
func (d *Descontos) DasLojas(ctx context.Context) (r DasLojas, err error) {
	listar := func(tipo, tabela, nome, situacao string) ([]DaLoja, error) {
		linhas, err := d.db.Query(ctx, `
			SELECT l.nome, `+nome+`, r.tipo, r.quanto, r.alcance, `+Onde(tipo)+`, r.inicio::text, r.fim::text, `+situacao+`
			FROM `+tabela+` r JOIN lojas l ON l.id = r.loja_id WHERE r.fim >= `+database.Hoje+Ordem+`LIMIT $1`, maximoNaConsulta)
		if err != nil {
			return nil, err
		}
		return pgx.CollectRows(linhas, pgx.RowToStructByPos[DaLoja])
	}
	if r.Promocoes, err = listar(Promocao, "promocoes", "r.nome", SituacaoNoPeriodo); err != nil {
		return r, err
	}
	r.Cupons, err = listar(Cupom, "cupons", "r.codigo", "situacao_do_cupom(r)")
	return r, err
}

// SituacaoNoPeriodo da promoção ou da campanha r. O plano é conferido à parte.
const SituacaoNoPeriodo = `CASE WHEN r.fim < ` + database.Hoje + ` THEN 'encerrada' WHEN NOT r.ativa THEN 'pausada'
	WHEN r.inicio > ` + database.Hoje + ` THEN 'agendada' ELSE 'noAr' END`
