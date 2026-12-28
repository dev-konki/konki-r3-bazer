package cupons

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"konkilojaslocais/backend/internal/auditoria"
	"konkilojaslocais/backend/internal/database"
	"konkilojaslocais/backend/internal/descontos"
	"konkilojaslocais/backend/internal/regras"
)

// Pedido é o que a loja digita quando alguém apresenta um código.
type Pedido struct {
	Codigo        string `json:"codigo"`
	ValorCentavos int64  `json:"valorCentavos"` // da compra, ou só dos produtos em que o cupom vale
	Telefone      string `json:"telefone"`
}

type Conferido struct {
	Codigo  string `json:"codigo"`
	Tipo    string `json:"tipo"`
	Quanto  int64  `json:"quanto"`
	Alcance string `json:"alcance"`
	// Onde vale, em nomes: as categorias ou os produtos.
	Onde []string `json:"onde"`
	// Dos produtos que ele alcança, até 20 que não aceitam cupons.
	NaoAceitam   []string `json:"naoAceitam"`
	ComPromocao  bool     `json:"comPromocao"`
	PedeTelefone bool     `json:"pedeTelefone"`
	// Por que não pode ser usado. Vazio se pode.
	Problema         string `json:"problema"`
	DescontoCentavos int64  `json:"descontoCentavos"`
	TotalCentavos    int64  `json:"totalCentavos"` // a cobrar

	id string
}

type consultavel interface {
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

var naoNumero = regexp.MustCompile(`\D`)

// lerTelefone devolve só os números, com DDD. Vazio se não parecer um telefone.
func lerTelefone(texto string) string {
	n := naoNumero.ReplaceAllString(texto, "")
	if len(n) > 11 {
		n = strings.TrimPrefix(n, "55")
	}
	if len(n) != 10 && len(n) != 11 || n[0] == '0' {
		return ""
	}
	return n
}

// Reais escreve 123456 como R$ 1.234,56.
func Reais(centavos int64) string {
	inteiro := fmt.Sprint(centavos / 100)
	for i := len(inteiro) - 3; i > 0; i -= 3 {
		inteiro = inteiro[:i] + "." + inteiro[i:]
	}
	return fmt.Sprintf("R$ %s,%02d", inteiro, centavos%100)
}

// ComDesconto devolve o valor a cobrar. O mínimo da compra garante que o desconto em reais não passe dela.
func ComDesconto(centavos int64, tipo string, quanto int64) int64 {
	if tipo == "valor" {
		return max(0, centavos-quanto)
	}
	return (centavos*(100-quanto) + 50) / 100
}

// Problema de um cupom que não está valendo, em palavras. Vazio se está.
func Problema(situacao, inicio string) string {
	switch situacao {
	case "valendo":
		return ""
	case "agendado":
		if p := strings.Split(inicio, "-"); len(p) == 3 {
			return fmt.Sprintf("Este cupom começa a valer em %s/%s/%s.", p[2], p[1], p[0])
		}
	case "esgotado":
		return "Este cupom chegou ao limite de usos."
	case "pausado":
		return "Este cupom está pausado."
	}
	return "Este cupom já encerrou."
}

const NaoEncontrado = regras.Recusa("Cupom não encontrado.")

// conferir não grava nada. O que impede o uso vem em Problema; só um código que não existe é recusado.
func conferir(ctx context.Context, db consultavel, loja string, p Pedido) (c Conferido, err error) {
	var limite, porPessoa *int
	var minimo *int64
	var situacao, inicio string
	telefone := lerTelefone(p.Telefone)
	var jaUsou int
	err = db.QueryRow(ctx, `
		SELECT r.id, r.codigo, r.tipo, r.quanto, r.alcance,
			CASE WHEN r.alcance = 'produtos'
				THEN ARRAY(SELECT p.nome FROM cupom_produtos x JOIN produtos p ON p.id = x.produto_id WHERE x.cupom_id = r.id ORDER BY lower(p.nome), p.id)
				ELSE `+descontos.Onde(descontos.Cupom)+` END,
			ARRAY(SELECT p.nome FROM produtos_do_cupom d JOIN produtos p ON p.id = d.produto_id
				WHERE d.cupom_id = r.id AND d.loja_id = $1 AND NOT d.aceita_cupom ORDER BY lower(p.nome), p.id LIMIT 20),
			r.com_promocao, r.minimo_centavos, r.limite_por_pessoa, situacao_do_cupom(r), r.inicio::text, limite_de_cupons($1),
			(SELECT count(*) FROM cupom_usos u WHERE u.cupom_id = r.id AND u.telefone = $3)
		FROM cupons r JOIN cupons_das_lojas x ON x.cupom_id = r.id WHERE x.loja_id = $1 AND r.codigo = $2`, loja, LerCodigo(p.Codigo), telefone).
		Scan(&c.id, &c.Codigo, &c.Tipo, &c.Quanto, &c.Alcance, &c.Onde, &c.NaoAceitam, &c.ComPromocao, &minimo, &porPessoa, &situacao, &inicio, &limite, &jaUsou)
	if errors.Is(err, pgx.ErrNoRows) {
		return c, NaoEncontrado
	}
	if err != nil {
		return c, err
	}
	c.PedeTelefone = porPessoa != nil
	switch {
	case limite == nil:
		c.Problema = string(semLicenca)
	case *limite == 0:
		c.Problema = string(semCupons)
	default:
		c.Problema = Problema(situacao, inicio)
	}
	switch {
	case c.Problema != "":
	case p.ValorCentavos < 1 || p.ValorCentavos > 1_000_000_000:
		c.Problema = "Informe o valor da compra."
	case minimo != nil && p.ValorCentavos < *minimo:
		c.Problema = "A compra mínima é " + Reais(*minimo) + "."
	case porPessoa != nil && telefone == "":
		c.Problema = "Informe o telefone, com DDD. Este cupom tem limite por pessoa."
	case porPessoa != nil && jaUsou >= *porPessoa:
		c.Problema = "Esta pessoa já usou o cupom o máximo de vezes."
	default:
		c.TotalCentavos = ComDesconto(p.ValorCentavos, c.Tipo, c.Quanto)
		c.DescontoCentavos = p.ValorCentavos - c.TotalCentavos
	}
	return c, nil
}

func (c *Cupons) ConferirUso(ctx context.Context, loja string, p Pedido) (Conferido, error) {
	return conferir(ctx, c.db, loja, p)
}

// RegistrarUso confere de novo, com o cupom travado: dois atendimentos ao mesmo tempo não passam do limite.
func (c *Cupons) RegistrarUso(ctx context.Context, ator, loja string, p Pedido) (r Conferido, err error) {
	err = pgx.BeginFunc(ctx, c.db, func(tx pgx.Tx) error {
		// Em outra consulta, para a conferência enxergar o que foi gravado enquanto esta esperava.
		if _, err := tx.Exec(ctx, `
			SELECT 1 FROM cupons r WHERE r.codigo = $2 AND r.id IN (SELECT cupom_id FROM cupons_das_lojas WHERE loja_id = $1) FOR UPDATE`, loja, LerCodigo(p.Codigo)); err != nil {
			return err
		}
		if r, err = conferir(ctx, tx, loja, p); err != nil {
			return err
		}
		if r.Problema != "" {
			return regras.Recusa(r.Problema)
		}
		var telefone *string
		if r.PedeTelefone {
			t := lerTelefone(p.Telefone)
			telefone = &t
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO cupom_usos (cupom_id, loja_id, valor_centavos, desconto_centavos, telefone) VALUES ($1, $2, $3, $4, $5)`,
			r.id, loja, p.ValorCentavos, r.DescontoCentavos, telefone); err != nil {
			return err
		}
		// Sem o telefone, que sai quando o cupom vence.
		return auditoria.Registrar(ctx, tx, auditoria.Registro{Usuario: ator, Loja: loja, Acao: "cupom.usou", Alvo: r.id,
			Para: map[string]any{"codigo": r.Codigo, "valorCentavos": p.ValorCentavos, "descontoCentavos": r.DescontoCentavos}})
	})
	return r, database.Traduzir(err, "", "")
}

// ApagarTelefones dos cupons encerrados, o prazo prometido na política de privacidade, e diz quantos eram.
func ApagarTelefones(ctx context.Context, db *pgxpool.Pool) (int64, error) {
	x, err := db.Exec(ctx, `
		UPDATE cupom_usos u SET telefone = NULL FROM cupons r
		WHERE r.id = u.cupom_id AND u.telefone IS NOT NULL AND r.fim < `+database.Hoje)
	return x.RowsAffected(), err
}
