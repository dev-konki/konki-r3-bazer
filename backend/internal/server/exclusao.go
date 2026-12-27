package server

import (
	"log/slog"
	"net/http"
	"strconv"

	"konkilojaslocais/backend/internal/contas"
	"konkilojaslocais/backend/internal/slug"
)

func (s *Servidor) excluirEmpresa(w http.ResponseWriter, r *http.Request, u contas.Usuario) error {
	x, err := s.Empresas.Excluir(r.Context(), s.Excluidor, u.ID, r.PathValue("id"))
	if err != nil {
		return err
	}
	s.Imagens.ApagarVarias(r.Context(), x.Logos, x.Fotos)
	writeJSON(w, http.StatusOK, map[string]int{"pessoas": x.Pessoas})
	return nil
}

func (s *Servidor) listarLojistas(w http.ResponseWriter, r *http.Request, _ contas.Usuario) error {
	pagina, _ := strconv.Atoi(r.URL.Query().Get("pagina"))
	p, err := s.Contas.Lojistas(r.Context(), r.URL.Query().Get("busca"), pagina)
	if err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, p)
	return nil
}

func (s *Servidor) excluirLojista(w http.ResponseWriter, r *http.Request, u contas.Usuario) error {
	return feito(w, s.Contas.Excluir(r.Context(), s.Excluidor, u.ID, r.PathValue("id")))
}

// copiarEmpresa envia o ZIP enquanto o monta. Se algo falhar no meio, corta a conexão:
// o navegador mostra que o arquivo não chegou inteiro, em vez de guardar uma cópia incompleta.
func (s *Servidor) copiarEmpresa(w http.ResponseWriter, r *http.Request, u contas.Usuario) error {
	c, err := s.Empresas.Copiar(r.Context(), u.ID, r.PathValue("id"))
	if err != nil {
		return err
	}
	nome := slug.Criar(c.Nome)
	if nome == "" {
		nome = "empresa"
	}
	w.Header().Set("Content-Type", "application/zip")
	w.Header().Set("Content-Disposition", `attachment; filename="konki-`+nome+`.zip"`)
	if err := c.Escrever(r.Context(), w, s.Imagens.Abrir); err != nil {
		slog.Error("cópia da empresa interrompida", "empresa", r.PathValue("id"), "error", err)
		panic(http.ErrAbortHandler)
	}
	return nil
}
