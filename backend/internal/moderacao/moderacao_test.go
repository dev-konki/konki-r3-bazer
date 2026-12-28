package moderacao

import (
	"testing"
	"time"
)

func TestDiasUteis(t *testing.T) {
	for _, x := range []struct {
		de   string
		dias int
		quer string
	}{
		{"2026-12-28", 1, "2026-12-29"}, // segunda
		{"2026-12-28", 5, "2027-01-04"},
		{"2027-01-01", 1, "2027-01-04"}, // sexta
		{"2027-01-02", 1, "2027-01-04"}, // sábado
		{"2027-01-03", 5, "2027-01-08"}, // domingo
	} {
		de, err := time.Parse(time.DateOnly, x.de)
		if err != nil {
			t.Fatal(err)
		}
		if tem := uteis(de, x.dias).Format(time.DateOnly); tem != x.quer {
			t.Errorf("%s + %d = %s, esperado %s", x.de, x.dias, tem, x.quer)
		}
	}
}
