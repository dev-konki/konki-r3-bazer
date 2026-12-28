package configuracoes

import (
	"strings"
	"testing"
)

func TestConferirCobranca(t *testing.T) {
	for nome, tt := range map[string]struct {
		d      Cobranca
		recusa bool
	}{
		"boa":               {Cobranca{15, "Pix"}, false},
		"sem instruções":    {Cobranca{1, ""}, false},
		"zero dias":         {Cobranca{0, ""}, true},
		"dias demais":       {Cobranca{21, ""}, true},
		"instruções longas": {Cobranca{15, strings.Repeat("á", 1001)}, true},
	} {
		if err := tt.d.conferir(); (err != nil) != tt.recusa {
			t.Errorf("%s: %v", nome, err)
		}
	}
	d := Cobranca{15, "  Pix:\r\nabc \n"}
	if err := d.conferir(); err != nil || d.ComoPagar != "Pix:\nabc" {
		t.Errorf("= %q, %v", d.ComoPagar, err)
	}
}
