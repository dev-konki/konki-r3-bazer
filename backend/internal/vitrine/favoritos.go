package vitrine

import (
	"context"

	"github.com/jackc/pgx/v5"

	"konkilojaslocais/backend/internal/regras"
)

// Por tipo. Sem um teto, uma conta poderia encher o banco.
const maximoFavoritos = 200

// Chaves dizem ao site quais corações pintar.
type Chaves struct {
	Produtos []string `json:"produtos"` // slug da loja e do produto, como "alfaia/camisa"
	Lojas    []string `json:"lojas"`
}

func (v *Vitrine) ChavesFavoritas(ctx context.Context, cliente string) (c Chaves, err error) {
	err = v.db.QueryRow(ctx, `
		SELECT ARRAY(SELECT l.slug || '/' || p.slug FROM favoritos_produtos f JOIN produtos p ON p.id = f.produto_id JOIN lojas l ON l.id = p.loja_id
				WHERE f.cliente_id = $1 ORDER BY f.criado_em DESC, p.id),
			ARRAY(SELECT l.slug FROM favoritos_lojas f JOIN lojas l ON l.id = f.loja_id WHERE f.cliente_id = $1 ORDER BY f.criado_em DESC, l.id)`, cliente).
		Scan(&c.Produtos, &c.Lojas)
	return c, err
}

// ProdutoFavorito fora da vitrine só traz o nome: o resto pode ter mudado sem a loja publicar.
type ProdutoFavorito struct {
	Cartao
	NaVitrine     bool `json:"naVitrine"`
	LojaNaVitrine bool `json:"lojaNaVitrine"`
}

type LojaFavorita struct {
	LojaNaLista
	NaVitrine bool `json:"naVitrine"`
}

type Favoritos struct {
	Produtos []ProdutoFavorito `json:"produtos"`
	Lojas    []LojaFavorita    `json:"lojas"`
}

// Favoritos traz os salvos mais recentemente primeiro.
func (v *Vitrine) Favoritos(ctx context.Context, cliente string) (r Favoritos, err error) {
	linhas, err := v.db.Query(ctx, `
		SELECT `+cartao+`, COALESCE(p.publicado_ate >= `+hoje+` AND c.ativa, false) AND x.visivel, x.visivel
		FROM favoritos_produtos f
		JOIN produtos p ON p.id = f.produto_id
		JOIN lojas l ON l.id = p.loja_id
		JOIN subcategorias s ON s.id = p.subcategoria_id
		JOIN categorias c ON c.id = s.categoria_id
		`+promocao+`,
		LATERAL (SELECT EXISTS (SELECT 1 FROM lojas_visiveis y WHERE y.id = l.id) AS visivel) x
		WHERE f.cliente_id = $1 ORDER BY f.criado_em DESC, p.id`, cliente)
	if err != nil {
		return r, err
	}
	r.Produtos, err = pgx.CollectRows(linhas, func(l pgx.CollectableRow) (x ProdutoFavorito, err error) {
		err = l.Scan(&x.Slug, &x.Nome, &x.Marca, &x.Foto, &x.PrecoCentavos, &x.PrecoAntesCentavos, &x.PromocaoAte, &x.Disponivel, &x.Lancamento, &x.Loja, &x.NomeLoja, &x.NaVitrine, &x.LojaNaVitrine)
		if !x.NaVitrine {
			x.Marca, x.Foto, x.PrecoCentavos, x.PrecoAntesCentavos, x.PromocaoAte, x.Disponivel, x.Lancamento = "", "", nil, nil, nil, false, false
		}
		return x, err
	})
	if err != nil {
		return r, err
	}
	linhas, err = v.db.Query(ctx, `
		WITH n AS (SELECT p.loja_id, count(*) AS produtos `+origem+` GROUP BY p.loja_id)
		SELECT `+cartaoDaLoja+`, EXISTS (SELECT 1 FROM lojas_visiveis y WHERE y.id = l.id)
		FROM favoritos_lojas f JOIN lojas l ON l.id = f.loja_id LEFT JOIN n ON n.loja_id = l.id
		WHERE f.cliente_id = $1 ORDER BY f.criado_em DESC, l.id`, cliente)
	if err != nil {
		return r, err
	}
	r.Lojas, err = pgx.CollectRows(linhas, func(l pgx.CollectableRow) (x LojaFavorita, err error) {
		err = l.Scan(&x.Slug, &x.Nome, &x.Cor, &x.Logo, &x.Descricao, &x.Segmento, &x.Bairro, &x.Produtos, &x.NaVitrine)
		if !x.NaVitrine {
			x.LojaNaLista = LojaNaLista{Slug: x.Slug, Nome: x.Nome, Cor: x.Cor}
		}
		return x, err
	})
	return r, err
}

// SalvarProduto só aceita o que está na vitrine. Salvar de novo não muda nada.
func (v *Vitrine) SalvarProduto(ctx context.Context, cliente, loja, produto string) error {
	return v.salvar(ctx, cliente, `SELECT count(*) FROM favoritos_produtos WHERE cliente_id = $1`,
		`SELECT p.id `+origem+` AND l.slug = $1 AND p.slug = $2`,
		`INSERT INTO favoritos_produtos (cliente_id, produto_id) VALUES ($1, $2) ON CONFLICT DO NOTHING`, loja, produto)
}

func (v *Vitrine) SalvarLoja(ctx context.Context, cliente, loja string) error {
	return v.salvar(ctx, cliente, `SELECT count(*) FROM favoritos_lojas WHERE cliente_id = $1`,
		`SELECT id FROM lojas_visiveis WHERE slug = $1`,
		`INSERT INTO favoritos_lojas (cliente_id, loja_id) VALUES ($1, $2) ON CONFLICT DO NOTHING`, loja)
}

func (v *Vitrine) salvar(ctx context.Context, cliente, contar, achar, gravar string, slugs ...any) error {
	return pgx.BeginFunc(ctx, v.db, func(tx pgx.Tx) error {
		var alvo string
		if err := tx.QueryRow(ctx, achar, slugs...).Scan(&alvo); err != nil {
			if err == pgx.ErrNoRows {
				return regras.ErrNaoEncontrado
			}
			return err
		}
		// Trava a conta, para pedidos simultâneos não passarem do teto.
		if _, err := tx.Exec(ctx, `SELECT 1 FROM clientes WHERE id = $1 FOR NO KEY UPDATE`, cliente); err != nil {
			return err
		}
		t, err := tx.Exec(ctx, gravar, cliente, alvo)
		if err != nil || t.RowsAffected() == 0 {
			return err
		}
		var n int
		if err := tx.QueryRow(ctx, contar, cliente).Scan(&n); err != nil {
			return err
		}
		if n > maximoFavoritos {
			return regras.Recusa("Você chegou a 200 favoritos. Tire algum para salvar outro.")
		}
		return nil
	})
}

// EsquecerProduto funciona também para o que saiu da vitrine, e não falha se não estava salvo.
func (v *Vitrine) EsquecerProduto(ctx context.Context, cliente, loja, produto string) error {
	_, err := v.db.Exec(ctx, `
		DELETE FROM favoritos_produtos f USING produtos p, lojas l
		WHERE f.cliente_id = $1 AND p.id = f.produto_id AND l.id = p.loja_id AND l.slug = $2 AND p.slug = $3`, cliente, loja, produto)
	return err
}

func (v *Vitrine) EsquecerLoja(ctx context.Context, cliente, loja string) error {
	_, err := v.db.Exec(ctx, `DELETE FROM favoritos_lojas f USING lojas l WHERE f.cliente_id = $1 AND l.id = f.loja_id AND l.slug = $2`, cliente, loja)
	return err
}
