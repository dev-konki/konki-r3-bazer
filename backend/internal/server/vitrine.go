package server

import (
	"net/http"
	"strconv"

	"konkilojaslocais/backend/internal/vitrine"
)

// publica atende quem não entrou.
func publica(fn func(r *http.Request) (any, error)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		resposta, err := fn(r)
		if err != nil {
			tratar(w, r, err)
			return
		}
		writeJSON(w, http.StatusOK, resposta)
	}
}

func (s *Servidor) lojaNaVitrine(r *http.Request) (any, error) {
	return s.Vitrine.Loja(r.Context(), r.PathValue("loja"))
}

func (s *Servidor) produtosNaVitrine(r *http.Request) (any, error) {
	return s.Vitrine.Produtos(r.Context(), r.PathValue("loja"), filtroDe(r))
}

// filtroDe ignora números inválidos: o endereço pode ter sido editado à mão.
func filtroDe(r *http.Request) vitrine.Filtro {
	q := r.URL.Query()
	pagina, _ := strconv.Atoi(q.Get("pagina"))
	minimo, _ := strconv.ParseInt(q.Get("min"), 10, 64)
	maximo, _ := strconv.ParseInt(q.Get("max"), 10, 64)
	return vitrine.Filtro{Texto: q.Get("q"), Loja: q.Get("loja"), Categoria: q.Get("categoria"), Sub: q.Get("sub"),
		Bairro: q.Get("bairro"), Tag: q.Get("tag"), Min: minimo, Max: maximo, Promocao: q.Get("promocao") == "1", Ordem: q.Get("ordem"), Pagina: pagina}
}

func (s *Servidor) inicioDaVitrine(r *http.Request) (any, error) {
	return s.Vitrine.Inicio(r.Context())
}

func (s *Servidor) buscarNaVitrine(r *http.Request) (any, error) {
	return s.Vitrine.Buscar(r.Context(), filtroDe(r))
}

func (s *Servidor) filtrosDaVitrine(r *http.Request) (any, error) {
	return s.Vitrine.Opcoes(r.Context())
}

func (s *Servidor) campanhasNaVitrine(r *http.Request) (any, error) {
	lista, err := s.Vitrine.CampanhasDoSite(r.Context())
	return map[string]any{"campanhas": lista}, err
}

func (s *Servidor) lojasNaVitrine(r *http.Request) (any, error) {
	return s.Vitrine.Lojas(r.Context())
}

func (s *Servidor) produtoNaVitrine(r *http.Request) (any, error) {
	return s.Vitrine.Produto(r.Context(), r.PathValue("loja"), r.PathValue("produto"))
}

func (s *Servidor) cupomNaVitrine(r *http.Request) (any, error) {
	return s.Vitrine.Cupom(r.Context(), r.PathValue("loja"), r.PathValue("produto"), r.URL.Query().Get("codigo"))
}
