// Package pagamentos recebe as faturas pela internet, por um gateway que pode ser trocado.
// Aqui ficam as regras. Cada gateway tem um pacote próprio, que só traduz a conversa com ele: ver asaas.
package pagamentos

import (
	"context"
	"errors"
	"net/http"
)

// Gateway é a empresa que processa os pagamentos. Para trocar, basta outro pacote que atenda a isto.
type Gateway interface {
	// Nome é gravado em cada cobrança e usado no endereço dos avisos. Não pode mudar depois.
	Nome() string
	// Testes diz se é o ambiente de testes, em que ninguém paga de verdade.
	Testes() bool
	Criar(context.Context, Pedido) (Cobranca, error)
	// Procurar acha pela nossa referência uma cobrança cuja criação ficou sem resposta. Devolve ErrNaoExiste se não houver.
	Procurar(ctx context.Context, referencia string) (Cobranca, error)
	// Consultar devolve ErrNaoExiste se o gateway não conhece a cobrança.
	Consultar(ctx context.Context, id string) (Cobranca, error)
	Cancelar(ctx context.Context, id string) error
	// LerAviso confere a origem de um aviso e o traduz. Devolve nil se ele não fala de uma cobrança, e ErrAvisoRecusado se não veio do gateway.
	LerAviso(cabecalho http.Header, corpo []byte) (*Aviso, error)
}

var (
	ErrNaoExiste     = errors.New("a cobrança não existe no gateway")
	ErrAvisoRecusado = errors.New("o aviso não veio do gateway")
)

type Situacao string

const (
	Pendente   Situacao = "pendente"
	Paga       Situacao = "paga"
	Devolvida  Situacao = "devolvida"  // o dinheiro voltou para a loja
	Contestada Situacao = "contestada" // quem pagou no cartão reclamou no banco
	Cancelada  Situacao = "cancelada"
	// Só nossa: ainda falta cancelar no gateway.
	aCancelar Situacao = "cancelar"
)

// Pedido de uma cobrança nova. Leva só o que o gateway precisa para cobrar.
type Pedido struct {
	Referencia    string
	Descricao     string
	ValorCentavos int64
	Vencimento    string // como 2026-12-31, nunca no passado
	Pagador       Pagador
}

type Pagador struct{ Referencia, Nome, CNPJ string }

// Cobranca como está no gateway.
type Cobranca struct {
	ID, Referencia string
	Link           string
	Situacao       Situacao
	// Só na paga. A data e a forma podem vir vazias.
	PagoCentavos int64
	PagoEm       string
	Forma        string // uma das formas das faturas
}

// Aviso de que algo mudou numa cobrança. O que vale é o que a consulta disser.
type Aviso struct {
	ID, Cobranca string
	Paga         bool
}
