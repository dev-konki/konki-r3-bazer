// Comando imagens prepara o RustFS: cria o balde e a chave de serviço da API.
package main

import (
	"context"
	"fmt"
	"os"

	"konkilojaslocais/backend/internal/config"
	"konkilojaslocais/backend/internal/imagens"
)

func main() {
	if err := run(context.Background()); err != nil {
		fmt.Fprintln(os.Stderr, "imagens:", err)
		os.Exit(1)
	}
}

func run(ctx context.Context) error {
	a, err := config.LoadArmazem()
	if err != nil {
		return err
	}
	chave, segredo, err := config.LoadAdminArmazem()
	if err != nil {
		return err
	}
	if err := imagens.Preparar(ctx, a.URL, imagens.Credencial{Chave: chave, Segredo: segredo}, imagens.Credencial{Chave: a.Chave, Segredo: a.Segredo}, a.Balde); err != nil {
		return err
	}
	fmt.Printf("chave %s pronta, só para as imagens em %q\n", a.Chave, a.Balde)
	return nil
}
