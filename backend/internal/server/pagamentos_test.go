package server

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"testing"

	"konkilojaslocais/backend/internal/faturas"
	"konkilojaslocais/backend/internal/pagamentos"
)

// gatewayFalso é um gateway inteiro na memória: o resto do sistema não pode depender do verdadeiro.
type gatewayFalso struct {
	nome string
	mu   sync.Mutex
	// Por id, e a ordem em que chegaram.
	cobrancas map[string]pagamentos.Cobranca
	pedidos   []pagamentos.Pedido
	canceladas,
	consultas int
	fora     bool // não responde nada
	semVolta bool // cria, mas a resposta se perde
	aoCriar  func()
}

var errFora = errors.New("gateway fora do ar")

func novoGateway(nome string) *gatewayFalso {
	return &gatewayFalso{nome: nome, cobrancas: map[string]pagamentos.Cobranca{}}
}

func (g *gatewayFalso) Nome() string { return g.nome }
func (g *gatewayFalso) Testes() bool { return true }

func (g *gatewayFalso) Criar(_ context.Context, p pagamentos.Pedido) (pagamentos.Cobranca, error) {
	if g.aoCriar != nil {
		g.aoCriar()
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.fora {
		return pagamentos.Cobranca{}, errFora
	}
	g.pedidos = append(g.pedidos, p)
	id := fmt.Sprintf("%s-%d", g.nome, len(g.pedidos))
	c := pagamentos.Cobranca{ID: id, Referencia: p.Referencia, Link: "https://pagar/" + id, Situacao: pagamentos.Pendente}
	g.cobrancas[id] = c
	if g.semVolta {
		return pagamentos.Cobranca{}, errFora
	}
	return c, nil
}

func (g *gatewayFalso) Procurar(_ context.Context, referencia string) (pagamentos.Cobranca, error) {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.fora {
		return pagamentos.Cobranca{}, errFora
	}
	for _, c := range g.cobrancas {
		if c.Referencia == referencia {
			return c, nil
		}
	}
	return pagamentos.Cobranca{}, pagamentos.ErrNaoExiste
}

func (g *gatewayFalso) Consultar(_ context.Context, id string) (pagamentos.Cobranca, error) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.consultas++
	if g.fora {
		return pagamentos.Cobranca{}, errFora
	}
	if c, ok := g.cobrancas[id]; ok {
		return c, nil
	}
	return pagamentos.Cobranca{}, pagamentos.ErrNaoExiste
}

func (g *gatewayFalso) Cancelar(_ context.Context, id string) error {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.fora {
		return errFora
	}
	delete(g.cobrancas, id)
	g.canceladas++
	return nil
}

func (g *gatewayFalso) LerAviso(h http.Header, corpo []byte) (*pagamentos.Aviso, error) {
	if h.Get("Authorization") != "Bearer segredo" {
		return nil, pagamentos.ErrAvisoRecusado
	}
	var a pagamentos.Aviso
	err := json.Unmarshal(corpo, &a)
	return &a, err
}

// ficou muda a cobrança no gateway.
func (g *gatewayFalso) ficou(id string, s pagamentos.Situacao, centavos int64) {
	g.mu.Lock()
	defer g.mu.Unlock()
	c := g.cobrancas[id]
	c.ID, c.Situacao, c.PagoCentavos, c.Forma, c.PagoEm = id, s, 0, "", ""
	if s == pagamentos.Paga {
		c.PagoCentavos, c.Forma, c.PagoEm = centavos, "pix", dia(0)
	}
	g.cobrancas[id] = c
}

type cenarioPago struct {
	*cenario
	g      *gatewayFalso
	fatura string
}

// cenarioPagamentos tem uma fatura aberta de R$ 99,90 e o pagamento online ligado.
func cenarioPagamentos(t *testing.T) cenarioPago {
	c, _ := cenarioFaturas(t)
	c.executar(`UPDATE lojas SET cnpj = '12345678000190', razao_social = 'Loja Ltda' WHERE id = '` + loja + `'`)
	g := novoGateway("falso")
	c.servidor.Pagamentos = pagamentos.Novos(c.db, g)
	c.gerar(1)
	return cenarioPago{c, g, c.faturas("").Itens[0].ID}
}

func (c cenarioPago) rota(acao string) string { return faturasLoja + "/" + c.fatura + "/" + acao }

func (c cenarioPago) abrir(quer string) {
	c.t.Helper()
	if r := c.pedir(dona, "POST", c.rota("pagamento"), "", 200); r["link"] != quer {
		c.t.Errorf("link = %v, esperado %s", r["link"], quer)
	}
}

func (c cenarioPago) recusado(trecho string) {
	c.t.Helper()
	if erro, _ := c.pedir(dona, "POST", c.rota("pagamento"), "", 422)["erro"].(string); !strings.Contains(erro, trecho) {
		c.t.Errorf("recusa = %q, sem %q", erro, trecho)
	}
}

func (c cenarioPago) avisar(gateway, aviso, cobranca string, paga bool) {
	c.t.Helper()
	c.pedir("segredo", "POST", "/pagamentos/avisos/"+gateway, fmt.Sprintf(`{"ID":%q,"Cobranca":%q,"Paga":%t}`, aviso, cobranca, paga), 200)
}

func (c cenarioPago) tratar(certo bool) {
	c.t.Helper()
	if err := c.servidor.Pagamentos.Tratar(context.Background()); (err == nil) != certo {
		c.t.Errorf("Tratar = %v", err)
	}
}

// estado resume a cobrança mais nova, a fatura e quantas licenças existem.
func (c cenarioPago) estado(quer string) {
	c.t.Helper()
	s := c.texto(`SELECT (SELECT concat_ws(' ', situacao, CASE WHEN quitou THEN 'quitou' END, pendencia) FROM cobrancas ORDER BY criado_em DESC, id DESC LIMIT 1)
		|| ', fatura ' || (SELECT situacao FROM faturas WHERE id = '` + c.fatura + `') || ', ' || (SELECT count(*) FROM licencas WHERE ` + todasDaLoja + `) || ' licenças'`)
	if s != quer {
		c.t.Errorf("estado = %q, esperado %q", s, quer)
	}
}

func (c cenarioPago) pendencias() (l []pagamentos.Pendencia) {
	c.listarComo(admin, "/admin/pagamentos/pendencias", &l)
	return l
}

func TestQuemPagaOnline(t *testing.T) {
	c := cenarioPagamentos(t)
	for _, acao := range []string{"pagamento", "conferencia"} {
		c.pedir("", "POST", c.rota(acao), "", 401)
		c.pedir(editor, "POST", c.rota(acao), "", 403)
		c.pedir(outroDon, "POST", c.rota(acao), "", 404)
		// A fatura de outra loja, pela própria.
		c.pedir(outroDon, "POST", "/lojas/"+outra+"/faturas/"+c.fatura+"/"+acao, "", 404)
		c.pedir(dona, "POST", faturasLoja+"/nao-existe/"+acao, "", 404)
	}
	for _, r := range [][2]string{{"GET", "/admin/pagamentos"}, {"GET", "/admin/pagamentos/pendencias"}, {"POST", "/admin/pagamentos/pendencias/x/resolucao"}} {
		c.pedir("", r[0], r[1], "", 401)
		c.pedir(dona, r[0], r[1], "", 403)
	}
	if len(c.g.pedidos) != 0 {
		t.Errorf("pedidos = %+v", c.g.pedidos)
	}
}

func TestPagamentoOnlineDesligado(t *testing.T) {
	c := cenarioPagamentos(t)
	if r := c.pedir(dona, "GET", faturasLoja, "", 200); fmt.Sprint(r["online"]) != "map[gateway:falso testes:true]" {
		t.Errorf("ligado = %v", r["online"])
	}
	c.servidor.Pagamentos = pagamentos.Novos(c.db, nil)
	if r := c.pedir(dona, "GET", faturasLoja, "", 200); r["online"] != nil {
		t.Errorf("desligado = %v", r["online"])
	}
	if r := c.pedir(admin, "GET", "/admin/pagamentos", "", 200); r["online"] != nil {
		t.Errorf("desligado = %v", r["online"])
	}
	c.recusado("não está disponível")
	c.pedir("segredo", "POST", "/pagamentos/avisos/falso", `{}`, 404)
	c.pagar(c.fatura, 204) // a baixa manual não depende dele
}

func TestAbrirOPagamento(t *testing.T) {
	c := cenarioPagamentos(t)
	c.executar(`UPDATE lojas SET cnpj = ''`)
	c.recusado("CNPJ")
	c.executar(`UPDATE lojas SET cnpj = '12345678000190'`)
	c.abrir("https://pagar/falso-1")
	c.abrir("https://pagar/falso-1") // a mesma
	if len(c.g.pedidos) != 1 {
		t.Fatalf("pedidos = %+v", c.g.pedidos)
	}
	p := c.g.pedidos[0]
	if p.ValorCentavos != 9990 || p.Vencimento != dia(15) || p.Descricao != "Fatura nº 1, plano P" ||
		p.Pagador != (pagamentos.Pagador{Referencia: loja, Nome: "Loja Ltda", CNPJ: "12345678000190"}) {
		t.Errorf("pedido = %+v", p)
	}
	c.estado("pendente, fatura aberta, 1 licenças")
	// Atrasada, vai com a data de hoje: os gateways não aceitam vencimento no passado.
	c.executar(`UPDATE faturas SET vencimento = ` + hojeSQL + ` - 3`)
	c.tratar(true)
	c.abrir("https://pagar/falso-2")
	if v := c.g.pedidos[1].Vencimento; v != dia(0) || c.g.canceladas != 1 {
		t.Errorf("vencimento = %s, %d canceladas", v, c.g.canceladas)
	}
}

func TestCliquesJuntosCriamUmaCobranca(t *testing.T) {
	c := cenarioPagamentos(t)
	var wg sync.WaitGroup
	for range 6 {
		wg.Go(func() {
			if rec := c.tentar(dona, "POST", c.rota("pagamento"), ""); rec.Code != 200 && rec.Code != 422 {
				t.Errorf("= %d: %s", rec.Code, rec.Body)
			}
		})
	}
	wg.Wait()
	if len(c.g.pedidos) != 1 {
		t.Errorf("%d cobranças criadas", len(c.g.pedidos))
	}
	c.abrir("https://pagar/falso-1")
}

func TestGatewayForaDoAr(t *testing.T) {
	c := cenarioPagamentos(t)
	c.g.fora = true
	c.recusado("Tente de novo")
	c.recusado("Tente de novo") // sem esperar a trava
	// A cobrança nasceu, mas a resposta se perdeu: a próxima tentativa usa a mesma.
	c.g.fora, c.g.semVolta = false, true
	c.recusado("Tente de novo")
	c.g.semVolta = false
	c.abrir("https://pagar/falso-1")
	if len(c.g.pedidos) != 1 {
		t.Errorf("%d cobranças criadas", len(c.g.pedidos))
	}
	// Com ela aberta, o link continua servindo mesmo sem dar para conferir.
	c.g.fora = true
	c.executar(`UPDATE cobrancas SET conferida_em = now() - interval '1 hour'`)
	c.abrir("https://pagar/falso-1")
	c.executar(`UPDATE cobrancas SET conferida_em = now() - interval '1 hour'`)
	c.pedir(dona, "POST", c.rota("conferencia"), "", 204)
}

func TestAvisoPagaAFatura(t *testing.T) {
	c := cenarioPagamentos(t)
	c.abrir("https://pagar/falso-1")
	c.g.ficou("falso-1", pagamentos.Paga, 9990)

	corpo := `{"ID":"a1","Cobranca":"falso-1","Paga":true}`
	c.pedir("", "POST", "/pagamentos/avisos/falso", corpo, 401)
	c.pedir("outro", "POST", "/pagamentos/avisos/falso", corpo, 401)
	c.pedir("segredo", "POST", "/pagamentos/avisos/desconhecido", corpo, 404)
	c.pedir("segredo", "POST", "/pagamentos/avisos/falso", strings.Repeat("a", 65<<10), 413)
	if n := c.contar(`SELECT count(*) FROM avisos_pagamento`); n != 0 {
		t.Fatalf("%d avisos guardados", n)
	}

	for range 3 {
		c.avisar("falso", "a1", "falso-1", true) // repetido
	}
	c.avisar("falso", "a2", "falso-1", true)
	c.avisar("falso", "a3", "de-outra-origem", true)
	c.tratar(true)
	c.tratar(true)
	c.estado("paga quitou, fatura paga, 2 licenças")
	if n := c.contar(`SELECT count(*) FROM avisos_pagamento WHERE processado_em IS NOT NULL`); n != 3 {
		t.Errorf("%d avisos tratados", n)
	}
	f := c.faturas("").Itens[0]
	if f.Situacao != faturas.Paga || *f.Forma != "pix" || *f.PagoEm != dia(0) || *f.Gateway != "falso" || f.PodeDesfazer {
		t.Errorf("fatura = %+v", f)
	}
	if h := c.historico(); h[0].Inicio != dia(16) || h[0].PrecoCentavos != 9990 {
		t.Errorf("licença = %+v", h[0])
	}
	if r := resumoDa(c.auditoria("alvo", c.fatura)); !strings.Contains(r, "fatura.pagou") {
		t.Errorf("auditoria = %q", r)
	}
	if n := c.contar(`SELECT count(*) FROM auditoria WHERE acao = 'fatura.pagou' AND usuario_id IS NULL AND dados->'para'->>'gateway' = 'falso'`); n != 1 {
		t.Errorf("%d na auditoria", n)
	}
	if len(c.pendencias()) != 0 {
		t.Errorf("pendências = %+v", c.pendencias())
	}
	c.recusado("não está mais aberta")
}

func TestAvisosJuntosPagamUmaVez(t *testing.T) {
	c := cenarioPagamentos(t)
	c.abrir("https://pagar/falso-1")
	c.g.ficou("falso-1", pagamentos.Paga, 9990)
	for i := range 6 {
		c.avisar("falso", fmt.Sprint("a", i), "falso-1", true)
	}
	var wg sync.WaitGroup
	for range 6 {
		wg.Go(func() { c.tratar(true) })
		wg.Go(func() { c.tentar(dona, "POST", c.rota("conferencia"), "") })
	}
	wg.Wait()
	c.estado("paga quitou, fatura paga, 2 licenças")
}

// O aviso pode chegar antes de a consulta saber, ou com o gateway fora do ar. Nada se perde.
func TestAvisoTentaDeNovo(t *testing.T) {
	c := cenarioPagamentos(t)
	c.abrir("https://pagar/falso-1")
	c.avisar("falso", "a1", "falso-1", true)
	c.tratar(false)
	c.g.ficou("falso-1", pagamentos.Paga, 9990)
	c.tratar(true) // ainda não é hora
	c.estado("pendente, fatura aberta, 1 licenças")
	c.executar(`UPDATE avisos_pagamento SET tentar_em = now()`)
	c.g.fora = true
	c.tratar(false)
	c.g.fora = false
	c.executar(`UPDATE avisos_pagamento SET tentar_em = now()`)
	c.tratar(true)
	c.estado("paga quitou, fatura paga, 2 licenças")
}

// Sem aviso nenhum, a rotina confere a cada 12 horas.
func TestPagamentoSemAviso(t *testing.T) {
	c := cenarioPagamentos(t)
	c.pedir(dona, "POST", c.rota("conferencia"), "", 204) // ainda sem cobrança
	c.abrir("https://pagar/falso-1")
	c.g.ficou("falso-1", pagamentos.Paga, 9990)
	c.pedir(dona, "POST", c.rota("conferencia"), "", 204)
	if c.g.consultas != 0 {
		t.Error("cliques seguidos não podem virar consultas seguidas")
	}
	c.tratar(true)
	c.estado("pendente, fatura aberta, 1 licenças")
	c.executar(`UPDATE cobrancas SET conferida_em = now() - interval '13 hours'`)
	c.tratar(true)
	c.estado("paga quitou, fatura paga, 2 licenças")
}

func TestConferirAoVoltarDoPagamento(t *testing.T) {
	c := cenarioPagamentos(t)
	c.abrir("https://pagar/falso-1")
	c.g.ficou("falso-1", pagamentos.Paga, 9990)
	c.executar(`UPDATE cobrancas SET conferida_em = now() - interval '11 seconds'`)
	c.pedir(dona, "POST", c.rota("conferencia"), "", 204)
	c.estado("paga quitou, fatura paga, 2 licenças")
}

// Paga por fora, cancelada ou com outro vencimento, o link antigo deixa de receber.
func TestFaturaQueMudaSoltaACobranca(t *testing.T) {
	for nome, mudar := range map[string]func(c cenarioPago){
		"paga por fora": func(c cenarioPago) { c.pagar(c.fatura, 204) },
		"cancelada":     func(c cenarioPago) { c.cancelar(c.fatura, 204) },
		"vencimento": func(c cenarioPago) {
			c.pedir(admin, "PATCH", rotaFaturas+"/"+c.fatura, `{"vencimento":"`+dia(20)+`"}`, 204)
		},
		"fim da licença": func(c cenarioPago) {
			c.pedir(admin, "PATCH", rotaLicencas+"/"+c.historico()[0].ID, `{"fim":"`+dia(18)+`"}`, 204)
		},
	} {
		t.Run(nome, func(t *testing.T) {
			c := cenarioPagamentos(t)
			c.abrir("https://pagar/falso-1")
			mudar(c)
			c.g.fora = true
			c.tratar(false)
			c.g.fora = false
			c.tratar(true) // só daqui a 5 minutos
			if c.g.canceladas != 0 {
				t.Error("insistiu sem esperar")
			}
			c.executar(`UPDATE cobrancas SET ocupada_ate = now()`)
			c.tratar(true)
			if c.g.canceladas != 1 || c.texto(`SELECT situacao FROM cobrancas`) != "cancelada" {
				t.Errorf("%d canceladas, %s", c.g.canceladas, c.texto(`SELECT situacao FROM cobrancas`))
			}
		})
	}
}

// A fatura muda enquanto o gateway ainda responde: a loja não recebe um link que já não vale.
func TestFaturaMudaDuranteACriacao(t *testing.T) {
	c := cenarioPagamentos(t)
	c.g.aoCriar = func() { c.cancelar(c.fatura, 204) }
	c.recusado("mudou")
	c.tratar(true)
	c.estado("cancelada, fatura cancelada, 1 licenças")
	if c.g.canceladas != 1 {
		t.Error("ficou aberta no gateway")
	}
}

// Sem resposta: a cobrança é procurada antes de dar por cancelada.
func TestFaturaMudaSemRespostaDaCriacao(t *testing.T) {
	c := cenarioPagamentos(t)
	c.g.semVolta = true
	c.recusado("Tente de novo")
	c.cancelar(c.fatura, 204)
	c.tratar(true)
	if c.g.canceladas != 0 {
		t.Error("cancelou com a criação ainda em andamento")
	}
	c.executar(`ALTER TABLE cobrancas DISABLE TRIGGER atualizado_em; UPDATE cobrancas SET atualizado_em = now() - interval '2 minutes'`)
	c.tratar(true)
	c.estado("cancelada, fatura cancelada, 1 licenças")
	if c.g.canceladas != 1 {
		t.Error("ficou aberta no gateway")
	}
}

// Pagou por fora e online: o segundo pagamento não vira licença, e a plataforma é chamada para devolver.
func TestPagamentoEmDobro(t *testing.T) {
	c := cenarioPagamentos(t)
	c.abrir("https://pagar/falso-1")
	c.pagar(c.fatura, 204)
	c.g.ficou("falso-1", pagamentos.Paga, 9990)
	c.tratar(true) // ia cancelar, e descobre que foi paga
	c.estado("paga sem_licenca, fatura paga, 2 licenças")
	if c.g.canceladas != 0 {
		t.Error("cancelou uma cobrança paga")
	}
	l := c.pendencias()
	if len(l) != 1 || l[0].Motivo != "sem_licenca" || l[0].Centavos != 9990 || *l[0].Numero != 1 || *l[0].Loja != "Loja" || l[0].IDExterno != "falso-1" {
		t.Fatalf("pendências = %+v", l)
	}
	if !c.faturas("").Itens[0].PodeDesfazer {
		t.Error("a baixa manual continua podendo ser desfeita")
	}
	// Devolvida no gateway, some sozinha.
	c.g.ficou("falso-1", pagamentos.Devolvida, 0)
	c.avisar("falso", "a1", "falso-1", false)
	c.tratar(true)
	c.estado("devolvida, fatura paga, 2 licenças")
}

func TestPagamentoAMenos(t *testing.T) {
	c := cenarioPagamentos(t)
	c.abrir("https://pagar/falso-1")
	c.g.ficou("falso-1", pagamentos.Paga, 9989)
	c.avisar("falso", "a1", "falso-1", true)
	c.tratar(true)
	c.estado("paga valor_menor, fatura aberta, 1 licenças")
	c.recusado("conferindo") // senão pagaria duas vezes
	id := c.pendencias()[0].ID
	c.pedir(admin, "POST", "/admin/pagamentos/pendencias/"+id+"/resolucao", "", 204)
	c.pedir(admin, "POST", "/admin/pagamentos/pendencias/"+id+"/resolucao", "", 404)
	if len(c.pendencias()) != 0 {
		t.Error("continua pendente")
	}
	if n := c.contar(`SELECT count(*) FROM auditoria WHERE acao = 'fatura.resolveu' AND alvo_id = '` + c.fatura + `' AND loja_id = '` + loja + `'`); n != 1 {
		t.Error("a auditoria não guardou")
	}
}

// Se a licença não puder ser criada, o dinheiro que entrou não some.
func TestPagoSemPoderCriarALicenca(t *testing.T) {
	c := cenarioPagamentos(t)
	c.abrir("https://pagar/falso-1")
	c.executar(`INSERT INTO licencas (loja_id, plano_id, preco_centavos, periodo_meses, inicio, fim) SELECT loja_id, plano_id, 1, 1, fim + 1, fim + 30 FROM licencas WHERE ` + todasDaLoja)
	c.g.ficou("falso-1", pagamentos.Paga, 9990)
	c.avisar("falso", "a1", "falso-1", true)
	c.tratar(true)
	c.estado("paga sem_licenca, fatura aberta, 2 licenças")
}

// O dinheiro voltou: a licença não cai sozinha, e a plataforma decide.
func TestPagamentoDevolvido(t *testing.T) {
	c := cenarioPagamentos(t)
	c.abrir("https://pagar/falso-1")
	c.g.ficou("falso-1", pagamentos.Paga, 9990)
	c.avisar("falso", "a1", "falso-1", true)
	c.tratar(true)
	licenca := rotaLicencas + "/" + c.historico()[0].ID
	if erro := c.pedir(admin, "DELETE", licenca, "", 422)["erro"].(string); !strings.Contains(erro, "Devolva antes") {
		t.Errorf("recusa = %q", erro)
	}

	// Uma contestação vencida volta ao que era.
	for i, x := range []struct {
		situacao pagamentos.Situacao
		quer     string
	}{
		{pagamentos.Contestada, "contestada quitou contestada, fatura paga, 2 licenças"},
		{pagamentos.Paga, "paga quitou, fatura paga, 2 licenças"},
		{pagamentos.Devolvida, "devolvida quitou devolvida, fatura paga, 2 licenças"},
	} {
		c.g.ficou("falso-1", x.situacao, 9990)
		c.avisar("falso", fmt.Sprint("b", i), "falso-1", x.situacao == pagamentos.Paga)
		c.tratar(true)
		c.estado(x.quer)
	}
	if !c.faturas("").Itens[0].PodeDesfazer {
		t.Error("devolvida, devia poder desfazer")
	}
	c.pedir(admin, "DELETE", licenca, "", 204)
	if len(c.pendencias()) != 0 {
		t.Error("desfeita a licença, não resta o que decidir")
	}
	// A fatura voltou e pode ser paga de novo.
	c.abrir("https://pagar/falso-2")
	c.g.ficou("falso-2", pagamentos.Paga, 9990)
	c.avisar("falso", "c1", "falso-2", true)
	c.tratar(true)
	c.estado("paga quitou, fatura paga, 2 licenças")
}

func TestCobrancaApagadaNoGateway(t *testing.T) {
	c := cenarioPagamentos(t)
	c.abrir("https://pagar/falso-1")
	delete(c.g.cobrancas, "falso-1")
	c.executar(`UPDATE cobrancas SET conferida_em = now() - interval '2 minutes'`)
	c.abrir("https://pagar/falso-2")
}

// A troca vale para as novas. As antigas terminam onde nasceram.
func TestTrocarDeGateway(t *testing.T) {
	c := cenarioPagamentos(t)
	c.abrir("https://pagar/falso-1")
	novo := novoGateway("novo")
	c.servidor.Pagamentos = pagamentos.Novos(c.db, novo, c.g)
	c.abrir("https://pagar/falso-1")
	c.pedir(admin, "PATCH", rotaFaturas+"/"+c.fatura, `{"vencimento":"`+dia(20)+`"}`, 204)
	c.abrir("https://pagar/novo-1")
	c.tratar(true)
	if c.g.canceladas != 1 || novo.canceladas != 0 {
		t.Errorf("canceladas = %d e %d", c.g.canceladas, novo.canceladas)
	}
	novo.ficou("novo-1", pagamentos.Paga, 9990)
	c.avisar("novo", "a1", "novo-1", true)
	c.tratar(true)
	c.estado("paga quitou, fatura paga, 2 licenças")
	if g := c.faturas("").Itens[0].Gateway; *g != "novo" {
		t.Errorf("gateway = %s", *g)
	}
}

func TestExcluirAEmpresaCancelaACobranca(t *testing.T) {
	c := cenarioPagamentos(t)
	c.abrir("https://pagar/falso-1")
	c.executar(`DELETE FROM faturas`)
	c.tratar(true)
	if c.g.canceladas != 1 {
		t.Error("a cobrança continuou aberta no gateway")
	}
	c.executar(`UPDATE avisos_pagamento SET recebido_em = now() - interval '91 days'`)
	if n, err := c.servidor.Pagamentos.ApagarAntigos(t.Context()); n != 1 || err != nil {
		t.Errorf("ApagarAntigos = %d, %v", n, err)
	}
	if n := c.contar(`SELECT count(*) FROM cobrancas`); n != 0 {
		t.Errorf("sobraram %d", n)
	}
}

// Paga no instante em que a empresa sai: resta a pendência, sem loja.
func TestPagaDeEmpresaExcluida(t *testing.T) {
	c := cenarioPagamentos(t)
	c.abrir("https://pagar/falso-1")
	c.g.ficou("falso-1", pagamentos.Paga, 9990)
	c.executar(`DELETE FROM faturas`)
	c.tratar(true)
	l := c.pendencias()
	if len(l) != 1 || l[0].Loja != nil || l[0].Numero != nil || l[0].Motivo != "sem_licenca" {
		t.Fatalf("pendências = %+v", l)
	}
	c.pedir(admin, "POST", "/admin/pagamentos/pendencias/"+l[0].ID+"/resolucao", "", 204)
}
