package moderacao

import (
	"context"
	"slices"

	"github.com/jackc/pgx/v5"

	"konkilojaslocais/backend/internal/auditoria"
	"konkilojaslocais/backend/internal/contas"
	"konkilojaslocais/backend/internal/database"
	"konkilojaslocais/backend/internal/descontos"
	"konkilojaslocais/backend/internal/regras"
)

// Acao sobre um caso. O texto vai para a loja em pedir_correcao, retirar e desativar_loja.
type Acao struct {
	Acao  string `json:"acao"`
	Texto string `json:"texto"`
	Para  string `json:"para"` // id de quem recebe, em "passar"
}

// Sem explicação, ninguém entende depois por que foi feito.
var precisamDeTexto = map[string]regras.Recusa{
	pedirCorrecao: "Escreva para a loja o que ela precisa corrigir.",
	retirar:       "Escreva para a loja por que o produto saiu da vitrine.",
	desativarLoja: "Escreva para a loja por que ela saiu do ar.",
	encaminhar:    "Explique por que a administração precisa decidir.",
	reabrir:       "Explique por que o caso foi reaberto.",
	anotar:        "Escreva a anotação.",
}

var (
	jaMudou       = regras.Recusa("Este caso mudou e não aceita mais essa ação. Recarregue a página.")
	outroAberto   = regras.Recusa("Já existe outro caso aberto sobre o mesmo assunto.")
	conhecidas    = []string{assumir, devolver, passar, encaminhar, anotar, pedirCorrecao, semProblema, corrigido, retirar, desativarLoja, reabrir}
	decisoesDe    = map[string]string{semProblema: "sem_problema", corrigido: "corrigido", retirar: "retirado", desativarLoja: "loja_desativada"}
	naoPodePassar = regras.Recusa("Esta pessoa não pode tratar este caso.")
)

// travar segue sempre a mesma ordem: loja, produto e caso. É a mesma de quem publica e de quem exclui um produto.
func travar(ctx context.Context, tx pgx.Tx, id string) (estado, error) {
	e, err := ler(ctx, tx, id, "")
	if err != nil {
		return e, err
	}
	if err := descontos.TravarLoja(ctx, tx, e.loja); err != nil {
		return e, err
	}
	if _, err := tx.Exec(ctx, `SELECT 1 FROM produtos WHERE id::text = $1 FOR UPDATE`, e.produto); err != nil {
		return e, err
	}
	return ler(ctx, tx, id, "FOR UPDATE OF c")
}

// segurar impede que a pessoa saia da moderação enquanto recebe um caso, o que o deixaria sem ninguém.
// Vem antes de travar, como em Remover.
func segurar(ctx context.Context, tx pgx.Tx, quem, para string) error {
	linhas, err := tx.Query(ctx, `SELECT id::text FROM usuarios WHERE id::text IN ($1, $2) AND ativo AND (moderador OR admin_plataforma) ORDER BY id FOR SHARE`, quem, para)
	if err != nil {
		return err
	}
	ids, err := pgx.CollectRows(linhas, pgx.RowTo[string])
	if err == nil && !slices.Contains(ids, quem) {
		return regras.ErrSemPermissao
	}
	return err
}

// Agir faz uma ação, se ela ainda cabe no caso. Duas pessoas não conseguem assumir o mesmo.
func (m *Moderacao) Agir(ctx context.Context, u contas.Usuario, id string, a Acao) error {
	if !slices.Contains(conhecidas, a.Acao) {
		return regras.Recusa("Ação desconhecida.")
	}
	if err := arrumarTexto(&a.Texto); err != nil {
		return err
	}
	if recusa := precisamDeTexto[a.Acao]; recusa != "" && a.Texto == "" {
		return recusa
	}
	err := pgx.BeginFunc(ctx, m.db, func(tx pgx.Tx) error {
		if err := segurar(ctx, tx, u.ID, a.Para); err != nil {
			return err
		}
		e, err := travar(ctx, tx, id)
		if err != nil {
			return err
		}
		if daLoja(u, e.loja) {
			return suaLoja
		}
		if !slices.Contains(e.acoes(u), a.Acao) {
			return jaMudou
		}
		if a.Acao != passar {
			a.Para = ""
		}
		if err := aplicar(ctx, tx, u, &e, a); err != nil {
			return err
		}
		// O fim de um caso que a loja conhece também interessa a ela.
		paraLoja := e.lojaSabe && (a.Acao == pedirCorrecao || decisoesDe[a.Acao] != "")
		return anotarEvento(ctx, tx, e, u.ID, a.Acao, a.Texto, a.Para, paraLoja)
	})
	return database.Traduzir(err, outroAberto, "")
}

func anotarEvento(ctx context.Context, tx pgx.Tx, e estado, quem, tipo, texto, para string, paraLoja bool) error {
	if _, err := tx.Exec(ctx, `
		INSERT INTO caso_eventos (caso_id, usuario_id, tipo, texto, para_id, para_loja) VALUES ($1, $2, $3, $4, NULLIF($5, '')::uuid, $6)`,
		e.id, quem, tipo, texto, para, paraLoja); err != nil {
		return err
	}
	// O texto fica só no caso.
	return auditoria.Registrar(ctx, tx, auditoria.Registro{Usuario: quem, Loja: e.loja, Acao: "moderacao." + tipo, Alvo: e.id})
}

func aplicar(ctx context.Context, tx pgx.Tx, u contas.Usuario, e *estado, a Acao) error {
	mudar := func(sql string, valores ...any) error {
		_, err := tx.Exec(ctx, `UPDATE casos SET `+sql+` WHERE id = $1`, append([]any{e.id}, valores...)...)
		return err
	}
	if decisao := decisoesDe[a.Acao]; decisao != "" {
		return encerrar(ctx, tx, e, a.Acao, decisao, mudar)
	}
	switch a.Acao {
	case assumir:
		// O que espera a loja continua esperando, agora com alguém acompanhando.
		return mudar(`responsavel_id = $2, situacao = CASE WHEN situacao = 'loja' THEN 'loja' ELSE 'analise' END`, u.ID)
	case devolver:
		return mudar(`responsavel_id = NULL, situacao = 'fila', encaminhado = false`)
	case encaminhar:
		return mudar(`responsavel_id = NULL, situacao = 'fila', encaminhado = true`)
	case passar:
		var serve bool
		if err := tx.QueryRow(ctx, `
			SELECT EXISTS (SELECT 1 `+podemReceber+` AND u.id::text = $2)`, e.id, a.Para).Scan(&serve); err != nil {
			return err
		}
		if !serve {
			return naoPodePassar
		}
		return mudar(`responsavel_id = $2`, a.Para)
	case pedirCorrecao, reabrir:
		ate, err := prazo(ctx, tx, diasUteis)
		if err != nil {
			return err
		}
		if a.Acao == reabrir {
			return mudar(`situacao = 'analise', encerrado_em = NULL, responsavel_id = $2, prazo = $3::text::date`, u.ID, ate)
		}
		e.lojaSabe = true
		return mudar(`situacao = 'loja', loja_sabe = true, prazo = $2::text::date`, ate)
	}
	return nil // a anotação só entra no histórico
}

func encerrar(ctx context.Context, tx pgx.Tx, e *estado, acao, decisao string, mudar func(string, ...any) error) error {
	switch acao {
	case retirar:
		if _, err := tx.Exec(ctx, `UPDATE produtos SET retirado = true, publicado_ate = NULL WHERE id::text = $1`, e.produto); err != nil {
			return err
		}
		e.lojaSabe = true
	case desativarLoja:
		if _, err := tx.Exec(ctx, `UPDATE lojas SET ativa = false WHERE id = $1`, e.loja); err != nil {
			return err
		}
		e.lojaSabe = true
	default:
		// Liberado, o produto volta para a loja, que decide se o publica. O lugar dele no plano pode já ter sido usado.
		if _, err := tx.Exec(ctx, `UPDATE produtos SET retirado = false, conferido_em = now() WHERE id::text = $1`, e.produto); err != nil {
			return err
		}
	}
	return mudar(`situacao = 'encerrado', encerrado_em = now(), decisao = $2, loja_sabe = $3`, decisao, e.lojaSabe)
}
