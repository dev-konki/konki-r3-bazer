package server

import (
	"net/http"
	"strconv"

	"konkilojaslocais/backend/internal/auditoria"
	"konkilojaslocais/backend/internal/contas"
)

func (s *Servidor) verAuditoria(w http.ResponseWriter, r *http.Request, _ contas.Usuario) error {
	q := r.URL.Query()
	pagina, _ := strconv.Atoi(q.Get("pagina"))
	p, err := s.Auditoria.Listar(r.Context(), auditoria.Filtro{
		Busca: q.Get("busca"), Loja: q.Get("loja"), Assunto: q.Get("assunto"), Autor: q.Get("autor"), Alvo: q.Get("alvo"),
		De: q.Get("de"), Ate: q.Get("ate"), Pagina: pagina,
	})
	if err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, p)
	return nil
}
