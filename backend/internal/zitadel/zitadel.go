// Package zitadel chama a API do Zitadel, que guarda senhas e envia os convites.
package zitadel

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/textproto"
	"strings"

	"konkilojaslocais/backend/internal/contas"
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
	return c.enviar(ctx, http.MethodPost, "/zitadel."+metodo, "", corpo, resposta)
}

// REST chama a API antiga, onde ficam as regras que a v2 ainda não tem.
func (c *Cliente) REST(ctx context.Context, metodo, caminho string, corpo, resposta any) error {
	return c.enviar(ctx, metodo, caminho, "", corpo, resposta)
}

// CriarRegra define, pela API antiga, uma regra própria da organização.
// Se a organização já tiver a sua, ela é mantida.
func (c *Cliente) CriarRegra(ctx context.Context, caminho, org string, corpo M) error {
	err := c.enviar(ctx, http.MethodPost, caminho, org, corpo, nil)
	var e *Erro
	if errors.As(err, &e) && e.Status == http.StatusConflict {
		return nil
	}
	return err
}

func (c *Cliente) enviar(ctx context.Context, metodo, caminho, org string, corpo, resposta any) error {
	var dados io.Reader
	if corpo != nil {
		texto, err := json.Marshal(corpo)
		if err != nil {
			return err
		}
		dados = bytes.NewReader(texto)
	}
	req, err := http.NewRequestWithContext(ctx, metodo, c.Issuer+caminho, dados)
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	if org != "" {
		req.Header.Set("x-zitadel-orgid", org)
	}
	lido, err := c.executar(req)
	if err != nil || resposta == nil {
		return err
	}
	return json.Unmarshal(lido, resposta)
}

// EnviarArquivo publica uma imagem, como o logotipo.
func (c *Cliente) EnviarArquivo(ctx context.Context, caminho, nome, tipo string, dados []byte) error {
	var corpo bytes.Buffer
	form := multipart.NewWriter(&corpo)
	parte, err := form.CreatePart(textproto.MIMEHeader{
		"Content-Disposition": {multipart.FileContentDisposition("file", nome)}, "Content-Type": {tipo},
	})
	if err != nil {
		return err
	}
	// Gravar em um bytes.Buffer não falha.
	_, _ = parte.Write(dados)
	_ = form.Close()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.Issuer+caminho, &corpo)
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", form.FormDataContentType())
	_, err = c.executar(req)
	return err
}

// Baixar lê uma imagem publicada no Zitadel.
func (c *Cliente) Baixar(ctx context.Context, endereco string) ([]byte, error) {
	if !strings.HasPrefix(endereco, c.Issuer+"/") {
		return nil, fmt.Errorf("zitadel: %s é de outro endereço", endereco) // o token não pode sair daqui
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endereco, nil)
	if err != nil {
		return nil, err
	}
	return c.executar(req)
}

func (c *Cliente) executar(req *http.Request) ([]byte, error) {
	req.Header.Set("Authorization", "Bearer "+c.Token)
	res, err := c.HTTP.Do(req)
	if err != nil {
		return nil, fmt.Errorf("zitadel: %w", err)
	}
	defer res.Body.Close()
	lido, err := io.ReadAll(io.LimitReader(res.Body, 1<<20))
	if err != nil {
		return nil, fmt.Errorf("zitadel: %w", err)
	}
	if res.StatusCode != http.StatusOK {
		e := &Erro{Status: res.StatusCode}
		if json.Unmarshal(lido, e) != nil {
			e.Mensagem = string(lido[:min(len(lido), 200)])
		}
		return nil, e
	}
	return lido, nil
}

type M = map[string]any

// Criar cadastra a pessoa e devolve a identidade dela aqui. Se já existir, não muda nada.
// O Zitadel aceita o nosso id como dele, o que permite repetir a chamada. Só este pacote conta com isso.
// Sem senha, a pessoa só entra depois de aceitar um convite.
func (c *Cliente) Criar(ctx context.Context, id, nome, email, senha string) (contas.Identidade, error) {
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
	if err != nil && !JaExiste(err) {
		return contas.Identidade{}, err
	}
	return contas.Identidade{Emissor: c.Issuer, Sujeito: id}, nil
}

// Convidar envia o e-mail com o link para a pessoa criar a própria senha.
// Pode ser repetida: cada chamada gera um link novo.
func (c *Cliente) Convidar(ctx context.Context, id, nome, email string) (contas.Identidade, error) {
	identidade, err := c.Criar(ctx, id, nome, email, "")
	if err != nil {
		return identidade, err
	}
	return identidade, c.Chamar(ctx, "user.v2.UserService/CreateInviteCode", M{
		"userId": id,
		"sendCode": M{
			"applicationName": "Konki",
			"urlTemplate":     c.LoginURL + "/verify?code={{.Code}}&userId={{.UserID}}&organization={{.OrgID}}&invite=true",
		},
	}, nil)
}
