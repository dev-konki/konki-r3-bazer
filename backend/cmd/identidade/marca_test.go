package main

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"

	"konkilojaslocais/backend/internal/zitadel"
)

func TestAplicarMarca(t *testing.T) {
	const (
		regra    = "/admin/v1/policies/label"
		enviar   = "POST /assets/v1/instance/policy/label/logo"
		traduzir = "POST /zitadel.settings.v2.SettingsService/SetHostedLoginTranslation"
	)
	politica := zitadel.M{"primaryColor": "#000000"}
	var publicado []byte
	var gravacoes []string
	mux := http.NewServeMux()
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			gravacoes = append(gravacoes, r.Method+" "+r.URL.Path)
		}
		mux.ServeHTTP(w, r)
	}))
	defer s.Close()
	mux.HandleFunc("GET "+regra, func(w http.ResponseWriter, _ *http.Request) {
		_ = json.NewEncoder(w).Encode(zitadel.M{"policy": politica})
	})
	mux.HandleFunc("PUT "+regra, func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewDecoder(r.Body).Decode(&politica)
		_, _ = io.WriteString(w, "{}")
	})
	mux.HandleFunc(enviar, func(_ http.ResponseWriter, r *http.Request) {
		f, _, err := r.FormFile("file")
		if err != nil {
			t.Error(err)
			return
		}
		publicado, _ = io.ReadAll(f)
		politica["logoUrl"] = s.URL + "/logo"
	})
	mux.HandleFunc("GET /logo", func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write(publicado) })
	mux.HandleFunc("POST /", func(w http.ResponseWriter, _ *http.Request) { _, _ = io.WriteString(w, "{}") })

	aplicar := func(quer ...string) {
		t.Helper()
		gravacoes = nil
		if err := aplicarMarca(t.Context(), &zitadel.Cliente{Issuer: s.URL, HTTP: s.Client()}, "1", "2"); err != nil {
			t.Fatal(err)
		}
		if !slices.Equal(gravacoes, quer) {
			t.Errorf("gravações = %v, esperado %v", gravacoes, quer)
		}
	}
	aplicar("PUT "+regra, enviar, "POST "+regra+"/_activate", traduzir, traduzir)
	if politica["primaryColor"] != "#2b3fd1" || string(publicado) != string(logo) {
		t.Error("cores ou logotipo não chegaram")
	}
	aplicar(traduzir, traduzir) // nada mudou

	publicado = []byte("logotipo antigo")
	aplicar(enviar, "POST "+regra+"/_activate", traduzir, traduzir)
}
