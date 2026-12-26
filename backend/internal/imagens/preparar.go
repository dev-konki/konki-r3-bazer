// Package imagens confere as fotos enviadas, gera as versões menores e as guarda.
package imagens

import (
	"bytes"
	"encoding/binary"
	"image"
	"image/color"
	"image/jpeg"
	_ "image/png" // aceita PNG
	"io"
	"slices"

	"golang.org/x/image/draw"
	_ "golang.org/x/image/webp" // aceita WebP

	"konkilojaslocais/backend/internal/regras"
)

const (
	TamanhoMaximo = 10 << 20
	// Um arquivo pequeno pode virar uma imagem enorme na memória.
	pixelsMaximos = 50_000_000

	recusaFormato = regras.Recusa("Envie uma imagem JPG, PNG ou WebP.")
	recusaTamanho = regras.Recusa("A imagem pode ter até 10 MB.")
)

// Cada foto em preparo ocupa muita memória: as demais esperam.
var vagas = make(chan struct{}, 2)

// preparar devolve um JPEG novo para cada lado máximo pedido, sem ampliar.
// Refazer a imagem descarta o que vier escondido nela, inclusive a localização de onde foi tirada.
func preparar(r io.Reader, lados []int) (map[int][]byte, error) {
	original, err := io.ReadAll(io.LimitReader(r, TamanhoMaximo+1))
	if err != nil {
		return nil, recusaFormato
	}
	if len(original) > TamanhoMaximo {
		return nil, recusaTamanho
	}
	medidas, formato, err := image.DecodeConfig(bytes.NewReader(original))
	if err != nil || medidas.Width < 1 || medidas.Height < 1 {
		return nil, recusaFormato
	}
	if medidas.Width*medidas.Height > pixelsMaximos {
		return nil, regras.Recusa("A imagem tem dimensões grandes demais.")
	}

	vagas <- struct{}{}
	defer func() { <-vagas }()
	img, _, err := image.Decode(bytes.NewReader(original))
	if err != nil {
		return nil, recusaFormato
	}
	orientacao := 1
	if formato == "jpeg" {
		orientacao = orientacaoExif(original)
	}

	// Da maior para a menor, cada uma feita da anterior: é bem mais rápido.
	lados = slices.Clone(lados)
	slices.SortFunc(lados, func(a, b int) int { return b - a })
	versoes := map[int][]byte{}
	for i, lado := range lados {
		menor := reduzir(img, lado)
		if i == 0 {
			menor = girar(menor, orientacao)
		}
		img = menor
		var b bytes.Buffer
		if err := jpeg.Encode(&b, menor, &jpeg.Options{Quality: 82}); err != nil {
			return nil, err
		}
		versoes[lado] = b.Bytes()
	}
	return versoes, nil
}

// reduzir põe a imagem sobre fundo branco, porque o JPEG não tem transparência.
func reduzir(img image.Image, lado int) *image.RGBA {
	l, a := img.Bounds().Dx(), img.Bounds().Dy()
	if maior := max(l, a); maior > lado {
		l, a = max(1, l*lado/maior), max(1, a*lado/maior)
	}
	r := image.NewRGBA(image.Rect(0, 0, l, a))
	draw.Draw(r, r.Bounds(), image.NewUniform(color.White), image.Point{}, draw.Src)
	draw.CatmullRom.Scale(r, r.Bounds(), img, img.Bounds(), draw.Over, nil)
	return r
}

// girar aplica a orientação: o celular grava a foto deitada e só anota como ela deve ser vista.
func girar(img *image.RGBA, orientacao int) *image.RGBA {
	if orientacao < 2 || orientacao > 8 {
		return img
	}
	l, a := img.Bounds().Dx(), img.Bounds().Dy()
	r := image.NewRGBA(image.Rect(0, 0, l, a))
	if orientacao >= 5 {
		r = image.NewRGBA(image.Rect(0, 0, a, l))
	}
	for y := range r.Bounds().Dy() {
		for x := range r.Bounds().Dx() {
			var ox, oy int
			switch orientacao {
			case 2:
				ox, oy = l-1-x, y
			case 3:
				ox, oy = l-1-x, a-1-y
			case 4:
				ox, oy = x, a-1-y
			case 5:
				ox, oy = y, x
			case 6:
				ox, oy = y, a-1-x
			case 7:
				ox, oy = l-1-y, a-1-x
			case 8:
				ox, oy = l-1-y, x
			}
			r.SetRGBA(x, y, img.RGBAAt(ox, oy))
		}
	}
	return r
}

// orientacaoExif lê só esse dado do JPEG. Qualquer coisa fora do esperado vale como foto em pé.
func orientacaoExif(b []byte) int {
	for i := 2; i+4 <= len(b) && b[i] == 0xFF && b[i+1] != 0xDA; {
		tamanho := int(binary.BigEndian.Uint16(b[i+2:]))
		if tamanho < 2 || i+2+tamanho > len(b) {
			return 1
		}
		trecho := b[i+4 : i+2+tamanho]
		if b[i+1] == 0xE1 && bytes.HasPrefix(trecho, []byte("Exif\x00\x00")) {
			return orientacaoTiff(trecho[6:])
		}
		i += 2 + tamanho
	}
	return 1
}

func orientacaoTiff(t []byte) int {
	if len(t) < 8 {
		return 1
	}
	var ordem binary.ByteOrder = binary.LittleEndian
	if string(t[:2]) == "MM" {
		ordem = binary.BigEndian
	}
	inicio := int64(ordem.Uint32(t[4:]))
	if inicio+2 > int64(len(t)) {
		return 1
	}
	campos := t[inicio:]
	for n, i := int(ordem.Uint16(campos)), 0; i < n; i++ {
		p := 2 + i*12
		if p+12 > len(campos) {
			return 1
		}
		if ordem.Uint16(campos[p:]) == 0x0112 {
			if o := int(ordem.Uint16(campos[p+8:])); o >= 1 && o <= 8 {
				return o
			}
			return 1
		}
	}
	return 1
}
