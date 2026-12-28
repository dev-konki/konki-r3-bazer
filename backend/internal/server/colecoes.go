package server

import (
	"net/http"
	"strconv"

	"konkilojaslocais/backend/internal/colecoes"
	"konkilojaslocais/backend/internal/contas"
	"konkilojaslocais/backend/internal/regras"
)

func (s *Servidor) listarColecoes(w http.ResponseWriter, r *http.Request, _ contas.Usuario, l contas.Acesso) error {
	lista, err := s.Colecoes.Listar(r.Context(), l.ID)
	if err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, lista)
	return nil
}

func (s *Servidor) criarColecao(w http.ResponseWriter, r *http.Request, u contas.Usuario, l contas.Acesso) error {
	var c colecoes.Campos
	if err := ler(w, r, &c); err != nil {
		return err
	}
	id, err := s.Colecoes.Criar(r.Context(), u.ID, l.ID, c)
	return criado(w, id, err)
}

func (s *Servidor) mudarColecao(w http.ResponseWriter, r *http.Request, u contas.Usuario, l contas.Acesso) error {
	var c colecoes.Campos
	if err := ler(w, r, &c); err != nil {
		return err
	}
	return feito(w, s.Colecoes.Mudar(r.Context(), u.ID, l.ID, r.PathValue("id"), c))
}

func (s *Servidor) mostrarColecao(w http.ResponseWriter, r *http.Request, u contas.Usuario, l contas.Acesso) error {
	var m struct {
		Publica *bool `json:"publica"`
	}
	if err := ler(w, r, &m); err != nil {
		return err
	}
	if m.Publica == nil {
		return regras.Recusa("Diga se a coleção aparece na loja.")
	}
	return feito(w, s.Colecoes.Mostrar(r.Context(), u.ID, l.ID, r.PathValue("id"), *m.Publica))
}

func (s *Servidor) excluirColecao(w http.ResponseWriter, r *http.Request, u contas.Usuario, l contas.Acesso) error {
	return feito(w, s.Colecoes.Excluir(r.Context(), u.ID, l.ID, r.PathValue("id")))
}

func (s *Servidor) colecaoNaVitrine(r *http.Request) (any, error) {
	pagina, _ := strconv.Atoi(r.URL.Query().Get("pagina"))
	return s.Vitrine.Colecao(r.Context(), r.PathValue("loja"), r.PathValue("colecao"), pagina)
}
