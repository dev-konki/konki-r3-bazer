package configuracoes

import (
	"strings"
	"testing"
)

func TestConferir(t *testing.T) {
	for nome, tt := range map[string]struct {
		d      Dados
		recusa bool
	}{
		"boa":                {Dados{60, "Campinas", "SP"}, false},
		"prazo curto":        {Dados{14, "Campinas", "SP"}, true},
		"prazo longo":        {Dados{366, "Campinas", "SP"}, true},
		"sem cidade":         {Dados{60, " ", "SP"}, true},
		"cidade longa":       {Dados{60, strings.Repeat("a", 101), "SP"}, true},
		"estado inexistente": {Dados{60, "Campinas", "XX"}, true},
		"sem estado":         {Dados{60, "Campinas", ""}, true},
	} {
		if err := tt.d.conferir(); (err != nil) != tt.recusa {
			t.Errorf("%s: %v", nome, err)
		}
	}
	d := Dados{60, " Porto  Claro ", " sp "}
	if err := d.conferir(); err != nil || d != (Dados{60, "Porto Claro", "SP"}) {
		t.Errorf("= %+v, %v", d, err)
	}
}
