package server

import (
	"net/http"

	"konkilojaslocais/backend/internal/contas"
	"konkilojaslocais/backend/internal/promocoes"
	"konkilojaslocais/backend/internal/regras"
)

func (s *Servidor) listarPromocoes(w http.ResponseWriter, r *http.Request, _ contas.Usuario, l contas.Acesso) error {
	lista, err := s.Promocoes.Listar(r.Context(), l.ID)
	if err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, lista)
	return nil
}

func (s *Servidor) categoriasParaPromocao(w http.ResponseWriter, r *http.Request, _ contas.Usuario, l contas.Acesso) error {
	lista, err := s.Promocoes.Categorias(r.Context(), l.ID)
	if err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, lista)
	return nil
}

func (s *Servidor) produtosParaPromocao(w http.ResponseWriter, r *http.Request, _ contas.Usuario, l contas.Acesso) error {
	lista, err := s.Promocoes.Produtos(r.Context(), l.ID, r.URL.Query().Get("busca"))
	if err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, lista)
	return nil
}

func (s *Servidor) criarPromocao(w http.ResponseWriter, r *http.Request, u contas.Usuario, l contas.Acesso) error {
	var c promocoes.Campos
	if err := ler(w, r, &c); err != nil {
		return err
	}
	id, err := s.Promocoes.Criar(r.Context(), u.ID, l.ID, c)
	return criado(w, id, err)
}

func (s *Servidor) mudarPromocao(w http.ResponseWriter, r *http.Request, u contas.Usuario, l contas.Acesso) error {
	var c promocoes.Campos
	if err := ler(w, r, &c); err != nil {
		return err
	}
	return feito(w, s.Promocoes.Mudar(r.Context(), u.ID, l.ID, r.PathValue("id"), c))
}

func (s *Servidor) ligarPromocao(w http.ResponseWriter, r *http.Request, u contas.Usuario, l contas.Acesso) error {
	var m struct {
		Ativa *bool `json:"ativa"`
	}
	if err := ler(w, r, &m); err != nil {
		return err
	}
	if m.Ativa == nil {
		return regras.Recusa("Diga se a promoção fica ligada.")
	}
	return feito(w, s.Promocoes.Ligar(r.Context(), u.ID, l.ID, r.PathValue("id"), *m.Ativa))
}

func (s *Servidor) excluirPromocao(w http.ResponseWriter, r *http.Request, u contas.Usuario, l contas.Acesso) error {
	return feito(w, s.Promocoes.Excluir(r.Context(), u.ID, l.ID, r.PathValue("id")))
}
