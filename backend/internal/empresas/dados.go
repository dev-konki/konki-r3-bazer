package empresas

import (
	"context"
	"encoding/json"
	"net/url"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"

	"konkilojaslocais/backend/internal/auditoria"
	"konkilojaslocais/backend/internal/database"
	"konkilojaslocais/backend/internal/regras"
)

// Segmentos que a loja pode escolher.
var Segmentos = []string{"Moda feminina", "Moda masculina", "Moda infantil", "Streetwear", "Moda praia"}

// Ocultaveis é o que a loja pode esconder dos clientes. Também está na restrição de lojas.
var Ocultaveis = []string{"precos", "whatsapp", "telefone", "instagram", "site", "endereco"}

// Dados que a própria loja mantém.
type Dados struct {
	Nome        string `json:"nome"`
	RazaoSocial string `json:"razaoSocial"`
	CNPJ        string `json:"cnpj"`
	Segmento    string `json:"segmento"`
	Cor         string `json:"cor"`
	Descricao   string `json:"descricao"`
	Whatsapp    string `json:"whatsapp"`
	Telefone    string `json:"telefone"`
	Instagram   string `json:"instagram"`
	Site        string `json:"site"`
	Endereco    string `json:"endereco"`
	Bairro      string `json:"bairro"`
	Cidade      string `json:"cidade"`
	UF          string `json:"uf"`
}

// Exibicao é o que os clientes veem.
type Exibicao struct {
	Exibir  bool     `json:"exibir"`
	Ocultos []string `json:"ocultos"`
}

const colunasDados = `nome, razao_social, cnpj, segmento, cor, descricao, whatsapp, telefone, instagram, site, endereco, bairro, cidade, uf`

func (d *Dados) campos() []any {
	return []any{&d.Nome, &d.RazaoSocial, &d.CNPJ, &d.Segmento, &d.Cor, &d.Descricao, &d.Whatsapp, &d.Telefone,
		&d.Instagram, &d.Site, &d.Endereco, &d.Bairro, &d.Cidade, &d.UF}
}

func (e *Empresas) Dados(ctx context.Context, loja string) (d Dados, x Exibicao, err error) {
	err = e.db.QueryRow(ctx, `SELECT `+colunasDados+`, exibir, ocultos FROM lojas WHERE id = $1`, loja).
		Scan(append(d.campos(), &x.Exibir, &x.Ocultos)...)
	return d, x, database.Traduzir(err, "", "")
}

var (
	formatoCor       = regexp.MustCompile(`^#[0-9a-f]{6}$`)
	formatoTelefone  = regexp.MustCompile(`^[0-9()+ -]{8,20}$`)
	formatoInstagram = regexp.MustCompile(`^[a-z0-9._]{1,30}$`)
	enderecoInsta    = regexp.MustCompile(`^(https?://)?(www\.)?instagram\.com/`)
	digitos          = regexp.MustCompile(`[0-9]`)
)

func opcional(texto *string, maximo int, recusa regras.Recusa) error {
	*texto = strings.Join(strings.Fields(*texto), " ")
	if utf8.RuneCountInString(*texto) > maximo {
		return recusa
	}
	return nil
}

// conferir recebe os dados atuais: um WhatsApp antigo não impede de mudar o resto.
func (d *Dados) conferir(atual Dados) error {
	d.Descricao = strings.TrimSpace(d.Descricao) // as quebras de linha ficam
	if utf8.RuneCountInString(d.Descricao) > 1000 {
		return regras.Recusa("A descrição pode ter até 1.000 letras.")
	}
	for _, err := range []error{
		conferirTexto(&d.Nome, 100, "Informe o nome da loja, com até 100 letras."),
		opcional(&d.RazaoSocial, 150, "A razão social pode ter até 150 letras."),
		opcional(&d.Telefone, 20, "Informe um telefone válido, com DDD."),
		opcional(&d.Endereco, 200, "O endereço pode ter até 200 letras."),
		opcional(&d.Bairro, 100, "O bairro pode ter até 100 letras."),
		conferirTexto(&d.Cidade, 100, "Informe a cidade."),
		conferirUF(&d.UF),
	} {
		if err != nil {
			return err
		}
	}
	if d.Segmento != "" && !slices.Contains(Segmentos, d.Segmento) {
		return regras.Recusa("Escolha um segmento da lista.")
	}
	if d.Cor = strings.ToLower(d.Cor); !formatoCor.MatchString(d.Cor) {
		return regras.Recusa("Escolha uma cor válida.")
	}
	if d.Whatsapp != atual.Whatsapp {
		var ok bool
		if d.Whatsapp, ok = conferirWhatsapp(d.Whatsapp); !ok {
			return regras.Recusa("Informe o WhatsApp com DDD.")
		}
	}
	if d.Telefone != "" && (!formatoTelefone.MatchString(d.Telefone) || len(digitos.FindAllString(d.Telefone, -1)) < 8) {
		return regras.Recusa("Informe um telefone válido, com DDD.")
	}
	var ok bool
	if d.CNPJ, ok = conferirCNPJ(d.CNPJ); !ok {
		return regras.Recusa("O CNPJ não é válido.")
	}
	if d.Instagram, ok = conferirInstagram(d.Instagram); !ok {
		return regras.Recusa("Informe só o nome do perfil no Instagram, como nomedaloja.")
	}
	if d.Site, ok = conferirSite(d.Site); !ok {
		return regras.Recusa("Informe um site válido, como https://minhaloja.com.br.")
	}
	return nil
}

// conferirCNPJ tira a pontuação e confere os dígitos. Letras valem o código ASCII menos 48, como os números.
func conferirCNPJ(texto string) (string, bool) {
	c := strings.NewReplacer(".", "", "/", "", "-", "", " ", "").Replace(strings.ToUpper(texto))
	if c == "" {
		return "", true
	}
	if len(c) != 14 || c == strings.Repeat(c[:1], 14) {
		return "", false
	}
	for i, r := range []byte(c) {
		if (r < '0' || r > '9') && (i >= 12 || r < 'A' || r > 'Z') {
			return "", false
		}
	}
	for _, n := range []int{12, 13} {
		soma, peso := 0, 2
		for i := n - 1; i >= 0; i-- {
			soma += int(c[i]-'0') * peso
			if peso++; peso > 9 {
				peso = 2
			}
		}
		digito := 0
		if resto := soma % 11; resto >= 2 {
			digito = 11 - resto
		}
		if int(c[n]-'0') != digito {
			return "", false
		}
	}
	return c, true
}

// conferirInstagram aceita o nome, com ou sem @, ou o endereço do perfil.
func conferirInstagram(texto string) (string, bool) {
	t := enderecoInsta.ReplaceAllString(strings.ToLower(strings.TrimSpace(texto)), "")
	t, _, _ = strings.Cut(t, "?")
	t = strings.TrimSuffix(strings.TrimPrefix(t, "@"), "/")
	return t, t == "" && strings.TrimSpace(texto) == "" || formatoInstagram.MatchString(t)
}

func conferirSite(texto string) (string, bool) {
	t := strings.TrimSpace(texto)
	if t == "" {
		return "", true
	}
	if !strings.Contains(t, "://") {
		t = "https://" + t
	}
	u, err := url.Parse(t)
	if err != nil || len(t) > 200 || (u.Scheme != "http" && u.Scheme != "https") || u.User != nil ||
		!strings.Contains(strings.Trim(u.Hostname(), "."), ".") || strings.ContainsAny(t, " \t\n") {
		return "", false
	}
	return u.String(), true
}

// diferencas devolve só os campos que mudaram, para a auditoria.
func diferencas(de, para any) (antes, depois dados, err error) {
	var a, b dados
	for origem, destino := range map[any]*dados{de: &a, para: &b} {
		texto, err := json.Marshal(origem)
		if err != nil {
			return nil, nil, err
		}
		if err := json.Unmarshal(texto, destino); err != nil {
			return nil, nil, err
		}
	}
	antes, depois = dados{}, dados{}
	for k := range b {
		if !reflect.DeepEqual(a[k], b[k]) {
			antes[k], depois[k] = a[k], b[k]
		}
	}
	return antes, depois, nil
}

// MudarDados grava todos os campos de uma vez. O endereço da página não muda com o nome, para não quebrar links.
func (e *Empresas) MudarDados(ctx context.Context, ator, loja string, d Dados) error {
	err := pgx.BeginFunc(ctx, e.db, func(tx pgx.Tx) error {
		var de Dados
		if err := tx.QueryRow(ctx, `SELECT `+colunasDados+` FROM lojas WHERE id = $1 FOR UPDATE`, loja).Scan(de.campos()...); err != nil {
			return err
		}
		if err := d.conferir(de); err != nil {
			return err
		}
		if d == de {
			return nil
		}
		antes, depois, err := diferencas(&de, &d)
		if err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `
			UPDATE lojas SET (`+colunasDados+`) = ($2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15)
			WHERE id = $1`, append([]any{loja}, d.campos()...)...); err != nil {
			return err
		}
		return auditoria.Registrar(ctx, tx, auditoria.Registro{Usuario: ator, Loja: loja, Acao: "loja.mudou_dados", Alvo: loja, De: antes, Para: depois})
	})
	return database.Traduzir(err, "", "")
}

// MudarExibicao escolhe o que os clientes veem. Esconder a loja não apaga nada.
func (e *Empresas) MudarExibicao(ctx context.Context, ator, loja string, x Exibicao) error {
	ocultos := []string{}
	for _, o := range Ocultaveis { // na ordem da lista e sem repetir
		if slices.Contains(x.Ocultos, o) {
			ocultos = append(ocultos, o)
		}
	}
	for _, o := range x.Ocultos {
		if !slices.Contains(Ocultaveis, o) {
			return regras.Recusa("Isso não pode ser escondido.")
		}
	}
	x.Ocultos = ocultos
	err := pgx.BeginFunc(ctx, e.db, func(tx pgx.Tx) error {
		var de Exibicao
		if err := tx.QueryRow(ctx, `SELECT exibir, ocultos FROM lojas WHERE id = $1 FOR UPDATE`, loja).Scan(&de.Exibir, &de.Ocultos); err != nil {
			return err
		}
		if de.Exibir == x.Exibir && slices.Equal(de.Ocultos, x.Ocultos) {
			return nil
		}
		if _, err := tx.Exec(ctx, `UPDATE lojas SET exibir = $2, ocultos = $3 WHERE id = $1`, loja, x.Exibir, x.Ocultos); err != nil {
			return err
		}
		return auditoria.Registrar(ctx, tx, auditoria.Registro{Usuario: ator, Loja: loja, Acao: "loja.mudou_exibicao", Alvo: loja, De: de, Para: x})
	})
	return database.Traduzir(err, "", "")
}

// Logo devolve a chave da imagem, ou vazio.
func (e *Empresas) Logo(ctx context.Context, loja string) (chave string, err error) {
	err = e.db.QueryRow(ctx, `SELECT COALESCE(logo, '') FROM lojas WHERE id = $1`, loja).Scan(&chave)
	return chave, database.Traduzir(err, "", "")
}

// TrocarLogo devolve a chave anterior, para quem chama apagar o arquivo. Uma chave vazia tira o logo.
func (e *Empresas) TrocarLogo(ctx context.Context, ator, loja, chave string) (anterior string, err error) {
	err = pgx.BeginFunc(ctx, e.db, func(tx pgx.Tx) error {
		if err := tx.QueryRow(ctx, `SELECT COALESCE(logo, '') FROM lojas WHERE id = $1 FOR UPDATE`, loja).Scan(&anterior); err != nil {
			return err
		}
		if anterior == chave {
			return nil
		}
		if _, err := tx.Exec(ctx, `UPDATE lojas SET logo = NULLIF($2, '') WHERE id = $1`, loja, chave); err != nil {
			return err
		}
		return auditoria.Registrar(ctx, tx, auditoria.Registro{Usuario: ator, Loja: loja, Acao: "loja.mudou_logo", Alvo: loja,
			De: dados{"logo": anterior}, Para: dados{"logo": chave}})
	})
	return anterior, database.Traduzir(err, "", "")
}
