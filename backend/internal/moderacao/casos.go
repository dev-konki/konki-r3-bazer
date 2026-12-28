package moderacao

import (
	"context"
	"slices"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"konkilojaslocais/backend/internal/contas"
	"konkilojaslocais/backend/internal/database"
	"konkilojaslocais/backend/internal/regras"
)

// Resumo é um caso nas listas.
type Resumo struct {
	ID          string  `json:"id"`
	Numero      int     `json:"numero"`
	Alvo        string  `json:"alvo"` // "loja" ou "produto"
	Produto     string  `json:"produto"`
	Loja        string  `json:"loja"`
	Origem      string  `json:"origem"`
	Motivo      string  `json:"motivo"`
	Urgente     bool    `json:"urgente"`
	Situacao    string  `json:"situacao"`
	Responsavel *string `json:"responsavel"`
	Encaminhado bool    `json:"encaminhado"`
	Prazo       string  `json:"prazo"`
	Atrasado    bool    `json:"atrasado"`
	Decisao     *string `json:"decisao"` // a última; pode ser de antes de reabrir
	Contestado  bool    `json:"contestado"`
	Denuncias   int     `json:"quantasDenuncias"`
	AbertoEm    string  `json:"abertoEm"`
	EncerradoEm *string `json:"encerradoEm"`
	// Quem pergunta trabalha na loja: outra pessoa precisa tratar.
	DaMinhaLoja bool `json:"daMinhaLoja"`
}

const (
	atrasado = `(c.situacao <> 'encerrado' AND c.prazo < ` + database.Hoje + `)`

	// $1 são as lojas de quem pergunta.
	resumo = `
		SELECT c.id, c.numero, c.alvo, c.produto_nome, l.nome, c.origem, c.motivo, c.urgente, c.situacao, r.nome, c.encaminhado,
			c.prazo::text, ` + atrasado + `, c.decisao, c.contestado, (SELECT count(*) FROM denuncias d WHERE d.caso_id = c.id),
			(c.criado_em AT TIME ZONE 'America/Sao_Paulo')::date::text, (c.encerrado_em AT TIME ZONE 'America/Sao_Paulo')::date::text, c.loja_id::text = ANY ($1)
		` + deCasos
	deCasos = `FROM casos c JOIN lojas l ON l.id = c.loja_id LEFT JOIN usuarios r ON r.id = c.responsavel_id `

	semDono = `c.situacao <> 'encerrado' AND c.responsavel_id IS NULL`
)

// Cada lista é uma tela. $2 é quem pergunta.
var listas = map[string]string{
	"fila":         semDono + ` AND NOT c.encaminhado`,
	"encaminhados": semDono + ` AND c.encaminhado`,
	"meus":         `c.situacao <> 'encerrado' AND c.responsavel_id::text = $2`,
	"andamento":    `c.situacao <> 'encerrado' AND c.responsavel_id IS NOT NULL`,
	"encerrados":   `c.situacao = 'encerrado'`,
}

type Filtro struct {
	Lista   string
	Motivo  string
	Decisao string
	Busca   string // número, produto ou loja
	Pagina  int    // a partir de 1
}

type Pagina struct {
	Total     int      `json:"total"`
	PorPagina int      `json:"porPagina"`
	Casos     []Resumo `json:"casos"`
}

// Listar traz os abertos na ordem em que devem ser tratados, e os encerrados do mais novo ao mais antigo.
func (m *Moderacao) Listar(ctx context.Context, u contas.Usuario, f Filtro) (p Pagina, err error) {
	p.PorPagina = porPagina
	onde, ok := listas[f.Lista]
	if !ok {
		return p, regras.ErrNaoEncontrado
	}
	if f.Lista == "encaminhados" && !u.AdminPlataforma {
		return p, regras.ErrSemPermissao
	}
	ordem := ` ORDER BY c.urgente DESC, c.prazo, c.numero`
	if f.Lista == "encerrados" {
		ordem = ` ORDER BY c.encerrado_em DESC, c.numero DESC`
	}
	// As condições com $1 e $2 deixam os mesmos parâmetros em todas as listas.
	filtro := ` WHERE $1::text[] IS NOT NULL AND $2::text IS NOT NULL AND ` + onde + `
		AND ($3 = '' OR c.motivo = $3) AND ($4 = '' OR c.decisao = $4)
		AND ($5 = '' OR c.numero::text = $5 OR position(lower($5) IN lower(c.produto_nome || ' ' || l.nome)) > 0)`
	valores := []any{minhasLojas(u), u.ID, f.Motivo, f.Decisao, strings.TrimPrefix(strings.TrimSpace(f.Busca), "#")}
	if err := m.db.QueryRow(ctx, `SELECT count(*) `+deCasos+filtro, valores...).Scan(&p.Total); err != nil {
		return p, err
	}
	linhas, err := m.db.Query(ctx, resumo+filtro+ordem+` LIMIT $6 OFFSET $7`,
		append(valores, porPagina, (min(max(f.Pagina, 1), 1_000_000)-1)*porPagina)...)
	if err != nil {
		return p, err
	}
	p.Casos, err = pgx.CollectRows(linhas, pgx.RowToStructByPos[Resumo])
	return p, err
}

// Contagens são os números do menu.
type Contagens struct {
	Fila         int `json:"fila"`
	Encaminhados int `json:"encaminhados"` // zero para quem não administra
	Meus         int `json:"meus"`
	Atrasados    int `json:"atrasados"` // de toda a equipe
	Conferir     int `json:"conferir"`
}

func (m *Moderacao) Contar(ctx context.Context, u contas.Usuario) (n Contagens, err error) {
	if err = m.db.QueryRow(ctx, `
		SELECT count(*) FILTER (WHERE `+listas["fila"]+`), count(*) FILTER (WHERE `+listas["encaminhados"]+` AND $1),
			count(*) FILTER (WHERE `+listas["meus"]+`), count(*) FILTER (WHERE `+atrasado+`)
		FROM casos c WHERE c.situacao <> 'encerrado'`, u.AdminPlataforma, u.ID).Scan(&n.Fila, &n.Encaminhados, &n.Meus, &n.Atrasados); err != nil {
		return n, err
	}
	err = m.db.QueryRow(ctx, `SELECT count(*) `+paraConferir, minhasLojas(u)).Scan(&n.Conferir)
	return n, err
}

type Produto struct {
	ID            string   `json:"id"`
	Slug          string   `json:"slug"`
	Nome          string   `json:"nome"`
	Marca         string   `json:"marca"`
	Descricao     string   `json:"descricao"`
	PrecoCentavos *int64   `json:"precoCentavos"`
	Fotos         []string `json:"fotos"`
	NaVitrine     bool     `json:"naVitrine"`
	Retirado      bool     `json:"retirado"`
	// Última vez que a loja o mudou depois de o caso ser aberto. Nulo se não mudou.
	MudouEm *time.Time `json:"mudouEm"`
}

type Denuncia struct {
	Motivo string    `json:"motivo"`
	Texto  string    `json:"texto"`
	Quando time.Time `json:"quando"`
}

type Evento struct {
	Tipo     string    `json:"tipo"`
	Texto    string    `json:"texto"`
	Quem     *string   `json:"quem"` // nulo se excluiu a conta
	Para     *string   `json:"para"`
	ParaLoja bool      `json:"paraLoja"`
	Quando   time.Time `json:"quando"`
}

type LojaDoCaso struct {
	ID        string `json:"id"`
	Slug      string `json:"slug"`
	Ativa     bool   `json:"ativa"`
	Descricao string `json:"descricao"`
	Logo      string `json:"logo"`
	// Outros casos encerrados em que ela precisou mudar algo.
	Procedentes int `json:"procedentes"`
}

type Caso struct {
	Resumo
	DaLoja    LojaDoCaso `json:"dadosDaLoja"`
	DoProduto *Produto   `json:"dadosDoProduto"` // nulo na denúncia da loja, ou se ela já o excluiu
	LojaSabe  bool       `json:"lojaSabe"`
	Recebidas []Denuncia `json:"denuncias"`
	Eventos   []Evento   `json:"eventos"`
	// Outros casos do mesmo produto ou da mesma loja.
	Outros []Resumo `json:"outros"`
	// O que a pessoa pode fazer agora.
	Acoes []string `json:"acoes"`
}

var suaLoja = regras.Recusa("Você faz parte desta loja. Outra pessoa precisa tratar este caso.")

// Ver não diz quem denunciou, nem se a pessoa deixou um e-mail.
func (m *Moderacao) Ver(ctx context.Context, u contas.Usuario, id string) (c Caso, err error) {
	err = pgx.BeginTxFunc(ctx, m.db, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly}, func(tx pgx.Tx) error {
		e, err := ler(ctx, tx, id, "")
		if err != nil {
			return err
		}
		if daLoja(u, e.loja) {
			return suaLoja
		}
		lojas := minhasLojas(u)
		linhas, err := tx.Query(ctx, resumo+` WHERE c.id = $2`, lojas, e.id)
		if err != nil {
			return err
		}
		if c.Resumo, err = pgx.CollectExactlyOneRow(linhas, pgx.RowToStructByPos[Resumo]); err != nil {
			return err
		}
		c.LojaSabe, c.Acoes = e.lojaSabe, e.acoes(u)
		if err := tx.QueryRow(ctx, `
			SELECT id, slug, ativa, descricao, COALESCE(logo, ''),
				(SELECT count(*) FROM casos x WHERE x.loja_id = l.id AND x.situacao = 'encerrado' AND x.decisao <> 'sem_problema' AND x.id <> $2)
			FROM lojas l WHERE id = $1`, e.loja, e.id).
			Scan(&c.DaLoja.ID, &c.DaLoja.Slug, &c.DaLoja.Ativa, &c.DaLoja.Descricao, &c.DaLoja.Logo, &c.DaLoja.Procedentes); err != nil {
			return err
		}
		if e.produto != "" {
			p := &Produto{}
			if err := tx.QueryRow(ctx, `
				SELECT p.id, p.slug, p.nome, p.marca, p.descricao, p.preco_centavos,
					ARRAY(SELECT arquivo FROM produto_imagens i WHERE i.produto_id = p.id ORDER BY i.ordem, i.id),
					COALESCE(p.publicado_ate >= `+database.Hoje+`, false), p.retirado,
					(SELECT max(a.criado_em) FROM auditoria a WHERE a.loja_id = p.loja_id AND a.alvo_id = p.id AND a.criado_em > c.criado_em
						AND a.acao IN ('produto.mudou', 'produto.adicionou_foto', 'produto.tirou_foto'))
				FROM produtos p JOIN casos c ON c.produto_id = p.id WHERE c.id = $1`, e.id).
				Scan(&p.ID, &p.Slug, &p.Nome, &p.Marca, &p.Descricao, &p.PrecoCentavos, &p.Fotos, &p.NaVitrine, &p.Retirado, &p.MudouEm); err != nil {
				return err
			}
			c.DoProduto = p
		}
		if linhas, err = tx.Query(ctx, `SELECT motivo, texto, criado_em FROM denuncias WHERE caso_id = $1 ORDER BY id DESC`, e.id); err != nil {
			return err
		}
		if c.Recebidas, err = pgx.CollectRows(linhas, pgx.RowToStructByPos[Denuncia]); err != nil {
			return err
		}
		if linhas, err = tx.Query(ctx, `
			SELECT e.tipo, e.texto, q.nome, p.nome, e.para_loja, e.criado_em
			FROM caso_eventos e LEFT JOIN usuarios q ON q.id = e.usuario_id LEFT JOIN usuarios p ON p.id = e.para_id
			WHERE e.caso_id = $1 ORDER BY e.id`, e.id); err != nil {
			return err
		}
		if c.Eventos, err = pgx.CollectRows(linhas, pgx.RowToStructByPos[Evento]); err != nil {
			return err
		}
		// Os do mesmo produto primeiro.
		if linhas, err = tx.Query(ctx, resumo+` WHERE c.loja_id = $2 AND c.id <> $3
			ORDER BY c.produto_id::text IS NOT DISTINCT FROM NULLIF($4, '') DESC, c.numero DESC LIMIT 10`, lojas, e.loja, e.id, e.produto); err != nil {
			return err
		}
		c.Outros, err = pgx.CollectRows(linhas, pgx.RowToStructByPos[Resumo])
		return err
	})
	return c, database.Traduzir(err, "", "")
}

// estado é o que decide o que pode ser feito.
type estado struct {
	id, loja, produto, situacao, responsavel, decisao string
	encaminhado, contestado, lojaSabe, lojaAtiva      bool
	alvo                                              string
	retirado                                          bool
}

func ler(ctx context.Context, tx pgx.Tx, id, trava string) (e estado, err error) {
	err = tx.QueryRow(ctx, `
		SELECT c.id, c.loja_id, COALESCE(c.produto_id::text, ''), c.situacao, COALESCE(c.responsavel_id::text, ''), COALESCE(c.decisao, ''),
			c.encaminhado, c.contestado, c.loja_sabe, l.ativa, c.alvo, COALESCE((SELECT retirado FROM produtos p WHERE p.id = c.produto_id), false)
		FROM casos c JOIN lojas l ON l.id = c.loja_id WHERE c.id::text = $1 `+trava, id).
		Scan(&e.id, &e.loja, &e.produto, &e.situacao, &e.responsavel, &e.decisao, &e.encaminhado, &e.contestado, &e.lojaSabe, &e.lojaAtiva, &e.alvo, &e.retirado)
	return e, err
}

const (
	assumir       = "assumir"
	devolver      = "devolver"
	passar        = "passar"
	encaminhar    = "encaminhar"
	anotar        = "anotar"
	pedirCorrecao = "pedir_correcao"
	semProblema   = "sem_problema"
	corrigido     = "corrigido"
	retirar       = "retirar"
	desativarLoja = "desativar_loja"
	reabrir       = "reabrir"
)

// acoes que a pessoa pode fazer no caso. A tela mostra só estas, e Agir recusa as outras.
func (e estado) acoes(u contas.Usuario) []string {
	if daLoja(u, e.loja) {
		return []string{}
	}
	if e.situacao == "encerrado" {
		if e.decisao == "loja_desativada" && !u.AdminPlataforma {
			return []string{anotar}
		}
		return []string{reabrir, anotar}
	}
	r := []string{anotar}
	switch {
	case e.encaminhado && !u.AdminPlataforma:
	case e.responsavel == "":
		r = append(r, assumir)
	case e.responsavel == u.ID:
		if e.situacao != "loja" {
			r = append(r, pedirCorrecao)
		}
		r = append(r, semProblema, corrigido)
		if e.produto != "" {
			r = append(r, retirar)
		}
		if u.AdminPlataforma && e.lojaAtiva {
			r = append(r, desativarLoja)
		}
		if !u.AdminPlataforma {
			r = append(r, encaminhar)
		}
	}
	if e.responsavel != "" && (e.responsavel == u.ID || u.AdminPlataforma) {
		r = append(r, passar)
		if e.situacao != "loja" {
			r = append(r, devolver)
		}
	}
	slices.Sort(r)
	return r
}
