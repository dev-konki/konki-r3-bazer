// Package vitrine é o que os clientes veem, sem entrar. Só mostra lojas visíveis e respeita o que cada uma esconde.
package vitrine

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"konkilojaslocais/backend/internal/database"
	"konkilojaslocais/backend/internal/regras"
)

// Loja traz vazio o que ela preferiu não mostrar.
type Loja struct {
	Slug      string   `json:"slug"`
	Nome      string   `json:"nome"`
	Cor       string   `json:"cor"`
	Logo      string   `json:"logo"`
	Descricao string   `json:"descricao"`
	Whatsapp  string   `json:"whatsapp"`
	Telefone  string   `json:"telefone"`
	Instagram string   `json:"instagram"`
	Site      string   `json:"site"`
	Endereco  string   `json:"endereco"`
	Bairro    string   `json:"bairro"`
	Cidade    string   `json:"cidade"` // a mesma para todas, das configurações
	UF        string   `json:"uf"`
	Fotos     []string `json:"fotos"` // chaves das imagens; a primeira é a capa
}

// Secao é uma subcategoria com produtos na loja.
type Secao struct {
	Categoria     string `json:"categoria"` // slug
	NomeCategoria string `json:"nomeCategoria"`
	Sub           string `json:"sub"` // slug
	Nome          string `json:"nome"`
	Produtos      int    `json:"produtos"`
}

type PaginaDaLoja struct {
	Loja   Loja    `json:"loja"`
	Secoes []Secao `json:"secoes"`
}

type Cartao struct {
	Slug  string `json:"slug"`
	Nome  string `json:"nome"`
	Marca string `json:"marca"`
	Foto  string `json:"foto"`
	// Nulo quando o preço é informado no contato.
	PrecoCentavos *int64 `json:"precoCentavos"`
	Disponivel    bool   `json:"disponivel"`
}

type Lista struct {
	Total     int      `json:"total"`
	PorPagina int      `json:"porPagina"`
	Produtos  []Cartao `json:"produtos"`
}

type Foto struct {
	Arquivo string `json:"arquivo"`
	Opcao   string `json:"opcao"` // da variação que mostra, ou vazio
}

type Par struct {
	Nome  string `json:"nome"`
	Valor string `json:"valor"`
}

type Variacao struct {
	Nome    string   `json:"nome"`
	Valores []string `json:"valores"`
}

type Produto struct {
	Cartao
	Descricao       string     `json:"descricao"`
	Referencia      string     `json:"referencia"`
	Secao           Secao      `json:"secao"`
	Caracteristicas []Par      `json:"caracteristicas"`
	Variacoes       []Variacao `json:"variacoes"`
	Fotos           []Foto     `json:"fotos"`
}

type PaginaDoProduto struct {
	Loja Loja `json:"loja"`
	// Nulo quando ele já esteve na vitrine e saiu.
	Produto *Produto `json:"produto"`
	Outros  []Cartao `json:"outros"`
}

type Vitrine struct{ db *pgxpool.Pool }

func Nova(db *pgxpool.Pool) *Vitrine { return &Vitrine{db} }

const (
	porPagina = 24

	// Produtos da loja $1 que o cliente pode ver. Quem usa já conferiu que a loja está visível.
	visiveis = `
		FROM produtos p
		JOIN lojas l ON l.id = p.loja_id
		JOIN subcategorias s ON s.id = p.subcategoria_id
		JOIN categorias c ON c.id = s.categoria_id AND c.ativa
		WHERE p.loja_id = $1 AND p.publicado_ate >= ` + database.Hoje

	cartao = `p.slug, p.nome, p.marca,
		COALESCE((SELECT arquivo FROM produto_imagens i WHERE i.produto_id = p.id ORDER BY i.ordem, i.id LIMIT 1), ''),
		CASE WHEN NOT 'precos' = ANY (l.ocultos) THEN p.preco_centavos END, p.disponivel`

	recentes = ` ORDER BY p.publicado_em DESC NULLS LAST, p.id DESC `
)

// loja devolve regras.ErrNaoEncontrado também para a escondida, a desativada e a sem licença.
func (v *Vitrine) loja(ctx context.Context, slug string) (id string, l Loja, err error) {
	err = v.db.QueryRow(ctx, `
		SELECT id, slug, nome, cor, COALESCE(logo, ''), descricao,
			CASE WHEN 'whatsapp' = ANY (ocultos) THEN '' ELSE whatsapp END,
			CASE WHEN 'telefone' = ANY (ocultos) THEN '' ELSE telefone END,
			CASE WHEN 'instagram' = ANY (ocultos) THEN '' ELSE instagram END,
			CASE WHEN 'site' = ANY (ocultos) THEN '' ELSE site END,
			CASE WHEN 'endereco' = ANY (ocultos) THEN '' ELSE endereco END,
			CASE WHEN 'endereco' = ANY (ocultos) THEN '' ELSE bairro END,
			c.cidade, c.uf, ARRAY(SELECT arquivo FROM loja_imagens i WHERE i.loja_id = l.id ORDER BY i.ordem, i.id)
		FROM lojas_visiveis l, configuracoes c WHERE slug = $1`, slug).
		Scan(&id, &l.Slug, &l.Nome, &l.Cor, &l.Logo, &l.Descricao, &l.Whatsapp, &l.Telefone, &l.Instagram, &l.Site,
			&l.Endereco, &l.Bairro, &l.Cidade, &l.UF, &l.Fotos)
	return id, l, database.Traduzir(err, "", "")
}

func (v *Vitrine) Loja(ctx context.Context, slug string) (p PaginaDaLoja, err error) {
	id, l, err := v.loja(ctx, slug)
	if err != nil {
		return p, err
	}
	p.Loja = l
	linhas, err := v.db.Query(ctx, `
		SELECT c.slug, c.nome, s.slug, s.nome, count(*) `+visiveis+`
		GROUP BY c.id, s.id ORDER BY c.ordem, c.id, s.ordem, s.id`, id)
	if err != nil {
		return p, err
	}
	p.Secoes, err = pgx.CollectRows(linhas, pgx.RowToStructByPos[Secao])
	return p, err
}

type Filtro struct {
	Categoria, Sub string // slugs, ou vazio
	Pagina         int    // a partir de 1
}

// Produtos devolve uma página, dos publicados ou renovados mais recentemente aos mais antigos.
func (v *Vitrine) Produtos(ctx context.Context, slug string, f Filtro) (Lista, error) {
	lista := Lista{PorPagina: porPagina, Produtos: []Cartao{}}
	id, _, err := v.loja(ctx, slug)
	if err != nil {
		return lista, err
	}
	const filtrados = visiveis + ` AND ($2 = '' OR c.slug = $2) AND ($3 = '' OR s.slug = $3)`
	if err := v.db.QueryRow(ctx, `SELECT count(*) `+filtrados, id, f.Categoria, f.Sub).Scan(&lista.Total); err != nil {
		return lista, err
	}
	linhas, err := v.db.Query(ctx, `SELECT `+cartao+filtrados+recentes+`LIMIT $4 OFFSET $5`,
		id, f.Categoria, f.Sub, porPagina, (min(max(f.Pagina, 1), 1_000_000)-1)*porPagina)
	if err != nil {
		return lista, err
	}
	lista.Produtos, err = pgx.CollectRows(linhas, pgx.RowToStructByPos[Cartao])
	return lista, err
}

func (v *Vitrine) Produto(ctx context.Context, slugLoja, slugProduto string) (p PaginaDoProduto, err error) {
	loja, l, err := v.loja(ctx, slugLoja)
	if err != nil {
		return p, err
	}
	p.Loja = l
	var x Produto
	var id string
	err = v.db.QueryRow(ctx, `
		SELECT p.id, `+cartao+`, p.descricao, p.referencia, c.slug, c.nome, s.slug, s.nome, p.caracteristicas, p.variacoes,
			COALESCE((SELECT jsonb_agg(jsonb_build_object('arquivo', i.arquivo, 'opcao', i.opcao) ORDER BY i.ordem, i.id)
				FROM produto_imagens i WHERE i.produto_id = p.id), '[]')`+visiveis+` AND p.slug = $2`, loja, slugProduto).
		Scan(&id, &x.Slug, &x.Nome, &x.Marca, &x.Foto, &x.PrecoCentavos, &x.Disponivel, &x.Descricao, &x.Referencia,
			&x.Secao.Categoria, &x.Secao.NomeCategoria, &x.Secao.Sub, &x.Secao.Nome, &x.Caracteristicas, &x.Variacoes, &x.Fotos)
	switch {
	case err == nil:
		p.Produto = &x
	case !errors.Is(err, pgx.ErrNoRows):
		return p, err
	default:
		// Um rascunho que nunca foi publicado não pode ser descoberto por aqui.
		var jaEsteve bool
		if err := v.db.QueryRow(ctx, `
			SELECT EXISTS (SELECT 1 FROM produtos WHERE loja_id = $1 AND slug = $2 AND publicado_em IS NOT NULL)`, loja, slugProduto).
			Scan(&jaEsteve); err != nil {
			return p, err
		}
		if !jaEsteve {
			return p, regras.ErrNaoEncontrado
		}
	}
	linhas, err := v.db.Query(ctx, `SELECT `+cartao+visiveis+` AND p.id::text <> $2`+recentes+`LIMIT 4`, loja, id)
	if err != nil {
		return p, err
	}
	p.Outros, err = pgx.CollectRows(linhas, pgx.RowToStructByPos[Cartao])
	return p, err
}
