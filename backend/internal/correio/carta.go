package correio

import (
	"html/template"
	"strings"
)

// Carta é o conteúdo de um e-mail. Dela saem o texto puro e o HTML, que assim dizem sempre a mesma coisa.
type Carta struct {
	Saudacao string
	Blocos   []Bloco
	// Por que a pessoa recebe a mensagem.
	Rodape string
}

// Bloco é um parágrafo. Título e link são opcionais.
type Bloco struct{ Titulo, Texto, Link string }

// Escrever monta a mensagem nos dois formatos.
func (c Carta) Escrever(nome, email, assunto string) (Mensagem, error) {
	var texto, html strings.Builder
	texto.WriteString(c.Saudacao + "\n")
	for _, b := range c.Blocos {
		texto.WriteString("\n")
		for _, linha := range []string{b.Titulo, b.Texto, b.Link} {
			if linha != "" {
				texto.WriteString(linha + "\n")
			}
		}
	}
	texto.WriteString("\n--\n" + c.Rodape + "\n")
	err := pagina.Execute(&html, c)
	return Mensagem{Nome: nome, Email: email, Assunto: assunto, Texto: texto.String(), HTML: html.String()}, err
}

// As cores são as de frontend/app/assets/css/main.css. O estilo vai em cada elemento e a estrutura é de tabelas porque
// muitos leitores de e-mail ignoram o resto. O nome é texto: quase todos bloqueiam imagens, e nenhum grande mostra SVG.
var pagina = template.Must(template.New("carta").Parse(`<!DOCTYPE html>
<html lang="pt-BR">
<head><meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1"><meta name="color-scheme" content="light only"><title>Konki</title></head>
<body style="margin:0;padding:0;background-color:#f5f5f5">
<table role="presentation" width="100%" cellpadding="0" cellspacing="0" bgcolor="#f5f5f5"><tr><td align="center" style="padding:24px 12px">
<table role="presentation" width="100%" cellpadding="0" cellspacing="0" bgcolor="#ffffff" style="max-width:560px;border:1px solid #e0e0e0;font-family:Arial,Helvetica,sans-serif;font-size:16px;line-height:24px;color:#1a1a1a">
<tr><td bgcolor="#1a1a1a" style="padding:16px 24px;font-size:22px;line-height:28px;font-weight:bold;color:#ffffff">Konki</td></tr>
<tr><td style="padding:24px 24px 0">{{.Saudacao}}</td></tr>
{{range .Blocos}}<tr><td style="padding:20px 24px 0;word-break:break-word">
{{with .Titulo}}<h2 style="margin:0 0 4px;font-size:18px;line-height:24px;color:#1a1a1a">{{.}}</h2>{{end}}
<p style="margin:0;white-space:pre-line">{{.Texto}}</p>
{{with .Link}}<table role="presentation" cellpadding="0" cellspacing="0" style="margin-top:12px"><tr><td bgcolor="#1a1a1a" style="border-radius:4px"><a href="{{.}}" style="display:inline-block;padding:10px 18px;font-weight:bold;color:#ffffff;text-decoration:none">Abrir no painel</a></td></tr></table>{{end}}
</td></tr>
{{end}}<tr><td style="padding:28px 24px 24px"><p style="margin:0;padding-top:16px;border-top:1px solid #e0e0e0;font-size:13px;line-height:20px;color:#5f5f5f">{{.Rodape}}</p></td></tr>
</table>
</td></tr></table>
</body>
</html>
`))
