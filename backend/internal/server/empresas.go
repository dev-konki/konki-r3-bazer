package server

import (
	"net/http"

	"konkilojaslocais/backend/internal/contas"
	"konkilojaslocais/backend/internal/empresas"
)

func (s *Servidor) listarEmpresas(w http.ResponseWriter, r *http.Request, _ contas.Usuario) error {
	lista, err := s.Empresas.Listar(r.Context())
	if err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, lista)
	return nil
}

func (s *Servidor) listarLojas(w http.ResponseWriter, r *http.Request, _ contas.Usuario) error {
	lista, err := s.Empresas.Lojas(r.Context(), "")
	if err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, lista)
	return nil
}

func (s *Servidor) verLoja(w http.ResponseWriter, r *http.Request, _ contas.Usuario) error {
	l, err := s.Empresas.Loja(r.Context(), r.PathValue("id"))
	if err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, l)
	return nil
}

// comConvite acrescenta à resposta se o e-mail do dono saiu. Se falhou, o cadastro continua e dá para reenviar.
type comConvite struct {
	ID             string        `json:"id"`
	Dono           contas.Pessoa `json:"dono"`
	ConviteEnviado bool          `json:"conviteEnviado"`
}

func (s *Servidor) convidarDono(r *http.Request, id string, dono contas.Pessoa) comConvite {
	return comConvite{ID: id, Dono: dono, ConviteEnviado: s.enviarConvite(r, dono)}
}

// criarLoja só convida quem ainda não entrou, seja o dono novo ou o da empresa que já existia.
func (s *Servidor) criarLoja(w http.ResponseWriter, r *http.Request, u contas.Usuario) error {
	var d empresas.NovaLoja
	if err := ler(w, r, &d); err != nil {
		return err
	}
	l, err := s.Empresas.CriarLoja(r.Context(), u.ID, d)
	if err != nil {
		return err
	}
	writeJSON(w, http.StatusCreated, s.convidarDono(r, l.ID, l.Empresa.Dono))
	return nil
}

func (s *Servidor) mudarLoja(w http.ResponseWriter, r *http.Request, u contas.Usuario) error {
	var d empresas.MudancaLoja
	if err := ler(w, r, &d); err != nil {
		return err
	}
	return feito(w, s.Empresas.MudarLoja(r.Context(), u.ID, r.PathValue("id"), d))
}

func (s *Servidor) trocarDono(w http.ResponseWriter, r *http.Request, u contas.Usuario) error {
	var d empresas.TrocaDeDono
	if err := ler(w, r, &d); err != nil {
		return err
	}
	e, excluido, err := s.Empresas.TrocarDono(r.Context(), s.Excluidor, u.ID, r.PathValue("id"), d)
	if err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, struct {
		comConvite
		AntigoExcluido bool `json:"antigoExcluido"`
	}{s.convidarDono(r, e.ID, e.Dono), excluido})
	return nil
}

func (s *Servidor) reenviarConviteDono(w http.ResponseWriter, r *http.Request, u contas.Usuario) error {
	e, err := s.Empresas.ReenviarConvite(r.Context(), u.ID, r.PathValue("id"))
	if err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, s.convidarDono(r, e.ID, e.Dono))
	return nil
}
