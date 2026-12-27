package server

import (
	"crypto/subtle"
	"net/http"

	"konkilojaslocais/backend/internal/registros"
)

// gravarRegistros recebe os acessos anotados pelo site, o único que vê o IP de quem visita.
// A chave é só dele: sem ela, qualquer um que alcançasse a API poderia inventar acessos.
func (s *Servidor) gravarRegistros(w http.ResponseWriter, r *http.Request) {
	if s.ChaveDoSite == "" || subtle.ConstantTimeCompare([]byte(r.Header.Get("X-Chave-Do-Site")), []byte(s.ChaveDoSite)) != 1 {
		responderErro(w, http.StatusForbidden, "Você não tem permissão para isso.")
		return
	}
	var lista []registros.Acesso
	err := ler(w, r, &lista)
	if err == nil {
		err = s.Registros.Gravar(r.Context(), lista)
	}
	if err = feito(w, err); err != nil {
		tratar(w, r, err)
	}
}
