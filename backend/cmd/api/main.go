package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"konkilojaslocais/backend/internal/autenticacao"
	"konkilojaslocais/backend/internal/catalogo"
	"konkilojaslocais/backend/internal/config"
	"konkilojaslocais/backend/internal/configuracoes"
	"konkilojaslocais/backend/internal/contas"
	"konkilojaslocais/backend/internal/database"
	"konkilojaslocais/backend/internal/empresas"
	"konkilojaslocais/backend/internal/imagens"
	"konkilojaslocais/backend/internal/licencas"
	"konkilojaslocais/backend/internal/planos"
	"konkilojaslocais/backend/internal/produtos"
	"konkilojaslocais/backend/internal/server"
	"konkilojaslocais/backend/internal/vitrine"
	"konkilojaslocais/backend/internal/zitadel"
)

func main() {
	if err := run(); err != nil {
		slog.Error("api encerrada", "error", err)
		os.Exit(1)
	}
}

func run() error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	cfg, err := config.Load()
	if err != nil {
		return err
	}

	zit, err := config.LoadZitadel()
	if err != nil {
		return err
	}

	rede, err := zitadel.ClienteHTTP(zit.Issuer, zit.URLInterna)
	if err != nil {
		return err
	}

	arm, err := config.LoadArmazem()
	if err != nil {
		return err
	}
	armazem, err := imagens.NovoS3(arm.URL, arm.Chave, arm.Segredo, arm.Balde)
	if err != nil {
		return err
	}

	db, err := database.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer db.Close()

	api := &server.Servidor{
		DB:            db,
		Contas:        contas.Novas(db),
		Catalogo:      catalogo.Novo(db),
		Planos:        planos.Novos(db),
		Empresas:      empresas.Novas(db),
		Licencas:      licencas.Novas(db),
		Imagens:       imagens.Novas(armazem),
		Produtos:      produtos.Novos(db),
		Vitrine:       vitrine.Nova(db),
		Configuracoes: configuracoes.Novas(db),
		Tokens:        autenticacao.Novo(context.Background(), rede, zit.Issuer, zit.ProjectID),
		Convidador: &zitadel.Cliente{
			Issuer: zit.Issuer, Token: zit.APIToken, OrgID: zit.OrgID, LoginURL: zit.LoginURL, HTTP: rede,
		},
	}
	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           api.Rotas(),
		ReadHeaderTimeout: 5 * time.Second,
	}

	go ajustarVitrines(ctx, api.Produtos)

	errCh := make(chan error, 1)
	go func() {
		slog.Info("api no ar", "addr", srv.Addr)
		errCh <- srv.ListenAndServe()
	}()

	select {
	case err := <-errCh:
		if !errors.Is(err, http.ErrServerClosed) {
			return err
		}
		return nil
	case <-ctx.Done():
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	return srv.Shutdown(shutdownCtx)
}

// ajustarVitrines aplica o limite das licenças que começaram. Ao abrir a API e a cada 5 minutos.
func ajustarVitrines(ctx context.Context, p *produtos.Produtos) {
	for {
		if n, err := p.AjustarAoPlano(ctx); err != nil && ctx.Err() == nil {
			slog.Error("ajustar vitrines ao plano", "error", err)
		} else if n > 0 {
			slog.Info("vitrines ajustadas ao plano", "produtos", n)
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(5 * time.Minute):
		}
	}
}
