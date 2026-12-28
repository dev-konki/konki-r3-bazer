// Package clientes cuida das contas de quem usa o site como cliente. Elas não dão acesso a loja nenhuma.
package clientes

import (
	"cmp"
	"context"
	"errors"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"konkilojaslocais/backend/internal/auditoria"
	"konkilojaslocais/backend/internal/contas"
	"konkilojaslocais/backend/internal/database"
	"konkilojaslocais/backend/internal/regras"
	"konkilojaslocais/backend/internal/termos"
)

var ErrBloqueado = errors.New("cliente bloqueado")

type Cliente struct {
	ID    string `json:"-"`
	Nome  string `json:"nome"`
	Email string `json:"email"`
	// Da versão atual.
	AceitouTermos bool `json:"aceitouTermos"`

	bloqueado bool
}

// Perfil é o que o provedor de login sabe da pessoa.
type Perfil struct {
	Nome, Email string
	Confirmado  bool   // o e-mail é mesmo dela
	Organizacao string // separa clientes de lojistas
}

type Provedor interface {
	// Perfil é pedido com o token da própria pessoa.
	Perfil(ctx context.Context, token string) (Perfil, error)
	// Excluir não falha se a conta já não existe.
	Excluir(ctx context.Context, sujeito string) error
}

type Clientes struct {
	db          *pgxpool.Pool
	provedor    Provedor
	organizacao string
}

func Novos(db *pgxpool.Pool, p Provedor, organizacao string) *Clientes {
	return &Clientes{db, p, organizacao}
}

const porIdentidade = `
	SELECT c.id, c.nome, c.email, c.bloqueado,
		EXISTS (SELECT 1 FROM aceites_dos_termos WHERE cliente_id = c.id AND versao = $3::date) FROM clientes c
	JOIN identidades_clientes i ON i.cliente_id = c.id WHERE i.emissor = $1 AND i.sujeito = $2`

type leitor interface {
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

func buscar(ctx context.Context, db leitor, i contas.Identidade) (c Cliente, err error) {
	err = db.QueryRow(ctx, porIdentidade, i.Emissor, i.Sujeito, termos.Versao).Scan(&c.ID, &c.Nome, &c.Email, &c.bloqueado, &c.AceitouTermos)
	if err != nil {
		return c, database.Traduzir(err, "", "")
	}
	if c.bloqueado {
		return c, ErrBloqueado
	}
	return c, nil
}

// Cliente é lido a cada pedido, para que um bloqueio valha na hora.
func (s *Clientes) Cliente(ctx context.Context, i contas.Identidade) (Cliente, error) {
	return buscar(ctx, s.db, i)
}

// Entrar é chamada a cada login. Cria a conta na primeira vez e traz nome e e-mail atuais do provedor.
func (s *Clientes) Entrar(ctx context.Context, i contas.Identidade, token string) (c Cliente, err error) {
	p, err := s.provedor.Perfil(ctx, token)
	if err != nil {
		return c, err
	}
	// Uma conta de lojista não vira cliente: são cadastros separados.
	if p.Organizacao != s.organizacao {
		return c, regras.ErrSemPermissao
	}
	if !p.Confirmado || p.Email == "" {
		return c, regras.Recusa("Confirme o seu e-mail para entrar.")
	}
	p.Nome = cmp.Or(strings.Join(strings.Fields(p.Nome), " "), p.Email)
	err = pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error {
		// Dois logins ao mesmo tempo não podem criar duas contas.
		if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended('cliente:' || $1 || ' ' || $2, 0))`, i.Emissor, i.Sujeito); err != nil {
			return err
		}
		c, err = buscar(ctx, tx, i)
		if errors.Is(err, regras.ErrNaoEncontrado) {
			if err := tx.QueryRow(ctx, `INSERT INTO clientes (nome, email) VALUES ($1, $2) RETURNING id`, p.Nome, p.Email).Scan(&c.ID); err != nil {
				return err
			}
			_, err = tx.Exec(ctx, `INSERT INTO identidades_clientes (emissor, sujeito, cliente_id) VALUES ($1, $2, $3)`, i.Emissor, i.Sujeito, c.ID)
		}
		if err != nil {
			return err
		}
		c.Nome, c.Email = p.Nome, p.Email
		_, err = tx.Exec(ctx, `UPDATE clientes SET nome = $2, email = $3, ultimo_acesso_em = now() WHERE id = $1`, c.ID, c.Nome, c.Email)
		return err
	})
	return c, err
}

// AceitarTermos guarda o aceite da versão que a pessoa leu. Aceitar de novo mantém a primeira data.
func (s *Clientes) AceitarTermos(ctx context.Context, id, versao string) error {
	if err := termos.Conferir(versao); err != nil {
		return err
	}
	_, err := s.db.Exec(ctx, `INSERT INTO aceites_dos_termos (cliente_id, versao) VALUES ($1, $2::date) ON CONFLICT DO NOTHING`, id, versao)
	return err
}

// ExcluirConta é pedida pelo próprio cliente.
func (s *Clientes) ExcluirConta(ctx context.Context, c Cliente) error {
	return s.excluir(ctx, c.ID, auditoria.Registro{Acao: "cliente.excluiu_a_conta"})
}

// Excluir é pedida pela plataforma, como para quem está bloqueado e quer os dados apagados.
func (s *Clientes) Excluir(ctx context.Context, ator, id string) error {
	return s.excluir(ctx, id, auditoria.Registro{Usuario: ator, Acao: "cliente.excluiu"})
}

// excluir apaga tudo o que é da pessoa, aqui e no provedor. Se o provedor falhar, nada muda e dá para tentar de novo.
func (s *Clientes) excluir(ctx context.Context, id string, r auditoria.Registro) error {
	err := pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error {
		if err := tx.QueryRow(ctx, `SELECT id FROM clientes WHERE id::text = $1 FOR UPDATE`, id).Scan(&r.Alvo); err != nil {
			return err
		}
		linhas, err := tx.Query(ctx, `SELECT sujeito FROM identidades_clientes WHERE cliente_id = $1`, r.Alvo)
		if err != nil {
			return err
		}
		sujeitos, err := pgx.CollectRows(linhas, pgx.RowTo[string])
		if err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `DELETE FROM clientes WHERE id = $1`, r.Alvo); err != nil {
			return err
		}
		// Sem nome nem e-mail: a auditoria só guarda que aconteceu.
		if err := auditoria.Registrar(ctx, tx, r); err != nil {
			return err
		}
		for _, x := range sujeitos {
			if err := s.provedor.Excluir(ctx, x); err != nil {
				return err
			}
		}
		return nil
	})
	return database.Traduzir(err, "", "")
}

// NaLista é o cliente como a plataforma o vê.
type NaLista struct {
	ID           string `json:"id"`
	Nome         string `json:"nome"`
	Email        string `json:"email"`
	Bloqueado    bool   `json:"bloqueado"`
	Desde        string `json:"desde"`
	UltimoAcesso string `json:"ultimoAcesso"`
}

type Pagina struct {
	Total     int       `json:"total"`
	PorPagina int       `json:"porPagina"`
	Clientes  []NaLista `json:"clientes"`
}

const porPagina = 50

// Listar traz os mais novos primeiro. A busca vale para nome e e-mail.
func (s *Clientes) Listar(ctx context.Context, busca string, pagina int) (Pagina, error) {
	const filtro = ` FROM clientes WHERE position(lower($1) IN lower(nome || ' ' || email)) > 0 `
	p := Pagina{PorPagina: porPagina, Clientes: []NaLista{}}
	busca = strings.TrimSpace(busca)
	if err := s.db.QueryRow(ctx, `SELECT count(*)`+filtro, busca).Scan(&p.Total); err != nil {
		return p, err
	}
	linhas, err := s.db.Query(ctx, `
		SELECT id, nome, email, bloqueado, (criado_em AT TIME ZONE 'America/Sao_Paulo')::date::text,
			(ultimo_acesso_em AT TIME ZONE 'America/Sao_Paulo')::date::text`+filtro+`ORDER BY id DESC LIMIT $2 OFFSET $3`,
		busca, porPagina, (min(max(pagina, 1), 1_000_000)-1)*porPagina)
	if err != nil {
		return p, err
	}
	p.Clientes, err = pgx.CollectRows(linhas, pgx.RowToStructByPos[NaLista])
	return p, err
}

// Bloquear vale na hora, mesmo com a sessão aberta.
func (s *Clientes) Bloquear(ctx context.Context, ator, id string, bloqueado bool) error {
	err := pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error {
		var antes bool
		if err := tx.QueryRow(ctx, `SELECT id, bloqueado FROM clientes WHERE id::text = $1 FOR UPDATE`, id).Scan(&id, &antes); err != nil || antes == bloqueado {
			return err
		}
		if _, err := tx.Exec(ctx, `UPDATE clientes SET bloqueado = $2 WHERE id = $1`, id, bloqueado); err != nil {
			return err
		}
		return auditoria.Registrar(ctx, tx, auditoria.Registro{Usuario: ator, Acao: "cliente.mudou_bloqueio", Alvo: id,
			De: map[string]any{"bloqueado": antes}, Para: map[string]any{"bloqueado": bloqueado}})
	})
	return database.Traduzir(err, "", "")
}
