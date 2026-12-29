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
	ver := func(secoes ...string) {
		t.Helper()
		i := c.pedir("", "GET", "/vitrine/inicio", "", 200)
		if n := nomesEm(i["secoes"]); !slices.Equal(n, secoes) {
			t.Errorf("seções = %v, esperado %v", n, secoes)
		}
		if i["recentes"] != nil || i["lojas"] != nil || i["colecoes"] != nil {
			t.Errorf("produtos, lojas e coleções ficam fora do início: %v", i)
		}
	}
	ver("Vestidos", "Saias", "Camisas")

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

	c.executar(`UPDATE lojas SET exibir = false WHERE id = '` + loja + `'`)
	ver("Camisas")
	c.executar(`UPDATE produtos SET publicado_ate = NULL`)
	ver()
}
