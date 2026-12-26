// Package server define as rotas HTTP da API.
package server

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"time"

	"konkilojaslocais/backend/internal/contas"
)

// Pinger é atendido por *pgxpool.Pool.
type Pinger interface {
	Ping(ctx context.Context) error
}

// Verificador confere um token de acesso e devolve de quem ele é.
type Verificador interface {
	Verificar(ctx context.Context, token string) (contas.Identidade, error)
}

// Convidador cria a conta no provedor de login e envia o e-mail para a pessoa criar a senha.
type Convidador interface {
	Convidar(ctx context.Context, id, nome, email string) (contas.Identidade, error)
}

type Servidor struct {
	DB         Pinger
	Contas     *contas.Contas
	Tokens     Verificador
	Convidador Convidador
}

func (s *Servidor) Rotas() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", health(s.DB))

	mux.HandleFunc("GET /eu", s.autenticado(s.eu))
	equipe := func(metodo, resto string, fn comLoja) {
		mux.HandleFunc(metodo+" /lojas/{loja}/equipe"+resto, s.naLoja(contas.GerenciarEquipe, fn))
	}
	equipe("GET", "", s.listarEquipe)
	equipe("POST", "", s.convidar)
	equipe("PATCH", "/{usuario}", s.mudarMembro)
	equipe("DELETE", "/{usuario}", s.removerMembro)
	equipe("POST", "/{usuario}/convite", s.reenviarConvite)
	return mux
}

func health(db Pinger) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()

		if err := db.Ping(ctx); err != nil {
			slog.Error("health: banco indisponível", "error", err)
			writeJSON(w, http.StatusServiceUnavailable, map[string]string{"status": "error", "database": "down"})
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok", "database": "up"})
	}
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(body); err != nil {
		slog.Error("escrever resposta", "error", err)
	}
}
