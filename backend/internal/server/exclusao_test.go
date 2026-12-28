package server

import (
	"errors"
	"slices"
	"testing"
)

const (
	rotaLojistas = "/admin/lojistas"
	empresaB     = "01900000-0000-7000-8000-0000000000e2" // do outro dono
)

// encher dá à loja da dona um pouco de tudo, e ao editor um trabalho também na outra loja.
func (c *cenario) encher() {
	c.t.Helper()
	if _, err := c.db.Exec(c.t.Context(), `
		INSERT INTO categorias (id, nome, slug) VALUES ('01900000-0000-7000-8000-0000000000d1', 'C', 'c');
		INSERT INTO subcategorias (id, categoria_id, nome, slug) VALUES ('01900000-0000-7000-8000-0000000000d2', '01900000-0000-7000-8000-0000000000d1', 'S', 's');
		INSERT INTO produtos (id, loja_id, subcategoria_id, nome, slug) VALUES
			('01900000-0000-7000-8000-0000000000b1', '`+loja+`', '01900000-0000-7000-8000-0000000000d2', 'Vestido', 'vestido'),
			('01900000-0000-7000-8000-0000000000b2', '`+outra+`', '01900000-0000-7000-8000-0000000000d2', 'Saia', 'saia');
		INSERT INTO produto_imagens (produto_id, arquivo) VALUES ('01900000-0000-7000-8000-0000000000b1', 'foto-do-produto'), ('01900000-0000-7000-8000-0000000000b2', 'foto-da-outra');
		INSERT INTO loja_imagens (loja_id, arquivo, ordem) VALUES ('`+loja+`', 'foto-da-loja', 0);
		UPDATE lojas SET logo = 'logo' WHERE id = '`+loja+`';
		INSERT INTO loja_usuarios (loja_id, usuario_id, cargo) VALUES ('`+outra+`', '`+editor+`', 'Vendedor');
		INSERT INTO avisos_por_email (loja_id, usuario_id, chave) VALUES ('`+loja+`', '`+dona+`', 'x');
		INSERT INTO clientes (id, nome, email) VALUES ('01900000-0000-7000-8000-0000000000f1', 'Carla', 'carla@x.com');
		INSERT INTO favoritos_lojas (cliente_id, loja_id) SELECT '01900000-0000-7000-8000-0000000000f1', id FROM lojas;
		INSERT INTO favoritos_produtos (cliente_id, produto_id) SELECT '01900000-0000-7000-8000-0000000000f1', id FROM produtos;
		INSERT INTO auditoria (usuario_id, loja_id, acao, alvo_id, dados) VALUES
			('`+dona+`', '`+loja+`', 'loja.mudou_dados', '`+loja+`', '{"para":{"telefone":"1133334444"}}'),
			('`+admin+`', NULL, 'empresa.criou', '`+empresaA+`', '{"para":{"nome":"A"}}'),
			('`+editor+`', '`+outra+`', 'produto.criou', NULL, '{}')`); err != nil {
		c.t.Fatal(err)
	}
	for _, chave := range []string{"foto-do-produto", "foto-da-loja", "foto-da-outra"} {
		for _, lado := range []string{"400", "900", "1600"} {
			c.armazem.arquivos[chave+"/"+lado+".jpg"] = []byte("x")
		}
	}
	c.armazem.arquivos["logo/400.jpg"] = []byte("x")
}

func TestSoAdminExcluiEmpresasEPessoas(t *testing.T) {
	c := cenarioAdmin(t)
	for _, p := range [][2]string{{"DELETE", rotaEmpresas + "/" + empresaA}, {"GET", rotaLojistas}, {"DELETE", rotaLojistas + "/" + editor}} {
		c.pedir("", p[0], p[1], "", 401)
		c.pedir(dona, p[0], p[1], "", 403) // nem a dona, na própria empresa
	}
	c.pedir(admin, "DELETE", rotaEmpresas+"/nao-existe", "", 404)
	c.pedir(admin, "DELETE", rotaLojistas+"/nao-existe", "", 404)
	if n := c.contar(`SELECT count(*) FROM empresas`); n != 2 {
		t.Errorf("%d empresas", n)
	}
}

func TestExcluirEmpresa(t *testing.T) {
	c := cenarioAdmin(t)
	c.encher()
	c.executar(`INSERT INTO faturas (loja_id, plano_id, valor_centavos, periodo_meses, vencimento, renova_id) SELECT loja_id, plano_id, 1, 1, fim, id FROM licencas`)

	// Com o login fora do ar nada muda, e dá para tentar de novo.
	c.provedor.falha = errors.New("fora do ar")
	c.pedir(admin, "DELETE", rotaEmpresas+"/"+empresaA, "", 500)
	if n := c.contar(`SELECT count(*) FROM produtos`); n != 2 || len(c.armazem.arquivos) != 10 {
		t.Fatalf("mudou mesmo com falha: %d produtos, %d arquivos", n, len(c.armazem.arquivos))
	}
	c.provedor.falha = nil

	if r := c.pedir(admin, "DELETE", rotaEmpresas+"/"+empresaA, "", 200); r["pessoas"] != 2.0 {
		t.Errorf("resposta = %v", r)
	}
	for tabela, quer := range map[string]int{
		"empresas": 1, "lojas": 1, "produtos": 1, "produto_imagens": 1, "loja_imagens": 0, "licencas": 1, "faturas": 1,
		"loja_usuarios": 1, "avisos_por_email": 0, "favoritos_lojas": 1, "favoritos_produtos": 1, "clientes": 1,
	} {
		if n := c.contar(`SELECT count(*) FROM ` + tabela); n != quer {
			t.Errorf("%s: %d, esperado %d", tabela, n, quer)
		}
	}
	// Saem a dona e o gerente. O editor também trabalha na outra loja.
	c.pedir(dona, "GET", "/eu", "", 403)
	c.pedir(gerente, "GET", "/eu", "", 403)
	if s := c.lojasDe(editor); !slices.Equal(s, []string{"outra"}) {
		t.Errorf("lojas do editor = %v", s)
	}
	slices.Sort(c.provedor.excluidos)
	if x := c.provedor.excluidos; !slices.Equal(x, []string{"sub-" + dona, "sub-" + gerente}) {
		t.Errorf("excluídos no provedor = %v", x)
	}
	// Só sobram as fotos da outra loja.
	if len(c.armazem.arquivos) != 3 {
		t.Errorf("arquivos = %d, esperado 3", len(c.armazem.arquivos))
	}
	// Do histórico dela fica só que foi excluída, sem nomes. O da outra loja continua.
	if n := c.contar(`SELECT count(*) FROM auditoria`); n != 2 {
		t.Errorf("%d registros na auditoria, esperado 2", n)
	}
	if n := c.contar(`SELECT count(*) FROM auditoria WHERE acao = 'empresa.excluiu' AND alvo_id = '` + empresaA + `' AND usuario_id = '` + admin + `'
		AND dados = '{"de": {"lojas": 1, "pessoas": 2}}'`); n != 1 {
		t.Error("a auditoria não guardou a exclusão")
	}
	c.pedir(admin, "DELETE", rotaEmpresas+"/"+empresaA, "", 404)
}

func TestExcluirEmpresaDeQuemTemOutra(t *testing.T) {
	c := cenarioAdmin(t)
	// A dona fica com as duas; quem administra a plataforma trabalha em uma delas.
	c.pedir(admin, "PUT", rotaEmpresas+"/"+empresaB+"/dono", `{"nome":"Dona","email":"dona@x.com"}`, 200)
	if _, err := c.db.Exec(t.Context(), `INSERT INTO loja_usuarios (loja_id, usuario_id, cargo) VALUES ('`+outra+`', '`+admin+`', 'X')`); err != nil {
		t.Fatal(err)
	}
	if r := c.pedir(admin, "DELETE", rotaEmpresas+"/"+empresaB, "", 200); r["pessoas"] != 0.0 {
		t.Errorf("resposta = %v", r)
	}
	if s := c.lojasDe(dona); !slices.Equal(s, []string{"loja"}) {
		t.Errorf("lojas da dona = %v", s)
	}
	c.pedir(admin, "GET", rotaEmpresas, "", 200)
}

func TestTransferirEExcluirOAntigoDono(t *testing.T) {
	c := cenarioAdmin(t)
	rota := rotaEmpresas + "/" + empresaA + "/dono"
	c.provedor.falha = errors.New("fora do ar")
	c.pedir(admin, "PUT", rota, `{"nome":"Ana","email":"ana@x.com","excluirAntigo":true}`, 500)
	if s := c.lojasDe(dona); !slices.Equal(s, []string{"loja"}) || len(c.correio.enviados) != 0 {
		t.Errorf("mudou mesmo com falha: %v, %v", s, c.correio.enviados)
	}
	c.provedor.falha = nil
	if r := c.pedir(admin, "PUT", rota, `{"nome":"Ana","email":"ana@x.com","excluirAntigo":true}`, 200); r["antigoExcluido"] != true || r["conviteEnviado"] != true {
		t.Errorf("resposta = %v", r)
	}
	c.pedir(dona, "GET", "/eu", "", 403)
	if n := c.contar(`SELECT count(*) FROM lojas WHERE empresa_id = '` + empresaA + `'`); n != 1 {
		t.Error("a empresa devia continuar")
	}
	if n := c.contar(`SELECT count(*) FROM auditoria WHERE dados::text LIKE '%@x.com%'`); n != 0 {
		t.Error("a auditoria guardou e-mails")
	}

	// Quem ainda trabalha em outra loja continua com a conta.
	c.pedir(admin, "PUT", rota, `{"nome":"Outro","email":"outro@x.com"}`, 200)
	if r := c.pedir(admin, "PUT", rota, `{"nome":"Ana","email":"ana@x.com","excluirAntigo":true}`, 200); r["antigoExcluido"] != false {
		t.Errorf("resposta = %v", r)
	}
	if s := c.lojasDe(outroDon); !slices.Equal(s, []string{"outra"}) {
		t.Errorf("lojas do outro dono = %v", s)
	}
}

func TestExcluirLojista(t *testing.T) {
	c := cenarioAdmin(t)
	c.encher()
	c.pedir(admin, "DELETE", rotaLojistas+"/"+dona, "", 422)  // antes, transfere ou exclui a empresa
	c.pedir(admin, "DELETE", rotaLojistas+"/"+admin, "", 422) // administra a plataforma
	c.provedor.falha = errors.New("fora do ar")
	c.pedir(admin, "DELETE", rotaLojistas+"/"+editor, "", 500)
	c.provedor.falha = nil
	c.pedir(editor, "GET", "/eu", "", 200)

	c.pedir(admin, "DELETE", rotaLojistas+"/"+editor, "", 204)
	c.pedir(editor, "GET", "/eu", "", 403)
	if !slices.Equal(c.provedor.excluidos, []string{"sub-" + editor}) {
		t.Errorf("excluídos no provedor = %v", c.provedor.excluidos)
	}
	// O que a pessoa fez continua registrado, com um código que não leva mais a ninguém.
	if n := c.contar(`SELECT count(*) FROM auditoria WHERE usuario_id = '` + editor + `'`); n != 1 {
		t.Errorf("%d registros do editor, esperado 1", n)
	}
	if n := c.contar(`SELECT count(*) FROM auditoria WHERE acao = 'lojista.excluiu' AND alvo_id = '` + editor + `' AND dados = '{}'`); n != 1 {
		t.Error("a auditoria não guardou a exclusão")
	}
}

func TestListarLojistas(t *testing.T) {
	c := cenarioAdmin(t)
	c.encher()
	listar := func(busca string) map[string]map[string]any {
		r := map[string]map[string]any{}
		for _, x := range c.pedir(admin, "GET", rotaLojistas+busca, "", 200)["lojistas"].([]any) {
			p := x.(map[string]any)
			r[p["id"].(string)] = p
		}
		return r
	}
	todos := listar("")
	if len(todos) != 4 || todos[admin] != nil {
		t.Errorf("lojistas = %v", todos)
	}
	if v := todos[editor]["vinculos"].([]any); len(v) != 2 || v[0] != "Editor em Loja" || v[1] != "Vendedor em Outra" {
		t.Errorf("vínculos do editor = %v", v)
	}
	if v := todos[dona]["vinculos"].([]any); todos[dona]["dono"] != true || len(v) != 1 || v[0] != "Dono de A" {
		t.Errorf("dona = %v", todos[dona])
	}
	// Quem saiu da equipe continua na lista, para ser excluído se pedir.
	c.pedir(dona, "DELETE", equipe+"/"+gerente, "", 204)
	if g := listar("?busca=GERENTE%40x"); len(g) != 1 || len(g[gerente]["vinculos"].([]any)) != 0 || g[gerente]["dono"] != false {
		t.Errorf("busca = %v", g)
	}
	if len(listar("?busca=%25")) != 0 || len(listar("?pagina=2")) != 0 {
		t.Error("busca ou página")
	}
}
