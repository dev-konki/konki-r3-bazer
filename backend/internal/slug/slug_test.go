package slug

import "testing"

func TestCriar(t *testing.T) {
	for texto, quer := range map[string]string{
		"Feminino":              "feminino",
		"Calças & Bermudas":     "calcas-bermudas",
		"  Acessórios (novos) ": "acessorios-novos",
		"ÓCULOS 2":              "oculos-2",
		"moda-praia":            "moda-praia",
		"!!!":                   "",
		"":                      "",
	} {
		if slug := Criar(texto); slug != quer {
			t.Errorf("Criar(%q) = %q, esperado %q", texto, slug, quer)
		}
	}
}

func TestLivre(t *testing.T) {
	for _, x := range []struct {
		usados []string
		quer   string
	}{{nil, "verao"}, {[]string{"verao-2"}, "verao"}, {[]string{"verao"}, "verao-2"}, {[]string{"verao-2", "verao", "verao-4"}, "verao-3"}} {
		if livre := Livre("verao", x.usados); livre != x.quer {
			t.Errorf("com %v = %q, esperado %q", x.usados, livre, x.quer)
		}
	}
}
