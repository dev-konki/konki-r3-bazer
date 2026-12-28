// Package avisos conta à loja o que pede atenção. O painel mostra o que vale agora; o e-mail avisa uma vez de cada coisa.
package avisos

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"konkilojaslocais/backend/internal/campanhas"
	"konkilojaslocais/backend/internal/contas"
	"konkilojaslocais/backend/internal/cupons"
	"konkilojaslocais/backend/internal/faturas"
	"konkilojaslocais/backend/internal/licencas"
	"konkilojaslocais/backend/internal/moderacao"
	"konkilojaslocais/backend/internal/produtos"
)

type Aviso struct {
	Tipo    string `json:"tipo"`
	Titulo  string `json:"titulo"`
	Texto   string `json:"texto"`
	Caminho string `json:"caminho"` // no painel da loja

	permissao string // de quem mais recebe; vazia, é só para o dono
	chave     string // do e-mail; vazia, fica só no painel
	vencendo  []produtos.Vencendo
}

type Avisos struct {
	db        *pgxpool.Pool
	licencas  *licencas.Licencas
	faturas   *faturas.Faturas
	produtos  *produtos.Produtos
	cupons    *cupons.Cupons
	campanhas *campanhas.Campanhas
	moderacao *moderacao.Moderacao
}

func Novos(db *pgxpool.Pool) *Avisos {
	return &Avisos{db, licencas.Novas(db), faturas.Novas(db), produtos.Novos(db), cupons.Novos(db), campanhas.Novas(db), moderacao.Nova(db)}
}

// Ver devolve os avisos de agora que cabem à pessoa.
func (a *Avisos) Ver(ctx context.Context, l contas.Acesso) ([]Aviso, error) {
	todos, err := a.daLoja(ctx, l.ID)
	return doPublico(todos, l), err
}

func doPublico(todos []Aviso, l contas.Acesso) []Aviso {
	r := []Aviso{}
	for _, x := range todos {
		if l.Dono || x.permissao != "" && l.Pode(x.permissao) {
			r = append(r, x)
		}
	}
	return r
}

func (a *Avisos) daLoja(ctx context.Context, loja string) (r []Aviso, err error) {
	if r, err = a.daModeracao(ctx, loja); err != nil {
		return nil, err
	}
	usos, err := a.licencas.Usos(ctx, []string{loja})
	if err != nil || len(usos) == 0 {
		return r, err
	}
	u := usos[0]
	// A fatura já diz até quando a loja fica no ar: os dois avisos juntos se repetiriam.
	f, err := a.faturas.EmAberto(ctx, loja)
	if err != nil {
		return nil, err
	}
	if f != nil {
		r = append(r, daFatura(*f, u.Atual))
	} else if x := daLicenca(u.Atual, u.Proxima); x != nil {
		r = append(r, *x)
	}
	if u.Proxima != nil {
		v, err := a.produtos.Revisao(ctx, loja)
		if err != nil {
			return nil, err
		}
		if x := daRevisao(v, u.Proxima.DiasParaComecar); x != nil {
			r = append(r, *x)
		}
	}
	// Sem licença, não dá para renovar nem publicar.
	if u.Atual == nil || u.Atual.Situacao == licencas.Encerrada {
		return r, nil
	}
	vencendo, err := a.produtos.Vencendo(ctx, loja)
	if err != nil {
		return nil, err
	}
	if len(vencendo) > 0 {
		r = append(r, dosProdutos(vencendo))
	}
	if limite := u.Atual.LimiteProdutos; u.Publicados*10 >= limite*9 {
		r = append(r, Aviso{Tipo: "limite", Titulo: "Vitrine perto do limite", Caminho: "plano",
			Texto: fmt.Sprintf("%d de %d produtos na vitrine. Para publicar mais, tire algum ou mude de plano.", u.Publicados, limite)})
	}
	if u.Atual.LimiteCupons > 0 {
		novos, err := a.cupons.SemResposta(ctx, loja)
		if err != nil {
			return nil, err
		}
		for _, x := range novos {
			r = append(r, doCupom(x))
		}
	}
	abertas, err := a.campanhas.SemResposta(ctx, loja)
	if err != nil {
		return nil, err
	}
	for _, x := range abertas {
		r = append(r, daCampanha(x))
	}
	return r, nil
}

// daModeracao vale também para uma loja desativada ou sem licença.
func (a *Avisos) daModeracao(ctx context.Context, loja string) (r []Aviso, err error) {
	lista, err := a.moderacao.Pendencias(ctx, loja)
	for _, p := range lista {
		x := Aviso{Tipo: "moderacao", Caminho: "moderacao", permissao: moderacao.Permissao(p.Alvo), chave: "moderacao:" + p.Tipo + ":" + p.Chave}
		oque := p.Produto
		if oque == "" {
			oque = "a página da loja"
		}
		switch p.Tipo {
		case "correcao":
			x.Titulo = "A moderação pediu uma correção: " + oque
			x.Texto = fmt.Sprintf("%s Corrija e responda até %s.", frase(p.Texto), somar(p.Prazo, 0))
		case "retirado":
			x.Titulo = "A moderação tirou um produto da vitrine: " + oque
			x.Texto = frase(p.Texto) + " Você pode contestar ou excluir o produto."
		case "desativada":
			x.Titulo = "A moderação tirou a loja do ar"
			x.Texto = frase(p.Texto) + " Nada foi apagado. Você pode contestar."
		case "liberado":
			x.Titulo = "A moderação liberou um produto: " + oque
			x.Texto = "Ele já pode ser publicado de novo."
		}
		r = append(r, x)
	}
	return r, err
}

// frase termina com ponto, para emendar outra.
func frase(texto string) string {
	if texto == "" || strings.ContainsAny(texto[len(texto)-1:], ".!?") {
		return texto
	}
	return texto + "."
}

// daLicenca avisa quem ainda não renovou.
func daLicenca(l, proxima *licencas.Licenca) *Aviso {
	if proxima != nil {
		return nil
	}
	x := &Aviso{Tipo: "licenca", Caminho: "plano"}
	if l == nil || l.Situacao == licencas.Encerrada {
		x.Titulo = "A loja está sem licença"
		x.Texto = "A página e os produtos não aparecem para os clientes. Nada foi apagado. Para voltar, fale com a plataforma."
		return x
	}
	// Num plano mensal, 30 dias antes seria logo no começo.
	marco := 7
	switch {
	case l.DiasRestantes <= 0:
		marco = 0
	case l.DiasRestantes > 30, l.DiasRestantes > 7 && l.PeriodoMeses == 1:
		return nil
	case l.DiasRestantes > 7:
		marco = 30
	}
	x.chave = fmt.Sprintf("licenca:%s:%s:%d", l.ID, l.Fim, marco)
	noAr := fmt.Sprintf(" A loja continua no ar até %s. Para renovar, fale com a plataforma.", somar(l.Fim, l.DiasTolerancia))
	switch {
	case l.DiasRestantes < 0:
		x.Titulo = "A licença venceu"
		x.Texto = fmt.Sprintf("O plano %s valeu até %s.", l.Plano, somar(l.Fim, 0)) + noAr
	case l.DiasRestantes == 0:
		x.Titulo = "A licença vence hoje"
		x.Texto = fmt.Sprintf("Hoje é o último dia do plano %s.", l.Plano) + noAr
	default:
		x.Titulo = "A licença vence em " + contar(l.DiasRestantes, "dia", "dias")
		x.Texto = fmt.Sprintf("O plano %s vale até %s. Para renovar, fale com a plataforma.", l.Plano, somar(l.Fim, 0))
		if l.DiasRestantes > 20 && l.PrecoCentavos > 0 { // a fatura ainda não saiu: o prazo dela é de no máximo 20 dias
			x.Texto = fmt.Sprintf("O plano %s vale até %s. A fatura da renovação sai antes disso. Para mudar de plano, fale com a plataforma.", l.Plano, somar(l.Fim, 0))
		}
	}
	return x
}

// daFatura avisa quando ela sai, 7 dias antes, no dia do vencimento e no atraso. A chave muda se o vencimento mudar.
func daFatura(f faturas.Fatura, l *licencas.Licenca) Aviso {
	x := Aviso{Tipo: "fatura", Caminho: "faturas", Titulo: "A fatura de " + cupons.Reais(f.ValorCentavos)}
	marco := "emitida"
	switch d := f.DiasParaVencer; {
	case d < 0:
		marco = "atraso"
		x.Titulo += " está atrasada"
	case d == 0:
		marco = "0"
		x.Titulo += " vence hoje"
	default:
		if d <= 7 {
			marco = "7"
		}
		x.Titulo += " vence em " + contar(d, "dia", "dias")
	}
	x.chave = fmt.Sprintf("fatura:%s:%s:%s", f.ID, f.Vencimento, marco)
	x.Texto = fmt.Sprintf("É a fatura nº %d, do plano %s, com vencimento em %s.", f.Numero, f.Plano, somar(f.Vencimento, 0))
	switch {
	case l == nil || l.Situacao == licencas.Encerrada:
		x.Texto += " A loja aparece para os clientes depois do pagamento."
	case l.DiasRestantes <= 0 || f.DiasParaVencer <= 0:
		x.Texto += fmt.Sprintf(" Sem o pagamento, a loja fica no ar até %s.", somar(l.Fim, l.DiasTolerancia))
	}
	return x
}

func daRevisao(v produtos.Revisao, dias int) *Aviso {
	if !v.Necessaria || v.Escolheu {
		return nil
	}
	marco := "marcada"
	if dias <= 7 {
		marco = "7"
	}
	return &Aviso{Tipo: "revisao", Titulo: "Escolha os produtos que ficam na vitrine", Caminho: "produtos/revisao", permissao: contas.PublicarProdutos,
		chave: "revisao:" + v.LicencaID + ":" + marco,
		Texto: fmt.Sprintf("Em %s começa o plano %s, que aceita %s na vitrine. Hoje, %d chegariam até lá. Sem uma escolha, ficam os publicados mais recentemente.",
			somar(v.Inicio, 0), v.Plano, contar(v.Limite, "produto", "produtos"), len(v.Produtos))}
}

// doCupom avisa de novo se as condições mudam: a loja precisa responder outra vez.
func doCupom(c cupons.SemResposta) Aviso {
	desconto := fmt.Sprintf("%d%%", c.Quanto)
	if c.Tipo == "valor" {
		desconto = cupons.Reais(c.Quanto)
	}
	return Aviso{Tipo: "cupom", Titulo: "Cupom da plataforma: " + c.Codigo, Caminho: "cupons", permissao: contas.GerenciarDescontos,
		chave: fmt.Sprintf("cupom:%s:%d", c.ID, c.CondicoesEm.UnixMilli()),
		Texto: fmt.Sprintf("%s de desconto, até %s. Diga se a sua loja aceita. Quem paga o desconto é a loja.", desconto, somar(c.Fim, 0))}
}

func daCampanha(c campanhas.SemResposta) Aviso {
	return Aviso{Tipo: "campanha", Titulo: "Campanha do site: " + c.Titulo, Caminho: "campanhas", permissao: contas.PublicarProdutos, chave: "campanha:" + c.ID,
		Texto: fmt.Sprintf("De %s a %s. Para participar, indique até %s da sua loja. É grátis e não ocupa o limite do plano.",
			somar(c.Inicio, 0), somar(c.Fim, 0), contar(c.MaximoPorLoja, "produto", "produtos"))}
}

const nomesNoAviso = 5

func dosProdutos(lista []produtos.Vencendo) Aviso {
	x := Aviso{Tipo: "produtos", Caminho: "produtos", permissao: contas.PublicarProdutos, vencendo: lista,
		Titulo: contar(len(lista), "produto sai", "produtos saem") + " da vitrine em até 7 dias"}
	nomes := []string{}
	for _, p := range lista[:min(len(lista), nomesNoAviso)] {
		nomes = append(nomes, fmt.Sprintf("%s (até %s)", p.Nome, somar(p.Ate, 0)))
	}
	x.Texto = "Renove para continuar na vitrine: " + strings.Join(nomes, ", ")
	if resto := len(lista) - nomesNoAviso; resto > 0 {
		x.Texto += fmt.Sprintf(" e mais %d", resto)
	}
	x.Texto += "."
	return x
}

func contar(n int, um, varios string) string {
	if n == 1 {
		return "1 " + um
	}
	return fmt.Sprintf("%d %s", n, varios)
}

// somar dias a uma data 2026-12-31 e escreve 31/12/2026.
func somar(data string, dias int) string {
	d, err := time.Parse(time.DateOnly, data)
	if err != nil {
		return data
	}
	return d.AddDate(0, 0, dias).Format("02/01/2006")
}
