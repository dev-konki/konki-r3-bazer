// Package promocoes cuida dos descontos que cada loja dá por um período.
// O preço com desconto é calculado no banco, na view precos_em_promocao, e a vitrine só o lê.
package promocoes

import (
	"context"
	"strings"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"konkilojaslocais/backend/internal/auditoria"
	"konkilojaslocais/backend/internal/database"
	"konkilojaslocais/backend/internal/descontos"
	"konkilojaslocais/backend/internal/regras"
)

type Campos struct {
	Nome string `json:"nome"`
	descontos.Regra
}

func (c *Campos) conferir() error {
	c.Nome = strings.Join(strings.Fields(c.Nome), " ")
	if c.Nome == "" || utf8.RuneCountInString(c.Nome) > 60 {
		return regras.Recusa("Informe o nome, com até 60 letras.")
	}
	return c.Conferir()
}

func (c *Campos) destinos() []any { return append([]any{&c.Nome}, c.Destinos()...) }

type Produto struct {
	descontos.Produto
	PrecoNaPromocao *int64 `json:"precoNaPromocao"` // nulo se fica de fora
}

type Promocao struct {
	ID string `json:"id"`
	Campos
	Ativa    bool   `json:"ativa"`
	Situacao string `json:"situacao"` // "noAr", "agendada", "pausada" ou "encerrada"
	// Como "Feminino" e "Infantil: Meninas". Vazio nos outros alcances.
	Onde []string `json:"onde"`
	// Os escolhidos um a um.
	Escolhidos []Produto `json:"escolhidos"`
	Entram     int       `json:"entram"`
	NaoAceitam int       `json:"naoAceitam"` // o cadastro do produto recusa promoções
	SemPreco   int       `json:"semPreco"`   // sem preço, ou o desconto não deixa nenhum
}

type Lista struct {
	// Zero se o plano não inclui promoções. Nulo sem licença.
	Limite    *int       `json:"limite"`
	EmUso     int        `json:"emUso"` // sem contar as encerradas
	Promocoes []Promocao `json:"promocoes"`
}

type Promocoes struct{ db *pgxpool.Pool }

func Novas(db *pgxpool.Pool) *Promocoes { return &Promocoes{db} }

const usoDaLoja = `
	SELECT (SELECT pl.limite_promocoes FROM licencas li JOIN planos pl ON pl.id = li.plano_id
			WHERE li.loja_id = $1 AND ` + database.Hoje + ` BETWEEN li.inicio AND li.fim + li.dias_tolerancia
			ORDER BY li.inicio DESC LIMIT 1),
		(SELECT count(*) FROM promocoes WHERE loja_id = $1 AND fim >= ` + database.Hoje + `)`

var campos = `r.nome, ` + descontos.Colunas(descontos.Promocao)

// Listar traz primeiro as que valem ou vão valer, e por último as encerradas.
func (p *Promocoes) Listar(ctx context.Context, loja string) (l Lista, err error) {
	if err := p.db.QueryRow(ctx, usoDaLoja, loja).Scan(&l.Limite, &l.EmUso); err != nil {
		return l, err
	}
	linhas, err := p.db.Query(ctx, `
		SELECT r.id, `+campos+`, r.ativa,
			`+descontos.SituacaoNoPeriodo+`, `+descontos.Onde(descontos.Promocao)+`,
			(SELECT COALESCE(jsonb_agg(`+descontos.ProdutoJSON+` || jsonb_build_object('precoNaPromocao', CASE WHEN p.aceita_promocao THEN d.preco_centavos END)
					ORDER BY lower(p.nome), p.id), '[]')
				FROM promocao_produtos x JOIN produtos p ON p.id = x.produto_id JOIN produtos_da_promocao d ON d.promocao_id = r.id AND d.produto_id = p.id
				WHERE x.promocao_id = r.id),
			n.entram, n.nao_aceitam, n.sem_preco
		FROM promocoes r, LATERAL (
			SELECT count(*) FILTER (WHERE d.aceita_promocao AND d.preco_centavos IS NOT NULL) AS entram,
				count(*) FILTER (WHERE NOT d.aceita_promocao) AS nao_aceitam,
				count(*) FILTER (WHERE d.aceita_promocao AND d.preco_centavos IS NULL) AS sem_preco
			FROM produtos_da_promocao d WHERE d.promocao_id = r.id) n
		WHERE r.loja_id = $1`+descontos.Ordem, loja)
	if err != nil {
		return l, err
	}
	l.Promocoes, err = pgx.CollectRows(linhas, func(x pgx.CollectableRow) (r Promocao, err error) {
		destinos := append([]any{&r.ID}, r.destinos()...)
		return r, x.Scan(append(destinos, &r.Ativa, &r.Situacao, &r.Onde, &r.Escolhidos, &r.Entram, &r.NaoAceitam, &r.SemPreco)...)
	})
	return l, err
}

// conferirVaga é chamada com a loja travada: duas promoções ao mesmo tempo não podem passar do limite.
func conferirVaga(ctx context.Context, tx pgx.Tx, loja string) error {
	var limite *int
	var emUso int
	if err := tx.QueryRow(ctx, usoDaLoja, loja).Scan(&limite, &emUso); err != nil {
		return err
	}
	switch {
	case limite == nil:
		return regras.Recusa("A loja está sem licença. Para criar promoções, fale com a plataforma.")
	case *limite == 0:
		return regras.Recusa("O plano da loja não inclui promoções.")
	case emUso >= *limite:
		return regras.Recusa("A loja chegou ao limite de promoções do plano. Exclua uma ou espere o fim dela.")
	}
	return nil
}

func gravarAlcance(ctx context.Context, tx pgx.Tx, loja, id string, c Campos) error {
	if err := c.GravarAlcance(ctx, tx, descontos.Promocao, loja, id); err != nil {
		return err
	}
	var entra bool
	if err := tx.QueryRow(ctx, `
		SELECT EXISTS (SELECT 1 FROM produtos_da_promocao WHERE promocao_id = $1 AND aceita_promocao AND preco_centavos IS NOT NULL)`, id).Scan(&entra); err != nil {
		return err
	}
	if !entra {
		return regras.Recusa("Nenhum produto entraria nesta promoção. Ele precisa ter preço maior que o desconto e aceitar promoções no cadastro.")
	}
	return nil
}

// Criar já deixa a promoção valendo no período.
func (p *Promocoes) Criar(ctx context.Context, ator, loja string, c Campos) (id string, err error) {
	if err := c.conferir(); err != nil {
		return "", err
	}
	err = pgx.BeginFunc(ctx, p.db, func(tx pgx.Tx) error {
		if err := descontos.TravarLoja(ctx, tx, loja); err != nil {
			return err
		}
		if err := conferirVaga(ctx, tx, loja); err != nil {
			return err
		}
		if err := c.ConferirFim(ctx, tx); err != nil {
			return err
		}
		if err := tx.QueryRow(ctx, `
			INSERT INTO promocoes (loja_id, nome, tipo, quanto, alcance, inicio, fim) VALUES ($1, $2, $3, $4, $5, $6::date, $7::date) RETURNING id`,
			loja, c.Nome, c.Tipo, c.Quanto, c.Alcance, c.Inicio, c.Fim).Scan(&id); err != nil {
			return err
		}
		if err := gravarAlcance(ctx, tx, loja, id, c); err != nil {
			return err
		}
		return auditoria.Registrar(ctx, tx, auditoria.Registro{Usuario: ator, Loja: loja, Acao: "promocao.criou", Alvo: id, Para: c})
	})
	return id, database.Traduzir(err, "", "")
}

// travar segura a loja e lê a promoção, que precisa ser dela.
func travar(ctx context.Context, tx pgx.Tx, loja, id string) (c Campos, ativa, encerrada bool, err error) {
	if err := descontos.TravarLoja(ctx, tx, loja); err != nil {
		return c, false, false, err
	}
	err = tx.QueryRow(ctx, `SELECT `+campos+`, r.ativa, r.fim < `+database.Hoje+` FROM promocoes r WHERE r.loja_id = $1 AND r.id::text = $2`, loja, id).
		Scan(append(c.destinos(), &ativa, &encerrada)...)
	return c, ativa, encerrada, err
}

// Mudar vale na hora. Dar um novo período a uma encerrada ocupa uma vaga do plano.
func (p *Promocoes) Mudar(ctx context.Context, ator, loja, id string, c Campos) error {
	if err := c.conferir(); err != nil {
		return err
	}
	err := pgx.BeginFunc(ctx, p.db, func(tx pgx.Tx) error {
		de, _, encerrada, err := travar(ctx, tx, loja, id)
		if err != nil {
			return err
		}
		antes, depois, err := auditoria.Diferencas(de, c)
		if err != nil || len(depois) == 0 {
			return err
		}
		if err := c.ConferirFim(ctx, tx); err != nil {
			return err
		}
		if encerrada {
			if err := conferirVaga(ctx, tx, loja); err != nil {
				return err
			}
		}
		if _, err := tx.Exec(ctx, `
			UPDATE promocoes SET nome = $2, tipo = $3, quanto = $4, alcance = $5, inicio = $6::date, fim = $7::date WHERE id = $1`,
			id, c.Nome, c.Tipo, c.Quanto, c.Alcance, c.Inicio, c.Fim); err != nil {
			return err
		}
		if err := gravarAlcance(ctx, tx, loja, id, c); err != nil {
			return err
		}
		if _, mudou := depois["quanto"]; mudou {
			antes["tipo"], depois["tipo"] = de.Tipo, c.Tipo // sem ele, não se sabe se são reais ou porcentagem
		}
		return auditoria.Registrar(ctx, tx, auditoria.Registro{Usuario: ator, Loja: loja, Acao: "promocao.mudou", Alvo: id, De: antes, Para: depois})
	})
	return database.Traduzir(err, "", "")
}

// Ligar ou pausar vale na hora. Pausada, ela continua ocupando a vaga.
func (p *Promocoes) Ligar(ctx context.Context, ator, loja, id string, ativa bool) error {
	err := pgx.BeginFunc(ctx, p.db, func(tx pgx.Tx) error {
		_, antes, _, err := travar(ctx, tx, loja, id)
		if err != nil || antes == ativa {
			return err
		}
		if _, err := tx.Exec(ctx, `UPDATE promocoes SET ativa = $2 WHERE id = $1`, id, ativa); err != nil {
			return err
		}
		return auditoria.Registrar(ctx, tx, auditoria.Registro{Usuario: ator, Loja: loja, Acao: "promocao.mudou", Alvo: id,
			De: map[string]any{"ativa": antes}, Para: map[string]any{"ativa": ativa}})
	})
	return database.Traduzir(err, "", "")
}

func (p *Promocoes) Excluir(ctx context.Context, ator, loja, id string) error {
	err := pgx.BeginFunc(ctx, p.db, func(tx pgx.Tx) error {
		de, _, _, err := travar(ctx, tx, loja, id)
		if err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `DELETE FROM promocoes WHERE id = $1`, id); err != nil {
			return err
		}
		return auditoria.Registrar(ctx, tx, auditoria.Registro{Usuario: ator, Loja: loja, Acao: "promocao.excluiu", Alvo: id, De: de})
	})
	return database.Traduzir(err, "", "")
}
