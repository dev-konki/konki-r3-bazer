package server

import (
	"net/http"
	"strconv"

	"konkilojaslocais/backend/internal/contas"
	"konkilojaslocais/backend/internal/imagens"
	"konkilojaslocais/backend/internal/produtos"
)

func (s *Servidor) listarProdutos(w http.ResponseWriter, r *http.Request, _ contas.Usuario, l contas.Acesso) error {
	q := r.URL.Query()
	pagina, _ := strconv.Atoi(q.Get("pagina"))
	lista, err := s.Produtos.Listar(r.Context(), l.ID, produtos.Filtro{Busca: q.Get("busca"), Situacao: q.Get("situacao"), Pagina: pagina})
	if err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, lista)
	return nil
}

func (s *Servidor) verProduto(w http.ResponseWriter, r *http.Request, _ contas.Usuario, l contas.Acesso) error {
	p, err := s.Produtos.Ver(r.Context(), l.ID, r.PathValue("id"))
	if err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, p)
	return nil
}

func (s *Servidor) criarProduto(w http.ResponseWriter, r *http.Request, u contas.Usuario, l contas.Acesso) error {
	var c produtos.Campos
	if err := ler(w, r, &c); err != nil {
		return err
	}
	id, err := s.Produtos.Criar(r.Context(), u.ID, l.ID, c)
	return criado(w, id, err)
}

func (s *Servidor) mudarProduto(w http.ResponseWriter, r *http.Request, u contas.Usuario, l contas.Acesso) error {
	var c produtos.Campos
	if err := ler(w, r, &c); err != nil {
		return err
	}
	return feito(w, s.Produtos.Mudar(r.Context(), u.ID, l.ID, r.PathValue("id"), c))
}

func (s *Servidor) excluirProduto(w http.ResponseWriter, r *http.Request, u contas.Usuario, l contas.Acesso) error {
	fotos, err := s.Produtos.Excluir(r.Context(), u.ID, l.ID, r.PathValue("id"), l.Pode(contas.PublicarProdutos))
	if err != nil {
		return err
	}
	for _, f := range fotos {
		s.Imagens.Apagar(r.Context(), f.Arquivo, imagens.Foto)
	}
	return feito(w, nil)
}

func (s *Servidor) tagsDaLoja(w http.ResponseWriter, r *http.Request, _ contas.Usuario, l contas.Acesso) error {
	tags, err := s.Produtos.Tags(r.Context(), l.ID)
	if err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, tags)
	return nil
}

// categoriasParaLojas não conta os produtos: o total é do site inteiro e só interessa à plataforma.
func (s *Servidor) categoriasParaLojas(w http.ResponseWriter, r *http.Request, _ contas.Usuario) error {
	lista, err := s.Catalogo.Listar(r.Context())
	if err != nil {
		return err
	}
	type item struct {
		ID   string `json:"id"`
		Nome string `json:"nome"`
	}
	type categoria struct {
		item
		Ativa         bool   `json:"ativa"`
		Subcategorias []item `json:"subcategorias"`
	}
	resposta := make([]categoria, len(lista))
	for i, c := range lista {
		resposta[i] = categoria{item{c.ID, c.Nome}, c.Ativa, make([]item, len(c.Subcategorias))}
		for j, sub := range c.Subcategorias {
			resposta[i].Subcategorias[j] = item{sub.ID, sub.Nome}
		}
	}
	writeJSON(w, http.StatusOK, resposta)
	return nil
}
