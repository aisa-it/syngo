package mail_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/aisa-it/syngo/internal/mail"
	"github.com/aisa-it/syngo/internal/mail/mailtest"
)

// TestSMTPSend — письмо с UTF-8 темой, текстом и HTML доходит до SMTP-сервера:
// отправитель и получатель - адреса из notif_from и To.
func TestSMTPSend(t *testing.T) {
	t.Parallel()

	server := mailtest.Start(t)

	sender, err := mail.NewSMTPSender(mail.Config{
		Host: "127.0.0.1", Port: server.Port(), From: "Matrix сервер <noreply@example.org>", EnableTLS: true,
		Timeout: 5 * time.Second,
	})
	if err != nil {
		t.Fatal(err)
	}

	err = sender.Send(context.Background(), mail.Message{
		To: "alice@example.org", Subject: "[Matrix] Подтвердите адрес", Text: "Перейдите по ссылке", HTML: "<p>Перейдите по <a href=\"https://x\">ссылке</a></p>",
	})
	if err != nil {
		t.Fatalf("send: %v", err)
	}

	mails := server.Wait(1, 5*time.Second)
	if len(mails) != 1 {
		t.Fatalf("писем %d", len(mails))
	}

	got := mails[0]
	if got.From != "noreply@example.org" || got.To != "alice@example.org" || got.Subject != "[Matrix] Подтвердите адрес" ||
		!strings.Contains(got.Text, "Перейдите по ссылке") || !strings.Contains(got.HTML, `href="https://x"`) {
		t.Fatalf("письмо: %+v", got)
	}

	// Только текст - без multipart.
	if err := sender.Send(context.Background(), mail.Message{To: "bob@example.org", Subject: "s", Text: "только текст"}); err != nil {
		t.Fatal(err)
	}

	if mails := server.Wait(2, 5*time.Second); len(mails) != 2 || strings.TrimSpace(mails[1].Text) != "только текст" || mails[1].HTML != "" {
		t.Fatalf("письмо без HTML: %+v", mails)
	}
}

// TestSMTPErrors — плохой отправитель, получатель, обязательный STARTTLS у
// сервера без него, недоступный сервер.
func TestSMTPErrors(t *testing.T) {
	t.Parallel()

	if _, err := mail.NewSMTPSender(mail.Config{From: "не адрес"}); err == nil {
		t.Fatal("плохой notif_from принят")
	}

	server := mailtest.Start(t)

	strict, err := mail.NewSMTPSender(mail.Config{
		Host: "127.0.0.1", Port: server.Port(), From: "noreply@example.org",
		RequireTransportSecurity: true, Timeout: 5 * time.Second,
	})
	if err != nil {
		t.Fatal(err)
	}

	if err := strict.Send(context.Background(), mail.Message{To: "a@example.org", Text: "x"}); !errors.Is(err, mail.ErrNoTransportSecurity) {
		t.Fatalf("без STARTTLS: %v", err)
	}

	if err := strict.Send(context.Background(), mail.Message{To: "не адрес", Text: "x"}); err == nil {
		t.Fatal("плохой получатель принят")
	}

	down, err := mail.NewSMTPSender(mail.Config{Host: "127.0.0.1", Port: 1, From: "noreply@example.org", Timeout: time.Second})
	if err != nil {
		t.Fatal(err)
	}

	if err := down.Send(context.Background(), mail.Message{To: "a@example.org", Text: "x"}); err == nil {
		t.Fatal("недоступный сервер: нет ошибки")
	}
}
