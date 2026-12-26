package empresas

import (
	"errors"
	"strings"
	"testing"

	"konkilojaslocais/backend/internal/regras"
)

func validos() Dados {
	return Dados{Nome: "Loja", Cor: "#5b7a99", Whatsapp: "5511988887777", Cidade: "Campinas", UF: "SP"}
}

func TestConferirDados(t *testing.T) {
	tests := map[string]struct {
		muda   func(*Dados)
		recusa bool
	}{
		"só o obrigatório":       {func(*Dados) {}, false},
		"sem nome":               {func(d *Dados) { d.Nome = " " }, true},
		"sem cidade":             {func(d *Dados) { d.Cidade = "" }, true},
		"estado inexistente":     {func(d *Dados) { d.UF = "XX" }, true},
		"sem WhatsApp":           {func(d *Dados) { d.Whatsapp = "" }, true},
		"segmento da lista":      {func(d *Dados) { d.Segmento = "Streetwear" }, false},
		"segmento desconhecido":  {func(d *Dados) { d.Segmento = "Pneus" }, true},
		"cor em maiúsculas":      {func(d *Dados) { d.Cor = "#AABBCC" }, false},
		"cor inválida":           {func(d *Dados) { d.Cor = "red" }, true},
		"telefone fixo":          {func(d *Dados) { d.Telefone = "(19) 3333-4444" }, false},
		"telefone com letras":    {func(d *Dados) { d.Telefone = "3333-4444 ramal 2" }, true},
		"telefone sem números":   {func(d *Dados) { d.Telefone = "(  ) ----" }, true},
		"descrição no limite":    {func(d *Dados) { d.Descricao = strings.Repeat("ã", 1000) }, false},
		"descrição longa":        {func(d *Dados) { d.Descricao = strings.Repeat("ã", 1001) }, true},
		"endereço longo":         {func(d *Dados) { d.Endereco = strings.Repeat("a", 201) }, true},
		"CNPJ inválido":          {func(d *Dados) { d.CNPJ = "11.222.333/0001-82" }, true},
		"Instagram com espaço":   {func(d *Dados) { d.Instagram = "minha loja" }, true},
		"site com outro esquema": {func(d *Dados) { d.Site = "javascript://x.com/%0aalert(1)" }, true},
	}
	for nome, tt := range tests {
		t.Run(nome, func(t *testing.T) {
			d := validos()
			tt.muda(&d)
			err := d.conferir(Dados{Whatsapp: "551933334444"})
			var r regras.Recusa
			if errors.As(err, &r) != tt.recusa || (err != nil && !tt.recusa) {
				t.Errorf("conferir() = %v, recusa esperada: %v", err, tt.recusa)
			}
		})
	}
	d := validos()
	d.Descricao = " Linha 1\nLinha 2 "
	if err := d.conferir(Dados{}); err != nil || d.Descricao != "Linha 1\nLinha 2" {
		t.Errorf("descrição = %q, %v", d.Descricao, err)
	}
}

func TestWhatsappAntigoNaoImpedeDeMudarOResto(t *testing.T) {
	d := validos()
	d.Whatsapp = "5500900000001"
	if err := d.conferir(Dados{Whatsapp: "5500900000001"}); err != nil {
		t.Error(err)
	}
	if err := d.conferir(validos()); err == nil {
		t.Error("um número novo inválido foi aceito")
	}
}

func TestConferirCNPJ(t *testing.T) {
	for texto, quer := range map[string]string{
		"":                   "",
		"11.222.333/0001-81": "11222333000181",
		"12.abc.345/01de-35": "12ABC34501DE35", // exemplo da Receita para o formato com letras
	} {
		if c, ok := conferirCNPJ(texto); !ok || c != quer {
			t.Errorf("conferirCNPJ(%q) = %q, %v", texto, c, ok)
		}
	}
	for _, texto := range []string{"11222333000182", "11222333000191", "00000000000000", "123", "12ABC34501DEAA", "12ÁBC34501DE35", "11222333000181 9"} {
		if c, ok := conferirCNPJ(texto); ok {
			t.Errorf("conferirCNPJ(%q) aceitou %q", texto, c)
		}
	}
}

func TestConferirInstagram(t *testing.T) {
	for texto, quer := range map[string]string{
		"": "", "@Minha.Loja": "minha.loja", "minha_loja": "minha_loja",
		"https://www.instagram.com/minhaloja/?hl=pt": "minhaloja", "instagram.com/minhaloja": "minhaloja",
	} {
		if s, ok := conferirInstagram(texto); !ok || s != quer {
			t.Errorf("conferirInstagram(%q) = %q, %v", texto, s, ok)
		}
	}
	for _, texto := range []string{"@", "a/b", "loja nova", "https://facebook.com/loja", strings.Repeat("a", 31)} {
		if s, ok := conferirInstagram(texto); ok {
			t.Errorf("conferirInstagram(%q) aceitou %q", texto, s)
		}
	}
}

func TestConferirSite(t *testing.T) {
	for texto, quer := range map[string]string{
		"": "", "minhaloja.com.br": "https://minhaloja.com.br", "http://x.com/a?b=1": "http://x.com/a?b=1",
	} {
		if s, ok := conferirSite(texto); !ok || s != quer {
			t.Errorf("conferirSite(%q) = %q, %v", texto, s, ok)
		}
	}
	for _, texto := range []string{"loja", "javascript:alert(1)", "ftp://x.com", "https://banco.com@x.com", "https://", "https://a b.com", "https://x.com/" + strings.Repeat("a", 200)} {
		if s, ok := conferirSite(texto); ok {
			t.Errorf("conferirSite(%q) aceitou %q", texto, s)
		}
	}
}

func TestDiferencas(t *testing.T) {
	de, para := validos(), validos()
	para.Nome = "Outra"
	antes, depois, err := diferencas(&de, &para)
	if err != nil || len(antes) != 1 || antes["nome"] != "Loja" || len(depois) != 1 || depois["nome"] != "Outra" {
		t.Errorf("= %v, %v, %v", antes, depois, err)
	}
}
