package server

import (
	"net/http"

	"konkilojaslocais/backend/internal/contas"
	"konkilojaslocais/backend/internal/imagens"
	"konkilojaslocais/backend/internal/produtos"
)

func (s *Servidor) enviarFoto(w http.ResponseWriter, r *http.Request, u contas.Usuario, l contas.Acesso) error {
	id := r.PathValue("id")
	if err := s.Produtos.CabeFoto(r.Context(), l.ID, id); err != nil {
		return err
	}
	chave, err := s.Imagens.Guardar(r.Context(), l.ID, r.Body, imagens.Foto)
	if err != nil {
		return err
	}
	foto, err := s.Produtos.AdicionarFoto(r.Context(), u.ID, l.ID, id, chave)
	if err != nil {
		s.Imagens.Apagar(r.Context(), chave, imagens.Foto)
		return err
	}
	writeJSON(w, http.StatusCreated, foto)
	return nil
}

func (s *Servidor) arrumarFotos(w http.ResponseWriter, r *http.Request, u contas.Usuario, l contas.Acesso) error {
	var corpo struct {
		Fotos []produtos.Foto `json:"fotos"`
	}
	if err := ler(w, r, &corpo); err != nil {
		return err
	}
	return feito(w, s.Produtos.ArrumarFotos(r.Context(), u.ID, l.ID, r.PathValue("id"), corpo.Fotos))
}

func (s *Servidor) tirarFoto(w http.ResponseWriter, r *http.Request, u contas.Usuario, l contas.Acesso) error {
	chave, err := s.Produtos.TirarFoto(r.Context(), u.ID, l.ID, r.PathValue("id"), r.PathValue("foto"))
	if err == nil {
		s.Imagens.Apagar(r.Context(), chave, imagens.Foto)
	}
	return feito(w, err)
}
