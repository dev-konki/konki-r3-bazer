package server

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"sync"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"

	"konkilojaslocais/backend/internal/auditoria"
	"konkilojaslocais/backend/internal/avisos"
	"konkilojaslocais/backend/internal/banners"
	"konkilojaslocais/backend/internal/campanhas"
	"konkilojaslocais/backend/internal/catalogo"
	"konkilojaslocais/backend/internal/clientes"
	"konkilojaslocais/backend/internal/colecoes"
	"konkilojaslocais/backend/internal/configuracoes"
	"konkilojaslocais/backend/internal/contas"
	"konkilojaslocais/backend/internal/cupons"
	"konkilojaslocais/backend/internal/descontos"
	"konkilojaslocais/backend/internal/empresas"
	"konkilojaslocais/backend/internal/estatisticas"
	"konkilojaslocais/backend/internal/faturas"
	"konkilojaslocais/backend/internal/imagens"
	"konkilojaslocais/backend/internal/licencas"
	"konkilojaslocais/backend/internal/moderacao"
	"konkilojaslocais/backend/internal/pagamentos"
	"konkilojaslocais/backend/internal/planos"
	"konkilojaslocais/backend/internal/produtos"
	"konkilojaslocais/backend/internal/promocoes"
	"konkilojaslocais/backend/internal/registros"
	"konkilojaslocais/backend/internal/regras"
	"konkilojaslocais/backend/internal/termos"
	"konkilojaslocais/backend/internal/vitrine"
	"konkilojaslocais/backend/migrations"
)

// modelo é um banco com as migrações, copiado para cada teste: aplicá-las de novo em cada um levaria mais que os testes.
var modelo struct {
	sync.Once
	nome string
	err  error
}

func criarModelo(principal *sql.DB, base string) (nome string, err error) {
	nome = "teste_modelo_" + strings.ToLower(rand.Text())
	if _, err := principal.Exec("CREATE DATABASE " + nome); err != nil {
		return "", err
	}
	u, err := url.Parse(base)
	if err != nil {
		return nome, err
	}
	u.Path = "/" + nome
	migrar, err := sql.Open("pgx", u.String())
	if err != nil {
		return nome, err
	}
	defer migrar.Close()
	p, err := goose.NewProvider(goose.DialectPostgres, migrar, migrations.FS)
	if err != nil {
		return nome, err
	}
	_, err = p.Up(context.Background())
	return nome, err
}

func TestMain(m *testing.M) {
	codigo := m.Run()
	if modelo.nome != "" {
		if principal, err := sql.Open("pgx", os.Getenv("DATABASE_URL")); err == nil {
			_, err = principal.Exec("DROP DATABASE " + modelo.nome)
			if err != nil {
				fmt.Fprintln(os.Stderr, "apagar o banco modelo:", err)
			}
		}
	}
	os.Exit(codigo)
}

// bancoDeTeste cria um banco só para o teste, apagado no fim.
func bancoDeTeste(t *testing.T) *pgxpool.Pool {
	t.Helper()
	base := os.Getenv("DATABASE_URL")
	if base == "" {
		t.Skip("DATABASE_URL não definida: rode com `task check`")
	}
	ctx := context.Background()
	principal, err := sql.Open("pgx", base)
	if err != nil {
		t.Fatal(err)
	}
	t.Parallel()
	modelo.Do(func() { modelo.nome, modelo.err = criarModelo(principal, base) })
	if modelo.err != nil {
		t.Fatal(modelo.err)
	}
	nome := "teste_" + strings.ToLower(rand.Text())
	if _, err := principal.Exec("CREATE DATABASE " + nome + " TEMPLATE " + modelo.nome); err != nil {
		t.Fatal(err)
	}
	u, err := url.Parse(base)
	if err != nil {
		t.Fatal(err)
	}
	u.Path = "/" + nome
	db, err := pgxpool.New(ctx, u.String())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		db.Close()
		if _, err := principal.Exec("DROP DATABASE " + nome); err != nil {
			t.Error(err)
		}
		principal.Close()
	})
	return db
}

// O provedor de teste tem os próprios ids, para nada depender de serem iguais aos nossos.
func noProvedor(id string) contas.Identidade {
	return contas.Identidade{Emissor: "https://provedor", Sujeito: "sub-" + id}
}

// tokenComOID aceita como token o id da pessoa no nosso banco.
type tokenComOID struct{}

func (tokenComOID) Verificar(_ context.Context, token string) (contas.Identidade, error) {
	if token == "invalido" {
		return contas.Identidade{}, errors.New("assinatura")
	}
	return noProvedor(token), nil
}

type correio struct {
	sync.Mutex
	enviados []string
	falha    error
}

func (c *correio) Convidar(_ context.Context, id, _, email string) (contas.Identidade, error) {
	c.Lock()
	defer c.Unlock()
	if c.falha != nil {
		return contas.Identidade{}, c.falha
	}
	c.enviados = append(c.enviados, email)
	return noProvedor(id), nil
}

const (
	dona     = "01900000-0000-7000-8000-000000000001"
	outroDon = "01900000-0000-7000-8000-000000000002"
	gerente  = "01900000-0000-7000-8000-000000000003"
	editor   = "01900000-0000-7000-8000-000000000004"
	loja     = "01900000-0000-7000-8000-0000000000a1"
	outra    = "01900000-0000-7000-8000-0000000000a2"
)

type cenario struct {
	t        *testing.T
	db       *pgxpool.Pool
	api      http.Handler
	correio  *correio
	armazem  *armazem
	provedor *provedor
	servidor *Servidor
}

// Uma loja com dona, gerente e editor, limite de 4 pessoas, e outra loja de outro dono.
func novoCenario(t *testing.T) *cenario {
	db := bancoDeTeste(t)
	_, err := db.Exec(context.Background(), `
		INSERT INTO usuarios (id, nome, email, primeiro_acesso_em) VALUES
			('`+dona+`', 'Dona', 'dona@x.com', now()), ('`+outroDon+`', 'Outro', 'outro@x.com', now()),
			('`+gerente+`', 'Gerente', 'gerente@x.com', now()), ('`+editor+`', 'Editor', 'editor@x.com', now());
		INSERT INTO identidades (emissor, sujeito, usuario_id) SELECT 'https://provedor', 'sub-' || id, id FROM usuarios;
		INSERT INTO aceites_dos_termos (usuario_id, versao) SELECT id, '`+termos.Versao+`' FROM usuarios;
		INSERT INTO empresas (id, nome, owner_id) VALUES
			('01900000-0000-7000-8000-0000000000e1', 'A', '`+dona+`'), ('01900000-0000-7000-8000-0000000000e2', 'B', '`+outroDon+`');
		INSERT INTO lojas (id, empresa_id, nome, slug, whatsapp) VALUES
			('`+loja+`', '01900000-0000-7000-8000-0000000000e1', 'Loja', 'loja', '5511999999999'),
			('`+outra+`', '01900000-0000-7000-8000-0000000000e2', 'Outra', 'outra', '5511999999999');
		INSERT INTO planos (nome, limite_produtos, limite_usuarios, preco_centavos, periodo_meses) VALUES ('P', 1, 4, 0, 1);
		INSERT INTO licencas (loja_id, plano_id, preco_centavos, periodo_meses, inicio, fim) SELECT l.id, p.id, p.preco_centavos, p.periodo_meses, current_date - 1, current_date + 1 FROM lojas l, planos p;
		INSERT INTO loja_usuarios (loja_id, usuario_id, cargo, permissoes) VALUES
			('`+loja+`', '`+gerente+`', 'Gerente', '{produtos.editar,equipe.gerenciar}'),
			('`+loja+`', '`+editor+`', 'Editor', '{produtos.editar}')`)
	if err != nil {
		t.Fatal(err)
	}
	c := &correio{}
	a := &armazem{arquivos: map[string][]byte{}}
	p := novoProvedor()
	s := &Servidor{DB: db, Clientes: clientes.Novos(db, p, orgClientes), Contas: contas.Novas(db), Catalogo: catalogo.Novo(db), Planos: planos.Novos(db), Empresas: empresas.Novas(db), Licencas: licencas.Novas(db), Faturas: faturas.Novas(db), Pagamentos: pagamentos.Novos(db, nil), Imagens: imagens.Novas(a), Produtos: produtos.Novos(db), Vitrine: vitrine.Nova(db), Promocoes: promocoes.Novas(db), Descontos: descontos.Novos(db), Cupons: cupons.Novos(db), Campanhas: campanhas.Novas(db), Estatisticas: estatisticas.Novas(db), Banners: banners.Novos(db), Colecoes: colecoes.Novas(db), Avisos: avisos.Novos(db), Configuracoes: configuracoes.Novas(db), Auditoria: auditoria.NovaConsulta(db), Registros: registros.Novos(db), Moderacao: moderacao.Nova(db), Tokens: tokenComOID{}, Convidador: c, Excluidor: p, ChaveDoSite: chaveDoSite}
	return &cenario{t, db, s.Rotas(), c, a, p, s}
}

// tentar devolve a resposta sem conferir nada.
func (c *cenario) tentar(quem, metodo, caminho, corpo string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(metodo, caminho, strings.NewReader(corpo))
	if quem != "" {
		req.Header.Set("Authorization", "Bearer "+quem)
	}
	rec := httptest.NewRecorder()
	c.api.ServeHTTP(rec, req)
	return rec
}

func (c *cenario) pedir(quem, metodo, caminho, corpo string, quer int) map[string]any {
	c.t.Helper()
	rec := c.tentar(quem, metodo, caminho, corpo)
	if rec.Code != quer {
		c.t.Errorf("%s %s = %d, esperado %d: %s", metodo, caminho, rec.Code, quer, rec.Body)
	}
	var r map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &r)
	return r
}

func (c *cenario) contar(sql string) (n int) {
	c.t.Helper()
	if err := c.db.QueryRow(context.Background(), sql).Scan(&n); err != nil {
		c.t.Fatal(err)
	}
	return n
}

func convite(email, permissoes string) string {
	return fmt.Sprintf(`{"nome":"Nova Pessoa","email":%q,"cargo":"Vendedor","permissoes":[%s]}`, email, permissoes)
}

const chaveDoSite = "chave-do-site"

const equipe = "/lojas/" + loja + "/equipe"

func TestAcesso(t *testing.T) {
	c := novoCenario(t)
	c.pedir("", "GET", "/eu", "", 401)
	c.pedir("invalido", "GET", "/eu", "", 401)
	c.pedir("so-no-zitadel", "GET", "/eu", "", 403)

	c.pedir(dona, "GET", equipe, "", 200)
	c.pedir(gerente, "GET", equipe, "", 200)
	c.pedir(editor, "GET", equipe, "", 403)
	// Para quem é de fora, a loja nem existe.
	c.pedir(outroDon, "GET", equipe, "", 404)
	c.pedir(outroDon, "POST", equipe, convite("a@x.com", ""), 404)
	c.pedir(outroDon, "DELETE", equipe+"/"+editor, "", 404)
	c.pedir(dona, "GET", "/lojas/qualquer/equipe", "", 404)
	// Dono de uma loja não alcança, pela sua rota, alguém de outra.
	c.pedir(outroDon, "DELETE", "/lojas/"+outra+"/equipe/"+editor, "", 404)

	c.pedir(dona, "PATCH", equipe+"/"+gerente, `{"bloqueado":true}`, 200)
	c.pedir(gerente, "GET", equipe, "", 404)
	if eu := c.pedir(gerente, "GET", "/eu", "", 200); len(eu["lojas"].([]any)) != 0 {
		t.Error("bloqueado ainda vê a loja")
	}

	if _, err := c.db.Exec(context.Background(), `UPDATE usuarios SET ativo = false WHERE id = $1`, dona); err != nil {
		t.Fatal(err)
	}
	c.pedir(dona, "GET", "/eu", "", 403)
}

func TestConvite(t *testing.T) {
	c := novoCenario(t)
	r := c.pedir(dona, "POST", equipe, convite(" Nova@X.com ", `"loja.editar"`), 201)
	if r["conviteEnviado"] != true || r["convitePendente"] != true || r["email"] != "nova@x.com" {
		t.Errorf("resposta inesperada: %v", r)
	}
	nova := r["id"].(string)
	c.pedir(dona, "POST", equipe, convite("nova@x.com", ""), 422)
	c.pedir(dona, "POST", equipe, convite("dona@x.com", ""), 422)
	c.pedir(dona, "POST", equipe, convite("sem-arroba", ""), 422)
	c.pedir(dona, "POST", equipe, convite("b@x.com", `"admin"`), 422)

	c.pedir(dona, "POST", equipe+"/"+nova+"/convite", "", 200)
	if n := len(c.correio.enviados); n != 2 {
		t.Errorf("%d e-mails, esperado 2", n)
	}
	c.pedir(nova, "GET", "/eu", "", 200)
	c.pedir(dona, "POST", equipe+"/"+nova+"/convite", "", 422)

	// Falha no e-mail não desfaz a entrada na equipe.
	c.correio.falha = errors.New("fora do ar")
	if r := c.pedir(dona, "POST", equipe, convite("c@x.com", ""), 201); r["conviteEnviado"] != false {
		t.Errorf("resposta inesperada: %v", r)
	}
	c.pedir(dona, "POST", equipe, convite("d@x.com", ""), 422) // limite de 4

	// Quem já tem conta não recebe convite.
	c.correio.falha = nil
	if r := c.pedir(outroDon, "POST", "/lojas/"+outra+"/equipe", convite("editor@x.com", ""), 201); r["convitePendente"] != false || r["nome"] != "Editor" {
		t.Errorf("resposta inesperada: %v", r)
	}
	if n := c.contar(`SELECT count(*) FROM auditoria WHERE acao = 'equipe.convidou'`); n != 3 {
		t.Errorf("%d registros de convite, esperado 3", n)
	}
}

func TestLimiteComConvitesSimultaneos(t *testing.T) {
	c := novoCenario(t)
	var wg sync.WaitGroup
	for i := range 6 {
		wg.Go(func() {
			req := httptest.NewRequest("POST", equipe, strings.NewReader(convite(fmt.Sprintf("p%d@x.com", i), "")))
			req.Header.Set("Authorization", "Bearer "+dona)
			c.api.ServeHTTP(httptest.NewRecorder(), req)
		})
	}
	wg.Wait()
	if n := c.contar(`SELECT count(*) FROM loja_usuarios WHERE loja_id = '` + loja + `'`); n != 4 {
		t.Errorf("equipe com %d pessoas, limite 4", n)
	}
}

func TestQuemNaoEDonoNaoAmpliaAcesso(t *testing.T) {
	c := novoCenario(t)
	c.pedir(gerente, "POST", equipe, convite("a@x.com", `"produtos.publicar"`), 422)
	c.pedir(gerente, "POST", equipe, convite("a@x.com", `"produtos.editar"`), 201)
	c.pedir(gerente, "PATCH", equipe+"/"+gerente, `{"permissoes":["loja.editar"]}`, 422)
	c.pedir(gerente, "PATCH", equipe+"/"+editor, `{"permissoes":["loja.editar"]}`, 422)

	c.pedir(dona, "PATCH", equipe+"/"+editor, `{"permissoes":["loja.editar"]}`, 200)
	c.pedir(gerente, "DELETE", equipe+"/"+editor, "", 422)
	c.pedir(dona, "DELETE", equipe+"/"+editor, "", 204)
	c.pedir(dona, "DELETE", equipe+"/"+editor, "", 404)
	if n := c.contar(`SELECT count(*) FROM auditoria`); n != 3 {
		t.Errorf("%d registros na auditoria, esperado 3", n)
	}
}

func TestTrocaDeProvedor(t *testing.T) {
	c := novoCenario(t)
	cs := contas.Novas(c.db)
	antiga, nova := noProvedor(dona), contas.Identidade{Emissor: "https://novo", Sujeito: "auth0|42"}

	// O mesmo "sub" em outro emissor é outra pessoa.
	if _, err := cs.Usuario(t.Context(), contas.Identidade{Emissor: nova.Emissor, Sujeito: antiga.Sujeito}); !errors.Is(err, regras.ErrNaoEncontrado) {
		t.Errorf("emissor desconhecido: %v", err)
	}
	if err := cs.Vincular(t.Context(), dona, nova); err != nil {
		t.Fatal(err)
	}
	// Durante a troca, os dois provedores levam à mesma conta e às mesmas lojas.
	for _, i := range []contas.Identidade{antiga, nova} {
		if u, err := cs.Usuario(t.Context(), i); err != nil || u.ID != dona || len(u.Lojas) != 1 {
			t.Errorf("%+v = %+v, %v", i, u, err)
		}
	}
	// A conta de uma pessoa não pode passar para outra.
	if err := cs.Vincular(t.Context(), editor, nova); err == nil {
		t.Error("identidade tomada por outra pessoa")
	}
	// Conta recriada no provedor: vale a nova, e a antiga deixa de entrar.
	recriada := contas.Identidade{Emissor: nova.Emissor, Sujeito: "auth0|43"}
	if err := cs.Vincular(t.Context(), dona, recriada); err != nil {
		t.Fatal(err)
	}
	if _, err := cs.Usuario(t.Context(), nova); !errors.Is(err, regras.ErrNaoEncontrado) {
		t.Errorf("identidade antiga ainda entra: %v", err)
	}
	if u, err := cs.Usuario(t.Context(), recriada); err != nil || u.ID != dona {
		t.Errorf("identidade recriada = %+v, %v", u, err)
	}
}
