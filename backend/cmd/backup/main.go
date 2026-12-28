// Comando backup copia, testa e restaura os bancos e as imagens.
package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"

	"konkilojaslocais/backend/internal/backup"
	"konkilojaslocais/backend/internal/config"
	"konkilojaslocais/backend/internal/imagens"
)

func main() {
	ctx, parar := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer parar()
	if err := run(ctx, os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "backup:", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, args []string) error {
	cfg, err := config.LoadBackup()
	if err != nil {
		return err
	}
	a, err := config.LoadArmazem()
	if err != nil {
		return err
	}
	armazem, err := imagens.NovoS3(a.URL, a.Chave, a.Segredo, a.Balde)
	if err != nil {
		return err
	}
	pg, err := backup.NovoPostgres(cfg.DatabaseURL, "docker", "compose", "exec", "-T", "db")
	if err != nil {
		return err
	}
	b := &backup.Backup{Pasta: cfg.Pasta, Bancos: cfg.Bancos, Postgres: pg, Armazem: armazem}
	switch {
	case len(args) == 1 && args[0] == "criar":
		pasta, r, err := b.Criar(ctx)
		if pasta != "" {
			fmt.Printf("cópia pronta em %s: %d bancos e %d imagens\n", pasta, len(r.Bancos), r.Imagens)
		}
		return err
	case len(args) <= 2 && len(args) > 0 && args[0] == "testar":
		pasta, err := b.Ultima()
		if len(args) == 2 {
			pasta, err = filepath.Join(cfg.Pasta, args[1]), nil
		}
		if err != nil {
			return err
		}
		r, err := b.Testar(ctx, pasta)
		if err != nil {
			return err
		}
		fmt.Printf("a cópia %s pode ser restaurada: %d bancos e %d imagens\n", filepath.Base(pasta), len(r.Bancos), r.Imagens)
		return nil
	case len(args) == 2 && args[0] == "restaurar":
		antigos, err := b.Restaurar(ctx, filepath.Join(cfg.Pasta, args[1]))
		if err != nil {
			return err
		}
		fmt.Println("restaurado. Os bancos de antes continuam guardados, com outro nome:")
		for _, x := range antigos {
			fmt.Println("  " + x)
		}
		return nil
	}
	return errors.New("use: criar, testar [cópia] ou restaurar <cópia>")
}
