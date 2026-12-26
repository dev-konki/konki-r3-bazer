package empresas

import (
	"errors"
	"strings"
	"testing"

	"konkilojaslocais/backend/internal/regras"
)

func nova() NovaLoja {
	return NovaLoja{
		Empresa: &NovaEmpresa{Nome: "Moda Sul", Dono: NovoDono{Nome: "Ana Lima", Email: "ana@x.com"}},
		Nome:    "Loja da Ana", Whatsapp: "(11) 98888-7777", Cidade: "Campinas", UF: "SP",
	}
}

func TestConferirLoja(t *testing.T) {
	tests := map[string]struct {
		muda   func(*NovaLoja)
		recusa bool
	}{
		"empresa nova":        {func(*NovaLoja) {}, false},
		"empresa existente":   {func(n *NovaLoja) { n.Empresa, n.EmpresaID = nil, "e1" }, false},
		"sem empresa":         {func(n *NovaLoja) { n.Empresa = nil }, true},
		"nova e existente":    {func(n *NovaLoja) { n.EmpresaID = "e1" }, true},
		"empresa sem nome":    {func(n *NovaLoja) { n.Empresa.Nome = " " }, true},
		"dono sem nome":       {func(n *NovaLoja) { n.Empresa.Dono.Nome = "" }, true},
		"dono sem e-mail":     {func(n *NovaLoja) { n.Empresa.Dono.Email = "ana" }, true},
		"sem nome":            {func(n *NovaLoja) { n.Nome = "" }, true},
		"nome longo":          {func(n *NovaLoja) { n.Nome = strings.Repeat("a", 101) }, true},
		"nome sem letras":     {func(n *NovaLoja) { n.Nome = "***" }, true},
		"nome só no endereço": {func(n *NovaLoja) { n.Nome, n.Slug = "***", "tres-estrelas" }, false},
		"sem cidade":          {func(n *NovaLoja) { n.Cidade = "" }, true},
		"estado inexistente":  {func(n *NovaLoja) { n.UF = "XX" }, true},
		"estado incompleto":   {func(n *NovaLoja) { n.UF = "S" }, true},
		"estado com espaço":   {func(n *NovaLoja) { n.UF = "P " }, true},
		"sem WhatsApp":        {func(n *NovaLoja) { n.Whatsapp = "" }, true},
		"endereço longo":      {func(n *NovaLoja) { n.Endereco = strings.Repeat("a", 201) }, true},
	}
	for nome, tt := range tests {
		t.Run(nome, func(t *testing.T) {
			n := nova()
			tt.muda(&n)
			err := n.conferir()
			var r regras.Recusa
			if errors.As(err, &r) != tt.recusa || (err != nil && !tt.recusa) {
				t.Errorf("conferir() = %v, recusa esperada: %v", err, tt.recusa)
			}
		})
	}
}

func TestConferirLojaArrumaOsDados(t *testing.T) {
	n := nova()
	n.Nome, n.UF, n.Empresa.Dono.Email = "  Bella   Moda ", " sp ", " Ana@X.com "
	if err := n.conferir(); err != nil {
		t.Fatal(err)
	}
	if n.Nome != "Bella Moda" || n.Slug != "bella-moda" || n.UF != "SP" || n.Whatsapp != "5511988887777" || n.Empresa.Dono.Email != "ana@x.com" {
		t.Errorf("= %+v, dono %+v", n, n.Empresa.Dono)
	}
	n.Slug = "Bella Moda Centro"
	if err := n.conferir(); err != nil || n.Slug != "bella-moda-centro" {
		t.Errorf("slug = %q, %v", n.Slug, err)
	}
}

func TestConferirWhatsapp(t *testing.T) {
	for texto, quer := range map[string]string{
		"(11) 98888-7777":    "5511988887777",
		"+55 11 98888-7777":  "5511988887777",
		"1133334444":         "551133334444",
		"(55) 99999-8888":    "5555999998888", // DDD 55, no Rio Grande do Sul
		"5555999998888":      "5555999998888",
		"98888-7777":         "",
		"+1 212 555 0100 99": "",
		"011988887777":       "",
		"abc":                "",
	} {
		if n, ok := conferirWhatsapp(texto); ok != (quer != "") || ok && n != quer {
			t.Errorf("conferirWhatsapp(%q) = %q, %v; esperado %q", texto, n, ok, quer)
		}
	}
}
