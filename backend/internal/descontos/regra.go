// Package descontos é o que promoções e cupons têm em comum: quanto se desconta, onde e quando.
package descontos

import (
	"context"
	"slices"
	"time"

	"github.com/jackc/pgx/v5"

	"konkilojaslocais/backend/internal/database"
	"konkilojaslocais/backend/internal/regras"
)

const maximoProdutos = 200

// Regra é preenchida pela loja.
type Regra struct {
	Tipo string `json:"tipo"` // "percentual" ou "valor"
	// Porcentagem inteira, ou centavos.
	Quanto  int64  `json:"quanto"`
	Alcance string `json:"alcance"` // "loja", "categorias" ou "produtos"
	// Ids. Só valem os do alcance escolhido.
	Categorias    []string `json:"categorias"`
	Subcategorias []string `json:"subcategorias"`
	Produtos      []string `json:"produtos"`
	Periodo
}

// Periodo tem datas como 2026-12-31, com os dois dias incluídos. As campanhas também o usam.
type Periodo struct {
	Inicio string `json:"inicio"`
	Fim    string `json:"fim"`
}

// Conferir recusa o que está errado e esvazia as listas que o alcance não usa.
func (r *Regra) Conferir() error {
	switch {
	case r.Tipo != "percentual" && r.Tipo != "valor":
		return regras.Recusa("Escolha se o desconto é em porcentagem ou em reais.")
	case r.Tipo == "percentual" && (r.Quanto < 1 || r.Quanto > 99):
		return regras.Recusa("O desconto deve ficar entre 1% e 99%.")
	case r.Tipo == "valor" && (r.Quanto < 1 || r.Quanto > 100_000_000):
		return regras.Recusa("O desconto deve ficar entre R$ 0,01 e R$ 1.000.000.")
	}
	switch r.Alcance {
	case "loja":
		r.Categorias, r.Subcategorias, r.Produtos = nil, nil, nil
	case "categorias":
		r.Produtos = nil
		if len(r.Categorias)+len(r.Subcategorias) == 0 {
			return regras.Recusa("Escolha pelo menos uma categoria.")
		}
	case "produtos":
		r.Categorias, r.Subcategorias = nil, nil
		if len(r.Produtos) == 0 {
			return regras.Recusa("Escolha pelo menos um produto.")
		}
	default:
		return regras.Recusa("Escolha onde o desconto vale.")
	}
	for _, lista := range []*[]string{&r.Categorias, &r.Subcategorias, &r.Produtos} {
		*lista = append([]string{}, *lista...) // nunca nulo no JSON
		slices.Sort(*lista)
		*lista = slices.Compact(*lista)
	}
	if len(r.Produtos) > maximoProdutos {
		return regras.Recusa("Escolha até 200 produtos. Para mais, use as categorias ou a loja toda.")
	}
	return r.ConferirPeriodo()
}

func (p *Periodo) ConferirPeriodo() error {
	inicio, erroInicio := time.Parse(time.DateOnly, p.Inicio)
	fim, erroFim := time.Parse(time.DateOnly, p.Fim)
	switch {
	case erroInicio != nil || erroFim != nil:
		return regras.Recusa("Informe as datas de início e de fim.")
	case fim.Before(inicio):
		return regras.Recusa("O fim não pode ser antes do início.")
	case fim.After(inicio.AddDate(1, 0, 0)):
		return regras.Recusa("O período pode ser de até um ano.")
	}
	return nil
}

// Destinos recebe as colunas de Colunas, na mesma ordem.
func (r *Regra) Destinos() []any {
	return []any{&r.Tipo, &r.Quanto, &r.Alcance, &r.Categorias, &r.Subcategorias, &r.Produtos, &r.Inicio, &r.Fim}
}

// Tipos de desconto. O texto é o começo do nome das tabelas do alcance, como promocao_categorias.
const (
	Promocao = "promocao"
	Cupom    = "cupom"
)

// Colunas da regra da promoção ou do cupom r.
func Colunas(tipo string) string {
	ids := func(oque string) string {
		return `ARRAY(SELECT x.` + oque + `_id::text FROM ` + tipo + `_` + oque + `s x WHERE x.` + tipo + `_id = r.id ORDER BY 1)`
	}
	return `r.tipo, r.quanto, r.alcance, ` + ids("categoria") + `, ` + ids("subcategoria") + `, ` + ids("produto") + `, r.inicio::text, r.fim::text`
}

// Onde r vale, como "Feminino" e "Infantil: Meninas". Vazio nos outros alcances.
func Onde(tipo string) string {
	return `ARRAY(SELECT x.nome FROM (
		SELECT c.ordem, 0 AS sub, c.nome FROM ` + tipo + `_categorias x JOIN categorias c ON c.id = x.categoria_id WHERE x.` + tipo + `_id = r.id
		UNION ALL SELECT c.ordem, 1 + s.ordem, c.nome || ': ' || s.nome FROM ` + tipo + `_subcategorias x
			JOIN subcategorias s ON s.id = x.subcategoria_id JOIN categorias c ON c.id = s.categoria_id WHERE x.` + tipo + `_id = r.id
	) x ORDER BY x.ordem, x.sub, x.nome)`
}

// Ordem traz primeiro o que vale ou vai valer, do fim mais próximo ao mais distante. Por último, os encerrados, dos mais recentes aos mais antigos.
const Ordem = ` ORDER BY r.fim < ` + database.Hoje + `, abs(r.fim - ` + database.Hoje + `), r.id `

// GravarAlcance troca o que o desconto alcança e recusa o que não existe ou é de outra loja.
func (r *Regra) GravarAlcance(ctx context.Context, tx pgx.Tx, tipo, loja, id string) error {
	for _, x := range []struct {
		oque, origem, filtro string
		ids                  []string
		args                 []any
	}{
		{"categoria", "categorias", "", r.Categorias, nil},
		{"subcategoria", "subcategorias", "", r.Subcategorias, nil},
		{"produto", "produtos", " AND loja_id = $3", r.Produtos, []any{loja}},
	} {
		tabela := tipo + "_" + x.oque + "s"
		if _, err := tx.Exec(ctx, `DELETE FROM `+tabela+` WHERE `+tipo+`_id = $1`, id); err != nil {
			return err
		}
		if len(x.ids) == 0 {
			continue
		}
		t, err := tx.Exec(ctx, `INSERT INTO `+tabela+` (`+tipo+`_id, `+x.oque+`_id) SELECT $1, id FROM `+x.origem+` WHERE id::text = ANY ($2)`+x.filtro,
			append([]any{id, x.ids}, x.args...)...)
		if err != nil {
			return err
		}
		if int(t.RowsAffected()) != len(x.ids) {
			return regras.Recusa("Alguma categoria ou produto escolhido não existe mais. Recarregue a página.")
		}
	}
	return nil
}

// ConferirFim recusa o período que já passou.
func (p *Periodo) ConferirFim(ctx context.Context, tx pgx.Tx) error {
	var passou bool
	if err := tx.QueryRow(ctx, `SELECT $1::date < `+database.Hoje, p.Fim).Scan(&passou); err != nil {
		return err
	}
	if passou {
		return regras.Recusa("O último dia já passou.")
	}
	return nil
}

// TravarLoja faz as mudanças que dependem do limite do plano esperarem uma pela outra.
func TravarLoja(ctx context.Context, tx pgx.Tx, loja string) error {
	_, err := tx.Exec(ctx, `SELECT 1 FROM lojas WHERE id = $1 FOR NO KEY UPDATE`, loja)
	return err
}
