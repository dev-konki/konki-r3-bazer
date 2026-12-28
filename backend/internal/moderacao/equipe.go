package moderacao

import (
	"context"

	"github.com/jackc/pgx/v5"

	"konkilojaslocais/backend/internal/auditoria"
	"konkilojaslocais/backend/internal/contas"
	"konkilojaslocais/backend/internal/database"
	"konkilojaslocais/backend/internal/regras"
)

// Moderador com o que está fazendo. Quem administra a plataforma também aparece, pois também modera.
type Moderador struct {
	contas.Pessoa
	Admin      bool `json:"admin"`
	Abertos    int  `json:"abertos"`
	Atrasados  int  `json:"atrasados"`
	Encerrados int  `json:"encerrados"` // decisões nos últimos 30 dias
}

func (m *Moderacao) Equipe(ctx context.Context) ([]Moderador, error) {
	linhas, err := m.db.Query(ctx, `
		SELECT u.id, u.nome, u.email, u.primeiro_acesso_em IS NULL, u.admin_plataforma,
			count(c.id), count(c.id) FILTER (WHERE `+atrasado+`),
			(SELECT count(*) FROM caso_eventos e WHERE e.usuario_id = u.id AND e.tipo IN ('sem_problema', 'corrigido', 'retirar', 'desativar_loja') AND e.criado_em > now() - interval '30 days')
		FROM usuarios u LEFT JOIN casos c ON c.responsavel_id = u.id AND c.situacao <> 'encerrado'
		WHERE u.ativo AND (u.moderador OR u.admin_plataforma) GROUP BY u.id ORDER BY u.admin_plataforma, lower(u.nome), u.id`)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(linhas, func(r pgx.CollectableRow) (x Moderador, err error) {
		return x, r.Scan(&x.ID, &x.Nome, &x.Email, &x.ConvitePendente, &x.Admin, &x.Abertos, &x.Atrasados, &x.Encerrados)
	})
}

// Colega é quem pode receber um caso.
type Colega struct {
	ID    string `json:"id"`
	Nome  string `json:"nome"`
	Admin bool   `json:"admin"`
}

// Quem pode receber o caso $1: modera, já entrou, não é quem está com ele nem trabalha na loja. Se foi encaminhado, só quem administra.
const podemReceber = `
	FROM usuarios u JOIN casos c ON c.id::text = $1::text
	WHERE u.ativo AND (u.admin_plataforma OR u.moderador AND NOT c.encaminhado) AND u.primeiro_acesso_em IS NOT NULL AND u.id IS DISTINCT FROM c.responsavel_id
		AND NOT EXISTS (SELECT 1 FROM lojas l JOIN empresas em ON em.id = l.empresa_id WHERE l.id = c.loja_id AND em.owner_id = u.id)
		AND NOT EXISTS (SELECT 1 FROM loja_usuarios lu WHERE lu.loja_id = c.loja_id AND lu.usuario_id = u.id AND NOT lu.bloqueado)`

func (m *Moderacao) Colegas(ctx context.Context, caso string) ([]Colega, error) {
	linhas, err := m.db.Query(ctx, `SELECT u.id, u.nome, u.admin_plataforma `+podemReceber+` ORDER BY lower(u.nome), u.id`, caso)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(linhas, pgx.RowToStructByPos[Colega])
}

// Adicionar dá acesso à moderação. Quem já tem conta entra sem precisar de convite.
func (m *Moderacao) Adicionar(ctx context.Context, ator, nome, email string) (p contas.Pessoa, err error) {
	if err := contas.ConferirPessoa(&nome, &email); err != nil {
		return p, err
	}
	err = pgx.BeginFunc(ctx, m.db, func(tx pgx.Tx) error {
		if p, err = contas.AcharOuCriar(ctx, tx, nome, email); err != nil {
			return err
		}
		var admin, moderador bool
		if err := tx.QueryRow(ctx, `SELECT admin_plataforma, moderador FROM usuarios WHERE id = $1 FOR UPDATE`, p.ID).Scan(&admin, &moderador); err != nil {
			return err
		}
		if admin {
			return regras.Recusa("Esta pessoa administra a plataforma e já pode moderar.")
		}
		if moderador {
			return regras.Recusa("Esta pessoa já está na moderação.")
		}
		if _, err := tx.Exec(ctx, `UPDATE usuarios SET moderador = true WHERE id = $1`, p.ID); err != nil {
			return err
		}
		return auditoria.Registrar(ctx, tx, auditoria.Registro{Usuario: ator, Acao: "moderador.adicionou", Alvo: p.ID})
	})
	return p, err
}

func moderador(ctx context.Context, tx pgx.Tx, id string) (p contas.Pessoa, err error) {
	err = tx.QueryRow(ctx, `SELECT id, nome, email, primeiro_acesso_em IS NULL FROM usuarios WHERE id::text = $1 AND moderador FOR UPDATE`, id).
		Scan(&p.ID, &p.Nome, &p.Email, &p.ConvitePendente)
	return p, err
}

// Remover vale na hora. Os casos da pessoa voltam para a fila, e a conta dela continua.
func (m *Moderacao) Remover(ctx context.Context, ator, id string) error {
	err := pgx.BeginFunc(ctx, m.db, func(tx pgx.Tx) error {
		p, err := moderador(ctx, tx, id)
		if err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `UPDATE usuarios SET moderador = false WHERE id = $1`, p.ID); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `
			WITH soltos AS (
				UPDATE casos SET responsavel_id = NULL, situacao = CASE WHEN situacao = 'loja' THEN 'loja' ELSE 'fila' END
				WHERE responsavel_id = $1 AND situacao <> 'encerrado' RETURNING id
			) INSERT INTO caso_eventos (caso_id, usuario_id, tipo) SELECT id, $1, 'saiu' FROM soltos`, p.ID); err != nil {
			return err
		}
		return auditoria.Registrar(ctx, tx, auditoria.Registro{Usuario: ator, Acao: "moderador.removeu", Alvo: p.ID})
	})
	return database.Traduzir(err, "", "")
}

// ReenviarConvite confere se ainda cabe um convite e o registra.
func (m *Moderacao) ReenviarConvite(ctx context.Context, ator, id string) (p contas.Pessoa, err error) {
	err = pgx.BeginFunc(ctx, m.db, func(tx pgx.Tx) error {
		if p, err = moderador(ctx, tx, id); err != nil {
			return err
		}
		if !p.ConvitePendente {
			return regras.Recusa("Esta pessoa já aceitou o convite.")
		}
		return auditoria.Registrar(ctx, tx, auditoria.Registro{Usuario: ator, Acao: "moderador.reenviou_convite", Alvo: p.ID})
	})
	return p, database.Traduzir(err, "", "")
}
