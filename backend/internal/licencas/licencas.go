// Package licencas cuida dos planos contratados pelas lojas. A licença decide se a loja está no ar.
package licencas

import (
	"cmp"
	"context"
	"errors"
	"slices"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"konkilojaslocais/backend/internal/auditoria"
	"konkilojaslocais/backend/internal/database"
	"konkilojaslocais/backend/internal/regras"
)

type Situacao string

const (
	Futura     Situacao = "futura"
	Vigente    Situacao = "vigente"
	Tolerancia Situacao = "tolerancia" // venceu, mas a loja continua no ar
	Encerrada  Situacao = "encerrada"
)

// Licenca com as datas no formato 2026-12-31. O fim está incluído.
type Licenca struct {
	ID             string `json:"id"`
	PlanoID        string `json:"planoId"`
	Plano          string `json:"plano"`
	PrecoCentavos  int64  `json:"precoCentavos"` // contratado, mesmo que o plano mude
	PeriodoMeses   int    `json:"periodoMeses"`
	Inicio         string `json:"inicio"`
	Fim            string `json:"fim"`
	DiasTolerancia int    `json:"diasTolerancia"`
	// Do plano hoje: mudar o plano vale na hora.
	LimiteProdutos  int      `json:"limiteProdutos"`
	LimiteUsuarios  int      `json:"limiteUsuarios"`
	LimitePromocoes int      `json:"limitePromocoes"`
	LimiteCupons    int      `json:"limiteCupons"`
	LimiteCampanhas int      `json:"limiteCampanhas"`
	LimiteColecoes  int      `json:"limiteColecoes"`
	LimiteBanners   int      `json:"limiteBanners"`
	DiasRestantes   int      `json:"diasRestantes"` // até o fim; negativo depois dele
	Situacao        Situacao `json:"situacao"`
	// Negativo ou zero depois que ela começa.
	DiasParaComecar int `json:"-"`
	// Só a última pode mudar, para não deixar buracos nem sobrepor períodos.
	Ultima       bool `json:"ultima"`
	PodeDesfazer bool `json:"podeDesfazer"`
}

// DaLoja resume a situação de uma loja.
type DaLoja struct {
	LojaID string `json:"lojaId"`
	Loja   string `json:"loja"`
	Ativa  bool   `json:"ativa"`
	// A última que começou, mesmo vencida. Nula se a loja nunca teve licença.
	Atual   *Licenca `json:"atual"`
	Proxima *Licenca `json:"proxima"`
}

type Licencas struct{ db *pgxpool.Pool }

func Novas(db *pgxpool.Pool) *Licencas { return &Licencas{db} }

// Só se desfaz o que não começou ou foi contratado hoje.
const (
	desfazivel = `(li.inicio > ` + database.Hoje + ` OR (li.criado_em AT TIME ZONE 'America/Sao_Paulo')::date = ` + database.Hoje + `)`
	posterior  = `EXISTS (SELECT 1 FROM licencas x WHERE x.loja_id = li.loja_id AND x.inicio > li.inicio)`
	consulta   = `
		SELECT li.loja_id, li.id, p.id, p.nome, li.preco_centavos, li.periodo_meses, li.inicio::text, li.fim::text,
			li.dias_tolerancia, p.limite_produtos, p.limite_usuarios, p.limite_promocoes, p.limite_cupons, p.limite_campanhas, p.limite_colecoes, p.limite_banners, li.fim - ` + database.Hoje + `, li.inicio - ` + database.Hoje + `,
			CASE
				WHEN li.inicio > ` + database.Hoje + ` THEN 'futura'
				WHEN li.fim >= ` + database.Hoje + ` THEN 'vigente'
				-- Na tolerância de uma licença pode já valer a seguinte.
				WHEN li.fim + li.dias_tolerancia >= ` + database.Hoje + ` AND NOT EXISTS (
					SELECT 1 FROM licencas x WHERE x.loja_id = li.loja_id AND x.inicio > li.inicio AND x.inicio <= ` + database.Hoje + `
				) THEN 'tolerancia'
				ELSE 'encerrada'
			END,
			NOT ` + posterior + `, ` + desfazivel + ` AND NOT ` + posterior + `
		FROM licencas li JOIN planos p ON p.id = li.plano_id `
)

func ler(l pgx.CollectableRow) (loja string, x Licenca, err error) {
	err = l.Scan(&loja, &x.ID, &x.PlanoID, &x.Plano, &x.PrecoCentavos, &x.PeriodoMeses, &x.Inicio, &x.Fim,
		&x.DiasTolerancia, &x.LimiteProdutos, &x.LimiteUsuarios, &x.LimitePromocoes, &x.LimiteCupons, &x.LimiteCampanhas, &x.LimiteColecoes, &x.LimiteBanners, &x.DiasRestantes, &x.DiasParaComecar, &x.Situacao, &x.Ultima, &x.PodeDesfazer)
	return loja, x, err
}

// Listar devolve todas as lojas. As que ficam sem licença antes vêm primeiro.
func (s *Licencas) Listar(ctx context.Context) ([]DaLoja, error) {
	linhas, err := s.db.Query(ctx, `SELECT id, nome, ativa FROM lojas ORDER BY lower(nome), id`)
	if err != nil {
		return nil, err
	}
	lojas, err := pgx.CollectRows(linhas, func(l pgx.CollectableRow) (x DaLoja, err error) {
		return x, l.Scan(&x.LojaID, &x.Loja, &x.Ativa)
	})
	if err != nil {
		return nil, err
	}
	correntes, err := s.correntes(ctx, nil)
	if err != nil {
		return nil, err
	}
	for i := range lojas {
		c := correntes[lojas[i].LojaID]
		lojas[i].Atual, lojas[i].Proxima = c.atual, c.proxima
	}
	slices.SortStableFunc(lojas, func(a, b DaLoja) int { return cmp.Compare(a.fim(), b.fim()) })
	return lojas, nil
}

type corrente struct{ atual, proxima *Licenca }

// correntes devolve, por loja, a última licença que começou e a próxima. Sem lojas informadas, de todas.
func (s *Licencas) correntes(ctx context.Context, lojas []string) (map[string]corrente, error) {
	linhas, err := s.db.Query(ctx, consulta+`
		WHERE ($1::text[] IS NULL OR li.loja_id = ANY($1::text[]::uuid[])) AND (li.inicio > `+database.Hoje+` OR li.inicio = (
			SELECT max(x.inicio) FROM licencas x WHERE x.loja_id = li.loja_id AND x.inicio <= `+database.Hoje+`))`, lojas)
	if err != nil {
		return nil, err
	}
	defer linhas.Close()
	r := map[string]corrente{}
	for linhas.Next() {
		loja, li, err := ler(linhas)
		if err != nil {
			return nil, err
		}
		c := r[loja]
		if li.Situacao == Futura {
			c.proxima = &li
		} else {
			c.atual = &li
		}
		r[loja] = c
	}
	return r, linhas.Err()
}

func (l DaLoja) fim() string {
	switch {
	case l.Proxima != nil:
		return l.Proxima.Fim
	case l.Atual != nil:
		return l.Atual.Fim
	}
	return ""
}

// Historico devolve as licenças de uma loja, da mais nova à mais antiga.
func (s *Licencas) Historico(ctx context.Context, loja string) ([]Licenca, error) {
	var id string
	if err := s.db.QueryRow(ctx, `SELECT id FROM lojas WHERE id::text = $1`, loja).Scan(&id); err != nil {
		return nil, database.Traduzir(err, "", "")
	}
	linhas, err := s.db.Query(ctx, consulta+`WHERE li.loja_id = $1 ORDER BY li.inicio DESC`, id)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(linhas, func(l pgx.CollectableRow) (Licenca, error) {
		_, x, err := ler(l)
		return x, err
	})
}

type Contrato struct {
	PlanoID string `json:"planoId"`
	// Só para quem não tem licença no ar. Vazio, começa hoje.
	Inicio string `json:"inicio"`
}

// Contratar dá a primeira licença ou renova. O preço é o do plano neste momento.
// A renovação continua a licença atual, inclusive na tolerância: não há dias perdidos nem de graça.
func (s *Licencas) Contratar(ctx context.Context, ator, loja string, c Contrato) (id string, err error) {
	if c.Inicio != "" {
		if _, err := time.Parse(time.DateOnly, c.Inicio); err != nil {
			return "", regras.Recusa("Informe uma data de início válida.")
		}
	}
	err = pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error {
		// Trava a loja: dois cliques não podem contratar duas vezes.
		if err := tx.QueryRow(ctx, `SELECT id FROM lojas WHERE id::text = $1 FOR UPDATE`, loja).Scan(&loja); err != nil {
			return err
		}
		var planoAtual, seguinte string
		var futura, noAr bool
		err := tx.QueryRow(ctx, `
			SELECT plano_id, inicio > `+database.Hoje+`, fim + dias_tolerancia >= `+database.Hoje+`, (fim + 1)::text
			FROM licencas WHERE loja_id = $1 ORDER BY inicio DESC LIMIT 1`, loja).Scan(&planoAtual, &futura, &noAr, &seguinte)
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return err
		}
		if futura {
			return regras.Recusa("Esta loja já tem uma próxima licença contratada.")
		}
		if noAr {
			if c.Inicio != "" {
				return regras.Recusa("A renovação começa no dia seguinte ao fim da licença atual.")
			}
			c.Inicio = seguinte
		} else {
			var valida bool
			if err := tx.QueryRow(ctx, `
				SELECT d::text, d BETWEEN `+database.Hoje+` AND `+database.Hoje+` + 366
				FROM (SELECT COALESCE(NULLIF($1, '')::date, `+database.Hoje+`) AS d) x`, c.Inicio).Scan(&c.Inicio, &valida); err != nil {
				return err
			}
			if !valida {
				return regras.Recusa("A licença deve começar entre hoje e daqui a um ano.")
			}
		}

		var plano string
		var preco int64
		var meses int
		var ativo bool
		err = tx.QueryRow(ctx, `SELECT nome, preco_centavos, periodo_meses, ativo FROM planos WHERE id::text = $1`, c.PlanoID).
			Scan(&plano, &preco, &meses, &ativo)
		if errors.Is(err, pgx.ErrNoRows) {
			return regras.Recusa("Escolha um plano.")
		}
		if err != nil {
			return err
		}
		if !ativo && !(noAr && c.PlanoID == planoAtual) {
			return regras.Recusa("Este plano está desativado. Só quem já o tem pode renovar.")
		}
		var fim string
		if err := tx.QueryRow(ctx, `
			INSERT INTO licencas (loja_id, plano_id, preco_centavos, periodo_meses, inicio, fim, dias_tolerancia)
			VALUES ($1, $2, $3, $4, $5::date, ($5::date + make_interval(months => $4))::date - 1, (SELECT dias_tolerancia FROM configuracoes))
			RETURNING id, fim::text`, loja, c.PlanoID, preco, meses, c.Inicio).Scan(&id, &fim); err != nil {
			return err
		}
		acao := "licenca.contratou"
		if noAr {
			acao = "licenca.renovou"
		}
		return auditoria.Registrar(ctx, tx, auditoria.Registro{Usuario: ator, Loja: loja, Acao: acao, Alvo: id,
			Para: map[string]any{"plano": plano, "precoCentavos": preco, "periodoMeses": meses, "inicio": c.Inicio, "fim": fim}})
	})
	return id, database.Traduzir(err, "", "")
}

// Mudanca altera só os campos informados.
type Mudanca struct {
	Fim            *string `json:"fim"`
	DiasTolerancia *int    `json:"diasTolerancia"`
}

type ajuste struct {
	Fim            string `json:"fim"`
	DiasTolerancia int    `json:"diasTolerancia"`
}

// travar segura a loja e a licença, e recusa se já houver outra depois dela.
func travar(ctx context.Context, tx pgx.Tx, id string) (loja string, a ajuste, err error) {
	if err = tx.QueryRow(ctx, `
		SELECT l.id, li.fim::text, li.dias_tolerancia FROM licencas li JOIN lojas l ON l.id = li.loja_id
		WHERE li.id::text = $1 FOR UPDATE`, id).Scan(&loja, &a.Fim, &a.DiasTolerancia); err != nil {
		return loja, a, err
	}
	// Em outra consulta, para enxergar o que foi gravado enquanto esta esperava.
	var temOutra bool
	if err = tx.QueryRow(ctx, `SELECT `+posterior+` FROM licencas li WHERE li.id = $1`, id).Scan(&temOutra); err != nil {
		return loja, a, err
	}
	if temOutra {
		err = regras.Recusa("Só a última licença da loja pode mudar.")
	}
	return loja, a, err
}

// Mudar ajusta o fim e a tolerância da última licença. O preço contratado não muda.
func (s *Licencas) Mudar(ctx context.Context, ator, id string, m Mudanca) error {
	if m.Fim != nil {
		if _, err := time.Parse(time.DateOnly, *m.Fim); err != nil {
			return regras.Recusa("Informe uma data de fim válida.")
		}
	}
	if m.DiasTolerancia != nil && (*m.DiasTolerancia < 0 || *m.DiasTolerancia > 30) {
		return regras.Recusa("A tolerância deve ficar entre 0 e 30 dias.")
	}
	err := pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error {
		loja, de, err := travar(ctx, tx, id)
		if err != nil {
			return err
		}
		para := de
		if m.Fim != nil {
			para.Fim = *m.Fim
		}
		if m.DiasTolerancia != nil {
			para.DiasTolerancia = *m.DiasTolerancia
		}
		if para == de {
			return nil
		}
		t, err := tx.Exec(ctx, `
			UPDATE licencas SET fim = $2::date, dias_tolerancia = $3
			WHERE id = $1 AND $2::date BETWEEN inicio AND `+database.Hoje+` + 1830`, id, para.Fim, para.DiasTolerancia)
		if err != nil {
			return err
		}
		if t.RowsAffected() == 0 {
			return regras.Recusa("O fim não pode ser antes do início nem daqui a mais de cinco anos.")
		}
		return auditoria.Registrar(ctx, tx, auditoria.Registro{Usuario: ator, Loja: loja, Acao: "licenca.mudou", Alvo: id, De: de, Para: para})
	})
	return database.Traduzir(err, "", "")
}

// Desfazer apaga uma licença contratada por engano. A auditoria guarda o que ela era.
func (s *Licencas) Desfazer(ctx context.Context, ator, id string) error {
	err := pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error {
		loja, _, err := travar(ctx, tx, id)
		if err != nil {
			return err
		}
		var plano, inicio, fim string
		var preco int64
		err = tx.QueryRow(ctx, `
			DELETE FROM licencas li USING planos p WHERE li.id = $1 AND p.id = li.plano_id AND `+desfazivel+`
			RETURNING p.nome, li.preco_centavos, li.inicio::text, li.fim::text`, id).Scan(&plano, &preco, &inicio, &fim)
		if errors.Is(err, pgx.ErrNoRows) {
			return regras.Recusa("Esta licença já começou e não foi contratada hoje. Para encerrar, mude a data de fim.")
		}
		if err != nil {
			return err
		}
		return auditoria.Registrar(ctx, tx, auditoria.Registro{Usuario: ator, Loja: loja, Acao: "licenca.desfez", Alvo: id,
			De: map[string]any{"plano": plano, "precoCentavos": preco, "inicio": inicio, "fim": fim}})
	})
	return database.Traduzir(err, "", "")
}
