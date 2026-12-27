// Comando identidade prepara o Zitadel e as contas.
//
//	identidade configurar <arquivo-do-token-admin> <arquivo-env>
//	identidade convidar-admin <nome> <e-mail>
//	identidade dados-de-teste
//	identidade limpar-excluidos
package main

import (
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"

	"konkilojaslocais/backend/internal/config"
	"konkilojaslocais/backend/internal/contas"
	"konkilojaslocais/backend/internal/database"
	"konkilojaslocais/backend/internal/zitadel"
)

func main() {
	if err := run(context.Background(), os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "identidade:", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, args []string) error {
	switch {
	case len(args) == 3 && args[0] == "configurar":
		return configurar(ctx, args[1], args[2])
	case len(args) == 3 && args[0] == "convidar-admin":
		return comBanco(ctx, func(db *pgxpool.Pool, z *zitadel.Cliente) error {
			return convidarAdmin(ctx, db, z, args[1], args[2])
		})
	case len(args) == 1 && args[0] == "dados-de-teste":
		return comBanco(ctx, func(db *pgxpool.Pool, z *zitadel.Cliente) error {
			return dadosDeTeste(ctx, db, z)
		})
	case len(args) == 1 && args[0] == "limpar-excluidos":
		return limparExcluidos(ctx)
	}
	return fmt.Errorf("uso: identidade configurar <token> <env> | convidar-admin <nome> <e-mail> | dados-de-teste | limpar-excluidos")
}

// limparExcluidos usa o banco do Zitadel. A senha dele fica só com quem roda o comando: a API não a recebe.
func limparExcluidos(ctx context.Context) error {
	endereco, err := config.LoadBancoZitadel()
	if err != nil {
		return err
	}
	db, err := database.Connect(ctx, endereco)
	if err != nil {
		return err
	}
	defer db.Close()
	n, err := zitadel.LimparExcluidos(ctx, db)
	if err != nil {
		return err
	}
	fmt.Println("Eventos de contas excluídas que foram limpos:", n)
	return nil
}

func comBanco(ctx context.Context, fn func(*pgxpool.Pool, *zitadel.Cliente) error) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	z, err := config.LoadZitadel()
	if err != nil {
		return err
	}
	rede, err := zitadel.ClienteHTTP(z.Issuer, z.URLInterna)
	if err != nil {
		return err
	}
	db, err := database.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer db.Close()
	return fn(db, &zitadel.Cliente{Issuer: z.Issuer, Token: z.APIToken, OrgID: z.OrgID, LoginURL: z.LoginURL, HTTP: rede})
}

// convidarAdmin cria a primeira conta da plataforma, ou torna admin quem já existe.
func convidarAdmin(ctx context.Context, db *pgxpool.Pool, z *zitadel.Cliente, nome, email string) error {
	email = strings.ToLower(strings.TrimSpace(email))
	var id string
	var pendente bool
	err := db.QueryRow(ctx, `
		INSERT INTO usuarios (nome, email, admin_plataforma) VALUES ($1, $2, true)
		ON CONFLICT (lower(email)) DO UPDATE SET admin_plataforma = true
		RETURNING id, primeiro_acesso_em IS NULL`, nome, email).Scan(&id, &pendente)
	if err != nil {
		return err
	}
	if !pendente {
		fmt.Println(email, "agora administra a plataforma")
		return nil
	}
	identidade, err := z.Convidar(ctx, id, nome, email)
	if err != nil {
		return err
	}
	if err := contas.Novas(db).Vincular(ctx, id, identidade); err != nil {
		return err
	}
	fmt.Println("convite enviado para", email)
	return nil
}
