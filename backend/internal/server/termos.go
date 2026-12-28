package server

import (
	"net/http"

	"konkilojaslocais/backend/internal/clientes"
	"konkilojaslocais/backend/internal/contas"
)

// A versão vem da página, para o aceite ser do texto que a pessoa leu.
func versaoLida(w http.ResponseWriter, r *http.Request) (string, error) {
	var d struct {
		Versao string `json:"versao"`
	}
	err := ler(w, r, &d)
	return d.Versao, err
}

func (s *Servidor) aceitarComoLojista(w http.ResponseWriter, r *http.Request, u contas.Usuario) error {
	versao, err := versaoLida(w, r)
	if err != nil {
		return err
	}
	return feito(w, s.Contas.AceitarTermos(r.Context(), u.ID, versao))
}

func (s *Servidor) aceitarComoCliente(w http.ResponseWriter, r *http.Request, _ contas.Identidade, c clientes.Cliente) error {
	versao, err := versaoLida(w, r)
	if err != nil {
		return err
	}
	return feito(w, s.Clientes.AceitarTermos(r.Context(), c.ID, versao))
}
