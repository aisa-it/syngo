// Package mail отправляет письма через SMTP: подтверждение адреса при
// добавлении email (3PID) и уведомления о непрочитанном (email-пушеры).
// Параметры - как секция email: Synapse (smtp_host, smtp_port, smtp_user,
// smtp_pass, force_tls, require_transport_security, enable_tls, tlsname,
// notif_from).
package mail

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/tls"
	"encoding/hex"
	"errors"
	"fmt"
	"mime"
	"mime/quotedprintable"
	"net"
	netmail "net/mail"
	"net/smtp"
	"sort"
	"strconv"
	"strings"
	"time"
)

// Config - SMTP-сервер и отправитель.
type Config struct {
	Host string
	Port int
	// User, Pass - логин SMTP (пусто - без авторизации).
	User, Pass string
	// ForceTLS - TLS с первого байта (SMTPS, обычно порт 465).
	ForceTLS bool
	// RequireTransportSecurity - без STARTTLS не отправлять.
	RequireTransportSecurity bool
	// EnableTLS - STARTTLS, если сервер его предлагает (по умолчанию в Synapse - да).
	EnableTLS bool
	// TLSName - имя для проверки сертификата (пусто - Host).
	TLSName string
	// From - отправитель (notif_from): "Имя <адрес>".
	From string
	// Timeout - на соединение и отправку одного письма.
	Timeout time.Duration
	// InsecureSkipVerify - не проверять сертификат (только тесты).
	InsecureSkipVerify bool
}

// Message - письмо: текст и HTML-версия (HTML можно не задавать).
type Message struct {
	To      string
	Subject string
	Text    string
	HTML    string
	// Headers - дополнительные заголовки (List-Unsubscribe); значения с переводом
	// строки отбрасываются.
	Headers map[string]string
}

// Sender отправляет письма.
type Sender interface {
	Send(ctx context.Context, msg Message) error
}

// ErrNoTransportSecurity - сервер не предлагает STARTTLS, а он обязателен.
var ErrNoTransportSecurity = errors.New("mail: SMTP server does not offer STARTTLS")

// SMTPSender - отправка через SMTP.
type SMTPSender struct {
	cfg  Config
	from *netmail.Address
}

// NewSMTPSender проверяет отправителя и создает отправку.
func NewSMTPSender(cfg Config) (*SMTPSender, error) {
	from, err := netmail.ParseAddress(cfg.From)
	if err != nil {
		return nil, fmt.Errorf("mail: notif_from %q: %w", cfg.From, err)
	}

	if cfg.Port == 0 {
		cfg.Port = 25
	}

	if cfg.Timeout <= 0 {
		cfg.Timeout = 30 * time.Second
	}

	return &SMTPSender{cfg: cfg, from: from}, nil
}

// Send отправляет письмо.
func (s *SMTPSender) Send(ctx context.Context, msg Message) error {
	to, err := netmail.ParseAddress(msg.To)
	if err != nil {
		return fmt.Errorf("mail: recipient %q: %w", msg.To, err)
	}

	ctx, cancel := context.WithTimeout(ctx, s.cfg.Timeout)
	defer cancel()

	addr := net.JoinHostPort(s.cfg.Host, strconv.Itoa(s.cfg.Port))
	tlsConfig := &tls.Config{ServerName: s.tlsName(), MinVersion: tls.VersionTLS12, InsecureSkipVerify: s.cfg.InsecureSkipVerify} //nolint:gosec // только тесты

	dialer := &net.Dialer{}

	conn, err := dialer.DialContext(ctx, "tcp", addr)
	if err != nil {
		return fmt.Errorf("mail: connect %s: %w", addr, err)
	}

	if deadline, ok := ctx.Deadline(); ok {
		_ = conn.SetDeadline(deadline)
	}

	if s.cfg.ForceTLS {
		tlsConn := tls.Client(conn, tlsConfig)
		if err := tlsConn.HandshakeContext(ctx); err != nil {
			_ = conn.Close()

			return fmt.Errorf("mail: tls %s: %w", addr, err)
		}

		conn = tlsConn
	}

	client, err := smtp.NewClient(conn, s.cfg.Host)
	if err != nil {
		_ = conn.Close()

		return fmt.Errorf("mail: smtp %s: %w", addr, err)
	}

	defer func() { _ = client.Close() }()

	if !s.cfg.ForceTLS {
		starttls, _ := client.Extension("STARTTLS")

		switch {
		case starttls && s.cfg.EnableTLS:
			if err := client.StartTLS(tlsConfig); err != nil {
				return fmt.Errorf("mail: starttls: %w", err)
			}
		case s.cfg.RequireTransportSecurity:
			return ErrNoTransportSecurity
		}
	}

	if s.cfg.User != "" {
		if err := client.Auth(smtp.PlainAuth("", s.cfg.User, s.cfg.Pass, s.cfg.Host)); err != nil {
			return fmt.Errorf("mail: auth: %w", err)
		}
	}

	if err := client.Mail(s.from.Address); err != nil {
		return fmt.Errorf("mail: MAIL FROM: %w", err)
	}

	if err := client.Rcpt(to.Address); err != nil {
		return fmt.Errorf("mail: RCPT TO: %w", err)
	}

	w, err := client.Data()
	if err != nil {
		return fmt.Errorf("mail: DATA: %w", err)
	}

	if _, err := w.Write(Compose(s.from, to, msg)); err != nil {
		return fmt.Errorf("mail: write: %w", err)
	}

	if err := w.Close(); err != nil {
		return fmt.Errorf("mail: send: %w", err)
	}

	return client.Quit()
}

func (s *SMTPSender) tlsName() string {
	if s.cfg.TLSName != "" {
		return s.cfg.TLSName
	}

	return s.cfg.Host
}

// Compose собирает письмо (заголовки и MIME): текст, а с HTML -
// multipart/alternative; темы и имена - UTF-8.
func Compose(from, to *netmail.Address, msg Message) []byte {
	var b bytes.Buffer

	header := func(key, value string) {
		b.WriteString(key + ": " + value + "\r\n")
	}

	header("From", from.String())
	header("To", to.String())
	header("Subject", mime.QEncoding.Encode("utf-8", msg.Subject))
	header("Date", time.Now().Format(time.RFC1123Z))
	header("Message-ID", "<"+randomToken(16)+"@"+domainOf(from.Address)+">")
	header("MIME-Version", "1.0")

	keys := make([]string, 0, len(msg.Headers))
	for key := range msg.Headers {
		keys = append(keys, key)
	}

	sort.Strings(keys)

	for _, key := range keys {
		value := msg.Headers[key]
		if key != "" && !strings.ContainsAny(key, "\r\n: ") && !strings.ContainsAny(value, "\r\n") {
			header(key, value)
		}
	}

	part := func(contentType, body string) {
		b.WriteString("Content-Type: " + contentType + "; charset=UTF-8\r\n")
		b.WriteString("Content-Transfer-Encoding: quoted-printable\r\n\r\n")

		qp := quotedprintable.NewWriter(&b)
		_, _ = qp.Write([]byte(body))
		_ = qp.Close()

		b.WriteString("\r\n")
	}

	if msg.HTML == "" {
		part("text/plain", msg.Text)

		return b.Bytes()
	}

	boundary := "syngo-" + randomToken(12)
	header("Content-Type", `multipart/alternative; boundary="`+boundary+`"`)
	b.WriteString("\r\n")

	b.WriteString("--" + boundary + "\r\n")
	part("text/plain", msg.Text)
	b.WriteString("--" + boundary + "\r\n")
	part("text/html", msg.HTML)
	b.WriteString("--" + boundary + "--\r\n")

	return b.Bytes()
}

func randomToken(n int) string {
	buf := make([]byte, n)
	_, _ = rand.Read(buf)

	return hex.EncodeToString(buf)
}

func domainOf(address string) string {
	if at := strings.LastIndex(address, "@"); at >= 0 {
		return address[at+1:]
	}

	return "localhost"
}
