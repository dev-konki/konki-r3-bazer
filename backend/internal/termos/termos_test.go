package termos

import (
	"os"
	"strings"
	"testing"
	"time"
)

func TestVersao(t *testing.T) {
	if _, err := time.Parse(time.DateOnly, Versao); err != nil {
		t.Error(err)
	}
	if Conferir(Versao) != nil {
		t.Error("recusou a versão atual")
	}
	for _, v := range []string{"", "2020-01-01"} {
		if Conferir(v) == nil {
			t.Errorf("aceitou %q", v)
		}
	}
}

// Se o site mostrasse outra versão, ninguém conseguiria aceitar.
func TestVersaoDoSite(t *testing.T) {
	texto, err := os.ReadFile("../../../frontend/app/utils/termos.ts")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(texto), "'"+Versao+"'") {
		t.Errorf("frontend/app/utils/termos.ts não traz a versão %s", Versao)
	}
}
