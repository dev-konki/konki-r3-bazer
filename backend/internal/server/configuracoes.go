package server

import (
	"net/http"

	"konkilojaslocais/backend/internal/configuracoes"
	"konkilojaslocais/backend/internal/contas"
)

func (s *Servidor) verConfiguracoes(w http.ResponseWriter, r *http.Request, _ contas.Usuario) error {
	d, err := s.Configuracoes.Ver(r.Context())
	if err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, d)
	return nil
}

func (s *Servidor) mudarConfiguracoes(w http.ResponseWriter, r *http.Request, u contas.Usuario) error {
	var d configuracoes.Dados
	if err := ler(w, r, &d); err != nil {
		return err
	}
	return feito(w, s.Configuracoes.Mudar(r.Context(), u.ID, d))
}
