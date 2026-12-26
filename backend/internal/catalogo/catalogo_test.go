package catalogo

import (
	"strings"
	"testing"
)

func TestCriarSlug(t *testing.T) {
	for texto, quer := range map[string]string{
		"Feminino":              "feminino",
		"Calças & Bermudas":     "calcas-bermudas",
		"  Acessórios (novos) ": "acessorios-novos",
		"ÓCULOS 2":              "oculos-2",
		"moda-praia":            "moda-praia",
		"!!!":                   "",
		"":                      "",
	} {
		if slug := criarSlug(texto); slug != quer {
			t.Errorf("criarSlug(%q) = %q, esperado %q", texto, slug, quer)
		}
	}
}

func TestConferirNome(t *testing.T) {
	if nome, slug, err := conferirNome("  Moda   Praia "); err != nil || nome != "Moda Praia" || slug != "moda-praia" {
		t.Errorf("= %q, %q, %v", nome, slug, err)
	}
	if _, _, err := conferirNome(strings.Repeat("ç", 60)); err != nil {
		t.Errorf("60 letras: %v", err)
	}
	for _, nome := range []string{"", "   ", "&&", strings.Repeat("ç", 61)} {
		if _, _, err := conferirNome(nome); err == nil {
			t.Errorf("aceitou %q", nome)
		}
	}
}
