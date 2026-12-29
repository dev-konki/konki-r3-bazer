package vitrine

import (
	"context"
	"strings"

	"github.com/jackc/pgx/v5"

	"konkilojaslocais/backend/internal/slug"
)

// Filtro vazio traz tudo.
type Filtro struct {
	Texto          string // todas as palavras precisam aparecer
	Loja           string // slug
	Categoria, Sub string // slugs
	Bairro         string
	Tag            string // chave
	Min, Max       int64  // em centavos, já com a promoção; zero é sem limite
	Promocao       bool   // só o que está em promoção
	Grupo          string // id de uma campanha ou coleção; quem chama confere se ela aparece
	Ordem          string // "menor-preco", "maior-preco" ou vazia: os mais recentes
	Pagina         int    // a partir de 1
}

const (
	origem = `
		FROM produtos p
		JOIN lojas_visiveis l ON l.id = p.loja_id
		JOIN subcategorias s ON s.id = p.subcategoria_id
		JOIN categorias c ON c.id = s.categoria_id AND c.ativa
		` + promocao + `
		WHERE p.publicado_ate >= ` + hoje

	// Nome, marca e referência já estão em p.busca, sem acento. Os slugs também não têm.
	texto = `(p.busca || ' ' || replace(concat_ws(' ', array_to_string(p.tags, ' '), s.slug, c.slug, l.slug), '-', ' '))`

	// O preço de hoje dos que estão em promoção, para juntar a cada produto.
	promocao = `LEFT JOIN precos_em_promocao promo ON promo.produto_id = p.id`

	// Quem esconde o preço ou o endereço não pode ser descoberto pelo filtro.
	precoPublico  = `CASE WHEN NOT 'precos' = ANY (l.ocultos) THEN COALESCE(promo.preco_centavos, p.preco_centavos) END`
	emPromocao    = `(promo.produto_id IS NOT NULL AND NOT 'precos' = ANY (l.ocultos))`
	bairroPublico = `CASE WHEN 'endereco' = ANY (l.ocultos) THEN '' ELSE l.bairro END`

	cartaoDaLoja = `l.slug, l.nome, l.cor, COALESCE(l.logo, ''), l.descricao, l.segmento, ` + bairroPublico + `, COALESCE(n.produtos, 0)`

	filtros = `
		AND ` + texto + ` LIKE ALL ($1::text[])
		AND ($2 = '' OR l.slug = $2) AND ($3 = '' OR c.slug = $3) AND ($4 = '' OR s.slug = $4)
		AND ($5 = '' OR lower(` + bairroPublico + `) = lower($5))
		AND ($6 = '' OR p.tags @> ARRAY[$6::text])
		AND ($7::bigint = 0 OR ` + precoPublico + ` >= $7) AND ($8::bigint = 0 OR ` + precoPublico + ` <= $8)
		AND (NOT $9::boolean OR ` + emPromocao + `)
		AND ($10 = '' OR p.id IN (SELECT produto_id FROM campanha_produtos WHERE campanha_id = NULLIF($10, '')::uuid
			UNION ALL SELECT produto_id FROM colecao_produtos WHERE colecao_id = NULLIF($10, '')::uuid))`
)

func (f Filtro) valores() []any {
	// Só sobram letras, números e espaços: nada que o LIKE interprete.
	termos := []string{}
	for _, t := range strings.FieldsFunc(slug.Criar(f.Texto), func(r rune) bool { return r == '-' }) {
		termos = append(termos, "%"+t+"%")
	}
	return []any{termos, f.Loja, f.Categoria, f.Sub, strings.TrimSpace(f.Bairro), f.Tag, max(f.Min, 0), max(f.Max, 0), f.Promocao, f.Grupo}
}

// ordem deixa por último o que não mostra o preço.
func (f Filtro) ordem() string {
	sentido, ok := map[string]string{"menor-preco": "ASC", "maior-preco": "DESC"}[f.Ordem]
	if !ok {
		return recentes
	}
	return ` ORDER BY ` + precoPublico + ` ` + sentido + ` NULLS LAST, p.publicado_em DESC NULLS LAST, p.id DESC `
}

// Buscar devolve uma página, na ordem pedida.
func (v *Vitrine) Buscar(ctx context.Context, f Filtro) (Lista, error) {
	lista := Lista{PorPagina: porPagina, Produtos: []Cartao{}}
	valores := f.valores()
	if err := v.db.QueryRow(ctx, `SELECT count(*) `+origem+filtros, valores...).Scan(&lista.Total); err != nil {
		return lista, err
	}
	linhas, err := v.db.Query(ctx, `SELECT `+cartao+origem+filtros+f.ordem()+`LIMIT $11 OFFSET $12`,
		append(valores, porPagina, (min(max(f.Pagina, 1), 1_000_000)-1)*porPagina)...)
	if err != nil {
		return lista, err
	}
	lista.Produtos, err = pgx.CollectRows(linhas, pgx.RowToStructByPos[Cartao])
	return lista, err
}

type Opcao struct {
	Valor string `json:"valor"`
	Nome  string `json:"nome"`
}

// Opcoes dos filtros. Só o que tem algum produto na vitrine.
type Opcoes struct {
	Secoes    []Secao `json:"secoes"`
	Lojas     []Opcao `json:"lojas"`
	Bairros   []Opcao `json:"bairros"`
	Tags      []Opcao `json:"tags"`
	Campanhas []Faixa `json:"campanhas"` // as que aparecem nos resultados
}

func (v *Vitrine) Opcoes(ctx context.Context) (o Opcoes, err error) {
	if o.Secoes, err = v.secoes(ctx, ""); err != nil {
		return o, err
	}
	if o.Campanhas, err = v.faixas(ctx, "", "busca"); err != nil {
		return o, err
	}
	for _, x := range []struct {
		destino *[]Opcao
		sql     string
	}{
		{&o.Lojas, `SELECT l.slug, l.nome ` + origem + ` GROUP BY l.slug, l.nome ORDER BY lower(l.nome), l.slug`},
		// "Centro" e "centro" são um só.
		{&o.Bairros, `SELECT min(b), min(b) FROM (SELECT ` + bairroPublico + ` AS b ` + origem + `) x WHERE b <> '' GROUP BY lower(b) ORDER BY lower(b)`},
		{&o.Tags, `SELECT t.chave, t.nome FROM tags t JOIN (SELECT unnest(p.tags) AS chave ` + origem + `) x USING (chave) GROUP BY t.chave, t.nome ORDER BY t.chave`},
	} {
		linhas, err := v.db.Query(ctx, x.sql)
		if err != nil {
			return o, err
		}
		if *x.destino, err = pgx.CollectRows(linhas, pgx.RowToStructByPos[Opcao]); err != nil {
			return o, err
		}
	}
	return o, nil
}

// secoes de uma loja, ou de todas.
func (v *Vitrine) secoes(ctx context.Context, loja string) ([]Secao, error) {
	linhas, err := v.db.Query(ctx, `
		SELECT c.slug, c.nome, s.slug, s.nome, count(*),
			COALESCE((array_agg(`+primeiraFoto+recentes+`) FILTER (WHERE `+primeiraFoto+` <> ''))[1], '') `+origem+` AND ($1 = '' OR l.slug = $1)
		GROUP BY c.id, s.id ORDER BY c.ordem, c.id, s.ordem, s.id`, loja)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(linhas, pgx.RowToStructByPos[Secao])
}

// LojaNaLista é o cartão de uma loja.
type LojaNaLista struct {
	Slug      string `json:"slug"`
	Nome      string `json:"nome"`
	Cor       string `json:"cor"`
	Logo      string `json:"logo"`
	Descricao string `json:"descricao"`
	Segmento  string `json:"segmento"`
	Bairro    string `json:"bairro"` // vazio se ela esconde o endereço
	Produtos  int    `json:"produtos"`
}

// Lojas devolve todas as visíveis, em ordem alfabética. São de uma cidade só, então a página filtra sozinha.
func (v *Vitrine) Lojas(ctx context.Context) ([]LojaNaLista, error) {
	linhas, err := v.db.Query(ctx, `
		WITH n AS (SELECT p.loja_id, count(*) AS produtos `+origem+` GROUP BY p.loja_id)
		SELECT `+cartaoDaLoja+`
		FROM lojas_visiveis l LEFT JOIN n ON n.loja_id = l.id ORDER BY lower(l.nome), l.slug`)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(linhas, pgx.RowToStructByPos[LojaNaLista])
}
