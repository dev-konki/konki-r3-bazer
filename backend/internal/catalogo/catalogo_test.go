package catalogo

import (
	"strings"
	"testing"
)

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
