package server

import (
	"net/http"

	"konkilojaslocais/backend/internal/contas"
)

type escolhidos struct {
	IDs []string `json:"ids"`
}

func (s *Servidor) publicarProdutos(w http.ResponseWriter, r *http.Request, u contas.Usuario, l contas.Acesso) error {
	var corpo escolhidos
	if err := ler(w, r, &corpo); err != nil {
		return err
	}
	resultado, err := s.Produtos.Publicar(r.Context(), u.ID, l.ID, corpo.IDs)
	if err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, resultado)
	return nil
}

func (s *Servidor) tirarDaVitrine(w http.ResponseWriter, r *http.Request, u contas.Usuario, l contas.Acesso) error {
	var corpo escolhidos
	if err := ler(w, r, &corpo); err != nil {
		return err
	}
	n, err := s.Produtos.TirarDaVitrine(r.Context(), u.ID, l.ID, corpo.IDs)
	if err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, map[string]int{"tirados": n})
	return nil
}

type configuracoes struct {
	DiasPublicacao int `json:"diasPublicacao"`
}

func (s *Servidor) verConfiguracoes(w http.ResponseWriter, r *http.Request, _ contas.Usuario) error {
	dias, err := s.Produtos.Prazo(r.Context())
	if err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, configuracoes{dias})
	return nil
}

func (s *Servidor) mudarConfiguracoes(w http.ResponseWriter, r *http.Request, u contas.Usuario) error {
	var corpo configuracoes
	if err := ler(w, r, &corpo); err != nil {
		return err
	}
	return feito(w, s.Produtos.MudarPrazo(r.Context(), u.ID, corpo.DiasPublicacao))
}
