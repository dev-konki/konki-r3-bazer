package server

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"konkilojaslocais/backend/internal/imagens"
)

const rotaCopia = rotaEmpresas + "/" + empresaA + "/copia"

func (c *cenario) baixar() map[string]string {
	c.t.Helper()
	req := httptest.NewRequest("GET", rotaCopia, nil)
	req.Header.Set("Authorization", "Bearer "+admin)
	rec := httptest.NewRecorder()
	c.api.ServeHTTP(rec, req)
	if d := rec.Header().Get("Content-Disposition"); rec.Code != 200 || d != `attachment; filename="konki-a.zip"` {
		c.t.Fatalf("%d, %q: %s", rec.Code, d, rec.Body)
	}
	z, err := zip.NewReader(bytes.NewReader(rec.Body.Bytes()), int64(rec.Body.Len()))
	if err != nil {
		c.t.Fatal(err)
	}
	r := map[string]string{}
	for _, f := range z.File {
		a, err := f.Open()
		if err != nil {
			c.t.Fatal(err)
		}
		b, err := io.ReadAll(a)
		if err != nil {
			c.t.Fatal(err)
		}
		r[f.Name] = string(b)
	}
	return r
}

// comImagens troca as chaves de encher por outras que o armazém aceita.
func (c *cenario) comImagens() {
	c.encher()
	chave := func(n string) string { return "lojas/" + loja + "/" + strings.Repeat(n, 32) }
	c.executar(`
		UPDATE lojas SET logo = '` + chave("a") + `', cnpj = '11222333000181', razao_social = 'A Ltda' WHERE id = '` + loja + `';
		UPDATE loja_imagens SET arquivo = '` + chave("b") + `';
		UPDATE produto_imagens SET arquivo = '` + chave("c") + `', opcao = 'Azul' WHERE arquivo = 'foto-do-produto';
		INSERT INTO produto_imagens (produto_id, arquivo, ordem) VALUES ('01900000-0000-7000-8000-0000000000b1', '` + chave("d") + `', 1);
		UPDATE produtos SET preco_centavos = 12990, descricao = '=1+1', tags = '{festa}' WHERE slug = 'vestido'`)
	c.armazem.arquivos = map[string][]byte{
		chave("a") + "/400.jpg": []byte("LOGO"), chave("b") + "/1600.jpg": []byte("FACHADA"), chave("c") + "/1600.jpg": []byte("VESTIDO"),
	}
}

func TestSoAdminCopiaEmpresa(t *testing.T) {
	c := cenarioAdmin(t)
	c.pedir("", "GET", rotaCopia, "", 401)
	c.pedir(dona, "GET", rotaCopia, "", 403)
	c.pedir(outroDon, "GET", rotaCopia, "", 403)
	c.pedir(admin, "GET", rotaEmpresas+"/nao-existe/copia", "", 404)
	if n := c.contar(`SELECT count(*) FROM auditoria`); n != 0 {
		t.Errorf("%d registros na auditoria", n)
	}
}

func TestCopiaDaEmpresa(t *testing.T) {
	c := cenarioAdmin(t)
	c.comImagens()
	c.executar(`INSERT INTO faturas (loja_id, plano_id, valor_centavos, periodo_meses, vencimento, situacao, pago_em, forma, observacao)
		SELECT id, (SELECT id FROM planos), 9990, 1, '2026-03-10', 'paga', '2026-03-09', 'pix', 'nota interna' FROM lojas`)
	z := c.baixar()

	nomes := []string{}
	for n := range z {
		nomes = append(nomes, n)
	}
	slices.Sort(nomes)
	if quer := []string{"LEIA-ME.txt", "dados.json", "faturas.csv", "imagens/loja/logotipo.jpg", "imagens/loja/loja/1.jpg", "imagens/loja/produtos/vestido/1.jpg",
		"licencas.csv", "produtos.csv"}; !slices.Equal(nomes, quer) {
		t.Errorf("arquivos = %v", nomes)
	}
	if z["imagens/loja/logotipo.jpg"] != "LOGO" || z["imagens/loja/loja/1.jpg"] != "FACHADA" || z["imagens/loja/produtos/vestido/1.jpg"] != "VESTIDO" {
		t.Error("imagens trocadas")
	}
	// A segunda foto não está no armazém: a cópia sai e avisa.
	if !strings.Contains(z["LEIA-ME.txt"], "imagens/loja/produtos/vestido/2.jpg") {
		t.Errorf("leia-me = %s", z["LEIA-ME.txt"])
	}

	var d struct {
		Nome  string
		Dono  struct{ Email string }
		Lojas []struct {
			Slug, CNPJ, Logo string
			Fotos            []string
			Equipe           []struct{ Nome, Email, Cargo string }
			Licencas         []struct{ Plano string }
			Produtos         []struct {
				Nome, Categoria string
				PrecoCentavos   int `json:"preco_centavos"`
				Fotos           []struct{ Arquivo, Opcao string }
			}
			Historico []struct{ Quem, Acao string }
		}
		Historico []struct{ Acao string }
	}
	if err := json.Unmarshal([]byte(z["dados.json"]), &d); err != nil {
		t.Fatal(err)
	}
	if d.Nome != "A" || d.Dono.Email != "dona@x.com" || len(d.Lojas) != 1 || len(d.Historico) != 1 {
		t.Fatalf("dados = %+v", d)
	}
	l := d.Lojas[0]
	if l.Slug != "loja" || l.CNPJ != "11222333000181" || l.Logo != "imagens/loja/logotipo.jpg" || !slices.Equal(l.Fotos, []string{"imagens/loja/loja/1.jpg"}) ||
		len(l.Equipe) != 2 || l.Equipe[0].Email != "editor@x.com" || len(l.Licencas) != 1 || l.Licencas[0].Plano != "P" ||
		len(l.Historico) != 1 || l.Historico[0].Quem != "Dona" {
		t.Errorf("loja = %+v", l)
	}
	if p := l.Produtos; len(p) != 1 || p[0].Categoria != "C" || p[0].PrecoCentavos != 12990 || len(p[0].Fotos) != 2 ||
		p[0].Fotos[0].Arquivo != "imagens/loja/produtos/vestido/1.jpg" || p[0].Fotos[0].Opcao != "Azul" {
		t.Errorf("produtos = %+v", p)
	}
	// Nada de outra empresa nem dos clientes.
	tudo := z["dados.json"] + z["produtos.csv"] + z["licencas.csv"] + z["faturas.csv"]
	for _, x := range []string{"nota interna", "Saia", "Outra", "outro@x.com", "Carla", "carla@x.com"} {
		if strings.Contains(tudo, x) {
			t.Errorf("a cópia tem %q", x)
		}
	}

	if p := z["produtos.csv"]; !strings.HasPrefix(p, "\ufeffLoja;Produto;") || !strings.Contains(p, "Loja;Vestido;C;S;;;129,90;Sim;festa;'=1+1;") {
		t.Errorf("produtos.csv = %s", p)
	}
	if li := strings.Split(strings.TrimSpace(z["licencas.csv"]), "\n"); len(li) != 2 || !strings.HasPrefix(li[1], "Loja;P;0,00;1;") {
		t.Errorf("licencas.csv = %v", li)
	}
	if f := strings.Split(strings.TrimSpace(z["faturas.csv"]), "\n"); len(f) != 2 || !strings.Contains(f[1], ";Loja;P;99,90;") || !strings.HasSuffix(f[1], ";10/03/2026;paga;09/03/2026;pix") {
		t.Errorf("faturas.csv = %v", f)
	}
	if !strings.Contains(z["dados.json"], `"valor_centavos": 9990`) {
		t.Error("dados.json sem as faturas")
	}
	if n := c.contar(`SELECT count(*) FROM auditoria WHERE acao = 'empresa.copiou' AND alvo_id = '` + empresaA + `' AND usuario_id = '` + admin + `'`); n != 1 {
		t.Error("a auditoria não guardou a cópia")
	}
}

type foraDoAr struct{ *armazem }

func (foraDoAr) Abrir(context.Context, string) (io.ReadCloser, error) {
	return nil, errors.New("fora do ar")
}

// Uma cópia incompleta não pode parecer inteira.
func TestCopiaInterrompida(t *testing.T) {
	c := cenarioAdmin(t)
	c.comImagens()
	c.servidor.Imagens = imagens.Novas(foraDoAr{c.armazem})
	s := httptest.NewServer(c.servidor.Rotas())
	defer s.Close()
	req, _ := http.NewRequest("GET", s.URL+rotaCopia, nil)
	req.Header.Set("Authorization", "Bearer "+admin)
	r, err := http.DefaultClient.Do(req)
	if err == nil {
		defer r.Body.Close()
		_, err = io.ReadAll(r.Body)
	}
	if err == nil {
		t.Error("a cópia interrompida chegou como se estivesse inteira")
	}
}
