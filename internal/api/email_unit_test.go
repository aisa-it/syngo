package api

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"strings"
	"testing"
	"time"

	"github.com/aisa-it/syngo/internal/config"
	"github.com/aisa-it/syngo/internal/store"
)

func TestEmailTextHelpersUnit(t *testing.T) {
	for input, want := range map[string]string{
		" Alice@Example.ORG ": "alice@example.org", "a@b": "a@b",
		"not-an-email": "", "@example.org": "", "a@": "", "a @b": "",
	} {
		if got := canonicalEmail(input); got != want {
			t.Errorf("canonicalEmail(%q) = %q, want %q", input, got, want)
		}
	}

	format := "%(app)s: %(room)s; %% %(missing)s"
	if got := percentFormat(format, map[string]string{"app": "Matrix", "room": "A %(app)s"}); got != "Matrix: A %(app)s; % %(missing)s" {
		t.Fatalf("percentFormat = %q", got)
	}

	srv := &Server{cfg: config.Config{
		Matrix: config.Matrix{ServerName: "test.local"},
		Email:  config.Email{AppName: "Matrix", Subjects: map[string]string{"message_from_person": "custom %(person)s"}},
	}}
	if got := srv.emailSubject("message_from_person", map[string]string{"person": "Alice"}); got != "custom Alice" {
		t.Fatalf("custom subject = %q", got)
	}
	if got := srv.emailSubject("email_validation", nil); got != "[test.local] Validate your email" {
		t.Fatalf("default subject = %q", got)
	}
	if len(randomAlnum(16)) != 16 {
		t.Fatal("unexpected randomAlnum length")
	}
}

func TestEmailRoomNameAndMessageUnit(t *testing.T) {
	user := "@me:test"
	room := &emailRoom{id: "!r:test", state: store.EmailRoomState{
		Members: []store.EmailRoomMember{{UserID: "@a:test", Membership: "join", DisplayName: "Alice", OriginTS: 1}},
	}}
	room.state.Name = "Named"
	if got, ok := emailRoomName(room, user, false); !ok || got != "Named" {
		t.Fatalf("named room = %q %v", got, ok)
	}
	room.state.Name = ""
	room.state.CanonicalAlias = "#alias:test"
	if got, ok := emailRoomName(room, user, false); !ok || got != "#alias:test" {
		t.Fatalf("alias room = %q %v", got, ok)
	}
	room.state.CanonicalAlias = ""
	if _, ok := emailRoomName(room, user, false); ok {
		t.Fatal("fallback disabled returned a name")
	}
	if got, _ := emailRoomName(room, user, true); got != "Alice" {
		t.Fatalf("one member = %q", got)
	}
	room.state.Members = append(room.state.Members,
		store.EmailRoomMember{UserID: "@b:test", Membership: "join", DisplayName: "Bob", OriginTS: 2})
	if got, _ := emailRoomName(room, user, true); got != "Alice and Bob" {
		t.Fatalf("two members = %q", got)
	}
	room.state.Members = append(room.state.Members,
		store.EmailRoomMember{UserID: "@c:test", Membership: "join", DisplayName: "Carol", OriginTS: 3})
	if got, _ := emailRoomName(room, user, true); got != "Alice and 2 others" {
		t.Fatalf("three members = %q", got)
	}

	inviteRoom := &emailRoom{id: "!i:test", state: store.EmailRoomState{Members: []store.EmailRoomMember{
		{UserID: user, Membership: "invite", Sender: "@a:test"},
		{UserID: "@a:test", Membership: "join", DisplayName: "Alice"},
	}}}
	if got, _ := emailRoomName(inviteRoom, user, true); got != "Invite from Alice" {
		t.Fatalf("invite name = %q", got)
	}
	emptyRoom := &emailRoom{id: "!empty:test"}
	if got, _ := emailRoomName(emptyRoom, user, true); got != emailAllAlone {
		t.Fatalf("empty room = %q", got)
	}

	srv := &Server{}
	notification := &store.EmailNotification{
		Type: "m.room.message", Sender: "@a:test", OriginTS: 1,
		Content: json.RawMessage(`{"msgtype":"m.text","body":"hello"}`),
	}
	line, ok := srv.emailMessageText(room, notification)
	if !ok || !strings.Contains(line, "Alice") || !strings.Contains(line, "hello") {
		t.Fatalf("message = %q %v", line, ok)
	}
	notification.Content = json.RawMessage(`{"msgtype":"m.emote","body":"waves"}`)
	line, _ = srv.emailMessageText(room, notification)
	if !strings.Contains(line, "*Alice") {
		t.Fatalf("emote = %q", line)
	}
	notification.Type = "m.room.encrypted"
	if line, ok = srv.emailMessageText(room, notification); !ok || line != "An encrypted message." {
		t.Fatalf("encrypted = %q %v", line, ok)
	}
	notification.Type = "m.reaction"
	if _, ok := srv.emailMessageText(room, notification); ok {
		t.Fatal("reaction rendered as a message")
	}
}

func TestEmailSummaryAndBodyUnit(t *testing.T) {
	srv := &Server{cfg: config.Config{Email: config.Email{AppName: "Matrix", ClientBaseURL: "https://app.example"}}}
	userID := "@me:test"
	room := &emailRoom{id: "!r:test", state: store.EmailRoomState{Name: "Room", Members: []store.EmailRoomMember{
		{UserID: "@a:test", Membership: "join", DisplayName: "Alice"},
	}}}
	room.notifs = []*store.EmailNotification{{
		Type: "m.room.message", Sender: "@a:test", ReceivedTS: 2,
		Content: json.RawMessage(`{"msgtype":"m.text","body":"hello"}`),
	}}
	if got := srv.emailSummarySingleRoom(room, userID); !strings.Contains(got, "Alice") || !strings.Contains(got, "Room") {
		t.Fatalf("single summary = %q", got)
	}
	room.notifs = append(room.notifs, &store.EmailNotification{
		Type: "m.room.message", Sender: "@a:test", ReceivedTS: 1,
		Content: json.RawMessage(`{"msgtype":"m.text","body":"older"}`),
	})
	if got := srv.emailSummarySingleRoom(room, userID); !strings.Contains(got, "messages") {
		t.Fatalf("multiple summary = %q", got)
	}

	var text, body strings.Builder
	srv.writeEmailRoom(&text, &body, room, userID)
	if !strings.Contains(text.String(), "hello") || !strings.Contains(body.String(), "Room") {
		t.Fatalf("email body = %q / %q", text.String(), body.String())
	}

	invitee := "@invited:test"
	inviteRoom := &emailRoom{id: "!i:test", state: store.EmailRoomState{Members: []store.EmailRoomMember{
		{UserID: invitee, Membership: "invite"}, {UserID: "@a:test", Membership: "join", DisplayName: "Alice"},
	}}}
	stateKey := invitee
	inviteRoom.notifs = []*store.EmailNotification{{
		Type: "m.room.member", Sender: "@a:test", StateKey: &stateKey,
		Content: json.RawMessage(`{"membership":"invite"}`),
	}}
	if got := srv.emailSummarySingleRoom(inviteRoom, invitee); !strings.Contains(got, "Alice") {
		t.Fatalf("invite summary = %q", got)
	}
	text.Reset()
	body.Reset()
	srv.writeEmailRoom(&text, &body, inviteRoom, invitee)
	if !strings.Contains(text.String(), "invited") || !strings.Contains(body.String(), "join") {
		t.Fatalf("invite body = %q / %q", text.String(), body.String())
	}

	empty := &emailRoom{id: "!empty:test"}
	if got := srv.emailSummaryFromMembers(empty); !strings.Contains(got, empty.id) {
		t.Fatalf("empty member summary = %q", got)
	}
}

func TestEmailLinksAndUnsubscribeUnit(t *testing.T) {
	srv := &Server{cfg: config.Config{
		Server: config.Server{PublicBaseurl: "https://matrix.example"},
		Email:  config.Email{ClientBaseURL: "https://app.example"},
	}}
	if got := srv.emailLink("!r:test", "$e"); got != "https://app.example/#/room/!r:test/$e" {
		t.Fatalf("client link = %q", got)
	}
	srv.cfg.Email.ClientBaseURL = ""
	if got := srv.emailLink("!r:test", ""); got != "https://matrix.to/#/!r:test" {
		t.Fatalf("matrix.to link = %q", got)
	}

	p := store.EmailPusher{UserID: "@a:test", AppID: "m.email", Pushkey: "a@example.org"}
	srv.unsubscribeKey = unsubscribeKey([]byte("test-secret"))
	link := srv.unsubscribeLink(p)
	if !strings.Contains(link, "access_token=") || !strings.Contains(link, "app_id=m.email") {
		t.Fatalf("unsubscribe link = %q", link)
	}
	token := srv.unsubscribeToken(p.UserID, p.AppID, p.Pushkey)
	if got, ok := srv.unsubscribeUser(token, p.AppID, p.Pushkey); !ok || got != p.UserID {
		t.Fatalf("unsubscribeUser = %q %v", got, ok)
	}
	for _, changed := range []struct{ token, appID, pushkey string }{
		{"broken", p.AppID, p.Pushkey}, {token, "other", p.Pushkey}, {token, p.AppID, "other@example.org"},
	} {
		if _, ok := srv.unsubscribeUser(changed.token, changed.appID, changed.pushkey); ok {
			t.Fatalf("tampered unsubscribe accepted: %+v", changed)
		}
	}
}

func TestEmailConfigAndNextLinkUnit(t *testing.T) {
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	srv := &Server{cfg: config.Default(), log: log}
	if srv.newMailer() != nil {
		t.Fatal("mailer enabled without notif_from")
	}
	srv.cfg.Email.NotifFrom = "bad"
	if srv.newMailer() != nil {
		t.Fatal("invalid sender accepted")
	}
	srv.cfg.Email.NotifFrom = "Matrix <noreply@example.org>"
	if srv.newMailer() == nil {
		t.Fatal("valid sender rejected")
	}

	for raw, want := range map[string]bool{
		"https://app.example/path": true, "http://other.example": true,
		"javascript:alert(1)": false, "file:///tmp/a": false, "https:///missing": false,
	} {
		if got := srv.validNextLink(raw); got != want {
			t.Errorf("validNextLink(%q) = %v, want %v", raw, got, want)
		}
	}
	srv.cfg.Server.NextLinkDomainWhitelist = []string{"App.Example"}
	if !srv.validNextLink("https://app.example/path") || srv.validNextLink("https://other.example") {
		t.Fatal("next_link whitelist not applied")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	inhibitThreepidDelay(ctx)

	srv.StartEmailNotifier(time.Millisecond) // EnableNotifs=false: no goroutine.
	if srv.emailStop != nil {
		t.Fatal("disabled notifier started")
	}
	if err := srv.CloseEmailNotifier(context.Background()); err != nil {
		t.Fatal(err)
	}
}
