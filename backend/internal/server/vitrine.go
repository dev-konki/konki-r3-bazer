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
	q := r.URL.Query()
	pagina, _ := strconv.Atoi(q.Get("pagina"))
	return s.Vitrine.Produtos(r.Context(), r.PathValue("loja"), vitrine.Filtro{Categoria: q.Get("categoria"), Sub: q.Get("sub"), Pagina: pagina})
}

func (s *Servidor) produtoNaVitrine(r *http.Request) (any, error) {
	return s.Vitrine.Produto(r.Context(), r.PathValue("loja"), r.PathValue("produto"))
}
