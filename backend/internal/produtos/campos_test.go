package produtos

import (
	"errors"
	"fmt"
	"reflect"
	"strings"
	"testing"

	"konkilojaslocais/backend/internal/regras"
)

func muitos(n int, f func(i int) string) (r []string) {
	for i := range n {
		r = append(r, f(i))
	}
	return r
}

func TestConferir(t *testing.T) {
	preco := func(c int64) *int64 { return &c }
	numerada := func(i int) string { return fmt.Sprint("t", i) }
	tests := map[string]struct {
		muda   func(*Campos)
		recusa bool
	}{
		"só o nome":                  {func(*Campos) {}, false},
		"sem nome":                   {func(c *Campos) { c.Nome = " " }, true},
		"nome sem letras":            {func(c *Campos) { c.Nome = "!!!" }, true},
		"nome longo":                 {func(c *Campos) { c.Nome = strings.Repeat("ã", 121) }, true},
		"descrição longa":            {func(c *Campos) { c.Descricao = strings.Repeat("a", 5001) }, true},
		"marca longa":                {func(c *Campos) { c.Marca = strings.Repeat("a", 61) }, true},
		"referência longa":           {func(c *Campos) { c.Referencia = strings.Repeat("a", 61) }, true},
		"um centavo":                 {func(c *Campos) { c.PrecoCentavos = preco(1) }, false},
		"preço zero":                 {func(c *Campos) { c.PrecoCentavos = preco(0) }, true},
		"preço negativo":             {func(c *Campos) { c.PrecoCentavos = preco(-1) }, true},
		"preço alto demais":          {func(c *Campos) { c.PrecoCentavos = preco(100_000_001) }, true},
		"10 tags":                    {func(c *Campos) { c.Tags = muitos(10, numerada) }, false},
		"11 tags":                    {func(c *Campos) { c.Tags = muitos(11, numerada) }, true},
		"tag sem letras":             {func(c *Campos) { c.Tags = []string{"!!"} }, true},
		"tag longa":                  {func(c *Campos) { c.Tags = []string{strings.Repeat("a", 31)} }, true},
		"característica pela metade": {func(c *Campos) { c.Caracteristicas = []Caracteristica{{"Tecido", ""}} }, true},
		"21 características": {func(c *Campos) {
			c.Caracteristicas = make([]Caracteristica, 0)
			for range 21 {
				c.Caracteristicas = append(c.Caracteristicas, Caracteristica{"a", "b"})
			}
		}, true},
		"variação sem opções":   {func(c *Campos) { c.Variacoes = []Variacao{{"Cor", []string{" "}}} }, true},
		"opções sem tipo":       {func(c *Campos) { c.Variacoes = []Variacao{{"", []string{"Azul"}}} }, true},
		"opção longa":           {func(c *Campos) { c.Variacoes = []Variacao{{"Cor", []string{strings.Repeat("a", 41)}}} }, true},
		"51 opções":             {func(c *Campos) { c.Variacoes = []Variacao{{"Cor", muitos(51, numerada)}} }, true},
		"mesmo tipo duas vezes": {func(c *Campos) { c.Variacoes = []Variacao{{"Cor", []string{"A"}}, {"cor", []string{"B"}}} }, true},
		"6 variações": {func(c *Campos) {
			for i := range 6 {
				c.Variacoes = append(c.Variacoes, Variacao{numerada(i), []string{"A"}})
			}
		}, true},
	}
	for nome, tt := range tests {
		t.Run(nome, func(t *testing.T) {
			c := Campos{Nome: "Vestido"}
			tt.muda(&c)
			err := c.conferir()
			var r regras.Recusa
			if errors.As(err, &r) != tt.recusa || (err != nil && !tt.recusa) {
				t.Errorf("conferir() = %v, recusa esperada: %v", err, tt.recusa)
			}
		})
	}
}

func TestConferirArruma(t *testing.T) {
	c := Campos{
		Nome: "  Vestido   midi ", Descricao: " a\nb ",
		Tags:            []string{" Verão ", "verao", "", "#Linho", "Festa  Junina"},
		Caracteristicas: []Caracteristica{{" Tecido ", "100%  linho"}, {"", " "}},
		Variacoes:       []Variacao{{" Cor ", []string{"Azul", " azul", "", "Verde  água"}}, {"", nil}},
	}
	if err := c.conferir(); err != nil {
		t.Fatal(err)
	}
	quer := Campos{
		Nome: "Vestido midi", Descricao: "a\nb",
		Tags:            []string{"verão", "linho", "festa junina"},
		Caracteristicas: []Caracteristica{{"Tecido", "100% linho"}},
		Variacoes:       []Variacao{{"Cor", []string{"Azul", "Verde água"}}},
	}
	if !reflect.DeepEqual(c, quer) {
		t.Errorf("= %+v\nesperado %+v", c, quer)
	}
	// Vazias viram [], e não null.
	vazio := Campos{Nome: "X"}
	if err := vazio.conferir(); err != nil || vazio.Tags == nil || vazio.Caracteristicas == nil || vazio.Variacoes == nil {
		t.Errorf("vazio = %+v, %v", vazio, err)
	}
}
