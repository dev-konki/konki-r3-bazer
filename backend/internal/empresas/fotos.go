package empresas

import (
	"context"
	"fmt"
	"slices"

	"github.com/jackc/pgx/v5"

	"konkilojaslocais/backend/internal/auditoria"
	"konkilojaslocais/backend/internal/database"
	"konkilojaslocais/backend/internal/regras"
)

// MaximoFotos por loja, em qualquer plano.
const MaximoFotos = 6

// Foto da fachada ou do interior da loja. A primeira é a capa.
type Foto struct {
	ID      string `json:"id"`
	Arquivo string `json:"arquivo"` // chave no armazém, sem o tamanho
}

var (
	fotosDemais = regras.Recusa(fmt.Sprintf("A loja pode ter até %d fotos.", MaximoFotos))
	fotosOutras = regras.Recusa("As fotos da loja mudaram. Recarregue a página.")
)

func (e *Empresas) Fotos(ctx context.Context, loja string) ([]Foto, error) {
	linhas, err := e.db.Query(ctx, `SELECT id, arquivo FROM loja_imagens WHERE loja_id = $1 ORDER BY ordem, id`, loja)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(linhas, pgx.RowToStructByPos[Foto])
}

// CabeFoto confere antes de preparar a imagem, que é a parte demorada. AdicionarFoto confere de novo.
func (e *Empresas) CabeFoto(ctx context.Context, loja string) error {
	fotos, err := e.Fotos(ctx, loja)
	if err == nil && len(fotos) >= MaximoFotos {
		return fotosDemais
	}
	return err
}

// mudarFotos lê as fotos com a loja travada e registra a mudança na auditoria.
func (e *Empresas) mudarFotos(ctx context.Context, ator, loja string, fn func(tx pgx.Tx, antes []Foto) (depois []Foto, err error)) error {
	err := pgx.BeginFunc(ctx, e.db, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `SELECT 1 FROM lojas WHERE id = $1 FOR NO KEY UPDATE`, loja); err != nil {
			return err
		}
		linhas, err := tx.Query(ctx, `SELECT id, arquivo FROM loja_imagens WHERE loja_id = $1 ORDER BY ordem, id`, loja)
		if err != nil {
			return err
		}
		antes, err := pgx.CollectRows(linhas, pgx.RowToStructByPos[Foto])
		if err != nil {
			return err
		}
		depois, err := fn(tx, antes)
		if err != nil || slices.Equal(antes, depois) {
			return err
		}
		return auditoria.Registrar(ctx, tx, auditoria.Registro{Usuario: ator, Loja: loja, Acao: "loja.mudou_fotos", Alvo: loja, De: antes, Para: depois})
	})
	return database.Traduzir(err, "", "")
}

// AdicionarFoto põe no fim.
func (e *Empresas) AdicionarFoto(ctx context.Context, ator, loja, arquivo string) (f Foto, err error) {
	f.Arquivo = arquivo
	err = e.mudarFotos(ctx, ator, loja, func(tx pgx.Tx, antes []Foto) ([]Foto, error) {
		if len(antes) >= MaximoFotos {
			return nil, fotosDemais
		}
		err := tx.QueryRow(ctx, `
			INSERT INTO loja_imagens (loja_id, arquivo, ordem)
			SELECT $1, $2, COALESCE(max(ordem), 0) + 1 FROM loja_imagens WHERE loja_id = $1 RETURNING id`, loja, arquivo).Scan(&f.ID)
		return append(slices.Clone(antes), f), err
	})
	return f, err
}

// OrdenarFotos precisa receber todas as fotos da loja.
func (e *Empresas) OrdenarFotos(ctx context.Context, ator, loja string, ids []string) error {
	return e.mudarFotos(ctx, ator, loja, func(tx pgx.Tx, antes []Foto) ([]Foto, error) {
		if len(ids) != len(antes) {
			return nil, fotosOutras
		}
		depois := []Foto{}
		for i, id := range ids {
			n := slices.IndexFunc(antes, func(f Foto) bool { return f.ID == id })
			if n < 0 || slices.Contains(depois, antes[n]) {
				return nil, fotosOutras
			}
			depois = append(depois, antes[n])
			if _, err := tx.Exec(ctx, `UPDATE loja_imagens SET ordem = $2 WHERE id = $1`, id, i+1); err != nil {
				return nil, err
			}
		}
		return depois, nil
	})
}

// TirarFoto devolve a chave, para quem chama apagar o arquivo.
func (e *Empresas) TirarFoto(ctx context.Context, ator, loja, id string) (arquivo string, err error) {
	err = e.mudarFotos(ctx, ator, loja, func(tx pgx.Tx, antes []Foto) ([]Foto, error) {
		n := slices.IndexFunc(antes, func(f Foto) bool { return f.ID == id })
		if n < 0 {
			return nil, regras.ErrNaoEncontrado
		}
		arquivo = antes[n].Arquivo
		_, err := tx.Exec(ctx, `DELETE FROM loja_imagens WHERE id = $1`, id)
		return slices.Delete(slices.Clone(antes), n, n+1), err
	})
	return arquivo, err
}
