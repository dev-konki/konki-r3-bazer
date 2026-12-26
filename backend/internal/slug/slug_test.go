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
