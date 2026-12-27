package main

import (
	"bufio"
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"net/http"
	"os"
	"slices"
	"strings"

	"konkilojaslocais/backend/internal/zitadel"
)

const (
	projeto    = "konki-lojas"
	aplicacao  = "konki-web"
	contaDaAPI = "konki-api"
	// Só números: a tela de login ignora a organização se o id tiver letras.
	orgClientes = "100000000000000001"
	semValidade = "2099-01-01T00:00:00Z"
)

// configurar cria no Zitadel o projeto, o site e a conta usada pela API.
// Pode ser repetido: o que já existe é mantido, e só os endereços do site e a marca são atualizados.
func configurar(ctx context.Context, arquivoToken, arquivoEnv string) error {
	token, err := os.ReadFile(arquivoToken)
	if err != nil {
		return err
	}
	issuer := ambiente("ZITADEL_ISSUER_URL", "http://localhost:"+ambiente("ZITADEL_PORT", "8081"))
	login := ambiente("ZITADEL_LOGIN_URL", "http://localhost:"+ambiente("ZITADEL_LOGIN_PORT", "3001")+"/ui/v2/login")
	site := ambiente("APP_URL", "http://localhost:3000")
	z := &zitadel.Cliente{Issuer: issuer, Token: strings.TrimSpace(string(token)), HTTP: http.DefaultClient}

	var orgs struct {
		Result []struct{ ID string }
	}
	if err := z.Chamar(ctx, "org.v2.OrganizationService/ListOrganizations",
		zitadel.M{"queries": []zitadel.M{{"defaultQuery": zitadel.M{}}}}, &orgs); err != nil {
		return err
	}
	if len(orgs.Result) != 1 {
		return errors.New("organização padrão não encontrada")
	}
	org := orgs.Result[0].ID

	criar := func(metodo string, corpo zitadel.M) error {
		if err := z.Chamar(ctx, metodo, corpo, nil); err != nil && !zitadel.JaExiste(err) {
			return err
		}
		return nil
	}
	if err := criar("project.v2.ProjectService/CreateProject",
		zitadel.M{"organizationId": org, "projectId": projeto, "name": "Konki"}); err != nil {
		return err
	}
	if err := criar("org.v2.OrganizationService/AddOrganization",
		zitadel.M{"organizationId": orgClientes, "name": "Clientes"}); err != nil {
		return err
	}
	// Clientes se cadastram sozinhos. Os lojistas ficam na organização padrão, só por convite.
	if err := z.CriarRegra(ctx, "/management/v1/policies/login", orgClientes, zitadel.M{
		"allowUsernamePassword": true, "allowRegister": true, "ignoreUnknownUsernames": true,
		"passwordlessType": "PASSWORDLESS_TYPE_ALLOWED", "defaultRedirectUri": site + "/conta",
		"passwordCheckLifetime": "864000s", "externalLoginCheckLifetime": "864000s", "mfaInitSkipLifetime": "2592000s",
		"secondFactorCheckLifetime": "64800s", "multiFactorCheckLifetime": "43200s",
	}); err != nil {
		return err
	}
	// Nomes de usuário valem por organização: o mesmo e-mail pode ser de um cliente e de um lojista.
	if err := z.CriarRegra(ctx, "/admin/v1/orgs/"+orgClientes+"/policies/domain", "",
		zitadel.M{"userLoginMustBeDomain": true}); err != nil {
		return err
	}
	if err := aplicarMarca(ctx, z, org, orgClientes); err != nil {
		return err
	}
	retorno := site + "/auth/retorno"
	oidc := zitadel.M{
		"authMethodType":         "OIDC_AUTH_METHOD_TYPE_NONE", // PKCE, sem segredo para guardar
		"accessTokenType":        "OIDC_TOKEN_TYPE_JWT",
		"responseTypes":          []string{"OIDC_RESPONSE_TYPE_CODE"},
		"grantTypes":             []string{"OIDC_GRANT_TYPE_AUTHORIZATION_CODE", "OIDC_GRANT_TYPE_REFRESH_TOKEN"},
		"applicationType":        "OIDC_APP_TYPE_WEB",
		"redirectUris":           []string{retorno},
		"postLogoutRedirectUris": []string{site + "/entrar"},
		// O Zitadel só aceita endereço sem HTTPS neste modo.
		"developmentMode": strings.HasPrefix(site, "http://"),
	}
	app := zitadel.M{"projectId": projeto, "applicationId": aplicacao, "name": "Site", "oidcConfiguration": oidc}
	if err := criar("application.v2.ApplicationService/CreateApplication", app); err != nil {
		return err
	}
	var atual struct {
		Application struct {
			OidcConfiguration struct {
				ClientID     string
				RedirectUris []string
			}
		}
	}
	if err := z.Chamar(ctx, "application.v2.ApplicationService/GetApplication",
		zitadel.M{"applicationId": aplicacao}, &atual); err != nil {
		return err
	}
	if !slices.Equal(atual.Application.OidcConfiguration.RedirectUris, []string{retorno}) {
		// Vai a configuração inteira, porque o Zitadel apaga as listas que faltarem.
		// Sem o nome, porque repeti-lo faz a atualização ser recusada.
		delete(app, "name")
		if err := z.Chamar(ctx, "application.v2.ApplicationService/UpdateApplication", app, nil); err != nil {
			return err
		}
	}

	// A API só pode mexer em usuários.
	if err := criar("user.v2.UserService/CreateUser", zitadel.M{
		"organizationId": org, "userId": contaDaAPI, "username": contaDaAPI, "machine": zitadel.M{"name": "API da Konki"},
	}); err != nil {
		return err
	}
	// Dos lojistas, para convidar. Dos clientes, para excluir a conta de quem pede.
	for _, o := range []string{org, orgClientes} {
		if err := criar("internal_permission.v2.InternalPermissionService/CreateAdministrator", zitadel.M{
			"userId": contaDaAPI, "resource": zitadel.M{"organizationId": o}, "roles": []string{"ORG_USER_MANAGER"},
		}); err != nil {
			return err
		}
	}

	antes := lerEnv(arquivoEnv)
	tokenAPI := antes["ZITADEL_API_TOKEN"]
	teste := &zitadel.Cliente{Issuer: issuer, Token: tokenAPI, HTTP: http.DefaultClient}
	if tokenAPI == "" || teste.Chamar(ctx, "user.v2.UserService/GetUserByID", zitadel.M{"userId": contaDaAPI}, nil) != nil {
		var pat struct{ Token string }
		if err := z.Chamar(ctx, "user.v2.UserService/AddPersonalAccessToken",
			zitadel.M{"userId": contaDaAPI, "expirationDate": semValidade}, &pat); err != nil {
			return err
		}
		tokenAPI = pat.Token
	}
	senha := antes["NUXT_SESSAO_SENHA"]
	if senha == "" {
		senha = rand.Text() + rand.Text()
	}
	registros := antes["REGISTROS_CHAVE"]
	if registros == "" {
		registros = rand.Text()
	}

	linhas := []string{
		"# Gerado por `task identidade:configurar`. Contém segredos: não versionar.",
		"ZITADEL_ISSUER=" + issuer,
		"ZITADEL_LOGIN_URL=" + login,
		"ZITADEL_ORG_ID=" + org,
		"ZITADEL_ORG_CLIENTES=" + orgClientes,
		"ZITADEL_PROJECT_ID=" + projeto,
		"ZITADEL_API_TOKEN=" + tokenAPI,
		"NUXT_OIDC_ISSUER=" + issuer,
		"NUXT_OIDC_CLIENT_ID=" + atual.Application.OidcConfiguration.ClientID,
		"NUXT_OIDC_PROJECT_ID=" + projeto,
		"NUXT_OIDC_ORG_LOJISTAS=" + org,
		"NUXT_OIDC_ORG_CLIENTES=" + orgClientes,
		"NUXT_SITE_URL=" + site,
		"NUXT_SESSAO_SENHA=" + senha,
		// A mesma, para o site e para a API.
		"REGISTROS_CHAVE=" + registros,
		"NUXT_REGISTROS_CHAVE=" + registros,
	}
	if err := os.WriteFile(arquivoEnv, []byte(strings.Join(linhas, "\n")+"\n"), 0o600); err != nil {
		return err
	}
	fmt.Println("zitadel configurado em", arquivoEnv)
	return nil
}

func ambiente(nome, padrao string) string {
	if v := os.Getenv(nome); v != "" {
		return v
	}
	return padrao
}

func lerEnv(caminho string) map[string]string {
	valores := map[string]string{}
	f, err := os.Open(caminho)
	if err != nil {
		return valores
	}
	defer f.Close()
	for s := bufio.NewScanner(f); s.Scan(); {
		if nome, valor, ok := strings.Cut(s.Text(), "="); ok {
			valores[nome] = valor
		}
	}
	return valores
}
