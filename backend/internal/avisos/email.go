package avisos

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/jackc/pgx/v5"

	"konkilojaslocais/backend/internal/contas"
	"konkilojaslocais/backend/internal/correio"
	"konkilojaslocais/backend/internal/database"
	"konkilojaslocais/backend/internal/produtos"
)

type Correio interface {
	Enviar(ctx context.Context, m correio.Mensagem) error
}

type pessoa struct {
	ID, Nome, Email string
	acesso          contas.Acesso
}

// EnviarPorEmail manda a cada pessoa o que ela ainda não recebeu, no máximo um e-mail por dia para cada loja.
// Roda de tempos em tempos, e pode rodar em mais de uma API ao mesmo tempo. Devolve quantos e-mails saíram.
func (a *Avisos) EnviarPorEmail(ctx context.Context, c Correio, site string) (enviados int, err error) {
	linhas, err := a.db.Query(ctx, `SELECT id, slug, nome, ativa FROM lojas ORDER BY id`)
	if err != nil {
		return 0, err
	}
	type destino struct {
		contas.Acesso
		ativa bool
	}
	lojas, err := pgx.CollectRows(linhas, func(l pgx.CollectableRow) (x destino, err error) {
		return x, l.Scan(&x.ID, &x.Slug, &x.Nome, &x.ativa)
	})
	if err != nil {
		return 0, err
	}
	var erros []error
	for _, l := range lojas {
		avisar := a.daLoja
		if !l.ativa {
			avisar = a.daModeracao // é por ela que a loja sabe por que saiu do ar
		}
		todos, err := avisar(ctx, l.ID)
		if err != nil {
			erros = append(erros, err) // uma loja com problema não segura as outras
			continue
		}
		if !slices.ContainsFunc(todos, func(x Aviso) bool { return len(x.chaves()) > 0 }) {
			continue
		}
		pessoas, err := a.pessoas(ctx, l.Acesso)
		if err != nil {
			erros = append(erros, err)
			continue
		}
		for _, p := range pessoas {
			foi, err := a.enviar(ctx, c, site, p, doPublico(todos, p.acesso))
			if foi {
				enviados++
			}
			if errors.Is(err, correio.ErrForaDoAr) || ctx.Err() != nil {
				return enviados, errors.Join(append(erros, err)...)
			}
			if err != nil {
				erros = append(erros, fmt.Errorf("loja %s, pessoa %s: %w", l.ID, p.ID, err))
			}
		}
	}
	return enviados, errors.Join(erros...)
}

// pessoas devolve o dono e a equipe. Quem nunca entrou fica de fora: o e-mail do convite ainda não foi confirmado.
func (a *Avisos) pessoas(ctx context.Context, l contas.Acesso) ([]pessoa, error) {
	linhas, err := a.db.Query(ctx, `
		SELECT u.id, u.nome, u.email, e.owner_id = u.id, COALESCE(lu.permissoes, '{}')
		FROM lojas l JOIN empresas e ON e.id = l.empresa_id
		JOIN usuarios u ON u.ativo AND u.primeiro_acesso_em IS NOT NULL
		LEFT JOIN loja_usuarios lu ON lu.loja_id = l.id AND lu.usuario_id = u.id AND NOT lu.bloqueado
		WHERE l.id = $1 AND (e.owner_id = u.id OR lu.usuario_id IS NOT NULL) ORDER BY u.id`, l.ID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(linhas, func(r pgx.CollectableRow) (p pessoa, err error) {
		p.acesso = l
		return p, r.Scan(&p.ID, &p.Nome, &p.Email, &p.acesso.Dono, &p.acesso.Permissoes)
	})
}

func (x Aviso) chaves() []string {
	if x.vencendo == nil {
		if x.chave == "" {
			return nil
		}
		return []string{x.chave}
	}
	r := make([]string, len(x.vencendo))
	for i, p := range x.vencendo {
		r[i] = chaveDoProduto(p)
	}
	return r
}

func chaveDoProduto(p produtos.Vencendo) string { return "produto:" + p.ID + ":" + p.Ate }

// enviar grava antes de mandar e só confirma depois: se o envio falhar, a próxima rodada tenta de novo.
func (a *Avisos) enviar(ctx context.Context, c Correio, site string, p pessoa, lista []Aviso) (foi bool, err error) {
	err = pgx.BeginFunc(ctx, a.db, func(tx pgx.Tx) error {
		var livre bool
		if err := tx.QueryRow(ctx, `SELECT pg_try_advisory_xact_lock(hashtextextended('avisos:' || $1 || $2, 0))`, p.acesso.ID, p.ID).Scan(&livre); err != nil || !livre {
			return err // se não está livre, outra API já cuida
		}
		var hoje bool
		var recebidos []string
		if err := tx.QueryRow(ctx, `
			SELECT COALESCE(bool_or((enviado_em AT TIME ZONE 'America/Sao_Paulo')::date = `+database.Hoje+`), false), COALESCE(array_agg(chave), '{}')
			FROM avisos_por_email WHERE loja_id = $1 AND usuario_id = $2`, p.acesso.ID, p.ID).Scan(&hoje, &recebidos); err != nil || hoje {
			return err
		}
		novos := naoRecebidos(lista, recebidos)
		if len(novos) == 0 {
			return nil
		}
		chaves := []string{}
		for _, x := range novos {
			chaves = append(chaves, x.chaves()...)
		}
		if _, err := tx.Exec(ctx, `INSERT INTO avisos_por_email (loja_id, usuario_id, chave) SELECT $1, $2, unnest($3::text[])`, p.acesso.ID, p.ID, chaves); err != nil {
			return err
		}
		m, err := escrever(site, p, novos)
		if err != nil {
			return err
		}
		if err := c.Enviar(ctx, m); err != nil {
			return err
		}
		foi = true
		return nil
	})
	return foi, err
}

func naoRecebidos(lista []Aviso, recebidos []string) (novos []Aviso) {
	for _, x := range lista {
		if x.vencendo != nil {
			// Só os produtos de que a pessoa ainda não sabe.
			faltam := slices.DeleteFunc(slices.Clone(x.vencendo), func(p produtos.Vencendo) bool { return slices.Contains(recebidos, chaveDoProduto(p)) })
			if len(faltam) > 0 {
				novos = append(novos, dosProdutos(faltam))
			}
			continue
		}
		if x.chave != "" && !slices.Contains(recebidos, x.chave) {
			novos = append(novos, x)
		}
	}
	return novos
}

func escrever(site string, p pessoa, lista []Aviso) (correio.Mensagem, error) {
	assunto := p.acesso.Nome + ": " + lista[0].Titulo
	if n := len(lista) - 1; n > 0 {
		assunto += " e mais " + contar(n, "aviso", "avisos")
	}
	nome, _, _ := strings.Cut(p.Nome, " ")
	carta := correio.Carta{
		Saudacao: "Olá, " + nome + ".",
		Rodape:   "Você recebe estes avisos porque faz parte da loja " + p.acesso.Nome + " na Konki.",
	}
	for _, x := range lista {
		link := fmt.Sprintf("%s/painel/%s/%s", strings.TrimRight(site, "/"), p.acesso.Slug, x.Caminho)
		carta.Blocos = append(carta.Blocos, correio.Bloco{Titulo: x.Titulo, Texto: x.Texto, Link: link})
	}
	return carta.Escrever(p.Nome, p.Email, assunto)
}
