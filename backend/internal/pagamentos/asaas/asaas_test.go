package asaas

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"konkilojaslocais/backend/internal/pagamentos"
)

const segredo = "segredo-dos-avisos-com-32-letras"

// falso responde o que o teste mandar e anota os pedidos, como "POST /payments {...}".
type falso struct {
	respostas map[string]string // por "MÉTODO /caminho"
	pedidos   []string
}

func novoFalso(t *testing.T, respostas map[string]string) (*falso, *Asaas) {
	t.Helper()
	f := &falso{respostas: respostas}
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		corpo, _ := io.ReadAll(r.Body)
		f.pedidos = append(f.pedidos, strings.TrimSpace(r.Method+" "+r.URL.RequestURI()+" "+string(corpo)))
		if r.Header.Get("access_token") != "$aact_hmlg_abc" || r.Header.Get("User-Agent") != "vitrine-de-lojas" {
			t.Errorf("cabeçalhos = %v", r.Header)
		}
		resposta, ok := f.respostas[r.Method+" "+r.URL.Path]
		if codigo, texto, erro := strings.Cut(resposta, "!"); ok && erro {
			var n int
			_, _ = fmt.Sscan(codigo, &n)
			w.WriteHeader(n)
			_, _ = io.WriteString(w, texto)
			return
		}
		if !ok {
			w.WriteHeader(404)
			return
		}
		_, _ = io.WriteString(w, resposta)
	}))
	t.Cleanup(s.Close)
	a, err := Novo("$aact_hmlg_abc", segredo, s.URL)
	if err != nil {
		t.Fatal(err)
	}
	return f, a
}

func TestAChaveDizOAmbiente(t *testing.T) {
	for chave, quer := range map[string]string{"$aact_prod_x": producao, "$aact_hmlg_x": testes} {
		a, err := Novo(chave, segredo, "")
		if err != nil || a.url != quer || a.Testes() != (quer == testes) || a.Nome() != "asaas" {
			t.Errorf("%s = %+v, %v", chave, a, err)
		}
	}
	// Sem as aspas simples no .env, o que vem depois do $ some.
	for _, chave := range []string{"", "_hmlg_x", "x"} {
		if _, err := Novo(chave, segredo, ""); err == nil || !strings.Contains(err.Error(), "aspas simples") {
			t.Errorf("chave %q = %v", chave, err)
		}
	}
}

var pedido = pagamentos.Pedido{Referencia: "ref-1", Descricao: "Fatura nº 7", ValorCentavos: 9905, Vencimento: "2026-12-31",
	Pagador: pagamentos.Pagador{Referencia: "loja-1", Nome: "Loja Ltda", CNPJ: "12345678000190"}}

const criada = `{"id":"pay_1","externalReference":"ref-1","invoiceUrl":"https://www.asaas.com/i/1","status":"PENDING","billingType":"UNDEFINED","value":99.05,"campoNovo":{"x":1}}`

func TestCriarComClienteNovo(t *testing.T) {
	f, a := novoFalso(t, map[string]string{"GET /customers": `{"data":[]}`, "POST /customers": `{"id":"cus_1"}`, "POST /payments": criada})
	c, err := a.Criar(t.Context(), pedido)
	if quer := (pagamentos.Cobranca{ID: "pay_1", Referencia: "ref-1", Link: "https://www.asaas.com/i/1", Situacao: pagamentos.Pendente}); err != nil || c != quer {
		t.Fatalf("Criar = %+v, %v", c, err)
	}
	if len(f.pedidos) != 3 || f.pedidos[0] != "GET /customers?limit=10&externalReference=loja-1" ||
		f.pedidos[1] != `POST /customers {"name":"Loja Ltda","cpfCnpj":"12345678000190","externalReference":"loja-1","notificationDisabled":true}` {
		t.Errorf("pedidos = %q", f.pedidos)
	}
	var enviado map[string]any
	d := json.NewDecoder(strings.NewReader(strings.TrimPrefix(f.pedidos[2], "POST /payments ")))
	d.UseNumber()
	if err := d.Decode(&enviado); err != nil {
		t.Fatal(err)
	}
	for campo, quer := range map[string]string{"customer": "cus_1", "billingType": "UNDEFINED", "value": "99.05", "dueDate": "2026-12-31", "externalReference": "ref-1", "description": "Fatura nº 7"} {
		if fmt.Sprint(enviado[campo]) != quer {
			t.Errorf("%s = %v, esperado %s", campo, enviado[campo], quer)
		}
	}
}

func TestCriarComClienteQueJaExiste(t *testing.T) {
	igual := `{"id":"cus_9","name":"Loja Ltda","cpfCnpj":"12345678000190","externalReference":"loja-1","notificationDisabled":true}`
	for nome, x := range map[string]struct{ lista, segundo string }{
		"igual":           {`{"data":[` + igual + `]}`, `POST /payments`},
		"mudou o CNPJ":    {`{"data":[` + strings.Replace(igual, "0190", "0270", 1) + `]}`, `PUT /customers/cus_9`},
		"com avisos":      {`{"data":[` + strings.Replace(igual, "true", "false", 1) + `]}`, `PUT /customers/cus_9`},
		"removido":        {`{"data":[` + strings.Replace(igual, "{", `{"deleted":true,`, 1) + `]}`, `POST /customers`},
		"de outra pessoa": {`{"data":[` + strings.Replace(igual, "loja-1", "loja-2", 1) + `]}`, `POST /customers`},
	} {
		f, a := novoFalso(t, map[string]string{"GET /customers": x.lista, "POST /customers": igual, "PUT /customers/cus_9": igual, "POST /payments": criada})
		if _, err := a.Criar(t.Context(), pedido); err != nil {
			t.Errorf("%s: %v", nome, err)
		}
		if !strings.HasPrefix(f.pedidos[1], x.segundo+" ") {
			t.Errorf("%s: pedidos = %q", nome, f.pedidos)
		}
	}
}

func TestErrosDoAsaas(t *testing.T) {
	_, a := novoFalso(t, map[string]string{
		"GET /customers": `400!{"errors":[{"code":"invalid_cpfCnpj","description":"O CPF/CNPJ informado é inválido."}]}`,
		"GET /payments":  `500!<html>`,
	})
	_, err := a.Criar(t.Context(), pedido)
	if err == nil || !strings.Contains(err.Error(), "O CPF/CNPJ informado é inválido.") || strings.Contains(err.Error(), "aact") {
		t.Errorf("Criar = %v", err)
	}
	if _, err := a.Procurar(t.Context(), "ref-1"); err == nil || errors.Is(err, pagamentos.ErrNaoExiste) {
		t.Errorf("Procurar = %v", err) // uma falha não pode parecer que não existe
	}
	if _, err := a.Consultar(t.Context(), "pay_1"); !errors.Is(err, pagamentos.ErrNaoExiste) {
		t.Errorf("Consultar = %v", err)
	}
	if err := a.Cancelar(t.Context(), "pay_1"); !errors.Is(err, pagamentos.ErrNaoExiste) {
		t.Errorf("Cancelar = %v", err)
	}
	// Uma página que não é https não vai para a loja.
	a.url = producao
	if _, err := a.conferida(cobranca{ID: "x", Link: "http://asaas.com/i/1"}); err == nil {
		t.Error("aceitou uma página sem https")
	}
}

// A chave da conta não pode ir para outro endereço.
func TestNaoSegueRedirecionamento(t *testing.T) {
	fora := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { t.Error("pedido enviado para fora") }))
	defer fora.Close()
	s := httptest.NewServer(http.RedirectHandler(fora.URL, http.StatusFound))
	defer s.Close()
	a, _ := Novo("$aact_hmlg_abc", segredo, s.URL)
	if _, err := a.Consultar(context.Background(), "pay_1"); err == nil {
		t.Error("devia falhar")
	}
}

func TestProcurarPelaReferencia(t *testing.T) {
	lista := func(xs ...string) string { return `{"data":[` + strings.Join(xs, ",") + `]}` }
	removida := strings.Replace(criada, "{", `{"deleted":true,`, 1)
	f, a := novoFalso(t, map[string]string{"GET /payments": lista(removida, strings.Replace(criada, "pay_1", "pay_2", 1))})
	if c, err := a.Procurar(t.Context(), "ref-1"); err != nil || c.ID != "pay_2" {
		t.Errorf("= %+v, %v", c, err)
	}
	for _, x := range []string{lista(), lista(removida), lista(strings.Replace(criada, "ref-1", "ref-10", 1))} {
		f.respostas["GET /payments"] = x
		if _, err := a.Procurar(t.Context(), "ref-1"); !errors.Is(err, pagamentos.ErrNaoExiste) {
			t.Errorf("%s = %v", x, err)
		}
	}
}

func TestSituacoesDoAsaas(t *testing.T) {
	for _, x := range []struct {
		situacao, forma, outros string
		quer                    pagamentos.Situacao
		querForma, querData     string
	}{
		{"PENDING", "UNDEFINED", "", pagamentos.Pendente, "", ""},
		{"OVERDUE", "UNDEFINED", "", pagamentos.Pendente, "", ""},
		{"PENDING", "UNDEFINED", `,"deleted":true`, pagamentos.Cancelada, "", ""},
		{"AWAITING_RISK_ANALYSIS", "CREDIT_CARD", "", pagamentos.Pendente, "", ""},
		{"CONFIRMED", "PIX", "", pagamentos.Pendente, "", ""}, // em análise
		{"RECEIVED", "PIX", `,"clientPaymentDate":"2026-12-20","paymentDate":"2026-12-21"`, pagamentos.Paga, "pix", "2026-12-20"},
		{"CONFIRMED", "BOLETO", `,"confirmedDate":"2026-12-21"`, pagamentos.Paga, "boleto", "2026-12-21"},
		{"CONFIRMED", "CREDIT_CARD", `,"clientPaymentDate":null,"paymentDate":null`, pagamentos.Paga, "cartao", ""},
		{"RECEIVED", "DEPOSIT", `,"paymentDate":"2026-12-22"`, pagamentos.Paga, "transferencia", "2026-12-22"},
		{"RECEIVED_IN_CASH", "BOLETO", "", pagamentos.Paga, "dinheiro", ""},
		{"RECEIVED", "NOVIDADE", "", pagamentos.Paga, "outra", ""},
		{"REFUND_IN_PROGRESS", "PIX", "", pagamentos.Paga, "pix", ""},
		{"REFUNDED", "PIX", "", pagamentos.Devolvida, "", ""},
		{"CHARGEBACK_REQUESTED", "CREDIT_CARD", "", pagamentos.Contestada, "", ""},
		{"AWAITING_CHARGEBACK_REVERSAL", "CREDIT_CARD", "", pagamentos.Contestada, "", ""},
		{"NOVIDADE", "PIX", "", pagamentos.Pendente, "", ""},
	} {
		_, a := novoFalso(t, map[string]string{"GET /payments/pay_1": fmt.Sprintf(`{"id":"pay_1","status":%q,"billingType":%q,"value":1234.56%s}`, x.situacao, x.forma, x.outros)})
		c, err := a.Consultar(t.Context(), "pay_1")
		quer := pagamentos.Cobranca{ID: "pay_1", Situacao: x.quer, Forma: x.querForma, PagoEm: x.querData}
		if x.quer == pagamentos.Paga {
			quer.PagoCentavos = 123456
		}
		if err != nil || c != quer {
			t.Errorf("%s %s = %+v, %v, esperado %+v", x.situacao, x.forma, c, err, quer)
		}
	}
	_, a := novoFalso(t, map[string]string{"GET /payments/pay_1": `{"id":"pay_2","status":"RECEIVED"}`})
	if _, err := a.Consultar(t.Context(), "pay_1"); err == nil {
		t.Error("aceitou outra cobrança")
	}
}

func TestLerAviso(t *testing.T) {
	_, a := novoFalso(t, nil)
	com := func(token string) http.Header { h := http.Header{}; h.Set("asaas-access-token", token); return h }
	corpo := `{"id":"evt_1&2","event":"PAYMENT_RECEIVED","account":{"id":"x"},"payment":{"id":"pay_1","status":"RECEIVED","billingType":"PIX","value":1}}`

	x, err := a.LerAviso(com(segredo), []byte(corpo))
	if err != nil || x == nil || *x != (pagamentos.Aviso{ID: "evt_1&2", Cobranca: "pay_1", Paga: true}) {
		t.Fatalf("= %+v, %v", x, err)
	}
	for _, h := range []http.Header{{}, com(""), com("outro"), com(segredo + "x")} {
		if _, err := a.LerAviso(h, []byte(corpo)); !errors.Is(err, pagamentos.ErrAvisoRecusado) {
			t.Errorf("%v = %v", h, err)
		}
	}
	a.segredo = ""
	if _, err := a.LerAviso(com(""), []byte(corpo)); !errors.Is(err, pagamentos.ErrAvisoRecusado) {
		t.Errorf("sem segredo configurado = %v", err)
	}
	a.segredo = segredo
	// De outro assunto, não interessa. Ilegível, é erro.
	if x, err := a.LerAviso(com(segredo), []byte(`{"id":"evt_2","event":"TRANSFER_CREATED","transfer":{}}`)); x != nil || err != nil {
		t.Errorf("transferência = %+v, %v", x, err)
	}
	if _, err := a.LerAviso(com(segredo), []byte(`{`)); err == nil || errors.Is(err, pagamentos.ErrAvisoRecusado) {
		t.Errorf("ilegível = %v", err)
	}
}
