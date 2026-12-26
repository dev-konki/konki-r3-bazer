package server

import (
	"net/http"

	"konkilojaslocais/backend/internal/contas"
)

func (s *Servidor) listarTags(w http.ResponseWriter, r *http.Request, _ contas.Usuario) error {
	tags, err := s.Catalogo.Tags(r.Context())
	if err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, tags)
	return nil
}

func (s *Servidor) sugerirTag(w http.ResponseWriter, r *http.Request, u contas.Usuario) error {
	var corpo struct {
		Nome string `json:"nome"`
	}
	if err := ler(w, r, &corpo); err != nil {
		return err
	}
	return feito(w, s.Catalogo.SugerirTag(r.Context(), u.ID, corpo.Nome))
}

func (s *Servidor) esquecerTag(w http.ResponseWriter, r *http.Request, u contas.Usuario) error {
	return feito(w, s.Catalogo.EsquecerTag(r.Context(), u.ID, r.PathValue("chave")))
}
