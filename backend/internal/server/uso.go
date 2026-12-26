package server

import (
	"net/http"

	"konkilojaslocais/backend/internal/contas"
	"konkilojaslocais/backend/internal/licencas"
)

// minhasLojas mostra o uso das lojas que a pessoa acessa. O preço é só para quem edita a loja.
func (s *Servidor) minhasLojas(w http.ResponseWriter, r *http.Request, u contas.Usuario) error {
	ids := make([]string, len(u.Lojas))
	for i, l := range u.Lojas {
		ids[i] = l.ID
	}
	usos, err := s.Licencas.Usos(r.Context(), ids)
	if err != nil {
		return err
	}
	type licenca struct {
		*licencas.Licenca
		PrecoCentavos *int64 `json:"precoCentavos,omitempty"`
	}
	type uso struct {
		licencas.Uso
		Atual   *licenca `json:"atual"`
		Proxima *licenca `json:"proxima"`
	}
	resposta := make([]uso, len(usos))
	for i, x := range usos {
		acesso, err := u.Loja(x.ID)
		if err != nil {
			return err
		}
		mostrar := func(l *licencas.Licenca) *licenca {
			if l == nil {
				return nil
			}
			r := &licenca{Licenca: l}
			if acesso.Pode(contas.EditarLoja) {
				r.PrecoCentavos = &l.PrecoCentavos
			}
			return r
		}
		resposta[i] = uso{x, mostrar(x.Atual), mostrar(x.Proxima)}
	}
	writeJSON(w, http.StatusOK, resposta)
	return nil
}

func (s *Servidor) licencasDaLoja(w http.ResponseWriter, r *http.Request, _ contas.Usuario, l contas.Acesso) error {
	lista, err := s.Licencas.Historico(r.Context(), l.ID)
	if err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, lista)
	return nil
}
