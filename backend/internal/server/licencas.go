package server

import (
	"net/http"

	"konkilojaslocais/backend/internal/contas"
	"konkilojaslocais/backend/internal/licencas"
)

func (s *Servidor) listarLicencas(w http.ResponseWriter, r *http.Request, _ contas.Usuario) error {
	lista, err := s.Licencas.Listar(r.Context())
	if err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, lista)
	return nil
}

func (s *Servidor) historicoLicencas(w http.ResponseWriter, r *http.Request, _ contas.Usuario) error {
	lista, err := s.Licencas.Historico(r.Context(), r.PathValue("id"))
	if err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, lista)
	return nil
}

func (s *Servidor) contratarLicenca(w http.ResponseWriter, r *http.Request, u contas.Usuario) error {
	var d licencas.Contrato
	if err := ler(w, r, &d); err != nil {
		return err
	}
	id, err := s.Licencas.Contratar(r.Context(), u.ID, r.PathValue("id"), d)
	return criado(w, id, err)
}

func (s *Servidor) mudarLicenca(w http.ResponseWriter, r *http.Request, u contas.Usuario) error {
	var d licencas.Mudanca
	if err := ler(w, r, &d); err != nil {
		return err
	}
	return feito(w, s.Licencas.Mudar(r.Context(), u.ID, r.PathValue("id"), d))
}

func (s *Servidor) desfazerLicenca(w http.ResponseWriter, r *http.Request, u contas.Usuario) error {
	return feito(w, s.Licencas.Desfazer(r.Context(), u.ID, r.PathValue("id")))
}
