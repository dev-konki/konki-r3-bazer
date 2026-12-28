// Package contas cuida de quem acessa cada loja e do que pode fazer nela.
package contas

import (
	"context"
	"errors"
	"slices"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"konkilojaslocais/backend/internal/regras"
	"konkilojaslocais/backend/internal/termos"
)

const (
	EditarLoja         = "loja.editar"
	GerenciarEquipe    = "equipe.gerenciar"
	EditarProdutos     = "produtos.editar"
	PublicarProdutos   = "produtos.publicar"
	GerenciarDescontos = "descontos.gerenciar"
	VerRelatorios      = "relatorios.ver"
)

// Permissoes possíveis. Também estão na restrição de loja_usuarios.
var Permissoes = []string{
	EditarProdutos, PublicarProdutos, EditarLoja,
	GerenciarDescontos, GerenciarEquipe, VerRelatorios,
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
	ID              string `json:"id"`
	Nome            string `json:"nome"`
	Email           string `json:"email"`
	AdminPlataforma bool   `json:"adminPlataforma"`
	Moderador       bool   `json:"moderador"` // trata denúncias, mas não administra
	// Da versão atual. Quem administra a plataforma não precisa aceitar.
	AceitouTermos bool     `json:"aceitouTermos"`
	Lojas         []Acesso `json:"lojas"`
}

// Loja devolve o acesso da pessoa à loja. Sem acesso, é como se a loja não existisse.
func (u Usuario) Loja(id string) (Acesso, error) {
	for _, l := range u.Lojas {
		if l.ID == id {
			return l, nil
		}
	}
	return Acesso{}, regras.ErrNaoEncontrado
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
		SELECT u.id, u.nome, u.email, u.admin_plataforma, u.moderador,
			u.admin_plataforma OR EXISTS (SELECT 1 FROM aceites_dos_termos WHERE usuario_id = u.id AND versao = $3::date)
		FROM identidades i JOIN usuarios u ON u.id = i.usuario_id
		WHERE i.emissor = $1 AND i.sujeito = $2 AND u.ativo`, i.Emissor, i.Sujeito, termos.Versao).
		Scan(&u.ID, &u.Nome, &u.Email, &u.AdminPlataforma, &u.Moderador, &u.AceitouTermos)
	if errors.Is(err, pgx.ErrNoRows) {
		return u, regras.ErrNaoEncontrado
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

// Modera diz se a pessoa pode tratar denúncias.
func (u Usuario) Modera() bool { return u.Moderador || u.AdminPlataforma }

// Vincular liga a pessoa à conta dela no provedor. Se a conta de lá foi recriada, vale a nova.
// Uma conta que já é de outra pessoa é recusada pelo banco.
func (c *Contas) Vincular(ctx context.Context, usuario string, i Identidade) error {
	_, err := c.db.Exec(ctx, `
		INSERT INTO identidades (emissor, sujeito, usuario_id) VALUES ($1, $2, $3)
		ON CONFLICT (usuario_id, emissor) DO UPDATE SET sujeito = excluded.sujeito`, i.Emissor, i.Sujeito, usuario)
	return err
}

// AceitarTermos guarda o aceite da versão que a pessoa leu. Aceitar de novo mantém a primeira data.
func (c *Contas) AceitarTermos(ctx context.Context, id, versao string) error {
	if err := termos.Conferir(versao); err != nil {
		return err
	}
	_, err := c.db.Exec(ctx, `INSERT INTO aceites_dos_termos (usuario_id, versao) VALUES ($1, $2::date) ON CONFLICT DO NOTHING`, id, versao)
	return err
}

// RegistrarAcesso marca o convite como aceito na primeira vez que a pessoa entra.
func (c *Contas) RegistrarAcesso(ctx context.Context, id string) error {
	_, err := c.db.Exec(ctx, `
		UPDATE usuarios SET primeiro_acesso_em = now() WHERE id = $1 AND primeiro_acesso_em IS NULL`, id)
	return err
}
