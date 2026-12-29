package correio

import (
	"context"
	"io"
	"mime"
	"mime/multipart"
	"net/mail"
	"strings"
	"testing"
)

var carta = Carta{
	Saudacao: "Olá, Zé.",
	Blocos:   []Bloco{{"Licença <vencida>", "Renove\n<script>já</script>", "https://site/painel/loja/plano"}, {Texto: "Sem título nem link."}},
	Rodape:   "Você faz parte da loja.",
}

func TestEscrever(t *testing.T) {
	m, err := carta.Escrever("Zé", "ze@x.com", "Licença")
	if err != nil {
		t.Fatal(err)
	}
	quer := "Olá, Zé.\n\nLicença <vencida>\nRenove\n<script>já</script>\nhttps://site/painel/loja/plano\n\nSem título nem link.\n\n--\nVocê faz parte da loja.\n"
	if m.Texto != quer {
		t.Errorf("texto = %q", m.Texto)
	}
	// O que a loja ou a moderação escreveu não pode virar parte da página.
	if strings.Contains(m.HTML, "<script") || !strings.Contains(m.HTML, "Licença &lt;vencida&gt;") {
		t.Errorf("o texto não foi protegido: %s", m.HTML)
	}
	if n := strings.Count(m.HTML, "<a "); n != 1 || !strings.Contains(m.HTML, `href="https://site/painel/loja/plano"`) || strings.Count(m.HTML, "<h2") != 1 {
		t.Errorf("título e link só onde existem: %s", m.HTML)
	}
}

func TestEnviarNosDoisFormatos(t *testing.T) {
	endereco, recebido := servidorFalso(t, "")
	c, err := carta.Escrever("Zé", "ze@x.com", "Licença")
	if err != nil {
		t.Fatal(err)
	}
	if err := (&SMTP{Endereco: endereco, Remetente: remetente}).Enviar(context.Background(), c); err != nil {
		t.Fatal(err)
	}
	m, err := mail.ReadMessage(strings.NewReader(<-recebido))
	if err != nil {
		t.Fatal(err)
	}
	tipo, p, err := mime.ParseMediaType(m.Header.Get("Content-Type"))
	if err != nil || tipo != "multipart/alternative" {
		t.Fatalf("tipo = %q, %v", tipo, err)
	}
	// O leitor de e-mail mostra a última parte que entende: o HTML vem depois.
	r := multipart.NewReader(m.Body, p["boundary"])
	for _, x := range [][2]string{{"text/plain", c.Texto}, {"text/html", c.HTML}} {
		parte, err := r.NextPart()
		if err != nil {
			t.Fatal(err)
		}
		corpo, err := io.ReadAll(parte) // o pacote já desfaz o quoted-printable
		if err != nil || !strings.HasPrefix(parte.Header.Get("Content-Type"), x[0]) || strings.ReplaceAll(string(corpo), "\r\n", "\n") != x[1] {
			t.Errorf("%s = %q, %v", x[0], corpo, err)
		}
	}
	if _, err := r.NextPart(); err != io.EOF {
		t.Errorf("sobrou uma parte: %v", err)
	}
}
