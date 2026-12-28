package server

import (
	"testing"

	"konkilojaslocais/backend/internal/termos"
)

const aceite = `{"versao":"` + termos.Versao + `"}`

// Todos aceitaram só uma versão antiga.
func (c *cenario) termosNovos() {
	c.t.Helper()
	c.executar(`UPDATE aceites_dos_termos SET versao = '2020-01-01'`)
}

func (c *cenario) semTermos(quem, metodo, caminho string) {
	c.t.Helper()
	if r := c.pedir(quem, metodo, caminho, "", 403); r["termos"] != true {
		c.t.Errorf("%s %s = %v, esperada a recusa pelos termos", metodo, caminho, r)
	}
}

func TestLojistaAceitaOsTermos(t *testing.T) {
	c := cenarioAdmin(t)
	c.termosNovos()
	for _, quem := range []string{dona, gerente} {
		if r := c.pedir(quem, "GET", "/eu", "", 200); r["aceitouTermos"] != false {
			t.Errorf("antes do aceite = %v", r)
		}
		c.semTermos(quem, "GET", equipe)
		c.semTermos(quem, "GET", "/eu/lojas")
	}

	c.pedir("", "PUT", "/eu/termos", aceite, 401)
	c.pedir(carla, "PUT", "/eu/termos", aceite, 403)
	for _, corpo := range []string{`{}`, `{"versao":"2020-01-01"}`, `{`} {
		c.pedir(dona, "PUT", "/eu/termos", corpo, 422)
	}
	c.semTermos(dona, "GET", equipe)

	for range 2 {
		c.pedir(dona, "PUT", "/eu/termos", aceite, 204)
	}
	if r := c.pedir(dona, "GET", "/eu", "", 200); r["aceitouTermos"] != true {
		t.Errorf("depois do aceite = %v", r)
	}
	c.pedir(dona, "GET", equipe, "", 200)
	c.semTermos(gerente, "GET", equipe) // cada pessoa aceita por si
	c.pedir(dona, "GET", "/lojas/"+outra+"/equipe", "", 404)

	// O aceite antigo continua guardado.
	if n := c.contar(`SELECT count(*) FROM aceites_dos_termos WHERE usuario_id = '` + dona + `'`); n != 2 {
		t.Errorf("%d aceites, esperado 2", n)
	}
}

func TestPlataformaNaoPrecisaAceitar(t *testing.T) {
	c := cenarioAdmin(t)
	if r := c.pedir(admin, "GET", "/eu", "", 200); r["aceitouTermos"] != true {
		t.Errorf("admin = %v", r)
	}
	c.pedir(admin, "GET", "/admin/empresas", "", 200)
}

func TestClienteAceitaOsTermos(t *testing.T) {
	c := cenarioFavoritos(t)
	c.pedir(carla, "PUT", favLojas+"trilho", "", 204)
	c.termosNovos()
	if r := c.pedir(carla, "POST", "/cliente/entrada", "", 200); r["aceitouTermos"] != false {
		t.Errorf("antes do aceite = %v", r)
	}
	c.semTermos(carla, "PUT", favProdutos+midi)
	c.semTermos(carla, "PUT", favLojas+"trilho")
	// O que já é da pessoa continua ao alcance dela.
	c.chaves(carla, "[]", "[trilho]")
	c.pedir(carla, "GET", "/cliente/favoritos", "", 200)
	c.pedir(carla, "DELETE", favLojas+"trilho", "", 204)

	c.pedir("", "PUT", "/cliente/termos", aceite, 401)
	c.pedir(dona, "PUT", "/cliente/termos", aceite, 403)
	c.pedir(carla, "PUT", "/cliente/termos", `{"versao":"2020-01-01"}`, 422)
	c.pedir(carla, "PUT", "/cliente/termos", aceite, 204)
	if r := c.pedir(carla, "POST", "/cliente/entrada", "", 200); r["aceitouTermos"] != true {
		t.Errorf("depois do aceite = %v", r)
	}
	c.pedir(carla, "PUT", favProdutos+midi, "", 204)
	c.semTermos(bento, "PUT", favProdutos+midi)

	c.executar(`DELETE FROM aceites_dos_termos WHERE versao = '` + termos.Versao + `'`)
	c.pedir(carla, "DELETE", "/cliente", "", 204) // sem aceitar, ainda pode sair
	if n := c.contar(`SELECT count(*) FROM aceites_dos_termos WHERE cliente_id IS NOT NULL`); n != 1 {
		t.Errorf("%d aceites de clientes, esperado só o do Bento", n)
	}
}
