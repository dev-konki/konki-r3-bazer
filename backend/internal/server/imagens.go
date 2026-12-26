package server

import (
	"io"
	"log/slog"
	"net/http"

	"konkilojaslocais/backend/internal/contas"
	"konkilojaslocais/backend/internal/imagens"
)

// verImagem é pública. Cada endereço é impossível de adivinhar e o arquivo nunca muda.
func (s *Servidor) verImagem(w http.ResponseWriter, r *http.Request) {
	arquivo, err := s.Imagens.Abrir(r.Context(), r.PathValue("caminho"))
	if err != nil {
		tratar(w, r, err)
		return
	}
	defer arquivo.Close()
	w.Header().Set("Content-Type", "image/jpeg")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
	if _, err := io.Copy(w, arquivo); err != nil {
		slog.Info("envio da imagem interrompido", "error", err)
	}
}

func (s *Servidor) enviarLogo(w http.ResponseWriter, r *http.Request, u contas.Usuario, l contas.Acesso) error {
	chave, err := s.Imagens.Guardar(r.Context(), l.ID, r.Body, imagens.Logo)
	if err != nil {
		return err
	}
	anterior, err := s.Empresas.TrocarLogo(r.Context(), u.ID, l.ID, chave)
	if err != nil {
		s.Imagens.Apagar(r.Context(), chave, imagens.Logo)
		return err
	}
	if anterior != "" {
		s.Imagens.Apagar(r.Context(), anterior, imagens.Logo)
	}
	writeJSON(w, http.StatusOK, map[string]string{"logo": chave})
	return nil
}

func (s *Servidor) tirarLogo(w http.ResponseWriter, r *http.Request, u contas.Usuario, l contas.Acesso) error {
	anterior, err := s.Empresas.TrocarLogo(r.Context(), u.ID, l.ID, "")
	if err == nil && anterior != "" {
		s.Imagens.Apagar(r.Context(), anterior, imagens.Logo)
	}
	return feito(w, err)
}
