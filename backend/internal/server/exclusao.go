package server

import (
	"net/http"
	"strconv"

	"konkilojaslocais/backend/internal/contas"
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
