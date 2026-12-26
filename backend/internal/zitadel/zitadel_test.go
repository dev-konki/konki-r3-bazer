package zitadel

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"konkilojaslocais/backend/internal/contas"
)

type pedido struct {
	caminho string
	cab     http.Header
	corpo   M
}

type resposta struct {
	status int
	corpo  string
}

// falso responde a cada caminho com o que foi combinado, ou 200 vazio, e guarda os pedidos.
func falso(t *testing.T, respostas map[string]resposta) (*Cliente, *[]pedido) {
	t.Helper()
	var pedidos []pedido
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		p := pedido{caminho: r.URL.Path, cab: r.Header}
		if err := json.NewDecoder(r.Body).Decode(&p.corpo); err != nil && err != io.EOF {
			t.Error(err)
		}
		pedidos = append(pedidos, p)
		if res, ok := respostas[r.URL.Path]; ok {
			w.WriteHeader(res.status)
			_, _ = io.WriteString(w, res.corpo)
			return
		}
		_, _ = io.WriteString(w, "{}")
	}))
	t.Cleanup(s.Close)
	return &Cliente{Issuer: s.URL, Token: "segredo", OrgID: "org", LoginURL: "http://login", HTTP: s.Client()}, &pedidos
}

const (
	criarUsuario = "/zitadel.user.v2.UserService/CreateUser"
	criarConvite = "/zitadel.user.v2.UserService/CreateInviteCode"
	jaExiste     = `{"code":"already_exists","message":"Errors.User.AlreadyExisting (X-1)"}`
)

func TestChamar(t *testing.T) {
	z, pedidos := falso(t, map[string]resposta{
		"/zitadel.a/Ok":     {200, `{"nome":"Ana"}`},
		"/zitadel.a/Recusa": {403, `{"code":"permission_denied","message":"sem acesso"}`},
		"/zitadel.a/Html":   {502, "<html>" + strings.Repeat("x", 500)},
	})
	var r struct{ Nome string }
	if err := z.Chamar(t.Context(), "a/Ok", M{"x": 1}, &r); err != nil || r.Nome != "Ana" {
		t.Errorf("resposta = %+v, %v", r, err)
	}
	if p := (*pedidos)[0]; p.cab.Get("Authorization") != "Bearer segredo" || p.cab.Get("x-zitadel-orgid") != "" {
		t.Errorf("cabeçalhos = %v", p.cab)
	}
	var e *Erro
	if err := z.Chamar(t.Context(), "a/Recusa", M{}, nil); !errors.As(err, &e) || e.Status != 403 || e.Codigo != "permission_denied" {
		t.Errorf("erro = %v", err)
	}
	if err := z.Chamar(t.Context(), "a/Html", M{}, nil); !errors.As(err, &e) || e.Status != 502 || len(e.Mensagem) != 200 {
		t.Errorf("erro = %v", err)
	}
	if strings.Contains(e.Error(), "segredo") {
		t.Error("o erro mostra o token")
	}
}

func TestCriarRegra(t *testing.T) {
	z, pedidos := falso(t, map[string]resposta{
		"/existe": {409, `{"code":6,"message":"já existe"}`},
		"/falha":  {400, `{"code":3,"message":"inválida"}`},
	})
	if err := z.CriarRegra(t.Context(), "/nova", "123", M{}); err != nil {
		t.Error(err)
	}
	if org := (*pedidos)[0].cab.Get("x-zitadel-orgid"); org != "123" {
		t.Errorf("organização = %q", org)
	}
	if err := z.CriarRegra(t.Context(), "/existe", "123", M{}); err != nil {
		t.Errorf("regra existente devia ser mantida: %v", err)
	}
	if err := z.CriarRegra(t.Context(), "/falha", "123", M{}); err == nil {
		t.Error("falha ignorada")
	}
}

func TestCriar(t *testing.T) {
	z, pedidos := falso(t, nil)
	if _, err := z.Criar(t.Context(), "id-1", "Ana Maria Lima", "ana@x.com", ""); err != nil {
		t.Fatal(err)
	}
	if _, err := z.Criar(t.Context(), "id-2", "Bia", "bia@x.com", "senha"); err != nil {
		t.Fatal(err)
	}
	semSenha, comSenha := (*pedidos)[0].corpo, (*pedidos)[1].corpo
	if semSenha["userId"] != "id-1" || semSenha["organizationId"] != "org" {
		t.Errorf("corpo = %v", semSenha)
	}
	h := semSenha["human"].(M)
	if p := h["profile"].(M); p["givenName"] != "Ana" || p["familyName"] != "Maria Lima" {
		t.Errorf("perfil = %v", p)
	}
	if h["password"] != nil || h["email"].(M)["isVerified"] != nil {
		t.Errorf("sem senha, o e-mail só se confirma pelo convite: %v", h)
	}
	h = comSenha["human"].(M)
	if h["profile"].(M)["familyName"] != "Bia" {
		t.Error("o Zitadel exige sobrenome")
	}
	if h["password"].(M)["password"] != "senha" || h["email"].(M)["isVerified"] != true {
		t.Errorf("conta com senha = %v", h)
	}
}

func TestConvidar(t *testing.T) {
	// Reenviar o convite passa por uma conta que já existe.
	z, pedidos := falso(t, map[string]resposta{criarUsuario: {409, jaExiste}})
	i, err := z.Convidar(t.Context(), "id-1", "Ana", "ana@x.com")
	if err != nil {
		t.Fatal(err)
	}
	if i != (contas.Identidade{Emissor: z.Issuer, Sujeito: "id-1"}) {
		t.Errorf("identidade = %+v", i)
	}
	if len(*pedidos) != 2 || (*pedidos)[1].caminho != criarConvite {
		t.Fatalf("pedidos = %v", *pedidos)
	}
	modelo := (*pedidos)[1].corpo["sendCode"].(M)["urlTemplate"].(string)
	if !strings.HasPrefix(modelo, "http://login/verify?") || !strings.Contains(modelo, "invite=true") {
		t.Errorf("link = %s", modelo)
	}
}

func TestConvidarParaNaPrimeiraFalha(t *testing.T) {
	z, pedidos := falso(t, map[string]resposta{criarUsuario: {500, `{}`}})
	if _, err := z.Convidar(t.Context(), "id-1", "Ana", "ana@x.com"); err == nil || len(*pedidos) != 1 {
		t.Errorf("erro = %v, pedidos = %d", err, len(*pedidos))
	}
}

func TestClienteHTTPUsaARedeInterna(t *testing.T) {
	var recebido *http.Request
	s := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) { recebido = r }))
	defer s.Close()
	c, err := ClienteHTTP("http://login.invalid:8081", s.URL)
	if err != nil {
		t.Fatal(err)
	}
	res, err := c.Get("http://login.invalid:8081/caminho?a=1")
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if recebido.URL.String() != "/caminho?a=1" || recebido.Header.Get("x-zitadel-instance-host") != "login.invalid" ||
		recebido.Header.Get("x-zitadel-public-host") != "login.invalid:8081" {
		t.Errorf("pedido = %s %v", recebido.URL, recebido.Header)
	}
	// Outros endereços não são desviados.
	if res, err = c.Get(s.URL + "/outro"); err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if recebido.Header.Get("x-zitadel-public-host") != "" {
		t.Error("cabeçalho enviado a outro endereço")
	}
}

func TestREST(t *testing.T) {
	var metodo, corpo string
	s := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		lido, _ := io.ReadAll(r.Body)
		metodo, corpo = r.Method, string(lido)
	}))
	defer s.Close()
	z := &Cliente{Issuer: s.URL, HTTP: s.Client()}
	if err := z.REST(t.Context(), http.MethodGet, "/regra", nil, nil); err != nil || metodo != "GET" || corpo != "" {
		t.Errorf("%s com corpo %q: %v", metodo, corpo, err)
	}
}

func TestBaixarNaoLevaOTokenParaFora(t *testing.T) {
	z, _ := falso(t, nil)
	fora := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { t.Error("pedido enviado para fora") }))
	defer fora.Close()
	for _, endereco := range []string{fora.URL + "/logo", z.Issuer + ".invalid/logo"} {
		if _, err := z.Baixar(t.Context(), endereco); err == nil {
			t.Errorf("aceitou %s", endereco)
		}
	}
}
