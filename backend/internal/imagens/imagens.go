package imagens

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"regexp"
	"sync"
	"time"

	"konkilojaslocais/backend/internal/regras"
)

// Lados máximos, em pixels, de cada uso.
var (
	Logo = []int{400}
	Foto = []int{400, 900, 1600}
)

// Armazem guarda os arquivos. A chave é o caminho completo.
type Armazem interface {
	Guardar(ctx context.Context, chave string, conteudo []byte) error
	// Abrir devolve regras.ErrNaoEncontrado se não houver o arquivo.
	Abrir(ctx context.Context, chave string) (io.ReadCloser, error)
	Apagar(ctx context.Context, chave string) error
}

type Imagens struct{ armazem Armazem }

func Novas(a Armazem) *Imagens { return &Imagens{a} }

// ErrIndisponivel é a falha do armazém. O motivo fica no registro da API.
const ErrIndisponivel = regras.Recusa("Não deu para guardar a imagem. Tente de novo em instantes.")

func arquivo(chave string, lado int) string { return fmt.Sprintf("%s/%d.jpg", chave, lado) }

// Guardar prepara a imagem e grava todas as versões. O banco guarda só a chave devolvida.
// Cada envio tem uma chave nova, impossível de adivinhar, e o arquivo nunca muda.
func (i *Imagens) Guardar(ctx context.Context, loja string, r io.Reader, lados []int) (string, error) {
	versoes, err := preparar(r, lados)
	if err != nil {
		return "", err
	}
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	chave := "lojas/" + loja + "/" + hex.EncodeToString(b)
	for lado, conteudo := range versoes {
		if err := i.armazem.Guardar(ctx, arquivo(chave, lado), conteudo); err != nil {
			slog.Error("guardar imagem", "chave", chave, "error", err)
			i.Apagar(ctx, chave, lados)
			return "", ErrIndisponivel
		}
	}
	return chave, nil
}

// Apagar remove o que ninguém mais usa. Se falhar, sobra um arquivo sem dono, o que não atrapalha ninguém.
func (i *Imagens) Apagar(ctx context.Context, chave string, lados []int) {
	// Continua mesmo que a pessoa feche a página.
	ctx, cancelar := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
	defer cancelar()
	for _, lado := range lados {
		if err := i.armazem.Apagar(ctx, arquivo(chave, lado)); err != nil {
			slog.Error("apagar imagem", "chave", chave, "error", err)
		}
	}
}

// ApagarVarias tira todas as imagens de uma empresa, algumas de cada vez.
func (i *Imagens) ApagarVarias(ctx context.Context, logos, fotos []string) {
	var g sync.WaitGroup
	vagas := make(chan struct{}, 8)
	apagar := func(chaves []string, lados []int) {
		for _, chave := range chaves {
			vagas <- struct{}{}
			g.Go(func() {
				defer func() { <-vagas }()
				i.Apagar(ctx, chave, lados)
			})
		}
	}
	apagar(logos, Logo)
	apagar(fotos, Foto)
	g.Wait()
}

// Só o que nós gravamos: nada mais do armazém pode ser lido por aqui.
var caminhoValido = regexp.MustCompile(`^lojas/[0-9a-f-]{36}/[0-9a-f]{32}/(400|900|1600)\.jpg$`)

func (i *Imagens) Abrir(ctx context.Context, caminho string) (io.ReadCloser, error) {
	if !caminhoValido.MatchString(caminho) {
		return nil, regras.ErrNaoEncontrado
	}
	r, err := i.armazem.Abrir(ctx, caminho)
	if err != nil && !errors.Is(err, regras.ErrNaoEncontrado) {
		return nil, fmt.Errorf("abrir imagem: %w", err)
	}
	return r, err
}
