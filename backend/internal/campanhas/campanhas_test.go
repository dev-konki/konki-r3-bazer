package campanhas

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"konkilojaslocais/backend/internal/descontos"
)

func TestConferir(t *testing.T) {
	periodo := descontos.Periodo{Inicio: "2026-12-01", Fim: "2026-12-31"}
	daLoja := Campos{Titulo: "  Festa  junina ", Texto: " Tudo  xadrez ", Periodo: periodo, Produtos: []string{"b", "a", "b"}, Espaco: "busca", MaximoPorLoja: 3}
	if err := daLoja.conferir(false); err != nil {
		t.Fatal(err)
	}
	if daLoja.Titulo != "Festa junina" || daLoja.Texto != "Tudo xadrez" || !slices.Equal(daLoja.Produtos, []string{"a", "b"}) || daLoja.Espaco != "" || daLoja.MaximoPorLoja != 0 {
		t.Errorf("da loja = %+v", daLoja)
	}
	doSite := Campos{Titulo: "Festa", Periodo: periodo, Produtos: []string{"a"}, Espaco: "busca", MaximoPorLoja: 100}
	if err := doSite.conferir(true); err != nil || doSite.Produtos != nil {
		t.Errorf("do site = %+v, %v", doSite, err)
	}

	muitos := make([]string, 201)
	for i := range muitos {
		muitos[i] = fmt.Sprint(i)
	}
	for nome, x := range map[string]struct {
		doSite bool
		mudar  func(*Campos)
	}{
		"sem título":        {false, func(c *Campos) { c.Titulo = " " }},
		"título longo":      {false, func(c *Campos) { c.Titulo = strings.Repeat("é", 61) }},
		"texto longo":       {false, func(c *Campos) { c.Texto = strings.Repeat("é", 121) }},
		"sem produtos":      {false, func(c *Campos) { c.Produtos = nil }},
		"produtos demais":   {false, func(c *Campos) { c.Produtos = muitos }},
		"fim antes":         {false, func(c *Campos) { c.Fim = "2026-11-30" }},
		"sem data":          {false, func(c *Campos) { c.Inicio = "" }},
		"mais de um ano":    {true, func(c *Campos) { c.Fim = "2027-12-02" }},
		"espaço inventado":  {true, func(c *Campos) { c.Espaco = "rodape" }},
		"sem espaço":        {true, func(c *Campos) { c.Espaco = "" }},
		"sem máximo":        {true, func(c *Campos) { c.MaximoPorLoja = 0 }},
		"máximo alto":       {true, func(c *Campos) { c.MaximoPorLoja = 101 }},
		"título, no site":   {true, func(c *Campos) { c.Titulo = "" }},
		"máximo, do avesso": {true, func(c *Campos) { c.MaximoPorLoja = -1 }},
	} {
		c := Campos{Titulo: strings.Repeat("é", 60), Texto: strings.Repeat("é", 120), Periodo: periodo, Produtos: muitos[:200], Espaco: "busca", MaximoPorLoja: 1}
		if err := c.conferir(x.doSite); err != nil {
			t.Fatalf("%s: o ponto de partida foi recusado: %v", nome, err)
		}
		c.Espaco, c.MaximoPorLoja = "busca", 1
		x.mudar(&c)
		if c.conferir(x.doSite) == nil {
			t.Errorf("%s foi aceito", nome)
		}
	}
}
