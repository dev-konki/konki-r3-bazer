package configuracoes

import (
	"strings"
	"testing"
)

func TestConferir(t *testing.T) {
	sete, menos, demais, zero := 7, -1, 31, 0
	for nome, tt := range map[string]struct {
		d      Dados
		recusa bool
	}{
		"boa":                {Dados{60, &sete, "Campinas", "SP"}, false},
		"prazo curto":        {Dados{14, &sete, "Campinas", "SP"}, true},
		"prazo longo":        {Dados{366, &sete, "Campinas", "SP"}, true},
		"sem tolerância":     {Dados{60, nil, "Campinas", "SP"}, true},
		"tolerância menor":   {Dados{60, &menos, "Campinas", "SP"}, true},
		"tolerância maior":   {Dados{60, &demais, "Campinas", "SP"}, true},
		"tolerância zero":    {Dados{60, &zero, "Campinas", "SP"}, false},
		"sem cidade":         {Dados{60, &sete, " ", "SP"}, true},
		"cidade longa":       {Dados{60, &sete, strings.Repeat("a", 101), "SP"}, true},
		"estado inexistente": {Dados{60, &sete, "Campinas", "XX"}, true},
		"sem estado":         {Dados{60, &sete, "Campinas", ""}, true},
	} {
		if err := tt.d.conferir(); (err != nil) != tt.recusa {
			t.Errorf("%s: %v", nome, err)
		}
	}
	d := Dados{60, &sete, " Porto  Claro ", " sp "}
	if err := d.conferir(); err != nil || d != (Dados{60, &sete, "Porto Claro", "SP"}) {
		t.Errorf("= %+v, %v", d, err)
	}
}
