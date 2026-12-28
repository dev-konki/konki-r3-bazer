package contas

import (
	"context"
	"strings"

	"github.com/jackc/pgx/v5"

	"konkilojaslocais/backend/internal/auditoria"
	"konkilojaslocais/backend/internal/database"
	"konkilojaslocais/backend/internal/regras"
)

// Excluidor apaga a conta no provedor de login. Não falha se ela já não existe.
type Excluidor interface {
	Excluir(ctx context.Context, sujeito string) error
}

// apagar tira as pessoas do banco e, por último, do provedor. Se ele falhar, a transação é desfeita e dá para tentar de novo.
// As que trabalham em alguma loja saem dela. O histórico continua com o id, que não leva mais a ninguém.
func apagar(ctx context.Context, tx pgx.Tx, x Excluidor, ids []string) error {
	linhas, err := tx.Query(ctx, `SELECT sujeito FROM identidades WHERE usuario_id::text = ANY($1)`, ids)
	if err != nil {
		return err
	}
	sujeitos, err := pgx.CollectRows(linhas, pgx.RowTo[string])
	if err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `DELETE FROM usuarios WHERE id::text = ANY($1)`, ids); err != nil {
		return err
	}
	for _, s := range sujeitos {
		if err := x.Excluir(ctx, s); err != nil {
			return err
		}
	}
	return nil
}

// ExcluirSemVinculo apaga, entre as pessoas informadas, as que não têm mais empresa nem loja, e diz quantas eram.
// Deve ser a última coisa da transação: o que é apagado no provedor não volta.
func ExcluirSemVinculo(ctx context.Context, tx pgx.Tx, x Excluidor, pessoas []string, antes func(quantas int) error) (int, error) {
	// Travadas, ninguém as põe em outra equipe enquanto isso.
	if _, err := tx.Exec(ctx, `SELECT id FROM usuarios WHERE id::text = ANY($1) ORDER BY id FOR UPDATE`, pessoas); err != nil {
		return 0, err
	}
	linhas, err := tx.Query(ctx, `
		SELECT id::text FROM usuarios u WHERE id::text = ANY($1) AND NOT admin_plataforma AND NOT moderador
			AND NOT EXISTS (SELECT 1 FROM empresas WHERE owner_id = u.id)
			AND NOT EXISTS (SELECT 1 FROM loja_usuarios WHERE usuario_id = u.id)`, pessoas)
	if err != nil {
		return 0, err
	}
	ids, err := pgx.CollectRows(linhas, pgx.RowTo[string])
	if err != nil {
		return 0, err
	}
	if err := antes(len(ids)); err != nil {
		return 0, err
	}
	return len(ids), apagar(ctx, tx, x, ids)
}

// Excluir apaga a conta de um lojista, a pedido dele. Quem é dono decide antes o que acontece com a empresa.
func (c *Contas) Excluir(ctx context.Context, x Excluidor, ator, id string) error {
	err := pgx.BeginFunc(ctx, c.db, func(tx pgx.Tx) error {
		var admin, moderador, dono bool
		if err := tx.QueryRow(ctx, `
			SELECT id, admin_plataforma, moderador, EXISTS (SELECT 1 FROM empresas WHERE owner_id = u.id)
			FROM usuarios u WHERE id::text = $1 FOR UPDATE`, id).Scan(&id, &admin, &moderador, &dono); err != nil {
			return err
		}
		if admin {
			return regras.Recusa("Esta pessoa administra a plataforma e não pode ser excluída por aqui.")
		}
		if moderador {
			return regras.Recusa("Esta pessoa modera a plataforma. Antes, tire-a da equipe de moderação.")
		}
		if dono {
			return regras.Recusa("Esta pessoa é dona de uma empresa. Antes, troque o dono ou exclua a empresa.")
		}
		if err := auditoria.Registrar(ctx, tx, auditoria.Registro{Usuario: ator, Acao: "lojista.excluiu", Alvo: id}); err != nil {
			return err
		}
		return apagar(ctx, tx, x, []string{id})
	})
	return database.Traduzir(err, "", "")
}

// Lojista é quem tem conta para cuidar de lojas, como a plataforma o vê.
type Lojista struct {
	Pessoa
	Dono bool `json:"dono"`
	// Como "Dono de Moda Sul" e "Vendedor em Bella Moda". Vazio para quem saiu de todas.
	Vinculos []string `json:"vinculos"`
}

type PaginaLojistas struct {
	Total     int       `json:"total"`
	PorPagina int       `json:"porPagina"`
	Lojistas  []Lojista `json:"lojistas"`
}

const lojistasPorPagina = 50

// Lojistas vem em ordem de nome. A busca vale para nome e e-mail. Quem administra a plataforma fica de fora, e quem só modera também.
func (c *Contas) Lojistas(ctx context.Context, busca string, pagina int) (PaginaLojistas, error) {
	const filtro = ` FROM usuarios u WHERE NOT admin_plataforma AND position(lower($1) IN lower(nome || ' ' || email)) > 0
		AND (NOT moderador OR EXISTS (SELECT 1 FROM empresas WHERE owner_id = u.id) OR EXISTS (SELECT 1 FROM loja_usuarios WHERE usuario_id = u.id)) `
	p := PaginaLojistas{PorPagina: lojistasPorPagina}
	busca = strings.TrimSpace(busca)
	if err := c.db.QueryRow(ctx, `SELECT count(*)`+filtro, busca).Scan(&p.Total); err != nil {
		return p, err
	}
	linhas, err := c.db.Query(ctx, `
		SELECT id, nome, email, primeiro_acesso_em IS NULL, EXISTS (SELECT 1 FROM empresas WHERE owner_id = u.id),
			ARRAY(SELECT 'Dono de ' || nome FROM empresas WHERE owner_id = u.id ORDER BY lower(nome)) ||
			ARRAY(SELECT lu.cargo || ' em ' || l.nome FROM loja_usuarios lu JOIN lojas l ON l.id = lu.loja_id WHERE lu.usuario_id = u.id ORDER BY lower(l.nome))`+
		filtro+`ORDER BY lower(nome), id LIMIT $2 OFFSET $3`,
		busca, lojistasPorPagina, (min(max(pagina, 1), 1_000_000)-1)*lojistasPorPagina)
	if err != nil {
		return p, err
	}
	p.Lojistas, err = pgx.CollectRows(linhas, func(r pgx.CollectableRow) (l Lojista, err error) {
		return l, r.Scan(&l.ID, &l.Nome, &l.Email, &l.ConvitePendente, &l.Dono, &l.Vinculos)
	})
	return p, err
}
