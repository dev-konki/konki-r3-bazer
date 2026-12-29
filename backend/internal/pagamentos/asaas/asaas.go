// Package asaas fala com o Asaas. A documentação dele fica em https://docs.asaas.com.
package asaas

import (
	"bytes"
	"context"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/url"
	"strings"
	"time"

	"konkilojaslocais/backend/internal/pagamentos"
)

const (
	producao = "https://api.asaas.com/v3"
	testes   = "https://api-sandbox.asaas.com/v3"
)

type Asaas struct {
	url, chave, segredo string
	http                *http.Client
}

// Novo recebe a chave da API e o segredo que vem em cada aviso. A chave diz se é o ambiente de testes ou o verdadeiro.
// O endereço só é informado para falar com um Asaas de mentira, nos testes.
func Novo(chave, segredo, endereco string) (*Asaas, error) {
	a := &Asaas{url: strings.TrimRight(endereco, "/"), chave: chave, segredo: segredo, http: &http.Client{
		Timeout: 10 * time.Second,
		// O Go repassaria a chave a outro endereço.
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}}
	if a.url == "" {
		switch {
		case strings.HasPrefix(chave, "$aact_prod_"):
			a.url = producao
		case strings.HasPrefix(chave, "$aact_hmlg_"):
			a.url = testes
		default:
			return nil, errors.New("a chave do Asaas deve começar com $aact_prod_ ou $aact_hmlg_; no .env, ela precisa estar entre aspas simples")
		}
	}
	return a, nil
}

func (a *Asaas) Nome() string { return "asaas" }
func (a *Asaas) Testes() bool { return a.url != producao }

type cliente struct {
	ID         string `json:"id,omitempty"`
	Nome       string `json:"name"`
	CNPJ       string `json:"cpfCnpj"`
	Referencia string `json:"externalReference,omitempty"`
	// Quem avisa a loja somos nós.
	SemAvisos bool `json:"notificationDisabled"`
	Removido  bool `json:"deleted,omitempty"`
}

type cobranca struct {
	ID         string  `json:"id"`
	Referencia string  `json:"externalReference"`
	Link       string  `json:"invoiceUrl"`
	Situacao   string  `json:"status"`
	Forma      string  `json:"billingType"`
	Valor      float64 `json:"value"`
	Removida   bool    `json:"deleted"`
	// Quando a pessoa pagou, quando foi confirmado e quando o dinheiro entrou.
	PagaEm       string `json:"clientPaymentDate"`
	ConfirmadaEm string `json:"confirmedDate"`
	RecebidaEm   string `json:"paymentDate"`
}

var formas = map[string]string{
	"PIX": "pix", "BOLETO": "boleto", "CREDIT_CARD": "cartao", "DEBIT_CARD": "cartao", "TRANSFER": "transferencia", "DEPOSIT": "transferencia",
}

func (c cobranca) situacao() pagamentos.Situacao {
	switch c.Situacao {
	case "RECEIVED", "RECEIVED_IN_CASH", "DUNNING_RECEIVED":
		return pagamentos.Paga
	case "CONFIRMED":
		// No cartão, o dinheiro só entra em cerca de 30 dias, mas o pagamento já vale. No Pix, é um bloqueio para análise, que pode acabar em devolução.
		if c.Forma == "PIX" {
			return pagamentos.Pendente
		}
		return pagamentos.Paga
	case "REFUNDED":
		return pagamentos.Devolvida
	case "CHARGEBACK_REQUESTED", "CHARGEBACK_DISPUTE", "AWAITING_CHARGEBACK_REVERSAL":
		return pagamentos.Contestada
	case "REFUND_REQUESTED", "REFUND_IN_PROGRESS":
		return pagamentos.Paga // até o estorno acabar
	}
	if c.Removida {
		return pagamentos.Cancelada
	}
	return pagamentos.Pendente
}

func (c cobranca) traduzir() pagamentos.Cobranca {
	r := pagamentos.Cobranca{ID: c.ID, Referencia: c.Referencia, Link: c.Link, Situacao: c.situacao()}
	if r.Situacao == pagamentos.Paga {
		r.PagoCentavos = int64(math.Round(c.Valor * 100))
		r.PagoEm = primeiro(c.PagaEm, c.ConfirmadaEm, c.RecebidaEm)
		if r.Forma = formas[c.Forma]; r.Forma == "" {
			r.Forma = "outra"
		}
		if c.Situacao == "RECEIVED_IN_CASH" {
			r.Forma = "dinheiro"
		}
	}
	return r
}

func primeiro(textos ...string) string {
	for _, t := range textos {
		if t != "" {
			return t
		}
	}
	return ""
}

// Criar deixa a loja escolher, na página do Asaas, entre as formas de pagamento ligadas na nossa conta de lá.
func (a *Asaas) Criar(ctx context.Context, p pagamentos.Pedido) (pagamentos.Cobranca, error) {
	quem, err := a.cliente(ctx, p.Pagador)
	if err != nil {
		return pagamentos.Cobranca{}, err
	}
	var c cobranca
	err = a.pedir(ctx, "POST", "/payments", map[string]any{
		"customer": quem, "billingType": "UNDEFINED", "dueDate": p.Vencimento, "description": p.Descricao, "externalReference": p.Referencia,
		"value": json.Number(fmt.Sprintf("%d.%02d", p.ValorCentavos/100, p.ValorCentavos%100)),
	}, &c)
	if err != nil {
		return pagamentos.Cobranca{}, err
	}
	return a.conferida(c)
}

// conferida recusa uma resposta que não serve para cobrar.
func (a *Asaas) conferida(c cobranca) (pagamentos.Cobranca, error) {
	if c.ID == "" || !strings.HasPrefix(c.Link, "https://") && !strings.HasPrefix(a.url, "http://") {
		return pagamentos.Cobranca{}, fmt.Errorf("asaas: cobrança %q sem página de pagamento", c.ID)
	}
	return c.traduzir(), nil
}

// cliente acha ou cria a loja no Asaas, e a atualiza se o nome ou o CNPJ mudaram.
func (a *Asaas) cliente(ctx context.Context, p pagamentos.Pagador) (string, error) {
	quer := cliente{Nome: p.Nome, CNPJ: p.CNPJ, Referencia: p.Referencia, SemAvisos: true}
	var achados struct{ Data []cliente }
	if err := a.pedir(ctx, "GET", "/customers?limit=10&externalReference="+url.QueryEscape(p.Referencia), nil, &achados); err != nil {
		return "", err
	}
	metodo, caminho := "POST", "/customers"
	for _, c := range achados.Data {
		if c.Removido || c.Referencia != p.Referencia {
			continue
		}
		if c.Nome == quer.Nome && c.CNPJ == quer.CNPJ && c.SemAvisos {
			return c.ID, nil
		}
		metodo, caminho = "PUT", "/customers/"+url.PathEscape(c.ID)
		break
	}
	var c cliente
	if err := a.pedir(ctx, metodo, caminho, quer, &c); err != nil {
		return "", err
	}
	if c.ID == "" {
		return "", errors.New("asaas: cliente sem id")
	}
	return c.ID, nil
}

func (a *Asaas) Procurar(ctx context.Context, referencia string) (pagamentos.Cobranca, error) {
	var achadas struct{ Data []cobranca }
	if err := a.pedir(ctx, "GET", "/payments?limit=10&externalReference="+url.QueryEscape(referencia), nil, &achadas); err != nil {
		return pagamentos.Cobranca{}, err
	}
	for _, c := range achadas.Data {
		if c.Referencia == referencia && !c.Removida {
			return a.conferida(c)
		}
	}
	return pagamentos.Cobranca{}, pagamentos.ErrNaoExiste
}

func (a *Asaas) Consultar(ctx context.Context, id string) (pagamentos.Cobranca, error) {
	var c cobranca
	if err := a.pedir(ctx, "GET", "/payments/"+url.PathEscape(id), nil, &c); err != nil {
		return pagamentos.Cobranca{}, err
	}
	if c.ID != id {
		return pagamentos.Cobranca{}, fmt.Errorf("asaas: pedida a cobrança %q, veio %q", id, c.ID)
	}
	return c.traduzir(), nil
}

func (a *Asaas) Cancelar(ctx context.Context, id string) error {
	return a.pedir(ctx, "DELETE", "/payments/"+url.PathEscape(id), nil, nil)
}

func (a *Asaas) LerAviso(cabecalho http.Header, corpo []byte) (*pagamentos.Aviso, error) {
	if a.segredo == "" || subtle.ConstantTimeCompare([]byte(cabecalho.Get("asaas-access-token")), []byte(a.segredo)) != 1 {
		return nil, pagamentos.ErrAvisoRecusado
	}
	var x struct {
		ID      string    `json:"id"`
		Payment *cobranca `json:"payment"`
	}
	if err := json.Unmarshal(corpo, &x); err != nil {
		return nil, fmt.Errorf("asaas: aviso ilegível: %w", err)
	}
	if x.ID == "" || x.Payment == nil || x.Payment.ID == "" {
		return nil, nil
	}
	return &pagamentos.Aviso{ID: x.ID, Cobranca: x.Payment.ID, Paga: x.Payment.situacao() == pagamentos.Paga}, nil
}

func (a *Asaas) pedir(ctx context.Context, metodo, caminho string, corpo, destino any) error {
	var envio io.Reader
	if corpo != nil {
		b, err := json.Marshal(corpo)
		if err != nil {
			return err
		}
		envio = bytes.NewReader(b)
	}
	req, err := http.NewRequestWithContext(ctx, metodo, a.url+caminho, envio)
	if err != nil {
		return err
	}
	req.Header.Set("access_token", a.chave)
	req.Header.Set("User-Agent", "vitrine-de-lojas") // o Asaas exige algum
	if corpo != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := a.http.Do(req)
	if err != nil {
		return fmt.Errorf("asaas: %w", err)
	}
	defer resp.Body.Close()
	texto, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return fmt.Errorf("asaas: %w", err)
	}
	if resp.StatusCode == http.StatusNotFound {
		return pagamentos.ErrNaoExiste
	}
	if resp.StatusCode != http.StatusOK {
		var r struct {
			Errors []struct{ Code, Description string }
		}
		_ = json.Unmarshal(texto, &r) // sem JSON, fica só o código
		return fmt.Errorf("asaas: %s %s respondeu %d %v", metodo, strings.SplitN(caminho, "?", 2)[0], resp.StatusCode, r.Errors)
	}
	if destino == nil {
		return nil
	}
	if err := json.Unmarshal(texto, destino); err != nil {
		return fmt.Errorf("asaas: resposta ilegível: %w", err)
	}
	return nil
}
