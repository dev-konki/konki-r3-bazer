package auditoria

import "testing"

func TestDiferencas(t *testing.T) {
	type x struct {
		Nome  string   `json:"nome"`
		Preco *int     `json:"preco"`
		Tags  []string `json:"tags"`
	}
	dez := 10
	antes, depois, err := Diferencas(x{"A", nil, []string{"a"}}, x{"B", &dez, []string{"a"}})
	if err != nil || len(antes) != 2 || antes["nome"] != "A" || antes["preco"] != nil || depois["nome"] != "B" || depois["preco"] != 10.0 {
		t.Errorf("= %v, %v, %v", antes, depois, err)
	}
	if antes, depois, _ := Diferencas(x{Nome: "A"}, x{Nome: "A"}); len(antes)+len(depois) != 0 {
		t.Errorf("iguais = %v, %v", antes, depois)
	}
}
