package estatisticas

import (
	"context"

	"github.com/jackc/pgx/v5"

	"konkilojaslocais/backend/internal/database"
)

// Relatorio é o que a plataforma vê: todas as lojas juntas.
type Relatorio struct {
	Periodo
	Hoje   Hoje   `json:"hoje"`
	Meses  []Mes  `json:"meses"`  // os 12 últimos, com o atual
	Planos []Item `json:"planos"` // lojas com licença valendo em cada plano; por fim, as sem licença
	// Os 5 primeiros de cada lista no período.
	Visitadas  []DeLoja `json:"visitadas"`  // páginas da loja e dos produtos dela
	Contatadas []DeLoja `json:"contatadas"` // WhatsApp e outros contatos
	Produtos   []DeLoja `json:"produtos"`   // mais vistos
	Cupons     []Item   `json:"cupons"`     // da plataforma, somando as lojas
}

type Hoje struct {
	Lojas             int `json:"lojas"`
	LojasNaVitrine    int `json:"lojasNaVitrine"`
	ProdutosNaVitrine int `json:"produtosNaVitrine"`
	Clientes          int `json:"clientes"`
	// Lojas cuja última licença termina em até 30 dias, sem outra contratada depois.
	Vencendo int `json:"vencendo"`
	// Das licenças em vigor, com o preço de 3 ou 12 meses dividido por mês. É o contratado, não o recebido.
	ReceitaCentavos int64 `json:"receitaCentavos"`
}

// Mes traz os totais no fim dele. Só entra quem ainda existe: o que foi excluído não deixa rastro.
type Mes struct {
	Mes      string `json:"mes"` // 2026-12
	Lojas    int    `json:"lojas"`
	Produtos int    `json:"produtos"`
	Clientes int    `json:"clientes"`
}

type DeLoja struct {
	LojaID  string `json:"lojaId"`
	Nome    string `json:"nome"`
	Quantos int    `json:"quantos"`
}

func (e *Estatisticas) DaPlataforma(ctx context.Context, dias int) (r Relatorio, err error) {
	err = e.ler(ctx, dias, func(tx pgx.Tx) (err error) {
		if r.Periodo, err = periodo(ctx, tx, nil, dias); err != nil {
			return err
		}
		h := &r.Hoje
		if err := tx.QueryRow(ctx, `SELECT
			(SELECT count(*) FROM lojas), (SELECT count(*) FROM lojas_visiveis),
			(SELECT count(*) FROM produtos p JOIN lojas_visiveis l ON l.id = p.loja_id JOIN subcategorias s ON s.id = p.subcategoria_id
				JOIN categorias c ON c.id = s.categoria_id AND c.ativa WHERE p.publicado_ate >= `+database.Hoje+`),
			(SELECT count(*) FROM clientes),
			(SELECT count(*) FROM (SELECT max(fim) AS fim FROM licencas GROUP BY loja_id) x WHERE fim BETWEEN `+database.Hoje+` AND `+database.Hoje+` + 30),
			(SELECT COALESCE(round(sum(preco_centavos::numeric / periodo_meses)), 0)::bigint FROM licencas WHERE `+database.Hoje+` BETWEEN inicio AND fim)`).
			Scan(&h.Lojas, &h.LojasNaVitrine, &h.ProdutosNaVitrine, &h.Clientes, &h.Vencendo, &h.ReceitaCentavos); err != nil {
			return err
		}
		if r.Meses, err = listar[Mes](ctx, tx, `
			SELECT to_char(m, 'YYYY-MM'), (SELECT count(*) FROM lojas WHERE criado_em < f), (SELECT count(*) FROM produtos WHERE criado_em < f), (SELECT count(*) FROM clientes WHERE criado_em < f)
			FROM generate_series(date_trunc('month', `+database.Hoje+`::timestamp) - interval '11 months', date_trunc('month', `+database.Hoje+`::timestamp), interval '1 month') m,
				LATERAL (SELECT (m + interval '1 month') AT TIME ZONE 'America/Sao_Paulo' AS f) x ORDER BY m`); err != nil {
			return err
		}
		if r.Planos, err = listar[Item](ctx, tx, `
			WITH atual AS (
				SELECT l.id, (SELECT li.plano_id FROM licencas li WHERE li.loja_id = l.id AND `+database.Hoje+` BETWEEN li.inicio AND li.fim + li.dias_tolerancia
					ORDER BY li.inicio DESC LIMIT 1) AS plano_id FROM lojas l
			)
			SELECT nome, quantos FROM (
				SELECT p.nome, (SELECT count(*) FROM atual WHERE plano_id = p.id) AS quantos, false AS sem, p.preco_centavos / p.periodo_meses AS preco FROM planos p
				UNION ALL SELECT 'Sem licença', count(*), true, 0 FROM atual WHERE plano_id IS NULL
			) x ORDER BY sem, preco, nome`); err != nil {
			return err
		}
		const visitas, contatos = `a.tipo = 'visita'`, `a.tipo IN ('whatsapp', 'contato')`
		lojas := func(quais string) ([]DeLoja, error) {
			return listar[DeLoja](ctx, tx, `
				SELECT l.id::text, l.nome, sum(a.quantos)::bigint FROM acessos_por_dia a JOIN lojas l ON l.id = a.loja_id
				WHERE a.dia >= $1::date AND `+quais+` GROUP BY l.id ORDER BY 3 DESC, l.nome, l.id LIMIT 5`, r.Inicio)
		}
		if r.Visitadas, err = lojas(visitas); err != nil {
			return err
		}
		if r.Contatadas, err = lojas(contatos); err != nil {
			return err
		}
		if r.Produtos, err = listar[DeLoja](ctx, tx, `
			SELECT l.id::text, p.nome || ', ' || l.nome, sum(a.quantos)::bigint
			FROM acessos_por_dia a JOIN produtos p ON p.id = a.produto_id JOIN lojas l ON l.id = a.loja_id
			WHERE a.dia >= $1::date AND `+visitas+` GROUP BY p.id, l.id ORDER BY 3 DESC, 2, p.id LIMIT 5`, r.Inicio); err != nil {
			return err
		}
		r.Cupons, err = listar[Item](ctx, tx, `
			SELECT c.codigo, count(*) FROM cupom_usos u JOIN cupons c ON c.id = u.cupom_id
			WHERE c.loja_id IS NULL AND (u.criado_em AT TIME ZONE 'America/Sao_Paulo')::date >= $1::date
			GROUP BY c.id ORDER BY 2 DESC, 1 LIMIT 5`, r.Inicio)
		return err
	})
	return r, err
}

func listar[T any](ctx context.Context, tx pgx.Tx, sql string, args ...any) ([]T, error) {
	linhas, err := tx.Query(ctx, sql, args...)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(linhas, pgx.RowToStructByPos[T])
}
