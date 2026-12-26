package server

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"testing"

	"konkilojaslocais/backend/internal/clientes"
)

const (
	orgClientes = "org-clientes"
	carla       = "carla"
	bento       = "bento"
)

// provedor faz o papel do Zitadel. O token é o nome da pessoa.
type provedor struct {
	perfis    map[string]clientes.Perfil
	excluidos []string
	falha     error
}

func (p *provedor) Perfil(_ context.Context, token string) (clientes.Perfil, error) {
	x, ok := p.perfis[token]
	if !ok {
		return x, errors.New("sem perfil")
	}
	return x, nil
}

func (p *provedor) Excluir(_ context.Context, sujeito string) error {
	if p.falha != nil {
		return p.falha
	}
	p.excluidos = append(p.excluidos, sujeito)
	return nil
}

func novoProvedor() *provedor {
	return &provedor{perfis: map[string]clientes.Perfil{
		carla:         {Nome: "Carla  Dias", Email: "carla@x.com", Confirmado: true, Organizacao: orgClientes},
		bento:         {Email: "bento@x.com", Confirmado: true, Organizacao: orgClientes},
		"sem-email":   {Nome: "X", Email: "x@x.com", Organizacao: orgClientes},
		dona:          {Nome: "Dona", Email: "dona@x.com", Confirmado: true, Organizacao: "org-lojistas"},
		"mesmo-email": {Nome: "Dona", Email: "dona@x.com", Confirmado: true, Organizacao: orgClientes},
	}}
}

func TestEntradaDoCliente(t *testing.T) {
	c := cenarioAdmin(t)
	c.pedir("", "POST", "/cliente/entrada", "", 401)
	c.pedir("invalido", "POST", "/cliente/entrada", "", 401)
	c.pedir(carla, "GET", "/cliente", "", 403) // ainda não entrou
	if r := c.pedir(carla, "POST", "/cliente/entrada", "", 200); r["nome"] != "Carla Dias" || r["email"] != "carla@x.com" || r["id"] != nil {
		t.Errorf("entrada = %v", r)
	}
	if r := c.pedir(bento, "POST", "/cliente/entrada", "", 200); r["nome"] != "bento@x.com" {
		t.Errorf("sem nome = %v", r)
	}
	c.pedir("sem-email", "POST", "/cliente/entrada", "", 422)

	// Entrar de novo não cria outra conta e traz os dados atuais.
	c.provedor.perfis[carla] = clientes.Perfil{Nome: "Carla Lima", Email: "carla@novo.com", Confirmado: true, Organizacao: orgClientes}
	c.pedir(carla, "POST", "/cliente/entrada", "", 200)
	if r := c.pedir(carla, "GET", "/cliente", "", 200); r["nome"] != "Carla Lima" || r["email"] != "carla@novo.com" {
		t.Errorf("depois de mudar = %v", r)
	}
	if n := c.contar(`SELECT count(*) FROM clientes`); n != 2 {
		t.Errorf("%d clientes, esperado 2", n)
	}
}

func TestDoisLoginsAoMesmoTempo(t *testing.T) {
	c := cenarioAdmin(t)
	var g sync.WaitGroup
	for range 8 {
		g.Go(func() { c.pedir(carla, "POST", "/cliente/entrada", "", 200) })
	}
	g.Wait()
	if n := c.contar(`SELECT count(*) FROM clientes`); n != 1 {
		t.Errorf("%d clientes, esperado 1", n)
	}
}

func TestClienteELojistaSaoSeparados(t *testing.T) {
	c := cenarioAdmin(t)
	c.pedir(dona, "POST", "/cliente/entrada", "", 403)
	c.pedir(dona, "GET", "/cliente", "", 403)
	c.pedir(dona, "DELETE", "/cliente", "", 403)

	// O mesmo e-mail de uma dona não dá acesso à loja dela.
	c.pedir("mesmo-email", "POST", "/cliente/entrada", "", 200)
	c.pedir("mesmo-email", "GET", "/eu", "", 403)
	c.pedir("mesmo-email", "GET", equipe, "", 403)
	c.pedir("mesmo-email", "GET", "/admin/clientes", "", 403)
}

func TestExcluirContaDeCliente(t *testing.T) {
	c := cenarioAdmin(t)
	c.pedir("", "DELETE", "/cliente", "", 401)
	c.pedir(carla, "POST", "/cliente/entrada", "", 200)
	c.pedir(bento, "POST", "/cliente/entrada", "", 200)

	c.provedor.falha = errors.New("fora do ar")
	c.pedir(carla, "DELETE", "/cliente", "", 500)
	c.pedir(carla, "GET", "/cliente", "", 200) // nada mudou, dá para tentar de novo
	c.provedor.falha = nil
	c.pedir(carla, "DELETE", "/cliente", "", 204)
	c.pedir(carla, "GET", "/cliente", "", 403)
	c.pedir(bento, "GET", "/cliente", "", 200)
	if x := c.provedor.excluidos; len(x) != 1 || x[0] != "sub-"+carla {
		t.Errorf("excluídos no provedor = %v", x)
	}
	if n := c.contar(`SELECT count(*) FROM auditoria WHERE acao = 'cliente.excluiu_a_conta' AND alvo_id IS NOT NULL AND dados = '{}'`); n != 1 {
		t.Errorf("%d registros na auditoria", n)
	}
	if n := c.contar(`SELECT count(*) FROM auditoria WHERE dados::text ILIKE '%carla%'`); n != 0 {
		t.Error("a auditoria guardou dados pessoais")
	}
}

func TestClientesNaPlataforma(t *testing.T) {
	c := cenarioAdmin(t)
	c.pedir(carla, "POST", "/cliente/entrada", "", 200)
	c.pedir(bento, "POST", "/cliente/entrada", "", 200)
	listar := func(busca string) []any {
		return c.pedir(admin, "GET", "/admin/clientes"+busca, "", 200)["clientes"].([]any)
	}
	for busca, quer := range map[string]string{"": "bento@x.com carla@x.com", "?busca=CARLA": "carla@x.com", "?busca=bento%40x": "bento@x.com", "?busca=%25": "", "?pagina=2": ""} {
		emails := []string{}
		for _, x := range listar(busca) {
			emails = append(emails, x.(map[string]any)["email"].(string))
		}
		if tem := strings.Join(emails, " "); tem != quer {
			t.Errorf("%q = %q, esperado %q", busca, tem, quer)
		}
	}
	id := listar("?busca=carla")[0].(map[string]any)["id"].(string)
	rota := "/admin/clientes/" + id
	for quem, quer := range map[string]int{"": 401, dona: 403, carla: 403} {
		c.pedir(quem, "GET", "/admin/clientes", "", quer)
		c.pedir(quem, "PATCH", rota, `{"bloqueado":true}`, quer)
	}
	c.pedir(admin, "PATCH", "/admin/clientes/nao-existe", `{"bloqueado":true}`, 404)
	c.pedir(admin, "PATCH", rota, `{}`, 422)
	for range 2 {
		c.pedir(admin, "PATCH", rota, `{"bloqueado":true}`, 204)
	}
	// Vale na hora, e entrar de novo não desfaz.
	for _, r := range [][2]string{{"GET", "/cliente"}, {"DELETE", "/cliente"}, {"POST", "/cliente/entrada"}} {
		if x := c.pedir(carla, r[0], r[1], "", 403); !strings.Contains(fmt.Sprint(x["erro"]), "bloqueada") {
			t.Errorf("%s %s = %v", r[0], r[1], x)
		}
	}
	c.pedir(admin, "PATCH", rota, `{"bloqueado":false}`, 204)
	c.pedir(carla, "GET", "/cliente", "", 200)
	if n := c.contar(`SELECT count(*) FROM auditoria WHERE acao = 'cliente.mudou_bloqueio'`); n != 2 {
		t.Errorf("%d registros na auditoria, esperado 2", n)
	}
}
