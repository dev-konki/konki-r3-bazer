package server

import (
	"net/http"
	"strconv"

	"konkilojaslocais/backend/internal/campanhas"
	"konkilojaslocais/backend/internal/contas"
	"konkilojaslocais/backend/internal/regras"
)

func (s *Servidor) listarCampanhas(w http.ResponseWriter, r *http.Request, _ contas.Usuario, l contas.Acesso) error {
	lista, err := s.Campanhas.Listar(r.Context(), l.ID)
	if err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, lista)
	return nil
}

func (s *Servidor) consultarCampanhas(w http.ResponseWriter, r *http.Request, _ contas.Usuario) error {
	lista, err := s.Campanhas.Consultar(r.Context())
	if err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, lista)
	return nil
}

func (s *Servidor) indicarProdutos(w http.ResponseWriter, r *http.Request, u contas.Usuario, l contas.Acesso) error {
	var m struct {
		Produtos *[]string `json:"produtos"` // vazia, a loja não participa
	}
	if err := ler(w, r, &m); err != nil {
		return err
	}
	if m.Produtos == nil {
		return regras.Recusa("Diga quais produtos entram na campanha.")
	}
	return feito(w, s.Campanhas.Indicar(r.Context(), u.ID, l.ID, r.PathValue("id"), *m.Produtos))
}

func (s *Servidor) criarCampanha(w http.ResponseWriter, r *http.Request, u contas.Usuario, loja string) error {
	var c campanhas.Campos
	if err := ler(w, r, &c); err != nil {
		return err
	}
	id, err := s.Campanhas.Criar(r.Context(), u.ID, loja, c)
	return criado(w, id, err)
}

func (s *Servidor) mudarCampanha(w http.ResponseWriter, r *http.Request, u contas.Usuario, loja string) error {
	var c campanhas.Campos
	if err := ler(w, r, &c); err != nil {
		return err
	}
	return feito(w, s.Campanhas.Mudar(r.Context(), u.ID, loja, r.PathValue("id"), c))
}

func (s *Servidor) ligarCampanha(w http.ResponseWriter, r *http.Request, u contas.Usuario, loja string) error {
	var m struct {
		Ativa *bool `json:"ativa"`
	}
	if err := ler(w, r, &m); err != nil {
		return err
	}
	if m.Ativa == nil {
		return regras.Recusa("Diga se a campanha fica ligada.")
	}
	return feito(w, s.Campanhas.Ligar(r.Context(), u.ID, loja, r.PathValue("id"), *m.Ativa))
}

func (s *Servidor) excluirCampanha(w http.ResponseWriter, r *http.Request, u contas.Usuario, loja string) error {
	return feito(w, s.Campanhas.Excluir(r.Context(), u.ID, loja, r.PathValue("id")))
}

// campanhaNaVitrine atende as do site e as das lojas: nas do site, a loja vem vazia.
func (s *Servidor) campanhaNaVitrine(r *http.Request) (any, error) {
	pagina, _ := strconv.Atoi(r.URL.Query().Get("pagina"))
	return s.Vitrine.Campanha(r.Context(), r.PathValue("loja"), r.PathValue("campanha"), pagina)
}
