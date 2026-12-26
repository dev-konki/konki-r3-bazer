package server

import (
	"log/slog"
	"net/http"

	"konkilojaslocais/backend/internal/contas"
)

func (s *Servidor) eu(w http.ResponseWriter, r *http.Request, u contas.Usuario) error {
	if err := s.Contas.RegistrarAcesso(r.Context(), u.ID); err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, u)
	return nil
}

func (s *Servidor) listarEquipe(w http.ResponseWriter, r *http.Request, _ contas.Usuario, l contas.Acesso) error {
	e, err := s.Contas.Equipe(r.Context(), l.ID)
	if err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, e)
	return nil
}

type convidado struct {
	contas.Membro
	// Falso se o e-mail falhou. A pessoa já está na equipe, e o convite pode ser reenviado.
	ConviteEnviado bool `json:"conviteEnviado"`
}

func (s *Servidor) enviarConvite(r *http.Request, m contas.Membro) convidado {
	c := convidado{Membro: m}
	if !m.ConvitePendente {
		return c
	}
	identidade, err := s.Convidador.Convidar(r.Context(), m.ID, m.Nome, m.Email)
	if err == nil {
		err = s.Contas.Vincular(r.Context(), m.ID, identidade)
	}
	if err != nil {
		slog.Error("enviar convite", "usuario", m.ID, "error", err)
		return c
	}
	c.ConviteEnviado = true
	return c
}

func (s *Servidor) convidar(w http.ResponseWriter, r *http.Request, u contas.Usuario, l contas.Acesso) error {
	var d contas.Convite
	if err := ler(w, r, &d); err != nil {
		return err
	}
	m, err := s.Contas.Convidar(r.Context(), u.ID, l, d)
	if err != nil {
		return err
	}
	writeJSON(w, http.StatusCreated, s.enviarConvite(r, m))
	return nil
}

func (s *Servidor) reenviarConvite(w http.ResponseWriter, r *http.Request, u contas.Usuario, l contas.Acesso) error {
	m, err := s.Contas.ReenviarConvite(r.Context(), u.ID, l, r.PathValue("usuario"))
	if err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, s.enviarConvite(r, m))
	return nil
}

func (s *Servidor) mudarMembro(w http.ResponseWriter, r *http.Request, u contas.Usuario, l contas.Acesso) error {
	var d contas.Mudanca
	if err := ler(w, r, &d); err != nil {
		return err
	}
	m, err := s.Contas.MudarMembro(r.Context(), u.ID, l, r.PathValue("usuario"), d)
	if err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, m)
	return nil
}

func (s *Servidor) removerMembro(w http.ResponseWriter, r *http.Request, u contas.Usuario, l contas.Acesso) error {
	if err := s.Contas.RemoverMembro(r.Context(), u.ID, l, r.PathValue("usuario")); err != nil {
		return err
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}
