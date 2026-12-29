package server

import (
	"net/http"
	"strconv"

	"konkilojaslocais/backend/internal/configuracoes"
	"konkilojaslocais/backend/internal/contas"
	"konkilojaslocais/backend/internal/faturas"
)

func (s *Servidor) listarFaturas(w http.ResponseWriter, r *http.Request, _ contas.Usuario) error {
	q := r.URL.Query()
	pagina, _ := strconv.Atoi(q.Get("pagina"))
	p, err := s.Faturas.Listar(r.Context(), faturas.Filtro{Situacao: q.Get("situacao"), Loja: q.Get("loja"), Pagina: pagina})
	if err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, p)
	return nil
}

func (s *Servidor) emitirFatura(w http.ResponseWriter, r *http.Request, u contas.Usuario) error {
	var d faturas.Pedido
	if err := ler(w, r, &d); err != nil {
		return err
	}
	id, err := s.Faturas.Emitir(r.Context(), u.ID, d)
	return criado(w, id, err)
}

func (s *Servidor) mudarFatura(w http.ResponseWriter, r *http.Request, u contas.Usuario) error {
	var d faturas.Mudanca
	if err := ler(w, r, &d); err != nil {
		return err
	}
	return feito(w, s.Faturas.Mudar(r.Context(), u.ID, r.PathValue("id"), d))
}

func (s *Servidor) pagarFatura(w http.ResponseWriter, r *http.Request, u contas.Usuario) error {
	var d faturas.Pagamento
	if err := ler(w, r, &d); err != nil {
		return err
	}
	return feito(w, s.Faturas.Pagar(r.Context(), u.ID, r.PathValue("id"), d))
}

func (s *Servidor) cancelarFatura(w http.ResponseWriter, r *http.Request, u contas.Usuario) error {
	return feito(w, s.Faturas.Cancelar(r.Context(), u.ID, r.PathValue("id")))
}

func (s *Servidor) faturasDaLoja(w http.ResponseWriter, r *http.Request, _ contas.Usuario, l contas.Acesso) error {
	lista, err := s.Faturas.DaLoja(r.Context(), l.ID)
	if err != nil {
		return err
	}
	c, err := s.Configuracoes.Cobranca(r.Context())
	if err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, map[string]any{"faturas": lista, "comoPagar": c.ComoPagar, "online": s.Pagamentos.Estado()})
	return nil
}

func (s *Servidor) verCobranca(w http.ResponseWriter, r *http.Request, _ contas.Usuario) error {
	c, err := s.Configuracoes.Cobranca(r.Context())
	if err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, c)
	return nil
}

func (s *Servidor) mudarCobranca(w http.ResponseWriter, r *http.Request, u contas.Usuario) error {
	var c configuracoes.Cobranca
	if err := ler(w, r, &c); err != nil {
		return err
	}
	return feito(w, s.Configuracoes.MudarCobranca(r.Context(), u.ID, c))
}
