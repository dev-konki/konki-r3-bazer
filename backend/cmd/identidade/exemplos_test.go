package main

import (
	"image/png"
	"testing"
)

func TestExemplosTemDesenhoESubcategoria(t *testing.T) {
	for _, v := range vitrines {
		for _, x := range v.itens {
			if len(pecas[x.peca]) == 0 || len(x.cores) == 0 || x.subcategoria == "" {
				t.Errorf("%s: %+v", v.slug, x)
			}
		}
	}
	m, err := png.Decode(desenhar(60, 80, pecas["saia"], preta.rgb))
	if err != nil {
		t.Fatal(err)
	}
	if m.At(30, 40) != preta.rgb || m.At(2, 2) == preta.rgb {
		t.Errorf("centro %v, canto %v", m.At(30, 40), m.At(2, 2))
	}
}
