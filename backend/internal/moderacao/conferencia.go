package moderacao

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"

	"konkilojaslocais/backend/internal/auditoria"
	"konkilojaslocais/backend/internal/contas"
	"konkilojaslocais/backend/internal/database"
	"konkilojaslocais/backend/internal/descontos"
	"konkilojaslocais/backend/internal/regras"
)

// O que está na vitrine e ninguém conferiu desde a última mudança. Fora o que já tem caso aberto e as lojas de quem pergunta ($1).
const paraConferir = `
	FROM produtos p JOIN lojas_visiveis l ON l.id = p.loja_id
	JOIN subcategorias s ON s.id = p.subcategoria_id JOIN categorias k ON k.id = s.categoria_id AND k.ativa
	WHERE p.publicado_ate >= ` + database.Hoje + ` AND p.conferido_em IS NULL AND l.id::text <> ALL ($1)
		AND NOT EXISTS (SELECT 1 FROM casos c WHERE c.produto_id = p.id AND c.situacao <> 'encerrado')`

type ParaConferir struct {
	ID            string   `json:"id"`
	Slug          string   `json:"slug"`
	Nome          string   `json:"nome"`
	Marca         string   `json:"marca"`
	Descricao     string   `json:"descricao"`
	PrecoCentavos *int64   `json:"precoCentavos"`
	Fotos         []string `json:"fotos"`
	Subcategoria  string   `json:"subcategoria"`
	Loja          string   `json:"loja"`
	LojaSlug      string   `json:"lojaSlug"`
	// Volta ao confirmar: se a loja mudou o produto nesse meio-tempo, ele continua na lista.
	Versao string `json:"versao"`
}

type PaginaConferencia struct {
	Total     int            `json:"total"`
	PorPagina int            `json:"porPagina"`
	Produtos  []ParaConferir `json:"produtos"`
}

const conferirPorVez = 24

// ParaConferir traz sempre os primeiros da espera: ao conferir, os seguintes aparecem.
func (m *Moderacao) ParaConferir(ctx context.Context, u contas.Usuario) (p PaginaConferencia, err error) {
	p.PorPagina = conferirPorVez
	lojas := minhasLojas(u)
	if err := m.db.QueryRow(ctx, `SELECT count(*) `+paraConferir, lojas).Scan(&p.Total); err != nil {
		return p, err
	}
	linhas, err := m.db.Query(ctx, `
		SELECT p.id, p.slug, p.nome, p.marca, p.descricao, p.preco_centavos,
			ARRAY(SELECT arquivo FROM produto_imagens i WHERE i.produto_id = p.id ORDER BY i.ordem, i.id),
			s.nome, l.nome, l.slug, p.atualizado_em::text `+paraConferir+` ORDER BY p.publicado_em, p.id LIMIT $2`, lojas, conferirPorVez)
	if err != nil {
		return p, err
	}
	p.Produtos, err = pgx.CollectRows(linhas, pgx.RowToStructByPos[ParaConferir])
	return p, err
}

type Visto struct {
	ID     string `json:"id"`
	Versao string `json:"versao"`
}

// Conferir marca os que estão certos. Devolve quantos: os que a loja mudou ficam para olhar de novo.
func (m *Moderacao) Conferir(ctx context.Context, u contas.Usuario, vistos []Visto) (n int, err error) {
	if len(vistos) == 0 || len(vistos) > conferirPorVez {
		return 0, regras.Recusa(fmt.Sprintf("Escolha de 1 a %d produtos.", conferirPorVez))
	}
	ids, versoes := make([]string, len(vistos)), make([]string, len(vistos))
	for i, v := range vistos {
		ids[i], versoes[i] = v.ID, v.Versao
	}
	err = pgx.BeginFunc(ctx, m.db, func(tx pgx.Tx) error {
		// Sempre na mesma ordem, para duas pessoas conferindo juntas não travarem uma à outra.
		linhas, err := tx.Query(ctx, `
			SELECT p.id, p.loja_id FROM produtos p JOIN unnest($1::text[], $2::text[]) v (id, versao) ON v.id = p.id::text AND v.versao = p.atualizado_em::text
			WHERE p.conferido_em IS NULL AND p.loja_id::text <> ALL ($3) ORDER BY p.id FOR UPDATE OF p`, ids, versoes, minhasLojas(u))
		if err != nil {
			return err
		}
		type achado struct{ ID, Loja string }
		achados, err := pgx.CollectRows(linhas, pgx.RowToStructByPos[achado])
		if err != nil {
			return err
		}
		for _, x := range achados {
			if _, err := tx.Exec(ctx, `UPDATE produtos SET conferido_em = now() WHERE id = $1`, x.ID); err != nil {
				return err
			}
			if err := auditoria.Registrar(ctx, tx, auditoria.Registro{Usuario: u.ID, Loja: x.Loja, Acao: "moderacao.conferiu", Alvo: x.ID}); err != nil {
				return err
			}
		}
		n = len(achados)
		return nil
	})
	return n, err
}

// NovoCaso é aberto por quem confere, sem denúncia.
type NovoCaso struct {
	Produto string `json:"produtoId"`
	Motivo  string `json:"motivo"`
	Texto   string `json:"texto"`
}

// Abrir já deixa o caso com quem o abriu.
func (m *Moderacao) Abrir(ctx context.Context, u contas.Usuario, d NovoCaso) (id string, err error) {
	if err := arrumarTexto(&d.Texto); err != nil {
		return "", err
	}
	if err := conferirMotivo(d.Motivo, d.Texto); err != nil {
		return "", err
	}
	err = pgx.BeginFunc(ctx, m.db, func(tx pgx.Tx) error {
		if err := segurar(ctx, tx, u.ID, ""); err != nil {
			return err
		}
		a := alvo{produto: d.Produto}
		if err := tx.QueryRow(ctx, `SELECT loja_id FROM produtos WHERE id::text = $1`, d.Produto).Scan(&a.loja); err != nil {
			return err
		}
		if daLoja(u, a.loja) {
			return suaLoja
		}
		if err := descontos.TravarLoja(ctx, tx, a.loja); err != nil {
			return err
		}
		var retirado bool
		if err := tx.QueryRow(ctx, `SELECT nome, retirado FROM produtos WHERE id::text = $1 FOR UPDATE`, d.Produto).Scan(&a.nome, &retirado); err != nil {
			return err
		}
		if retirado {
			return regras.Recusa("Este produto já saiu da vitrine pela moderação. Reabra o caso dele.")
		}
		var numero int
		var novo bool
		if id, numero, novo, err = abrir(ctx, tx, a, "conferencia", d.Motivo); err != nil {
			return err
		}
		if !novo {
			return regras.Recusa(fmt.Sprintf("Este produto já tem um caso aberto, o nº %d.", numero))
		}
		if _, err := tx.Exec(ctx, `UPDATE casos SET situacao = 'analise', responsavel_id = $2 WHERE id = $1`, id, u.ID); err != nil {
			return err
		}
		return anotarEvento(ctx, tx, estado{id: id, loja: a.loja}, u.ID, "abrir", d.Texto, "", false)
	})
	return id, database.Traduzir(err, "", "")
}
