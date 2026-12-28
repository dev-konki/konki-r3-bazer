package licencas

import (
	"context"

	"github.com/jackc/pgx/v5"

	"konkilojaslocais/backend/internal/database"
)

// Uso resume, para quem trabalha na loja, a situação dela e quanto do plano já foi usado.
type Uso struct {
	ID     string `json:"id"`
	Slug   string `json:"slug"`
	Nome   string `json:"nome"`
	Cor    string `json:"cor"`
	Logo   string `json:"logo"` // chave da imagem, ou vazio
	Ativa  bool   `json:"ativa"`
	Exibir bool   `json:"exibir"` // escolha da própria loja
	// Ativa, exibida e com licença vigente ou em tolerância.
	NaVitrine  bool     `json:"naVitrine"`
	Publicados int      `json:"publicados"`
	Usuarios   int      `json:"usuarios"`  // sem contar o dono
	Promocoes  int      `json:"promocoes"` // sem contar as encerradas
	Cupons     int      `json:"cupons"`    // só os próprios, sem contar os encerrados
	Campanhas  int      `json:"campanhas"` // só as próprias, sem contar as encerradas
	Colecoes   int      `json:"colecoes"`  // contando as escondidas
	Banners    int      `json:"banners"`   // contando os escondidos
	Atual      *Licenca `json:"atual"`
	Proxima    *Licenca `json:"proxima"`
}

// Usos devolve as lojas informadas. Quem chama já conferiu que a pessoa as acessa.
func (s *Licencas) Usos(ctx context.Context, lojas []string) ([]Uso, error) {
	linhas, err := s.db.Query(ctx, `
		SELECT l.id, l.slug, l.nome, l.cor, COALESCE(l.logo, ''), l.ativa, l.exibir,
			EXISTS (SELECT 1 FROM lojas_visiveis v WHERE v.id = l.id),
			(SELECT count(*) FROM produtos p WHERE p.loja_id = l.id AND p.publicado_ate >= `+database.Hoje+`),
			(SELECT count(*) FROM loja_usuarios lu WHERE lu.loja_id = l.id),
			(SELECT count(*) FROM promocoes r WHERE r.loja_id = l.id AND r.fim >= `+database.Hoje+`),
			(SELECT count(*) FROM cupons r WHERE r.loja_id = l.id AND r.fim >= `+database.Hoje+`),
			(SELECT count(*) FROM campanhas r WHERE r.loja_id = l.id AND r.fim >= `+database.Hoje+`),
			(SELECT count(*) FROM colecoes r WHERE r.loja_id = l.id),
			(SELECT count(*) FROM banners r WHERE r.loja_id = l.id)
		FROM lojas l WHERE l.id = ANY($1::text[]::uuid[])
		ORDER BY lower(l.nome), l.id`, lojas)
	if err != nil {
		return nil, err
	}
	usos, err := pgx.CollectRows(linhas, func(l pgx.CollectableRow) (x Uso, err error) {
		return x, l.Scan(&x.ID, &x.Slug, &x.Nome, &x.Cor, &x.Logo, &x.Ativa, &x.Exibir, &x.NaVitrine, &x.Publicados, &x.Usuarios, &x.Promocoes, &x.Cupons, &x.Campanhas, &x.Colecoes, &x.Banners)
	})
	if err != nil {
		return nil, err
	}
	correntes, err := s.correntes(ctx, lojas)
	if err != nil {
		return nil, err
	}
	for i := range usos {
		c := correntes[usos[i].ID]
		usos[i].Atual, usos[i].Proxima = c.atual, c.proxima
	}
	return usos, nil
}
