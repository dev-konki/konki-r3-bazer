package moderacao

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"

	"konkilojaslocais/backend/internal/contas"
	"konkilojaslocais/backend/internal/database"
	"konkilojaslocais/backend/internal/regras"
)

// CasoDaLoja é o que a loja vê: nada de quem denunciou, de quem analisou nem das anotações internas.
type CasoDaLoja struct {
	ID        string  `json:"id"`
	Numero    int     `json:"numero"`
	Alvo      string  `json:"alvo"`
	Produto   string  `json:"produto"`
	ProdutoID *string `json:"produtoId"`
	Motivo    string  `json:"motivo"`
	Situacao  string  `json:"situacao"` // "loja": espera a correção; "analise"; "encerrado"
	Prazo     string  `json:"prazo"`
	Decisao   *string `json:"decisao"` // só no encerrado
	// "responder" ao pedido de correção, "contestar" a decisão ou vazio.
	Pode      string     `json:"pode"`
	Conversas []Conversa `json:"conversas"`
}

type Conversa struct {
	Tipo   string    `json:"tipo"`
	Texto  string    `json:"texto"`
	Quando time.Time `json:"quando"`
}

const (
	responder = "responder"
	contestar = "contestar"

	// A decisão pode ser contestada uma vez, enquanto fizer diferença.
	cabeContestar = `c.situacao = 'encerrado' AND NOT c.contestado AND (c.decisao = 'loja_desativada' AND NOT l.ativa OR c.decisao = 'retirado' AND COALESCE(p.retirado, false))`
	podeDaLoja    = `CASE WHEN c.situacao = 'loja' THEN 'responder' WHEN ` + cabeContestar + ` THEN 'contestar' ELSE '' END`
	doLadoDaLoja  = `FROM casos c JOIN lojas l ON l.id = c.loja_id LEFT JOIN produtos p ON p.id = c.produto_id WHERE c.loja_id = $1 AND c.loja_sabe `
)

// Permissao de quem cuida, na loja, de um caso deste alvo.
func Permissao(alvo string) string {
	if alvo == "loja" {
		return contas.EditarLoja
	}
	return contas.PublicarProdutos
}

// DaLoja traz primeiro o que espera resposta. Cada pessoa vê só o que pode resolver.
func (m *Moderacao) DaLoja(ctx context.Context, l contas.Acesso) ([]CasoDaLoja, error) {
	alvos := []string{}
	for _, a := range []string{"loja", "produto"} {
		if l.Pode(Permissao(a)) {
			alvos = append(alvos, a)
		}
	}
	linhas, err := m.db.Query(ctx, `
		SELECT c.id, c.numero, c.alvo, c.produto_nome, c.produto_id, c.motivo, CASE WHEN c.situacao = 'fila' THEN 'analise' ELSE c.situacao END, c.prazo::text,
			CASE WHEN c.situacao = 'encerrado' THEN c.decisao END, `+podeDaLoja+`,
			(SELECT COALESCE(jsonb_agg(jsonb_build_object('tipo', e.tipo, 'texto', e.texto, 'quando', e.criado_em) ORDER BY e.id), '[]')
				FROM caso_eventos e WHERE e.caso_id = c.id AND e.para_loja)
		`+doLadoDaLoja+` AND c.alvo = ANY ($2) ORDER BY c.situacao = 'loja' DESC, c.numero DESC LIMIT 100`, l.ID, alvos)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(linhas, pgx.RowToStructByPos[CasoDaLoja])
}

// Responder leva o caso de volta à moderação: a correção foi feita, ou a loja contesta a decisão.
// O contestado vai para a fila, para que outra pessoa possa analisá-lo.
func (m *Moderacao) Responder(ctx context.Context, u contas.Usuario, l contas.Acesso, id, texto string) error {
	if err := arrumarTexto(&texto); err != nil {
		return err
	}
	err := pgx.BeginFunc(ctx, m.db, func(tx pgx.Tx) error {
		e, err := travar(ctx, tx, id)
		if err != nil {
			return err
		}
		if e.loja != l.ID || !e.lojaSabe {
			return regras.ErrNaoEncontrado
		}
		if !l.Pode(Permissao(e.alvo)) {
			return regras.ErrSemPermissao
		}
		var pode string
		if err := tx.QueryRow(ctx, `SELECT `+podeDaLoja+` `+doLadoDaLoja+` AND c.id = $2`, l.ID, e.id).Scan(&pode); err != nil {
			return err
		}
		if pode == "" {
			return regras.Recusa("Este caso não espera mais uma resposta. Recarregue a página.")
		}
		if texto == "" {
			return regras.Recusa("Conte o que foi feito, ou por que você discorda.")
		}
		ate, err := prazo(ctx, tx, diasUteis)
		if err != nil {
			return err
		}
		mudanca := `situacao = CASE WHEN responsavel_id IS NULL THEN 'fila' ELSE 'analise' END`
		if pode == contestar {
			mudanca = `situacao = 'fila', encerrado_em = NULL, responsavel_id = NULL, contestado = true, encaminhado = decisao = 'loja_desativada'`
		}
		if _, err := tx.Exec(ctx, `UPDATE casos SET `+mudanca+`, prazo = $2::text::date WHERE id = $1`, e.id, ate); err != nil {
			return err
		}
		return anotarEvento(ctx, tx, e, u.ID, pode, texto, "", true)
	})
	return database.Traduzir(err, outroAberto, "")
}

// Pendencia é o que a moderação quer que a loja saiba agora.
type Pendencia struct {
	Tipo    string // "correcao", "retirado", "desativada" ou "liberado"
	Alvo    string
	Produto string
	Texto   string
	Prazo   string
	Chave   string // muda quando a moderação fala de novo
}

// Pendencias somem quando a loja resolve, ou depois de um tempo quando não há o que fazer.
func (m *Moderacao) Pendencias(ctx context.Context, loja string) ([]Pendencia, error) {
	linhas, err := m.db.Query(ctx, `
		SELECT x.tipo, x.alvo, x.produto_nome, e.texto, x.prazo, e.id::text FROM (
			SELECT c.id, c.numero, c.alvo, c.produto_nome, c.prazo::text AS prazo, CASE
				WHEN c.situacao = 'loja' THEN 'correcao'
				WHEN c.situacao <> 'encerrado' THEN NULL
				WHEN c.decisao = 'loja_desativada' AND NOT l.ativa THEN 'desativada'
				WHEN c.decisao = 'retirado' AND p.retirado AND c.encerrado_em > now() - interval '30 days' THEN 'retirado'
				WHEN c.decisao IN ('sem_problema', 'corrigido') AND p.id IS NOT NULL AND p.publicado_ate IS NULL AND c.encerrado_em > now() - interval '15 days'
					AND EXISTS (SELECT 1 FROM caso_eventos r WHERE r.caso_id = c.id AND r.tipo = 'retirar') THEN 'liberado' END AS tipo
			`+doLadoDaLoja+`
		) x, LATERAL (SELECT id, texto FROM caso_eventos e WHERE e.caso_id = x.id AND e.para_loja ORDER BY e.id DESC LIMIT 1) e
		WHERE x.tipo IS NOT NULL ORDER BY x.numero`, loja)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(linhas, pgx.RowToStructByPos[Pendencia])
}
