package imagens

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net"
	"net/url"
	"time"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"

	"konkilojaslocais/backend/internal/regras"
)

// S3 fala com qualquer serviço compatível. Hoje, o RustFS.
type S3 struct {
	cliente *minio.Client
	balde   string
}

// NovoS3 não se conecta: com o armazém fora do ar, o resto do sistema funciona.
func NovoS3(endereco, chave, segredo, balde string) (*S3, error) {
	u, err := url.Parse(endereco)
	if err != nil || u.Host == "" || (u.Scheme != "http" && u.Scheme != "https") {
		return nil, fmt.Errorf("endereço do armazém de imagens inválido: %q", endereco)
	}
	rede, err := minio.DefaultTransport(u.Scheme == "https")
	if err != nil {
		return nil, err
	}
	// O armazém fica na mesma rede: se não atende logo, está fora do ar, e insistir só prende a página.
	rede.DialContext = (&net.Dialer{Timeout: 2 * time.Second}).DialContext
	rede.ResponseHeaderTimeout = 10 * time.Second
	c, err := minio.New(u.Host, &minio.Options{
		Creds: credentials.NewStaticV4(chave, segredo, ""), Secure: u.Scheme == "https",
		Region: "us-east-1", BucketLookup: minio.BucketLookupPath, MaxRetries: 2, Transport: rede,
	})
	return &S3{c, balde}, err
}

// Guardar precisa do balde, criado por Preparar: a chave da API não pode criar.
func (s *S3) Guardar(ctx context.Context, chave string, conteudo []byte) error {
	_, err := s.cliente.PutObject(ctx, s.balde, chave, bytes.NewReader(conteudo), int64(len(conteudo)),
		minio.PutObjectOptions{ContentType: "image/jpeg"})
	return err
}

func (s *S3) Abrir(ctx context.Context, chave string) (io.ReadCloser, error) {
	o, err := s.cliente.GetObject(ctx, s.balde, chave, minio.GetObjectOptions{})
	if err != nil {
		return nil, err
	}
	// O pedido só sai na primeira leitura.
	if _, err := o.Stat(); err != nil {
		_ = o.Close()
		if c := minio.ToErrorResponse(err).Code; c == minio.NoSuchKey || c == minio.NoSuchBucket {
			return nil, regras.ErrNaoEncontrado
		}
		return nil, err
	}
	return o, nil
}

func (s *S3) Apagar(ctx context.Context, chave string) error {
	return s.cliente.RemoveObject(ctx, s.balde, chave, minio.RemoveObjectOptions{})
}

// Listar chama fn com a chave de cada imagem guardada.
func (s *S3) Listar(ctx context.Context, fn func(chave string) error) error {
	ctx, cancelar := context.WithCancel(ctx) // sem isso, parar no meio deixaria a listagem presa
	defer cancelar()
	for o := range s.cliente.ListObjects(ctx, s.balde, minio.ListObjectsOptions{Recursive: true}) {
		if o.Err != nil {
			return o.Err
		}
		if err := fn(o.Key); err != nil {
			return err
		}
	}
	return ctx.Err()
}
