package server

import (
	"fmt"
	"strings"
	"testing"
)

const (
	favProdutos = "/cliente/favoritos/produtos/"
	favLojas    = "/cliente/favoritos/lojas/"
	midi        = "atelie-aurora/vestido-midi"
)

func cenarioFavoritos(t *testing.T) *cenario {
	c := cenarioBusca(t)
	for _, quem := range []string{carla, bento} {
		c.pedir(quem, "POST", "/cliente/entrada", "", 200)
		c.pedir(quem, "PUT", "/cliente/termos", aceite, 204)
	}
	return c
}

func (c *cenario) chaves(quem, produtos, lojas string) {
	c.t.Helper()
	r := c.pedir(quem, "GET", "/cliente/favoritos/chaves", "", 200)
	if p, l := fmt.Sprint(r["produtos"]), fmt.Sprint(r["lojas"]); p != produtos || l != lojas {
		c.t.Errorf("favoritos de %s = %s %s, esperado %s %s", quem, p, l, produtos, lojas)
	}
}

func TestQuemFavorita(t *testing.T) {
	c := cenarioFavoritos(t)
	for _, r := range [][2]string{{"GET", "/cliente/favoritos"}, {"GET", "/cliente/favoritos/chaves"}, {"PUT", favProdutos + midi}, {"DELETE", favProdutos + midi}, {"PUT", favLojas + "trilho"}, {"DELETE", favLojas + "trilho"}} {
		c.pedir("", r[0], r[1], "", 401)
		c.pedir(dona, r[0], r[1], "", 403)
	}
	// Os favoritos de um cliente não aparecem para outro nem mudam por ele.
	c.pedir(carla, "PUT", favProdutos+midi, "", 204)
	c.chaves(bento, "[]", "[]")
	c.pedir(bento, "DELETE", favProdutos+midi, "", 204)
	c.chaves(carla, "["+midi+"]", "[]")
}

func TestSalvarEEsquecer(t *testing.T) {
	c := cenarioFavoritos(t)
	for range 2 {
		c.pedir(carla, "PUT", favProdutos+midi, "", 204)
		c.pedir(carla, "PUT", favLojas+"trilho", "", 204)
	}
	c.chaves(carla, "["+midi+"]", "[trilho]")
	for _, x := range []string{favProdutos + "trilho/encerrada", favProdutos + "trilho/vestido-midi", favProdutos + "trilho/nada", favLojas + "nada"} {
		c.pedir(carla, "PUT", x, "", 404)
	}
	for range 2 {
		c.pedir(carla, "DELETE", favProdutos+midi, "", 204)
		c.pedir(carla, "DELETE", favLojas+"trilho", "", 204)
	}
	c.chaves(carla, "[]", "[]")
}

func TestFavoritosForaDaVitrine(t *testing.T) {
	c := cenarioFavoritos(t)
	c.pedir(carla, "PUT", favProdutos+midi, "", 204)
	c.pedir(carla, "PUT", favLojas+"atelie-aurora", "", 204)
	ver := func(que string, produto, loja bool) {
		t.Helper()
		r := c.pedir(carla, "GET", "/cliente/favoritos", "", 200)
		p, l := r["produtos"].([]any)[0].(map[string]any), r["lojas"].([]any)[0].(map[string]any)
		if p["naVitrine"] != produto || p["lojaNaVitrine"] != loja || l["naVitrine"] != loja || p["nome"] != "Vestido Midi" || (p["precoCentavos"] != nil) != produto {
			t.Errorf("%s = %v, %v", que, p, l)
		}
		if !loja && (l["bairro"] != "" || l["nome"] != "Ateliê Aurora") {
			t.Errorf("%s, loja = %v", que, l)
		}
	}
	ver("na vitrine", true, true)
	c.executar(`UPDATE produtos SET publicado_ate = NULL WHERE slug = 'vestido-midi'`)
	ver("produto fora", false, true)
	c.executar(`UPDATE produtos SET publicado_ate = ` + hojeSQL + ` WHERE slug = 'vestido-midi'; UPDATE lojas SET exibir = false WHERE id = '` + loja + `'`)
	ver("loja escondida", false, false)
	c.pedir(carla, "PUT", favLojas+"atelie-aurora", "", 404)
	c.pedir(carla, "DELETE", favLojas+"atelie-aurora", "", 204)
	c.chaves(carla, "["+midi+"]", "[]")
	c.executar(`UPDATE lojas SET exibir = true, ocultos = '{precos}' WHERE id = '` + loja + `'`)
	if p := c.pedir(carla, "GET", "/cliente/favoritos", "", 200)["produtos"].([]any)[0].(map[string]any); p["precoCentavos"] != nil {
		t.Errorf("mostrou o preço escondido: %v", p)
	}
	c.executar(`DELETE FROM produtos WHERE slug = 'vestido-midi'`)
	c.chaves(carla, "[]", "[]")
}

func TestTetoDeFavoritos(t *testing.T) {
	c := cenarioFavoritos(t)
	c.executar(`WITH novos AS (
			INSERT INTO produtos (loja_id, subcategoria_id, nome, slug, busca)
			SELECT '` + loja + `', (SELECT id FROM subcategorias LIMIT 1), 'X', 'x-' || n, 'x' FROM generate_series(1, 200) n RETURNING id)
		INSERT INTO favoritos_produtos (cliente_id, produto_id) SELECT c.id, n.id FROM clientes c, novos n WHERE c.email = 'carla@x.com'`)
	c.pedir(carla, "PUT", favProdutos+midi, "", 422)
	c.pedir(carla, "DELETE", favProdutos+"atelie-aurora/x-1", "", 204)
	c.pedir(carla, "PUT", favProdutos+midi, "", 204)
	c.pedir(carla, "PUT", favProdutos+midi, "", 204) // já salvo, não conta de novo
}

func TestExcluirClientePelaPlataforma(t *testing.T) {
	c := cenarioFavoritos(t)
	c.executar(`INSERT INTO usuarios (id, nome, email, admin_plataforma) VALUES ('` + admin + `', 'Admin', 'admin@x.com', true);
		INSERT INTO identidades (emissor, sujeito, usuario_id) VALUES ('https://provedor', 'sub-` + admin + `', '` + admin + `') ON CONFLICT DO NOTHING`)
	c.pedir(carla, "PUT", favProdutos+midi, "", 204)
	id := c.pedir(admin, "GET", "/admin/clientes?busca=carla", "", 200)["clientes"].([]any)[0].(map[string]any)["id"].(string)
	rota := "/admin/clientes/" + id
	c.pedir("", "DELETE", rota, "", 401)
	c.pedir(dona, "DELETE", rota, "", 403)
	c.pedir(bento, "DELETE", rota, "", 403)
	c.pedir(admin, "DELETE", "/admin/clientes/nao-existe", "", 404)
	c.pedir(admin, "PATCH", rota, `{"bloqueado":true}`, 204)
	c.pedir(admin, "DELETE", rota, "", 204) // também de quem está bloqueado
	c.pedir(admin, "DELETE", rota, "", 404)
	// Com a sessão ainda aberta, não pode parecer um bloqueio.
	if x := c.pedir(carla, "GET", "/cliente/favoritos", "", 403); !strings.Contains(fmt.Sprint(x["erro"]), "não existe") {
		t.Errorf("depois de excluída = %v", x)
	}
	if n := c.contar(`SELECT count(*) FROM favoritos_produtos`); n != 0 || len(c.provedor.excluidos) != 1 || c.provedor.excluidos[0] != "sub-"+carla {
		t.Errorf("%d favoritos, excluídos no provedor = %v", n, c.provedor.excluidos)
	}
	if n := c.contar(`SELECT count(*) FROM auditoria WHERE acao = 'cliente.excluiu' AND usuario_id = '` + admin + `' AND dados = '{}'`); n != 1 {
		t.Errorf("%d registros na auditoria", n)
	}
	c.pedir(bento, "GET", "/cliente", "", 200)
}
