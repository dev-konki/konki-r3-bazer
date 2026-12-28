package empresas

import (
	"archive/zip"
	"context"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"konkilojaslocais/backend/internal/auditoria"
	"konkilojaslocais/backend/internal/database"
	"konkilojaslocais/backend/internal/regras"
)

// Copia é tudo o que a plataforma guarda de uma empresa, menos as imagens, que são lidas ao escrever.
type Copia struct {
	Nome string

	dados                       []byte // JSON
	produtos, licencas, faturas [][]string
	imagens                     []imagemDaCopia
}

// imagemDaCopia: caminho é o lugar no ZIP, o mesmo que aparece no JSON.
type imagemDaCopia struct{ chave, caminho string }

const (
	caminhoDoLogo    = `'imagens/' || l.slug || '/logotipo.jpg'`
	caminhoDaLoja    = `'imagens/' || l.slug || '/loja/' || row_number() OVER (PARTITION BY i.loja_id ORDER BY i.ordem, i.id) || '.jpg'`
	caminhoDoProduto = `'imagens/' || l.slug || '/produtos/' || p.slug || '/' || row_number() OVER (PARTITION BY i.produto_id ORDER BY i.ordem, i.id) || '.jpg'`
	caminhoDoBanner  = `'imagens/' || l.slug || '/banners/' || b.id || '.jpg'`

	// As linhas vão inteiras, para uma coluna nova não ficar de fora. Saem só as que servem ao sistema.
	// Quem favoritou não entra: esses dados são dos clientes, e as lojas não os veem.
	dadosDaCopia = `
		SELECT jsonb_pretty(to_jsonb(e) - 'owner_id' || jsonb_build_object(
			'dono', jsonb_build_object('nome', u.nome, 'email', u.email),
			'historico', (SELECT COALESCE(jsonb_agg(` + historico + ` ORDER BY a.id), '[]') FROM auditoria a LEFT JOIN usuarios q ON q.id = a.usuario_id
				WHERE a.loja_id IS NULL AND a.alvo_id = e.id),
			'lojas', (SELECT COALESCE(jsonb_agg(to_jsonb(l) - 'empresa_id' || jsonb_build_object(
				'logo', CASE WHEN l.logo IS NOT NULL THEN ` + caminhoDoLogo + ` END,
				'fotos', (SELECT COALESCE(jsonb_agg(x.caminho ORDER BY x.ordem, x.id), '[]') FROM (
					SELECT i.ordem, i.id, ` + caminhoDaLoja + ` AS caminho FROM loja_imagens i WHERE i.loja_id = l.id) x),
				'equipe', (SELECT COALESCE(jsonb_agg(jsonb_build_object('nome', m.nome, 'email', m.email, 'cargo', lu.cargo,
					'permissoes', lu.permissoes, 'bloqueado', lu.bloqueado, 'desde', lu.criado_em) ORDER BY m.nome), '[]')
					FROM loja_usuarios lu JOIN usuarios m ON m.id = lu.usuario_id WHERE lu.loja_id = l.id),
				'licencas', (SELECT COALESCE(jsonb_agg(to_jsonb(li) - 'loja_id' - 'plano_id' || jsonb_build_object('plano', pl.nome) ORDER BY li.inicio), '[]')
					FROM licencas li JOIN planos pl ON pl.id = li.plano_id WHERE li.loja_id = l.id),
				'faturas', (SELECT COALESCE(jsonb_agg(to_jsonb(f) - 'loja_id' - 'plano_id' - 'renova_id' - 'renova_fim' - 'licenca_id' - 'observacao' || jsonb_build_object('plano', pl.nome) ORDER BY f.numero), '[]')
					FROM faturas f JOIN planos pl ON pl.id = f.plano_id WHERE f.loja_id = l.id),
				'produtos', (SELECT COALESCE(jsonb_agg(to_jsonb(p) - 'loja_id' - 'busca' - 'subcategoria_id' - 'manter_na_licenca' || jsonb_build_object(
					'categoria', c.nome, 'subcategoria', s.nome,
					'fotos', (SELECT COALESCE(jsonb_agg(jsonb_build_object('arquivo', x.caminho, 'opcao', x.opcao) ORDER BY x.ordem, x.id), '[]') FROM (
						SELECT i.ordem, i.id, i.opcao, ` + caminhoDoProduto + ` AS caminho FROM produto_imagens i WHERE i.produto_id = p.id) x)
					) ORDER BY p.id), '[]')
					FROM produtos p JOIN subcategorias s ON s.id = p.subcategoria_id JOIN categorias c ON c.id = s.categoria_id WHERE p.loja_id = l.id),
				'promocoes', (SELECT COALESCE(jsonb_agg(to_jsonb(r) - 'loja_id' || jsonb_build_object(
					'categorias', (SELECT COALESCE(jsonb_agg(c.nome ORDER BY c.nome), '[]') FROM promocao_categorias x JOIN categorias c ON c.id = x.categoria_id WHERE x.promocao_id = r.id),
					'subcategorias', (SELECT COALESCE(jsonb_agg(s.nome ORDER BY s.nome), '[]') FROM promocao_subcategorias x JOIN subcategorias s ON s.id = x.subcategoria_id WHERE x.promocao_id = r.id),
					'produtos', (SELECT COALESCE(jsonb_agg(p.nome ORDER BY p.nome), '[]') FROM promocao_produtos x JOIN produtos p ON p.id = x.produto_id WHERE x.promocao_id = r.id)
					) ORDER BY r.id), '[]') FROM promocoes r WHERE r.loja_id = l.id),
				'cupons', (SELECT COALESCE(jsonb_agg(to_jsonb(r) - 'loja_id' - 'condicoes_em' || jsonb_build_object(
					'categorias', (SELECT COALESCE(jsonb_agg(c.nome ORDER BY c.nome), '[]') FROM cupom_categorias x JOIN categorias c ON c.id = x.categoria_id WHERE x.cupom_id = r.id),
					'subcategorias', (SELECT COALESCE(jsonb_agg(s.nome ORDER BY s.nome), '[]') FROM cupom_subcategorias x JOIN subcategorias s ON s.id = x.subcategoria_id WHERE x.cupom_id = r.id),
					'produtos', (SELECT COALESCE(jsonb_agg(p.nome ORDER BY p.nome), '[]') FROM cupom_produtos x JOIN produtos p ON p.id = x.produto_id WHERE x.cupom_id = r.id)
					, 'usos', (SELECT COALESCE(jsonb_agg(` + usoDoCupom + ` ORDER BY u.id), '[]') FROM cupom_usos u WHERE u.cupom_id = r.id)
					) ORDER BY r.id), '[]') FROM cupons r WHERE r.loja_id = l.id),
				'usosDeCuponsDaPlataforma', (SELECT COALESCE(jsonb_agg(` + usoDoCupom + ` || jsonb_build_object('codigo', r.codigo) ORDER BY u.id), '[]')
					FROM cupom_usos u JOIN cupons r ON r.id = u.cupom_id WHERE u.loja_id = l.id AND r.loja_id IS NULL),
				'campanhas', (SELECT COALESCE(jsonb_agg(to_jsonb(r) - 'loja_id' - 'espaco' - 'maximo_por_loja' || jsonb_build_object('produtos', ` + produtosNaCampanha + `) ORDER BY r.id), '[]')
					FROM campanhas r WHERE r.loja_id = l.id),
				'participacaoEmCampanhasDoSite', (SELECT COALESCE(jsonb_agg(jsonb_build_object('titulo', r.titulo, 'inicio', r.inicio, 'fim', r.fim, 'produtos', ` + produtosNaCampanha + `) ORDER BY r.id), '[]')
					FROM campanhas r WHERE r.loja_id IS NULL AND EXISTS (SELECT 1 FROM campanha_produtos x JOIN produtos p ON p.id = x.produto_id WHERE x.campanha_id = r.id AND p.loja_id = l.id)),
				'colecoes', (SELECT COALESCE(jsonb_agg(to_jsonb(r) - 'loja_id' || jsonb_build_object('produtos',
					(SELECT COALESCE(jsonb_agg(p.nome ORDER BY p.nome), '[]') FROM colecao_produtos x JOIN produtos p ON p.id = x.produto_id WHERE x.colecao_id = r.id)) ORDER BY r.id), '[]')
					FROM colecoes r WHERE r.loja_id = l.id),
				'banners', (SELECT COALESCE(jsonb_agg(to_jsonb(b) - 'loja_id' || jsonb_build_object('imagem', CASE WHEN b.imagem IS NOT NULL THEN ` + caminhoDoBanner + ` END) ORDER BY b.id), '[]')
					FROM banners b WHERE b.loja_id = l.id),
				'acessosPorDia', (SELECT COALESCE(jsonb_agg(jsonb_build_object('dia', a.dia, 'tipo', a.tipo, 'produto', p.nome, 'quantos', a.quantos) ORDER BY a.dia, a.tipo, p.nome NULLS FIRST, p.id), '[]')
					FROM acessos_por_dia a LEFT JOIN produtos p ON p.id = a.produto_id WHERE a.loja_id = l.id),
				'historico', (SELECT COALESCE(jsonb_agg(` + historico + ` ORDER BY a.id), '[]') FROM auditoria a LEFT JOIN usuarios q ON q.id = a.usuario_id
					WHERE a.loja_id = l.id AND a.acao NOT LIKE 'moderacao.%'),
				'moderacao', (SELECT COALESCE(jsonb_agg(jsonb_build_object('numero', c.numero, 'alvo', c.alvo, 'produto', c.produto_nome, 'motivo', c.motivo, 'situacao', c.situacao,
						'decisao', CASE WHEN c.situacao = 'encerrado' THEN c.decisao END, 'aberto_em', c.criado_em, 'conversas', ` + conversas + `) ORDER BY c.numero), '[]') FROM casos c WHERE c.loja_id = l.id AND c.loja_sabe)
				) ORDER BY l.nome, l.id), '[]') FROM lojas l WHERE l.empresa_id = e.id)
		)) FROM empresas e JOIN usuarios u ON u.id = e.owner_id WHERE e.id = $1`

	// Só os da loja l.
	produtosNaCampanha = `(SELECT COALESCE(jsonb_agg(p.nome ORDER BY p.nome), '[]') FROM campanha_produtos x JOIN produtos p ON p.id = x.produto_id WHERE x.campanha_id = r.id AND p.loja_id = l.id)`

	// Só o que a loja já via: nada de quem denunciou nem de quem analisou.
	conversas = `(SELECT COALESCE(jsonb_agg(jsonb_build_object('quando', v.criado_em, 'tipo', v.tipo, 'texto', v.texto) ORDER BY v.id), '[]') FROM caso_eventos v WHERE v.caso_id = c.id AND v.para_loja)`

	// Os telefones ficam de fora: são dos clientes, e saem quando o cupom vence.
	usoDoCupom = `jsonb_build_object('quando', u.criado_em, 'valor_centavos', u.valor_centavos, 'desconto_centavos', u.desconto_centavos)`

	// Sem nome quando partiu do sistema ou de quem já excluiu a conta.
	historico = `jsonb_build_object('quando', a.criado_em, 'quem', q.nome, 'acao', a.acao, 'alvo', a.alvo_id, 'dados', a.dados)`

	imagensDaCopia = `
		SELECT l.logo, ` + caminhoDoLogo + `, 400 FROM lojas l WHERE l.logo IS NOT NULL AND l.empresa_id = $1
		UNION ALL SELECT i.arquivo, ` + caminhoDaLoja + `, 1600 FROM loja_imagens i JOIN lojas l ON l.id = i.loja_id WHERE l.empresa_id = $1
		UNION ALL SELECT b.imagem, ` + caminhoDoBanner + `, 1600 FROM banners b JOIN lojas l ON l.id = b.loja_id WHERE b.imagem IS NOT NULL AND l.empresa_id = $1
		UNION ALL SELECT i.arquivo, ` + caminhoDoProduto + `, 1600
			FROM produto_imagens i JOIN produtos p ON p.id = i.produto_id JOIN lojas l ON l.id = p.loja_id WHERE l.empresa_id = $1`

	reais = `replace(round(%s / 100.0, 2)::text, '.', ',')`
)

var (
	produtosDaCopia = `
		SELECT ARRAY[l.nome, p.nome, c.nome, s.nome, p.marca, p.referencia, COALESCE(` + fmt.Sprintf(reais, "p.preco_centavos") + `, ''),
			CASE WHEN p.disponivel THEN 'Sim' ELSE 'Não' END, array_to_string(p.tags, ', '), p.descricao,
			to_char(p.criado_em AT TIME ZONE 'America/Sao_Paulo', 'DD/MM/YYYY'), COALESCE(to_char(p.publicado_ate, 'DD/MM/YYYY'), '')]
		FROM produtos p JOIN lojas l ON l.id = p.loja_id JOIN subcategorias s ON s.id = p.subcategoria_id JOIN categorias c ON c.id = s.categoria_id
		WHERE l.empresa_id = $1 ORDER BY l.nome, p.nome, p.id`
	licencasDaCopia = `
		SELECT ARRAY[l.nome, pl.nome, ` + fmt.Sprintf(reais, "li.preco_centavos") + `, li.periodo_meses::text,
			to_char(li.inicio, 'DD/MM/YYYY'), to_char(li.fim, 'DD/MM/YYYY'), li.dias_tolerancia::text,
			to_char(li.criado_em AT TIME ZONE 'America/Sao_Paulo', 'DD/MM/YYYY')]
		FROM licencas li JOIN lojas l ON l.id = li.loja_id JOIN planos pl ON pl.id = li.plano_id
		WHERE l.empresa_id = $1 ORDER BY l.nome, li.inicio`
	faturasDaCopia = `
		SELECT ARRAY[f.numero::text, l.nome, pl.nome, ` + fmt.Sprintf(reais, "f.valor_centavos") + `, to_char(f.criado_em AT TIME ZONE 'America/Sao_Paulo', 'DD/MM/YYYY'),
			to_char(f.vencimento, 'DD/MM/YYYY'), f.situacao, COALESCE(to_char(f.pago_em, 'DD/MM/YYYY'), ''), COALESCE(f.forma, '')]
		FROM faturas f JOIN lojas l ON l.id = f.loja_id JOIN planos pl ON pl.id = f.plano_id
		WHERE l.empresa_id = $1 ORDER BY f.numero`
)

// Copiar lê tudo de uma vez, para a cópia não misturar momentos diferentes, e registra que foi feita.
func (e *Empresas) Copiar(ctx context.Context, ator, id string) (c Copia, err error) {
	err = pgx.BeginTxFunc(ctx, e.db, pgx.TxOptions{IsoLevel: pgx.RepeatableRead}, func(tx pgx.Tx) error {
		if err := tx.QueryRow(ctx, `SELECT id, nome FROM empresas WHERE id::text = $1`, id).Scan(&id, &c.Nome); err != nil {
			return err
		}
		if err := tx.QueryRow(ctx, dadosDaCopia, id).Scan(&c.dados); err != nil {
			return err
		}
		planilha := func(sql string, cabecalho ...string) ([][]string, error) {
			linhas, err := tx.Query(ctx, sql, id)
			if err != nil {
				return nil, err
			}
			r, err := pgx.CollectRows(linhas, pgx.RowTo[[]string])
			return append([][]string{cabecalho}, r...), err
		}
		if c.produtos, err = planilha(produtosDaCopia, "Loja", "Produto", "Categoria", "Subcategoria", "Marca", "Referência", "Preço (R$)",
			"Disponível", "Tags", "Descrição", "Cadastrado em", "Na vitrine até"); err != nil {
			return err
		}
		if c.licencas, err = planilha(licencasDaCopia, "Loja", "Plano", "Valor (R$)", "Meses", "Início", "Fim", "Dias de tolerância", "Contratada em"); err != nil {
			return err
		}
		if c.faturas, err = planilha(faturasDaCopia, "Número", "Loja", "Plano", "Valor (R$)", "Emitida em", "Vencimento", "Situação", "Paga em", "Forma"); err != nil {
			return err
		}
		linhas, err := tx.Query(ctx, imagensDaCopia, id)
		if err != nil {
			return err
		}
		if c.imagens, err = pgx.CollectRows(linhas, func(l pgx.CollectableRow) (i imagemDaCopia, err error) {
			var lado int
			err = l.Scan(&i.chave, &i.caminho, &lado)
			i.chave = fmt.Sprintf("%s/%d.jpg", i.chave, lado)
			return i, err
		}); err != nil {
			return err
		}
		return auditoria.Registrar(ctx, tx, auditoria.Registro{Usuario: ator, Acao: "empresa.copiou", Alvo: id})
	})
	return c, database.Traduzir(err, "", "")
}

// Escrever monta o ZIP direto no destino, sem guardar as imagens na memória.
// Uma imagem que não existe mais é citada no LEIA-ME; qualquer outra falha interrompe a cópia.
func (c Copia) Escrever(ctx context.Context, w io.Writer, abrir func(ctx context.Context, caminho string) (io.ReadCloser, error)) error {
	z := zip.NewWriter(w)
	criar := func(nome string, metodo uint16) (io.Writer, error) {
		return z.CreateHeader(&zip.FileHeader{Name: nome, Method: metodo, Modified: time.Now()})
	}
	d, err := criar("dados.json", zip.Deflate)
	if err != nil {
		return err
	}
	if _, err := d.Write(c.dados); err != nil {
		return err
	}
	for nome, linhas := range map[string][][]string{"produtos.csv": c.produtos, "licencas.csv": c.licencas, "faturas.csv": c.faturas} {
		p, err := criar(nome, zip.Deflate)
		if err != nil {
			return err
		}
		if err := escreverPlanilha(p, linhas); err != nil {
			return err
		}
	}
	faltaram := []string{}
	for _, i := range c.imagens {
		achou, err := copiarImagem(ctx, i, abrir, func() (io.Writer, error) { return criar(i.caminho, zip.Store) }) // JPEG já é comprimido
		if err != nil {
			return fmt.Errorf("copiar %s: %w", i.chave, err)
		}
		if !achou {
			faltaram = append(faltaram, i.caminho)
		}
	}
	l, err := criar("LEIA-ME.txt", zip.Deflate)
	if err != nil {
		return err
	}
	texto := fmt.Sprintf("Cópia dos dados de %s na Konki, feita em %s.\n\n"+
		"dados.json: tudo o que guardamos da empresa, com lojas, equipe, produtos, licenças, faturas e histórico.\n"+
		"produtos.csv, licencas.csv e faturas.csv: os mesmos dados em planilha.\n"+
		"imagens: logotipos e fotos.\n\n"+
		"Este arquivo tem dados pessoais do dono e da equipe. Guarde-o em lugar seguro.\n",
		c.Nome, time.Now().In(time.FixedZone("BRT", -3*60*60)).Format("02/01/2006 às 15:04"))
	if len(faltaram) > 0 {
		texto += "\nImagens que não foram encontradas:\n" + strings.Join(faltaram, "\n") + "\n"
	}
	if _, err := io.WriteString(l, texto); err != nil {
		return err
	}
	return z.Close()
}

func copiarImagem(ctx context.Context, i imagemDaCopia, abrir func(context.Context, string) (io.ReadCloser, error), criar func() (io.Writer, error)) (achou bool, err error) {
	r, err := abrir(ctx, i.chave)
	if errors.Is(err, regras.ErrNaoEncontrado) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	defer r.Close()
	w, err := criar()
	if err != nil {
		return false, err
	}
	_, err = io.Copy(w, r)
	return true, err
}

// escreverPlanilha usa ponto e vírgula e a marca de UTF-8, que o Excel em português espera.
func escreverPlanilha(w io.Writer, linhas [][]string) error {
	if _, err := io.WriteString(w, "\ufeff"); err != nil {
		return err
	}
	p := csv.NewWriter(w)
	p.Comma = ';'
	for _, l := range linhas {
		for i, x := range l {
			// O Excel executaria como fórmula o que começa assim.
			if x != "" && strings.ContainsRune("=+-@\t\r", rune(x[0])) {
				l[i] = "'" + x
			}
		}
		if err := p.Write(l); err != nil {
			return err
		}
	}
	p.Flush()
	return p.Error()
}
