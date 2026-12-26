// Package correo envía mensajes de texto por SMTP.
package correo

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/tls"
	"errors"
	"fmt"
	"mime"
	"mime/quotedprintable"
	"net"
	"net/mail"
	"net/smtp"
	"time"
)

// Servidor es la cuenta desde la que se envía.
type Servidor struct {
	Direccion      string // host:puerto
	Usuario, Clave string // vacíos en el buzón simulado
	Remitente      string
}

// Enviar manda un mensaje. Con usuario, exige cifrar la conexión.
func (s Servidor) Enviar(ctx context.Context, para, asunto, texto string) error {
	if _, err := mail.ParseAddress(para); err != nil {
		return errors.New("el destinatario no es un correo válido")
	}
	host, _, err := net.SplitHostPort(s.Direccion)
	if err != nil {
		return err
	}
	conn, err := (&net.Dialer{Timeout: 5 * time.Second}).DialContext(ctx, "tcp", s.Direccion)
	if err != nil {
		return err
	}
	conn.SetDeadline(time.Now().Add(10 * time.Second))
	c, err := smtp.NewClient(conn, host)
	if err != nil {
		conn.Close()
		return err
	}
	defer c.Close()
	if s.Usuario != "" {
		if err := c.StartTLS(&tls.Config{ServerName: host}); err != nil {
			return fmt.Errorf("cifrar la conexión: %w", err)
		}
		if err := c.Auth(smtp.PlainAuth("", s.Usuario, s.Clave, host)); err != nil {
			return err
		}
	}
	if err := errors.Join(c.Mail(s.Remitente), c.Rcpt(para)); err != nil {
		return err
	}
	w, err := c.Data()
	if err != nil {
		return err
	}
	if _, err := w.Write(s.componer(para, asunto, texto)); err != nil {
		return err
	}
	if err := w.Close(); err != nil {
		return err
	}
	return c.Quit()
}

func (s Servidor) componer(para, asunto, texto string) []byte {
	var b bytes.Buffer
	for _, h := range [][2]string{
		{"From", (&mail.Address{Name: "Plataforma", Address: s.Remitente}).String()},
		{"To", (&mail.Address{Address: para}).String()},
		{"Subject", mime.QEncoding.Encode("utf-8", asunto)}, // codifica también los saltos de línea
		{"Date", time.Now().Format(time.RFC1123Z)},
		{"Message-ID", "<" + rand.Text() + "@plataforma>"},
		{"MIME-Version", "1.0"},
		{"Content-Type", "text/plain; charset=utf-8"},
		{"Content-Transfer-Encoding", "quoted-printable"},
	} {
		fmt.Fprintf(&b, "%s: %s\r\n", h[0], h[1])
	}
	b.WriteString("\r\n")
	q := quotedprintable.NewWriter(&b)
	q.Write([]byte(texto))
	q.Close()
	return b.Bytes()
}
