package produtos

import (
	"context"
	"errors"
	"slices"

	"github.com/jackc/pgx/v5"

	"konkilojaslocais/backend/internal/auditoria"
	"konkilojaslocais/backend/internal/database"
	"konkilojaslocais/backend/internal/regras"
)

// Revisao compara o que está na vitrine com o limite da próxima licença.
type Revisao struct {
	// Há mais produtos do que o próximo plano aceita.
	Necessaria bool              `json:"necessaria"`
	LicencaID  string            `json:"licencaId"`
	Plano      string            `json:"plano"`
	Inicio     string            `json:"inicio"`
	Limite     int               `json:"limite"`
	Escolheu   bool              `json:"escolheu"`
	Produtos   []ProdutoRevisado `json:"produtos"`
}

type ProdutoRevisado struct {
	ID   string `json:"id"`
	Nome string `json:"nome"`
	Foto string `json:"foto"`
	// Dia da última publicação ou renovação.
	PublicadoEm string `json:"publicadoEm"`
	// Continua na vitrine se nada mudar: foi escolhido ou é dos mais recentes.
	Fica bool `json:"fica"`
}

// Quem fica, do primeiro ao último: os escolhidos para a licença $2 e depois os mais recentes.
const ordemDeQuemFica = `(p.manter_na_licenca IS NOT DISTINCT FROM $2::uuid) DESC, p.publicado_em DESC NULLS LAST, p.id DESC`

// Revisao só conta os produtos cujo prazo chega ao começo da próxima licença. Os outros saem antes.
func (p *Produtos) Revisao(ctx context.Context, loja string) (Revisao, error) {
	return revisao(ctx, p.db, loja)
}

type leitor interface {
	consultavel
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
}

func revisao(ctx context.Context, db leitor, loja string) (Revisao, error) {
	r := Revisao{Produtos: []ProdutoRevisado{}}
	err := db.QueryRow(ctx, `
		SELECT li.id, pl.nome, li.inicio::text, pl.limite_produtos,
			EXISTS (SELECT 1 FROM produtos p WHERE p.loja_id = $1 AND p.manter_na_licenca = li.id)
		FROM licencas li JOIN planos pl ON pl.id = li.plano_id
		WHERE li.loja_id = $1 AND li.inicio > `+database.Hoje+` ORDER BY li.inicio LIMIT 1`, loja).
		Scan(&r.LicencaID, &r.Plano, &r.Inicio, &r.Limite, &r.Escolheu)
	if errors.Is(err, pgx.ErrNoRows) {
		return r, nil
	}
	if err != nil {
		return r, err
	}
	linhas, err := db.Query(ctx, `
		SELECT p.id, p.nome, COALESCE((SELECT arquivo FROM produto_imagens i WHERE i.produto_id = p.id ORDER BY i.ordem, i.id LIMIT 1), ''),
			COALESCE((p.publicado_em AT TIME ZONE 'America/Sao_Paulo')::date::text, ''),
			row_number() OVER (ORDER BY `+ordemDeQuemFica+`) <= $4
		FROM produtos p WHERE p.loja_id = $1 AND `+naVitrine+` AND p.publicado_ate >= $3::text::date
		ORDER BY p.publicado_em DESC NULLS LAST, p.id DESC`, loja, r.LicencaID, r.Inicio, r.Limite)
	if err != nil {
		return r, err
	}
	r.Produtos, err = pgx.CollectRows(linhas, pgx.RowToStructByPos[ProdutoRevisado])
	r.Necessaria = len(r.Produtos) > r.Limite
	return r, err
}

// Escolher grava quem fica quando a próxima licença começar. Pode ser trocado até lá.
// Se sobrarem vagas, elas ficam com os mais recentes.
func (p *Produtos) Escolher(ctx context.Context, ator, loja, licenca string, ids []string) error {
	err := pgx.BeginFunc(ctx, p.db, func(tx pgx.Tx) error {
		if err := travarLoja(ctx, tx, loja); err != nil {
			return err
		}
		r, err := revisao(ctx, tx, loja)
		if err != nil {
			return err
		}
		if r.LicencaID == "" || r.LicencaID != licenca {
			return regras.Recusa("O plano contratado mudou. Recarregue a página.")
		}
		ids = slices.Compact(slices.Sorted(slices.Values(ids)))
		if len(ids) == 0 || len(ids) > r.Limite {
			return regras.Recusa("Escolha pelo menos um produto, sem passar do limite do novo plano.")
		}
		for _, id := range ids {
			if !slices.ContainsFunc(r.Produtos, func(x ProdutoRevisado) bool { return x.ID == id }) {
				return regras.Recusa("Algum destes produtos já saiu da vitrine. Recarregue a página.")
			}
		}
		if _, err := tx.Exec(ctx, `
			UPDATE produtos SET manter_na_licenca = CASE WHEN id::text = ANY ($3) THEN $2::uuid END
			WHERE loja_id = $1 AND (manter_na_licenca = $2::uuid OR id::text = ANY ($3))`, loja, licenca, ids); err != nil {
			return err
		}
		return auditoria.Registrar(ctx, tx, auditoria.Registro{Usuario: ator, Loja: loja, Acao: "vitrine.escolheu", Alvo: licenca,
			Para: map[string]any{"produtos": ids}})
	})
	return database.Traduzir(err, "", "")
}

// AjustarAoPlano tira da vitrine o que passa do limite das licenças que começaram. Devolve quantos saíram.
// Vale uma vez por licença: diminuir o limite de um plano em uso não tira produtos de ninguém.
// Roda de tempos em tempos, e pode rodar em mais de uma API ao mesmo tempo.
func (p *Produtos) AjustarAoPlano(ctx context.Context) (sairam int, err error) {
	linhas, err := p.db.Query(ctx, `
		SELECT li.id, li.loja_id FROM licencas li
		WHERE li.revisada_em IS NULL AND `+database.Hoje+` BETWEEN li.inicio AND li.fim + li.dias_tolerancia
		  AND NOT EXISTS (SELECT 1 FROM licencas x WHERE x.loja_id = li.loja_id AND x.inicio > li.inicio AND x.inicio <= `+database.Hoje+`)`)
	if err != nil {
		return 0, err
	}
	type licenca struct{ ID, Loja string }
	pendentes, err := pgx.CollectRows(linhas, pgx.RowToStructByPos[licenca])
	if err != nil {
		return 0, err
	}
	var erros []error
	for _, l := range pendentes {
		n, err := p.ajustar(ctx, l.ID, l.Loja)
		sairam += n
		erros = append(erros, err) // uma loja com problema não segura as outras
	}
	return sairam, errors.Join(erros...)
}

func (p *Produtos) ajustar(ctx context.Context, licenca, loja string) (n int, err error) {
	err = pgx.BeginFunc(ctx, p.db, func(tx pgx.Tx) error {
		if err := travarLoja(ctx, tx, loja); err != nil {
			return err
		}
		var limite int
		err := tx.QueryRow(ctx, `
			UPDATE licencas li SET revisada_em = now() FROM planos pl
			WHERE li.id = $1 AND li.revisada_em IS NULL AND pl.id = li.plano_id RETURNING pl.limite_produtos`, licenca).Scan(&limite)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil // outra API já fez
		}
		if err != nil {
			return err
		}
		linhas, err := tx.Query(ctx, `
			UPDATE produtos SET publicado_ate = NULL WHERE id IN (
				SELECT p.id FROM produtos p WHERE p.loja_id = $1 AND `+naVitrine+` ORDER BY `+ordemDeQuemFica+` OFFSET $3)
			RETURNING id`, loja, licenca, limite)
		if err != nil {
			return err
		}
		ids, err := pgx.CollectRows(linhas, pgx.RowTo[string])
		if err != nil {
			return err
		}
		for _, id := range ids {
			if err := auditoria.Registrar(ctx, tx, auditoria.Registro{Loja: loja, Acao: "produto.saiu_pelo_plano", Alvo: id}); err != nil {
				return err
			}
		}
		n = len(ids)
		return nil
	})
	if err != nil {
		return 0, err
	}
	return n, nil
}
