package autenticacao

import (
	"crypto/rand"
	"crypto/rsa"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"math/big"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/coreos/go-oidc/v3/oidc/oidctest"

	"konkilojaslocais/backend/internal/contas"
)

func TestVerificar(t *testing.T) {
	chave, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	intrusa, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	b64 := base64.RawURLEncoding.EncodeToString
	mux := http.NewServeMux()
	mux.HandleFunc("GET /oauth/v2/keys", func(w http.ResponseWriter, _ *http.Request) {
		fmt.Fprintf(w, `{"keys":[{"kty":"RSA","alg":"RS256","use":"sig","kid":"k1","n":%q,"e":%q}]}`,
			b64(chave.N.Bytes()), b64(big.NewInt(int64(chave.E)).Bytes()))
	})
	s := httptest.NewServer(mux)
	defer s.Close()
	v := Novo(t.Context(), s.Client(), s.URL, "projeto")

	token := func(k *rsa.PrivateKey, muda map[string]any) string {
		dados := map[string]any{"iss": s.URL, "aud": []string{"projeto"}, "sub": "pessoa", "exp": time.Now().Add(time.Hour).Unix()}
		for nome, valor := range muda {
			dados[nome] = valor
		}
		texto, err := json.Marshal(dados)
		if err != nil {
			t.Fatal(err)
		}
		return oidctest.SignIDToken(k, "k1", "RS256", string(texto))
	}

	if id, err := v.Verificar(t.Context(), token(chave, nil)); err != nil || id != (contas.Identidade{Emissor: s.URL, Sujeito: "pessoa"}) {
		t.Errorf("token válido: %+v, %v", id, err)
	}
	semAssinatura := b64([]byte(`{"alg":"none"}`)) + "." +
		b64(fmt.Appendf(nil, `{"iss":%q,"aud":"projeto","sub":"pessoa","exp":9999999999}`, s.URL)) + "."
	recusados := map[string]string{
		"vencido":            token(chave, map[string]any{"exp": time.Now().Add(-time.Hour).Unix()}),
		"de outro emissor":   token(chave, map[string]any{"iss": "http://outro"}),
		"de outro projeto":   token(chave, map[string]any{"aud": []string{"outro"}}),
		"assinatura intrusa": token(intrusa, nil),
		"sem assinatura":     semAssinatura,
		"texto qualquer":     "abc",
		"vazio":              "",
	}
	for nome, tk := range recusados {
		t.Run(nome, func(t *testing.T) {
			if id, err := v.Verificar(t.Context(), tk); err == nil || id != (contas.Identidade{}) {
				t.Errorf("aceito como %+v", id)
			}
		})
	}
}
