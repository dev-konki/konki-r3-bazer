package server

import (
	"errors"
	"io"
	"log/slog"
	"net/http"
	"time"

	"konkilojaslocais/backend/internal/contas"
	"konkilojaslocais/backend/internal/pagamentos"
	"konkilojaslocais/backend/internal/regras"
)

func (s *Servidor) abrirPagamento(w http.ResponseWriter, r *http.Request, _ contas.Usuario, l contas.Acesso) error {
	link, err := s.Pagamentos.Abrir(r.Context(), l.ID, r.PathValue("id"))
	if err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, map[string]string{"link": link})
	return nil
}

// conferirPagamento é o que a tela chama quando a loja volta do pagamento. Com o gateway fora do ar, resta esperar o aviso.
func (s *Servidor) conferirPagamento(w http.ResponseWriter, r *http.Request, _ contas.Usuario, l contas.Acesso) error {
	err := s.Pagamentos.Conferir(r.Context(), l.ID, r.PathValue("id"), 10*time.Second)
	if err != nil && !errors.Is(err, regras.ErrNaoEncontrado) {
		slog.Warn("conferir pagamento", "fatura", r.PathValue("id"), "error", err)
		err = nil
	}
	return feito(w, err)
}

// avisoDePagamento é pública: quem confere a origem é o pacote do gateway.
// Só o 200 conta como entregue para o Asaas. Qualquer outra resposta faz ele repetir e, depois de 15 seguidas, parar de avisar.
func (s *Servidor) avisoDePagamento(w http.ResponseWriter, r *http.Request) {
	corpo, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 64<<10))
	if err != nil {
		responderErro(w, http.StatusRequestEntityTooLarge, "O aviso é grande demais.")
		return
	}
	switch err := s.Pagamentos.Receber(r.Context(), r.PathValue("gateway"), r.Header, corpo); {
	case errors.Is(err, pagamentos.ErrAvisoRecusado):
		slog.Warn("aviso de pagamento recusado", "gateway", r.PathValue("gateway"))
		responderErro(w, http.StatusUnauthorized, "Aviso recusado.")
	case err != nil:
		tratar(w, r, err)
	default:
		writeJSON(w, http.StatusOK, map[string]bool{"recebido": true})
	}
}

func (s *Servidor) listarPendencias(w http.ResponseWriter, r *http.Request, _ contas.Usuario) error {
	lista, err := s.Pagamentos.Pendencias(r.Context())
	if err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, lista)
	return nil
}

func (s *Servidor) resolverPendencia(w http.ResponseWriter, r *http.Request, u contas.Usuario) error {
	return feito(w, s.Pagamentos.Resolver(r.Context(), u.ID, r.PathValue("id")))
}

func (s *Servidor) verPagamentoOnline(w http.ResponseWriter, _ *http.Request, _ contas.Usuario) error {
	writeJSON(w, http.StatusOK, map[string]any{"online": s.Pagamentos.Estado()})
	return nil
}
