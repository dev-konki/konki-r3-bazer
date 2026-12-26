// Package autenticacao confere os tokens de acesso emitidos pelo provedor de login.
package autenticacao

import (
	"context"
	"net/http"

	"github.com/coreos/go-oidc/v3/oidc"

	"konkilojaslocais/backend/internal/contas"
)

type Verificador struct{ tokens *oidc.IDTokenVerifier }

// Novo não acessa a rede: as chaves são buscadas no primeiro token.
func Novo(ctx context.Context, cliente *http.Client, issuer, projectID string) *Verificador {
	chaves := oidc.NewRemoteKeySet(oidc.ClientContext(ctx, cliente), issuer+"/oauth/v2/keys")
	return &Verificador{oidc.NewVerifier(issuer, chaves, &oidc.Config{ClientID: projectID})}
}

// Verificar confere assinatura, emissor, destinatário e validade, e devolve de quem é o token.
func (v *Verificador) Verificar(ctx context.Context, token string) (contas.Identidade, error) {
	t, err := v.tokens.Verify(ctx, token)
	if err != nil {
		return contas.Identidade{}, err
	}
	return contas.Identidade{Emissor: t.Issuer, Sujeito: t.Subject}, nil
}
