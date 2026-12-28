// Package cupons cuida dos códigos de desconto, das lojas e da plataforma.
// Como não há compra no site, a loja confere o código e registra cada uso.
package cupons

import (
	"context"
	"reflect"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"konkilojaslocais/backend/internal/auditoria"
	"konkilojaslocais/backend/internal/database"
	"konkilojaslocais/backend/internal/descontos"
	"konkilojaslocais/backend/internal/regras"
	"konkilojaslocais/backend/internal/slug"
)

type Campos struct {
	Codigo string `json:"codigo"`
	descontos.Regra
	MinimoCentavos *int64 `json:"minimoCentavos"` // nulo sem compra mínima
	LimiteUsos     *int   `json:"limiteUsos"`     // nulo sem limite; o da plataforma soma todas as lojas
	// Nulo sem limite. Com ele, a loja pede o telefone ao registrar o uso.
	LimitePorPessoa *int `json:"limitePorPessoa"`
	// Aparece na página da loja. Senão, só funciona para quem tem o código.
	Publico     bool `json:"publico"`
	ComPromocao bool `json:"comPromocao"` // vale também para produtos em promoção
}

// LerCodigo deixa só letras maiúsculas e números: "Verão 10" vira "VERAO10".
func LerCodigo(texto string) string {
	return strings.ToUpper(strings.ReplaceAll(slug.Criar(texto), "-", ""))
}

func (c *Campos) conferir(daPlataforma bool) error {
	c.Codigo = LerCodigo(c.Codigo)
	if len(c.Codigo) < 3 || len(c.Codigo) > 20 {
		return regras.Recusa("O código deve ter de 3 a 20 letras e números.")
	}
	if err := c.Conferir(); err != nil {
		return err
	}
	switch {
	case daPlataforma && c.Alcance == "produtos":
		return regras.Recusa("Os cupons da plataforma valem para categorias ou para a loja toda.")
	case c.MinimoCentavos != nil && (*c.MinimoCentavos < 1 || *c.MinimoCentavos > 100_000_000):
		return regras.Recusa("A compra mínima deve ficar entre R$ 0,01 e R$ 1.000.000.")
	case c.Tipo == "valor" && (c.MinimoCentavos == nil || *c.MinimoCentavos <= c.Quanto):
		return regras.Recusa("Com desconto em reais, a compra mínima precisa ser maior que o desconto.")
	case c.LimiteUsos != nil && (*c.LimiteUsos < 1 || *c.LimiteUsos > 1_000_000):
		return regras.Recusa("O limite de usos deve ficar entre 1 e 1.000.000.")
	case c.LimitePorPessoa != nil && (*c.LimitePorPessoa < 1 || *c.LimitePorPessoa > 1000):
		return regras.Recusa("Os usos por pessoa devem ficar entre 1 e 1.000.")
	}
	return nil
}

func (c *Campos) destinos() []any {
	return append(append([]any{&c.Codigo}, c.Destinos()...), &c.MinimoCentavos, &c.LimiteUsos, &c.LimitePorPessoa, &c.Publico, &c.ComPromocao)
}

type Cupom struct {
	ID string `json:"id"`
	Campos
	Ativa    bool   `json:"ativa"`
	Situacao string `json:"situacao"` // "valendo", "agendado", "pausado", "esgotado" ou "encerrado"
	// Como "Feminino" e "Infantil: Meninas". Vazio nos outros alcances.
	Onde       []string            `json:"onde"`
	Escolhidos []descontos.Produto `json:"escolhidos"` // os produtos escolhidos um a um
	Usos       int                 `json:"usos"`
	NaoAceitam int                 `json:"naoAceitam"` // produtos que recusam cupons no cadastro
}

// DaPlataforma é um cupom da plataforma, como uma loja o vê: os usos são só os dela.
type DaPlataforma struct {
	Cupom
	Aceita *bool `json:"aceita"` // nulo se a loja ainda não respondeu
}

type Lista struct {
	// Zero se o plano não inclui cupons. Nulo sem licença.
	Limite       *int           `json:"limite"`
	EmUso        int            `json:"emUso"` // só os próprios, sem contar os encerrados
	Cupons       []Cupom        `json:"cupons"`
	DaPlataforma []DaPlataforma `json:"daPlataforma"`
}

type Participante struct {
	Nome string `json:"nome"`
	Usos int    `json:"usos"`
}

// NaPlataforma é o cupom da plataforma, como ela o vê.
type NaPlataforma struct {
	Cupom
	Lojas []Participante `json:"lojas"` // as que aceitam
}

type Cupons struct{ db *pgxpool.Pool }

func Novos(db *pgxpool.Pool) *Cupons { return &Cupons{db} }

var (
	campos = `r.codigo, ` + descontos.Colunas(descontos.Cupom) + `, r.minimo_centavos, r.limite_usos, r.limite_por_pessoa, r.publico, r.com_promocao`

	// $1 é a loja que olha, ou vazio para a plataforma.
	colunas = `r.id, ` + campos + `, r.ativa, situacao_do_cupom(r), ` + descontos.Onde(descontos.Cupom) + `,
		(SELECT COALESCE(jsonb_agg(` + descontos.ProdutoJSON + ` ORDER BY lower(p.nome), p.id), '[]')
			FROM cupom_produtos x JOIN produtos p ON p.id = x.produto_id WHERE x.cupom_id = r.id),
		(SELECT count(*) FROM cupom_usos u WHERE u.cupom_id = r.id AND ($1 = '' OR u.loja_id::text = $1)),
		(SELECT count(*) FROM produtos_do_cupom d WHERE d.cupom_id = r.id AND NOT d.aceita_cupom AND d.loja_id::text = $1)`
)

const usoDaLoja = `SELECT limite_de_cupons($1), (SELECT count(*) FROM cupons WHERE loja_id = $1 AND fim >= ` + database.Hoje + `)`

func (c *Cupom) destinosDaLista() []any {
	return append(append([]any{&c.ID}, c.destinos()...), &c.Ativa, &c.Situacao, &c.Onde, &c.Escolhidos, &c.Usos, &c.NaoAceitam)
}

// Listar traz os cupons da loja e os da plataforma que ela pode aceitar ou já aceitou.
func (c *Cupons) Listar(ctx context.Context, loja string) (l Lista, err error) {
	if err := c.db.QueryRow(ctx, usoDaLoja, loja).Scan(&l.Limite, &l.EmUso); err != nil {
		return l, err
	}
	linhas, err := c.db.Query(ctx, `SELECT `+colunas+` FROM cupons r WHERE r.loja_id::text = $1`+descontos.Ordem, loja)
	if err != nil {
		return l, err
	}
	if l.Cupons, err = pgx.CollectRows(linhas, func(x pgx.CollectableRow) (r Cupom, err error) {
		return r, x.Scan(r.destinosDaLista()...)
	}); err != nil {
		return l, err
	}
	linhas, err = c.db.Query(ctx, `
		SELECT `+colunas+`, y.aceita FROM cupons r LEFT JOIN cupom_lojas y ON y.cupom_id = r.id AND y.loja_id::text = $1
		WHERE r.loja_id IS NULL AND r.fim >= `+database.Hoje+` AND (r.ativa OR y.aceita)`+descontos.Ordem, loja)
	if err != nil {
		return l, err
	}
	l.DaPlataforma, err = pgx.CollectRows(linhas, func(x pgx.CollectableRow) (r DaPlataforma, err error) {
		return r, x.Scan(append(r.destinosDaLista(), &r.Aceita)...)
	})
	return l, err
}

// ListarDaPlataforma traz os cupons da plataforma com as lojas que aceitam.
func (c *Cupons) ListarDaPlataforma(ctx context.Context) ([]NaPlataforma, error) {
	linhas, err := c.db.Query(ctx, `
		SELECT `+colunas+`, (SELECT COALESCE(jsonb_agg(jsonb_build_object('nome', l.nome,
				'usos', (SELECT count(*) FROM cupom_usos u WHERE u.cupom_id = r.id AND u.loja_id = l.id)) ORDER BY lower(l.nome), l.id), '[]')
			FROM cupom_lojas y JOIN lojas l ON l.id = y.loja_id WHERE y.cupom_id = r.id AND y.aceita)
		FROM cupons r WHERE r.loja_id IS NULL`+descontos.Ordem, "")
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(linhas, func(x pgx.CollectableRow) (r NaPlataforma, err error) {
		return r, x.Scan(append(r.destinosDaLista(), &r.Lojas)...)
	})
}

const semLicenca = regras.Recusa("A loja está sem licença. Para usar cupons, fale com a plataforma.")
const semCupons = regras.Recusa("O plano da loja não inclui cupons.")

// conferirVaga é chamada com a loja travada: dois cupons ao mesmo tempo não podem passar do limite.
func conferirVaga(ctx context.Context, tx pgx.Tx, loja string) error {
	var limite *int
	var emUso int
	if err := tx.QueryRow(ctx, usoDaLoja, loja).Scan(&limite, &emUso); err != nil {
		return err
	}
	switch {
	case limite == nil:
		return semLicenca
	case *limite == 0:
		return semCupons
	case emUso >= *limite:
		return regras.Recusa("A loja chegou ao limite de cupons do plano. Exclua um ou espere o fim dele.")
	}
	return nil
}

// conferirCodigo impede que um código queira dizer duas coisas na mesma loja:
// o da plataforma não pode ser igual ao de nenhuma loja, nem o contrário.
func conferirCodigo(ctx context.Context, tx pgx.Tx, loja, id, codigo string) error {
	// Dois cadastros simultâneos do mesmo código esperam um pelo outro.
	if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended('cupom:' || $1, 0))`, codigo); err != nil {
		return err
	}
	var repetido bool
	if err := tx.QueryRow(ctx, `
		SELECT EXISTS (SELECT 1 FROM cupons WHERE codigo = $1 AND id::text <> $2 AND ($3 = '' OR loja_id IS NULL OR loja_id::text = $3))`,
		codigo, id, loja).Scan(&repetido); err != nil {
		return err
	}
	if repetido {
		return regras.Recusa("Já existe um cupom com este código.")
	}
	return nil
}

func gravarAlcance(ctx context.Context, tx pgx.Tx, loja, id string, c Campos) error {
	if err := c.GravarAlcance(ctx, tx, descontos.Cupom, loja, id); err != nil || loja == "" {
		return err
	}
	var entra bool
	if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM produtos_do_cupom WHERE cupom_id = $1 AND aceita_cupom)`, id).Scan(&entra); err != nil {
		return err
	}
	if !entra {
		return regras.Recusa("Nenhum produto entraria neste cupom. Ele precisa aceitar cupons no cadastro.")
	}
	return nil
}

// As funções abaixo servem à loja e à plataforma. Para a plataforma, a loja vem vazia.

// Criar já deixa o cupom valendo no período.
func (c *Cupons) Criar(ctx context.Context, ator, loja string, x Campos) (id string, err error) {
	if err := x.conferir(loja == ""); err != nil {
		return "", err
	}
	err = pgx.BeginFunc(ctx, c.db, func(tx pgx.Tx) error {
		if loja != "" {
			if err := descontos.TravarLoja(ctx, tx, loja); err != nil {
				return err
			}
			if err := conferirVaga(ctx, tx, loja); err != nil {
				return err
			}
		}
		if err := x.ConferirFim(ctx, tx); err != nil {
			return err
		}
		if err := conferirCodigo(ctx, tx, loja, "", x.Codigo); err != nil {
			return err
		}
		if err := tx.QueryRow(ctx, `
			INSERT INTO cupons (loja_id, codigo, tipo, quanto, alcance, inicio, fim, minimo_centavos, limite_usos, limite_por_pessoa, publico, com_promocao)
			VALUES (NULLIF($1, '')::uuid, $2, $3, $4, $5, $6::date, $7::date, $8, $9, $10, $11, $12) RETURNING id`,
			loja, x.Codigo, x.Tipo, x.Quanto, x.Alcance, x.Inicio, x.Fim, x.MinimoCentavos, x.LimiteUsos, x.LimitePorPessoa, x.Publico, x.ComPromocao).Scan(&id); err != nil {
			return err
		}
		if err := gravarAlcance(ctx, tx, loja, id, x); err != nil {
			return err
		}
		return auditoria.Registrar(ctx, tx, auditoria.Registro{Usuario: ator, Loja: loja, Acao: "cupom.criou", Alvo: id, Para: x})
	})
	return id, database.Traduzir(err, "", "")
}

// travar segura o cupom, que precisa ser da loja, ou da plataforma se ela vier vazia.
func travar(ctx context.Context, tx pgx.Tx, loja, id string) (x Campos, ativa, encerrado bool, err error) {
	if loja != "" {
		if err := descontos.TravarLoja(ctx, tx, loja); err != nil {
			return x, false, false, err
		}
	}
	err = tx.QueryRow(ctx, `
		SELECT `+campos+`, r.ativa, r.fim < `+database.Hoje+` FROM cupons r
		WHERE r.loja_id IS NOT DISTINCT FROM NULLIF($1, '')::uuid AND r.id::text = $2 FOR UPDATE`, loja, id).
		Scan(append(x.destinos(), &ativa, &encerrado)...)
	return x, ativa, encerrado, err
}

// Mudar vale na hora. Dar um novo período a um encerrado ocupa uma vaga do plano.
// Se as condições de um cupom da plataforma mudam, as lojas precisam aceitar de novo: são elas que pagam o desconto.
func (c *Cupons) Mudar(ctx context.Context, ator, loja, id string, x Campos) error {
	if err := x.conferir(loja == ""); err != nil {
		return err
	}
	err := pgx.BeginFunc(ctx, c.db, func(tx pgx.Tx) error {
		de, _, encerrado, err := travar(ctx, tx, loja, id)
		if err != nil {
			return err
		}
		antes, depois, err := auditoria.Diferencas(de, x)
		if err != nil || len(depois) == 0 {
			return err
		}
		if err := x.ConferirFim(ctx, tx); err != nil {
			return err
		}
		if encerrado && loja != "" {
			if err := conferirVaga(ctx, tx, loja); err != nil {
				return err
			}
		}
		if err := conferirCodigo(ctx, tx, loja, id, x.Codigo); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `
			UPDATE cupons SET codigo = $2, tipo = $3, quanto = $4, alcance = $5, inicio = $6::date, fim = $7::date, minimo_centavos = $8,
				limite_usos = $9, limite_por_pessoa = $10, publico = $11, com_promocao = $12 WHERE id = $1`,
			id, x.Codigo, x.Tipo, x.Quanto, x.Alcance, x.Inicio, x.Fim, x.MinimoCentavos, x.LimiteUsos, x.LimitePorPessoa, x.Publico, x.ComPromocao); err != nil {
			return err
		}
		if err := gravarAlcance(ctx, tx, loja, id, x); err != nil {
			return err
		}
		if x.LimitePorPessoa == nil {
			// Os telefones só existem para conferir esse limite.
			if _, err := tx.Exec(ctx, `UPDATE cupom_usos SET telefone = NULL WHERE cupom_id = $1 AND telefone IS NOT NULL`, id); err != nil {
				return err
			}
		}
		if loja == "" && mudouCondicoes(de, x) {
			if _, err := tx.Exec(ctx, `DELETE FROM cupom_lojas WHERE cupom_id = $1`, id); err != nil {
				return err
			}
			if _, err := tx.Exec(ctx, `UPDATE cupons SET condicoes_em = now() WHERE id = $1`, id); err != nil {
				return err
			}
		}
		if _, mudou := depois["quanto"]; mudou {
			antes["tipo"], depois["tipo"] = de.Tipo, x.Tipo // sem ele, não se sabe se são reais ou porcentagem
		}
		return auditoria.Registrar(ctx, tx, auditoria.Registro{Usuario: ator, Loja: loja, Acao: "cupom.mudou", Alvo: id, De: antes, Para: depois})
	})
	return database.Traduzir(err, "", "")
}

// O código e onde ele aparece não mudam o que a loja paga.
func mudouCondicoes(de, para Campos) bool {
	para.Codigo, para.Publico = de.Codigo, de.Publico
	return !reflect.DeepEqual(de, para)
}

// Ligar ou pausar vale na hora. Pausado, ele continua ocupando a vaga.
func (c *Cupons) Ligar(ctx context.Context, ator, loja, id string, ativa bool) error {
	err := pgx.BeginFunc(ctx, c.db, func(tx pgx.Tx) error {
		_, antes, _, err := travar(ctx, tx, loja, id)
		if err != nil || antes == ativa {
			return err
		}
		if _, err := tx.Exec(ctx, `UPDATE cupons SET ativa = $2 WHERE id = $1`, id, ativa); err != nil {
			return err
		}
		return auditoria.Registrar(ctx, tx, auditoria.Registro{Usuario: ator, Loja: loja, Acao: "cupom.mudou", Alvo: id,
			De: map[string]any{"ativa": antes}, Para: map[string]any{"ativa": ativa}})
	})
	return database.Traduzir(err, "", "")
}

// Excluir apaga também os usos registrados.
func (c *Cupons) Excluir(ctx context.Context, ator, loja, id string) error {
	err := pgx.BeginFunc(ctx, c.db, func(tx pgx.Tx) error {
		de, _, _, err := travar(ctx, tx, loja, id)
		if err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `DELETE FROM cupons WHERE id = $1`, id); err != nil {
			return err
		}
		return auditoria.Registrar(ctx, tx, auditoria.Registro{Usuario: ator, Loja: loja, Acao: "cupom.excluiu", Alvo: id, De: de})
	})
	return database.Traduzir(err, "", "")
}

// Responder diz se a loja aceita um cupom da plataforma. Ela pode mudar de ideia quando quiser.
func (c *Cupons) Responder(ctx context.Context, ator, loja, id string, aceita bool) error {
	err := pgx.BeginFunc(ctx, c.db, func(tx pgx.Tx) error {
		// Travado, as condições não mudam enquanto a loja responde.
		var codigo string
		var encerrado bool
		var antes *bool
		if err := tx.QueryRow(ctx, `SELECT id, codigo, fim < `+database.Hoje+` FROM cupons WHERE id::text = $1 AND loja_id IS NULL FOR UPDATE`, id).
			Scan(&id, &codigo, &encerrado); err != nil {
			return err
		}
		if err := tx.QueryRow(ctx, `SELECT (SELECT aceita FROM cupom_lojas WHERE cupom_id = $1 AND loja_id = $2)`, id, loja).Scan(&antes); err != nil {
			return err
		}
		if antes != nil && *antes == aceita {
			return nil
		}
		if aceita {
			var limite *int
			if err := tx.QueryRow(ctx, `SELECT limite_de_cupons($1)`, loja).Scan(&limite); err != nil {
				return err
			}
			switch {
			case limite == nil:
				return semLicenca
			case *limite == 0:
				return semCupons
			case encerrado:
				return regras.Recusa("Este cupom já encerrou.")
			}
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO cupom_lojas (cupom_id, loja_id, aceita) VALUES ($1, $2, $3)
			ON CONFLICT (cupom_id, loja_id) DO UPDATE SET aceita = $3, respondido_em = now()`, id, loja, aceita); err != nil {
			return err
		}
		acao := "cupom.aceitou"
		if !aceita {
			acao = "cupom.recusou"
		}
		return auditoria.Registrar(ctx, tx, auditoria.Registro{Usuario: ator, Loja: loja, Acao: acao, Alvo: id, Para: map[string]any{"codigo": codigo}})
	})
	return database.Traduzir(err, "", "")
}

// SemResposta é um cupom da plataforma que a loja ainda não aceitou nem recusou.
type SemResposta struct {
	ID, Codigo, Tipo string
	Quanto           int64
	Fim              string
	CondicoesEm      time.Time
}

func (c *Cupons) SemResposta(ctx context.Context, loja string) ([]SemResposta, error) {
	linhas, err := c.db.Query(ctx, `
		SELECT r.id, r.codigo, r.tipo, r.quanto, r.fim::text, r.condicoes_em FROM cupons r
		WHERE r.loja_id IS NULL AND situacao_do_cupom(r) IN ('valendo', 'agendado')
			AND NOT EXISTS (SELECT 1 FROM cupom_lojas y WHERE y.cupom_id = r.id AND y.loja_id = $1)`+descontos.Ordem, loja)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(linhas, pgx.RowToStructByPos[SemResposta])
}
