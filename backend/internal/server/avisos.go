package server

import (
	"net/http"

	"konkilojaslocais/backend/internal/contas"
)

// verAvisos abre para toda a equipe. Cada pessoa recebe só os que cabem a ela.
func (s *Servidor) verAvisos(w http.ResponseWriter, r *http.Request, _ contas.Usuario, l contas.Acesso) error {
	lista, err := s.Avisos.Ver(r.Context(), l)
	if err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, lista)
	return nil
}
