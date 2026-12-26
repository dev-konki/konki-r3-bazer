package contas

import (
	"context"
	"errors"
	"net/mail"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"

	"konkilojaslocais/backend/internal/auditoria"
	"konkilojaslocais/backend/internal/regras"
)

type Membro struct {
	ID              string   `json:"id"`
	Nome            string   `json:"nome"`
	Email           string   `json:"email"`
	Cargo           string   `json:"cargo"`
	Permissoes      []string `json:"permissoes"`
	Bloqueado       bool     `json:"bloqueado"`
	ConvitePendente bool     `json:"convitePendente"`
}

type Equipe struct {
	Dono    string   `json:"dono"`
	Limite  int      `json:"limite"`
	Membros []Membro `json:"membros"`
}

const colunasMembro = `
	SELECT u.id, u.nome, u.email, lu.cargo, lu.permissoes, lu.bloqueado, u.primeiro_acesso_em IS NULL
	FROM loja_usuarios lu JOIN usuarios u ON u.id = lu.usuario_id
	WHERE lu.loja_id = $1`

// Licença de hoje, contando a tolerância. Sem licença, o limite é zero.
const limiteUsuarios = `
	SELECT COALESCE((
		SELECT p.limite_usuarios FROM licencas li JOIN planos p ON p.id = li.plano_id
		WHERE li.loja_id = $1
		  AND (now() AT TIME ZONE 'America/Sao_Paulo')::date BETWEEN li.inicio AND li.fim + li.dias_tolerancia
		ORDER BY li.inicio DESC LIMIT 1), 0)`

func (c *Contas) Equipe(ctx context.Context, loja string) (Equipe, error) {
	var e Equipe
	err := c.db.QueryRow(ctx, `
		SELECT u.nome, (`+limiteUsuarios+`)
		FROM lojas l JOIN empresas em ON em.id = l.empresa_id JOIN usuarios u ON u.id = em.owner_id
		WHERE l.id = $1`, loja).Scan(&e.Dono, &e.Limite)
	if err != nil {
		return e, err
	}
	linhas, err := c.db.Query(ctx, colunasMembro+` ORDER BY lu.criado_em, u.nome`, loja)
	if err != nil {
		return e, err
	}
	e.Membros, err = pgx.CollectRows(linhas, pgx.RowToStructByPos[Membro])
	return e, err
}

type Convite struct {
	Nome       string   `json:"nome"`
	Email      string   `json:"email"`
	Cargo      string   `json:"cargo"`
	Permissoes []string `json:"permissoes"`
}

func (d *Convite) conferir() error {
	d.Nome = strings.Join(strings.Fields(d.Nome), " ")
	d.Email = strings.ToLower(strings.TrimSpace(d.Email))
	if d.Nome == "" || utf8.RuneCountInString(d.Nome) > 100 {
		return regras.Recusa("Informe o nome, com até 100 letras.")
	}
	if e, err := mail.ParseAddress(d.Email); err != nil || e.Address != d.Email || len(d.Email) > 200 {
		return regras.Recusa("Informe um e-mail válido.")
	}
	return conferirCargo(&d.Cargo, &d.Permissoes)
}

func conferirCargo(cargo *string, permissoes *[]string) error {
	*cargo = strings.TrimSpace(*cargo)
	if *cargo == "" || utf8.RuneCountInString(*cargo) > 60 {
		return regras.Recusa("Informe o perfil, com até 60 letras.")
	}
	if !contem(Permissoes, *permissoes) {
		return regras.Recusa("Permissão desconhecida.")
	}
	lista := append([]string{}, *permissoes...)
	slices.Sort(lista)
	*permissoes = slices.Compact(lista)
	return nil
}

func contem(todas, partes []string) bool {
	return !slices.ContainsFunc(partes, func(p string) bool { return !slices.Contains(todas, p) })
}

// Convidar põe a pessoa na equipe. Quem já tem conta entra sem precisar de convite.
func (c *Contas) Convidar(ctx context.Context, ator string, loja Acesso, d Convite) (Membro, error) {
	var m Membro
	if err := d.conferir(); err != nil {
		return m, err
	}
	if !loja.Dono && !contem(loja.Permissoes, d.Permissoes) {
		return m, regras.Recusa("Você só pode dar permissões que também tem.")
	}
	err := pgx.BeginFunc(ctx, c.db, func(tx pgx.Tx) error {
		// Trava a loja: dois convites ao mesmo tempo não podem passar do limite.
		var dono string
		err := tx.QueryRow(ctx, `
			SELECT u.email FROM lojas l JOIN empresas e ON e.id = l.empresa_id JOIN usuarios u ON u.id = e.owner_id
			WHERE l.id = $1 FOR UPDATE OF l`, loja.ID).Scan(&dono)
		if err != nil {
			return err
		}
		if strings.EqualFold(dono, d.Email) {
			return regras.Recusa("Esta pessoa é dona da loja e já tem acesso total.")
		}
		var usados, limite int
		if err := tx.QueryRow(ctx, `SELECT (SELECT count(*) FROM loja_usuarios WHERE loja_id = $1), (`+limiteUsuarios+`)`, loja.ID).
			Scan(&usados, &limite); err != nil {
			return err
		}
		if usados >= limite {
			return regras.Recusa("A equipe chegou ao limite do plano.")
		}
		// O nome de quem já tem conta não muda.
		if _, err := tx.Exec(ctx, `
			INSERT INTO usuarios (nome, email) VALUES ($1, $2) ON CONFLICT (lower(email)) DO NOTHING`, d.Nome, d.Email); err != nil {
			return err
		}
		var id string
		err = tx.QueryRow(ctx, `
			INSERT INTO loja_usuarios (loja_id, usuario_id, cargo, permissoes)
			SELECT $1, id, $3, $4 FROM usuarios WHERE lower(email) = $2
			ON CONFLICT DO NOTHING RETURNING usuario_id`, loja.ID, d.Email, d.Cargo, d.Permissoes).Scan(&id)
		if errors.Is(err, pgx.ErrNoRows) {
			return regras.Recusa("Esta pessoa já está na equipe.")
		}
		if err != nil {
			return err
		}
		if m, err = membro(ctx, tx, loja.ID, id); err != nil {
			return err
		}
		return auditoria.Registrar(ctx, tx, auditoria.Registro{Usuario: ator, Loja: loja.ID, Acao: "equipe.convidou", Alvo: id,
			Para: map[string]any{"cargo": m.Cargo, "permissoes": m.Permissoes}})
	})
	return m, err
}

func membro(ctx context.Context, tx pgx.Tx, loja, id string) (Membro, error) {
	linhas, err := tx.Query(ctx, colunasMembro+` AND u.id::text = $2 FOR UPDATE OF lu`, loja, id)
	if err != nil {
		return Membro{}, err
	}
	m, err := pgx.CollectExactlyOneRow(linhas, pgx.RowToStructByPos[Membro])
	if errors.Is(err, pgx.ErrNoRows) {
		return m, regras.ErrNaoEncontrado
	}
	return m, err
}

// mexer trava o membro e confere se quem pede pode alterá-lo.
func (c *Contas) mexer(ctx context.Context, ator string, loja Acesso, id string, fn func(pgx.Tx, Membro) error) error {
	return pgx.BeginFunc(ctx, c.db, func(tx pgx.Tx) error {
		m, err := membro(ctx, tx, loja.ID, id)
		if err != nil {
			return err
		}
		if m.ID == ator {
			return regras.Recusa("Você não pode mudar o próprio acesso.")
		}
		if !loja.Dono && !contem(loja.Permissoes, m.Permissoes) {
			return regras.Recusa("Só o dono pode mudar quem tem mais permissões que você.")
		}
		return fn(tx, m)
	})
}

// Mudanca altera só os campos informados.
type Mudanca struct {
	Cargo      *string   `json:"cargo"`
	Permissoes *[]string `json:"permissoes"`
	Bloqueado  *bool     `json:"bloqueado"`
}

func (c *Contas) MudarMembro(ctx context.Context, ator string, loja Acesso, id string, d Mudanca) (Membro, error) {
	var novo Membro
	err := c.mexer(ctx, ator, loja, id, func(tx pgx.Tx, m Membro) error {
		novo = m
		if d.Cargo != nil {
			novo.Cargo = *d.Cargo
		}
		if d.Permissoes != nil {
			novo.Permissoes = *d.Permissoes
		}
		if d.Bloqueado != nil {
			novo.Bloqueado = *d.Bloqueado
		}
		if err := conferirCargo(&novo.Cargo, &novo.Permissoes); err != nil {
			return err
		}
		if !loja.Dono && !contem(loja.Permissoes, novo.Permissoes) {
			return regras.Recusa("Você só pode dar permissões que também tem.")
		}
		if _, err := tx.Exec(ctx, `
			UPDATE loja_usuarios SET cargo = $3, permissoes = $4, bloqueado = $5 WHERE loja_id = $1 AND usuario_id = $2`,
			loja.ID, m.ID, novo.Cargo, novo.Permissoes, novo.Bloqueado); err != nil {
			return err
		}
		resumo := func(m Membro) map[string]any {
			return map[string]any{"cargo": m.Cargo, "permissoes": m.Permissoes, "bloqueado": m.Bloqueado}
		}
		return auditoria.Registrar(ctx, tx, auditoria.Registro{Usuario: ator, Loja: loja.ID, Acao: "equipe.mudou", Alvo: m.ID, De: resumo(m), Para: resumo(novo)})
	})
	return novo, err
}

// RemoverMembro tira a pessoa da loja. A conta continua, pois ela pode trabalhar em outra.
func (c *Contas) RemoverMembro(ctx context.Context, ator string, loja Acesso, id string) error {
	return c.mexer(ctx, ator, loja, id, func(tx pgx.Tx, m Membro) error {
		if _, err := tx.Exec(ctx, `DELETE FROM loja_usuarios WHERE loja_id = $1 AND usuario_id = $2`, loja.ID, m.ID); err != nil {
			return err
		}
		return auditoria.Registrar(ctx, tx, auditoria.Registro{Usuario: ator, Loja: loja.ID, Acao: "equipe.removeu", Alvo: m.ID,
			De: map[string]any{"cargo": m.Cargo, "permissoes": m.Permissoes}})
	})
}

// ReenviarConvite confere se ainda cabe um convite e o registra.
func (c *Contas) ReenviarConvite(ctx context.Context, ator string, loja Acesso, id string) (Membro, error) {
	var achado Membro
	err := c.mexer(ctx, ator, loja, id, func(tx pgx.Tx, m Membro) error {
		if !m.ConvitePendente {
			return regras.Recusa("Esta pessoa já aceitou o convite.")
		}
		achado = m
		return auditoria.Registrar(ctx, tx, auditoria.Registro{Usuario: ator, Loja: loja.ID, Acao: "equipe.reenviou_convite", Alvo: m.ID})
	})
	return achado, err
}
