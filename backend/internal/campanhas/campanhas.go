// Package campanhas cuida das campanhas das lojas e das do site.
// As do site são lançadas pela plataforma, e cada loja decide se participa e com quais produtos.
package campanhas

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"konkilojaslocais/backend/internal/auditoria"
	"konkilojaslocais/backend/internal/database"
	"konkilojaslocais/backend/internal/descontos"
	"konkilojaslocais/backend/internal/regras"
	"konkilojaslocais/backend/internal/slug"
)

const (
	maximoProdutos   = 200
	maximoPorLoja    = 100
	maximoNaConsulta = 200
)

type Campos struct {
	Titulo string `json:"titulo"`
	Texto  string `json:"texto"`
	descontos.Periodo
	// Só nas da loja: ids dos produtos dela.
	Produtos []string `json:"produtos,omitempty"`
	// Só nas do site.
	Espaco        string `json:"espaco,omitempty"` // "inicio-topo", "inicio-meio" ou "busca"
	MaximoPorLoja int    `json:"maximoPorLoja,omitempty"`
}

// conferir recusa o que está errado e esvazia o que não cabe ao tipo de campanha.
func (c *Campos) conferir(doSite bool) error {
	c.Titulo, c.Texto = strings.Join(strings.Fields(c.Titulo), " "), strings.Join(strings.Fields(c.Texto), " ")
	switch {
	case c.Titulo == "" || utf8.RuneCountInString(c.Titulo) > 60:
		return regras.Recusa("Informe o título, com até 60 letras.")
	case utf8.RuneCountInString(c.Texto) > 120:
		return regras.Recusa("O texto pode ter até 120 letras.")
	}
	if doSite {
		c.Produtos = nil
		switch {
		case !slices.Contains([]string{"inicio-topo", "inicio-meio", "busca"}, c.Espaco):
			return regras.Recusa("Escolha onde a campanha aparece.")
		case c.MaximoPorLoja < 1 || c.MaximoPorLoja > maximoPorLoja:
			return regras.Recusa("O máximo de produtos por loja deve ficar entre 1 e 100.")
		}
	} else {
		c.Espaco, c.MaximoPorLoja = "", 0
		c.Produtos = semRepetir(c.Produtos)
		switch {
		case len(c.Produtos) == 0:
			return regras.Recusa("Escolha pelo menos um produto.")
		case len(c.Produtos) > maximoProdutos:
			return regras.Recusa("Escolha até 200 produtos.")
		}
	}
	return c.ConferirPeriodo()
}

func semRepetir(ids []string) []string {
	ids = append([]string{}, ids...)
	slices.Sort(ids)
	return slices.Compact(ids)
}

type Campanha struct {
	ID   string `json:"id"`
	Slug string `json:"slug"`
	Campos
	Ativa    bool   `json:"ativa"`
	Situacao string `json:"situacao"` // "noAr", "agendada", "pausada" ou "encerrada"
	// Produtos da loja que olha. Vazio para a plataforma.
	Escolhidos []descontos.Produto `json:"escolhidos"`
}

// DoSite é uma campanha do site, como uma loja a vê.
type DoSite struct {
	Campanha
	// Nulo se a loja ainda não respondeu.
	Participa *bool `json:"participa"`
}

type Lista struct {
	// Zero se o plano não inclui campanhas próprias. Nulo sem licença.
	Limite    *int       `json:"limite"`
	EmUso     int        `json:"emUso"` // só as próprias, sem contar as encerradas
	Campanhas []Campanha `json:"campanhas"`
	DoSite    []DoSite   `json:"doSite"`
}

type Participante struct {
	Nome     string   `json:"nome"`
	Produtos []string `json:"produtos"`
}

// NaPlataforma é uma campanha do site, como a plataforma a vê.
type NaPlataforma struct {
	Campanha
	Lojas []Participante `json:"lojas"`
}

// DaLoja é uma campanha de uma loja, para a plataforma consultar.
type DaLoja struct {
	Loja     string `json:"loja"`
	Titulo   string `json:"titulo"`
	Inicio   string `json:"inicio"`
	Fim      string `json:"fim"`
	Produtos int    `json:"produtos"`
	Situacao string `json:"situacao"`
}

type Consulta struct {
	DoSite   []NaPlataforma `json:"doSite"`
	DasLojas []DaLoja       `json:"dasLojas"` // sem as encerradas, até 200
}

type Campanhas struct{ db *pgxpool.Pool }

func Novas(db *pgxpool.Pool) *Campanhas { return &Campanhas{db} }

const (
	campos = `r.titulo, r.texto, r.inicio::text, r.fim::text, COALESCE(r.espaco, ''), COALESCE(r.maximo_por_loja, 0)`

	// $1 é a loja que olha, ou vazio para a plataforma.
	colunas = `r.id, r.slug, ` + campos + `, r.ativa, ` + descontos.SituacaoNoPeriodo + `,
		(SELECT COALESCE(jsonb_agg(` + descontos.ProdutoJSON + ` ORDER BY lower(p.nome), p.id), '[]')
			FROM campanha_produtos x JOIN produtos p ON p.id = x.produto_id WHERE x.campanha_id = r.id AND p.loja_id::text = $1)`

	indicou = `EXISTS (SELECT 1 FROM campanha_produtos x JOIN produtos p ON p.id = x.produto_id WHERE x.campanha_id = r.id AND p.loja_id::text = $1)`
	recusou = `EXISTS (SELECT 1 FROM campanha_recusas x WHERE x.campanha_id = r.id AND x.loja_id::text = $1)`

	usoDaLoja = `SELECT limite_de_campanhas($1), (SELECT count(*) FROM campanhas WHERE loja_id = $1 AND fim >= ` + database.Hoje + `)`
)

func (c *Campos) destinos() []any {
	return []any{&c.Titulo, &c.Texto, &c.Inicio, &c.Fim, &c.Espaco, &c.MaximoPorLoja}
}

func (c *Campanha) destinosDaLista() []any {
	return append(append([]any{&c.ID, &c.Slug}, c.destinos()...), &c.Ativa, &c.Situacao, &c.Escolhidos)
}

// Listar traz as campanhas da loja e as do site de que ela pode participar, ou já participa.
func (c *Campanhas) Listar(ctx context.Context, loja string) (l Lista, err error) {
	if err := c.db.QueryRow(ctx, usoDaLoja, loja).Scan(&l.Limite, &l.EmUso); err != nil {
		return l, err
	}
	linhas, err := c.db.Query(ctx, `SELECT `+colunas+` FROM campanhas r WHERE r.loja_id::text = $1`+descontos.Ordem, loja)
	if err != nil {
		return l, err
	}
	if l.Campanhas, err = pgx.CollectRows(linhas, func(x pgx.CollectableRow) (r Campanha, err error) {
		return r, x.Scan(r.destinosDaLista()...)
	}); err != nil {
		return l, err
	}
	linhas, err = c.db.Query(ctx, `
		SELECT `+colunas+`, CASE WHEN `+indicou+` THEN true WHEN `+recusou+` THEN false END FROM campanhas r
		WHERE r.loja_id IS NULL AND r.fim >= `+database.Hoje+` AND (r.ativa OR `+indicou+`)`+descontos.Ordem, loja)
	if err != nil {
		return l, err
	}
	l.DoSite, err = pgx.CollectRows(linhas, func(x pgx.CollectableRow) (r DoSite, err error) {
		return r, x.Scan(append(r.destinosDaLista(), &r.Participa)...)
	})
	return l, err
}

// Consultar traz, para a plataforma, as campanhas do site com quem participa e as das lojas.
func (c *Campanhas) Consultar(ctx context.Context) (q Consulta, err error) {
	linhas, err := c.db.Query(ctx, `
		SELECT `+colunas+`, (SELECT COALESCE(jsonb_agg(jsonb_build_object('nome', y.nome, 'produtos', y.produtos) ORDER BY lower(y.nome), y.id), '[]') FROM (
			SELECT l.id, l.nome, jsonb_agg(p.nome ORDER BY lower(p.nome), p.id) AS produtos
			FROM campanha_produtos x JOIN produtos p ON p.id = x.produto_id JOIN lojas l ON l.id = p.loja_id
			WHERE x.campanha_id = r.id GROUP BY l.id) y)
		FROM campanhas r WHERE r.loja_id IS NULL`+descontos.Ordem, "")
	if err != nil {
		return q, err
	}
	if q.DoSite, err = pgx.CollectRows(linhas, func(x pgx.CollectableRow) (r NaPlataforma, err error) {
		return r, x.Scan(append(r.destinosDaLista(), &r.Lojas)...)
	}); err != nil {
		return q, err
	}
	linhas, err = c.db.Query(ctx, `
		SELECT l.nome, r.titulo, r.inicio::text, r.fim::text, (SELECT count(*) FROM campanha_produtos x WHERE x.campanha_id = r.id), `+descontos.SituacaoNoPeriodo+`
		FROM campanhas r JOIN lojas l ON l.id = r.loja_id WHERE r.fim >= `+database.Hoje+descontos.Ordem+`LIMIT $1`, maximoNaConsulta)
	if err != nil {
		return q, err
	}
	q.DasLojas, err = pgx.CollectRows(linhas, pgx.RowToStructByPos[DaLoja])
	return q, err
}

// conferirVaga é chamada com a loja travada: duas campanhas ao mesmo tempo não podem passar do limite.
func conferirVaga(ctx context.Context, tx pgx.Tx, loja string) error {
	var limite *int
	var emUso int
	if err := tx.QueryRow(ctx, usoDaLoja, loja).Scan(&limite, &emUso); err != nil {
		return err
	}
	switch {
	case limite == nil:
		return regras.Recusa("A loja está sem licença. Para criar campanhas, fale com a plataforma.")
	case *limite == 0:
		return regras.Recusa("O plano da loja não inclui campanhas próprias.")
	case emUso >= *limite:
		return regras.Recusa("A loja chegou ao limite de campanhas do plano. Exclua uma ou espere o fim dela.")
	}
	return nil
}

// enderecoLivre cria o fim do endereço da página: "verao", ou "verao-2" se já houver outra na loja, ou no site.
func enderecoLivre(ctx context.Context, tx pgx.Tx, loja, id, titulo string) (string, error) {
	base := slug.Criar(titulo)
	if base == "" {
		base = "campanha"
	}
	linhas, err := tx.Query(ctx, `
		SELECT slug FROM campanhas WHERE loja_id IS NOT DISTINCT FROM NULLIF($1, '')::uuid AND id::text <> $2 AND (slug = $3 OR slug LIKE $3 || '-%')`, loja, id, base)
	if err != nil {
		return "", err
	}
	usados, err := pgx.CollectRows(linhas, pgx.RowTo[string])
	if err != nil {
		return "", err
	}
	livre := base
	for n := 2; slices.Contains(usados, livre); n++ {
		livre = fmt.Sprintf("%s-%d", base, n)
	}
	return livre, nil
}

// gravarProdutos troca os produtos desta loja na campanha. Os das outras ficam como estão.
func gravarProdutos(ctx context.Context, tx pgx.Tx, loja, id string, produtos []string) error {
	if _, err := tx.Exec(ctx, `
		DELETE FROM campanha_produtos x USING produtos p WHERE x.campanha_id = $1 AND p.id = x.produto_id AND p.loja_id = $2`, id, loja); err != nil {
		return err
	}
	t, err := tx.Exec(ctx, `INSERT INTO campanha_produtos (campanha_id, produto_id) SELECT $1, id FROM produtos WHERE id::text = ANY ($2) AND loja_id = $3`, id, produtos, loja)
	if err != nil {
		return err
	}
	if int(t.RowsAffected()) != len(produtos) {
		return regras.Recusa("Algum produto escolhido não existe mais. Recarregue a página.")
	}
	return nil
}

func produtosDaLoja(ctx context.Context, tx pgx.Tx, loja, id string) (ids []string, err error) {
	err = tx.QueryRow(ctx, `
		SELECT ARRAY(SELECT x.produto_id::text FROM campanha_produtos x JOIN produtos p ON p.id = x.produto_id
			WHERE x.campanha_id = $1 AND p.loja_id::text = $2 ORDER BY 1)`, id, loja).Scan(&ids)
	return ids, err
}

// As funções abaixo servem à loja e à plataforma. Para a plataforma, a loja vem vazia.

// travar faz as mudanças da mesma loja, ou as do site, esperarem uma pela outra.
func travar(ctx context.Context, tx pgx.Tx, loja string) error {
	if loja != "" {
		return descontos.TravarLoja(ctx, tx, loja)
	}
	_, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended('campanhas do site', 0))`)
	return err
}

// Criar já deixa a campanha valendo no período.
func (c *Campanhas) Criar(ctx context.Context, ator, loja string, x Campos) (id string, err error) {
	if err := x.conferir(loja == ""); err != nil {
		return "", err
	}
	err = pgx.BeginFunc(ctx, c.db, func(tx pgx.Tx) error {
		if err := travar(ctx, tx, loja); err != nil {
			return err
		}
		if loja != "" {
			if err := conferirVaga(ctx, tx, loja); err != nil {
				return err
			}
		}
		if err := x.ConferirFim(ctx, tx); err != nil {
			return err
		}
		endereco, err := enderecoLivre(ctx, tx, loja, "", x.Titulo)
		if err != nil {
			return err
		}
		if err := tx.QueryRow(ctx, `
			INSERT INTO campanhas (loja_id, titulo, slug, texto, inicio, fim, espaco, maximo_por_loja)
			VALUES (NULLIF($1, '')::uuid, $2, $3, $4, $5::date, $6::date, NULLIF($7, ''), NULLIF($8, 0)) RETURNING id`,
			loja, x.Titulo, endereco, x.Texto, x.Inicio, x.Fim, x.Espaco, x.MaximoPorLoja).Scan(&id); err != nil {
			return err
		}
		if loja != "" {
			if err := gravarProdutos(ctx, tx, loja, id, x.Produtos); err != nil {
				return err
			}
		}
		return auditoria.Registrar(ctx, tx, auditoria.Registro{Usuario: ator, Loja: loja, Acao: "campanha.criou", Alvo: id, Para: x})
	})
	return id, database.Traduzir(err, "", "")
}

type atual struct {
	Campos
	ativa, comecou, encerrada bool
}

// abrir trava a campanha, que precisa ser da loja, ou do site se ela vier vazia.
func abrir(ctx context.Context, tx pgx.Tx, loja, id string) (x atual, err error) {
	if err := travar(ctx, tx, loja); err != nil {
		return x, err
	}
	if err := tx.QueryRow(ctx, `
		SELECT `+campos+`, r.ativa, r.inicio <= `+database.Hoje+`, r.fim < `+database.Hoje+` FROM campanhas r
		WHERE r.loja_id IS NOT DISTINCT FROM NULLIF($1, '')::uuid AND r.id::text = $2 FOR UPDATE`, loja, id).
		Scan(append(x.destinos(), &x.ativa, &x.comecou, &x.encerrada)...); err != nil || loja == "" {
		return x, err
	}
	x.Produtos, err = produtosDaLoja(ctx, tx, loja, id)
	return x, err
}

// Mudar vale na hora. Dar um novo período a uma encerrada ocupa uma vaga do plano.
// Diminuir o máximo por loja não tira o que já foi indicado: vale na próxima mudança de cada loja.
func (c *Campanhas) Mudar(ctx context.Context, ator, loja, id string, x Campos) error {
	if err := x.conferir(loja == ""); err != nil {
		return err
	}
	err := pgx.BeginFunc(ctx, c.db, func(tx pgx.Tx) error {
		de, err := abrir(ctx, tx, loja, id)
		if err != nil {
			return err
		}
		antes, depois, err := auditoria.Diferencas(de.Campos, x)
		if err != nil || len(depois) == 0 {
			return err
		}
		if err := x.ConferirFim(ctx, tx); err != nil {
			return err
		}
		if de.encerrada && loja != "" {
			if err := conferirVaga(ctx, tx, loja); err != nil {
				return err
			}
		}
		if !de.comecou && de.Titulo != x.Titulo {
			// Ninguém abriu a página ainda: o endereço pode acompanhar o título.
			endereco, err := enderecoLivre(ctx, tx, loja, id, x.Titulo)
			if err != nil {
				return err
			}
			if _, err := tx.Exec(ctx, `UPDATE campanhas SET slug = $2 WHERE id = $1`, id, endereco); err != nil {
				return err
			}
		}
		if _, err := tx.Exec(ctx, `
			UPDATE campanhas SET titulo = $2, texto = $3, inicio = $4::date, fim = $5::date, espaco = NULLIF($6, ''), maximo_por_loja = NULLIF($7, 0) WHERE id = $1`,
			id, x.Titulo, x.Texto, x.Inicio, x.Fim, x.Espaco, x.MaximoPorLoja); err != nil {
			return err
		}
		if loja != "" {
			if err := gravarProdutos(ctx, tx, loja, id, x.Produtos); err != nil {
				return err
			}
		}
		return auditoria.Registrar(ctx, tx, auditoria.Registro{Usuario: ator, Loja: loja, Acao: "campanha.mudou", Alvo: id, De: antes, Para: depois})
	})
	return database.Traduzir(err, "", "")
}

// Ligar ou pausar vale na hora. Pausada, ela continua ocupando a vaga.
func (c *Campanhas) Ligar(ctx context.Context, ator, loja, id string, ativa bool) error {
	err := pgx.BeginFunc(ctx, c.db, func(tx pgx.Tx) error {
		de, err := abrir(ctx, tx, loja, id)
		if err != nil || de.ativa == ativa {
			return err
		}
		if _, err := tx.Exec(ctx, `UPDATE campanhas SET ativa = $2 WHERE id = $1`, id, ativa); err != nil {
			return err
		}
		return auditoria.Registrar(ctx, tx, auditoria.Registro{Usuario: ator, Loja: loja, Acao: "campanha.mudou", Alvo: id,
			De: map[string]any{"ativa": de.ativa}, Para: map[string]any{"ativa": ativa}})
	})
	return database.Traduzir(err, "", "")
}

// Excluir não mexe nos produtos: eles só deixam de estar na campanha.
func (c *Campanhas) Excluir(ctx context.Context, ator, loja, id string) error {
	err := pgx.BeginFunc(ctx, c.db, func(tx pgx.Tx) error {
		de, err := abrir(ctx, tx, loja, id)
		if err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `DELETE FROM campanhas WHERE id = $1`, id); err != nil {
			return err
		}
		return auditoria.Registrar(ctx, tx, auditoria.Registro{Usuario: ator, Loja: loja, Acao: "campanha.excluiu", Alvo: id, De: de.Campos})
	})
	return database.Traduzir(err, "", "")
}

// Indicar troca os produtos da loja em uma campanha do site. Sem nenhum, a loja não participa.
func (c *Campanhas) Indicar(ctx context.Context, ator, loja, id string, produtos []string) error {
	produtos = semRepetir(produtos)
	err := pgx.BeginFunc(ctx, c.db, func(tx pgx.Tx) error {
		if err := travar(ctx, tx, loja); err != nil {
			return err
		}
		// Travada, o máximo não muda enquanto a loja indica. Lojas diferentes não esperam uma pela outra.
		var titulo string
		var maximo int
		var encerrada bool
		if err := tx.QueryRow(ctx, `
			SELECT id, titulo, maximo_por_loja, fim < `+database.Hoje+` FROM campanhas WHERE id::text = $1 AND loja_id IS NULL FOR SHARE`, id).
			Scan(&id, &titulo, &maximo, &encerrada); err != nil {
			return err
		}
		antes, err := produtosDaLoja(ctx, tx, loja, id)
		if err != nil {
			return err
		}
		switch {
		case len(produtos) > 0 && slices.Equal(antes, produtos):
			return nil
		case len(produtos) > 0 && encerrada:
			return regras.Recusa("Esta campanha já encerrou.")
		case len(produtos) > maximo:
			return regras.Recusa(fmt.Sprintf("Esta campanha aceita até %d produtos por loja.", maximo))
		}
		if err := gravarProdutos(ctx, tx, loja, id, produtos); err != nil {
			return err
		}
		if len(produtos) > 0 {
			_, err = tx.Exec(ctx, `DELETE FROM campanha_recusas WHERE campanha_id = $1 AND loja_id = $2`, id, loja)
		} else {
			t, erro := tx.Exec(ctx, `INSERT INTO campanha_recusas (campanha_id, loja_id) VALUES ($1, $2) ON CONFLICT DO NOTHING`, id, loja)
			if erro == nil && t.RowsAffected() == 0 {
				return nil // já tinha recusado
			}
			err = erro
		}
		if err != nil {
			return err
		}
		return auditoria.Registrar(ctx, tx, auditoria.Registro{Usuario: ator, Loja: loja, Acao: "campanha.indicou", Alvo: id,
			De: map[string]any{"produtos": antes}, Para: map[string]any{"produtos": produtos, "titulo": titulo}})
	})
	return database.Traduzir(err, "", "")
}

// SemResposta é uma campanha do site em que a loja não indicou produtos nem disse que não participa.
type SemResposta struct {
	ID, Titulo, Inicio, Fim string
	MaximoPorLoja           int
}

func (c *Campanhas) SemResposta(ctx context.Context, loja string) ([]SemResposta, error) {
	linhas, err := c.db.Query(ctx, `
		SELECT r.id, r.titulo, r.inicio::text, r.fim::text, r.maximo_por_loja FROM campanhas r
		WHERE r.loja_id IS NULL AND r.ativa AND r.fim >= `+database.Hoje+` AND NOT `+indicou+` AND NOT `+recusou+descontos.Ordem, loja)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(linhas, pgx.RowToStructByPos[SemResposta])
}
