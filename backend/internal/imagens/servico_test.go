package imagens

import (
	"context"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"testing"

	"github.com/minio/minio-go/v7"

	"konkilojaslocais/backend/internal/regras"
)

// armazemDeTeste prepara um balde e uma chave só do teste, e apaga os dois no fim.
func armazemDeTeste(t *testing.T) (endereco string, admin, api Credencial, balde string) {
	t.Helper()
	endereco = os.Getenv("S3_URL")
	if endereco == "" {
		t.Skip("S3_URL não definida")
	}
	admin = Credencial{os.Getenv("RUSTFS_ADMIN_KEY"), os.Getenv("RUSTFS_ADMIN_SECRET")}
	balde = "teste-" + strings.ToLower(t.Name())
	api = Credencial{balde, "segredo-de-teste-1"}
	t.Cleanup(func() {
		ctx := context.Background()
		if err := administrar(ctx, endereco, admin, http.MethodDelete, "remove-user", url.Values{"accessKey": {api.Chave}}, nil); err != nil {
			t.Error(err)
		}
		if err := administrar(ctx, endereco, admin, http.MethodDelete, "remove-canned-policy", url.Values{"name": {api.Chave}}, nil); err != nil {
			t.Error(err)
		}
		a, _ := NovoS3(endereco, admin.Chave, admin.Segredo, balde)
		if err := a.cliente.RemoveBucket(ctx, balde); err != nil {
			t.Error(err)
		}
	})
	if err := Preparar(t.Context(), endereco, admin, api, balde); err != nil {
		t.Fatal(err)
	}
	return endereco, admin, api, balde
}

func TestS3(t *testing.T) {
	if _, err := NovoS3("rustfs:9000", "a", "b", "c"); err == nil {
		t.Error("aceitou um endereço sem http")
	}
	endereco, _, api, balde := armazemDeTeste(t)
	s, err := NovoS3(endereco, api.Chave, api.Segredo, balde)
	if err != nil {
		t.Fatal(err)
	}
	ctx := t.Context()
	const chave = "lojas/x/1.jpg"
	if _, err := s.Abrir(ctx, chave); err != regras.ErrNaoEncontrado {
		t.Errorf("antes de existir = %v", err)
	}
	if err := s.Guardar(ctx, chave, []byte("conteúdo")); err != nil {
		t.Fatal(err)
	}
	r, err := s.Abrir(ctx, chave)
	if err != nil {
		t.Fatal(err)
	}
	if b, err := io.ReadAll(r); err != nil || string(b) != "conteúdo" {
		t.Errorf("lido %q, %v", b, err)
	}
	_ = r.Close()
	var chaves []string
	if err := s.Listar(ctx, func(c string) error { chaves = append(chaves, c); return nil }); err != nil || len(chaves) != 1 || chaves[0] != chave {
		t.Errorf("listou %v, %v", chaves, err)
	}
	if err := s.Listar(ctx, func(string) error { return io.EOF }); err != io.EOF {
		t.Errorf("a falha de quem recebe virou %v", err)
	}
	if err := s.Apagar(ctx, chave); err != nil {
		t.Error(err)
	}
	if _, err := s.Abrir(ctx, chave); err != regras.ErrNaoEncontrado {
		t.Errorf("depois de apagar = %v", err)
	}
}

func TestChaveDaAPISoAlcancaAsImagens(t *testing.T) {
	endereco, admin, api, balde := armazemDeTeste(t)
	ctx := t.Context()
	// Um balde vizinho, com um arquivo que a API não pode ver nem apagar.
	const vizinho, arquivo = "teste-vizinho", "a"
	dono, err := NovoS3(endereco, admin.Chave, admin.Segredo, vizinho)
	if err != nil {
		t.Fatal(err)
	}
	if err := dono.cliente.MakeBucket(ctx, vizinho, minio.MakeBucketOptions{}); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = dono.Apagar(context.Background(), arquivo)
		if err := dono.cliente.RemoveBucket(context.Background(), vizinho); err != nil {
			t.Error(err)
		}
	})
	if err := dono.Guardar(ctx, arquivo, []byte("x")); err != nil {
		t.Fatal(err)
	}

	fora, err := NovoS3(endereco, api.Chave, api.Segredo, vizinho)
	if err != nil {
		t.Fatal(err)
	}
	outraChave := map[string]string{"secretKey": "segredo-de-teste-9", "status": "enabled"}
	for nome, fn := range map[string]func() error{
		"ler de outro balde":     func() error { _, err := fora.Abrir(ctx, arquivo); return err },
		"gravar em outro balde":  func() error { return fora.Guardar(ctx, "b", []byte("x")) },
		"apagar de outro balde":  func() error { return fora.Apagar(ctx, arquivo) },
		"criar balde":            func() error { return fora.cliente.MakeBucket(ctx, "teste-novo", minio.MakeBucketOptions{}) },
		"apagar o próprio balde": func() error { return fora.cliente.RemoveBucket(ctx, balde) },
		"abrir o balde ao público": func() error {
			return fora.cliente.SetBucketPolicy(ctx, balde, `{"Version":"2012-10-17","Statement":[]}`)
		},
		"listar usuários": func() error { return administrar(ctx, endereco, api, http.MethodGet, "list-users", nil, nil) },
		"criar usuário": func() error {
			return administrar(ctx, endereco, api, http.MethodPut, "add-user", url.Values{"accessKey": {"teste-invasor"}}, outraChave)
		},
		"mudar a própria permissão": func() error {
			return administrar(ctx, endereco, api, http.MethodPut, "set-user-or-group-policy", url.Values{"policyName": {"consoleAdmin"}, "userOrGroup": {api.Chave}, "isGroup": {"false"}}, nil)
		},
	} {
		err := fn()
		if err == nil {
			t.Errorf("a chave da API conseguiu %s", nome)
		} else if minio.ToErrorResponse(err).Code != minio.AccessDenied && !strings.Contains(err.Error(), "403") {
			t.Errorf("%s falhou por outro motivo: %v", nome, err)
		}
	}
	r, err := dono.Abrir(ctx, arquivo)
	if err != nil {
		t.Fatalf("o arquivo vizinho sumiu: %v", err)
	}
	_ = r.Close()
}

func TestPrepararDeNovoTrocaOSegredo(t *testing.T) {
	endereco, admin, api, balde := armazemDeTeste(t)
	nova := Credencial{api.Chave, "segredo-de-teste-2"}
	if err := Preparar(t.Context(), endereco, admin, nova, balde); err != nil {
		t.Fatal(err)
	}
	if err := conferir(t.Context(), endereco, api, balde); err == nil {
		t.Error("o segredo antigo continua valendo")
	}
}

func TestPrepararRecusaAChaveDaAdministracao(t *testing.T) {
	admin := Credencial{"admin", "segredo"}
	for _, api := range []Credencial{admin, {"admin", "outro"}, {"api", "segredo"}} {
		// O endereço não existe: a recusa vem antes de qualquer pedido.
		if err := Preparar(t.Context(), "http://127.0.0.1:1", admin, api, "x"); err == nil || !strings.Contains(err.Error(), "administração") {
			t.Errorf("%v = %v", api, err)
		}
	}
}
