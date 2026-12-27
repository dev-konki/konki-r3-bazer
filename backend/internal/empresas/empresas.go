// Package empresas cuida do cadastro de empresas e lojas, feito pela plataforma.
package empresas

import (
	"context"
	"strings"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"konkilojaslocais/backend/internal/auditoria"
	"konkilojaslocais/backend/internal/contas"
	"konkilojaslocais/backend/internal/database"
	"konkilojaslocais/backend/internal/regras"
	"konkilojaslocais/backend/internal/slug"
)

type Empresa struct {
	ID   string        `json:"id"`
	Nome string        `json:"nome"`
	Dono contas.Pessoa `json:"dono"`
}

type Loja struct {
	ID         string  `json:"id"`
	Nome       string  `json:"nome"`
	Slug       string  `json:"slug"`
	Whatsapp   string  `json:"whatsapp"`
	Endereco   string  `json:"endereco"`
	Ativa      bool    `json:"ativa"`
	Empresa    Empresa `json:"empresa"`
	Exibir     bool    `json:"exibir"`     // escolha da própria loja
	Licenciada bool    `json:"licenciada"` // vigente ou em tolerância
	// Ativa, exibida e licenciada.
	NaVitrine bool `json:"naVitrine"`
}

type Empresas struct{ db *pgxpool.Pool }

func Novas(db *pgxpool.Pool) *Empresas { return &Empresas{db} }

type dados = map[string]any

const (
	enderecoRepetido = regras.Recusa("Já existe uma loja com esse endereço de página. Escolha outro.")

	colunasEmpresa = `e.id, e.nome, u.id, u.nome, u.email, u.primeiro_acesso_em IS NULL`
	umaEmpresa     = `SELECT ` + colunasEmpresa + ` FROM empresas e JOIN usuarios u ON u.id = e.owner_id WHERE e.id::text = $1`
)

func (e *Empresa) campos() []any {
	return []any{&e.ID, &e.Nome, &e.Dono.ID, &e.Dono.Nome, &e.Dono.Email, &e.Dono.ConvitePendente}
}

func (e *Empresas) Listar(ctx context.Context) ([]Empresa, error) {
	linhas, err := e.db.Query(ctx, `
		SELECT `+colunasEmpresa+` FROM empresas e JOIN usuarios u ON u.id = e.owner_id ORDER BY lower(e.nome), e.id`)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(linhas, func(l pgx.CollectableRow) (x Empresa, err error) {
		return x, l.Scan(x.campos()...)
	})
}

// Lojas devolve todas, ou só a do id informado.
func (e *Empresas) Lojas(ctx context.Context, id string) ([]Loja, error) {
	linhas, err := e.db.Query(ctx, `
		SELECT l.id, l.nome, l.slug, l.whatsapp, l.endereco, l.ativa, l.exibir,
			EXISTS (SELECT 1 FROM lojas_licenciadas x WHERE x.loja_id = l.id),
			EXISTS (SELECT 1 FROM lojas_visiveis v WHERE v.id = l.id), `+colunasEmpresa+`
		FROM lojas l JOIN empresas e ON e.id = l.empresa_id JOIN usuarios u ON u.id = e.owner_id
		WHERE $1 = '' OR l.id::text = $1
		ORDER BY lower(l.nome), l.id`, id)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(linhas, func(l pgx.CollectableRow) (x Loja, err error) {
		campos := []any{&x.ID, &x.Nome, &x.Slug, &x.Whatsapp, &x.Endereco, &x.Ativa, &x.Exibir, &x.Licenciada, &x.NaVitrine}
		return x, l.Scan(append(campos, x.Empresa.campos()...)...)
	})
}

func (e *Empresas) Loja(ctx context.Context, id string) (Loja, error) {
	if id == "" {
		return Loja{}, regras.ErrNaoEncontrado
	}
	lojas, err := e.Lojas(ctx, id)
	if err != nil {
		return Loja{}, err
	}
	if len(lojas) == 0 {
		return Loja{}, regras.ErrNaoEncontrado
	}
	return lojas[0], nil
}

type NovoDono struct {
	Nome  string `json:"nome"`
	Email string `json:"email"`
}

// TrocaDeDono pode levar junto a conta de quem deixa de ser dono, se a pessoa quiser sair da plataforma.
type TrocaDeDono struct {
	NovoDono
	ExcluirAntigo bool `json:"excluirAntigo"`
}

type NovaEmpresa struct {
	Nome string   `json:"nome"`
	Dono NovoDono `json:"dono"`
}

// NovaLoja entra em uma empresa que já existe ou em uma nova, nunca nas duas.
type NovaLoja struct {
	EmpresaID string       `json:"empresaId"`
	Empresa   *NovaEmpresa `json:"empresa"`
	Nome      string       `json:"nome"`
	// Fim do endereço da página. Vazio, é criado a partir do nome.
	Slug     string `json:"slug"`
	Whatsapp string `json:"whatsapp"`
	Endereco string `json:"endereco"`
}

func conferirTexto(texto *string, maximo int, recusa regras.Recusa) error {
	*texto = strings.Join(strings.Fields(*texto), " ")
	if *texto == "" || utf8.RuneCountInString(*texto) > maximo {
		return recusa
	}
	return nil
}

func (n *NovaLoja) conferir() error {
	if (n.EmpresaID == "") == (n.Empresa == nil) {
		return regras.Recusa("Escolha uma empresa ou cadastre uma nova.")
	}
	if n.Empresa != nil {
		if err := conferirTexto(&n.Empresa.Nome, 100, "Informe o nome da empresa, com até 100 letras."); err != nil {
			return err
		}
		if err := contas.ConferirPessoa(&n.Empresa.Dono.Nome, &n.Empresa.Dono.Email); err != nil {
			return err
		}
	}
	if err := conferirTexto(&n.Nome, 100, "Informe o nome da loja, com até 100 letras."); err != nil {
		return err
	}
	if n.Slug == "" {
		n.Slug = n.Nome
	}
	if n.Slug = slug.Criar(n.Slug); n.Slug == "" || len(n.Slug) > 100 {
		return regras.Recusa("O endereço da página precisa de letras ou números, com até 100 caracteres.")
	}
	if n.Endereco = strings.Join(strings.Fields(n.Endereco), " "); utf8.RuneCountInString(n.Endereco) > 200 {
		return regras.Recusa("O endereço pode ter até 200 letras.")
	}
	var ok bool
	if n.Whatsapp, ok = conferirWhatsapp(n.Whatsapp); !ok {
		return regras.Recusa("Informe o WhatsApp com DDD.")
	}
	return nil
}

// conferirWhatsapp devolve só os dígitos, com o 55 do Brasil. Sem ele, o link da conversa não abre.
func conferirWhatsapp(texto string) (string, bool) {
	numero := strings.Map(func(r rune) rune {
		if r >= '0' && r <= '9' {
			return r
		}
		return -1
	}, texto)
	if len(numero) == 10 || len(numero) == 11 {
		numero = "55" + numero
	}
	return numero, (len(numero) == 12 || len(numero) == 13) && strings.HasPrefix(numero, "55") && numero[2] != '0'
}

// CriarLoja grava dono, empresa e loja juntos: ou tudo, ou nada. Enviar o convite fica com quem chama.
func (e *Empresas) CriarLoja(ctx context.Context, ator string, n NovaLoja) (Loja, error) {
	if err := n.conferir(); err != nil {
		return Loja{}, err
	}
	var id string
	err := pgx.BeginFunc(ctx, e.db, func(tx pgx.Tx) error {
		empresa := n.EmpresaID
		if n.Empresa != nil {
			dono, err := contas.AcharOuCriar(ctx, tx, n.Empresa.Dono.Nome, n.Empresa.Dono.Email)
			if err != nil {
				return err
			}
			if err := tx.QueryRow(ctx, `INSERT INTO empresas (nome, owner_id) VALUES ($1, $2) RETURNING id`, n.Empresa.Nome, dono.ID).
				Scan(&empresa); err != nil {
				return err
			}
			if err := auditoria.Registrar(ctx, tx, auditoria.Registro{Usuario: ator, Acao: "empresa.criou", Alvo: empresa,
				Para: dados{"nome": n.Empresa.Nome, "donoId": dono.ID}}); err != nil {
				return err
			}
		}
		// O SELECT não acha nada se a empresa informada não existe.
		if err := tx.QueryRow(ctx, `
			INSERT INTO lojas (empresa_id, nome, slug, whatsapp, endereco)
			SELECT id, $2, $3, $4, $5 FROM empresas WHERE id::text = $1 RETURNING id`,
			empresa, n.Nome, n.Slug, n.Whatsapp, n.Endereco).Scan(&id); err != nil {
			return err
		}
		return auditoria.Registrar(ctx, tx, auditoria.Registro{Usuario: ator, Loja: id, Acao: "loja.criou", Alvo: id,
			Para: dados{"nome": n.Nome, "slug": n.Slug, "empresaId": empresa}})
	})
	if err != nil {
		return Loja{}, database.Traduzir(err, enderecoRepetido, "")
	}
	return e.Loja(ctx, id)
}

// MudancaLoja é o que a plataforma muda na loja. Os demais dados são de quem cuida dela.
type MudancaLoja struct {
	// Desativada, sai da vitrine. O dono continua com acesso ao painel, e nada é apagado.
	Ativa *bool `json:"ativa"`
}

func (e *Empresas) MudarLoja(ctx context.Context, ator, id string, m MudancaLoja) error {
	err := pgx.BeginFunc(ctx, e.db, func(tx pgx.Tx) error {
		var ativa bool
		if err := tx.QueryRow(ctx, `SELECT ativa FROM lojas WHERE id::text = $1 FOR UPDATE`, id).Scan(&ativa); err != nil {
			return err
		}
		if m.Ativa == nil || *m.Ativa == ativa {
			return nil
		}
		if _, err := tx.Exec(ctx, `UPDATE lojas SET ativa = $2 WHERE id = $1`, id, *m.Ativa); err != nil {
			return err
		}
		return auditoria.Registrar(ctx, tx, auditoria.Registro{Usuario: ator, Loja: id, Acao: "loja.mudou", Alvo: id,
			De: dados{"ativa": ativa}, Para: dados{"ativa": *m.Ativa}})
	})
	return database.Traduzir(err, "", "")
}

// TrocarDono passa a empresa, com todas as lojas, para outra pessoa. Quem era dono perde o acesso na hora.
// A conta dele só é excluída se for pedido e se ele não tiver outra empresa nem loja. O segundo valor diz se foi.
func (e *Empresas) TrocarDono(ctx context.Context, p contas.Excluidor, ator, id string, d TrocaDeDono) (x Empresa, excluido bool, err error) {
	if err := contas.ConferirPessoa(&d.Nome, &d.Email); err != nil {
		return x, false, err
	}
	err = pgx.BeginFunc(ctx, e.db, func(tx pgx.Tx) error {
		if err := tx.QueryRow(ctx, umaEmpresa+` FOR UPDATE OF e`, id).Scan(x.campos()...); err != nil {
			return err
		}
		antes := x.Dono
		dono, err := contas.AcharOuCriar(ctx, tx, d.Nome, d.Email)
		if err != nil {
			return err
		}
		if dono.ID == antes.ID {
			return regras.Recusa("Esta pessoa já é dona da empresa.")
		}
		x.Dono = dono
		if _, err := tx.Exec(ctx, `UPDATE empresas SET owner_id = $2 WHERE id = $1`, id, dono.ID); err != nil {
			return err
		}
		// O dono não faz parte da equipe: já tem acesso total e não conta no limite.
		if _, err := tx.Exec(ctx, `
			DELETE FROM loja_usuarios WHERE usuario_id = $2 AND loja_id IN (SELECT id FROM lojas WHERE empresa_id = $1)`, id, dono.ID); err != nil {
			return err
		}
		if err := auditoria.Registrar(ctx, tx, auditoria.Registro{Usuario: ator, Acao: "empresa.trocou_dono", Alvo: id,
			De: dados{"donoId": antes.ID}, Para: dados{"donoId": dono.ID}}); err != nil || !d.ExcluirAntigo {
			return err
		}
		n, err := contas.ExcluirSemVinculo(ctx, tx, p, []string{antes.ID}, func(quantas int) error {
			if quantas == 0 {
				return nil
			}
			return auditoria.Registrar(ctx, tx, auditoria.Registro{Usuario: ator, Acao: "lojista.excluiu", Alvo: antes.ID})
		})
		excluido = n == 1
		return err
	})
	return x, excluido, database.Traduzir(err, "", "")
}

// ReenviarConvite confere se o dono ainda não entrou e registra o novo envio.
func (e *Empresas) ReenviarConvite(ctx context.Context, ator, id string) (Empresa, error) {
	var x Empresa
	err := pgx.BeginFunc(ctx, e.db, func(tx pgx.Tx) error {
		if err := tx.QueryRow(ctx, umaEmpresa, id).Scan(x.campos()...); err != nil {
			return err
		}
		if !x.Dono.ConvitePendente {
			return regras.Recusa("Esta pessoa já aceitou o convite.")
		}
		return auditoria.Registrar(ctx, tx, auditoria.Registro{Usuario: ator, Acao: "empresa.reenviou_convite", Alvo: id})
	})
	return x, database.Traduzir(err, "", "")
}
