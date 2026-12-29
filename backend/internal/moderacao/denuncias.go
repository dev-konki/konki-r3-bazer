package moderacao

import (
	"context"
	"errors"
	"fmt"
	"net/mail"
	"strings"

	"github.com/jackc/pgx/v5"

	"konkilojaslocais/backend/internal/correio"
	"konkilojaslocais/backend/internal/database"
	"konkilojaslocais/backend/internal/descontos"
	"konkilojaslocais/backend/internal/regras"
)

// NovaDenuncia vem de qualquer pessoa, sem conta.
type NovaDenuncia struct {
	Loja    string `json:"loja"`    // slug
	Produto string `json:"produto"` // slug; vazio, é da loja
	Motivo  string `json:"motivo"`
	Texto   string `json:"texto"`
	Email   string `json:"email"` // opcional, só para a resposta
}

// Por caso. Mais que isso não ajuda a decidir, e um abuso encheria o banco.
const maximoDenuncias = 100

// Denunciar só aceita o que os clientes conseguem abrir. Repetir com o mesmo e-mail não conta de novo.
func (m *Moderacao) Denunciar(ctx context.Context, d NovaDenuncia) error {
	if err := arrumarTexto(&d.Texto); err != nil {
		return err
	}
	if err := conferirMotivo(d.Motivo, d.Texto); err != nil {
		return err
	}
	d.Email = strings.ToLower(strings.TrimSpace(d.Email))
	if d.Email != "" {
		if e, err := mail.ParseAddress(d.Email); err != nil || e.Address != d.Email || len(d.Email) > 200 {
			return regras.Recusa("Informe um e-mail válido, ou deixe em branco.")
		}
	}
	err := pgx.BeginFunc(ctx, m.db, func(tx pgx.Tx) error {
		var a alvo
		achar := func() error {
			return tx.QueryRow(ctx, `
				SELECT l.id, COALESCE(p.id::text, ''), COALESCE(p.nome, '')
				FROM lojas_visiveis l
				LEFT JOIN (produtos p JOIN subcategorias s ON s.id = p.subcategoria_id JOIN categorias c ON c.id = s.categoria_id AND c.ativa)
					ON p.loja_id = l.id AND p.slug = $2 AND p.publicado_ate >= `+database.Hoje+`
				WHERE l.slug = $1 AND ($2 = '' OR p.id IS NOT NULL)`, d.Loja, d.Produto).Scan(&a.loja, &a.produto, &a.nome)
		}
		if err := achar(); err != nil {
			return err
		}
		if err := descontos.TravarLoja(ctx, tx, a.loja); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `SELECT 1 FROM produtos WHERE id::text = $1 FOR KEY SHARE`, a.produto); err != nil {
			return err
		}
		// De novo: enquanto esperava, o produto pode ter saído.
		if err := achar(); err != nil {
			return err
		}
		caso, _, _, err := abrir(ctx, tx, a, "denuncia", d.Motivo)
		if err != nil {
			return err
		}
		_, err = tx.Exec(ctx, `
			INSERT INTO denuncias (caso_id, motivo, texto, email) SELECT $1, $2, $3, $4
			WHERE (SELECT count(*) FROM denuncias WHERE caso_id = $1) < $5 ON CONFLICT DO NOTHING`, caso, d.Motivo, d.Texto, d.Email, maximoDenuncias)
		return err
	})
	return database.Traduzir(err, "", "")
}

type Correio interface {
	Enviar(ctx context.Context, m correio.Mensagem) error
}

var respostas = map[string]string{
	"sem_problema":    "Analisamos e não encontramos um motivo para tirar a página do ar.",
	"corrigido":       "Analisamos, e o problema foi corrigido.",
	"retirado":        "Analisamos, e o produto foi tirado do ar.",
	"loja_desativada": "Analisamos, e a loja foi tirada do ar.",
}

// ResponderDenuncias conta o resultado a quem deixou um e-mail e logo o esquece. Devolve quantas respostas saíram.
// Roda de tempos em tempos, e pode rodar em mais de uma API ao mesmo tempo.
func (m *Moderacao) ResponderDenuncias(ctx context.Context, c Correio) (n int, err error) {
	linhas, err := m.db.Query(ctx, `
		SELECT d.id FROM denuncias d JOIN casos c ON c.id = d.caso_id
		WHERE d.email <> '' AND c.situacao = 'encerrado' ORDER BY c.encerrado_em, d.id LIMIT 200`)
	if err != nil {
		return 0, err
	}
	ids, err := pgx.CollectRows(linhas, pgx.RowTo[string])
	if err != nil {
		return 0, err
	}
	var erros []error
	for _, id := range ids {
		foi, err := m.responder(ctx, c, id)
		if foi {
			n++
		}
		if errors.Is(err, correio.ErrForaDoAr) || ctx.Err() != nil {
			return n, errors.Join(append(erros, err)...)
		}
		if err != nil {
			erros = append(erros, fmt.Errorf("denúncia %s: %w", id, err)) // um endereço com problema não segura os outros
		}
	}
	return n, errors.Join(erros...)
}

// responder apaga o e-mail antes de mandar e só confirma depois: se o envio falhar, a próxima rodada tenta de novo.
func (m *Moderacao) responder(ctx context.Context, c Correio, id string) (foi bool, err error) {
	err = pgx.BeginFunc(ctx, m.db, func(tx pgx.Tx) error {
		var email, produto, loja, decisao, quando string
		err := tx.QueryRow(ctx, `
			SELECT d.email, c.produto_nome, l.nome, c.decisao, to_char(d.criado_em AT TIME ZONE 'America/Sao_Paulo', 'DD/MM/YYYY')
			FROM denuncias d JOIN casos c ON c.id = d.caso_id JOIN lojas l ON l.id = c.loja_id
			WHERE d.id = $1 AND d.email <> '' AND c.situacao = 'encerrado' FOR UPDATE OF d SKIP LOCKED`, id).Scan(&email, &produto, &loja, &decisao, &quando)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil // outra API já cuida, ou o caso foi reaberto
		}
		if err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `UPDATE denuncias SET email = '' WHERE id = $1`, id); err != nil {
			return err
		}
		oque := "a loja " + loja
		if produto != "" {
			oque = produto + ", da loja " + loja
		}
		mensagem, err := correio.Carta{
			Saudacao: "Olá.",
			Blocos: []correio.Bloco{
				{Texto: fmt.Sprintf("Em %s, você denunciou %s.", quando, oque)},
				{Texto: respostas[decisao]},
				{Texto: "Obrigado por avisar. Se o problema continuar, denuncie de novo pela página."},
			},
			Rodape: "Você recebe esta mensagem porque deixou o seu e-mail na denúncia. Ele foi usado só para esta resposta e já foi apagado.",
		}.Escrever("", email, "Sobre a sua denúncia")
		if err != nil {
			return err
		}
		if err := c.Enviar(ctx, mensagem); err != nil {
			return err
		}
		foi = true
		return nil
	})
	return foi, err
}
