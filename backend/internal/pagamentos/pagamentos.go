package pagamentos

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"konkilojaslocais/backend/internal/auditoria"
	"konkilojaslocais/backend/internal/database"
	"konkilojaslocais/backend/internal/faturas"
	"konkilojaslocais/backend/internal/regras"
)

type Pagamentos struct {
	db *pgxpool.Pool
	// Recebe as cobranças novas. Nulo, o pagamento online está desligado.
	atual    Gateway
	gateways map[string]Gateway
	acordar  chan struct{}
}

// Novos recebe o gateway das cobranças novas, ou nil, e os que ainda têm cobranças antigas.
func Novos(db *pgxpool.Pool, atual Gateway, antigos ...Gateway) *Pagamentos {
	p := &Pagamentos{db: db, atual: atual, gateways: map[string]Gateway{}, acordar: make(chan struct{}, 1)}
	if atual != nil {
		antigos = append(antigos, atual)
	}
	for _, g := range antigos {
		p.gateways[g.Nome()] = g
	}
	return p
}

// Estado do pagamento online, para as telas.
type Estado struct {
	Gateway string `json:"gateway"`
	Testes  bool   `json:"testes"`
}

// Estado devolve nil com o pagamento online desligado.
func (p *Pagamentos) Estado() *Estado {
	if p.atual == nil {
		return nil
	}
	return &Estado{p.atual.Nome(), p.atual.Testes()}
}

const (
	naoAbriu = regras.Recusa("Não foi possível abrir o pagamento agora. Tente de novo em alguns minutos.")
	fechada  = regras.Recusa("Esta fatura não está mais aberta.")
)

// Abrir devolve a página em que a loja paga a fatura. A cobrança nasce no primeiro clique e é a mesma nos seguintes.
func (p *Pagamentos) Abrir(ctx context.Context, loja, fatura string) (link string, err error) {
	if p.atual == nil {
		return "", regras.Recusa("O pagamento online não está disponível.")
	}
	var situacao faturas.Situacao
	var numero int64
	x := Pedido{Pagador: Pagador{Referencia: loja}}
	var plano string
	if err := p.db.QueryRow(ctx, `
		SELECT f.id, f.situacao, f.numero, f.valor_centavos, greatest(f.vencimento, `+database.Hoje+`)::text, p.nome, COALESCE(NULLIF(l.razao_social, ''), l.nome), l.cnpj
		FROM faturas f JOIN lojas l ON l.id = f.loja_id JOIN planos p ON p.id = f.plano_id WHERE f.id::text = $1 AND f.loja_id = $2`, fatura, loja).
		Scan(&fatura, &situacao, &numero, &x.ValorCentavos, &x.Vencimento, &plano, &x.Pagador.Nome, &x.Pagador.CNPJ); err != nil {
		return "", database.Traduzir(err, "", "")
	}
	if situacao != faturas.Aberta {
		return "", fechada
	}
	if x.Pagador.CNPJ == "" {
		return "", regras.Recusa("Para pagar online, preencha antes o CNPJ em Dados da loja.")
	}
	var emAnalise bool
	if err := p.db.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM cobrancas WHERE fatura_id = $1 AND situacao = 'paga' AND pendencia IS NOT NULL)`, fatura).Scan(&emAnalise); err != nil {
		return "", err
	}
	if emAnalise {
		return "", regras.Recusa("Já recebemos um pagamento desta fatura, e a plataforma está conferindo. Fale com ela antes de pagar de novo.")
	}
	x.Descricao = fmt.Sprintf("Fatura nº %d, plano %s", numero, plano)

	// Se a loja fechar a página, a conversa com o gateway termina assim mesmo.
	ctx, cancelar := context.WithTimeout(context.WithoutCancel(ctx), 45*time.Second)
	defer cancelar()
	// Uma que foi paga ou apagada no gateway não serve mais.
	if err := p.Conferir(ctx, loja, fatura, time.Minute); err != nil {
		slog.Warn("conferir a cobrança antes de abrir", "fatura", fatura, "error", err)
	}
	// Só com a fatura aberta neste instante.
	if _, err := p.db.Exec(ctx, `
		INSERT INTO cobrancas (fatura_id, gateway, valor_centavos)
		SELECT id, $2, valor_centavos FROM faturas WHERE id = $1 AND situacao = 'aberta' FOR SHARE
		ON CONFLICT (fatura_id) WHERE situacao = 'pendente' DO NOTHING`, fatura, p.atual.Nome()); err != nil {
		return "", err
	}
	var gateway string
	var pronto *string
	err = p.db.QueryRow(ctx, `SELECT id, gateway, link FROM cobrancas WHERE fatura_id = $1 AND situacao = 'pendente'`, fatura).Scan(&x.Referencia, &gateway, &pronto)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", fechada
	}
	if err != nil {
		return "", err
	}
	if pronto != nil {
		return *pronto, nil
	}
	var repetida bool
	err = p.db.QueryRow(ctx, `
		UPDATE cobrancas SET ocupada_ate = now() + interval '1 minute' WHERE id = $1 AND link IS NULL AND (ocupada_ate IS NULL OR ocupada_ate <= now())
		RETURNING old.ocupada_ate IS NOT NULL`, x.Referencia).Scan(&repetida)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", regras.Recusa("O pagamento já está sendo aberto. Tente de novo em alguns segundos.")
	}
	if err != nil {
		return "", err
	}
	c, err := p.criar(ctx, gateway, x, repetida)
	if err != nil {
		slog.Error("abrir pagamento", "gateway", gateway, "fatura", fatura, "error", err)
		_, err = p.db.Exec(ctx, `UPDATE cobrancas SET ocupada_ate = now() WHERE id = $1`, x.Referencia)
		return "", errors.Join(naoAbriu, err)
	}
	var agora Situacao
	if err := p.db.QueryRow(ctx, `UPDATE cobrancas SET id_externo = $2, link = $3, ocupada_ate = NULL, conferida_em = now() WHERE id = $1 RETURNING situacao`,
		x.Referencia, c.ID, c.Link).Scan(&agora); err != nil {
		return "", err
	}
	if c.Situacao != Pendente {
		if err := p.aplicar(ctx, gateway, c); err != nil {
			return "", err
		}
		return "", fechada
	}
	if agora != Pendente {
		return "", regras.Recusa("Esta fatura mudou. Atualize a página e tente de novo.")
	}
	return c.Link, nil
}

// criar procura antes, se uma tentativa ficou sem resposta: repetir às cegas deixaria duas cobranças para pagar.
func (p *Pagamentos) criar(ctx context.Context, gateway string, x Pedido, repetida bool) (Cobranca, error) {
	g := p.gateways[gateway]
	if g == nil {
		return Cobranca{}, fmt.Errorf("o gateway %q não está configurado", gateway)
	}
	if repetida {
		if c, err := g.Procurar(ctx, x.Referencia); !errors.Is(err, ErrNaoExiste) {
			return c, err
		}
	}
	return g.Criar(ctx, x)
}

// Conferir pergunta ao gateway como está a cobrança aberta de uma fatura, se a última conferência passou da idade.
// É o que a tela usa quando a loja volta do pagamento, sem depender do aviso.
func (p *Pagamentos) Conferir(ctx context.Context, loja, fatura string, idade time.Duration) error {
	var existe bool
	if err := p.db.QueryRow(ctx, `SELECT true FROM faturas WHERE id::text = $1 AND loja_id = $2`, fatura, loja).Scan(&existe); err != nil {
		return database.Traduzir(err, "", "")
	}
	_, err := p.conferir(ctx, `c.fatura_id::text = $2`, idade, fatura)
	return err
}

// conferir as pendentes que o filtro escolher. Marca antes de perguntar: dois pedidos juntos não perguntam duas vezes.
func (p *Pagamentos) conferir(ctx context.Context, filtro string, idade time.Duration, args ...any) (int, error) {
	linhas, err := p.db.Query(ctx, `
		UPDATE cobrancas SET conferida_em = now() WHERE id IN (
			SELECT c.id FROM cobrancas c WHERE c.situacao = 'pendente' AND c.id_externo IS NOT NULL
				AND COALESCE(c.conferida_em, c.criado_em) <= now() - make_interval(secs => $1) AND `+filtro+`
			ORDER BY c.conferida_em LIMIT 50 FOR UPDATE SKIP LOCKED)
		RETURNING gateway, id_externo`, append([]any{idade.Seconds()}, args...)...)
	if err != nil {
		return 0, err
	}
	lista, err := pgx.CollectRows(linhas, pgx.RowToStructByPos[externa])
	if err != nil {
		return 0, err
	}
	var erros []error
	for _, x := range lista {
		if _, err := p.atualizar(ctx, x); err != nil {
			erros = append(erros, err)
		}
	}
	return len(lista), errors.Join(erros...)
}

// externa é como o gateway conhece uma cobrança.
type externa struct{ Gateway, ID string }

// atualizar traz do gateway a situação de agora e a aplica.
func (p *Pagamentos) atualizar(ctx context.Context, x externa) (Cobranca, error) {
	g := p.gateways[x.Gateway]
	if g == nil {
		return Cobranca{}, fmt.Errorf("o gateway %q não está configurado", x.Gateway)
	}
	c, err := g.Consultar(ctx, x.ID)
	if errors.Is(err, ErrNaoExiste) {
		c, err = Cobranca{ID: x.ID, Situacao: Cancelada}, nil
	}
	if err != nil {
		return c, err
	}
	return c, p.aplicar(ctx, x.Gateway, c)
}

// depois diz como fica a nossa, dada a do gateway.
func depois(nossa, dele Situacao) Situacao {
	pagou := nossa == Paga || nossa == Contestada || nossa == Devolvida
	switch {
	case dele != Pendente && dele != Cancelada:
		return dele
	case pagou:
		return Devolvida // o pagamento foi desfeito lá
	case dele == Cancelada:
		return Cancelada
	case nossa == Cancelada:
		return aCancelar // foi restaurada lá, mas aqui não vale mais
	}
	return nossa
}

// aplicar grava o que o gateway diz. Com a cobrança paga, dá a baixa na fatura e cria a licença. Repetir não muda nada.
func (p *Pagamentos) aplicar(ctx context.Context, gateway string, c Cobranca) error {
	return pgx.BeginFunc(ctx, p.db, func(tx pgx.Tx) error {
		var id string
		var fatura *string
		err := tx.QueryRow(ctx, `SELECT id, fatura_id FROM cobrancas WHERE gateway = $1 AND (id_externo = $2 OR id_externo IS NULL AND id::text = $3)`,
			gateway, c.ID, c.Referencia).Scan(&id, &fatura)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil // não é nossa: a conta no gateway pode ter outras
		}
		if err != nil {
			return err
		}
		// A fatura antes da cobrança, na mesma ordem de quem muda a fatura.
		var loja string
		aberta := false
		if fatura != nil {
			loja, _, err = faturas.Travar(ctx, tx, *fatura)
			var recusa regras.Recusa
			if err != nil && !errors.As(err, &recusa) && !errors.Is(err, pgx.ErrNoRows) {
				return err
			}
			aberta = err == nil
		}
		var nossa Situacao
		var valor int64
		var quitou bool
		if err := tx.QueryRow(ctx, `SELECT situacao, valor_centavos, quitou FROM cobrancas WHERE id = $1 FOR UPDATE`, id).Scan(&nossa, &valor, &quitou); err != nil {
			return err
		}
		nova := depois(nossa, c.Situacao)
		if _, err := tx.Exec(ctx, `UPDATE cobrancas SET situacao = $2, id_externo = $3, conferida_em = now(), pago_centavos = COALESCE(NULLIF($4::bigint, 0), pago_centavos),
			pago_em = CASE WHEN $2 = 'paga' THEN COALESCE(NULLIF($5, '')::date, pago_em, `+database.Hoje+`) ELSE pago_em END WHERE id = $1`,
			id, nova, c.ID, c.PagoCentavos, c.PagoEm); err != nil {
			return err
		}
		if nova == nossa || nova == Cancelada || nova == aCancelar {
			return nil
		}
		var pendencia string
		switch {
		case nova != Paga:
			if quitou {
				pendencia = string(nova)
			}
		case aberta && c.PagoCentavos < valor:
			pendencia = "valor_menor"
		case aberta:
			if err := p.quitar(ctx, tx, gateway, id, *fatura, c); err == nil {
				quitou = true
				break
			} else if recusa := regras.Recusa(""); !errors.As(err, &recusa) {
				return err
			}
			pendencia = "sem_licenca"
		case !quitou: // a contestação de uma que já tinha quitado pode só ter acabado bem
			pendencia = "sem_licenca"
		}
		if _, err := tx.Exec(ctx, `UPDATE cobrancas SET quitou = $2, pendencia = NULLIF($3, '') WHERE id = $1`, id, quitou, pendencia); err != nil {
			return err
		}
		if pendencia == "" || loja == "" {
			return nil
		}
		return auditoria.Registrar(ctx, tx, auditoria.Registro{Loja: loja, Acao: "fatura.pendencia", Alvo: *fatura,
			Para: map[string]any{"motivo": pendencia, "gateway": gateway}})
	})
}

// quitar tenta num ponto de retorno: se a licença for recusada, o pagamento continua anotado e vira pendência.
func (p *Pagamentos) quitar(ctx context.Context, tx pgx.Tx, gateway, id, fatura string, c Cobranca) error {
	return pgx.BeginFunc(ctx, tx, func(tx pgx.Tx) error {
		var quando string
		// Um dia fora do aceito não pode segurar a licença de quem pagou.
		if err := tx.QueryRow(ctx, `SELECT least(greatest(pago_em, `+database.Hoje+` - 365), `+database.Hoje+`)::text FROM cobrancas WHERE id = $1`, id).Scan(&quando); err != nil {
			return err
		}
		return faturas.Quitar(ctx, tx, "", fatura, faturas.Pagamento{Data: quando, Forma: c.Forma, Gateway: gateway})
	})
}

// Receber guarda um aviso do gateway, e Cuidar o aplica logo depois. Responde rápido, como eles pedem, e não perde nada se algo falhar.
func (p *Pagamentos) Receber(ctx context.Context, gateway string, cabecalho http.Header, corpo []byte) error {
	g := p.gateways[gateway]
	if g == nil {
		return regras.ErrNaoEncontrado
	}
	a, err := g.LerAviso(cabecalho, corpo)
	if err != nil || a == nil {
		return err
	}
	if _, err := p.db.Exec(ctx, `INSERT INTO avisos_pagamento (gateway, id, cobranca, paga) VALUES ($1, $2, $3, $4) ON CONFLICT DO NOTHING`,
		gateway, a.ID, a.Cobranca, a.Paga); err != nil {
		return err
	}
	select {
	case p.acordar <- struct{}{}:
	default: // já vai acordar
	}
	return nil
}

// Cuidar fica de olho nos pagamentos até o fim do contexto: a cada minuto e quando chega um aviso.
func (p *Pagamentos) Cuidar(ctx context.Context) {
	if len(p.gateways) == 0 {
		return
	}
	for {
		if err := p.Tratar(ctx); err != nil && ctx.Err() == nil {
			slog.Error("tratar pagamentos", "error", err)
		}
		select {
		case <-ctx.Done():
			return
		case <-p.acordar:
		case <-time.After(time.Minute):
		}
	}
}

// Tratar aplica os avisos, cancela no gateway o que já não vale e confere o que está aberto há mais de 12 horas, caso um aviso tenha se perdido.
// Pode rodar em mais de uma API ao mesmo tempo.
func (p *Pagamentos) Tratar(ctx context.Context) error {
	_, conferindo := p.conferir(ctx, `true`, 12*time.Hour)
	return errors.Join(p.aplicarAvisos(ctx), p.cancelar(ctx), conferindo)
}

// maximoDeTentativas dá cerca de um dia. Depois, resta a conferência.
const maximoDeTentativas = 12

func (p *Pagamentos) aplicarAvisos(ctx context.Context) error {
	// A próxima tentativa já fica marcada, cada vez mais longe. O que der certo não volta.
	linhas, err := p.db.Query(ctx, `
		UPDATE avisos_pagamento SET tentativas = tentativas + 1, tentar_em = now() + make_interval(mins => least(1 << tentativas, 360))
		WHERE (gateway, id) IN (SELECT gateway, id FROM avisos_pagamento WHERE processado_em IS NULL AND tentar_em <= now() AND tentativas < $1
			ORDER BY recebido_em LIMIT 50 FOR UPDATE SKIP LOCKED)
		RETURNING gateway, id, cobranca, paga`, maximoDeTentativas)
	if err != nil {
		return err
	}
	type aviso struct {
		Gateway, ID, Cobranca string
		Paga                  bool
	}
	lista, err := pgx.CollectRows(linhas, pgx.RowToStructByPos[aviso])
	if err != nil {
		return err
	}
	var erros []error
	for _, a := range lista {
		c, err := p.atualizar(ctx, externa{a.Gateway, a.Cobranca})
		if err == nil && a.Paga && c.Situacao == Pendente {
			err = fmt.Errorf("o aviso %s diz que a cobrança %s foi paga, mas a consulta ainda não", a.ID, a.Cobranca)
		}
		if err == nil {
			_, err = p.db.Exec(ctx, `UPDATE avisos_pagamento SET processado_em = now() WHERE gateway = $1 AND id = $2`, a.Gateway, a.ID)
		}
		if err != nil {
			erros = append(erros, err)
		}
	}
	return errors.Join(erros...)
}

// cancelar tira do gateway as cobranças que não valem mais. O que falhar volta em 5 minutos.
func (p *Pagamentos) cancelar(ctx context.Context) error {
	linhas, err := p.db.Query(ctx, `
		UPDATE cobrancas SET ocupada_ate = now() + interval '5 minutes' WHERE id IN (
			SELECT id FROM cobrancas WHERE situacao = 'cancelar' AND (ocupada_ate IS NULL OR ocupada_ate <= now())
				-- Sem id, a criação ainda pode estar em andamento.
				AND (id_externo IS NOT NULL OR atualizado_em <= now() - interval '1 minute')
			LIMIT 50 FOR UPDATE SKIP LOCKED)
		RETURNING id, gateway, COALESCE(id_externo, '')`)
	if err != nil {
		return err
	}
	type solta struct{ ID, Gateway, Externo string }
	lista, err := pgx.CollectRows(linhas, pgx.RowToStructByPos[solta])
	if err != nil {
		return err
	}
	var erros []error
	for _, x := range lista {
		if err := p.cancelarUma(ctx, x.ID, x.Gateway, x.Externo); err != nil {
			erros = append(erros, err)
		}
	}
	return errors.Join(erros...)
}

func (p *Pagamentos) cancelarUma(ctx context.Context, id, gateway, externo string) error {
	g := p.gateways[gateway]
	if g == nil {
		return fmt.Errorf("o gateway %q não está configurado", gateway)
	}
	if externo == "" {
		c, err := g.Procurar(ctx, id)
		if errors.Is(err, ErrNaoExiste) {
			_, err = p.db.Exec(ctx, `UPDATE cobrancas SET situacao = 'cancelada' WHERE id = $1 AND situacao = 'cancelar'`, id)
			return err
		}
		if err != nil {
			return err
		}
		externo = c.ID
	}
	// Quem pagou no último instante não perde o pagamento.
	c, err := p.atualizar(ctx, externa{gateway, externo})
	if err != nil || c.Situacao != Pendente {
		return err
	}
	if err := g.Cancelar(ctx, externo); err != nil && !errors.Is(err, ErrNaoExiste) {
		return err
	}
	return p.aplicar(ctx, gateway, Cobranca{ID: externo, Referencia: id, Situacao: Cancelada})
}

// ApagarAntigos tira os avisos já tratados há mais de 90 dias, e as cobranças canceladas de empresas que foram excluídas.
func (p *Pagamentos) ApagarAntigos(ctx context.Context) (int64, error) {
	x, err := p.db.Exec(ctx, `DELETE FROM avisos_pagamento WHERE recebido_em < now() - interval '90 days'`)
	if err != nil {
		return 0, err
	}
	y, err := p.db.Exec(ctx, `DELETE FROM cobrancas WHERE fatura_id IS NULL AND situacao = 'cancelada'`)
	return x.RowsAffected() + y.RowsAffected(), err
}

// Pendencia é um pagamento que precisa de uma decisão da plataforma. O sistema não mexe sozinho em dinheiro nem tira licença.
type Pendencia struct {
	ID        string  `json:"id"`
	Motivo    string  `json:"motivo"`
	Gateway   string  `json:"gateway"`
	IDExterno string  `json:"idExterno"`
	Centavos  int64   `json:"centavos"`
	PagoEm    *string `json:"pagoEm"`
	// Nulos se a empresa foi excluída.
	Numero *int64  `json:"numero"`
	LojaID *string `json:"lojaId"`
	Loja   *string `json:"loja"`
}

func (p *Pagamentos) Pendencias(ctx context.Context) ([]Pendencia, error) {
	linhas, err := p.db.Query(ctx, `
		SELECT c.id, c.pendencia, c.gateway, COALESCE(c.id_externo, ''), COALESCE(c.pago_centavos, c.valor_centavos), c.pago_em::text, f.numero, l.id, l.nome
		FROM cobrancas c LEFT JOIN faturas f ON f.id = c.fatura_id LEFT JOIN lojas l ON l.id = f.loja_id WHERE c.pendencia IS NOT NULL ORDER BY c.criado_em`)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(linhas, pgx.RowToStructByPos[Pendencia])
}

// Resolver tira da lista uma pendência já decidida.
func (p *Pagamentos) Resolver(ctx context.Context, ator, id string) error {
	err := pgx.BeginFunc(ctx, p.db, func(tx pgx.Tx) error {
		var motivo string
		var fatura, loja *string
		if err := tx.QueryRow(ctx, `
			UPDATE cobrancas c SET pendencia = NULL WHERE id::text = $1 AND pendencia IS NOT NULL
			RETURNING old.pendencia, fatura_id, (SELECT loja_id FROM faturas f WHERE f.id = c.fatura_id)`, id).Scan(&motivo, &fatura, &loja); err != nil {
			return err
		}
		r := auditoria.Registro{Usuario: ator, Acao: "fatura.resolveu", De: map[string]any{"motivo": motivo}}
		if fatura != nil && loja != nil {
			r.Alvo, r.Loja = *fatura, *loja
		}
		return auditoria.Registrar(ctx, tx, r)
	})
	return database.Traduzir(err, "", "")
}
