package server

import (
	"net/http"
	"strconv"

	"konkilojaslocais/backend/internal/contas"
	"konkilojaslocais/backend/internal/moderacao"
)

// denunciar é pública: quem avisa de um problema não precisa de conta.
func (s *Servidor) denunciar(w http.ResponseWriter, r *http.Request) {
	var d moderacao.NovaDenuncia
	err := ler(w, r, &d)
	if err == nil {
		err = s.Moderacao.Denunciar(r.Context(), d)
	}
	if err = feito(w, err); err != nil {
		tratar(w, r, err)
	}
}

func (s *Servidor) contarCasos(w http.ResponseWriter, r *http.Request, u contas.Usuario) error {
	n, err := s.Moderacao.Contar(r.Context(), u)
	return responder(w, http.StatusOK, n, err)
}

func (s *Servidor) listarColegas(w http.ResponseWriter, r *http.Request, _ contas.Usuario) error {
	lista, err := s.Moderacao.Colegas(r.Context(), r.PathValue("id"))
	return responder(w, http.StatusOK, lista, err)
}

func (s *Servidor) listarCasos(w http.ResponseWriter, r *http.Request, u contas.Usuario) error {
	q := r.URL.Query()
	pagina, _ := strconv.Atoi(q.Get("pagina"))
	p, err := s.Moderacao.Listar(r.Context(), u, moderacao.Filtro{
		Lista: q.Get("lista"), Motivo: q.Get("motivo"), Decisao: q.Get("decisao"), Busca: q.Get("busca"), Pagina: pagina,
	})
	return responder(w, http.StatusOK, p, err)
}

func (s *Servidor) verCaso(w http.ResponseWriter, r *http.Request, u contas.Usuario) error {
	c, err := s.Moderacao.Ver(r.Context(), u, r.PathValue("id"))
	return responder(w, http.StatusOK, c, err)
}

func (s *Servidor) abrirCaso(w http.ResponseWriter, r *http.Request, u contas.Usuario) error {
	var d moderacao.NovoCaso
	if err := ler(w, r, &d); err != nil {
		return err
	}
	id, err := s.Moderacao.Abrir(r.Context(), u, d)
	return responder(w, http.StatusCreated, map[string]string{"id": id}, err)
}

func (s *Servidor) agirNoCaso(w http.ResponseWriter, r *http.Request, u contas.Usuario) error {
	var a moderacao.Acao
	if err := ler(w, r, &a); err != nil {
		return err
	}
	return feito(w, s.Moderacao.Agir(r.Context(), u, r.PathValue("id"), a))
}

func (s *Servidor) produtosParaConferir(w http.ResponseWriter, r *http.Request, u contas.Usuario) error {
	p, err := s.Moderacao.ParaConferir(r.Context(), u)
	return responder(w, http.StatusOK, p, err)
}

func (s *Servidor) conferirProdutos(w http.ResponseWriter, r *http.Request, u contas.Usuario) error {
	var d struct {
		Produtos []moderacao.Visto `json:"produtos"`
	}
	if err := ler(w, r, &d); err != nil {
		return err
	}
	n, err := s.Moderacao.Conferir(r.Context(), u, d.Produtos)
	return responder(w, http.StatusOK, map[string]int{"conferidos": n}, err)
}

func (s *Servidor) listarModeradores(w http.ResponseWriter, r *http.Request, _ contas.Usuario) error {
	lista, err := s.Moderacao.Equipe(r.Context())
	return responder(w, http.StatusOK, lista, err)
}

type moderadorConvidado struct {
	contas.Pessoa
	// Falso se o e-mail falhou. A pessoa já tem o acesso, e o convite pode ser reenviado.
	ConviteEnviado bool `json:"conviteEnviado"`
}

func (s *Servidor) adicionarModerador(w http.ResponseWriter, r *http.Request, u contas.Usuario) error {
	var d struct {
		Nome  string `json:"nome"`
		Email string `json:"email"`
	}
	if err := ler(w, r, &d); err != nil {
		return err
	}
	p, err := s.Moderacao.Adicionar(r.Context(), u.ID, d.Nome, d.Email)
	if err != nil {
		return err
	}
	return responder(w, http.StatusCreated, moderadorConvidado{p, s.enviarConvite(r, p)}, nil)
}

func (s *Servidor) reenviarConviteModerador(w http.ResponseWriter, r *http.Request, u contas.Usuario) error {
	p, err := s.Moderacao.ReenviarConvite(r.Context(), u.ID, r.PathValue("id"))
	if err != nil {
		return err
	}
	return responder(w, http.StatusOK, moderadorConvidado{p, s.enviarConvite(r, p)}, nil)
}

func (s *Servidor) removerModerador(w http.ResponseWriter, r *http.Request, u contas.Usuario) error {
	return feito(w, s.Moderacao.Remover(r.Context(), u.ID, r.PathValue("id")))
}

func (s *Servidor) casosDaLoja(w http.ResponseWriter, r *http.Request, _ contas.Usuario, l contas.Acesso) error {
	lista, err := s.Moderacao.DaLoja(r.Context(), l)
	return responder(w, http.StatusOK, lista, err)
}

func (s *Servidor) responderCaso(w http.ResponseWriter, r *http.Request, u contas.Usuario, l contas.Acesso) error {
	var d struct {
		Texto string `json:"texto"`
	}
	if err := ler(w, r, &d); err != nil {
		return err
	}
	return feito(w, s.Moderacao.Responder(r.Context(), u, l, r.PathValue("id"), d.Texto))
}

func responder(w http.ResponseWriter, status int, corpo any, err error) error {
	if err == nil {
		writeJSON(w, status, corpo)
	}
	return err
}
