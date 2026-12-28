// Package produtos cuida dos produtos de cada loja. Toda consulta recebe a loja, já conferida por quem chama.
package produtos

import (
	"context"
	"encoding/json"
	"slices"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"konkilojaslocais/backend/internal/auditoria"
	"konkilojaslocais/backend/internal/database"
	"konkilojaslocais/backend/internal/regras"
	"konkilojaslocais/backend/internal/slug"
)

type Produto struct {
	ID   string `json:"id"`
	Slug string `json:"slug"`
	Campos
	Publicacao
	Fotos []Foto `json:"fotos"` // a primeira é a principal
}

// Resumo é o que a lista do painel mostra.
type Resumo struct {
	ID            string `json:"id"`
	Nome          string `json:"nome"`
	Referencia    string `json:"referencia"`
	Subcategoria  string `json:"subcategoria"`
	PrecoCentavos *int64 `json:"precoCentavos"`
	Disponivel    bool   `json:"disponivel"`
	Foto          string `json:"foto"` // a principal, ou vazio
	Publicacao
}

type Pagina struct {
	Total     int      `json:"total"` // com os filtros
	PorPagina int      `json:"porPagina"`
	Produtos  []Resumo `json:"produtos"`
	// Da loja toda, sem os filtros.
	Publicados int  `json:"publicados"`
	Limite     *int `json:"limite"` // nulo sem licença
	Vencendo   int  `json:"vencendo"`
}

type Produtos struct{ db *pgxpool.Pool }

func Novos(db *pgxpool.Pool) *Produtos { return &Produtos{db} }

const PorPagina = 50

type Filtro struct {
	Busca    string // nome, marca ou referência
	Situacao string // "publicados", "vencendo", "encerrados", "rascunhos", "retirados", "indisponiveis" ou vazio
	Pagina   int    // a partir de 1
}

// Listar devolve uma página, dos mais novos aos mais antigos.
func (p *Produtos) Listar(ctx context.Context, loja string, f Filtro) (Pagina, error) {
	pagina := Pagina{PorPagina: PorPagina, Produtos: []Resumo{}}
	var err error
	if pagina.Publicados, pagina.Limite, pagina.Vencendo, err = uso(ctx, p.db, loja); err != nil {
		return pagina, err
	}
	// Só sobram letras, números e espaços: nada que o LIKE interprete.
	termos := []string{}
	for _, t := range strings.Fields(paraBusca(f.Busca)) {
		termos = append(termos, "%"+t+"%")
	}
	const onde = `
		WHERE p.loja_id = $1 AND p.busca LIKE ALL ($2::text[])
		  AND CASE $3 WHEN 'publicados' THEN ` + naVitrine + ` WHEN 'vencendo' THEN ` + vencendo + `
			WHEN 'encerrados' THEN p.publicado_ate IS NOT NULL AND NOT ` + naVitrine + `
			WHEN 'rascunhos' THEN p.publicado_ate IS NULL AND NOT p.retirado
			WHEN 'retirados' THEN p.retirado
			WHEN 'indisponiveis' THEN NOT p.disponivel ELSE true END`
	if err := p.db.QueryRow(ctx, `SELECT count(*) FROM produtos p `+onde, loja, termos, f.Situacao).Scan(&pagina.Total); err != nil {
		return pagina, err
	}
	linhas, err := p.db.Query(ctx, `
		SELECT p.id, p.nome, p.referencia, s.nome, p.preco_centavos, p.disponivel,
			COALESCE((SELECT arquivo FROM produto_imagens i WHERE i.produto_id = p.id ORDER BY i.ordem, i.id LIMIT 1), ''),
			`+naVitrine+`, `+restantes+`, `+vencendo+`, p.retirado
		FROM produtos p JOIN subcategorias s ON s.id = p.subcategoria_id `+onde+`
		ORDER BY p.criado_em DESC, p.id DESC LIMIT $4 OFFSET $5`,
		loja, termos, f.Situacao, PorPagina, (min(max(f.Pagina, 1), 1_000_000)-1)*PorPagina)
	if err != nil {
		return pagina, err
	}
	pagina.Produtos, err = pgx.CollectRows(linhas, pgx.RowToStructByPos[Resumo])
	return pagina, err
}

type consultavel interface {
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

// ler devolve também se o produto já esteve na vitrine alguma vez.
func ler(ctx context.Context, db consultavel, loja, id, trava string) (x Produto, jaPublicado bool, err error) {
	err = db.QueryRow(ctx, `
		SELECT p.id, p.slug, p.nome, p.descricao, p.marca, p.referencia, p.subcategoria_id, p.preco_centavos, p.disponivel, p.aceita_promocao, p.aceita_cupom, p.lancamento,
			ARRAY(SELECT t.nome FROM unnest(p.tags) WITH ORDINALITY u (chave, n) JOIN tags t USING (chave) ORDER BY n),
			p.caracteristicas, p.variacoes, `+naVitrine+`, `+restantes+`, `+vencendo+`, p.retirado, p.publicado_em IS NOT NULL,
			COALESCE((SELECT jsonb_agg(jsonb_build_object('id', i.id, 'arquivo', i.arquivo, 'opcao', i.opcao) ORDER BY i.ordem, i.id)
				FROM produto_imagens i WHERE i.produto_id = p.id), '[]')
		FROM produtos p WHERE p.loja_id = $1 AND p.id::text = $2 `+trava, loja, id).
		Scan(&x.ID, &x.Slug, &x.Nome, &x.Descricao, &x.Marca, &x.Referencia, &x.SubcategoriaID, &x.PrecoCentavos, &x.Disponivel, &x.AceitaPromocao, &x.AceitaCupom, &x.Lancamento,
			&x.Tags, &x.Caracteristicas, &x.Variacoes, &x.Publicado, &x.DiasRestantes, &x.PodeRenovar, &x.Retirado, &jaPublicado, &x.Fotos)
	return x, jaPublicado, err
}

func (p *Produtos) Ver(ctx context.Context, loja, id string) (Produto, error) {
	x, _, err := ler(ctx, p.db, loja, id, "")
	return x, database.Traduzir(err, "", "")
}

// Criar cadastra um rascunho.
func (p *Produtos) Criar(ctx context.Context, ator, loja string, c Campos) (id string, err error) {
	if err := c.conferir(); err != nil {
		return "", err
	}
	err = pgx.BeginFunc(ctx, p.db, func(tx pgx.Tx) error {
		if err := conferirSubcategoria(ctx, tx, c.SubcategoriaID, ""); err != nil {
			return err
		}
		chaves, err := gravarTags(ctx, tx, &c)
		if err != nil {
			return err
		}
		endereco, err := enderecoLivre(ctx, tx, loja, "", c.Nome)
		if err != nil {
			return err
		}
		caracteristicas, variacoes, err := emJSON(c)
		if err != nil {
			return err
		}
		if err := tx.QueryRow(ctx, `
			INSERT INTO produtos (loja_id, slug, nome, descricao, marca, referencia, subcategoria_id, preco_centavos, disponivel,
				tags, caracteristicas, variacoes, busca, aceita_promocao, aceita_cupom, lancamento)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16) RETURNING id`,
			loja, endereco, c.Nome, c.Descricao, c.Marca, c.Referencia, c.SubcategoriaID, c.PrecoCentavos, c.Disponivel,
			chaves, caracteristicas, variacoes, c.busca(), c.AceitaPromocao, c.AceitaCupom, c.Lancamento).Scan(&id); err != nil {
			return err
		}
		return auditoria.Registrar(ctx, tx, auditoria.Registro{Usuario: ator, Loja: loja, Acao: "produto.criou", Alvo: id,
			Para: map[string]any{"nome": c.Nome, "precoCentavos": c.PrecoCentavos}})
	})
	return id, database.Traduzir(err, "", "")
}

// Mudar grava todos os campos. Vale na hora, mesmo para um produto publicado.
func (p *Produtos) Mudar(ctx context.Context, ator, loja, id string, c Campos) error {
	if err := c.conferir(); err != nil {
		return err
	}
	err := pgx.BeginFunc(ctx, p.db, func(tx pgx.Tx) error {
		if err := travarLoja(ctx, tx, loja); err != nil {
			return err
		}
		de, jaPublicado, err := ler(ctx, tx, loja, id, "FOR UPDATE OF p")
		if err != nil {
			return err
		}
		if err := conferirSubcategoria(ctx, tx, c.SubcategoriaID, de.SubcategoriaID); err != nil {
			return err
		}
		chaves, err := gravarTags(ctx, tx, &c)
		if err != nil {
			return err
		}
		antes, depois, err := auditoria.Diferencas(de.Campos, c)
		if err != nil || len(depois) == 0 {
			return err
		}
		// Depois de ir para a vitrine, o endereço fica: alguém pode ter o link.
		endereco := de.Slug
		if !jaPublicado && c.Nome != de.Nome {
			if endereco, err = enderecoLivre(ctx, tx, loja, id, c.Nome); err != nil {
				return err
			}
		}
		caracteristicas, variacoes, err := emJSON(c)
		if err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `
			UPDATE produtos SET slug = $2, nome = $3, descricao = $4, marca = $5, referencia = $6, subcategoria_id = $7,
				preco_centavos = $8, disponivel = $9, tags = $10, caracteristicas = $11, variacoes = $12, busca = $13, aceita_promocao = $14, aceita_cupom = $15, lancamento = $16,
				conferido_em = CASE WHEN $17 THEN NULL ELSE conferido_em END
			WHERE id = $1`, id, endereco, c.Nome, c.Descricao, c.Marca, c.Referencia, c.SubcategoriaID, c.PrecoCentavos,
			c.Disponivel, chaves, caracteristicas, variacoes, c.busca(), c.AceitaPromocao, c.AceitaCupom, c.Lancamento, mudouOTexto(de.Campos, c)); err != nil {
			return err
		}
		// A foto de uma opção que saiu passa a valer para todas.
		if _, err := tx.Exec(ctx, `UPDATE produto_imagens SET opcao = '' WHERE produto_id = $1 AND opcao <> '' AND opcao <> ALL ($2)`, id, c.opcoes()); err != nil {
			return err
		}
		return auditoria.Registrar(ctx, tx, auditoria.Registro{Usuario: ator, Loja: loja, Acao: "produto.mudou", Alvo: id, De: antes, Para: depois})
	})
	return database.Traduzir(err, "", "")
}

// mudouOTexto diz se a moderação precisa olhar o produto de novo.
func mudouOTexto(de, para Campos) bool {
	return de.Nome != para.Nome || de.Descricao != para.Descricao || de.Marca != para.Marca || !slices.Equal(de.Caracteristicas, para.Caracteristicas)
}

// Excluir apaga de vez. Um produto na vitrine só sai por quem pode publicar.
// Devolve as fotos, para quem chama apagar os arquivos.
func (p *Produtos) Excluir(ctx context.Context, ator, loja, id string, podePublicar bool) (fotos []Foto, err error) {
	err = pgx.BeginFunc(ctx, p.db, func(tx pgx.Tx) error {
		x, _, err := ler(ctx, tx, loja, id, "FOR UPDATE OF p")
		if err != nil {
			return err
		}
		fotos = x.Fotos
		if x.Publicado && !podePublicar {
			return regras.Recusa("Este produto está publicado. Só quem pode publicar o exclui.")
		}
		if _, err := tx.Exec(ctx, `DELETE FROM produtos WHERE id = $1`, id); err != nil {
			return err
		}
		return auditoria.Registrar(ctx, tx, auditoria.Registro{Usuario: ator, Loja: loja, Acao: "produto.excluiu", Alvo: id, De: x})
	})
	return fotos, database.Traduzir(err, "", "")
}

func (c Campos) busca() string { return paraBusca(c.Nome + " " + c.Marca + " " + c.Referencia) }

func emJSON(c Campos) (caracteristicas, variacoes []byte, err error) {
	if caracteristicas, err = json.Marshal(c.Caracteristicas); err != nil {
		return nil, nil, err
	}
	variacoes, err = json.Marshal(c.Variacoes)
	return caracteristicas, variacoes, err
}

// conferirSubcategoria aceita as de categorias ligadas, ou a que o produto já tinha.
func conferirSubcategoria(ctx context.Context, tx pgx.Tx, id, atual string) error {
	var serve bool
	if err := tx.QueryRow(ctx, `
		SELECT EXISTS (SELECT 1 FROM subcategorias s JOIN categorias c ON c.id = s.categoria_id
			WHERE s.id::text = $1 AND (c.ativa OR s.id::text = $2))`, id, atual).Scan(&serve); err != nil {
		return err
	}
	if !serve {
		return regras.Recusa("Escolha uma categoria e uma subcategoria da lista.")
	}
	return nil
}

// enderecoLivre cria o fim do endereço da página: "vestido-midi", ou "vestido-midi-2" se já houver outro na loja.
func enderecoLivre(ctx context.Context, tx pgx.Tx, loja, id, nome string) (string, error) {
	base := slug.Criar(nome)
	// Trava a loja: dois produtos iguais ao mesmo tempo não podem ficar com o mesmo endereço.
	if err := travarLoja(ctx, tx, loja); err != nil {
		return "", err
	}
	linhas, err := tx.Query(ctx, `
		SELECT slug FROM produtos WHERE loja_id = $1 AND id::text <> $2 AND (slug = $3 OR slug LIKE $3 || '-%')`, loja, id, base)
	if err != nil {
		return "", err
	}
	usados, err := pgx.CollectRows(linhas, pgx.RowTo[string])
	return slug.Livre(base, usados), err
}

// gravarTags cadastra as novas e troca as digitadas pela grafia em uso. Devolve as chaves, na ordem digitada.
func gravarTags(ctx context.Context, tx pgx.Tx, c *Campos) ([]string, error) {
	chaves, nomes := make([]string, len(c.Tags)), map[string]string{}
	for i, t := range c.Tags {
		chaves[i] = slug.Criar(t)
		nomes[chaves[i]] = t
	}
	// Sempre na mesma ordem, para dois produtos salvos juntos não travarem um ao outro.
	for _, chave := range slices.Sorted(slices.Values(chaves)) {
		// A grafia com acento substitui a sem acento, a menos que a plataforma tenha escolhido.
		if _, err := tx.Exec(ctx, `
			INSERT INTO tags (chave, nome) VALUES ($1, $2)
			ON CONFLICT (chave) DO UPDATE SET nome = excluded.nome
			WHERE NOT tags.sugerida AND tags.nome ~ '^[ -~]+$' AND excluded.nome !~ '^[ -~]+$'`, chave, nomes[chave]); err != nil {
			return nil, err
		}
		var nome string
		if err := tx.QueryRow(ctx, `SELECT nome FROM tags WHERE chave = $1`, chave).Scan(&nome); err != nil {
			return nil, err
		}
		nomes[chave] = nome
	}
	for i, chave := range chaves {
		c.Tags[i] = nomes[chave]
	}
	return chaves, nil
}

// Tags que o cadastro sugere: as da plataforma e as que a loja já usa. As de outras lojas não aparecem.
func (p *Produtos) Tags(ctx context.Context, loja string) ([]string, error) {
	linhas, err := p.db.Query(ctx, `
		SELECT nome FROM tags
		WHERE sugerida OR chave IN (SELECT unnest(tags) FROM produtos WHERE loja_id = $1)
		ORDER BY chave`, loja)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(linhas, pgx.RowTo[string])
}
