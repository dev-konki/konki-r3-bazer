package server

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"

	"konkilojaslocais/backend/internal/avisos"
	email "konkilojaslocais/backend/internal/correio"
)

const rotaAvisos = "/lojas/" + loja + "/avisos"

type caixa struct {
	recebidos []email.Mensagem
	falha     map[string]error // por e-mail
}

func (x *caixa) Enviar(_ context.Context, m email.Mensagem) error {
	if err := x.falha[m.Email]; err != nil {
		return err
	}
	x.recebidos = append(x.recebidos, m)
	return nil
}

// enviarAvisos devolve quem recebeu nesta rodada, em ordem.
func (c *cenario) enviarAvisos(x *caixa) (para []string) {
	c.t.Helper()
	antes := len(x.recebidos)
	n, err := avisos.Novos(c.db).EnviarPorEmail(context.Background(), x, "https://site/")
	if (err != nil) != (len(x.falha) > 0) || n != len(x.recebidos)-antes {
		c.t.Errorf("EnviarPorEmail = %d, %v", n, err)
	}
	for _, m := range x.recebidos[antes:] {
		para = append(para, m.Email)
	}
	slices.Sort(para)
	return para
}

// passarUmDia finge que os e-mails já enviados são de ontem.
func (c *cenario) passarUmDia() {
	c.t.Helper()
	c.executar(`UPDATE avisos_por_email SET enviado_em = enviado_em - interval '1 day'`)
}

func (c *cenario) avisos(quem string) (tipos []string) {
	c.t.Helper()
	var lista []avisos.Aviso
	c.listarComo(quem, rotaAvisos, &lista)
	for _, a := range lista {
		tipos = append(tipos, a.Tipo)
	}
	return tipos
}

func (c *cenario) conferir(que string, tem []string, quer ...string) {
	c.t.Helper()
	if !slices.Equal(tem, quer) {
		c.t.Errorf("%s = %v, esperado %v", que, tem, quer)
	}
}

// cenarioAvisos tem 20 vagas e uma licença anual longe do fim. O gerente publica, o editor não.
func cenarioAvisos(t *testing.T) *cenario {
	c := cenarioTags(t)
	c.executar(`UPDATE planos SET limite_produtos = 20;
		UPDATE licencas SET inicio = ` + hojeSQL + ` - 100, fim = ` + hojeSQL + ` + 200, periodo_meses = 12;
		UPDATE loja_usuarios SET permissoes = '{produtos.editar,produtos.publicar}' WHERE usuario_id = '` + gerente + `'`)
	return c
}

func (c *cenario) venceEm(dias int) {
	c.t.Helper()
	c.executar(fmt.Sprintf(`UPDATE licencas SET fim = %s + (%d) WHERE %s`, hojeSQL, dias, todasDaLoja))
}

func TestQuemVeOsAvisos(t *testing.T) {
	c := cenarioAvisos(t)
	c.pedir("", "GET", rotaAvisos, "", 401)
	c.pedir(outroDon, "GET", rotaAvisos, "", 404)
	c.conferir("sem nada", c.avisos(dona))

	id := c.comFoto("Vestido")
	c.publicar(id)
	c.faltam(id, 8)
	c.conferir("faltando 8 dias", c.avisos(dona))
	c.faltam(id, 7)
	c.venceEm(5)
	c.conferir("dona", c.avisos(dona), "licenca", "produtos")
	c.conferir("quem publica", c.avisos(gerente), "produtos")
	c.conferir("quem não publica", c.avisos(editor))
	c.faltam(id, -1)
	c.conferir("fora da vitrine", c.avisos(gerente))
}

func TestAvisoDaLicenca(t *testing.T) {
	c := cenarioAvisos(t)
	for _, x := range []struct {
		dias   int
		titulo string
	}{{31, ""}, {30, "vence em 30 dias"}, {1, "vence em 1 dia"}, {0, "vence hoje"}, {-1, "venceu"}, {-7, "venceu"}, {-8, "sem licença"}} {
		c.venceEm(x.dias)
		var lista []avisos.Aviso
		c.listarComo(dona, rotaAvisos, &lista)
		if (len(lista) == 1) != (x.titulo != "") || len(lista) == 1 && !strings.Contains(lista[0].Titulo, x.titulo) {
			t.Errorf("a %d dias = %+v, esperado %q", x.dias, lista, x.titulo)
		}
	}
	c.executar(`UPDATE licencas SET periodo_meses = 1`)
	c.venceEm(8)
	c.conferir("mensal, a 8 dias", c.avisos(dona))
	c.venceEm(7)
	c.conferir("mensal, a 7 dias", c.avisos(dona), "licenca")
	c.pedir(admin, "POST", licencasLoja, contrato(c.planos()[0].ID, ""), 201)
	c.conferir("renovada", c.avisos(dona))
}

func TestAvisoDoLimite(t *testing.T) {
	c := cenarioAvisos(t)
	c.executar(`UPDATE planos SET limite_produtos = 10`)
	ids := []string{}
	for i := range 9 {
		ids = append(ids, c.comFoto(fmt.Sprint("P", i)))
	}
	c.publicar(ids[:8]...)
	c.conferir("8 de 10", c.avisos(dona))
	c.publicar(ids[8])
	c.conferir("9 de 10", c.avisos(dona), "limite")
	x := &caixa{}
	c.conferir("por e-mail", c.enviarAvisos(x))
}

func TestAvisoDoPlanoMenor(t *testing.T) {
	c, licenca, p := cenarioPlanoMenor(t)
	c.executar(`UPDATE planos SET limite_produtos = 40 WHERE nome <> 'Menor';
		UPDATE licencas SET fim = ` + hojeSQL + ` + 200 WHERE loja_id = '` + outra + `'`)
	c.conferir("sem escolha", c.avisos(dona), "revisao")
	x := &caixa{}
	c.conferir("quando é marcada", c.enviarAvisos(x), "dona@x.com")
	c.passarUmDia()
	c.conferir("no dia seguinte", c.enviarAvisos(x))
	c.executar(`UPDATE licencas SET fim = ` + hojeSQL + ` + 6 WHERE ` + todasDaLoja + ` AND id <> '` + licenca + `';
		UPDATE licencas SET inicio = ` + hojeSQL + ` + 7 WHERE id = '` + licenca + `'`)
	c.conferir("7 dias antes", c.enviarAvisos(x), "dona@x.com")
	c.pedir(dona, "PUT", rotaRevisao, escolha(licenca, p[0]), 204)
	c.conferir("depois de escolher", c.avisos(dona))
}

func TestAvisosPorEmail(t *testing.T) {
	c := cenarioAvisos(t)
	a, b := c.comFoto("Vestido"), c.comFoto("Saia")
	c.publicar(a, b)
	c.faltam(a, 7)
	c.venceEm(30)
	x := &caixa{}
	c.conferir("primeira rodada", c.enviarAvisos(x), "dona@x.com", "gerente@x.com")
	for _, m := range x.recebidos {
		if temLicenca := strings.Contains(m.Texto, "licença"); temLicenca != (m.Email == "dona@x.com") || !strings.Contains(m.Texto, "Vestido") ||
			strings.Contains(m.Texto, "Saia") || !strings.Contains(m.Texto, "https://site/painel/loja/produtos\n") {
			t.Errorf("%s recebeu %q: %s", m.Email, m.Assunto, m.Texto)
		}
	}

	// Um por dia: o que surge depois espera.
	c.faltam(b, 7)
	c.conferir("no mesmo dia", c.enviarAvisos(x))
	c.passarUmDia()
	c.conferir("no dia seguinte", c.enviarAvisos(x), "dona@x.com", "gerente@x.com")
	if m := x.recebidos[len(x.recebidos)-1]; !strings.Contains(m.Texto, "Saia") || strings.Contains(m.Texto, "Vestido") {
		t.Errorf("repetiu o que já tinha avisado: %s", m.Texto)
	}
	c.passarUmDia()
	c.conferir("sem novidade", c.enviarAvisos(x))

	// O próximo marco e um fim novo voltam a avisar.
	c.venceEm(7)
	c.conferir("7 dias antes", c.enviarAvisos(x), "dona@x.com")
	c.passarUmDia()
	c.venceEm(0)
	c.conferir("no dia", c.enviarAvisos(x), "dona@x.com")
}

func TestQuemNaoRecebeEmail(t *testing.T) {
	c := cenarioAvisos(t)
	id := c.comFoto("Vestido")
	c.publicar(id)
	c.faltam(id, 3)
	x := &caixa{}
	c.executar(`UPDATE lojas SET ativa = false WHERE id = '` + loja + `'`)
	c.conferir("loja desativada", c.enviarAvisos(x))
	c.executar(`UPDATE lojas SET ativa = true; UPDATE loja_usuarios SET bloqueado = true WHERE usuario_id = '` + gerente + `';
		UPDATE usuarios SET primeiro_acesso_em = NULL WHERE id = '` + dona + `'`)
	c.conferir("bloqueado e convite pendente", c.enviarAvisos(x))
	c.executar(`UPDATE usuarios SET primeiro_acesso_em = now(), ativo = false WHERE id = '` + dona + `'`)
	c.conferir("conta desativada", c.enviarAvisos(x))
}

func TestFalhaNoEmailTentaDeNovo(t *testing.T) {
	c := cenarioAvisos(t)
	id := c.comFoto("Vestido")
	c.publicar(id)
	c.faltam(id, 3)
	// Um endereço recusado não impede os outros.
	x := &caixa{falha: map[string]error{"dona@x.com": errors.New("recusado")}}
	c.conferir("com um recusado", c.enviarAvisos(x), "gerente@x.com")
	x.falha = nil
	c.conferir("de novo", c.enviarAvisos(x), "dona@x.com")

	c.executar(`DELETE FROM avisos_por_email`)
	x.falha = map[string]error{"dona@x.com": email.ErrForaDoAr, "gerente@x.com": email.ErrForaDoAr}
	c.conferir("fora do ar", c.enviarAvisos(x))
	if n := c.contar(`SELECT count(*) FROM avisos_por_email`); n != 0 {
		t.Errorf("%d marcados como enviados sem ter saído", n)
	}
}
