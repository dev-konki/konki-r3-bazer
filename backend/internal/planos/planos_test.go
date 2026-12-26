package planos

import (
	"errors"
	"strings"
	"testing"

	"konkilojaslocais/backend/internal/regras"
)

var base = Dados{Nome: "Vitrine", LimiteProdutos: 50, LimiteUsuarios: 5, PrecoCentavos: 9990, PeriodoMeses: 1, Ativo: true}

func TestConferir(t *testing.T) {
	tests := map[string]struct {
		muda   func(*Dados)
		recusa bool
	}{
		"válido":               {func(*Dados) {}, false},
		"trimestral":           {func(d *Dados) { d.PeriodoMeses = 3 }, false},
		"anual":                {func(d *Dados) { d.PeriodoMeses = 12 }, false},
		"gratuito":             {func(d *Dados) { d.PrecoCentavos = 0 }, false},
		"só o dono":            {func(d *Dados) { d.LimiteUsuarios = 0 }, false},
		"nome no limite":       {func(d *Dados) { d.Nome = strings.Repeat("ã", 40) }, false},
		"nome longo":           {func(d *Dados) { d.Nome = strings.Repeat("ã", 41) }, true},
		"sem nome":             {func(d *Dados) { d.Nome = "  " }, true},
		"sem produtos":         {func(d *Dados) { d.LimiteProdutos = 0 }, true},
		"produtos demais":      {func(d *Dados) { d.LimiteProdutos = 1_000_001 }, true},
		"usuários negativos":   {func(d *Dados) { d.LimiteUsuarios = -1 }, true},
		"usuários demais":      {func(d *Dados) { d.LimiteUsuarios = 10_001 }, true},
		"preço negativo":       {func(d *Dados) { d.PrecoCentavos = -1 }, true},
		"preço alto demais":    {func(d *Dados) { d.PrecoCentavos = 100_000_001 }, true},
		"sem período":          {func(d *Dados) { d.PeriodoMeses = 0 }, true},
		"período desconhecido": {func(d *Dados) { d.PeriodoMeses = 2 }, true},
	}
	for nome, tt := range tests {
		t.Run(nome, func(t *testing.T) {
			d := base
			tt.muda(&d)
			err := d.conferir()
			var r regras.Recusa
			if errors.As(err, &r) != tt.recusa || (err != nil && !tt.recusa) {
				t.Errorf("conferir() = %v, recusa esperada: %v", err, tt.recusa)
			}
		})
	}
	d := base
	d.Nome = "  Plano   Bom "
	if err := d.conferir(); err != nil || d.Nome != "Plano Bom" {
		t.Errorf("nome = %q, %v", d.Nome, err)
	}
}

func TestAplicarSoOQueFoiInformado(t *testing.T) {
	if d := (Mudanca{}).aplicar(base); d != base {
		t.Errorf("mudança vazia = %+v", d)
	}
	zero, falso := 0, false
	quer := base
	quer.LimiteUsuarios, quer.Ativo = 0, false
	if d := (Mudanca{LimiteUsuarios: &zero, Ativo: &falso}).aplicar(base); d != quer {
		t.Errorf("= %+v, esperado %+v", d, quer)
	}
}
