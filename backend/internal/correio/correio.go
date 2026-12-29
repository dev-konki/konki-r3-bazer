// Package correio envia e-mails por SMTP.
package correio

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/tls"
	"errors"
	"fmt"
	"io"
	"mime"
	"mime/multipart"
	"mime/quotedprintable"
	"net"
	"net/mail"
	"net/smtp"
	"net/textproto"
	"strings"
	"time"
)

// ErrForaDoAr é a falha do servidor, e não de um destinatário. Não adianta tentar os outros agora.
var ErrForaDoAr = errors.New("servidor de e-mail fora do ar")

type Mensagem struct {
	Nome, Email string // de quem recebe
	Assunto     string
	Texto       string
	HTML        string // opcional; vai junto do texto
}

type SMTP struct {
	Endereco string // servidor:porta
	// Opcionais. Com eles, a conexão precisa ser cifrada.
	Usuario, Senha string
	Remetente      mail.Address
	// Opcional. Vazio, a resposta vai para o remetente.
	ResponderA func(context.Context) (string, error)
}

func (s *SMTP) Enviar(ctx context.Context, m Mensagem) error {
	var resposta string
	if s.ResponderA != nil {
		var err error
		if resposta, err = s.ResponderA(ctx); err != nil {
			return err
		}
	}
	corpo, err := s.montar(m, resposta, time.Now())
	if err != nil {
		return err
	}
	servidor, porta, err := net.SplitHostPort(s.Endereco)
	if err != nil {
		return err
	}
	conn, err := (&net.Dialer{Timeout: 10 * time.Second}).DialContext(ctx, "tcp", s.Endereco)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrForaDoAr, err)
	}
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(30 * time.Second))
	cifra := &tls.Config{ServerName: servidor}
	if porta == "465" {
		conn = tls.Client(conn, cifra)
	}
	c, err := smtp.NewClient(conn, servidor)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrForaDoAr, err)
	}
	if ok, _ := c.Extension("STARTTLS"); ok && porta != "465" {
		if err := c.StartTLS(cifra); err != nil {
			return fmt.Errorf("%w: %w", ErrForaDoAr, err)
		}
	}
	if s.Usuario != "" {
		// PlainAuth recusa mandar a senha sem cifra.
		if err := c.Auth(smtp.PlainAuth("", s.Usuario, s.Senha, servidor)); err != nil {
			return fmt.Errorf("%w: %w", ErrForaDoAr, err)
		}
	}
	if err := c.Mail(s.Remetente.Address); err != nil {
		return err
	}
	if err := c.Rcpt(m.Email); err != nil {
		return err
	}
	w, err := c.Data()
	if err != nil {
		return err
	}
	if _, err := w.Write(corpo); err != nil {
		return err
	}
	if err := w.Close(); err != nil {
		return err
	}
	// O servidor já aceitou: uma falha ao se despedir não pode virar um segundo envio.
	_ = c.Quit()
	return nil
}

func (s *SMTP) montar(m Mensagem, resposta string, agora time.Time) ([]byte, error) {
	if e, err := mail.ParseAddress(m.Email); err != nil || e.Address != m.Email {
		return nil, fmt.Errorf("e-mail inválido")
	}
	_, dominio, _ := strings.Cut(s.Remetente.Address, "@")
	var b bytes.Buffer
	if resposta != "" {
		b.WriteString("Reply-To: " + (&mail.Address{Address: resposta}).String() + "\r\n")
	}
	for _, c := range [][2]string{
		{"From", s.Remetente.String()},
		{"To", (&mail.Address{Name: m.Nome, Address: m.Email}).String()},
		{"Subject", mime.QEncoding.Encode("utf-8", strings.Join(strings.Fields(m.Assunto), " "))},
		{"Date", agora.Format(time.RFC1123Z)},
		{"Message-ID", "<" + rand.Text() + "@" + dominio + ">"},
		{"Auto-Submitted", "auto-generated"},
		{"MIME-Version", "1.0"},
	} {
		b.WriteString(c[0] + ": " + c[1] + "\r\n")
	}
	if m.HTML == "" {
		b.WriteString("Content-Type: " + textoPuro + "\r\nContent-Transfer-Encoding: quoted-printable\r\n\r\n")
		err := codificar(&b, m.Texto)
		return b.Bytes(), err
	}
	partes := multipart.NewWriter(&b)
	b.WriteString("Content-Type: multipart/alternative; boundary=" + partes.Boundary() + "\r\n\r\n")
	// Quem lê mostra a última que entende.
	for _, x := range [][2]string{{textoPuro, m.Texto}, {"text/html; charset=utf-8", m.HTML}} {
		w, err := partes.CreatePart(textproto.MIMEHeader{"Content-Type": {x[0]}, "Content-Transfer-Encoding": {"quoted-printable"}})
		if err != nil {
			return nil, err
		}
		if err := codificar(w, x[1]); err != nil {
			return nil, err
		}
	}
	err := partes.Close()
	return b.Bytes(), err
}

const textoPuro = "text/plain; charset=utf-8"

func codificar(b io.Writer, texto string) error {
	w := quotedprintable.NewWriter(b)
	if _, err := w.Write([]byte(strings.ReplaceAll(texto, "\n", "\r\n"))); err != nil {
		return err
	}
	// O fim do texto só chega a b ao fechar.
	return w.Close()
}
