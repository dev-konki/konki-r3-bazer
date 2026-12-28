package produtos

import (
	"context"

	"github.com/jackc/pgx/v5"

	"konkilojaslocais/backend/internal/auditoria"
	"konkilojaslocais/backend/internal/database"
	"konkilojaslocais/backend/internal/regras"
)

const (
	// A renovação abre nos últimos dias do prazo.
	diasParaRenovar = "7"

	naVitrine = `COALESCE(p.publicado_ate >= ` + database.Hoje + `, false)`
	vencendo  = `COALESCE(p.publicado_ate - ` + database.Hoje + ` BETWEEN 0 AND ` + diasParaRenovar + `, false)`
	restantes = `p.publicado_ate - ` + database.Hoje

	// Limite do plano da loja $1. Nenhuma linha se ela está sem licença.
	limiteProdutos = `
		SELECT pl.limite_produtos FROM licencas li JOIN planos pl ON pl.id = li.plano_id
		WHERE li.loja_id = $1 AND ` + database.Hoje + ` BETWEEN li.inicio AND li.fim + li.dias_tolerancia
		ORDER BY li.inicio DESC LIMIT 1`
)

// Publicacao é a situação de um produto na vitrine.
type Publicacao struct {
	Publicado bool `json:"publicado"`
	// Nulo se nunca foi publicado ou se a loja o tirou. Negativo com o prazo encerrado. Zero no último dia.
	DiasRestantes *int `json:"diasRestantes"`
	PodeRenovar   bool `json:"podeRenovar"`
	// Tirado pela moderação. A loja não publica de novo até ele ser liberado.
	Retirado bool `json:"retirado"`
}

// Resultado conta o que aconteceu com cada produto pedido.
type Resultado struct {
	Publicados int `json:"publicados"`
	Renovados  int `json:"renovados"`
	SemFoto    int `json:"semFoto"`
	SemVaga    int `json:"semVaga"`   // o plano está cheio
	Cedo       int `json:"cedo"`      // já publicados, e a renovação ainda não abriu
	Retirados  int `json:"retirados"` // pela moderação
}

const maximoPorVez = 100

var sumiram = regras.Recusa("Algum destes produtos não existe mais. Recarregue a página.")

// travarLoja faz as mudanças que dependem dos outros produtos esperarem uma pela outra.
// Vem sempre antes de travar um produto, para ninguém ficar esperando em círculo.
func travarLoja(ctx context.Context, tx pgx.Tx, loja string) error {
	_, err := tx.Exec(ctx, `SELECT 1 FROM lojas WHERE id = $1 FOR NO KEY UPDATE`, loja)
	return err
}

type item struct {
	id                  string
	naVitrine, vencendo bool
	temFoto, retirado   bool
}

// travar devolve os produtos na ordem pedida, sem repetir.
func travar(ctx context.Context, tx pgx.Tx, loja string, ids []string) ([]item, error) {
	if len(ids) == 0 || len(ids) > maximoPorVez {
		return nil, regras.Recusa("Escolha de 1 a 100 produtos.")
	}
	if err := travarLoja(ctx, tx, loja); err != nil {
		return nil, err
	}
	linhas, err := tx.Query(ctx, `
		SELECT p.id, `+naVitrine+`, `+vencendo+`, EXISTS (SELECT 1 FROM produto_imagens i WHERE i.produto_id = p.id), p.retirado
		FROM produtos p WHERE p.loja_id = $1 AND p.id::text = ANY ($2) ORDER BY p.id FOR UPDATE OF p`, loja, ids)
	if err != nil {
		return nil, err
	}
	achados := map[string]item{}
	var i item
	if _, err := pgx.ForEachRow(linhas, []any{&i.id, &i.naVitrine, &i.vencendo, &i.temFoto, &i.retirado}, func() error {
		achados[i.id] = i
		return nil
	}); err != nil {
		return nil, err
	}
	itens, vistos := []item{}, map[string]bool{}
	for _, id := range ids {
		x, ok := achados[id]
		if !ok {
			return nil, sumiram
		}
		if !vistos[id] {
			vistos[id] = true
			itens = append(itens, x)
		}
	}
	return itens, nil
}

// Publicar leva à vitrine pelo prazo da plataforma, ou renova o que está perto do fim.
// O que não pode ir não impede os outros: o resultado diz quantos ficaram e por quê.
func (p *Produtos) Publicar(ctx context.Context, ator, loja string, ids []string) (r Resultado, err error) {
	err = pgx.BeginFunc(ctx, p.db, func(tx pgx.Tx) error {
		itens, err := travar(ctx, tx, loja, ids)
		if err != nil {
			return err
		}
		publicados, limite, _, err := uso(ctx, tx, loja)
		if err != nil {
			return err
		}
		if limite == nil {
			return regras.Recusa("A loja está sem licença. Para publicar, fale com a plataforma.")
		}
		for _, x := range itens {
			acao := "produto.publicou"
			switch {
			case x.retirado:
				r.Retirados++
				continue
			case x.naVitrine && !x.vencendo:
				r.Cedo++
				continue
			case !x.temFoto:
				r.SemFoto++
				continue
			case x.naVitrine:
				acao = "produto.renovou"
				r.Renovados++
			case publicados >= *limite:
				r.SemVaga++
				continue
			default:
				publicados++
				r.Publicados++
			}
			var ate string
			if err := tx.QueryRow(ctx, `
				UPDATE produtos SET publicado_em = now(), publicado_ate = `+database.Hoje+` + (SELECT dias_publicacao FROM configuracoes)
				WHERE id = $1 RETURNING publicado_ate::text`, x.id).Scan(&ate); err != nil {
				return err
			}
			if err := auditoria.Registrar(ctx, tx, auditoria.Registro{Usuario: ator, Loja: loja, Acao: acao, Alvo: x.id,
				Para: map[string]any{"publicadoAte": ate}}); err != nil {
				return err
			}
		}
		return nil
	})
	return r, database.Traduzir(err, "", "")
}

// TirarDaVitrine vale na hora e funciona até sem licença. Devolve quantos estavam publicados.
func (p *Produtos) TirarDaVitrine(ctx context.Context, ator, loja string, ids []string) (n int, err error) {
	err = pgx.BeginFunc(ctx, p.db, func(tx pgx.Tx) error {
		itens, err := travar(ctx, tx, loja, ids)
		if err != nil {
			return err
		}
		for _, x := range itens {
			if !x.naVitrine {
				continue
			}
			n++
			if _, err := tx.Exec(ctx, `UPDATE produtos SET publicado_ate = NULL WHERE id = $1`, x.id); err != nil {
				return err
			}
			if err := auditoria.Registrar(ctx, tx, auditoria.Registro{Usuario: ator, Loja: loja, Acao: "produto.tirou_da_vitrine", Alvo: x.id}); err != nil {
				return err
			}
		}
		return nil
	})
	return n, database.Traduzir(err, "", "")
}

// uso devolve quantos estão na vitrine, o limite do plano (nulo sem licença) e quantos estão perto do fim.
func uso(ctx context.Context, db consultavel, loja string) (publicados int, limite *int, acabando int, err error) {
	err = db.QueryRow(ctx, `
		SELECT count(*) FILTER (WHERE `+naVitrine+`), (`+limiteProdutos+`), count(*) FILTER (WHERE `+vencendo+`)
		FROM produtos p WHERE p.loja_id = $1 AND p.publicado_ate IS NOT NULL`, loja).Scan(&publicados, &limite, &acabando)
	return publicados, limite, acabando, err
}

// Vencendo é um produto que já pode ser renovado.
type Vencendo struct {
	ID, Nome string
	Ate      string // último dia na vitrine
}

// Vencendo devolve primeiro os que saem antes.
func (p *Produtos) Vencendo(ctx context.Context, loja string) ([]Vencendo, error) {
	linhas, err := p.db.Query(ctx, `
		SELECT p.id, p.nome, p.publicado_ate::text FROM produtos p
		WHERE p.loja_id = $1 AND `+vencendo+` ORDER BY p.publicado_ate, lower(p.nome), p.id`, loja)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(linhas, pgx.RowToStructByPos[Vencendo])
}
