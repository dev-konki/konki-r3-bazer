package server

import (
	"net/http"

	"konkilojaslocais/backend/internal/catalogo"
	"konkilojaslocais/backend/internal/contas"
)

func (s *Servidor) listarCategorias(w http.ResponseWriter, r *http.Request, _ contas.Usuario) error {
	lista, err := s.Catalogo.Listar(r.Context())
	if err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, lista)
	return nil
}

type comNome struct {
	Nome string `json:"nome"`
}

func (s *Servidor) criarCategoria(w http.ResponseWriter, r *http.Request, u contas.Usuario) error {
	var d comNome
	if err := ler(w, r, &d); err != nil {
		return err
	}
	id, err := s.Catalogo.CriarCategoria(r.Context(), u.ID, d.Nome)
	return criado(w, id, err)
}

func (s *Servidor) criarSubcategoria(w http.ResponseWriter, r *http.Request, u contas.Usuario) error {
	var d comNome
	if err := ler(w, r, &d); err != nil {
		return err
	}
	id, err := s.Catalogo.CriarSubcategoria(r.Context(), u.ID, r.PathValue("id"), d.Nome)
	return criado(w, id, err)
}

func (s *Servidor) mudarCategoria(w http.ResponseWriter, r *http.Request, u contas.Usuario) error {
	var d catalogo.MudancaCategoria
	if err := ler(w, r, &d); err != nil {
		return err
	}
	return feito(w, s.Catalogo.MudarCategoria(r.Context(), u.ID, r.PathValue("id"), d))
}

func (s *Servidor) mudarSubcategoria(w http.ResponseWriter, r *http.Request, u contas.Usuario) error {
	var d catalogo.MudancaSubcategoria
	if err := ler(w, r, &d); err != nil {
		return err
	}
	return feito(w, s.Catalogo.MudarSubcategoria(r.Context(), u.ID, r.PathValue("id"), d))
}

func (s *Servidor) ordenarCategorias(w http.ResponseWriter, r *http.Request, u contas.Usuario) error {
	var d struct {
		IDs []string `json:"ids"`
	}
	if err := ler(w, r, &d); err != nil {
		return err
	}
	return feito(w, s.Catalogo.OrdenarCategorias(r.Context(), u.ID, d.IDs))
}

func (s *Servidor) excluirCategoria(w http.ResponseWriter, r *http.Request, u contas.Usuario) error {
	return feito(w, s.Catalogo.ExcluirCategoria(r.Context(), u.ID, r.PathValue("id")))
}

func (s *Servidor) excluirSubcategoria(w http.ResponseWriter, r *http.Request, u contas.Usuario) error {
	return feito(w, s.Catalogo.ExcluirSubcategoria(r.Context(), u.ID, r.PathValue("id")))
}

// criado responde com o id do que foi criado, e feito, sem corpo. Se houve erro, só o repassam.
func criado(w http.ResponseWriter, id string, err error) error {
	if err == nil {
		writeJSON(w, http.StatusCreated, map[string]string{"id": id})
	}
	return err
}

func feito(w http.ResponseWriter, err error) error {
	if err == nil {
		w.WriteHeader(http.StatusNoContent)
	}
	return err
}
