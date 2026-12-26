package server

import (
	"net/http"

	"konkilojaslocais/backend/internal/contas"
	"konkilojaslocais/backend/internal/empresas"
)

func (s *Servidor) verDados(w http.ResponseWriter, r *http.Request, _ contas.Usuario, l contas.Acesso) error {
	d, x, err := s.Empresas.Dados(r.Context(), l.ID)
	if err != nil {
		return err
	}
	logo, err := s.Empresas.Logo(r.Context(), l.ID)
	if err != nil {
		return err
	}
	fotos, err := s.Empresas.Fotos(r.Context(), l.ID)
	if err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, map[string]any{"dados": d, "logo": logo, "fotos": fotos, "exibicao": x, "segmentos": empresas.Segmentos})
	return nil
}

func (s *Servidor) mudarDados(w http.ResponseWriter, r *http.Request, u contas.Usuario, l contas.Acesso) error {
	var d empresas.Dados
	if err := ler(w, r, &d); err != nil {
		return err
	}
	return feito(w, s.Empresas.MudarDados(r.Context(), u.ID, l.ID, d))
}

func (s *Servidor) mudarExibicao(w http.ResponseWriter, r *http.Request, u contas.Usuario, l contas.Acesso) error {
	var x empresas.Exibicao
	if err := ler(w, r, &x); err != nil {
		return err
	}
	return feito(w, s.Empresas.MudarExibicao(r.Context(), u.ID, l.ID, x))
}
