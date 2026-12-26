package server

import (
	"testing"

	"konkilojaslocais/backend/internal/licencas"
)

const (
	rotaMinhas    = "/eu/lojas"
	minhaLicencas = "/lojas/" + loja + "/licencas"
)

func TestMinhasLojasMostraSoAsMinhas(t *testing.T) {
	c := cenarioAdmin(t)
	c.pedir("", "GET", rotaMinhas, "", 401)
	for pessoa, quer := range map[string]string{dona: "loja", outroDon: "outra", editor: "loja", admin: ""} {
		var lojas []licencas.Uso
		c.listarComo(pessoa, rotaMinhas, &lojas)
		if quer == "" && len(lojas) == 0 {
			continue
		}
		if len(lojas) != 1 || lojas[0].Slug != quer {
			t.Errorf("%s vê %+v, esperado %q", pessoa, lojas, quer)
		}
	}
}

func TestUsoDaLoja(t *testing.T) {
	c := cenarioAdmin(t)
	c.executar(`
		INSERT INTO categorias (nome, slug) VALUES ('C', 'c');
		INSERT INTO subcategorias (categoria_id, nome, slug) SELECT id, 'S', 's' FROM categorias;
		INSERT INTO produtos (loja_id, subcategoria_id, nome, slug, publicado_ate)
			SELECT l::uuid, s.id, 'X', x, CASE x WHEN 'rascunho' THEN NULL WHEN 'encerrado' THEN current_date - 5 ELSE current_date + 5 END FROM subcategorias s,
			(VALUES ('` + loja + `', 'a'), ('` + loja + `', 'b'), ('` + loja + `', 'rascunho'), ('` + loja + `', 'encerrado'), ('` + outra + `', 'a')) v (l, x)`)
	ver := func() licencas.Uso {
		t.Helper()
		var lojas []licencas.Uso
		c.listarComo(dona, rotaMinhas, &lojas)
		return lojas[0]
	}
	u := ver()
	if u.Publicados != 2 || u.Usuarios != 2 || !u.NaVitrine || u.Proxima != nil {
		t.Errorf("uso = %+v", u)
	}
	if u.Atual == nil || u.Atual.Plano != "P" || u.Atual.LimiteProdutos != 1 || u.Atual.LimiteUsuarios != 4 || u.Atual.Situacao != licencas.Vigente {
		t.Errorf("licença = %+v", u.Atual)
	}
	c.pedir(admin, "POST", licencasLoja, contrato(c.planos()[0].ID, ""), 201)
	if u := ver(); u.Proxima == nil || u.Proxima.Situacao != licencas.Futura {
		t.Errorf("próxima = %+v", u.Proxima)
	}
	c.executar(semLicencaSQL)
	if u := ver(); u.Atual != nil || u.Proxima != nil || u.NaVitrine {
		t.Errorf("sem licença = %+v", u)
	}
	c.executar(`UPDATE lojas SET ativa = false`)
	if ver().Ativa {
		t.Error("a loja desativada aparece como ativa")
	}
}

func TestPrecoSoParaQuemEditaALoja(t *testing.T) {
	c := cenarioAdmin(t)
	preco := func(pessoa string) any {
		t.Helper()
		var lojas []map[string]any
		c.listarComo(pessoa, rotaMinhas, &lojas)
		return lojas[0]["atual"].(map[string]any)["precoCentavos"]
	}
	if p := preco(dona); p != 0.0 {
		t.Errorf("a dona vê o preço %v", p)
	}
	if p := preco(editor); p != nil {
		t.Errorf("o editor vê o preço %v", p)
	}
	c.executar(`UPDATE loja_usuarios SET permissoes = '{loja.editar}' WHERE usuario_id = '` + editor + `'`)
	if p := preco(editor); p != 0.0 {
		t.Errorf("com a permissão, o editor vê o preço %v", p)
	}
}

func TestLicencasDaMinhaLoja(t *testing.T) {
	c := cenarioAdmin(t)
	c.pedir("", "GET", minhaLicencas, "", 401)
	c.pedir(editor, "GET", minhaLicencas, "", 403)
	c.pedir(outroDon, "GET", minhaLicencas, "", 404)
	c.pedir(dona, "GET", minhaLicencas, "", 200)
	c.pedir(dona, "POST", minhaLicencas, contrato(c.planos()[0].ID, ""), 405) // só a plataforma contrata
	var h []licencas.Licenca
	c.listarComo(dona, minhaLicencas, &h)
	if len(h) != 1 {
		t.Errorf("licenças = %+v", h)
	}
}
