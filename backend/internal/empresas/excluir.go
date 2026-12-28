package empresas

import (
	"context"

	"github.com/jackc/pgx/v5"

	"konkilojaslocais/backend/internal/auditoria"
	"konkilojaslocais/backend/internal/contas"
	"konkilojaslocais/backend/internal/database"
)

// Excluida é o que sobrou para quem chama: as imagens a apagar e quantas contas saíram junto.
type Excluida struct {
	Fotos, Logos []string
	Pessoas      int
}

// Excluir apaga a empresa e tudo o que é dela: lojas, produtos, licenças, histórico e as contas de quem fica sem loja nenhuma.
// Não dá para desfazer. Ou sai tudo, ou nada.
func (e *Empresas) Excluir(ctx context.Context, x contas.Excluidor, ator, id string) (r Excluida, err error) {
	err = pgx.BeginFunc(ctx, e.db, func(tx pgx.Tx) error {
		var dono string
		if err := tx.QueryRow(ctx, `SELECT id, owner_id FROM empresas WHERE id::text = $1 FOR UPDATE`, id).Scan(&id, &dono); err != nil {
			return err
		}
		textos := func(sql string, arg any) ([]string, error) {
			linhas, err := tx.Query(ctx, sql, arg)
			if err != nil {
				return nil, err
			}
			return pgx.CollectRows(linhas, pgx.RowTo[string])
		}
		// Travadas, as lojas não recebem mais nada enquanto isso.
		lojas, err := textos(`SELECT id::text FROM lojas WHERE empresa_id::text = $1 ORDER BY id FOR UPDATE`, id)
		if err != nil {
			return err
		}
		pessoas, err := textos(`SELECT DISTINCT usuario_id::text FROM loja_usuarios WHERE loja_id::text = ANY($1)`, lojas)
		if err != nil {
			return err
		}
		if r.Logos, err = textos(`SELECT logo FROM lojas WHERE logo IS NOT NULL AND id::text = ANY($1)`, lojas); err != nil {
			return err
		}
		if r.Fotos, err = textos(`
			SELECT arquivo FROM loja_imagens WHERE loja_id::text = ANY($1) UNION ALL
			SELECT imagem FROM banners WHERE imagem IS NOT NULL AND loja_id::text = ANY($1) UNION ALL
			SELECT i.arquivo FROM produto_imagens i JOIN produtos p ON p.id = i.produto_id WHERE p.loja_id::text = ANY($1)`, lojas); err != nil {
			return err
		}
		// O histórico guarda contatos, CNPJ e endereço: sai junto.
		if _, err := tx.Exec(ctx, `DELETE FROM auditoria WHERE loja_id::text = ANY($1) OR alvo_id::text = $2`, lojas, id); err != nil {
			return err
		}
		// O resto vai em cascata: fotos, equipe, avisos e favoritos dos clientes.
		for _, sql := range []string{
			`DELETE FROM produtos WHERE loja_id::text = ANY($1)`,
			`DELETE FROM faturas WHERE loja_id::text = ANY($1)`,
			`DELETE FROM licencas WHERE loja_id::text = ANY($1)`,
			`DELETE FROM lojas WHERE id::text = ANY($1)`,
		} {
			if _, err := tx.Exec(ctx, sql, lojas); err != nil {
				return err
			}
		}
		if _, err := tx.Exec(ctx, `DELETE FROM empresas WHERE id = $1`, id); err != nil {
			return err
		}
		r.Pessoas, err = contas.ExcluirSemVinculo(ctx, tx, x, append(pessoas, dono), func(quantas int) error {
			// Sem nomes: fica só que aconteceu.
			return auditoria.Registrar(ctx, tx, auditoria.Registro{Usuario: ator, Acao: "empresa.excluiu", Alvo: id,
				De: dados{"lojas": len(lojas), "pessoas": quantas}})
		})
		return err
	})
	return r, database.Traduzir(err, "", "")
}
