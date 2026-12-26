package main

import (
	"bytes"
	"context"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"

	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/image/vector"

	"konkilojaslocais/backend/internal/empresas"
	"konkilojaslocais/backend/internal/imagens"
	"konkilojaslocais/backend/internal/produtos"
)

type cor struct {
	nome string
	rgb  color.RGBA
}

var (
	azul     = cor{"Azul", color.RGBA{0x5f, 0x8f, 0xc4, 255}}
	preta    = cor{"Preta", color.RGBA{0x39, 0x39, 0x3f, 255}}
	verde    = cor{"Verde", color.RGBA{0x7a, 0x9e, 0x7e, 255}}
	mostarda = cor{"Mostarda", color.RGBA{0xe0, 0xa5, 0x26, 255}}
	caramelo = cor{"Caramelo", color.RGBA{0x8a, 0x5a, 0x44, 255}}
	rosa     = cor{"Rosa", color.RGBA{0xd9, 0x8c, 0x9c, 255}}
)

type exemplo struct {
	nome, subcategoria, peca string
	centavos                 int64 // zero para "Consulte"
	cores                    []cor
	tags                     []string
	rascunho, indisponivel   bool
}

// As lojas de teste, com o que têm para vender.
var vitrines = []struct {
	slug, descricao, endereco, bairro string
	cor                               color.RGBA
	itens                             []exemplo
}{
	{"atelie-aurora", "Vestidos e blusas feitos em pequenas séries, com linho e algodão.", "Rua das Acácias, 120", "Centro", rosa.rgb, []exemplo{
		{nome: "Vestido midi de linho", subcategoria: "vestidos", peca: "vestido", centavos: 28990, cores: []cor{verde, mostarda}, tags: []string{"linho", "verão"}},
		{nome: "Vestido de festa", subcategoria: "vestidos", peca: "vestido", cores: []cor{preta}, tags: []string{"festa"}},
		{nome: "Blusa de algodão", subcategoria: "blusas", peca: "camiseta", centavos: 9990, cores: []cor{rosa, azul}, tags: []string{"algodão", "básico"}},
		{nome: "Saia evasê", subcategoria: "saias", peca: "saia", centavos: 15990, cores: []cor{caramelo}},
		{nome: "Saia longa", subcategoria: "saias", peca: "saia", centavos: 17990, cores: []cor{preta}, rascunho: true},
	}},
	{"trilho-street", "Streetwear para o dia a dia.", "Avenida do Trilho, 45", "Estação", azul.rgb, []exemplo{
		{nome: "Camiseta oversized", subcategoria: "camisetas", peca: "camiseta", centavos: 11990, cores: []cor{preta, verde, azul}, tags: []string{"streetwear", "algodão"}},
		{nome: "Camiseta básica", subcategoria: "camisetas", peca: "camiseta", centavos: 6990, cores: []cor{mostarda}, tags: []string{"básico"}},
		{nome: "Bolsa transversal", subcategoria: "bolsas", peca: "bolsa", centavos: 8990, cores: []cor{preta}, tags: []string{"streetwear"}},
	}},
	{"primeiro-passo", "Roupas confortáveis para crianças de 1 a 10 anos.", "Rua do Sol, 8", "Jardim", mostarda.rgb, []exemplo{
		{nome: "Vestido infantil", subcategoria: "meninas", peca: "vestido", centavos: 7990, cores: []cor{rosa}},
		{nome: "Camiseta infantil", subcategoria: "meninos", peca: "camiseta", centavos: 4990, cores: []cor{azul, verde}},
	}},
	{"alfaia", "Alfaiataria masculina pronta e sob medida.", "Rua Direita, 300", "Centro", caramelo.rgb, []exemplo{
		{nome: "Camisa de linho", subcategoria: "camisas", peca: "camisa", centavos: 18990, cores: []cor{azul, verde}, tags: []string{"linho", "verão"}},
		{nome: "Camisa social", subcategoria: "camisas", peca: "camisa", centavos: 21990, cores: []cor{preta}, tags: []string{"trabalho"}},
		{nome: "Camisa sob medida", subcategoria: "camisas", peca: "camisa", cores: []cor{caramelo}},
		{nome: "Bolsa de couro", subcategoria: "bolsas", peca: "bolsa", centavos: 45990, cores: []cor{caramelo}, indisponivel: true},
	}},
}

// produtosDeTeste só preenche a loja que ainda não tem produtos, para não mexer no que alguém cadastrou.
func produtosDeTeste(ctx context.Context, db *pgxpool.Pool, img *imagens.Imagens) error {
	p, lojas := produtos.Novos(db), empresas.Novas(db)
	for _, v := range vitrines {
		var loja, dono string
		var vazia, semFotos bool
		if err := db.QueryRow(ctx, `
			SELECT l.id, e.owner_id, NOT EXISTS (SELECT 1 FROM produtos WHERE loja_id = l.id), NOT EXISTS (SELECT 1 FROM loja_imagens WHERE loja_id = l.id)
			FROM lojas l JOIN empresas e ON e.id = l.empresa_id WHERE l.slug = $1`, v.slug).Scan(&loja, &dono, &vazia, &semFotos); err != nil {
			return err
		}
		if !vazia {
			continue
		}
		if _, err := db.Exec(ctx, `
			UPDATE lojas SET descricao = $2, endereco = $3, bairro = $4, cor = $5 WHERE id = $1 AND descricao = '' AND COALESCE(endereco, '') = ''`,
			loja, v.descricao, v.endereco, v.bairro, fmt.Sprintf("#%02x%02x%02x", v.cor.R, v.cor.G, v.cor.B)); err != nil {
			return err
		}
		if semFotos {
			chave, err := img.Guardar(ctx, loja, desenhar(1600, 900, fachada, v.cor), imagens.Foto)
			if err != nil {
				return err
			}
			if _, err := lojas.AdicionarFoto(ctx, dono, loja, chave); err != nil {
				return err
			}
		}
		publicar := []string{}
		for _, x := range v.itens {
			id, err := criarExemplo(ctx, db, p, img, loja, dono, x)
			if err != nil {
				return fmt.Errorf("%s, %s: %w", v.slug, x.nome, err)
			}
			if !x.rascunho {
				publicar = append(publicar, id)
			}
		}
		if _, err := p.Publicar(ctx, dono, loja, publicar); err != nil {
			return err
		}
	}
	return nil
}

func criarExemplo(ctx context.Context, db *pgxpool.Pool, p *produtos.Produtos, img *imagens.Imagens, loja, dono string, x exemplo) (string, error) {
	c := produtos.Campos{Nome: x.nome, Descricao: "Produto de exemplo, para o desenvolvimento.", Disponivel: !x.indisponivel, Tags: x.tags,
		Caracteristicas: []produtos.Caracteristica{{Nome: "Lavagem", Valor: "À mão ou ciclo delicado"}}}
	if x.centavos > 0 {
		c.PrecoCentavos = &x.centavos
	}
	if x.peca != "bolsa" {
		c.Variacoes = append(c.Variacoes, produtos.Variacao{Nome: "Tamanho", Valores: []string{"P", "M", "G"}})
	}
	if len(x.cores) > 1 {
		v := produtos.Variacao{Nome: "Cor"}
		for _, k := range x.cores {
			v.Valores = append(v.Valores, k.nome)
		}
		c.Variacoes = append(c.Variacoes, v)
	}
	if err := db.QueryRow(ctx, `SELECT id FROM subcategorias WHERE slug = $1 ORDER BY id LIMIT 1`, x.subcategoria).Scan(&c.SubcategoriaID); err != nil {
		return "", err
	}
	id, err := p.Criar(ctx, dono, loja, c)
	if err != nil {
		return "", err
	}
	fotos := []produtos.Foto{}
	for _, k := range x.cores {
		chave, err := img.Guardar(ctx, loja, desenhar(1200, 1500, pecas[x.peca], k.rgb), imagens.Foto)
		if err != nil {
			return "", err
		}
		f, err := p.AdicionarFoto(ctx, dono, loja, id, chave)
		if err != nil {
			return "", err
		}
		if len(x.cores) > 1 {
			f.Opcao = k.nome
		}
		fotos = append(fotos, f)
	}
	return id, p.ArrumarFotos(ctx, dono, loja, id, fotos)
}

// Contornos em porcentagem da largura e da altura: x, y, x, y...
var (
	pecas = map[string][][]float32{
		"camiseta": {{35, 22, 43, 26, 57, 26, 65, 22, 88, 36, 79, 50, 70, 45, 70, 80, 30, 80, 30, 45, 21, 50, 12, 36}},
		"camisa":   {{36, 20, 50, 28, 64, 20, 86, 34, 90, 70, 79, 72, 71, 46, 71, 82, 29, 82, 29, 46, 21, 72, 10, 70, 14, 34}},
		"vestido":  {{38, 14, 42, 14, 45, 24, 55, 24, 58, 14, 62, 14, 65, 32, 60, 44, 78, 86, 22, 86, 40, 44, 35, 32}},
		"saia":     {{36, 26, 64, 26, 80, 76, 20, 76}},
		"bolsa":    {{20, 46, 80, 46, 85, 80, 15, 80}, {32, 46, 36, 24, 64, 24, 68, 46, 63, 46, 60, 28, 40, 28, 37, 46}},
	}
	fachada = [][]float32{{8, 22, 92, 22, 97, 38, 3, 38}, {10, 42, 58, 42, 58, 84, 10, 84}, {65, 42, 88, 42, 88, 96, 65, 96}}
)

// desenhar preenche os contornos com a cor, sobre um fundo claro do mesmo tom.
func desenhar(largura, altura int, contornos [][]float32, c color.RGBA) *bytes.Buffer {
	clara := func(x uint8) uint8 { return uint8(255 - (255-int(x))/5) }
	m := image.NewRGBA(image.Rect(0, 0, largura, altura))
	draw.Draw(m, m.Bounds(), image.NewUniform(color.RGBA{clara(c.R), clara(c.G), clara(c.B), 255}), image.Point{}, draw.Src)
	r := vector.NewRasterizer(largura, altura)
	for _, p := range contornos {
		for i := 0; i < len(p); i += 2 {
			x, y := p[i]*float32(largura)/100, p[i+1]*float32(altura)/100
			if i == 0 {
				r.MoveTo(x, y)
			} else {
				r.LineTo(x, y)
			}
		}
		r.ClosePath()
	}
	r.Draw(m, m.Bounds(), image.NewUniform(c), image.Point{})
	var b bytes.Buffer
	_ = png.Encode(&b, m) // na memória, não falha
	return &b
}
