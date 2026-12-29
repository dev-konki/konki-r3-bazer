package correio

import (
	"bufio"
	"context"
	"errors"
	"io"
	"mime"
	"mime/quotedprintable"
	"net"
	"net/mail"
	"strings"
	"testing"
)

// servidorFalso atende uma conexão e devolve o que recebeu depois de DATA.
func servidorFalso(t *testing.T, recusa string) (endereco string, recebido chan string) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { l.Close() })
	recebido = make(chan string, 1)
	go func() {
		c, err := l.Accept()
		if err != nil {
			return
		}
		defer c.Close()
		r := bufio.NewReader(c)
		dizer := func(s string) { io.WriteString(c, s+"\r\n") }
		dizer("220 pronto")
		for {
			linha, err := r.ReadString('\n')
			if err != nil {
				return
			}
			switch {
			case recusa != "" && strings.HasPrefix(linha, recusa):
				dizer("550 não")
			case strings.HasPrefix(linha, "DATA"):
				dizer("354 mande")
				var b strings.Builder
				for {
					l, err := r.ReadString('\n')
					if err != nil || l == ".\r\n" {
						break
					}
					b.WriteString(strings.TrimPrefix(l, ".")) // o SMTP dobra o ponto no começo da linha
				}
				recebido <- b.String()
				dizer("250 ok")
			case strings.HasPrefix(linha, "QUIT"):
				dizer("221 tchau")
				return
			default:
				dizer("250 ok")
			}
		}
	}()
	return l.Addr().String(), recebido
}

var remetente = mail.Address{Name: "Konki", Address: "avisos@konki.localhost"}

func TestEnviar(t *testing.T) {
	endereco, recebido := servidorFalso(t, "")
	s := &SMTP{Endereco: endereco, Remetente: remetente}
	err := s.Enviar(context.Background(), Mensagem{Nome: "Zé Ção", Email: "ze@x.com", Assunto: "Licença\r\nBcc: outro@x.com", Texto: "Olá, Zé.\n.\nFim"})
	if err != nil {
		t.Fatal(err)
	}
	m, err := mail.ReadMessage(strings.NewReader(<-recebido))
	if err != nil {
		t.Fatal(err)
	}
	if para, err := m.Header.AddressList("To"); err != nil || para[0].Name != "Zé Ção" || para[0].Address != "ze@x.com" {
		t.Errorf("para = %v, %v", para, err)
	}
	// O assunto não pode criar outro cabeçalho.
	if a, _ := new(mime.WordDecoder).DecodeHeader(m.Header.Get("Subject")); a != "Licença Bcc: outro@x.com" || m.Header.Get("Bcc") != "" {
		t.Errorf("assunto = %q, bcc = %q", a, m.Header.Get("Bcc"))
	}
	texto, _ := io.ReadAll(quotedprintable.NewReader(m.Body))
	if strings.TrimSpace(string(texto)) != "Olá, Zé.\r\n.\r\nFim" {
		t.Errorf("texto = %q", texto)
	}
}

func TestParaOndeVaiAResposta(t *testing.T) {
	falha := errors.New("banco fora do ar")
	for _, x := range []struct {
		para, quer string
		err        error
	}{{"", "", nil}, {"oi@konki.com", "<oi@konki.com>", nil}, {"", "", falha}} {
		endereco, recebido := servidorFalso(t, "")
		s := &SMTP{Endereco: endereco, Remetente: remetente, ResponderA: func(context.Context) (string, error) { return x.para, x.err }}
		if err := s.Enviar(context.Background(), Mensagem{Nome: "Ana", Email: "ana@x.com", Assunto: "a", Texto: "b"}); !errors.Is(err, x.err) {
			t.Fatalf("%+v: %v", x, err)
		}
		if x.err != nil {
			continue
		}
		m, err := mail.ReadMessage(strings.NewReader(<-recebido))
		if err != nil {
			t.Fatal(err)
		}
		if r := m.Header.Get("Reply-To"); r != x.quer {
			t.Errorf("responder a = %q, esperado %q", r, x.quer)
		}
	}
}

func TestFalhasDoEnvio(t *testing.T) {
	ctx := context.Background()
	m := Mensagem{Nome: "Ana", Email: "ana@x.com", Assunto: "a", Texto: "b"}
	endereco, _ := servidorFalso(t, "RCPT")
	if err := (&SMTP{Endereco: endereco, Remetente: remetente}).Enviar(ctx, m); err == nil || errors.Is(err, ErrForaDoAr) {
		t.Errorf("destinatário recusado = %v", err)
	}
	l, _ := net.Listen("tcp", "127.0.0.1:0")
	l.Close()
	if err := (&SMTP{Endereco: l.Addr().String(), Remetente: remetente}).Enviar(ctx, m); !errors.Is(err, ErrForaDoAr) {
		t.Errorf("fora do ar = %v", err)
	}
	m.Email = "ana@x.com\r\nBcc: b@x.com"
	if err := (&SMTP{Endereco: endereco, Remetente: remetente}).Enviar(ctx, m); err == nil {
		t.Error("aceitou um e-mail com quebra de linha")
	}
}
