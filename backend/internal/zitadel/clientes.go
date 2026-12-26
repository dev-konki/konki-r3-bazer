package zitadel

import (
	"context"
	"errors"
	"net/http"

	"konkilojaslocais/backend/internal/clientes"
)

// Perfil usa o token da própria pessoa, e não o da API. O token precisa ter sido pedido com perfil, e-mail e organização.
func (c *Cliente) Perfil(ctx context.Context, token string) (clientes.Perfil, error) {
	var r struct {
		Name          string
		Email         string
		EmailVerified bool   `json:"email_verified"`
		Organizacao   string `json:"urn:zitadel:iam:user:resourceowner:id"`
	}
	dela := &Cliente{Issuer: c.Issuer, Token: token, HTTP: c.HTTP}
	err := dela.REST(ctx, http.MethodGet, "/oidc/v1/userinfo", nil, &r)
	return clientes.Perfil{Nome: r.Name, Email: r.Email, Confirmado: r.EmailVerified, Organizacao: r.Organizacao}, err
}

// Excluir apaga a conta da pessoa, com a senha e as sessões.
func (c *Cliente) Excluir(ctx context.Context, sujeito string) error {
	err := c.Chamar(ctx, "user.v2.UserService/DeleteUser", M{"userId": sujeito}, nil)
	var e *Erro
	if errors.As(err, &e) && e.Status == http.StatusNotFound {
		return nil
	}
	return err
}
