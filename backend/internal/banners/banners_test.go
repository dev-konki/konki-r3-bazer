package banners

import (
	"strings"
	"testing"
)

func TestConferir(t *testing.T) {
	c := Campos{Titulo: "  Chegou  a jaqueta ", Texto: " Três  tamanhos "}
	if err := c.conferir(); err != nil || c != (Campos{"Chegou a jaqueta", "Três tamanhos"}) {
		t.Errorf("campos = %+v, %v", c, err)
	}
	no := Campos{strings.Repeat("é", 60), strings.Repeat("é", 120)}
	if err := no.conferir(); err != nil {
		t.Errorf("no limite: %v", err)
	}
	if err := (&Campos{Titulo: "Só o título"}).conferir(); err != nil {
		t.Errorf("sem texto: %v", err)
	}
	for nome, c := range map[string]Campos{
		"sem título":   {" ", "x"},
		"título longo": {strings.Repeat("é", 61), ""},
		"texto longo":  {"T", strings.Repeat("é", 121)},
	} {
		if c.conferir() == nil {
			t.Errorf("%s foi aceito", nome)
		}
	}
}
