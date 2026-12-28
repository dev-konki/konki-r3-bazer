package server

import (
	"net/http"

	"konkilojaslocais/backend/internal/contas"
	"konkilojaslocais/backend/internal/cupons"
	"konkilojaslocais/backend/internal/regras"
)

// Toda a equipe vê os cupons, confere e registra o uso. Só quem tem a permissão cria e responde aos da plataforma.

func (s *Servidor) listarCupons(w http.ResponseWriter, r *http.Request, _ contas.Usuario, l contas.Acesso) error {
	lista, err := s.Cupons.Listar(r.Context(), l.ID)
	if err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, lista)
	return nil
}

func (s *Servidor) conferirCupom(w http.ResponseWriter, r *http.Request, _ contas.Usuario, l contas.Acesso) error {
	var p cupons.Pedido
	if err := ler(w, r, &p); err != nil {
		return err
	}
	c, err := s.Cupons.ConferirUso(r.Context(), l.ID, p)
	if err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, c)
	return nil
}

func (s *Servidor) usarCupom(w http.ResponseWriter, r *http.Request, u contas.Usuario, l contas.Acesso) error {
	var p cupons.Pedido
	if err := ler(w, r, &p); err != nil {
		return err
	}
	c, err := s.Cupons.RegistrarUso(r.Context(), u.ID, l.ID, p)
	if err != nil {
		return err
	}
	writeJSON(w, http.StatusCreated, c)
	return nil
}

func (s *Servidor) responderCupom(w http.ResponseWriter, r *http.Request, u contas.Usuario, l contas.Acesso) error {
	var m struct {
		Aceita *bool `json:"aceita"`
	}
	if err := ler(w, r, &m); err != nil {
		return err
	}
	if m.Aceita == nil {
		return regras.Recusa("Diga se a loja aceita o cupom.")
	}
	return feito(w, s.Cupons.Responder(r.Context(), u.ID, l.ID, r.PathValue("id"), *m.Aceita))
}

func (s *Servidor) descontosDasLojas(w http.ResponseWriter, r *http.Request, _ contas.Usuario) error {
	lista, err := s.Descontos.DasLojas(r.Context())
	if err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, lista)
	return nil
}

func (s *Servidor) cuponsDaPlataforma(w http.ResponseWriter, r *http.Request, _ contas.Usuario) error {
	lista, err := s.Cupons.ListarDaPlataforma(r.Context())
	if err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, lista)
	return nil
}

// daLojaOuDaPlataforma liga a mesma função às duas rotas. Na da plataforma, a loja vai vazia.
type daLojaOuDaPlataforma func(w http.ResponseWriter, r *http.Request, u contas.Usuario, loja string) error

func (s *Servidor) cuponsNasRotas(mux *http.ServeMux, metodo, resto string, fn daLojaOuDaPlataforma) {
	mux.HandleFunc(metodo+" /lojas/{loja}/cupons"+resto, s.naLoja(contas.GerenciarDescontos,
		func(w http.ResponseWriter, r *http.Request, u contas.Usuario, l contas.Acesso) error {
			return fn(w, r, u, l.ID)
		}))
	mux.HandleFunc(metodo+" /admin/cupons"+resto, s.naPlataforma(
		func(w http.ResponseWriter, r *http.Request, u contas.Usuario) error { return fn(w, r, u, "") }))
}

func (s *Servidor) criarCupom(w http.ResponseWriter, r *http.Request, u contas.Usuario, loja string) error {
	var c cupons.Campos
	if err := ler(w, r, &c); err != nil {
		return err
	}
	id, err := s.Cupons.Criar(r.Context(), u.ID, loja, c)
	return criado(w, id, err)
}

func (s *Servidor) mudarCupom(w http.ResponseWriter, r *http.Request, u contas.Usuario, loja string) error {
	var c cupons.Campos
	if err := ler(w, r, &c); err != nil {
		return err
	}
	return feito(w, s.Cupons.Mudar(r.Context(), u.ID, loja, r.PathValue("id"), c))
}

func (s *Servidor) ligarCupom(w http.ResponseWriter, r *http.Request, u contas.Usuario, loja string) error {
	var m struct {
		Ativa *bool `json:"ativa"`
	}
	if err := ler(w, r, &m); err != nil {
		return err
	}
	if m.Ativa == nil {
		return regras.Recusa("Diga se o cupom fica ligado.")
	}
	return feito(w, s.Cupons.Ligar(r.Context(), u.ID, loja, r.PathValue("id"), *m.Ativa))
}

func (s *Servidor) excluirCupom(w http.ResponseWriter, r *http.Request, u contas.Usuario, loja string) error {
	return feito(w, s.Cupons.Excluir(r.Context(), u.ID, loja, r.PathValue("id")))
}
