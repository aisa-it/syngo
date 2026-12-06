// Package mailtest - SMTP-сервер в памяти для тестов: принимает письма без
// TLS и авторизации и отдает их тесту.
package mailtest

import (
	"bufio"
	"context"
	"io"
	"mime"
	"mime/multipart"
	"mime/quotedprintable"
	"net"
	netmail "net/mail"
	"strings"
	"sync"
	"testing"
	"time"
)

// Mail - принятое письмо.
type Mail struct {
	From, To string
	Subject  string
	Text     string
	HTML     string
	Raw      string
}

// Server - SMTP-сервер на 127.0.0.1.
type Server struct {
	listener net.Listener
	mu       sync.Mutex
	mails    []Mail
	notify   chan struct{}
}

// Start запускает сервер; останавливается вместе с тестом.
func Start(t testing.TB) *Server {
	t.Helper()

	listener, err := (&net.ListenConfig{}).Listen(context.Background(), "tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("mailtest: listen: %v", err)
	}

	s := &Server{listener: listener, notify: make(chan struct{}, 100)}

	go s.serve()

	t.Cleanup(func() { _ = listener.Close() })

	return s
}

// Port - порт сервера.
func (s *Server) Port() int {
	addr, _ := s.listener.Addr().(*net.TCPAddr)

	return addr.Port
}

// Mails - принятые письма.
func (s *Server) Mails() []Mail {
	s.mu.Lock()
	defer s.mu.Unlock()

	return append([]Mail(nil), s.mails...)
}

// Wait ждет n писем (или timeout) и возвращает принятые.
func (s *Server) Wait(n int, timeout time.Duration) []Mail {
	deadline := time.After(timeout)

	for {
		if mails := s.Mails(); len(mails) >= n {
			return mails
		}

		select {
		case <-s.notify:
		case <-deadline:
			return s.Mails()
		}
	}
}

func (s *Server) serve() {
	for {
		conn, err := s.listener.Accept()
		if err != nil {
			return
		}

		go s.handle(conn)
	}
}

func (s *Server) handle(conn net.Conn) {
	defer func() { _ = conn.Close() }()

	r := bufio.NewReader(conn)
	reply := func(line string) { _, _ = conn.Write([]byte(line + "\r\n")) }

	reply("220 mailtest ESMTP")

	var mail Mail

	for {
		line, err := r.ReadString('\n')
		if err != nil {
			return
		}

		cmd := strings.ToUpper(strings.TrimSpace(line))

		switch {
		case strings.HasPrefix(cmd, "EHLO"), strings.HasPrefix(cmd, "HELO"):
			reply("250 mailtest")
		case strings.HasPrefix(cmd, "MAIL FROM:"):
			mail = Mail{From: strings.Trim(strings.TrimSpace(line)[len("MAIL FROM:"):], "<> ")}
			reply("250 OK")
		case strings.HasPrefix(cmd, "RCPT TO:"):
			mail.To = strings.Trim(strings.TrimSpace(line)[len("RCPT TO:"):], "<> ")
			reply("250 OK")
		case cmd == "DATA":
			reply("354 go ahead")

			var data strings.Builder

			for {
				dataLine, err := r.ReadString('\n')
				if err != nil {
					return
				}

				if dataLine == ".\r\n" {
					break
				}

				data.WriteString(strings.TrimPrefix(dataLine, "."))
			}

			mail.Raw = data.String()
			parse(&mail)

			s.mu.Lock()
			s.mails = append(s.mails, mail)
			s.mu.Unlock()

			select {
			case s.notify <- struct{}{}:
			default:
			}

			reply("250 OK")
		case cmd == "QUIT":
			reply("221 bye")

			return
		case cmd == "RSET", cmd == "NOOP":
			reply("250 OK")
		default:
			reply("502 not implemented")
		}
	}
}

// parse разбирает тему и тела письма.
func parse(mail *Mail) {
	msg, err := netmail.ReadMessage(strings.NewReader(mail.Raw))
	if err != nil {
		return
	}

	decoder := new(mime.WordDecoder)
	if subject, err := decoder.DecodeHeader(msg.Header.Get("Subject")); err == nil {
		mail.Subject = subject
	}

	mediaType, params, err := mime.ParseMediaType(msg.Header.Get("Content-Type"))
	if err != nil {
		return
	}

	if !strings.HasPrefix(mediaType, "multipart/") {
		mail.Text = decodeBody(msg.Body, msg.Header.Get("Content-Transfer-Encoding"))

		return
	}

	reader := multipart.NewReader(msg.Body, params["boundary"])

	for {
		part, err := reader.NextPart()
		if err != nil {
			return
		}

		body := decodeBody(part, part.Header.Get("Content-Transfer-Encoding"))

		if strings.HasPrefix(part.Header.Get("Content-Type"), "text/html") {
			mail.HTML = body
		} else {
			mail.Text = body
		}
	}
}

func decodeBody(r io.Reader, encoding string) string {
	if strings.EqualFold(encoding, "quoted-printable") {
		r = quotedprintable.NewReader(r)
	}

	body, _ := io.ReadAll(r)

	return string(body)
}
