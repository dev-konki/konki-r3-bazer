package vitrine

import "context"

type Inicio struct {
	Secoes []Secao `json:"secoes"`
	// Campanhas do site, nos dois espaços da página.
	NoTopo []Faixa `json:"noTopo"`
	NoMeio []Faixa `json:"noMeio"`
}

// Inicio não traz produtos, lojas nem coleções: a página leva às campanhas, às subcategorias e à lista de lojas.
func (v *Vitrine) Inicio(ctx context.Context) (i Inicio, err error) {
	if i.Secoes, err = v.secoes(ctx, ""); err != nil {
		return i, err
	}
	if i.NoTopo, err = v.faixas(ctx, "", "inicio-topo"); err != nil {
		return i, err
	}
	i.NoMeio, err = v.faixas(ctx, "", "inicio-meio")
	return i, err
}
