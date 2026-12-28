package produtos

import (
	"context"
	"fmt"
	"slices"

	"github.com/jackc/pgx/v5"

	"konkilojaslocais/backend/internal/auditoria"
	"konkilojaslocais/backend/internal/database"
	"konkilojaslocais/backend/internal/regras"
)

// MaximoFotos por produto, em qualquer plano.
const MaximoFotos = 8

type Foto struct {
	ID string `json:"id"`
	// Chave no armazém, sem o tamanho.
	Arquivo string `json:"arquivo"`
	// Opção da variação que a foto mostra, ou vazio.
	Opcao string `json:"opcao"`
}

var fotosDemais = regras.Recusa(fmt.Sprintf("Cada produto pode ter até %d fotos.", MaximoFotos))

// CabeFoto confere antes de preparar a imagem, que é a parte demorada. AdicionarFoto confere de novo.
func (p *Produtos) CabeFoto(ctx context.Context, loja, id string) error {
	x, err := p.Ver(ctx, loja, id)
	if err == nil && len(x.Fotos) >= MaximoFotos {
		return fotosDemais
	}
	return err
}

// AdicionarFoto põe no fim. A primeira de todas é a principal.
func (p *Produtos) AdicionarFoto(ctx context.Context, ator, loja, id, arquivo string) (f Foto, err error) {
	f.Arquivo = arquivo
	err = pgx.BeginFunc(ctx, p.db, func(tx pgx.Tx) error {
		x, _, err := ler(ctx, tx, loja, id, "FOR UPDATE OF p")
		if err != nil {
			return err
		}
		if len(x.Fotos) >= MaximoFotos {
			return fotosDemais
		}
		if err := tx.QueryRow(ctx, `
			INSERT INTO produto_imagens (produto_id, arquivo, ordem)
			SELECT $1, $2, COALESCE(max(ordem), 0) + 1 FROM produto_imagens WHERE produto_id = $1 RETURNING id`, id, arquivo).Scan(&f.ID); err != nil {
			return err
		}
		// A moderação ainda não viu esta foto.
		if _, err := tx.Exec(ctx, `UPDATE produtos SET conferido_em = NULL WHERE id = $1`, id); err != nil {
			return err
		}
		return auditoria.Registrar(ctx, tx, auditoria.Registro{Usuario: ator, Loja: loja, Acao: "produto.adicionou_foto", Alvo: id, Para: f})
	})
	return f, database.Traduzir(err, "", "")
}

// ArrumarFotos grava a ordem e a opção de cada uma. Precisa receber todas as fotos do produto.
func (p *Produtos) ArrumarFotos(ctx context.Context, ator, loja, id string, fotos []Foto) error {
	err := pgx.BeginFunc(ctx, p.db, func(tx pgx.Tx) error {
		x, _, err := ler(ctx, tx, loja, id, "FOR UPDATE OF p")
		if err != nil {
			return err
		}
		novas := make([]Foto, len(fotos))
		vistas := map[string]bool{}
		for i, f := range fotos {
			atual := slices.IndexFunc(x.Fotos, func(a Foto) bool { return a.ID == f.ID })
			if atual < 0 || vistas[f.ID] || len(fotos) != len(x.Fotos) {
				return regras.Recusa("As fotos deste produto mudaram. Recarregue a página.")
			}
			vistas[f.ID] = true
			if f.Opcao != "" && !slices.Contains(x.opcoes(), f.Opcao) {
				return regras.Recusa("Escolha uma opção das variações do produto.")
			}
			novas[i] = Foto{f.ID, x.Fotos[atual].Arquivo, f.Opcao}
		}
		if len(fotos) != len(x.Fotos) {
			return regras.Recusa("As fotos deste produto mudaram. Recarregue a página.")
		}
		if slices.Equal(novas, x.Fotos) {
			return nil
		}
		for i, f := range novas {
			if _, err := tx.Exec(ctx, `UPDATE produto_imagens SET ordem = $2, opcao = $3 WHERE id = $1`, f.ID, i+1, f.Opcao); err != nil {
				return err
			}
		}
		return auditoria.Registrar(ctx, tx, auditoria.Registro{Usuario: ator, Loja: loja, Acao: "produto.arrumou_fotos", Alvo: id, De: x.Fotos, Para: novas})
	})
	return database.Traduzir(err, "", "")
}

// TirarFoto devolve a chave, para quem chama apagar o arquivo.
func (p *Produtos) TirarFoto(ctx context.Context, ator, loja, id, foto string) (arquivo string, err error) {
	err = pgx.BeginFunc(ctx, p.db, func(tx pgx.Tx) error {
		x, _, err := ler(ctx, tx, loja, id, "FOR UPDATE OF p")
		if err != nil {
			return err
		}
		if x.Publicado && len(x.Fotos) == 1 && x.Fotos[0].ID == foto {
			return regras.Recusa("Um produto publicado precisa de uma foto. Adicione outra antes, ou tire o produto da vitrine.")
		}
		if err := tx.QueryRow(ctx, `DELETE FROM produto_imagens WHERE produto_id = $1 AND id::text = $2 RETURNING arquivo`, id, foto).Scan(&arquivo); err != nil {
			return err
		}
		return auditoria.Registrar(ctx, tx, auditoria.Registro{Usuario: ator, Loja: loja, Acao: "produto.tirou_foto", Alvo: id, De: Foto{ID: foto, Arquivo: arquivo}})
	})
	return arquivo, database.Traduzir(err, "", "")
}

func (c Campos) opcoes() []string {
	r := []string{}
	for _, v := range c.Variacoes {
		r = append(r, v.Valores...)
	}
	return r
}
