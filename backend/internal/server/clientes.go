package server

import (
	"errors"
	"net/http"
	"strconv"

	"konkilojaslocais/backend/internal/clientes"
	"konkilojaslocais/backend/internal/contas"
	"konkilojaslocais/backend/internal/regras"
	"konkilojaslocais/backend/internal/termos"
)

type comCliente func(w http.ResponseWriter, r *http.Request, i contas.Identidade, c clientes.Cliente) error

// doCliente exige um cliente com a conta liberada. Lojistas e administradores não passam por aqui.
func (s *Servidor) doCliente(fn comCliente) http.HandlerFunc {
	return s.comToken(func(w http.ResponseWriter, r *http.Request, i contas.Identidade, _ string) error {
		c, err := s.Clientes.Cliente(r.Context(), i)
		if errors.Is(err, regras.ErrNaoEncontrado) {
			responderErro(w, http.StatusForbidden, "Esta conta de cliente não existe. Saia e entre de novo.")
			return nil
		}
		if err != nil {
			return err
		}
		return fn(w, r, i, c)
	})
}

// doClienteComTermos exige também o aceite da versão atual. Ver os próprios dados e excluir a conta não dependem dele.
func (s *Servidor) doClienteComTermos(fn comCliente) http.HandlerFunc {
	return s.doCliente(func(w http.ResponseWriter, r *http.Request, i contas.Identidade, c clientes.Cliente) error {
		if !c.AceitouTermos {
			return termos.ErrNaoAceitos
		}
		return fn(w, r, i, c)
	})
}

// entrarComoCliente é chamada pelo site logo depois do login.
func (s *Servidor) entrarComoCliente(w http.ResponseWriter, r *http.Request, i contas.Identidade, token string) error {
	c, err := s.Clientes.Entrar(r.Context(), i, token)
	if err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, c)
	return nil
}

func (s *Servidor) verCliente(w http.ResponseWriter, _ *http.Request, _ contas.Identidade, c clientes.Cliente) error {
	writeJSON(w, http.StatusOK, c)
	return nil
}

func (s *Servidor) excluirContaDeCliente(w http.ResponseWriter, r *http.Request, _ contas.Identidade, c clientes.Cliente) error {
	return feito(w, s.Clientes.ExcluirConta(r.Context(), c))
}

func (s *Servidor) listarClientes(w http.ResponseWriter, r *http.Request, _ contas.Usuario) error {
	pagina, _ := strconv.Atoi(r.URL.Query().Get("pagina"))
	p, err := s.Clientes.Listar(r.Context(), r.URL.Query().Get("busca"), pagina)
	if err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, p)
	return nil
}

func (s *Servidor) excluirCliente(w http.ResponseWriter, r *http.Request, u contas.Usuario) error {
	return feito(w, s.Clientes.Excluir(r.Context(), u.ID, r.PathValue("id")))
}

func (s *Servidor) bloquearCliente(w http.ResponseWriter, r *http.Request, u contas.Usuario) error {
	var m struct {
		Bloqueado *bool `json:"bloqueado"`
	}
	if err := ler(w, r, &m); err != nil {
		return err
	}
	if m.Bloqueado == nil {
		return regras.Recusa("Diga se o cliente fica bloqueado.")
	}
	return feito(w, s.Clientes.Bloquear(r.Context(), u.ID, r.PathValue("id"), *m.Bloqueado))
}
