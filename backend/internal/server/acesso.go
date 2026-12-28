package server

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strings"

	"konkilojaslocais/backend/internal/clientes"
	"konkilojaslocais/backend/internal/contas"
	"konkilojaslocais/backend/internal/regras"
	"konkilojaslocais/backend/internal/termos"
)

type (
	comUsuario func(w http.ResponseWriter, r *http.Request, u contas.Usuario) error
	comLoja    func(w http.ResponseWriter, r *http.Request, u contas.Usuario, l contas.Acesso) error
)

// comToken exige um token válido, sem dizer ainda o que a pessoa pode.
func (s *Servidor) comToken(fn func(w http.ResponseWriter, r *http.Request, i contas.Identidade, token string) error) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		token, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
		if !ok {
			responderErro(w, http.StatusUnauthorized, "Entre para continuar.")
			return
		}
		identidade, err := s.Tokens.Verificar(r.Context(), token)
		if err != nil {
			slog.Info("token recusado", "error", err)
			responderErro(w, http.StatusUnauthorized, "Entre para continuar.")
			return
		}
		if err := fn(w, r, identidade, token); err != nil {
			tratar(w, r, err)
		}
	}
}

// autenticado exige um token válido de alguém cadastrado e ativo.
func (s *Servidor) autenticado(fn comUsuario) http.HandlerFunc {
	return s.comToken(func(w http.ResponseWriter, r *http.Request, identidade contas.Identidade, _ string) error {
		u, err := s.Contas.Usuario(r.Context(), identidade)
		if errors.Is(err, regras.ErrNaoEncontrado) {
			responderErro(w, http.StatusForbidden, "Esta conta não tem acesso ao sistema.")
			return nil
		}
		if err != nil {
			return err
		}
		return fn(w, r, u)
	})
}

// naPlataforma exige quem administra a plataforma. Toda rota de /admin deve passar por aqui.
func (s *Servidor) naPlataforma(fn comUsuario) http.HandlerFunc {
	return s.autenticado(func(w http.ResponseWriter, r *http.Request, u contas.Usuario) error {
		if !u.AdminPlataforma {
			return regras.ErrSemPermissao
		}
		return fn(w, r, u)
	})
}

// naModeracao aceita quem modera e quem administra. O resto da administração continua fechado para quem só modera.
func (s *Servidor) naModeracao(fn comUsuario) http.HandlerFunc {
	return s.autenticado(func(w http.ResponseWriter, r *http.Request, u contas.Usuario) error {
		if !u.Modera() {
			return regras.ErrSemPermissao
		}
		return fn(w, r, u)
	})
}

// comTermos exige também o aceite da versão atual dos termos de uso.
func (s *Servidor) comTermos(fn comUsuario) http.HandlerFunc {
	return s.autenticado(func(w http.ResponseWriter, r *http.Request, u contas.Usuario) error {
		if !u.AceitouTermos {
			return termos.ErrNaoAceitos
		}
		return fn(w, r, u)
	})
}

// naLoja exige também o aceite dos termos e a permissão na loja da rota. Vazia, basta fazer parte da loja.
// Toda rota de loja deve passar por aqui: é o que separa os dados de uma loja dos de outra.
func (s *Servidor) naLoja(permissao string, fn comLoja) http.HandlerFunc {
	return s.comTermos(func(w http.ResponseWriter, r *http.Request, u contas.Usuario) error {
		l, err := u.Loja(r.PathValue("loja"))
		if err != nil {
			return err
		}
		if permissao != "" && !l.Pode(permissao) {
			return regras.ErrSemPermissao
		}
		return fn(w, r, u, l)
	})
}

func tratar(w http.ResponseWriter, r *http.Request, err error) {
	var recusa regras.Recusa
	switch {
	case errors.As(err, &recusa):
		responderErro(w, http.StatusUnprocessableEntity, recusa.Error())
	case errors.Is(err, regras.ErrNaoEncontrado):
		responderErro(w, http.StatusNotFound, "Não encontrado.")
	case errors.Is(err, clientes.ErrBloqueado):
		responderErro(w, http.StatusForbidden, "Esta conta está bloqueada. Fale com a plataforma.")
	case errors.Is(err, termos.ErrNaoAceitos):
		// O site reconhece "termos" e leva a pessoa à tela de aceite.
		writeJSON(w, http.StatusForbidden, map[string]any{"erro": "Aceite os termos de uso para continuar.", "termos": true})
	case errors.Is(err, regras.ErrSemPermissao):
		responderErro(w, http.StatusForbidden, "Você não tem permissão para isso.")
	default:
		slog.Error("requisição falhou", "metodo", r.Method, "caminho", r.URL.Path, "error", err)
		responderErro(w, http.StatusInternalServerError, "Algo deu errado. Tente de novo.")
	}
}

func responderErro(w http.ResponseWriter, status int, texto string) {
	writeJSON(w, status, map[string]string{"erro": texto})
}

func ler(w http.ResponseWriter, r *http.Request, destino any) error {
	d := json.NewDecoder(http.MaxBytesReader(w, r.Body, 64<<10))
	d.DisallowUnknownFields()
	if err := d.Decode(destino); err != nil {
		return regras.Recusa("Os dados enviados são inválidos.")
	}
	return nil
}
