package contas

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"konkilojaslocais/backend/internal/regras"
)

func TestPode(t *testing.T) {
	if !(Acesso{Dono: true}).Pode(GerenciarEquipe) {
		t.Error("o dono pode tudo")
	}
	membro := Acesso{Permissoes: []string{"produtos.editar"}}
	if !membro.Pode("produtos.editar") || membro.Pode(GerenciarEquipe) {
		t.Error("a equipe só pode o que foi permitido")
	}
}

func TestLojaDoUsuario(t *testing.T) {
	u := Usuario{AdminPlataforma: true, Lojas: []Acesso{{ID: "a", Nome: "A"}}}
	if l, err := u.Loja("a"); err != nil || l.Nome != "A" {
		t.Errorf("Loja(a) = %+v, %v", l, err)
	}
	// Administrar a plataforma não dá acesso às lojas.
	if _, err := u.Loja("b"); !errors.Is(err, regras.ErrNaoEncontrado) {
		t.Errorf("Loja(b) = %v, esperado regras.ErrNaoEncontrado", err)
	}
}

func TestConferirConvite(t *testing.T) {
	base := Convite{Nome: "Ana Lima", Email: "ana@x.com", Cargo: "Vendedora"}
	tests := map[string]struct {
		muda   func(*Convite)
		recusa bool
	}{
		"válido":                 {func(*Convite) {}, false},
		"nome no limite":         {func(c *Convite) { c.Nome = strings.Repeat("ã", 100) }, false},
		"nome longo":             {func(c *Convite) { c.Nome = strings.Repeat("ã", 101) }, true},
		"nome só com espaços":    {func(c *Convite) { c.Nome = "  " }, true},
		"sem e-mail":             {func(c *Convite) { c.Email = "" }, true},
		"e-mail com nome":        {func(c *Convite) { c.Email = "Ana <ana@x.com>" }, true},
		"e-mail longo":           {func(c *Convite) { c.Email = strings.Repeat("a", 200) + "@x.com" }, true},
		"sem cargo":              {func(c *Convite) { c.Cargo = " " }, true},
		"cargo no limite":        {func(c *Convite) { c.Cargo = strings.Repeat("ç", 60) }, false},
		"cargo longo":            {func(c *Convite) { c.Cargo = strings.Repeat("ç", 61) }, true},
		"permissão desconhecida": {func(c *Convite) { c.Permissoes = []string{"produtos.editar", "admin"} }, true},
		"todas as permissões":    {func(c *Convite) { c.Permissoes = Permissoes }, false},
	}
	for nome, tt := range tests {
		t.Run(nome, func(t *testing.T) {
			c := base
			tt.muda(&c)
			err := c.conferir()
			var r regras.Recusa
			if errors.As(err, &r) != tt.recusa || (err != nil && !tt.recusa) {
				t.Errorf("conferir() = %v, recusa esperada: %v", err, tt.recusa)
			}
		})
	}
}

func TestConferirConviteNormaliza(t *testing.T) {
	enviadas := []string{"produtos.publicar", "loja.editar", "produtos.publicar"}
	c := Convite{Nome: "  Ana   Lima ", Email: " Ana@X.com ", Cargo: " Vendedora ", Permissoes: enviadas}
	if err := c.conferir(); err != nil {
		t.Fatal(err)
	}
	if c.Nome != "Ana Lima" || c.Email != "ana@x.com" || c.Cargo != "Vendedora" {
		t.Errorf("convite = %+v", c)
	}
	if !slices.Equal(c.Permissoes, []string{"loja.editar", "produtos.publicar"}) {
		t.Errorf("permissões = %v", c.Permissoes)
	}
	if enviadas[0] != "produtos.publicar" {
		t.Error("a lista original foi alterada")
	}
}

func TestPermissoesVaziasNaoViramNulo(t *testing.T) {
	c := Convite{Nome: "Ana", Email: "ana@x.com", Cargo: "Vendedora"}
	if err := c.conferir(); err != nil || c.Permissoes == nil {
		t.Errorf("permissões = %v, erro = %v", c.Permissoes, err)
	}
}
