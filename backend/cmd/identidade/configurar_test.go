package main

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"konkilojaslocais/backend/internal/zitadel"
)

// zitadelFalso guarda o corpo de cada chamada. Os caminhos em jaExistem respondem 409.
type zitadelFalso struct {
	recebidos map[string]zitadel.M
	jaExistem []string
	retorno   string
}

func (z *zitadelFalso) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	corpo := zitadel.M{}
	_ = json.NewDecoder(r.Body).Decode(&corpo)
	z.recebidos[r.URL.Path] = corpo
	for _, trecho := range z.jaExistem {
		if strings.Contains(r.URL.Path, trecho) {
			w.WriteHeader(http.StatusConflict)
			_, _ = io.WriteString(w, `{"code":"already_exists","message":"Errors.AlreadyExists"}`)
			return
		}
	}
	switch {
	case strings.HasSuffix(r.URL.Path, "/ListOrganizations"):
		_, _ = io.WriteString(w, `{"result":[{"id":"777"}]}`)
	case strings.HasSuffix(r.URL.Path, "/GetApplication"):
		_, _ = io.WriteString(w, `{"application":{"oidcConfiguration":{"clientId":"site","redirectUris":["`+z.retorno+`"]}}}`)
	case strings.HasSuffix(r.URL.Path, "/AddPersonalAccessToken"):
		_, _ = io.WriteString(w, `{"token":"token-novo"}`)
	default:
		_, _ = io.WriteString(w, `{}`)
	}
}

func TestConfigurar(t *testing.T) {
	falso := &zitadelFalso{recebidos: map[string]zitadel.M{}, retorno: "http://site/auth/retorno"}
	s := httptest.NewServer(falso)
	defer s.Close()
	t.Setenv("ZITADEL_ISSUER_URL", s.URL)
	t.Setenv("ZITADEL_LOGIN_URL", "http://login")
	t.Setenv("APP_URL", "http://site")
	token, env := filepath.Join(t.TempDir(), "token"), filepath.Join(t.TempDir(), "env")
	if err := os.WriteFile(token, []byte("admin\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := configurar(t.Context(), token, env); err != nil {
		t.Fatal(err)
	}

	if login := falso.recebidos["/management/v1/policies/login"]; login["allowRegister"] != true || login["defaultRedirectUri"] != "http://site/conta" {
		t.Errorf("regra de login dos clientes = %v", login)
	}
	if d := falso.recebidos["/admin/v1/orgs/"+orgClientes+"/policies/domain"]; d["userLoginMustBeDomain"] != true {
		t.Errorf("regra de domínio dos clientes = %v", d)
	}
	antes := lerEnv(env)
	for nome, quer := range map[string]string{
		"ZITADEL_ORG_ID": "777", "ZITADEL_ORG_CLIENTES": orgClientes, "NUXT_OIDC_ORG_LOJISTAS": "777", "NUXT_OIDC_ORG_CLIENTES": orgClientes,
		"NUXT_OIDC_CLIENT_ID": "site", "ZITADEL_API_TOKEN": "token-novo", "NUXT_SITE_URL": "http://site",
	} {
		if antes[nome] != quer {
			t.Errorf("%s = %q, esperado %q", nome, antes[nome], quer)
		}
	}
	if len(antes["NUXT_SESSAO_SENHA"]) < 32 {
		t.Error("senha da sessão curta demais")
	}
	if x := antes["REGISTROS_CHAVE"]; len(x) < 20 || x != antes["NUXT_REGISTROS_CHAVE"] {
		t.Error("o site e a API precisam da mesma chave dos registros")
	}
	if i, err := os.Stat(env); err != nil || i.Mode().Perm() != 0o600 {
		t.Errorf("o arquivo tem segredos e só o dono pode ler: %v, %v", i.Mode(), err)
	}

	// Repetir com tudo criado mantém os segredos: trocá-los derrubaria as sessões abertas.
	falso.recebidos = map[string]zitadel.M{}
	falso.jaExistem = []string{"/Create", "/AddOrganization", "/policies/login", "/policies/domain"}
	if err := configurar(t.Context(), token, env); err != nil {
		t.Fatal(err)
	}
	depois := lerEnv(env)
	for nome, valor := range antes {
		if depois[nome] != valor {
			t.Errorf("%s mudou ao repetir", nome)
		}
	}
	for caminho := range falso.recebidos {
		if strings.HasSuffix(caminho, "/AddPersonalAccessToken") || strings.HasSuffix(caminho, "/UpdateApplication") {
			t.Errorf("chamada desnecessária: %s", caminho)
		}
	}

	// Se o endereço do site mudar, o Zitadel precisa saber.
	t.Setenv("APP_URL", "http://novo")
	if err := configurar(t.Context(), token, env); err != nil {
		t.Fatal(err)
	}
	if falso.recebidos["/zitadel.application.v2.ApplicationService/UpdateApplication"] == nil {
		t.Error("o endereço de retorno não foi atualizado")
	}
}

func TestOrgClientesSoTemNumeros(t *testing.T) {
	if !regexp.MustCompile(`^[0-9]+$`).MatchString(orgClientes) {
		t.Error("a tela de login do Zitadel ignora organizações com letras no id")
	}
}

func TestDadosDeTesteSoEmLocalhost(t *testing.T) {
	// Sem banco: a recusa precisa vir antes de qualquer gravação.
	for _, issuer := range []string{"https://login.konki.com.br", "http://localhost.exemplo.com", "::"} {
		if err := dadosDeTeste(t.Context(), nil, &zitadel.Cliente{Issuer: issuer}); err == nil {
			t.Errorf("aceitou %s", issuer)
		}
	}
}
