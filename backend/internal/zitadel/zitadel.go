// Package zitadel chama a API do Zitadel, que guarda senhas e envia os convites.
package zitadel

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
)

type Cliente struct {
	Issuer   string
	Token    string
	OrgID    string
	LoginURL string
	HTTP     *http.Client
}

type Erro struct {
	Status   int
	Codigo   string `json:"code"`
	Mensagem string `json:"message"`
}

func (e *Erro) Error() string {
	return fmt.Sprintf("zitadel: %d %s %s", e.Status, e.Codigo, e.Mensagem)
}

// JaExiste diz se a criação falhou só porque o registro já estava lá.
func JaExiste(err error) bool {
	var e *Erro
	// O código varia conforme o tipo de registro, mas esta chave aparece em todos.
	return errors.As(err, &e) && strings.Contains(e.Mensagem, "AlreadyExist")
}

// Chamar executa um método da API v2, como "user.v2.UserService/CreateUser".
func (c *Cliente) Chamar(ctx context.Context, metodo string, corpo, resposta any) error {
	return c.enviar(ctx, "/zitadel."+metodo, "", corpo, resposta)
}

// CriarRegra define uma regra própria da organização, que só existe na API antiga.
// Se a organização já tiver a sua, ela é mantida.
func (c *Cliente) CriarRegra(ctx context.Context, caminho, org string, corpo M) error {
	err := c.enviar(ctx, caminho, org, corpo, nil)
	var e *Erro
	if errors.As(err, &e) && e.Status == http.StatusConflict {
		return nil
	}
	return err
}

func (c *Cliente) enviar(ctx context.Context, caminho, org string, corpo, resposta any) error {
	dados, err := json.Marshal(corpo)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.Issuer+caminho, bytes.NewReader(dados))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+c.Token)
	if org != "" {
		req.Header.Set("x-zitadel-orgid", org)
	}
	res, err := c.HTTP.Do(req)
	if err != nil {
		return fmt.Errorf("zitadel: %w", err)
	}
	defer res.Body.Close()
	lido, err := io.ReadAll(io.LimitReader(res.Body, 1<<20))
	if err != nil {
		return fmt.Errorf("zitadel: %w", err)
	}
	if res.StatusCode != http.StatusOK {
		e := &Erro{Status: res.StatusCode}
		if json.Unmarshal(lido, e) != nil {
			e.Mensagem = string(lido[:min(len(lido), 200)])
		}
		return e
	}
	if resposta == nil {
		return nil
	}
	return json.Unmarshal(lido, resposta)
}

type M = map[string]any

// Criar cadastra a pessoa com o id do nosso banco. Se ela já existir, não faz nada.
// Sem senha, a pessoa só entra depois de aceitar um convite.
func (c *Cliente) Criar(ctx context.Context, id, nome, email, senha string) error {
	primeiro, resto, _ := strings.Cut(strings.TrimSpace(nome), " ")
	if resto == "" {
		resto = primeiro // o Zitadel exige sobrenome
	}
	humano := M{
		"profile": M{"givenName": primeiro, "familyName": resto, "displayName": nome, "preferredLanguage": "pt"},
		// Com returnCode o Zitadel não envia um segundo e-mail: aceitar o convite já confirma o endereço.
		"email": M{"email": email, "returnCode": M{}},
	}
	if senha != "" {
		humano["email"] = M{"email": email, "isVerified": true}
		humano["password"] = M{"password": senha, "changeRequired": false}
	}
	err := c.Chamar(ctx, "user.v2.UserService/CreateUser",
		M{"organizationId": c.OrgID, "userId": id, "username": email, "human": humano}, nil)
	if JaExiste(err) {
		return nil
	}
	return err
}

// Convidar envia o e-mail com o link para a pessoa criar a própria senha.
// Pode ser repetida: cada chamada gera um link novo.
func (c *Cliente) Convidar(ctx context.Context, id, nome, email string) error {
	if err := c.Criar(ctx, id, nome, email, ""); err != nil {
		return err
	}
	return c.Chamar(ctx, "user.v2.UserService/CreateInviteCode", M{
		"userId": id,
		"sendCode": M{
			"applicationName": "Konki",
			"urlTemplate":     c.LoginURL + "/verify?code={{.Code}}&userId={{.UserID}}&organization={{.OrgID}}&invite=true",
		},
	}, nil)
}
