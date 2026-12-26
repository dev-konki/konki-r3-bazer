package server

import (
	"net/http"

	"konkilojaslocais/backend/internal/clientes"
	"konkilojaslocais/backend/internal/contas"
)

func (s *Servidor) favoritos(w http.ResponseWriter, r *http.Request, _ contas.Identidade, c clientes.Cliente) error {
	f, err := s.Vitrine.Favoritos(r.Context(), c.ID)
	if err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, f)
	return nil
}

func (s *Servidor) chavesFavoritas(w http.ResponseWriter, r *http.Request, _ contas.Identidade, c clientes.Cliente) error {
	k, err := s.Vitrine.ChavesFavoritas(r.Context(), c.ID)
	if err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, k)
	return nil
}

func (s *Servidor) salvarProduto(w http.ResponseWriter, r *http.Request, _ contas.Identidade, c clientes.Cliente) error {
	return feito(w, s.Vitrine.SalvarProduto(r.Context(), c.ID, r.PathValue("loja"), r.PathValue("produto")))
}

func (s *Servidor) esquecerProduto(w http.ResponseWriter, r *http.Request, _ contas.Identidade, c clientes.Cliente) error {
	return feito(w, s.Vitrine.EsquecerProduto(r.Context(), c.ID, r.PathValue("loja"), r.PathValue("produto")))
}

func (s *Servidor) salvarLoja(w http.ResponseWriter, r *http.Request, _ contas.Identidade, c clientes.Cliente) error {
	return feito(w, s.Vitrine.SalvarLoja(r.Context(), c.ID, r.PathValue("loja")))
}

func (s *Servidor) esquecerLoja(w http.ResponseWriter, r *http.Request, _ contas.Identidade, c clientes.Cliente) error {
	return feito(w, s.Vitrine.EsquecerLoja(r.Context(), c.ID, r.PathValue("loja")))
}
