// Package faturas cobra as licenças. A licença nasce do pagamento, registrado por quem administra ou confirmado por um gateway: ver pagamentos.
// Nenhuma página depende de fatura para abrir: quem decide o acesso é a licença.
package faturas

import (
	"context"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"konkilojaslocais/backend/internal/auditoria"
	"konkilojaslocais/backend/internal/database"
	"konkilojaslocais/backend/internal/licencas"
	"konkilojaslocais/backend/internal/regras"
)

type Situacao string

const (
	Aberta    Situacao = "aberta"
	Atrasada  Situacao = "atrasada" // aberta, com o vencimento passado
	Paga      Situacao = "paga"
	Cancelada Situacao = "cancelada"
)

// Fatura com as datas no formato 2026-12-31.
type Fatura struct {
	ID              string   `json:"id"`
	Numero          int64    `json:"numero"`
	LojaID          string   `json:"lojaId"`
	Loja            string   `json:"loja"`
	Plano           string   `json:"plano"`
	ValorCentavos   int64    `json:"valorCentavos"`
	PeriodoMeses    int      `json:"periodoMeses"`
	EmitidaEm       string   `json:"emitidaEm"`
	Vencimento      string   `json:"vencimento"`
	DiasParaVencer  int      `json:"diasParaVencer"` // negativo depois do vencimento
	Situacao        Situacao `json:"situacao"`
	PagoEm          *string  `json:"pagoEm"`
	Forma           *string  `json:"forma"`
	Gateway         *string  `json:"gateway"`       // por onde foi paga online
	LicencaInicio   *string  `json:"licencaInicio"` // da licença que o pagamento criou
	LicencaFim      *string  `json:"licencaFim"`
	ParaAPlataforma          // vazio para a loja
}

// ParaAPlataforma é o que a loja não vê.
type ParaAPlataforma struct {
	Observacao string `json:"observacao,omitempty"`
	// Desfazer a licença reabre a fatura.
	LicencaID    *string `json:"licencaId,omitempty"`
	PodeDesfazer bool    `json:"podeDesfazer,omitempty"`
}

type Faturas struct{ db *pgxpool.Pool }

func Novas(db *pgxpool.Pool) *Faturas { return &Faturas{db} }

const (
	atrasada = `(f.situacao = 'aberta' AND f.vencimento < ` + database.Hoje + `)`
	consulta = `
		SELECT f.id, f.numero, f.loja_id, l.nome, p.nome, f.valor_centavos, f.periodo_meses, (f.criado_em AT TIME ZONE 'America/Sao_Paulo')::date::text,
			f.vencimento::text, f.vencimento - ` + database.Hoje + `, CASE WHEN ` + atrasada + ` THEN 'atrasada' ELSE f.situacao END,
			f.pago_em::text, f.forma,
			(SELECT c.gateway FROM cobrancas c WHERE c.fatura_id = f.id AND c.quitou AND f.situacao = 'paga' LIMIT 1), li.inicio::text, li.fim::text, f.observacao, li.id, li.id IS NOT NULL AND ` + licencas.PodeDesfazer + `
		FROM faturas f JOIN lojas l ON l.id = f.loja_id JOIN planos p ON p.id = f.plano_id LEFT JOIN licencas li ON li.id = f.licenca_id `
)

func ler(l pgx.CollectableRow) (f Fatura, err error) {
	return f, l.Scan(&f.ID, &f.Numero, &f.LojaID, &f.Loja, &f.Plano, &f.ValorCentavos, &f.PeriodoMeses, &f.EmitidaEm, &f.Vencimento, &f.DiasParaVencer,
		&f.Situacao, &f.PagoEm, &f.Forma, &f.Gateway, &f.LicencaInicio, &f.LicencaFim, &f.Observacao, &f.LicencaID, &f.PodeDesfazer)
}

// DaLoja devolve as faturas como a loja as vê, da mais nova à mais antiga.
func (s *Faturas) DaLoja(ctx context.Context, loja string) ([]Fatura, error) {
	linhas, err := s.db.Query(ctx, consulta+`WHERE f.loja_id = $1 ORDER BY f.numero DESC`, loja)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(linhas, func(l pgx.CollectableRow) (Fatura, error) {
		f, err := ler(l)
		f.ParaAPlataforma = ParaAPlataforma{}
		return f, err
	})
}

// EmAberto devolve a fatura que a loja tem a pagar, ou nil. Só pode haver uma.
func (s *Faturas) EmAberto(ctx context.Context, loja string) (*Fatura, error) {
	linhas, err := s.db.Query(ctx, consulta+`WHERE f.loja_id = $1 AND f.situacao = 'aberta'`, loja)
	if err != nil {
		return nil, err
	}
	lista, err := pgx.CollectRows(linhas, ler)
	if err != nil || len(lista) == 0 {
		return nil, err
	}
	return &lista[0], nil
}

// Filtro da lista. O que ficar vazio não filtra.
type Filtro struct {
	Situacao string // "abertas" inclui as atrasadas
	Loja     string
	Pagina   int
}

type Soma struct {
	Quantas  int   `json:"quantas"`
	Centavos int64 `json:"centavos"`
}

// Resumo de todas as faturas, sem o filtro.
type Resumo struct {
	AVencer   Soma `json:"aVencer"`
	Atrasadas Soma `json:"atrasadas"`
	Recebidas Soma `json:"recebidas"` // pagas neste mês, pela data do pagamento
}

type Pagina struct {
	Total     int      `json:"total"`
	PorPagina int      `json:"porPagina"`
	Itens     []Fatura `json:"itens"`
	Resumo    Resumo   `json:"resumo"`
}

const porPagina = 50

var situacoes = map[string]string{
	"":           `true`,
	"abertas":    `f.situacao = 'aberta'`,
	"atrasadas":  atrasada,
	"pagas":      `f.situacao = 'paga'`,
	"canceladas": `f.situacao = 'cancelada'`,
}

// Listar traz as abertas pela ordem do vencimento, e as outras, da mais nova à mais antiga.
func (s *Faturas) Listar(ctx context.Context, f Filtro) (p Pagina, err error) {
	p.PorPagina = porPagina
	quais, ok := situacoes[f.Situacao]
	var loja pgtype.UUID
	if !ok || f.Loja != "" && loja.Scan(f.Loja) != nil {
		return p, regras.Recusa("Este filtro não existe.")
	}
	quais = `WHERE ` + quais + ` AND ($1::uuid IS NULL OR f.loja_id = $1)`
	if err := s.db.QueryRow(ctx, `SELECT count(*) FROM faturas f `+quais, loja).Scan(&p.Total); err != nil {
		return p, err
	}
	linhas, err := s.db.Query(ctx, consulta+quais+`
		ORDER BY f.situacao <> 'aberta', CASE WHEN f.situacao = 'aberta' THEN f.vencimento END, f.numero DESC LIMIT $2 OFFSET $3`,
		loja, porPagina, (min(max(f.Pagina, 1), 1_000_000)-1)*porPagina)
	if err != nil {
		return p, err
	}
	if p.Itens, err = pgx.CollectRows(linhas, ler); err != nil {
		return p, err
	}
	r := &p.Resumo
	err = s.db.QueryRow(ctx, `
		SELECT count(*) FILTER (WHERE a AND NOT v), COALESCE(sum(valor) FILTER (WHERE a AND NOT v), 0)::bigint,
			count(*) FILTER (WHERE v), COALESCE(sum(valor) FILTER (WHERE v), 0)::bigint,
			count(*) FILTER (WHERE m), COALESCE(sum(valor) FILTER (WHERE m), 0)::bigint
		FROM (SELECT f.valor_centavos AS valor, f.situacao = 'aberta' AS a, `+atrasada+` AS v,
			COALESCE(f.pago_em >= date_trunc('month', `+database.Hoje+`::timestamp)::date, false) AS m FROM faturas f) x`).
		Scan(&r.AVencer.Quantas, &r.AVencer.Centavos, &r.Atrasadas.Quantas, &r.Atrasadas.Centavos, &r.Recebidas.Quantas, &r.Recebidas.Centavos)
	return p, err
}

// aRenovar são as licenças "li" que terminam no prazo da configuração "c" e ainda não têm fatura. O plano "p" é o mesmo, com o preço de hoje.
// Uma fatura cancelada não volta sozinha, a menos que o fim da licença mude.
const aRenovar = `
	FROM licencas li JOIN lojas l ON l.id = li.loja_id AND l.ativa JOIN planos p ON p.id = li.plano_id AND p.preco_centavos > 0 CROSS JOIN configuracoes c
	WHERE li.inicio <= ` + database.Hoje + ` AND li.fim - ` + database.Hoje + ` <= c.dias_fatura AND li.fim + li.dias_tolerancia >= ` + database.Hoje + `
		AND NOT EXISTS (SELECT 1 FROM licencas x WHERE x.loja_id = li.loja_id AND x.inicio > li.inicio)
		AND NOT EXISTS (SELECT 1 FROM faturas f WHERE f.loja_id = li.loja_id
			AND (f.situacao = 'aberta' OR f.renova_id = li.id AND f.renova_fim = li.fim))`

// Gerar emite as faturas das renovações. Roda de tempos em tempos, e pode rodar em mais de uma API ao mesmo tempo.
func (s *Faturas) Gerar(ctx context.Context) (geradas int, err error) {
	linhas, err := s.db.Query(ctx, `SELECT li.loja_id::text`+aRenovar)
	if err != nil {
		return 0, err
	}
	lojas, err := pgx.CollectRows(linhas, pgx.RowTo[string])
	if err != nil {
		return 0, err
	}
	for _, loja := range lojas {
		err := pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error {
			if _, err := tx.Exec(ctx, `SELECT 1 FROM lojas WHERE id = $1 FOR UPDATE`, loja); err != nil {
				return err
			}
			// De novo, para enxergar o que mudou enquanto esperava.
			linhas, err := tx.Query(ctx, `
				INSERT INTO faturas (loja_id, plano_id, valor_centavos, periodo_meses, vencimento, renova_id, renova_fim)
				SELECT li.loja_id, p.id, p.preco_centavos, p.periodo_meses, greatest(li.fim, `+database.Hoje+`), li.id, li.fim`+aRenovar+` AND li.loja_id = $1
				RETURNING id`, loja)
			if err != nil {
				return err
			}
			ids, err := pgx.CollectRows(linhas, pgx.RowTo[string])
			for _, id := range ids {
				geradas++
				if err := emitida(ctx, tx, "", loja, id); err != nil {
					return err
				}
			}
			return err
		})
		if err != nil {
			return geradas, err
		}
	}
	return geradas, nil
}

func emitida(ctx context.Context, tx pgx.Tx, ator, loja, id string) error {
	var plano, vencimento string
	var valor int64
	var meses int
	if err := tx.QueryRow(ctx, `SELECT p.nome, f.valor_centavos, f.periodo_meses, f.vencimento::text FROM faturas f JOIN planos p ON p.id = f.plano_id WHERE f.id = $1`, id).
		Scan(&plano, &valor, &meses, &vencimento); err != nil {
		return err
	}
	return auditoria.Registrar(ctx, tx, auditoria.Registro{Usuario: ator, Loja: loja, Acao: "fatura.emitiu", Alvo: id,
		Para: map[string]any{"plano": plano, "valorCentavos": valor, "periodoMeses": meses, "vencimento": vencimento}})
}

type Pedido struct {
	LojaID     string `json:"lojaId"`
	PlanoID    string `json:"planoId"`
	Vencimento string `json:"vencimento"`
}

const maximoDeDias = 90

// conferirVencimento aceita de hoje até daqui a 90 dias.
func conferirVencimento(ctx context.Context, tx pgx.Tx, data string) error {
	if _, err := time.Parse(time.DateOnly, data); err != nil {
		return regras.Recusa("Informe uma data de vencimento válida.")
	}
	var ok bool
	if err := tx.QueryRow(ctx, `SELECT $1::text::date BETWEEN `+database.Hoje+` AND `+database.Hoje+` + $2::int`, data, maximoDeDias).Scan(&ok); err != nil {
		return err
	}
	if !ok {
		return regras.Recusa("O vencimento deve ficar entre hoje e daqui a 90 dias.")
	}
	return nil
}

// Emitir cobra uma primeira licença, uma volta, ou uma renovação antecipada ou em outro plano.
func (s *Faturas) Emitir(ctx context.Context, ator string, d Pedido) (id string, err error) {
	err = pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error {
		u, err := licencas.AntesDeContratar(ctx, tx, d.LojaID)
		if err != nil {
			return err
		}
		p, err := u.Propor(ctx, tx, d.PlanoID)
		if err != nil {
			return err
		}
		if p.PrecoCentavos == 0 {
			return regras.Recusa("Este plano é gratuito. Contrate a licença direto na página da loja.")
		}
		if err := conferirVencimento(ctx, tx, d.Vencimento); err != nil {
			return err
		}
		var renova, fim *string
		if u.NoAr {
			renova, fim = &u.ID, &u.Fim
		}
		if err := tx.QueryRow(ctx, `
			INSERT INTO faturas (loja_id, plano_id, valor_centavos, periodo_meses, vencimento, renova_id, renova_fim)
			VALUES ($1, $2, $3, $4, $5::text::date, $6, $7::text::date) RETURNING id`,
			u.Loja, p.PlanoID, p.PrecoCentavos, p.PeriodoMeses, d.Vencimento, renova, fim).Scan(&id); err != nil {
			return err
		}
		return emitida(ctx, tx, ator, u.Loja, id)
	})
	return id, database.Traduzir(err, "Esta loja já tem uma fatura aberta. Registre o pagamento ou cancele antes de emitir outra.", "")
}

const naoEstaAberta = regras.Recusa("Esta fatura não está mais aberta.")

// Travar segura a loja e depois a fatura, na mesma ordem de quem mexe nas licenças. Recusa se ela não está aberta.
func Travar(ctx context.Context, tx pgx.Tx, id string) (loja, vencimento string, err error) {
	if err = tx.QueryRow(ctx, `SELECT loja_id FROM faturas WHERE id::text = $1`, id).Scan(&loja); err != nil {
		return loja, "", err
	}
	if _, err = tx.Exec(ctx, `SELECT 1 FROM lojas WHERE id = $1 FOR UPDATE`, loja); err != nil {
		return loja, "", err
	}
	var situacao Situacao
	err = tx.QueryRow(ctx, `SELECT situacao, vencimento::text FROM faturas WHERE id = $1 FOR UPDATE`, id).Scan(&situacao, &vencimento)
	if err == nil && situacao != Aberta {
		err = naoEstaAberta
	}
	return loja, vencimento, err
}

type Mudanca struct {
	Vencimento string `json:"vencimento"`
}

func (s *Faturas) Mudar(ctx context.Context, ator, id string, m Mudanca) error {
	err := pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error {
		loja, de, err := Travar(ctx, tx, id)
		if err != nil || de == m.Vencimento {
			return err
		}
		if err := conferirVencimento(ctx, tx, m.Vencimento); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `UPDATE faturas SET vencimento = $2::text::date WHERE id = $1`, id, m.Vencimento); err != nil {
			return err
		}
		return auditoria.Registrar(ctx, tx, auditoria.Registro{Usuario: ator, Loja: loja, Acao: "fatura.mudou", Alvo: id,
			De: Mudanca{de}, Para: m})
	})
	return database.Traduzir(err, "", "")
}

// Cancelar encerra a cobrança sem pagamento. A licença atual não muda, e a renovação deixa de ser cobrada sozinha.
func (s *Faturas) Cancelar(ctx context.Context, ator, id string) error {
	err := pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error {
		loja, _, err := Travar(ctx, tx, id)
		if err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `UPDATE faturas SET situacao = 'cancelada' WHERE id = $1`, id); err != nil {
			return err
		}
		return auditoria.Registrar(ctx, tx, auditoria.Registro{Usuario: ator, Loja: loja, Acao: "fatura.cancelou", Alvo: id})
	})
	return database.Traduzir(err, "", "")
}

type Pagamento struct {
	Data       string `json:"data"`
	Forma      string `json:"forma"`
	Observacao string `json:"observacao"`
	Gateway    string `json:"-"` // vazio na baixa manual
}

// As mesmas da migração 00030.
var formas = map[string]bool{"pix": true, "boleto": true, "transferencia": true, "cartao": true, "dinheiro": true, "outra": true}

func (p *Pagamento) conferir() error {
	p.Observacao = strings.TrimSpace(p.Observacao)
	if _, err := time.Parse(time.DateOnly, p.Data); err != nil {
		return regras.Recusa("Informe a data do pagamento.")
	}
	if !formas[p.Forma] {
		return regras.Recusa("Escolha a forma de pagamento.")
	}
	if utf8.RuneCountInString(p.Observacao) > 300 {
		return regras.Recusa("A observação pode ter até 300 letras.")
	}
	return nil
}

// Pagar registra um pagamento feito por fora.
func (s *Faturas) Pagar(ctx context.Context, ator, id string, d Pagamento) error {
	err := pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error { return Quitar(ctx, tx, ator, id, d) })
	return database.Traduzir(err, "", "")
}

// Quitar dá a baixa e, na mesma transação, contrata a licença com o valor e o período da fatura.
func Quitar(ctx context.Context, tx pgx.Tx, ator, id string, d Pagamento) error {
	if err := d.conferir(); err != nil {
		return err
	}
	loja, _, err := Travar(ctx, tx, id)
	if err != nil {
		return err
	}
	var ok bool
	if err := tx.QueryRow(ctx, `SELECT $1::text::date BETWEEN `+database.Hoje+` - 365 AND `+database.Hoje, d.Data).Scan(&ok); err != nil {
		return err
	}
	if !ok {
		return regras.Recusa("O pagamento não pode ser de uma data futura nem de mais de um ano atrás.")
	}
	u, err := licencas.AntesDeContratar(ctx, tx, loja)
	if err != nil {
		return err
	}
	var p licencas.Proposta
	if err := tx.QueryRow(ctx, `
		SELECT p.id, p.nome, f.valor_centavos, f.periodo_meses FROM faturas f JOIN planos p ON p.id = f.plano_id WHERE f.id = $1`, id).
		Scan(&p.PlanoID, &p.Plano, &p.PrecoCentavos, &p.PeriodoMeses); err != nil {
		return err
	}
	licenca, err := u.Contratar(ctx, tx, ator, p, "")
	if err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `
		UPDATE faturas SET situacao = 'paga', pago_em = $2::text::date, forma = $3, observacao = $4, licenca_id = $5 WHERE id = $1`,
		id, d.Data, d.Forma, d.Observacao, licenca); err != nil {
		return err
	}
	// Sem a observação: o histórico vai na cópia dos dados que a empresa recebe.
	para := map[string]any{"valorCentavos": p.PrecoCentavos, "pagoEm": d.Data, "forma": d.Forma}
	if d.Gateway != "" {
		para["gateway"] = d.Gateway
	}
	return auditoria.Registrar(ctx, tx, auditoria.Registro{Usuario: ator, Loja: loja, Acao: "fatura.pagou", Alvo: id, Para: para})
}
