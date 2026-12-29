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

	"github.com/jackc/pgx/v5/pgxpool"

	"konkilojaslocais/backend/internal/auditoria"
	"konkilojaslocais/backend/internal/autenticacao"
	"konkilojaslocais/backend/internal/avisos"
	"konkilojaslocais/backend/internal/banners"
	"konkilojaslocais/backend/internal/campanhas"
	"konkilojaslocais/backend/internal/catalogo"
	"konkilojaslocais/backend/internal/clientes"
	"konkilojaslocais/backend/internal/colecoes"
	"konkilojaslocais/backend/internal/config"
	"konkilojaslocais/backend/internal/configuracoes"
	"konkilojaslocais/backend/internal/contas"
	"konkilojaslocais/backend/internal/correio"
	"konkilojaslocais/backend/internal/cupons"
	"konkilojaslocais/backend/internal/database"
	"konkilojaslocais/backend/internal/descontos"
	"konkilojaslocais/backend/internal/empresas"
	"konkilojaslocais/backend/internal/estatisticas"
	"konkilojaslocais/backend/internal/faturas"
	"konkilojaslocais/backend/internal/imagens"
	"konkilojaslocais/backend/internal/licencas"
	"konkilojaslocais/backend/internal/moderacao"
	"konkilojaslocais/backend/internal/pagamentos"
	"konkilojaslocais/backend/internal/pagamentos/asaas"
	"konkilojaslocais/backend/internal/planos"
	"konkilojaslocais/backend/internal/produtos"
	"konkilojaslocais/backend/internal/promocoes"
	"konkilojaslocais/backend/internal/registros"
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

	email, err := config.LoadEmail()
	if err != nil {
		return err
	}

	cobrar, err := config.LoadPagamentos()
	if err != nil {
		return err
	}

	db, err := database.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer db.Close()

	pagar, err := pagamentosOnline(db, cobrar)
	if err != nil {
		return err
	}

	login := &zitadel.Cliente{
		Issuer: zit.Issuer, Token: zit.APIToken, OrgID: zit.OrgID, LoginURL: zit.LoginURL, HTTP: rede,
	}
	api := &server.Servidor{
		DB:            db,
		Contas:        contas.Novas(db),
		Catalogo:      catalogo.Novo(db),
		Planos:        planos.Novos(db),
		Empresas:      empresas.Novas(db),
		Estatisticas:  estatisticas.Novas(db),
		Licencas:      licencas.Novas(db),
		Faturas:       faturas.Novas(db),
		Pagamentos:    pagar,
		Imagens:       imagens.Novas(armazem),
		Produtos:      produtos.Novos(db),
		Vitrine:       vitrine.Nova(db),
		Promocoes:     promocoes.Novas(db),
		Descontos:     descontos.Novos(db),
		Cupons:        cupons.Novos(db),
		Campanhas:     campanhas.Novas(db),
		Banners:       banners.Novos(db),
		Colecoes:      colecoes.Novas(db),
		Avisos:        avisos.Novos(db),
		Configuracoes: configuracoes.Novas(db),
		Auditoria:     auditoria.NovaConsulta(db),
		Registros:     registros.Novos(db),
		Moderacao:     moderacao.Nova(db),
		ChaveDoSite:   zit.ChaveDoSite,
		Tokens:        autenticacao.Novo(context.Background(), rede, zit.Issuer, zit.ProjectID),
		Convidador:    login,
		Excluidor:     login,
		Clientes:      clientes.Novos(db, login, zit.OrgClientes),
	}
	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           api.Rotas(),
		ReadHeaderTimeout: 5 * time.Second,
	}

	go ajustarVitrines(ctx, api.Produtos)
	go gerarFaturas(ctx, api.Faturas)
	go pagar.Cuidar(ctx)
	go apagarVencidos(ctx, "avisos de pagamento antigos", pagar.ApagarAntigos)
	go apagarVencidos(ctx, "registros de acesso antigos", api.Registros.ApagarAntigos)
	go apagarVencidos(ctx, "itens antigos do histórico", func(ctx context.Context) (int64, error) { return auditoria.ApagarAntigos(ctx, db) })
	go apagarVencidos(ctx, "telefones de cupons encerrados", func(ctx context.Context) (int64, error) { return cupons.ApagarTelefones(ctx, db) })
	go apagarVencidos(ctx, "casos antigos da moderação", api.Moderacao.ApagarAntigos)
	smtp := &correio.SMTP{
		Endereco: email.Endereco, Usuario: email.Usuario, Senha: email.Senha, Remetente: email.Remetente,
		ResponderA: api.Configuracoes.ResponderA,
	}
	go enviarDeHoraEmHora(ctx, "avisos", func() (int, error) { return api.Avisos.EnviarPorEmail(ctx, smtp, email.Site) })
	go enviarDeHoraEmHora(ctx, "respostas a denúncias", func() (int, error) { return api.Moderacao.ResponderDenuncias(ctx, smtp) })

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

// pagamentosOnline monta os gateways. Um novo entra aqui, e o antigo continua até a última cobrança dele terminar.
func pagamentosOnline(db *pgxpool.Pool, c config.Pagamentos) (*pagamentos.Pagamentos, error) {
	var todos []pagamentos.Gateway
	if c.Asaas.Chave != "" {
		a, err := asaas.Novo(c.Asaas.Chave, c.Asaas.Segredo, c.Asaas.URL)
		if err != nil {
			return nil, err
		}
		todos = append(todos, a)
	}
	var atual pagamentos.Gateway
	for _, g := range todos {
		if g.Nome() == c.Gateway {
			atual = g
			slog.Info("pagamento online ligado", "gateway", g.Nome(), "testes", g.Testes())
		}
	}
	return pagamentos.Novos(db, atual, todos...), nil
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

// gerarFaturas emite as das licenças que estão para terminar. Ao abrir a API e a cada hora.
func gerarFaturas(ctx context.Context, f *faturas.Faturas) {
	for {
		if n, err := f.Gerar(ctx); err != nil && ctx.Err() == nil {
			slog.Error("gerar faturas", "error", err)
		} else if n > 0 {
			slog.Info("faturas geradas", "quantas", n)
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(time.Hour):
		}
	}
}

// apagarVencidos tira o que passou do prazo de guarda. Ao abrir a API e a cada hora.
func apagarVencidos(ctx context.Context, oque string, apagar func(context.Context) (int64, error)) {
	for {
		if n, err := apagar(ctx); err != nil && ctx.Err() == nil {
			slog.Error("apagar "+oque, "error", err)
		} else if n > 0 {
			slog.Info(oque+" apagados", "quantos", n)
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(time.Hour):
		}
	}
}

// enviarDeHoraEmHora manda e-mails só entre 8h e 20h de Brasília.
func enviarDeHoraEmHora(ctx context.Context, oque string, enviar func() (int, error)) {
	brasilia := time.FixedZone("BRT", -3*60*60)
	for {
		if h := time.Now().In(brasilia).Hour(); h >= 8 && h < 20 {
			n, err := enviar()
			if err != nil && ctx.Err() == nil {
				slog.Error("enviar "+oque+" por e-mail", "error", err)
			}
			if n > 0 {
				slog.Info(oque+" por e-mail", "emails", n)
			}
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(time.Hour):
		}
	}
}
