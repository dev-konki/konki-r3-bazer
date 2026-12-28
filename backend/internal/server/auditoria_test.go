package server

import (
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"konkilojaslocais/backend/internal/auditoria"
)

const rotaAuditoria = "/admin/auditoria"

func (c *cenario) auditoria(filtro ...string) (p auditoria.Pagina) {
	c.t.Helper()
	q := url.Values{}
	for i := 0; i < len(filtro); i += 2 {
		q.Set(filtro[i], filtro[i+1])
	}
	rec := c.tentar(admin, "GET", rotaAuditoria+"?"+q.Encode(), "")
	if err := json.Unmarshal(rec.Body.Bytes(), &p); rec.Code != 200 || err != nil {
		c.t.Fatalf("%v = %d, %v: %.300s", filtro, rec.Code, err, rec.Body)
	}
	return p
}

// resumo dos registros, como "produto.criou A".
func resumoDa(p auditoria.Pagina) string {
	var r []string
	for _, i := range p.Itens {
		nome := "-"
		if i.Alvo != nil {
			nome = *i.Alvo
		}
		r = append(r, i.Acao+" "+nome)
	}
	return strings.Join(r, ", ")
}

func TestSoAdminVeAAuditoria(t *testing.T) {
	c := cenarioModeracao(t)
	c.pedir("", "GET", rotaAuditoria, "", 401)
	for _, quem := range []string{dona, editor, noa} {
		c.pedir(quem, "GET", rotaAuditoria, "", 403)
		c.pedir(quem, "GET", rotaAuditoria+"?loja="+loja, "", 403) // nem da própria loja
	}
}

func TestFiltrosDaAuditoria(t *testing.T) {
	c := cenarioTags(t)
	c.executar(`DELETE FROM auditoria`)
	a := c.criarProduto("Camisa Azul", "")
	c.criarProduto("Saia", "")
	categoria := c.criar("/admin/categorias", "Calçados")
	c.pedir(admin, "PATCH", "/admin/lojas/"+outra, `{"ativa":false}`, 204)
	c.executar(`UPDATE auditoria SET criado_em = '2026-03-10 02:59:59+00' WHERE alvo_id = '` + a + `'`) // ainda dia 9 no Brasil

	tudo := "loja.mudou Outra, categoria.criou Calçados, produto.criou Saia, produto.criou Camisa Azul"
	for nome, x := range map[string]struct {
		filtro []string
		quer   string
	}{
		"tudo":                {nil, tudo},
		"de uma loja":         {[]string{"loja", loja}, "produto.criou Saia, produto.criou Camisa Azul"},
		"da plataforma":       {[]string{"loja", "plataforma"}, "categoria.criou Calçados"},
		"assunto":             {[]string{"assunto", "produtos"}, "produto.criou Saia, produto.criou Camisa Azul"},
		"assunto sem nada":    {[]string{"assunto", "moderacao"}, ""},
		"autor":               {[]string{"autor", admin}, "loja.mudou Outra, categoria.criou Calçados"},
		"item":                {[]string{"alvo", categoria}, "categoria.criou Calçados"},
		"busca pelo item":     {[]string{"busca", " camisa a "}, "produto.criou Camisa Azul"},
		"busca pela pessoa":   {[]string{"busca", "DONA@X"}, "produto.criou Saia, produto.criou Camisa Azul"},
		"busca sem resultado": {[]string{"busca", "%"}, ""},
		"até o dia 9":         {[]string{"ate", "2026-03-09"}, "produto.criou Camisa Azul"},
		"só o dia 9":          {[]string{"de", "2026-03-09", "ate", "2026-03-09"}, "produto.criou Camisa Azul"},
		"até o dia 8":         {[]string{"ate", "2026-03-08"}, ""},
		"desde o dia 10":      {[]string{"de", "2026-03-10"}, "loja.mudou Outra, categoria.criou Calçados, produto.criou Saia"},
		"dois filtros":        {[]string{"loja", loja, "busca", "saia"}, "produto.criou Saia"},
	} {
		p := c.auditoria(x.filtro...)
		if r := resumoDa(p); r != x.quer || p.Total != len(p.Itens) {
			t.Errorf("%s: %q (%d), esperado %q", nome, r, p.Total, x.quer)
		}
	}
	for _, q := range []string{"loja=x", "autor=1", "alvo=x", "assunto=nada", "de=ontem", "ate=2026-02-30"} {
		c.pedir(admin, "GET", rotaAuditoria+"?"+q, "", 422)
	}
}

func TestAuditoriaEmPaginas(t *testing.T) {
	c := cenarioAdmin(t)
	c.executar(`DELETE FROM auditoria; INSERT INTO auditoria (acao, dados) SELECT 'tag.sugeriu', jsonb_build_object('para', jsonb_build_object('nome', n)) FROM generate_series(1, 51) n`)
	if p := c.auditoria(); p.Total != 51 || p.PorPagina != 50 || len(p.Itens) != 50 {
		t.Errorf("primeira: %d de %d", len(p.Itens), p.Total)
	}
	if p := c.auditoria("pagina", "2"); p.Total != 51 || len(p.Itens) != 1 {
		t.Errorf("segunda: %d de %d", len(p.Itens), p.Total)
	}
}

func TestQuemEOQueNaAuditoria(t *testing.T) {
	c := cenarioCupons(t)
	c.executar(`DELETE FROM auditoria`)
	vestido := c.produtoID("vestido-midi")
	id := c.criarPromocao(c.promocao("percentual", 10, 0, 5, `"alcance":"loja"`, `"alcance":"produtos"`, `"produtos":[]`, `"produtos":["`+vestido+`"]`))
	i := c.auditoria().Itens[0]
	if i.Autor == nil || i.Autor.ID != vendedora || i.Autor.Email != "v@x.com" || i.AutorExcluido || i.Loja == nil || *i.LojaID != loja {
		t.Errorf("registro = %+v", i)
	}
	// Os produtos citados pelo id vêm com o nome.
	if n := c.auditoria().Nomes; n[vestido] != c.texto(`SELECT nome FROM produtos WHERE id = '`+vestido+`'`) {
		t.Errorf("nomes = %v", n)
	}
	// O nome é o de agora. Depois da exclusão, o último registrado.
	nome := c.texto(`SELECT nome FROM promocoes`)
	c.executar(`UPDATE promocoes SET nome = 'Outro nome'`)
	if r := resumoDa(c.auditoria()); r != "promocao.criou Outro nome" {
		t.Errorf("em uso = %q", r)
	}
	c.executar(`UPDATE promocoes SET nome = '` + nome + `'`)
	c.pedir(dona, "DELETE", rotaPromocoes+"/"+id, "", 204)
	if r := resumoDa(c.auditoria("busca", nome)); r != "promocao.excluiu "+nome+", promocao.criou "+nome {
		t.Errorf("excluída = %q", r)
	}

	// Sem autor: o sistema. Com um id que não leva a ninguém: conta excluída.
	c.executar(`UPDATE auditoria SET usuario_id = NULL WHERE acao = 'promocao.criou'; UPDATE auditoria SET usuario_id = uuidv7() WHERE acao = 'promocao.excluiu'`)
	p := c.auditoria()
	if x := p.Itens[0]; x.Autor != nil || !x.AutorExcluido {
		t.Errorf("conta excluída = %+v", x)
	}
	if x := p.Itens[1]; x.Autor != nil || x.AutorExcluido {
		t.Errorf("sistema = %+v", x)
	}
}

// O mesmo número pode ser reais ou porcentagem.
func TestDescontoNaAuditoriaDizOTipo(t *testing.T) {
	c := cenarioPromocoes(t)
	id := c.criarPromocao(c.promocao("percentual", 10, 0, 5))
	c.pedir(dona, "PUT", rotaPromocoes+"/"+id, c.promocao("percentual", 15, 0, 5), 204)
	if x := c.texto(`SELECT dados::text FROM auditoria WHERE acao = 'promocao.mudou'`); x != `{"de": {"tipo": "percentual", "quanto": 10}, "para": {"tipo": "percentual", "quanto": 15}}` {
		t.Errorf("mudança = %s", x)
	}
}

// Toda ação gravada pelo código precisa de um assunto, para o filtro, e de um texto, para a tela.
func TestAcoesDaAuditoriaTemTexto(t *testing.T) {
	texto, err := os.ReadFile("../../../frontend/app/utils/auditoria.ts")
	if err != nil {
		t.Fatal(err)
	}
	var comecos []string
	for assunto, x := range auditoria.Assuntos {
		comecos = append(comecos, x...)
		if !regexp.MustCompile(`(?m)^  ` + assunto + `: '`).Match(texto) {
			t.Errorf("o assunto %s não tem nome na tela", assunto)
		}
	}
	acoes := map[string]bool{}
	arquivos, err := filepath.Glob("../*/*.go")
	if err != nil {
		t.Fatal(err)
	}
	grava := regexp.MustCompile(`(?:Acao: |acao :?= )"([a-z]+\.[a-z_]+)"`)
	for _, a := range arquivos {
		if strings.HasSuffix(a, "_test.go") {
			continue
		}
		codigo, err := os.ReadFile(a)
		if err != nil {
			t.Fatal(err)
		}
		for _, x := range grava.FindAllSubmatch(codigo, -1) {
			acoes[string(x[1])] = true
		}
	}
	if len(acoes) < 40 {
		t.Fatalf("só %d ações encontradas", len(acoes))
	}
	for a := range acoes {
		if comeco, _, _ := strings.Cut(a, "."); !slices.Contains(comecos, comeco) {
			t.Errorf("%s não está em nenhum assunto", a)
		}
		if !strings.Contains(string(texto), fmt.Sprintf("'%s':", a)) {
			t.Errorf("%s não tem texto na tela", a)
		}
	}
}
