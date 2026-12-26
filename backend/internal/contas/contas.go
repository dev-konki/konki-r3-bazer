// Package contas cuida de quem acessa cada loja e do que pode fazer nela.
package contas

import (
	"context"
	"encoding/json"
	"errors"
	"slices"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrNaoEncontrado = errors.New("não encontrado")
	ErrSemPermissao  = errors.New("sem permissão")
)

// Recusa é uma regra de negócio não atendida. O texto pode ir para a tela.
type Recusa string

func (r Recusa) Error() string { return string(r) }

const GerenciarEquipe = "equipe.gerenciar"

// Permissoes possíveis. Também estão na restrição de loja_usuarios.
var Permissoes = []string{
	"produtos.editar", "produtos.publicar", "loja.editar",
	"descontos.gerenciar", GerenciarEquipe, "relatorios.ver",
}

type Acesso struct {
	ID         string   `json:"id"`
	Slug       string   `json:"slug"`
	Nome       string   `json:"nome"`
	Dono       bool     `json:"dono"`
	Cargo      string   `json:"cargo"`
	Permissoes []string `json:"permissoes"`
}

func (a Acesso) Pode(permissao string) bool {
	return a.Dono || slices.Contains(a.Permissoes, permissao)
}

type Usuario struct {
	ID              string   `json:"id"`
	Nome            string   `json:"nome"`
	Email           string   `json:"email"`
	AdminPlataforma bool     `json:"adminPlataforma"`
	Lojas           []Acesso `json:"lojas"`
}

// Loja devolve o acesso da pessoa à loja. Sem acesso, é como se a loja não existisse.
func (u Usuario) Loja(id string) (Acesso, error) {
	for _, l := range u.Lojas {
		if l.ID == id {
			return l, nil
		}
	}
	return Acesso{}, ErrNaoEncontrado
}

// Identidade é a conta da pessoa em um provedor de login, como o OpenID Connect a define.
type Identidade struct {
	Emissor string // "iss"
	Sujeito string // "sub"
}

type Contas struct{ db *pgxpool.Pool }

func Novas(db *pgxpool.Pool) *Contas { return &Contas{db} }

// Usuario carrega a pessoa autenticada e as lojas que ela acessa agora.
// É lido a cada requisição, para que um bloqueio valha na hora.
func (c *Contas) Usuario(ctx context.Context, i Identidade) (Usuario, error) {
	var u Usuario
	err := c.db.QueryRow(ctx, `
		SELECT u.id, u.nome, u.email, u.admin_plataforma
		FROM identidades i JOIN usuarios u ON u.id = i.usuario_id
		WHERE i.emissor = $1 AND i.sujeito = $2 AND u.ativo`, i.Emissor, i.Sujeito).
		Scan(&u.ID, &u.Nome, &u.Email, &u.AdminPlataforma)
	if errors.Is(err, pgx.ErrNoRows) {
		return u, ErrNaoEncontrado
	}
	if err != nil {
		return u, err
	}
	linhas, err := c.db.Query(ctx, `
		SELECT l.id, l.slug, l.nome, e.owner_id = $1, COALESCE(lu.cargo, 'Dono'), COALESCE(lu.permissoes, '{}')
		FROM lojas l
		JOIN empresas e ON e.id = l.empresa_id
		LEFT JOIN loja_usuarios lu ON lu.loja_id = l.id AND lu.usuario_id = $1 AND NOT lu.bloqueado
		WHERE e.owner_id = $1 OR lu.usuario_id IS NOT NULL
		ORDER BY l.nome`, u.ID)
	if err != nil {
		return u, err
	}
	u.Lojas, err = pgx.CollectRows(linhas, pgx.RowToStructByPos[Acesso])
	return u, err
}

// Vincular liga a pessoa à conta dela no provedor. Se a conta de lá foi recriada, vale a nova.
// Uma conta que já é de outra pessoa é recusada pelo banco.
func (c *Contas) Vincular(ctx context.Context, usuario string, i Identidade) error {
	_, err := c.db.Exec(ctx, `
		INSERT INTO identidades (emissor, sujeito, usuario_id) VALUES ($1, $2, $3)
		ON CONFLICT (usuario_id, emissor) DO UPDATE SET sujeito = excluded.sujeito`, i.Emissor, i.Sujeito, usuario)
	return err
}

// RegistrarAcesso marca o convite como aceito na primeira vez que a pessoa entra.
func (c *Contas) RegistrarAcesso(ctx context.Context, id string) error {
	_, err := c.db.Exec(ctx, `
		UPDATE usuarios SET primeiro_acesso_em = now() WHERE id = $1 AND primeiro_acesso_em IS NULL`, id)
	return err
}

type registro struct {
	usuario, loja, acao, alvo string
	de, para                  any
}

// auditar grava na transação da própria alteração: ou ficam as duas, ou nenhuma.
func auditar(ctx context.Context, tx pgx.Tx, r registro) error {
	dados := map[string]any{}
	if r.de != nil {
		dados["de"] = r.de
	}
	if r.para != nil {
		dados["para"] = r.para
	}
	texto, err := json.Marshal(dados)
	if err != nil {
		return err
	}
	_, err = tx.Exec(ctx, `
		INSERT INTO auditoria (usuario_id, loja_id, acao, alvo_id, dados)
		VALUES (NULLIF($1, '')::uuid, NULLIF($2, '')::uuid, $3, NULLIF($4, '')::uuid, $5)`,
		r.usuario, r.loja, r.acao, r.alvo, string(texto))
	return err
}
