package server

import (
	"net/http"

	"konkilojaslocais/backend/internal/contas"
	"konkilojaslocais/backend/internal/planos"
)

func (s *Servidor) listarPlanos(w http.ResponseWriter, r *http.Request, _ contas.Usuario) error {
	lista, err := s.Planos.Listar(r.Context())
	if err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, lista)
	return nil
}

func (s *Servidor) criarPlano(w http.ResponseWriter, r *http.Request, u contas.Usuario) error {
	var d planos.Dados
	if err := ler(w, r, &d); err != nil {
		return err
	}
	id, err := s.Planos.Criar(r.Context(), u.ID, d)
	return criado(w, id, err)
}

func (s *Servidor) mudarPlano(w http.ResponseWriter, r *http.Request, u contas.Usuario) error {
	var d planos.Mudanca
	if err := ler(w, r, &d); err != nil {
		return err
	}
	return feito(w, s.Planos.Mudar(r.Context(), u.ID, r.PathValue("id"), d))
}
