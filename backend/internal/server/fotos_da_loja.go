package server

import (
	"net/http"

	"konkilojaslocais/backend/internal/contas"
	"konkilojaslocais/backend/internal/empresas"
	"konkilojaslocais/backend/internal/imagens"
)

func (s *Servidor) enviarFotoDaLoja(w http.ResponseWriter, r *http.Request, u contas.Usuario, l contas.Acesso) error {
	if err := s.Empresas.CabeFoto(r.Context(), l.ID); err != nil {
		return err
	}
	chave, err := s.Imagens.Guardar(r.Context(), l.ID, r.Body, imagens.Foto)
	if err != nil {
		return err
	}
	foto, err := s.Empresas.AdicionarFoto(r.Context(), u.ID, l.ID, chave)
	if err != nil {
		s.Imagens.Apagar(r.Context(), chave, imagens.Foto)
		return err
	}
	writeJSON(w, http.StatusCreated, foto)
	return nil
}

func (s *Servidor) ordenarFotosDaLoja(w http.ResponseWriter, r *http.Request, u contas.Usuario, l contas.Acesso) error {
	var corpo struct {
		Fotos []empresas.Foto `json:"fotos"`
	}
	if err := ler(w, r, &corpo); err != nil {
		return err
	}
	ids := make([]string, len(corpo.Fotos))
	for i, f := range corpo.Fotos {
		ids[i] = f.ID
	}
	return feito(w, s.Empresas.OrdenarFotos(r.Context(), u.ID, l.ID, ids))
}

func (s *Servidor) tirarFotoDaLoja(w http.ResponseWriter, r *http.Request, u contas.Usuario, l contas.Acesso) error {
	chave, err := s.Empresas.TirarFoto(r.Context(), u.ID, l.ID, r.PathValue("foto"))
	if err == nil {
		s.Imagens.Apagar(r.Context(), chave, imagens.Foto)
	}
	return feito(w, err)
}
