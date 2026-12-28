package vitrine

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"

	"konkilojaslocais/backend/internal/cupons"
	"konkilojaslocais/backend/internal/descontos"
	"konkilojaslocais/backend/internal/regras"
)

// Cupom é o que o cliente vê. O código secreto só aparece para quem já o digitou.
type Cupom struct {
	Codigo         string   `json:"codigo"`
	Tipo           string   `json:"tipo"`
	Quanto         int64    `json:"quanto"`
	Alcance        string   `json:"alcance"`
	Onde           []string `json:"onde"`
	MinimoCentavos *int64   `json:"minimoCentavos"`
	PorPessoa      *int     `json:"limitePorPessoa"`
	ComPromocao    bool     `json:"comPromocao"`
	Fim            string   `json:"fim"`
}

type CupomNoProduto struct {
	Cupom
	// Nulo se a loja esconde os preços ou se só o produto não chega à compra mínima.
	PrecoCentavos *int64 `json:"precoCentavos"`
}

var colunasDoCupom = `r.codigo, r.tipo, r.quanto, r.alcance, ` + descontos.Onde(descontos.Cupom) + `,
	r.minimo_centavos, r.limite_por_pessoa, r.com_promocao, r.fim::text`

// Existe um cupom valendo para o produto p? Diz se vale a pena mostrar o campo do código.
const aceitaCupom = `(p.aceita_cupom AND EXISTS (SELECT 1 FROM cupons_valendo v JOIN cupons r ON r.id = v.cupom_id
	JOIN produtos_do_cupom d ON d.cupom_id = r.id AND d.produto_id = p.id
	WHERE v.loja_id = p.loja_id AND (r.com_promocao OR promo.produto_id IS NULL)))`

// cuponsPublicos são os que a loja escolheu mostrar na página dela.
func (v *Vitrine) cuponsPublicos(ctx context.Context, loja string) ([]Cupom, error) {
	linhas, err := v.db.Query(ctx, `
		SELECT `+colunasDoCupom+` FROM cupons_valendo x JOIN cupons r ON r.id = x.cupom_id
		WHERE x.loja_id = $1 AND r.publico`+descontos.Ordem, loja)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(linhas, pgx.RowToStructByPos[Cupom])
}

// Cupom confere um código para um produto que está na vitrine. A loja ainda confere tudo ao receber.
func (v *Vitrine) Cupom(ctx context.Context, slugLoja, slugProduto, codigo string) (c CupomNoProduto, err error) {
	loja, _, err := v.loja(ctx, slugLoja)
	if err != nil {
		return c, err
	}
	var id string
	var preco *int64
	var aceita, promo bool
	err = v.db.QueryRow(ctx, `SELECT p.id, p.aceita_cupom, `+precoPublico+`, promo.produto_id IS NOT NULL`+origem+` AND p.loja_id = $1 AND p.slug = $2`, loja, slugProduto).
		Scan(&id, &aceita, &preco, &promo)
	if errors.Is(err, pgx.ErrNoRows) {
		return c, regras.ErrNaoEncontrado
	}
	if err != nil {
		return c, err
	}
	var situacao, inicio string
	var alcanca bool
	err = v.db.QueryRow(ctx, `
		SELECT `+colunasDoCupom+`, situacao_do_cupom(r), r.inicio::text,
			EXISTS (SELECT 1 FROM produtos_do_cupom d WHERE d.cupom_id = r.id AND d.produto_id = $3)
		FROM cupons r JOIN cupons_das_lojas x ON x.cupom_id = r.id
		WHERE x.loja_id = $1 AND r.codigo = $2 AND limite_de_cupons($1) > 0`, loja, cupons.LerCodigo(codigo), id).
		Scan(&c.Codigo, &c.Tipo, &c.Quanto, &c.Alcance, &c.Onde, &c.MinimoCentavos, &c.PorPessoa, &c.ComPromocao, &c.Fim, &situacao, &inicio, &alcanca)
	if errors.Is(err, pgx.ErrNoRows) {
		return c, cupons.NaoEncontrado
	}
	if err != nil {
		return c, err
	}
	switch problema := cupons.Problema(situacao, inicio); {
	case problema != "":
		return c, regras.Recusa(problema)
	case !aceita:
		return c, regras.Recusa("Este produto não aceita cupons.")
	case !alcanca:
		return c, regras.Recusa("Este cupom não vale para este produto.")
	case promo && !c.ComPromocao && preco == nil:
		// Com os preços escondidos, não se conta que há uma promoção.
		return c, regras.Recusa("Este cupom não vale para este produto.")
	case promo && !c.ComPromocao:
		return c, regras.Recusa("Este cupom não vale para produtos em promoção.")
	}
	if preco != nil && (c.MinimoCentavos == nil || *preco >= *c.MinimoCentavos) {
		x := cupons.ComDesconto(*preco, c.Tipo, c.Quanto)
		c.PrecoCentavos = &x
	}
	return c, nil
}
