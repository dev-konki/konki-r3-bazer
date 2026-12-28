package produtos

import (
	"strings"
	"unicode/utf8"

	"konkilojaslocais/backend/internal/catalogo"
	"konkilojaslocais/backend/internal/regras"
	"konkilojaslocais/backend/internal/slug"
)

type Caracteristica struct {
	Nome  string `json:"nome"`
	Valor string `json:"valor"`
}

type Variacao struct {
	Nome    string   `json:"nome"`
	Valores []string `json:"valores"`
}

// Campos que a loja preenche.
type Campos struct {
	Nome           string `json:"nome"`
	Descricao      string `json:"descricao"`
	Marca          string `json:"marca"`
	Referencia     string `json:"referencia"`
	SubcategoriaID string `json:"subcategoriaId"`
	// Nulo quando a loja prefere informar o preço no contato.
	PrecoCentavos *int64 `json:"precoCentavos"`
	Disponivel    bool   `json:"disponivel"`
	// Falso deixa o produto fora de toda promoção.
	AceitaPromocao  bool             `json:"aceitaPromocao"`
	AceitaCupom     bool             `json:"aceitaCupom"` // falso recusa todos, também os da plataforma
	Lancamento      bool             `json:"lancamento"`  // mostra "Lançamento" no cartão, até a loja desmarcar
	Tags            []string         `json:"tags"`
	Caracteristicas []Caracteristica `json:"caracteristicas"`
	Variacoes       []Variacao       `json:"variacoes"`
}

const (
	maximoTags            = 10
	maximoCaracteristicas = 20
	maximoVariacoes       = 5
	maximoOpcoes          = 50
)

func limpar(texto *string) { *texto = strings.Join(strings.Fields(*texto), " ") }

func cabe(texto string, maximo int) bool { return utf8.RuneCountInString(texto) <= maximo }

func (c *Campos) conferir() error {
	limpar(&c.Nome)
	limpar(&c.Marca)
	limpar(&c.Referencia)
	c.Descricao = strings.TrimSpace(c.Descricao) // as quebras de linha ficam
	switch {
	case c.Nome == "" || !cabe(c.Nome, 120):
		return regras.Recusa("Informe o nome, com até 120 letras.")
	case slug.Criar(c.Nome) == "":
		return regras.Recusa("O nome precisa de letras ou números.")
	case !cabe(c.Descricao, 5000):
		return regras.Recusa("A descrição pode ter até 5.000 letras.")
	case !cabe(c.Marca, 60):
		return regras.Recusa("A marca pode ter até 60 letras.")
	case !cabe(c.Referencia, 60):
		return regras.Recusa("A referência pode ter até 60 letras.")
	case c.PrecoCentavos != nil && (*c.PrecoCentavos < 1 || *c.PrecoCentavos > 100_000_000):
		return regras.Recusa("O preço deve ficar entre R$ 0,01 e R$ 1.000.000. Deixe vazio para informar no contato.")
	}
	if err := c.conferirTags(); err != nil {
		return err
	}
	if err := c.conferirCaracteristicas(); err != nil {
		return err
	}
	return c.conferirVariacoes()
}

// conferirTags deixa as tags em minúsculas e tira as repetidas, mesmo com outra grafia.
func (c *Campos) conferirTags() error {
	tags, vistas := []string{}, map[string]bool{}
	for _, t := range c.Tags {
		if strings.TrimSpace(t) == "" {
			continue
		}
		t, chave, err := catalogo.ConferirTag(t)
		if err != nil {
			return err
		}
		if !vistas[chave] {
			vistas[chave] = true
			tags = append(tags, t)
		}
	}
	if len(tags) > maximoTags {
		return regras.Recusa("Use até 10 tags.")
	}
	c.Tags = tags
	return nil
}

func (c *Campos) conferirCaracteristicas() error {
	lista := []Caracteristica{}
	for _, x := range c.Caracteristicas {
		limpar(&x.Nome)
		limpar(&x.Valor)
		if x == (Caracteristica{}) {
			continue // linha deixada em branco
		}
		if x.Nome == "" || x.Valor == "" || !cabe(x.Nome, 40) || !cabe(x.Valor, 200) {
			return regras.Recusa("Cada característica precisa de nome, com até 40 letras, e valor, com até 200.")
		}
		lista = append(lista, x)
	}
	if len(lista) > maximoCaracteristicas {
		return regras.Recusa("Use até 20 características.")
	}
	c.Caracteristicas = lista
	return nil
}

func (c *Campos) conferirVariacoes() error {
	lista, nomes := []Variacao{}, map[string]bool{}
	for _, v := range c.Variacoes {
		limpar(&v.Nome)
		valores, vistos := []string{}, map[string]bool{}
		for _, o := range v.Valores {
			limpar(&o)
			if o == "" || vistos[strings.ToLower(o)] {
				continue
			}
			if !cabe(o, 40) {
				return regras.Recusa("Cada opção pode ter até 40 letras.")
			}
			vistos[strings.ToLower(o)] = true
			valores = append(valores, o)
		}
		if v.Nome == "" && len(valores) == 0 {
			continue
		}
		if v.Nome == "" || len(valores) == 0 || !cabe(v.Nome, 40) {
			return regras.Recusa("Cada variação precisa de tipo, com até 40 letras, e de pelo menos uma opção.")
		}
		if len(valores) > maximoOpcoes {
			return regras.Recusa("Use até 50 opções em cada variação.")
		}
		if nomes[strings.ToLower(v.Nome)] {
			return regras.Recusa("Há duas variações do mesmo tipo. Junte as opções em uma só.")
		}
		nomes[strings.ToLower(v.Nome)] = true
		lista = append(lista, Variacao{v.Nome, valores})
	}
	if len(lista) > maximoVariacoes {
		return regras.Recusa("Use até 5 variações.")
	}
	c.Variacoes = lista
	return nil
}

// paraBusca deixa o texto em palavras minúsculas e sem acento.
func paraBusca(texto string) string { return strings.ReplaceAll(slug.Criar(texto), "-", " ") }
