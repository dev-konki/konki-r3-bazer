package server

import (
	"net/http"
	"strconv"

	"konkilojaslocais/backend/internal/contas"
	"konkilojaslocais/backend/internal/estatisticas"
)

// contarAcesso é pública: recebe do site cada visita e cada toque em um contato.
func (s *Servidor) contarAcesso(w http.ResponseWriter, r *http.Request) {
	var a estatisticas.Acesso
	err := ler(w, r, &a)
	if err == nil {
		err = s.Estatisticas.Contar(r.Context(), r.PathValue("loja"), a)
	}
	if err = feito(w, err); err != nil {
		tratar(w, r, err)
	}
}

func (s *Servidor) verEstatisticas(w http.ResponseWriter, r *http.Request, _ contas.Usuario, l contas.Acesso) error {
	dias, _ := strconv.Atoi(r.URL.Query().Get("dias"))
	resumo, err := s.Estatisticas.Ver(r.Context(), l.ID, dias)
	if err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, resumo)
	return nil
}
