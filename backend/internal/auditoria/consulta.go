package auditoria

import (
	"context"
	"encoding/json"
	"regexp"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"konkilojaslocais/backend/internal/regras"
)

// Assuntos junta os começos das ações, para o filtro da tela.
var Assuntos = map[string][]string{
	"produtos":      {"produto", "vitrine"},
	"lojas":         {"loja", "empresa"},
	"pessoas":       {"equipe", "lojista", "moderador", "cliente"},
	"licencas":      {"licenca", "plano", "fatura"},
	"descontos":     {"promocao", "cupom"},
	"divulgacao":    {"campanha", "colecao", "banner"},
	"categorias":    {"categoria", "subcategoria", "tag"},
	"moderacao":     {"moderacao"},
	"configuracoes": {"configuracao"},
}

// Filtro da consulta. O que ficar vazio não filtra.
type Filtro struct {
	Busca   string // nome ou e-mail de quem fez, ou nome do item
	Loja    string // id, ou "plataforma" para o que não é de nenhuma loja
	Assunto string
	Autor   string
	Alvo    string
	De, Ate string // dias, como 2026-12-31
	Pagina  int
}

type Autor struct {
	ID    string `json:"id"`
	Nome  string `json:"nome"`
	Email string `json:"email"`
}

type Item struct {
	ID    string          `json:"id"`
	Acao  string          `json:"acao"`
	Dados json.RawMessage `json:"dados"`
	// Nulo se foi o sistema, o próprio cliente ou alguém que excluiu a conta.
	Autor         *Autor  `json:"autor"`
	AutorExcluido bool    `json:"autorExcluido"`
	LojaID        *string `json:"lojaId"`
	Loja          *string `json:"loja"`
	AlvoID        *string `json:"alvoId"`
	// O nome atual ou, se o item já não existe, o último que ficou registrado.
	Alvo   *string   `json:"alvo"`
	Quando time.Time `json:"quando"`
}

type Pagina struct {
	Total     int    `json:"total"`
	PorPagina int    `json:"porPagina"`
	Itens     []Item `json:"itens"`
	// Nomes do que os dados citam só pelo id, como os produtos de uma promoção.
	Nomes map[string]string `json:"nomes"`
}

const porPagina = 50

const (
	// Os ids não se repetem entre as tabelas.
	nomes = `(
		SELECT id, nome FROM produtos UNION ALL SELECT id, nome FROM lojas UNION ALL SELECT id, nome FROM empresas
		UNION ALL SELECT id, nome FROM usuarios UNION ALL SELECT id, nome FROM clientes UNION ALL SELECT id, nome FROM planos
		UNION ALL SELECT id, nome FROM categorias UNION ALL SELECT id, nome FROM subcategorias UNION ALL SELECT id, nome FROM promocoes
		UNION ALL SELECT id, nome FROM colecoes UNION ALL SELECT id, codigo FROM cupons UNION ALL SELECT id, titulo FROM campanhas
		UNION ALL SELECT id, titulo FROM banners UNION ALL SELECT id, 'Caso nº ' || numero FROM casos UNION ALL SELECT id, 'nº ' || numero FROM faturas
		UNION ALL SELECT li.id, pl.nome FROM licencas li JOIN planos pl ON pl.id = li.plano_id)`

	nomeNosDados = `COALESCE(x.dados->'para'->>'nome', x.dados->'para'->>'titulo', x.dados->'para'->>'codigo', x.dados->'para'->>'plano',
		x.dados->'de'->>'nome', x.dados->'de'->>'titulo', x.dados->'de'->>'codigo', x.dados->'de'->>'plano')`

	dia = `::text::date::timestamp AT TIME ZONE 'America/Sao_Paulo'`

	filtrados = `
		FROM auditoria a LEFT JOIN usuarios u ON u.id = a.usuario_id
		WHERE ($1::uuid IS NULL OR a.loja_id = $1) AND (NOT $2::boolean OR a.loja_id IS NULL)
			AND ($3::text[] IS NULL OR split_part(a.acao, '.', 1) = ANY ($3))
			AND ($4::uuid IS NULL OR a.usuario_id = $4) AND ($5::uuid IS NULL OR a.alvo_id = $5)
			AND ($6 = '' OR a.criado_em >= NULLIF($6, '')` + dia + `) AND ($7 = '' OR a.criado_em < (NULLIF($7, '')::text::date + 1)::timestamp AT TIME ZONE 'America/Sao_Paulo')
			AND ($8 = '' OR position(lower($8) IN lower(u.nome || ' ' || u.email)) > 0
				OR a.alvo_id IN (SELECT n.id FROM ` + nomes + ` n WHERE position(lower($8) IN lower(n.nome)) > 0)
				OR a.alvo_id IN (SELECT x.alvo_id FROM auditoria x WHERE x.alvo_id IS NOT NULL AND position(lower($8) IN lower(` + nomeNosDados + `)) > 0))`
)

var ids = regexp.MustCompile(`"([0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12})"`)

func (f Filtro) valores() ([]any, error) {
	var loja, autor, alvo pgtype.UUID
	soPlataforma := f.Loja == "plataforma"
	if soPlataforma {
		f.Loja = ""
	}
	for _, x := range []struct {
		texto string
		id    *pgtype.UUID
	}{{f.Loja, &loja}, {f.Autor, &autor}, {f.Alvo, &alvo}} {
		if x.texto != "" && x.id.Scan(x.texto) != nil {
			return nil, regras.Recusa("Este filtro não existe.")
		}
	}
	var acoes []string
	if f.Assunto != "" {
		if acoes = Assuntos[f.Assunto]; acoes == nil {
			return nil, regras.Recusa("Este assunto não existe.")
		}
	}
	for _, d := range []string{f.De, f.Ate} {
		if _, err := time.Parse(time.DateOnly, d); d != "" && err != nil {
			return nil, regras.Recusa("Informe uma data válida.")
		}
	}
	return []any{loja, soPlataforma, acoes, autor, alvo, f.De, f.Ate, strings.TrimSpace(f.Busca)}, nil
}

type Consulta struct{ db *pgxpool.Pool }

func NovaConsulta(db *pgxpool.Pool) *Consulta { return &Consulta{db} }

// Listar traz os registros mais novos primeiro.
func (c *Consulta) Listar(ctx context.Context, f Filtro) (Pagina, error) {
	p := Pagina{PorPagina: porPagina, Itens: []Item{}, Nomes: map[string]string{}}
	valores, err := f.valores()
	if err != nil {
		return p, err
	}
	if err := c.db.QueryRow(ctx, `SELECT count(*)`+filtrados, valores...).Scan(&p.Total); err != nil {
		return p, err
	}
	// Os nomes são procurados só para a página.
	linhas, err := c.db.Query(ctx, `
		SELECT r.id, r.acao, r.dados, r.usuario_id, r.quem, r.email, r.loja_id, l.nome, r.alvo_id, r.criado_em,
			COALESCE((SELECT n.nome FROM `+nomes+` n WHERE n.id = r.alvo_id LIMIT 1),
				(SELECT `+nomeNosDados+` FROM auditoria x WHERE x.alvo_id = r.alvo_id AND `+nomeNosDados+` IS NOT NULL ORDER BY x.id DESC LIMIT 1))
		FROM (SELECT a.*, u.nome AS quem, u.email`+filtrados+` ORDER BY a.id DESC LIMIT $9 OFFSET $10) r
		LEFT JOIN lojas l ON l.id = r.loja_id ORDER BY r.id DESC`,
		append(valores, porPagina, (min(max(f.Pagina, 1), 1_000_000)-1)*porPagina)...)
	if err != nil {
		return p, err
	}
	var citados []string
	p.Itens, err = pgx.CollectRows(linhas, func(l pgx.CollectableRow) (i Item, err error) {
		var autor, quem, email *string
		if err := l.Scan(&i.ID, &i.Acao, &i.Dados, &autor, &quem, &email, &i.LojaID, &i.Loja, &i.AlvoID, &i.Quando, &i.Alvo); err != nil {
			return i, err
		}
		if quem != nil {
			i.Autor = &Autor{*autor, *quem, *email}
		}
		i.AutorExcluido = autor != nil && quem == nil
		for _, x := range ids.FindAllSubmatch(i.Dados, -1) {
			citados = append(citados, string(x[1]))
		}
		return i, nil
	})
	if err != nil || len(citados) == 0 {
		return p, err
	}
	linhas, err = c.db.Query(ctx, `SELECT n.id::text, n.nome FROM `+nomes+` n WHERE n.id = ANY ($1::text[]::uuid[])`, citados)
	if err != nil {
		return p, err
	}
	var id, nome string
	_, err = pgx.ForEachRow(linhas, []any{&id, &nome}, func() error { p.Nomes[id] = nome; return nil })
	return p, err
}
