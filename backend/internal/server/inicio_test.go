package server

import (
	"fmt"
	"slices"
	"testing"
)

func TestPaginaInicial(t *testing.T) {
	c := cenarioBusca(t)
	// Um terceiro produto da primeira loja, mais antigo que a camisa da outra.
	c.executar(`INSERT INTO produtos (loja_id, subcategoria_id, nome, slug, busca, publicado_ate, publicado_em)
		SELECT '` + loja + `', id, 'Terceiro', 'terceiro', 'terceiro', ` + hojeSQL + ` + 5, now() - interval '9 hours' FROM subcategorias WHERE slug = 'saias'`)
	ver := func(recentes, lojas, secoes []string) {
		t.Helper()
		i := c.pedir("", "GET", "/vitrine/inicio", "", 200)
		for campo, quer := range map[string][]string{"recentes": recentes, "lojas": lojas, "secoes": secoes} {
			if n := nomesEm(i[campo]); !slices.Equal(n, quer) {
				t.Errorf("%s = %v, esperado %v", campo, n, quer)
			}
		}
	}
	ver([]string{"Vestido Midi", "Saia", "Camisa"}, []string{"Ateliê Aurora", "Trilho"}, []string{"Vestidos", "Saias", "Camisas"})

	// O atalho de cada subcategoria leva a foto do produto mais recente que tem uma.
	fotoDasSaias := func(quer string) {
		t.Helper()
		if f := c.pedir("", "GET", "/vitrine/inicio", "", 200)["secoes"].([]any)[1].(map[string]any)["foto"]; f != quer {
			t.Errorf("foto das saias = %v, esperado %q", f, quer)
		}
	}
	fotoDasSaias("")
	fotografar := func(produto, arquivo string, ordem int) {
		c.executar(fmt.Sprintf(`INSERT INTO produto_imagens (produto_id, arquivo, ordem) SELECT id, '%s', %d FROM produtos WHERE slug = '%s'`, arquivo, ordem, produto))
	}
	fotografar("terceiro", "antiga", 1)
	fotoDasSaias("antiga")
	fotografar("saia", "segunda", 2)
	fotografar("saia", "principal", 1)
	fotoDasSaias("principal")
	c.executar(`UPDATE produtos SET publicado_ate = NULL WHERE slug = 'saia'`)
	fotoDasSaias("antiga") // o que saiu da vitrine não aparece
	c.executar(`UPDATE produtos SET publicado_ate = ` + hojeSQL + ` + 5 WHERE slug = 'saia'`)

	// Quem renova volta ao começo.
	c.executar(`UPDATE produtos SET publicado_em = now() WHERE slug = 'camisa'`)
	ver([]string{"Camisa", "Vestido Midi", "Saia"}, []string{"Trilho", "Ateliê Aurora"}, []string{"Vestidos", "Saias", "Camisas"})

	c.executar(`UPDATE lojas SET ocultos = '{precos,endereco}' WHERE id = '` + outra + `'`)
	i := c.pedir("", "GET", "/vitrine/inicio", "", 200)
	if p := i["recentes"].([]any)[0].(map[string]any); p["precoCentavos"] != nil {
		t.Errorf("preço escondido = %v", p["precoCentavos"])
	}
	if l := i["lojas"].([]any)[0].(map[string]any); l["bairro"] != "" {
		t.Errorf("bairro escondido = %v", l["bairro"])
	}

	c.executar(`UPDATE lojas SET exibir = false WHERE id = '` + loja + `'`)
	ver([]string{"Camisa"}, []string{"Trilho"}, []string{"Camisas"})
	c.executar(`UPDATE produtos SET publicado_ate = NULL`)
	ver(nil, nil, nil)
}
