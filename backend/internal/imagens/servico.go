package imagens

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/signer"
)

// Credencial é uma chave de acesso ao armazém e o segredo dela.
type Credencial struct{ Chave, Segredo string }

// Preparar cria o balde e a credencial de serviço da API, que só alcança esse balde.
// Pode rodar de novo: troca o segredo e refaz a permissão. É a única parte exclusiva do RustFS.
func Preparar(ctx context.Context, endereco string, admin, api Credencial, balde string) error {
	if api.Chave == admin.Chave || api.Segredo == admin.Segredo {
		return errors.New("a chave e o segredo da API não podem ser os da administração")
	}
	a, err := NovoS3(endereco, admin.Chave, admin.Segredo, balde)
	if err != nil {
		return err
	}
	existe, err := a.cliente.BucketExists(ctx, balde)
	if err != nil {
		return fmt.Errorf("procurar o balde: %w", err)
	}
	if !existe {
		if err := a.cliente.MakeBucket(ctx, balde, minio.MakeBucketOptions{}); err != nil {
			return fmt.Errorf("criar o balde: %w", err)
		}
	}
	type obj = map[string]any
	// Sem poder listar, uma imagem que não existe pareceria falta de permissão.
	politica := obj{"Version": "2012-10-17", "Statement": []obj{
		{"Effect": "Allow", "Action": []string{"s3:GetObject", "s3:PutObject", "s3:DeleteObject"}, "Resource": []string{"arn:aws:s3:::" + balde + "/*"}},
		{"Effect": "Allow", "Action": []string{"s3:ListBucket"}, "Resource": []string{"arn:aws:s3:::" + balde}},
	}}
	for _, p := range []struct {
		acao  string
		query url.Values
		corpo any
	}{
		{"add-canned-policy", url.Values{"name": {api.Chave}}, politica},
		{"add-user", url.Values{"accessKey": {api.Chave}}, obj{"secretKey": api.Segredo, "status": "enabled"}},
		{"set-user-or-group-policy", url.Values{"policyName": {api.Chave}, "userOrGroup": {api.Chave}, "isGroup": {"false"}}, nil},
	} {
		if err := administrar(ctx, endereco, admin, http.MethodPut, p.acao, p.query, p.corpo); err != nil {
			return err
		}
	}
	return conferir(ctx, endereco, api, balde)
}

// conferir usa a credencial como a API vai usar.
func conferir(ctx context.Context, endereco string, api Credencial, balde string) error {
	s, err := NovoS3(endereco, api.Chave, api.Segredo, balde)
	if err != nil {
		return err
	}
	const chave = "conferencia/teste"
	if err := s.Guardar(ctx, chave, []byte("ok")); err != nil {
		return fmt.Errorf("a chave da API não guarda imagens: %w", err)
	}
	r, err := s.Abrir(ctx, chave)
	if err != nil {
		return fmt.Errorf("a chave da API não lê imagens: %w", err)
	}
	_ = r.Close()
	if err := s.Apagar(ctx, chave); err != nil {
		return fmt.Errorf("a chave da API não apaga imagens: %w", err)
	}
	return nil
}

// administrar chama a API de administração do RustFS, assinada como um pedido S3.
func administrar(ctx context.Context, endereco string, c Credencial, metodo, acao string, query url.Values, corpo any) error {
	var b []byte
	if corpo != nil {
		var err error
		if b, err = json.Marshal(corpo); err != nil {
			return err
		}
	}
	ctx, cancelar := context.WithTimeout(ctx, 10*time.Second)
	defer cancelar()
	r, err := http.NewRequestWithContext(ctx, metodo, strings.TrimRight(endereco, "/")+"/rustfs/admin/v3/"+acao+"?"+query.Encode(), bytes.NewReader(b))
	if err != nil {
		return err
	}
	r.Header.Set("Content-Type", "application/json")
	soma := sha256.Sum256(b)
	r.Header.Set("X-Amz-Content-Sha256", hex.EncodeToString(soma[:]))
	res, err := http.DefaultClient.Do(signer.SignV4(*r, c.Chave, c.Segredo, "", "us-east-1"))
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode/100 != 2 {
		texto, _ := io.ReadAll(io.LimitReader(res.Body, 500))
		return fmt.Errorf("RustFS recusou %s: %d %s", acao, res.StatusCode, texto)
	}
	return nil
}
