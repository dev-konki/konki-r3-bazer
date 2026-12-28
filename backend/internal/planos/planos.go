// Package planos cuida dos planos que a plataforma oferece às lojas.
package planos

import (
	"context"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"konkilojaslocais/backend/internal/auditoria"
	"konkilojaslocais/backend/internal/database"
	"konkilojaslocais/backend/internal/regras"
)

// Dados do plano que a plataforma define.
type Dados struct {
	Nome           string `json:"nome"`
	LimiteProdutos int    `json:"limiteProdutos"` // publicados
	LimiteUsuarios int    `json:"limiteUsuarios"` // da equipe, sem contar o dono
	// Sem contar as encerradas. Zero: o plano não inclui promoções.
	LimitePromocoes int `json:"limitePromocoes"`
	// Só os da própria loja contam. Zero: o plano não inclui cupons, nem os da plataforma.
	LimiteCupons int `json:"limiteCupons"`
	// Só as da própria loja. Zero: o plano não as inclui. Participar das do site é livre.
	LimiteCampanhas int `json:"limiteCampanhas"`
	// Contando as escondidas. Zero: o plano não as inclui.
	LimiteColecoes int `json:"limiteColecoes"`
	// Contando os escondidos. Zero: o plano não os inclui.
	LimiteBanners int   `json:"limiteBanners"`
	PrecoCentavos int64 `json:"precoCentavos"`
	PeriodoMeses  int   `json:"periodoMeses"`
	// Desativado, não é oferecido a novas lojas, mas continua valendo para quem já o tem.
	Ativo bool `json:"ativo"`
}

type Plano struct {
	ID string `json:"id"`
	Dados
	// Lojas com licença deste plano hoje, contando a tolerância.
	Lojas int `json:"lojas"`
}

type Planos struct{ db *pgxpool.Pool }

func Novos(db *pgxpool.Pool) *Planos { return &Planos{db} }

const repetido = regras.Recusa("Já existe um plano com esse nome.")

// Listar devolve todos, do mais barato por mês ao mais caro.
func (p *Planos) Listar(ctx context.Context) ([]Plano, error) {
	linhas, err := p.db.Query(ctx, `
		SELECT p.id, p.nome, p.limite_produtos, p.limite_usuarios, p.limite_promocoes, p.limite_cupons, p.limite_campanhas, p.limite_colecoes, p.limite_banners, p.preco_centavos, p.periodo_meses, p.ativo, (
			SELECT count(*) FROM licencas li
			WHERE li.plano_id = p.id
			  AND `+database.Hoje+` BETWEEN li.inicio AND li.fim + li.dias_tolerancia
			  -- Na tolerância de uma licença pode já valer a seguinte.
			  AND NOT EXISTS (
				SELECT 1 FROM licencas x WHERE x.loja_id = li.loja_id AND x.inicio > li.inicio
				  AND x.inicio <= `+database.Hoje+`)
		)
		FROM planos p
		ORDER BY p.preco_centavos::numeric / p.periodo_meses, p.nome`)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(linhas, func(l pgx.CollectableRow) (x Plano, err error) {
		err = l.Scan(&x.ID, &x.Nome, &x.LimiteProdutos, &x.LimiteUsuarios, &x.LimitePromocoes, &x.LimiteCupons, &x.LimiteCampanhas, &x.LimiteColecoes, &x.LimiteBanners, &x.PrecoCentavos, &x.PeriodoMeses, &x.Ativo, &x.Lojas)
		return x, err
	})
}

func (d *Dados) conferir() error {
	d.Nome = strings.Join(strings.Fields(d.Nome), " ")
	switch {
	case d.Nome == "" || utf8.RuneCountInString(d.Nome) > 40:
		return regras.Recusa("Informe o nome, com até 40 letras.")
	case d.LimiteProdutos < 1 || d.LimiteProdutos > 1_000_000:
		return regras.Recusa("O limite de produtos deve ficar entre 1 e 1.000.000.")
	case d.LimiteUsuarios < 0 || d.LimiteUsuarios > 10_000:
		return regras.Recusa("O limite de usuários deve ficar entre 0 e 10.000.")
	case d.LimiteCupons < 0 || d.LimiteCupons > 1000:
		return regras.Recusa("O limite de cupons deve ficar entre 0 e 1.000.")
	case d.LimiteBanners < 0 || d.LimiteBanners > 20:
		return regras.Recusa("O limite de banners deve ficar entre 0 e 20.")
	case d.LimiteColecoes < 0 || d.LimiteColecoes > 1000:
		return regras.Recusa("O limite de coleções deve ficar entre 0 e 1.000.")
	case d.LimiteCampanhas < 0 || d.LimiteCampanhas > 1000:
		return regras.Recusa("O limite de campanhas deve ficar entre 0 e 1.000.")
	case d.LimitePromocoes < 0 || d.LimitePromocoes > 1000:
		return regras.Recusa("O limite de promoções deve ficar entre 0 e 1.000.")
	case d.PrecoCentavos < 0 || d.PrecoCentavos > 100_000_000:
		return regras.Recusa("O preço deve ficar entre R$ 0 e R$ 1.000.000.")
	case !slices.Contains([]int{1, 3, 12}, d.PeriodoMeses):
		return regras.Recusa("A cobrança deve ser por mês, trimestre ou ano.")
	}
	return nil
}

// Criar cadastra um plano já oferecido às lojas.
func (p *Planos) Criar(ctx context.Context, ator string, d Dados) (id string, err error) {
	d.Ativo = true
	if err := d.conferir(); err != nil {
		return "", err
	}
	err = pgx.BeginFunc(ctx, p.db, func(tx pgx.Tx) error {
		if err := tx.QueryRow(ctx, `
			INSERT INTO planos (nome, limite_produtos, limite_usuarios, preco_centavos, periodo_meses, ativo, limite_promocoes, limite_cupons, limite_campanhas, limite_colecoes, limite_banners)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11) RETURNING id`,
			d.Nome, d.LimiteProdutos, d.LimiteUsuarios, d.PrecoCentavos, d.PeriodoMeses, d.Ativo, d.LimitePromocoes, d.LimiteCupons, d.LimiteCampanhas, d.LimiteColecoes, d.LimiteBanners).Scan(&id); err != nil {
			return err
		}
		return auditoria.Registrar(ctx, tx, auditoria.Registro{Usuario: ator, Acao: "plano.criou", Alvo: id, Para: d})
	})
	return id, database.Traduzir(err, repetido, "")
}

// Mudanca altera só os campos informados.
type Mudanca struct {
	Nome            *string `json:"nome"`
	LimiteProdutos  *int    `json:"limiteProdutos"`
	LimiteUsuarios  *int    `json:"limiteUsuarios"`
	LimitePromocoes *int    `json:"limitePromocoes"`
	LimiteCupons    *int    `json:"limiteCupons"`
	LimiteCampanhas *int    `json:"limiteCampanhas"`
	LimiteColecoes  *int    `json:"limiteColecoes"`
	LimiteBanners   *int    `json:"limiteBanners"`
	PrecoCentavos   *int64  `json:"precoCentavos"`
	PeriodoMeses    *int    `json:"periodoMeses"`
	Ativo           *bool   `json:"ativo"`
}

func (m Mudanca) aplicar(d Dados) Dados {
	trocar(&d.Nome, m.Nome)
	trocar(&d.LimiteProdutos, m.LimiteProdutos)
	trocar(&d.LimiteUsuarios, m.LimiteUsuarios)
	trocar(&d.LimitePromocoes, m.LimitePromocoes)
	trocar(&d.LimiteCupons, m.LimiteCupons)
	trocar(&d.LimiteCampanhas, m.LimiteCampanhas)
	trocar(&d.LimiteColecoes, m.LimiteColecoes)
	trocar(&d.LimiteBanners, m.LimiteBanners)
	trocar(&d.PrecoCentavos, m.PrecoCentavos)
	trocar(&d.PeriodoMeses, m.PeriodoMeses)
	trocar(&d.Ativo, m.Ativo)
	return d
}

func trocar[T any](destino, valor *T) {
	if valor != nil {
		*destino = *valor
	}
}

// Mudar os limites vale na hora para as lojas que já têm o plano. O preço, só na renovação:
// cada licença guarda o que foi contratado.
// Um limite menor não remove nada: só impede novos produtos, usuários, promoções, cupons, campanhas, coleções e banners.
// Com zero em um dos cinco últimos, os que existem param de valer até voltarem ao plano.
func (p *Planos) Mudar(ctx context.Context, ator, id string, m Mudanca) error {
	err := pgx.BeginFunc(ctx, p.db, func(tx pgx.Tx) error {
		var de Dados
		if err := tx.QueryRow(ctx, `
			SELECT nome, limite_produtos, limite_usuarios, preco_centavos, periodo_meses, ativo, limite_promocoes, limite_cupons, limite_campanhas, limite_colecoes, limite_banners
			FROM planos WHERE id::text = $1 FOR UPDATE`, id).
			Scan(&de.Nome, &de.LimiteProdutos, &de.LimiteUsuarios, &de.PrecoCentavos, &de.PeriodoMeses, &de.Ativo, &de.LimitePromocoes, &de.LimiteCupons, &de.LimiteCampanhas, &de.LimiteColecoes, &de.LimiteBanners); err != nil {
			return err
		}
		para := m.aplicar(de)
		if err := para.conferir(); err != nil {
			return err
		}
		if para == de {
			return nil
		}
		if _, err := tx.Exec(ctx, `
			UPDATE planos SET nome = $2, limite_produtos = $3, limite_usuarios = $4, preco_centavos = $5, periodo_meses = $6, ativo = $7, limite_promocoes = $8, limite_cupons = $9, limite_campanhas = $10, limite_colecoes = $11, limite_banners = $12
			WHERE id = $1`, id, para.Nome, para.LimiteProdutos, para.LimiteUsuarios, para.PrecoCentavos, para.PeriodoMeses, para.Ativo, para.LimitePromocoes, para.LimiteCupons, para.LimiteCampanhas, para.LimiteColecoes, para.LimiteBanners); err != nil {
			return err
		}
		return auditoria.Registrar(ctx, tx, auditoria.Registro{Usuario: ator, Acao: "plano.mudou", Alvo: id, De: de, Para: para})
	})
	return database.Traduzir(err, repetido, "")
}
