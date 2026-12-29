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
	// Com o dinheiro no gateway, a fatura voltaria a cobrar quem já pagou.
	pagaOnline = `EXISTS (SELECT 1 FROM faturas x JOIN cobrancas c ON c.fatura_id = x.id WHERE x.licenca_id = li.id AND c.quitou AND c.situacao = 'paga')`
	// PodeDesfazer vale para uma licença "li".
	PodeDesfazer = desfazivel + ` AND NOT ` + posterior + ` AND NOT ` + pagaOnline
	consulta     = `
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
			NOT ` + posterior + `, ` + PodeDesfazer + `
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

// Ultima é de onde parte uma licença nova: a última da loja, se houver.
type Ultima struct {
	Loja, ID, PlanoID, Fim string
	NoAr                   bool // vigente ou em tolerância: a nova continua dela
	seguinte               string
}

// Proposta é o que uma licença nova vai custar.
type Proposta struct {
	PlanoID, Plano string
	PrecoCentavos  int64
	PeriodoMeses   int
}

// AntesDeContratar trava a loja, para dois cliques não contratarem duas vezes, e recusa se já há uma licença por começar.
func AntesDeContratar(ctx context.Context, tx pgx.Tx, loja string) (u Ultima, err error) {
	if err := tx.QueryRow(ctx, `SELECT id FROM lojas WHERE id::text = $1 FOR UPDATE`, loja).Scan(&u.Loja); err != nil {
		return u, err
	}
	var futura bool
	err = tx.QueryRow(ctx, `
		SELECT id, plano_id, inicio > `+database.Hoje+`, fim + dias_tolerancia >= `+database.Hoje+`, fim::text, (fim + 1)::text
		FROM licencas WHERE loja_id = $1 ORDER BY inicio DESC LIMIT 1`, u.Loja).Scan(&u.ID, &u.PlanoID, &futura, &u.NoAr, &u.Fim, &u.seguinte)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return u, err
	}
	if futura {
		return u, regras.Recusa("Esta loja já tem uma próxima licença contratada.")
	}
	return u, nil
}

// Propor devolve o preço de hoje do plano, se ele pode ser contratado depois desta licença.
func (u Ultima) Propor(ctx context.Context, tx pgx.Tx, plano string) (p Proposta, err error) {
	var ativo bool
	err = tx.QueryRow(ctx, `SELECT id, nome, preco_centavos, periodo_meses, ativo FROM planos WHERE id::text = $1`, plano).
		Scan(&p.PlanoID, &p.Plano, &p.PrecoCentavos, &p.PeriodoMeses, &ativo)
	if errors.Is(err, pgx.ErrNoRows) {
		return p, regras.Recusa("Escolha um plano.")
	}
	if err == nil && !ativo && !(u.NoAr && p.PlanoID == u.PlanoID) {
		return p, regras.Recusa("Este plano está desativado. Só quem já o tem pode renovar.")
	}
	return p, err
}

// Contratar dá a primeira licença ou renova, sem fatura. O preço é o do plano neste momento.
func (s *Licencas) Contratar(ctx context.Context, ator, loja string, c Contrato) (id string, err error) {
	if c.Inicio != "" {
		if _, err := time.Parse(time.DateOnly, c.Inicio); err != nil {
			return "", regras.Recusa("Informe uma data de início válida.")
		}
	}
	err = pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error {
		u, err := AntesDeContratar(ctx, tx, loja)
		if err != nil {
			return err
		}
		var fatura bool
		if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM faturas WHERE loja_id = $1 AND situacao = 'aberta')`, u.Loja).Scan(&fatura); err != nil {
			return err
		}
		if fatura {
			return regras.Recusa("Esta loja tem uma fatura aberta. Registre o pagamento, que já cria a licença, ou cancele a fatura.")
		}
		p, err := u.Propor(ctx, tx, c.PlanoID)
		if err != nil {
			return err
		}
		id, err = u.Contratar(ctx, tx, ator, p, c.Inicio)
		return err
	})
	return id, database.Traduzir(err, "", "")
}

// Contratar grava a licença pela proposta, mesmo que o plano tenha mudado depois dela.
// A renovação continua a licença atual, inclusive na tolerância: não há dias perdidos nem de graça.
// Sem licença no ar, começa no início informado ou, vazio, hoje.
func (u Ultima) Contratar(ctx context.Context, tx pgx.Tx, ator string, p Proposta, inicio string) (id string, err error) {
	acao := "licenca.contratou"
	if u.NoAr {
		if inicio != "" {
			return "", regras.Recusa("A renovação começa no dia seguinte ao fim da licença atual.")
		}
		acao, inicio = "licenca.renovou", u.seguinte
	} else {
		var valida bool
		if err := tx.QueryRow(ctx, `
			SELECT d::text, d BETWEEN `+database.Hoje+` AND `+database.Hoje+` + 366
			FROM (SELECT COALESCE(NULLIF($1, '')::date, `+database.Hoje+`) AS d) x`, inicio).Scan(&inicio, &valida); err != nil {
			return "", err
		}
		if !valida {
			return "", regras.Recusa("A licença deve começar entre hoje e daqui a um ano.")
		}
	}
	var fim string
	if err := tx.QueryRow(ctx, `
		INSERT INTO licencas (loja_id, plano_id, preco_centavos, periodo_meses, inicio, fim, dias_tolerancia)
		VALUES ($1, $2, $3, $4, $5::date, ($5::date + make_interval(months => $4))::date - 1, (SELECT dias_tolerancia FROM configuracoes))
		RETURNING id, fim::text`, u.Loja, p.PlanoID, p.PrecoCentavos, p.PeriodoMeses, inicio).Scan(&id, &fim); err != nil {
		return "", err
	}
	return id, auditoria.Registrar(ctx, tx, auditoria.Registro{Usuario: ator, Loja: u.Loja, Acao: acao, Alvo: id,
		Para: map[string]any{"plano": p.Plano, "precoCentavos": p.PrecoCentavos, "periodoMeses": p.PeriodoMeses, "inicio": inicio, "fim": fim}})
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
		// A fatura aberta da renovação acompanha, se vencia no fim da licença.
		if _, err := tx.Exec(ctx, `
			UPDATE faturas SET vencimento = CASE WHEN vencimento = renova_fim THEN greatest($2::date, `+database.Hoje+`) ELSE vencimento END, renova_fim = $2::date
			WHERE renova_id = $1 AND situacao = 'aberta'`, id, para.Fim); err != nil {
			return err
		}
		return auditoria.Registrar(ctx, tx, auditoria.Registro{Usuario: ator, Loja: loja, Acao: "licenca.mudou", Alvo: id, De: de, Para: para})
	})
	return database.Traduzir(err, "", "")
}

// Desfazer apaga uma licença contratada por engano, e a fatura que a pagou volta a ficar aberta.
// A auditoria guarda o que ela era.
func (s *Licencas) Desfazer(ctx context.Context, ator, id string) error {
	err := pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error {
		loja, _, err := travar(ctx, tx, id)
		if err != nil {
			return err
		}
		var online bool
		if err := tx.QueryRow(ctx, `SELECT `+pagaOnline+` FROM licencas li WHERE li.id = $1`, id).Scan(&online); err != nil {
			return err
		}
		if online {
			return regras.Recusa("Esta licença foi paga online. Devolva antes o dinheiro, no site da empresa de pagamentos.")
		}
		var fatura string
		err = tx.QueryRow(ctx, `
			UPDATE faturas SET situacao = 'aberta', pago_em = NULL, forma = NULL, observacao = '', licenca_id = NULL
			WHERE licenca_id = $1 RETURNING id`, id).Scan(&fatura)
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return err
		}
		if fatura != "" {
			// A que voltou já não responde por esta fatura, que pode ser cobrada de novo.
			if _, err := tx.Exec(ctx, `UPDATE cobrancas SET quitou = false, pendencia = NULL WHERE fatura_id = $1 AND quitou`, fatura); err != nil {
				return err
			}
			if err := auditoria.Registrar(ctx, tx, auditoria.Registro{Usuario: ator, Loja: loja, Acao: "fatura.reabriu", Alvo: fatura}); err != nil {
				return err
			}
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
	return database.Traduzir(err, "O pagamento desta licença voltaria a ficar em aberto. Cancele antes a outra fatura aberta da loja.", "")
}
