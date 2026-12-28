// Package estatisticas conta o que acontece nas páginas das lojas. Guarda só somas por dia, sem nada de quem visitou.
package estatisticas

import (
	"context"
	"slices"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"konkilojaslocais/backend/internal/database"
	"konkilojaslocais/backend/internal/regras"
)

const (
	Visita           = "visita"
	WhatsApp         = "whatsapp"
	Contato          = "contato" // telefone, Instagram, site ou mapa
	Compartilhamento = "compartilhamento"
)

// Tipos do que é contado. Também estão na restrição de acessos_por_dia.
var Tipos = []string{Visita, WhatsApp, Contato, Compartilhamento}

// Periodos que a loja pode ver, em dias, com o de hoje. O último tem 13 semanas inteiras.
var Periodos = []int{7, 30, 91}

// Acesso é o que o site avisa. Produto vazio é a página da loja.
type Acesso struct {
	Tipo    string `json:"tipo"`
	Produto string `json:"produto"` // slug
}

type Estatisticas struct{ db *pgxpool.Pool }

func Novas(db *pgxpool.Pool) *Estatisticas { return &Estatisticas{db} }

// Contar soma um. Só conta o que os clientes conseguem abrir.
func (e *Estatisticas) Contar(ctx context.Context, loja string, a Acesso) error {
	if !slices.Contains(Tipos, a.Tipo) {
		return regras.Recusa("Tipo de acesso desconhecido.")
	}
	x, err := e.db.Exec(ctx, `
		INSERT INTO acessos_por_dia (loja_id, produto_id, dia, tipo, quantos)
		SELECT l.id, p.id, `+database.Hoje+`, $3, 1
		FROM lojas_visiveis l
		LEFT JOIN (produtos p JOIN subcategorias s ON s.id = p.subcategoria_id JOIN categorias c ON c.id = s.categoria_id AND c.ativa)
			ON p.loja_id = l.id AND p.slug = $2 AND p.publicado_ate >= `+database.Hoje+`
		WHERE l.slug = $1 AND ($2 = '' OR p.id IS NOT NULL)
		ON CONFLICT (loja_id, dia, tipo, produto_id) DO UPDATE SET quantos = acessos_por_dia.quantos + 1`, loja, a.Produto, a.Tipo)
	if err == nil && x.RowsAffected() == 0 {
		return regras.ErrNaoEncontrado
	}
	return err
}

type Numeros struct {
	VisitasLoja       int `json:"visitasLoja"`
	VisitasProdutos   int `json:"visitasProdutos"`
	WhatsApp          int `json:"whatsapp"`
	Contatos          int `json:"contatos"`
	Compartilhamentos int `json:"compartilhamentos"`
	Cupons            int `json:"cupons"` // usos registrados pela loja
}

type Item struct {
	Nome    string `json:"nome"`
	Quantos int    `json:"quantos"`
}

// Periodo traz os totais e o gráfico, de uma loja ou de todas.
type Periodo struct {
	// Primeiro dia com alguma contagem. Nulo se ainda não houve nenhuma.
	Desde  *string `json:"desde"`
	Inicio string  `json:"inicio"`
	Agora  Numeros `json:"agora"`
	// Do período de mesmo tamanho logo antes. Nulo se a contagem não o cobre inteiro.
	Antes *Numeros `json:"antes"`
	// Visitas à loja e aos produtos, um número por dia, de Inicio até hoje.
	PorDia []int `json:"porDia"`
}

// Resumo é o que uma loja vê.
type Resumo struct {
	Periodo
	// Os 5 produtos com mais de cada tipo.
	Produtos map[string][]Item `json:"produtos"`
	Cupons   []Item            `json:"cupons"`
}

// ler confere o período e lê tudo de uma vez: os totais precisam bater com o gráfico e com as listas.
func (e *Estatisticas) ler(ctx context.Context, dias int, fn func(tx pgx.Tx) error) error {
	if !slices.Contains(Periodos, dias) {
		return regras.Recusa("Escolha um dos períodos disponíveis.")
	}
	return pgx.BeginTxFunc(ctx, e.db, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly}, fn)
}

// periodo soma uma loja ou, se ela for nula, todas.
func periodo(ctx context.Context, tx pgx.Tx, loja *string, dias int) (r Periodo, err error) {
	var cobre bool
	if err := tx.QueryRow(ctx, `
		SELECT min(dia)::text, (`+database.Hoje+` - $2::int + 1)::text, COALESCE(min(dia) <= `+database.Hoje+` - 2 * $2::int + 1, false)
		FROM acessos_por_dia WHERE $1::uuid IS NULL OR loja_id = $1`, loja, dias).Scan(&r.Desde, &r.Inicio, &cobre); err != nil {
		return r, err
	}
	somar := func(n *Numeros, atras int) error {
		return tx.QueryRow(ctx, `
			SELECT COALESCE(sum(quantos) FILTER (WHERE tipo = 'visita' AND produto_id IS NULL), 0)::bigint,
				COALESCE(sum(quantos) FILTER (WHERE tipo = 'visita' AND produto_id IS NOT NULL), 0)::bigint,
				COALESCE(sum(quantos) FILTER (WHERE tipo = 'whatsapp'), 0)::bigint,
				COALESCE(sum(quantos) FILTER (WHERE tipo = 'contato'), 0)::bigint,
				COALESCE(sum(quantos) FILTER (WHERE tipo = 'compartilhamento'), 0)::bigint,
				(SELECT count(*) FROM cupom_usos WHERE ($1::uuid IS NULL OR loja_id = $1)
					AND (criado_em AT TIME ZONE 'America/Sao_Paulo')::date BETWEEN $2::date - $4::int AND $2::date - $4::int + $3::int - 1)
			FROM acessos_por_dia WHERE ($1::uuid IS NULL OR loja_id = $1) AND dia BETWEEN $2::date - $4::int AND $2::date - $4::int + $3::int - 1`,
			loja, r.Inicio, dias, atras).
			Scan(&n.VisitasLoja, &n.VisitasProdutos, &n.WhatsApp, &n.Contatos, &n.Compartilhamentos, &n.Cupons)
	}
	if err := somar(&r.Agora, 0); err != nil {
		return r, err
	}
	if cobre {
		r.Antes = &Numeros{}
		if err := somar(r.Antes, dias); err != nil {
			return r, err
		}
	}
	return r, tx.QueryRow(ctx, `
		SELECT array_agg(COALESCE(v.soma, 0) ORDER BY n) FROM generate_series(0, $3::int - 1) n
		LEFT JOIN (
			SELECT dia, sum(quantos)::bigint AS soma FROM acessos_por_dia
			WHERE ($1::uuid IS NULL OR loja_id = $1) AND tipo = 'visita' AND dia >= $2::date GROUP BY dia
		) v ON v.dia = $2::date + n`, loja, r.Inicio, dias).Scan(&r.PorDia)
}

func (e *Estatisticas) Ver(ctx context.Context, loja string, dias int) (r Resumo, err error) {
	err = e.ler(ctx, dias, func(tx pgx.Tx) (err error) {
		if r.Periodo, err = periodo(ctx, tx, &loja, dias); err != nil {
			return err
		}
		r.Produtos = map[string][]Item{}
		for _, t := range Tipos {
			r.Produtos[t] = []Item{}
		}
		linhas, err := tx.Query(ctx, `
			SELECT tipo, nome, soma FROM (
				SELECT a.tipo, p.nome, sum(a.quantos)::bigint AS soma, row_number() OVER (PARTITION BY a.tipo ORDER BY sum(a.quantos) DESC, p.nome, p.id) AS lugar
				FROM acessos_por_dia a JOIN produtos p ON p.id = a.produto_id WHERE a.loja_id = $1 AND a.dia >= $2::date GROUP BY a.tipo, p.id
			) x WHERE lugar <= 5 ORDER BY tipo, lugar`, loja, r.Inicio)
		if err != nil {
			return err
		}
		var tipo string
		var i Item
		if _, err := pgx.ForEachRow(linhas, []any{&tipo, &i.Nome, &i.Quantos}, func() error {
			r.Produtos[tipo] = append(r.Produtos[tipo], i)
			return nil
		}); err != nil {
			return err
		}
		r.Cupons, err = listar[Item](ctx, tx, `
			SELECT c.codigo, count(*) FROM cupom_usos u JOIN cupons c ON c.id = u.cupom_id
			WHERE u.loja_id = $1 AND (u.criado_em AT TIME ZONE 'America/Sao_Paulo')::date >= $2::date
			GROUP BY c.id ORDER BY 2 DESC, 1, c.id LIMIT 5`, loja, r.Inicio)
		return err
	})
	return r, err
}
