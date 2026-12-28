package cupons

import "testing"

func TestLerCodigo(t *testing.T) {
	for texto, quer := range map[string]string{"Verão 10": "VERAO10", " bem-vindo ": "BEMVINDO", "10%": "10", "": "", "ção": "CAO"} {
		if r := LerCodigo(texto); r != quer {
			t.Errorf("%q = %q, esperado %q", texto, r, quer)
		}
	}
}

func TestLerTelefone(t *testing.T) {
	for texto, quer := range map[string]string{
		"(11) 98765-4321": "11987654321", "+55 11 98765-4321": "11987654321", "1133334444": "1133334444", "551133334444": "1133334444",
		"55987654321": "55987654321", // DDD 55, sem o código do país
		"987654321":   "", "011987654321": "", "0133334444": "", "": "", "1198765432100": "",
	} {
		if r := lerTelefone(texto); r != quer {
			t.Errorf("%q = %q, esperado %q", texto, r, quer)
		}
	}
}

func TestReais(t *testing.T) {
	for n, quer := range map[int64]string{5: "R$ 0,05", 12345: "R$ 123,45", 123456: "R$ 1.234,56", 123456789: "R$ 1.234.567,89"} {
		if r := Reais(n); r != quer {
			t.Errorf("%d = %q, esperado %q", n, r, quer)
		}
	}
}

func TestComDesconto(t *testing.T) {
	for _, x := range []struct {
		centavos int64
		tipo     string
		quanto   int64
		quer     int64
	}{{9990, "percentual", 15, 8492}, {10000, "percentual", 99, 100}, {5000, "valor", 1500, 3500}, {1000, "valor", 1500, 0}} {
		if r := ComDesconto(x.centavos, x.tipo, x.quanto); r != x.quer {
			t.Errorf("%+v = %d", x, r)
		}
	}
}
