package server

import (
	"net/http"

	"konkilojaslocais/backend/internal/configuracoes"
	"konkilojaslocais/backend/internal/contas"
)

func (s *Servidor) verConfiguracoes(w http.ResponseWriter, r *http.Request, _ contas.Usuario) error {
	d, err := s.Configuracoes.Ver(r.Context())
	if err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, d)
	return nil
}

func (s *Servidor) mudarConfiguracoes(w http.ResponseWriter, r *http.Request, u contas.Usuario) error {
	var d configuracoes.Dados
	if err := ler(w, r, &d); err != nil {
		return err
	}
	return feito(w, s.Configuracoes.Mudar(r.Context(), u.ID, d))
}

func (s *Servidor) verEmpresaDoSite(w http.ResponseWriter, r *http.Request, _ contas.Usuario) error {
	e, err := s.Configuracoes.Empresa(r.Context())
	if err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, e)
	return nil
}

func (s *Servidor) mudarEmpresaDoSite(w http.ResponseWriter, r *http.Request, u contas.Usuario) error {
	var e configuracoes.Empresa
	if err := ler(w, r, &e); err != nil {
		return err
	}
	return feito(w, s.Configuracoes.MudarEmpresa(r.Context(), u.ID, e))
}

func (s *Servidor) plataformaNaVitrine(r *http.Request) (any, error) {
	return s.Configuracoes.Publico(r.Context())
}
