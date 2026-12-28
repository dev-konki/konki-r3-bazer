package server

import (
	"net/http"

	"konkilojaslocais/backend/internal/banners"
	"konkilojaslocais/backend/internal/contas"
	"konkilojaslocais/backend/internal/imagens"
	"konkilojaslocais/backend/internal/regras"
)

func (s *Servidor) listarBanners(w http.ResponseWriter, r *http.Request, _ contas.Usuario, l contas.Acesso) error {
	lista, err := s.Banners.Listar(r.Context(), l.ID)
	if err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, lista)
	return nil
}

func (s *Servidor) criarBanner(w http.ResponseWriter, r *http.Request, u contas.Usuario, l contas.Acesso) error {
	var c banners.Campos
	if err := ler(w, r, &c); err != nil {
		return err
	}
	id, err := s.Banners.Criar(r.Context(), u.ID, l.ID, c)
	return criado(w, id, err)
}

func (s *Servidor) mudarBanner(w http.ResponseWriter, r *http.Request, u contas.Usuario, l contas.Acesso) error {
	var c banners.Campos
	if err := ler(w, r, &c); err != nil {
		return err
	}
	return feito(w, s.Banners.Mudar(r.Context(), u.ID, l.ID, r.PathValue("id"), c))
}

func (s *Servidor) mostrarBanner(w http.ResponseWriter, r *http.Request, u contas.Usuario, l contas.Acesso) error {
	var m struct {
		Ativo *bool `json:"ativo"`
	}
	if err := ler(w, r, &m); err != nil {
		return err
	}
	if m.Ativo == nil {
		return regras.Recusa("Diga se o banner aparece na loja.")
	}
	return feito(w, s.Banners.Mostrar(r.Context(), u.ID, l.ID, r.PathValue("id"), *m.Ativo))
}

func (s *Servidor) enviarImagemDoBanner(w http.ResponseWriter, r *http.Request, u contas.Usuario, l contas.Acesso) error {
	chave, err := s.Imagens.Guardar(r.Context(), l.ID, r.Body, imagens.Foto)
	if err != nil {
		return err
	}
	anterior, err := s.Banners.TrocarImagem(r.Context(), u.ID, l.ID, r.PathValue("id"), chave)
	if err != nil {
		anterior = chave // a nova não serve a ninguém
	}
	s.apagarFoto(r, anterior)
	return feito(w, err)
}

func (s *Servidor) tirarImagemDoBanner(w http.ResponseWriter, r *http.Request, u contas.Usuario, l contas.Acesso) error {
	anterior, err := s.Banners.TrocarImagem(r.Context(), u.ID, l.ID, r.PathValue("id"), "")
	if err == nil {
		s.apagarFoto(r, anterior)
	}
	return feito(w, err)
}

func (s *Servidor) excluirBanner(w http.ResponseWriter, r *http.Request, u contas.Usuario, l contas.Acesso) error {
	imagem, err := s.Banners.Excluir(r.Context(), u.ID, l.ID, r.PathValue("id"))
	if err == nil {
		s.apagarFoto(r, imagem)
	}
	return feito(w, err)
}

func (s *Servidor) apagarFoto(r *http.Request, chave string) {
	if chave != "" {
		s.Imagens.Apagar(r.Context(), chave, imagens.Foto)
	}
}
