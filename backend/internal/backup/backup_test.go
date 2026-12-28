package backup

import (
	"bytes"
	"context"
	"crypto/rand"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"

	"konkilojaslocais/backend/internal/regras"
)

type armazem struct {
	arquivos map[string]string
	falha    error
}

func (a *armazem) Listar(_ context.Context, fn func(string) error) error {
	if a.falha != nil {
		return a.falha
	}
	for k := range a.arquivos {
		if err := fn(k); err != nil {
			return err
		}
	}
	return fn("apagada-depois-de-listada")
}

func (a *armazem) Abrir(_ context.Context, chave string) (io.ReadCloser, error) {
	if x, ok := a.arquivos[chave]; ok {
		return io.NopCloser(strings.NewReader(x)), nil
	}
	return nil, regras.ErrNaoEncontrado
}

func (a *armazem) Guardar(_ context.Context, chave string, conteudo []byte) error {
	a.arquivos[chave] = string(conteudo)
	return a.falha
}

type cenario struct {
	*testing.T
	*Backup
	imagens *armazem
	prefixo string
}

// Dois bancos só do teste, no mesmo servidor, com uma tabela cada um.
func novoCenario(t *testing.T) cenario {
	t.Helper()
	url := os.Getenv("DATABASE_URL")
	if url == "" {
		t.Skip("DATABASE_URL não definida: rode com `task check`")
	}
	t.Parallel()
	p, err := NovoPostgres(url, "docker", "compose", "exec", "-T", "db")
	if err != nil {
		t.Fatal(err)
	}
	prefixo := "teste_b_" + strings.ToLower(rand.Text()[:12])
	a := &armazem{arquivos: map[string]string{"lojas/1/a.jpg": "foto a", "lojas/1/b.jpg": "foto b"}}
	c := cenario{t, &Backup{Pasta: filepath.Join(t.TempDir(), "copias"), Bancos: []string{prefixo + "x", prefixo + "y"}, Postgres: p, Armazem: a}, a, prefixo}
	t.Cleanup(func() {
		if err := p.apagar(c.bancos()); err != nil {
			t.Error(err)
		}
	})
	for _, b := range c.Bancos {
		c.sql("postgres", `CREATE DATABASE `+b)
		c.sql(b, `CREATE TABLE coisas (nome text); INSERT INTO coisas VALUES ('antes')`)
	}
	return c
}

func (c cenario) sql(banco, sql string) {
	c.Helper()
	if err := c.Postgres.em(context.Background(), banco, func(x *pgx.Conn) error { _, err := x.Exec(context.Background(), sql); return err }); err != nil {
		c.Fatal(err)
	}
}

func (c cenario) ler(banco, sql string) (r string) {
	c.Helper()
	if err := c.Postgres.em(context.Background(), banco, func(x *pgx.Conn) error { return x.QueryRow(context.Background(), sql).Scan(&r) }); err != nil {
		c.Fatal(err)
	}
	return r
}

func (c cenario) bancos() []string {
	return strings.Fields(c.ler("postgres", `SELECT COALESCE(string_agg(datname, ' ' ORDER BY datname), '') FROM pg_database WHERE starts_with(datname, '`+c.prefixo+`')`))
}

func (c cenario) criar() string {
	c.Helper()
	pasta, r, err := c.Criar(c.Context())
	if err != nil || r.Imagens != 2 {
		c.Fatalf("criar = %+v, %v", r, err)
	}
	return pasta
}

// Nada mudou: os mesmos bancos, com os dados de depois da cópia.
func (c cenario) intacto() {
	c.Helper()
	if b := c.bancos(); len(b) != 2 {
		c.Errorf("bancos = %v", b)
	}
	for _, b := range c.Bancos {
		if x := c.ler(b, `SELECT nome FROM coisas`); x != "depois" {
			c.Errorf("%s = %q", b, x)
		}
	}
}

func (c cenario) mudarTudo() {
	for _, b := range c.Bancos {
		c.sql(b, `UPDATE coisas SET nome = 'depois'`)
	}
	delete(c.imagens.arquivos, "lojas/1/a.jpg")
	c.imagens.arquivos["lojas/1/c.jpg"] = "foto c"
}

func TestCriarERestaurar(t *testing.T) {
	c := novoCenario(t)
	c.sql("postgres", `GRANT CREATE ON DATABASE `+c.Bancos[1]+` TO pg_monitor`)
	pasta := c.criar()
	if i, err := os.Stat(pasta); err != nil || i.Mode().Perm() != 0o700 {
		t.Errorf("outros podem ler a cópia: %v %v", i.Mode(), err)
	}
	c.mudarTudo()

	if _, err := c.Testar(t.Context(), pasta); err != nil {
		t.Error(err)
	}
	c.intacto()

	antigos, err := c.Restaurar(t.Context(), pasta)
	if err != nil || len(antigos) != 2 {
		t.Fatalf("restaurar = %v, %v", antigos, err)
	}
	for i, b := range c.Bancos {
		if x := c.ler(b, `SELECT nome FROM coisas`); x != "antes" {
			t.Errorf("%s = %q", b, x)
		}
		if x := c.ler(antigos[i], `SELECT nome FROM coisas`); x != "depois" {
			t.Errorf("%s = %q", antigos[i], x)
		}
	}
	if len(c.bancos()) != 4 {
		t.Errorf("bancos = %v", c.bancos())
	}
	if x := c.ler("postgres", `SELECT has_database_privilege('pg_monitor', '`+c.Bancos[1]+`', 'CREATE')::text`); x != "true" {
		t.Error("perdeu a permissão do banco")
	}
	if a := c.imagens.arquivos; a["lojas/1/a.jpg"] != "foto a" || a["lojas/1/c.jpg"] != "foto c" {
		t.Errorf("imagens = %v", a)
	}
}

func TestServidorNovo(t *testing.T) {
	c := novoCenario(t)
	pasta := c.criar()
	if err := c.Postgres.apagar(c.Bancos); err != nil {
		t.Fatal(err)
	}
	if antigos, err := c.Restaurar(t.Context(), pasta); err != nil || len(antigos) != 0 {
		t.Fatalf("restaurar = %v, %v", antigos, err)
	}
	if x := c.ler(c.Bancos[0], `SELECT nome FROM coisas`); x != "antes" {
		t.Errorf("ficou %q", x)
	}
}

func TestRecusasAoRestaurar(t *testing.T) {
	c := novoCenario(t)
	pasta := c.criar()
	c.mudarTudo()
	recusa := func(que string) {
		t.Helper()
		if _, err := c.Restaurar(t.Context(), pasta); err == nil {
			t.Errorf("restaurou com %s", que)
		}
		c.intacto()
	}

	if err := c.Postgres.em(t.Context(), c.Bancos[1], func(*pgx.Conn) error { recusa("um banco em uso"); return nil }); err != nil {
		t.Fatal(err)
	}
	c.imagens.falha = errors.New("fora do ar")
	recusa("o armazém fora do ar")
	c.imagens.falha = nil

	dump := filepath.Join(pasta, arquivoDo(c.Bancos[1]))
	bom, err := os.ReadFile(dump)
	if err != nil {
		t.Fatal(err)
	}
	trocarArquivo := func(b []byte) {
		if err := os.WriteFile(dump, b, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	trocarArquivo(bytes.Replace(bom, []byte("coisas"), []byte("coisaz"), 1))
	recusa("um arquivo alterado")
	if _, err := c.Testar(t.Context(), pasta); err == nil {
		t.Error("o teste aprovou um arquivo alterado")
	}
	trocarArquivo(bom)
	if err := os.Remove(filepath.Join(pasta, arquivoResumo)); err != nil {
		t.Fatal(err)
	}
	recusa("uma cópia incompleta")
}

func TestVencidas(t *testing.T) {
	c := novoCenario(t)
	dia := func(n int) string { return time.Now().UTC().AddDate(0, 0, -n).Format(formato) }
	vencida, recente := dia(30), dia(28)
	for _, x := range []string{vencida, dia(31) + parcial, recente, "outra-coisa"} {
		if err := os.MkdirAll(filepath.Join(c.Pasta, x), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	nomes := func() (r []string) {
		itens, err := os.ReadDir(c.Pasta)
		if err != nil {
			t.Fatal(err)
		}
		for _, i := range itens {
			r = append(r, i.Name())
		}
		return r
	}
	// Uma falha não apaga as antigas nem deixa restos.
	c.imagens.falha = errors.New("fora do ar")
	if _, _, err := c.Criar(t.Context()); err == nil {
		t.Error("criou sem as imagens")
	}
	if n := nomes(); len(n) != 4 {
		t.Errorf("depois da falha = %v", n)
	}
	c.imagens.falha = nil
	if u, err := c.Ultima(); err != nil || filepath.Base(u) != recente {
		t.Errorf("última antes = %s, %v", u, err)
	}
	nova := filepath.Base(c.criar())
	if u, err := c.Ultima(); err != nil || filepath.Base(u) != nova {
		t.Errorf("última depois = %s, %v", u, err)
	}
	if n := strings.Join(nomes(), " "); n != recente+" "+nova+" outra-coisa" {
		t.Errorf("ficaram %s", n)
	}
}
