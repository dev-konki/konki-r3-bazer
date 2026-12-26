package server

import (
	"testing"

	"konkilojaslocais/backend/internal/licencas"
)

const (
	rotaDados    = "/lojas/" + loja + "/dados"
	rotaExibicao = "/lojas/" + loja + "/exibicao"
	dadosBons    = `{"nome":"Loja Nova","razaoSocial":"","cnpj":"11.222.333/0001-81","segmento":"Streetwear","cor":"#112233","descricao":"Oi",
		"whatsapp":"(11) 98888-7777","telefone":"","instagram":"@Loja","site":"loja.com.br","endereco":"Rua A, 1","bairro":"Centro","cidade":"Campinas","uf":"sp"}`
)

func TestQuemMexeNosDadosDaLoja(t *testing.T) {
	c := cenarioAdmin(t)
	for _, r := range [][3]string{
		{"GET", rotaDados, ""}, {"PUT", rotaDados, dadosBons}, {"PUT", rotaExibicao, `{"exibir":false,"ocultos":[]}`},
	} {
		c.pedir("", r[0], r[1], r[2], 401)
		c.pedir(editor, r[0], r[1], r[2], 403)
		c.pedir(outroDon, r[0], r[1], r[2], 404)
		c.pedir(admin, r[0], r[1], r[2], 404) // a plataforma não edita pela loja
	}
	if n := c.contar(`SELECT count(*) FROM lojas WHERE nome = 'Loja' AND exibir`); n != 1 {
		t.Error("alguém sem acesso mudou a loja")
	}
	c.executar(`UPDATE loja_usuarios SET permissoes = '{loja.editar}' WHERE usuario_id = '` + editor + `'`)
	c.pedir(editor, "PUT", rotaDados, dadosBons, 204)
}

func TestMudarDadosDaLoja(t *testing.T) {
	c := cenarioAdmin(t)
	c.pedir(dona, "PUT", rotaDados, dadosBons, 204)
	c.pedir(dona, "PUT", rotaDados, dadosBons, 204) // nada mudou
	c.pedir(dona, "PUT", rotaDados, `{"nome":"Só o nome"}`, 422)
	d := c.pedir(dona, "GET", rotaDados, "", 200)["dados"].(map[string]any)
	for campo, quer := range map[string]string{
		"nome": "Loja Nova", "cnpj": "11222333000181", "whatsapp": "5511988887777", "instagram": "loja", "site": "https://loja.com.br", "uf": "SP", "bairro": "Centro",
	} {
		if d[campo] != quer {
			t.Errorf("%s = %v, esperado %q", campo, d[campo], quer)
		}
	}
	if n := c.contar(`SELECT count(*) FROM lojas WHERE slug = 'loja' AND nome = 'Loja Nova'`); n != 1 {
		t.Error("o endereço da página mudou com o nome")
	}
	if n := c.contar(`SELECT count(*) FROM lojas WHERE id = '` + outra + `' AND nome = 'Outra' AND cnpj = ''`); n != 1 {
		t.Error("a outra loja mudou")
	}
	// Um registro só, com o que mudou e sem o que ficou igual.
	if n := c.contar(`SELECT count(*) FROM auditoria WHERE acao = 'loja.mudou_dados'`); n != 1 {
		t.Errorf("%d registros na auditoria", n)
	}
	if n := c.contar(`SELECT count(*) FROM auditoria WHERE dados->'de'->>'nome' = 'Loja' AND dados->'para'->>'nome' = 'Loja Nova' AND NOT dados->'para' ? 'razaoSocial'`); n != 1 {
		t.Error("a auditoria não guardou só o que mudou")
	}
}

func TestExibicaoDaLoja(t *testing.T) {
	c := cenarioAdmin(t)
	c.pedir(dona, "PUT", rotaExibicao, `{"exibir":true,"ocultos":["telefone","precos","telefone"]}`, 204)
	c.pedir(dona, "PUT", rotaExibicao, `{"exibir":true,"ocultos":["precos","telefone"]}`, 204) // o mesmo
	c.pedir(dona, "PUT", rotaExibicao, `{"exibir":true,"ocultos":["nome"]}`, 422)
	x := c.pedir(dona, "GET", rotaDados, "", 200)["exibicao"].(map[string]any)
	if o := x["ocultos"].([]any); x["exibir"] != true || len(o) != 2 || o[0] != "precos" || o[1] != "telefone" {
		t.Errorf("exibição = %v", x)
	}
	if n := c.contar(`SELECT count(*) FROM auditoria WHERE acao = 'loja.mudou_exibicao'`); n != 1 {
		t.Errorf("%d registros na auditoria", n)
	}

	c.pedir(dona, "PUT", rotaExibicao, `{"exibir":false,"ocultos":[]}`, 204)
	if l := c.verLoja(loja); l.NaVitrine || l.Exibir || !l.Ativa || !l.Licenciada {
		t.Errorf("escondida, a plataforma vê %+v", l)
	}
	var usos []licencas.Uso
	c.listarComo(dona, rotaMinhas, &usos)
	if usos[0].NaVitrine || usos[0].Exibir {
		t.Errorf("escondida, a dona vê %+v", usos[0])
	}
	// Religar a loja não passa por cima da plataforma nem da licença.
	c.executar(`UPDATE lojas SET ativa = false WHERE id = '` + loja + `'`)
	c.pedir(dona, "PUT", rotaExibicao, `{"exibir":true,"ocultos":[]}`, 204)
	if c.verLoja(loja).NaVitrine {
		t.Error("a loja desativada voltou à vitrine")
	}
	c.executar(`UPDATE lojas SET ativa = true; ` + semLicencaSQL)
	if l := c.verLoja(loja); l.NaVitrine || l.Licenciada {
		t.Errorf("sem licença = %+v", l)
	}
}

func TestEquipeSemLicenca(t *testing.T) {
	c := cenarioAdmin(t)
	if e := c.pedir(dona, "GET", equipe, "", 200); e["licenciada"] != true {
		t.Errorf("equipe = %v", e)
	}
	c.executar(semLicencaSQL)
	if e := c.pedir(dona, "GET", equipe, "", 200); e["licenciada"] != false || e["limite"] != 0.0 {
		t.Errorf("sem licença, equipe = %v", e)
	}
	if r := c.pedir(dona, "POST", equipe, convite("nova@x.com", ""), 422); r["erro"] != "A loja está sem licença. Para convidar, fale com a plataforma." {
		t.Errorf("recusa = %v", r)
	}
}
