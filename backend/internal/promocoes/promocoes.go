// Package promocoes cuida dos descontos que cada loja dá por um período.
// O preço com desconto é calculado no banco, na view precos_em_promocao, e a vitrine só o lê.
package promocoes

import (
	"context"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"konkilojaslocais/backend/internal/auditoria"
	"konkilojaslocais/backend/internal/database"
	"konkilojaslocais/backend/internal/regras"
	"konkilojaslocais/backend/internal/slug"
)

const (
	maximoProdutos = 200
	porBusca       = 30
)

// Campos que a loja preenche. As datas, como 2026-12-31, estão incluídas no período.
type Campos struct {
	Nome string `json:"nome"`
	Tipo string `json:"tipo"` // "percentual" ou "valor"
	// Porcentagem inteira, ou centavos.
	Quanto  int64  `json:"quanto"`
	Alcance string `json:"alcance"` // "loja", "categorias" ou "produtos"
	// Ids. Só valem os do alcance escolhido.
	Categorias    []string `json:"categorias"`
	Subcategorias []string `json:"subcategorias"`
	Produtos      []string `json:"produtos"`
	Inicio        string   `json:"inicio"`
	Fim           string   `json:"fim"`
}

func (c *Campos) conferir() error {
	c.Nome = strings.Join(strings.Fields(c.Nome), " ")
	switch {
	case c.Nome == "" || utf8.RuneCountInString(c.Nome) > 60:
		return regras.Recusa("Informe o nome, com até 60 letras.")
	case c.Tipo != "percentual" && c.Tipo != "valor":
		return regras.Recusa("Escolha se o desconto é em porcentagem ou em reais.")
	case c.Tipo == "percentual" && (c.Quanto < 1 || c.Quanto > 99):
		return regras.Recusa("O desconto deve ficar entre 1% e 99%.")
	case c.Tipo == "valor" && (c.Quanto < 1 || c.Quanto > 100_000_000):
		return regras.Recusa("O desconto deve ficar entre R$ 0,01 e R$ 1.000.000.")
	}
	switch c.Alcance {
	case "loja":
		c.Categorias, c.Subcategorias, c.Produtos = nil, nil, nil
	case "categorias":
		c.Produtos = nil
		if len(c.Categorias)+len(c.Subcategorias) == 0 {
			return regras.Recusa("Escolha pelo menos uma categoria.")
		}
	case "produtos":
		c.Categorias, c.Subcategorias = nil, nil
		if len(c.Produtos) == 0 {
			return regras.Recusa("Escolha pelo menos um produto.")
		}
	default:
		return regras.Recusa("Escolha onde a promoção vale.")
	}
	for _, lista := range []*[]string{&c.Categorias, &c.Subcategorias, &c.Produtos} {
		*lista = append([]string{}, *lista...) // nunca nulo no JSON
		slices.Sort(*lista)
		*lista = slices.Compact(*lista)
	}
	if len(c.Produtos) > maximoProdutos {
		return regras.Recusa("Escolha até 200 produtos. Para mais, use as categorias ou a loja toda.")
	}
	inicio, erroInicio := time.Parse(time.DateOnly, c.Inicio)
	fim, erroFim := time.Parse(time.DateOnly, c.Fim)
	switch {
	case erroInicio != nil || erroFim != nil:
		return regras.Recusa("Informe as datas de início e de fim.")
	case fim.Before(inicio):
		return regras.Recusa("O fim não pode ser antes do início.")
	case fim.After(inicio.AddDate(1, 0, 0)):
		return regras.Recusa("A promoção pode durar até um ano.")
	}
	return nil
}

// Produto escolhido um a um, ou oferecido para escolher.
type Produto struct {
	ID              string `json:"id"`
	Nome            string `json:"nome"`
	PrecoCentavos   *int64 `json:"precoCentavos"`
	Publicado       bool   `json:"publicado"`
	AceitaPromocao  bool   `json:"aceitaPromocao"`
	PrecoNaPromocao *int64 `json:"precoNaPromocao"` // nulo se fica de fora
}

type Promocao struct {
	ID string `json:"id"`
	Campos
	Ativa    bool   `json:"ativa"`
	Situacao string `json:"situacao"` // "noAr", "agendada", "pausada" ou "encerrada"
	// Como "Feminino" e "Infantil: Meninas". Vazio nos outros alcances.
	Onde []string `json:"onde"`
	// Os escolhidos um a um.
	Escolhidos []Produto `json:"escolhidos"`
	Entram     int       `json:"entram"`
	NaoAceitam int       `json:"naoAceitam"` // o cadastro do produto recusa promoções
	SemPreco   int       `json:"semPreco"`   // sem preço, ou o desconto não deixa nenhum
}

type Lista struct {
	// Zero se o plano não inclui promoções. Nulo sem licença.
	Limite    *int       `json:"limite"`
	EmUso     int        `json:"emUso"` // sem contar as encerradas
	Promocoes []Promocao `json:"promocoes"`
}

type Promocoes struct{ db *pgxpool.Pool }

func Novas(db *pgxpool.Pool) *Promocoes { return &Promocoes{db} }

const (
	usoDaLoja = `
		SELECT (SELECT pl.limite_promocoes FROM licencas li JOIN planos pl ON pl.id = li.plano_id
				WHERE li.loja_id = $1 AND ` + database.Hoje + ` BETWEEN li.inicio AND li.fim + li.dias_tolerancia
				ORDER BY li.inicio DESC LIMIT 1),
			(SELECT count(*) FROM promocoes WHERE loja_id = $1 AND fim >= ` + database.Hoje + `)`

	campos = `r.nome, r.tipo, r.quanto, r.alcance,
		ARRAY(SELECT categoria_id::text FROM promocao_categorias WHERE promocao_id = r.id ORDER BY 1),
		ARRAY(SELECT subcategoria_id::text FROM promocao_subcategorias WHERE promocao_id = r.id ORDER BY 1),
		ARRAY(SELECT produto_id::text FROM promocao_produtos WHERE promocao_id = r.id ORDER BY 1),
		r.inicio::text, r.fim::text`

	publicado = `COALESCE(p.publicado_ate >= ` + database.Hoje + `, false)`
)

func (c *Campos) destinos() []any {
	return []any{&c.Nome, &c.Tipo, &c.Quanto, &c.Alcance, &c.Categorias, &c.Subcategorias, &c.Produtos, &c.Inicio, &c.Fim}
}

// Listar traz primeiro as que valem ou vão valer, e por último as encerradas.
func (p *Promocoes) Listar(ctx context.Context, loja string) (l Lista, err error) {
	if err := p.db.QueryRow(ctx, usoDaLoja, loja).Scan(&l.Limite, &l.EmUso); err != nil {
		return l, err
	}
	linhas, err := p.db.Query(ctx, `
		SELECT r.id, `+campos+`, r.ativa,
			CASE WHEN r.fim < `+database.Hoje+` THEN 'encerrada' WHEN NOT r.ativa THEN 'pausada'
				WHEN r.inicio > `+database.Hoje+` THEN 'agendada' ELSE 'noAr' END,
			ARRAY(SELECT x.nome FROM (
				SELECT c.ordem, 0 AS sub, c.nome FROM promocao_categorias x JOIN categorias c ON c.id = x.categoria_id WHERE x.promocao_id = r.id
				UNION ALL SELECT c.ordem, 1 + s.ordem, c.nome || ': ' || s.nome FROM promocao_subcategorias x
					JOIN subcategorias s ON s.id = x.subcategoria_id JOIN categorias c ON c.id = s.categoria_id WHERE x.promocao_id = r.id
			) x ORDER BY x.ordem, x.sub, x.nome),
			(SELECT COALESCE(jsonb_agg(jsonb_build_object('id', p.id, 'nome', p.nome, 'precoCentavos', p.preco_centavos, 'publicado', `+publicado+`,
					'aceitaPromocao', p.aceita_promocao, 'precoNaPromocao', CASE WHEN p.aceita_promocao THEN d.preco_centavos END) ORDER BY lower(p.nome), p.id), '[]')
				FROM promocao_produtos x JOIN produtos p ON p.id = x.produto_id JOIN produtos_da_promocao d ON d.promocao_id = r.id AND d.produto_id = p.id
				WHERE x.promocao_id = r.id),
			n.entram, n.nao_aceitam, n.sem_preco
		FROM promocoes r, LATERAL (
			SELECT count(*) FILTER (WHERE d.aceita_promocao AND d.preco_centavos IS NOT NULL) AS entram,
				count(*) FILTER (WHERE NOT d.aceita_promocao) AS nao_aceitam,
				count(*) FILTER (WHERE d.aceita_promocao AND d.preco_centavos IS NULL) AS sem_preco
			FROM produtos_da_promocao d WHERE d.promocao_id = r.id) n
		WHERE r.loja_id = $1
		ORDER BY r.fim < `+database.Hoje+`, CASE WHEN r.fim < `+database.Hoje+` THEN -(r.fim - date '2000-01-01') ELSE r.fim - date '2000-01-01' END, r.id`, loja)
	if err != nil {
		return l, err
	}
	l.Promocoes, err = pgx.CollectRows(linhas, func(x pgx.CollectableRow) (r Promocao, err error) {
		destinos := append([]any{&r.ID}, r.destinos()...)
		return r, x.Scan(append(destinos, &r.Ativa, &r.Situacao, &r.Onde, &r.Escolhidos, &r.Entram, &r.NaoAceitam, &r.SemPreco)...)
	})
	return l, err
}

type Subcategoria struct {
	ID       string `json:"id"`
	Nome     string `json:"nome"`
	Produtos int    `json:"produtos"`
}

type Categoria struct {
	Subcategoria
	Subcategorias []Subcategoria `json:"subcategorias"`
}

// Categorias em que a loja tem produtos, mais as que alguma promoção dela já usa.
func (p *Promocoes) Categorias(ctx context.Context, loja string) ([]Categoria, error) {
	linhas, err := p.db.Query(ctx, `
		SELECT c.id, c.nome, sum(s.n)::int, jsonb_agg(jsonb_build_object('id', s.id, 'nome', s.nome, 'produtos', s.n) ORDER BY s.ordem, s.nome)
		FROM categorias c JOIN (
			SELECT s.id, s.nome, s.ordem, s.categoria_id, count(p.id) AS n FROM subcategorias s
			LEFT JOIN produtos p ON p.subcategoria_id = s.id AND p.loja_id = $1
			WHERE p.id IS NOT NULL
				OR EXISTS (SELECT 1 FROM promocao_subcategorias x JOIN promocoes r ON r.id = x.promocao_id WHERE x.subcategoria_id = s.id AND r.loja_id = $1)
				OR EXISTS (SELECT 1 FROM promocao_categorias x JOIN promocoes r ON r.id = x.promocao_id WHERE x.categoria_id = s.categoria_id AND r.loja_id = $1)
			GROUP BY s.id) s ON s.categoria_id = c.id
		GROUP BY c.id ORDER BY c.ordem, c.nome`, loja)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(linhas, func(l pgx.CollectableRow) (c Categoria, err error) {
		return c, l.Scan(&c.ID, &c.Nome, &c.Produtos, &c.Subcategorias)
	})
}

// Produtos que a loja pode escolher: os que têm preço. Traz os 30 primeiros que combinam com a busca.
func (p *Promocoes) Produtos(ctx context.Context, loja, busca string) ([]Produto, error) {
	// Só sobram letras, números e espaços: nada que o LIKE interprete.
	termos := []string{}
	for _, t := range strings.FieldsFunc(slug.Criar(busca), func(r rune) bool { return r == '-' }) {
		termos = append(termos, "%"+t+"%")
	}
	linhas, err := p.db.Query(ctx, `
		SELECT p.id, p.nome, p.preco_centavos, `+publicado+`, p.aceita_promocao, NULL::bigint FROM produtos p
		WHERE p.loja_id = $1 AND p.preco_centavos IS NOT NULL AND p.busca LIKE ALL ($2::text[])
		ORDER BY `+publicado+` DESC, lower(p.nome), p.id LIMIT $3`, loja, termos, porBusca)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(linhas, pgx.RowToStructByPos[Produto])
}

// conferirVaga é chamada com a loja travada: duas promoções ao mesmo tempo não podem passar do limite.
func conferirVaga(ctx context.Context, tx pgx.Tx, loja string) error {
	var limite *int
	var emUso int
	if err := tx.QueryRow(ctx, usoDaLoja, loja).Scan(&limite, &emUso); err != nil {
		return err
	}
	switch {
	case limite == nil:
		return regras.Recusa("A loja está sem licença. Para criar promoções, fale com a plataforma.")
	case *limite == 0:
		return regras.Recusa("O plano da loja não inclui promoções.")
	case emUso >= *limite:
		return regras.Recusa("A loja chegou ao limite de promoções do plano. Exclua uma ou espere o fim dela.")
	}
	return nil
}

func travarLoja(ctx context.Context, tx pgx.Tx, loja string) error {
	_, err := tx.Exec(ctx, `SELECT 1 FROM lojas WHERE id = $1 FOR NO KEY UPDATE`, loja)
	return err
}

// gravarAlcance troca o que a promoção alcança e recusa o que não existe ou é de outra loja.
func gravarAlcance(ctx context.Context, tx pgx.Tx, loja, id string, c Campos) error {
	for _, x := range []struct {
		apagar, gravar string
		ids            []string
		args           []any
	}{
		{`DELETE FROM promocao_categorias WHERE promocao_id = $1`,
			`INSERT INTO promocao_categorias SELECT $1, id FROM categorias WHERE id::text = ANY ($2)`, c.Categorias, nil},
		{`DELETE FROM promocao_subcategorias WHERE promocao_id = $1`,
			`INSERT INTO promocao_subcategorias SELECT $1, id FROM subcategorias WHERE id::text = ANY ($2)`, c.Subcategorias, nil},
		{`DELETE FROM promocao_produtos WHERE promocao_id = $1`,
			`INSERT INTO promocao_produtos SELECT $1, id FROM produtos WHERE id::text = ANY ($2) AND loja_id = $3`, c.Produtos, []any{loja}},
	} {
		if _, err := tx.Exec(ctx, x.apagar, id); err != nil {
			return err
		}
		t, err := tx.Exec(ctx, x.gravar, append([]any{id, x.ids}, x.args...)...)
		if err != nil {
			return err
		}
		if int(t.RowsAffected()) != len(x.ids) {
			return regras.Recusa("Alguma categoria ou produto escolhido não existe mais. Recarregue a página.")
		}
	}
	var entra bool
	if err := tx.QueryRow(ctx, `
		SELECT EXISTS (SELECT 1 FROM produtos_da_promocao WHERE promocao_id = $1 AND aceita_promocao AND preco_centavos IS NOT NULL)`, id).Scan(&entra); err != nil {
		return err
	}
	if !entra {
		return regras.Recusa("Nenhum produto entraria nesta promoção. Ele precisa ter preço maior que o desconto e aceitar promoções no cadastro.")
	}
	return nil
}

func conferirFim(ctx context.Context, tx pgx.Tx, fim string) error {
	var passou bool
	if err := tx.QueryRow(ctx, `SELECT $1::date < `+database.Hoje, fim).Scan(&passou); err != nil {
		return err
	}
	if passou {
		return regras.Recusa("O fim da promoção já passou.")
	}
	return nil
}

// Criar já deixa a promoção valendo no período.
func (p *Promocoes) Criar(ctx context.Context, ator, loja string, c Campos) (id string, err error) {
	if err := c.conferir(); err != nil {
		return "", err
	}
	err = pgx.BeginFunc(ctx, p.db, func(tx pgx.Tx) error {
		if err := travarLoja(ctx, tx, loja); err != nil {
			return err
		}
		if err := conferirVaga(ctx, tx, loja); err != nil {
			return err
		}
		if err := conferirFim(ctx, tx, c.Fim); err != nil {
			return err
		}
		if err := tx.QueryRow(ctx, `
			INSERT INTO promocoes (loja_id, nome, tipo, quanto, alcance, inicio, fim) VALUES ($1, $2, $3, $4, $5, $6::date, $7::date) RETURNING id`,
			loja, c.Nome, c.Tipo, c.Quanto, c.Alcance, c.Inicio, c.Fim).Scan(&id); err != nil {
			return err
		}
		if err := gravarAlcance(ctx, tx, loja, id, c); err != nil {
			return err
		}
		return auditoria.Registrar(ctx, tx, auditoria.Registro{Usuario: ator, Loja: loja, Acao: "promocao.criou", Alvo: id, Para: c})
	})
	return id, database.Traduzir(err, "", "")
}

// travar segura a loja e lê a promoção, que precisa ser dela.
func travar(ctx context.Context, tx pgx.Tx, loja, id string) (c Campos, ativa, encerrada bool, err error) {
	if err := travarLoja(ctx, tx, loja); err != nil {
		return c, false, false, err
	}
	err = tx.QueryRow(ctx, `SELECT `+campos+`, r.ativa, r.fim < `+database.Hoje+` FROM promocoes r WHERE r.loja_id = $1 AND r.id::text = $2`, loja, id).
		Scan(append(c.destinos(), &ativa, &encerrada)...)
	return c, ativa, encerrada, err
}

// Mudar vale na hora. Dar um novo período a uma encerrada ocupa uma vaga do plano.
func (p *Promocoes) Mudar(ctx context.Context, ator, loja, id string, c Campos) error {
	if err := c.conferir(); err != nil {
		return err
	}
	err := pgx.BeginFunc(ctx, p.db, func(tx pgx.Tx) error {
		de, _, encerrada, err := travar(ctx, tx, loja, id)
		if err != nil {
			return err
		}
		antes, depois, err := auditoria.Diferencas(de, c)
		if err != nil || len(depois) == 0 {
			return err
		}
		if err := conferirFim(ctx, tx, c.Fim); err != nil {
			return err
		}
		if encerrada {
			if err := conferirVaga(ctx, tx, loja); err != nil {
				return err
			}
		}
		if _, err := tx.Exec(ctx, `
			UPDATE promocoes SET nome = $2, tipo = $3, quanto = $4, alcance = $5, inicio = $6::date, fim = $7::date WHERE id = $1`,
			id, c.Nome, c.Tipo, c.Quanto, c.Alcance, c.Inicio, c.Fim); err != nil {
			return err
		}
		if err := gravarAlcance(ctx, tx, loja, id, c); err != nil {
			return err
		}
		return auditoria.Registrar(ctx, tx, auditoria.Registro{Usuario: ator, Loja: loja, Acao: "promocao.mudou", Alvo: id, De: antes, Para: depois})
	})
	return database.Traduzir(err, "", "")
}

// Ligar ou pausar vale na hora. Pausada, ela continua ocupando a vaga.
func (p *Promocoes) Ligar(ctx context.Context, ator, loja, id string, ativa bool) error {
	err := pgx.BeginFunc(ctx, p.db, func(tx pgx.Tx) error {
		_, antes, _, err := travar(ctx, tx, loja, id)
		if err != nil || antes == ativa {
			return err
		}
		if _, err := tx.Exec(ctx, `UPDATE promocoes SET ativa = $2 WHERE id = $1`, id, ativa); err != nil {
			return err
		}
		return auditoria.Registrar(ctx, tx, auditoria.Registro{Usuario: ator, Loja: loja, Acao: "promocao.mudou", Alvo: id,
			De: map[string]any{"ativa": antes}, Para: map[string]any{"ativa": ativa}})
	})
	return database.Traduzir(err, "", "")
}

func (p *Promocoes) Excluir(ctx context.Context, ator, loja, id string) error {
	err := pgx.BeginFunc(ctx, p.db, func(tx pgx.Tx) error {
		de, _, _, err := travar(ctx, tx, loja, id)
		if err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `DELETE FROM promocoes WHERE id = $1`, id); err != nil {
			return err
		}
		return auditoria.Registrar(ctx, tx, auditoria.Registro{Usuario: ator, Loja: loja, Acao: "promocao.excluiu", Alvo: id, De: de})
	})
	return database.Traduzir(err, "", "")
}
