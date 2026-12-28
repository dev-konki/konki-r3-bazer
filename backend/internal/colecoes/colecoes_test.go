package colecoes

import (
	"fmt"
	"slices"
	"strings"
	"testing"
)

func TestConferir(t *testing.T) {
	c := Campos{Nome: "  Verão  leve ", Descricao: " Linho  e viscose ", Produtos: []string{"b", "a", "b"}}
	if err := c.conferir(); err != nil || c.Nome != "Verão leve" || c.Descricao != "Linho e viscose" || !slices.Equal(c.Produtos, []string{"a", "b"}) {
		t.Errorf("campos = %+v, %v", c, err)
	}
	muitos := make([]string, 201)
	for i := range muitos {
		muitos[i] = fmt.Sprint(i)
	}
	no := Campos{Nome: strings.Repeat("é", 60), Descricao: strings.Repeat("é", 120), Produtos: muitos[:200]}
	if err := no.conferir(); err != nil {
		t.Errorf("no limite: %v", err)
	}
	for nome, c := range map[string]Campos{
		"sem nome":        {Nome: " ", Produtos: []string{"a"}},
		"nome longo":      {Nome: strings.Repeat("é", 61), Produtos: []string{"a"}},
		"descrição longa": {Nome: "V", Descricao: strings.Repeat("é", 121), Produtos: []string{"a"}},
		"sem produtos":    {Nome: "V"},
		"produtos demais": {Nome: "V", Produtos: muitos},
	} {
		if c.conferir() == nil {
			t.Errorf("%s foi aceito", nome)
		}
	}
}
