// Package autenticacao confere os tokens de acesso emitidos pelo Zitadel.
package autenticacao

import (
	"context"
	"net/http"

	"github.com/coreos/go-oidc/v3/oidc"
)

type Verificador struct{ tokens *oidc.IDTokenVerifier }

// Novo não acessa a rede: as chaves são buscadas no primeiro token.
func Novo(ctx context.Context, cliente *http.Client, issuer, projectID string) *Verificador {
	chaves := oidc.NewRemoteKeySet(oidc.ClientContext(ctx, cliente), issuer+"/oauth/v2/keys")
	return &Verificador{oidc.NewVerifier(issuer, chaves, &oidc.Config{ClientID: projectID})}
}

// Verificar confere assinatura, emissor, destinatário e validade, e devolve o id da pessoa.
func (v *Verificador) Verificar(ctx context.Context, token string) (string, error) {
	t, err := v.tokens.Verify(ctx, token)
	if err != nil {
		return "", err
	}
	return t.Subject, nil
}
