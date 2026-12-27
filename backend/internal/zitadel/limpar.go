package zitadel

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// O Zitadel guarda tudo como eventos e, ao excluir uma conta, só acrescenta outro: o nome, o e-mail e a senha
// cifrada continuam nos antigos. Ele não tem comando para apagá-los.
//
// Os eventos ficam, e só o conteúdo é trocado: o Zitadel conta os de cada posição para saber até onde leu,
// e tirar um deles poderia fazê-lo pular outro. Conferido na versão 4.23.2.
const (
	// O id da chave de acesso não diz nada da pessoa e evita chaves repetidas se o Zitadel reler os eventos.
	limparContas = `
		UPDATE eventstore.events2 e
		SET payload = CASE WHEN e.payload ? 'webAuthNTokenId' THEN jsonb_build_object('webAuthNTokenId', e.payload->'webAuthNTokenId') ELSE '{}' END
		FROM (
			SELECT instance_id, aggregate_id, max(sequence) AS sequence FROM eventstore.events2
			WHERE aggregate_type = 'user' AND event_type = 'user.removed' GROUP BY 1, 2
		) r
		WHERE e.aggregate_type = 'user' AND e.instance_id = r.instance_id AND e.aggregate_id = r.aggregate_id
			AND e.sequence < r.sequence AND e.payload - 'webAuthNTokenId' <> '{}'`

	// Das sessões saem o IP e o navegador.
	limparSessoes = `
		WITH r AS (
			SELECT instance_id, aggregate_id AS pessoa, max(position) AS position FROM eventstore.events2
			WHERE aggregate_type = 'user' AND event_type = 'user.removed' GROUP BY 1, 2
		), sessoes AS (
			SELECT DISTINCT s.instance_id, s.aggregate_type, s.aggregate_id FROM eventstore.events2 s
			JOIN r ON r.instance_id = s.instance_id AND r.pessoa = s.payload->>'userID' AND s.position < r.position
			WHERE (s.aggregate_type, s.event_type) IN (('session', 'session.user.checked'), ('oidc_session', 'oidc_session.added'))
		)
		UPDATE eventstore.events2 e SET payload = e.payload - ARRAY['user_agent', 'userAgent']
		FROM sessoes s
		WHERE e.instance_id = s.instance_id AND e.aggregate_type = s.aggregate_type AND e.aggregate_id = s.aggregate_id
			AND e.payload ?| ARRAY['user_agent', 'userAgent']`
)

// LimparExcluidos tira do histórico do Zitadel os dados pessoais das contas excluídas e diz quantos eventos mudou.
// Pode rodar com o Zitadel no ar e quantas vezes for preciso. Recebe o banco do Zitadel, e não o nosso.
func LimparExcluidos(ctx context.Context, db *pgxpool.Pool) (n int64, err error) {
	err = pgx.BeginFunc(ctx, db, func(tx pgx.Tx) error {
		for _, sql := range []string{limparContas, limparSessoes} {
			r, err := tx.Exec(ctx, sql)
			if err != nil {
				return err
			}
			n += r.RowsAffected()
		}
		return nil
	})
	return n, err
}
