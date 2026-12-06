//go:build integration

package api

import (
	"encoding/json"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/aisa-it/syngo/internal/config"
	"github.com/aisa-it/syngo/internal/mail/mailtest"
)

// emailEnv - сервер с почтой (SMTP - mailtest) и пользователями alice, bob.
type emailEnv struct {
	*clientEnv
	smtp           *mailtest.Server
	alice, bob     string
	aliceID, bobID string
}

func newEmailEnv(t *testing.T, mutate func(*config.Config)) *emailEnv {
	t.Helper()

	smtp := mailtest.Start(t)

	srv := newIntegrationServerWithConfig(t, nil, func(cfg *config.Config) {
		cfg.Server.PublicBaseurl = "https://matrix.test.local/"
		cfg.Email.SMTPHost = "127.0.0.1"
		cfg.Email.SMTPPort = smtp.Port()
		cfg.Email.NotifFrom = "%(app)s <noreply@test.local>"
		cfg.Email.ClientBaseURL = "https://app.test.local"

		if mutate != nil {
			mutate(cfg)
		}
	})

	e := &emailEnv{clientEnv: &clientEnv{t: t, server: srv}, smtp: smtp}
	e.alice = registerHTTP(t, srv, "ealice", "ALICE")
	e.bob = registerHTTP(t, srv, "ebob", "BOB")
	e.aliceID, e.bobID = e.userID(e.alice), e.userID(e.bob)

	return e
}

// object - вызов с разбором JSON-ответа.
func (e *emailEnv) object(token, method, path, body string, want int) map[string]any {
	e.t.Helper()

	var out map[string]any
	if err := json.Unmarshal(e.call(token, method, path, body, want), &out); err != nil {
		e.t.Fatalf("%s %s: %v", method, path, err)
	}

	return out
}

// requestToken - POST /account/3pid/email/requestToken.
func (e *emailEnv) requestToken(token, secret, email string, attempt int, nextLink string, want int) map[string]any {
	e.t.Helper()

	body, _ := json.Marshal(map[string]any{"client_secret": secret, "email": email, "send_attempt": attempt, "next_link": nextLink})

	return e.object(token, http.MethodPost, "/_matrix/client/v3/account/3pid/email/requestToken", string(body), want)
}

// passwordAuth - тело UIA паролем пользователя (registerHTTP задает 1234567890).
func passwordAuth(userID string) string {
	return `{"type":"m.login.password","identifier":{"type":"m.id.user","user":"` + userID + `"},"password":"1234567890"}`
}

// displayName - отображаемое имя пользователя из профиля.
func (e *emailEnv) displayName(userID string) string {
	e.t.Helper()

	name, _ := e.object("", http.MethodGet, "/_matrix/client/v3/profile/"+url.PathEscape(userID)+"/displayname", "", http.StatusOK)["displayname"].(string)

	return name
}

var (
	submitLinkPattern      = regexp.MustCompile(`https://matrix\.test\.local/_matrix/client/unstable/add_threepid/email/submit_token\?\S+`)
	unsubscribeLinkPattern = regexp.MustCompile(`https://matrix\.test\.local/_synapse/client/unsubscribe\?\S+`)
)

// localPath - путь и запрос ссылки из письма для обращения к серверу.
func localPath(t *testing.T, link string) string {
	t.Helper()

	parsed, err := url.Parse(link)
	if err != nil {
		t.Fatalf("ссылка %q: %v", link, err)
	}

	return parsed.RequestURI()
}

// TestEmailThreepid — добавление email как в Synapse: письмо со ссылкой
// (повтор с тем же send_attempt письма не шлет), переход по ссылке (next_link
// с sid), /account/3pid/add с паролем, список, занятый адрес, вход по email,
// email-пушер только на свой адрес, удаление вместе с пушером; ошибки ввода и
// msisdn.
func TestEmailThreepid(t *testing.T) {
	e := newEmailEnv(t, nil)
	srv := e.server

	sid, _ := e.requestToken("", "s3cret", " Alice@Example.ORG ", 1, "https://app.test.local/done?x=1", http.StatusOK)["sid"].(string)
	if len(sid) != 16 {
		t.Fatalf("sid = %q", sid)
	}

	mails := e.smtp.Wait(1, 10*time.Second)
	if len(mails) != 1 || mails[0].To != "alice@example.org" || mails[0].Subject != "[test.local] Validate your email" ||
		!strings.Contains(mails[0].Text, "A request to add an email address to your Matrix account has been received.") {
		t.Fatalf("письмо подтверждения: %+v", mails)
	}

	firstLink := submitLinkPattern.FindString(mails[0].Text)

	// Тот же send_attempt - та же сессия без письма; больший - новое письмо.
	if again := e.requestToken("", "s3cret", "alice@example.org", 1, "", http.StatusOK)["sid"]; again != sid || len(e.smtp.Mails()) != 1 {
		t.Fatalf("повтор: sid %v, писем %d", again, len(e.smtp.Mails()))
	}

	if again := e.requestToken("", "s3cret", "alice@example.org", 2, "", http.StatusOK)["sid"]; again != sid {
		t.Fatalf("новая попытка: sid %v", again)
	}

	mails = e.smtp.Wait(2, 10*time.Second)
	link := submitLinkPattern.FindString(mails[1].Text)

	if firstLink == "" || link == "" || link == firstLink {
		t.Fatalf("ссылки: %q %q", firstLink, link)
	}

	add := `{"client_secret":"s3cret","sid":"` + sid + `","auth":` + passwordAuth(e.aliceID) + `}`

	// До перехода по ссылке адрес не подтвержден; без пароля - UIA.
	if got := e.object(e.alice, http.MethodPost, "/_matrix/client/v3/account/3pid/add", add, http.StatusBadRequest); got["errcode"] != "M_THREEPID_AUTH_FAILED" {
		t.Fatalf("add до подтверждения: %v", got)
	}

	e.call(e.alice, http.MethodPost, "/_matrix/client/v3/account/3pid/add", `{"client_secret":"s3cret","sid":"`+sid+`"}`, http.StatusUnauthorized)

	// Чужой client_secret и неизвестная сессия - страница с причиной.
	for broken, reason := range map[string]string{
		strings.Replace(localPath(t, link), "client_secret=s3cret", "client_secret=other", 1): "This client_secret does not match the provided session_id",
		strings.Replace(localPath(t, link), "sid="+sid, "sid=unknown", 1):                     "Unknown session_id",
		strings.Replace(localPath(t, link), "token=", "token=x", 1):                           "Validation token not found or has expired",
	} {
		rec := do(t, srv, http.MethodGet, broken, "", "")
		if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), reason) {
			t.Fatalf("%s: %d %s", broken, rec.Code, rec.Body.String())
		}
	}

	// Переход по ссылке: редирект на next_link с sid; повтор - тоже.
	for range 2 {
		rec := do(t, srv, http.MethodGet, localPath(t, firstLink), "", "")
		if rec.Code != http.StatusFound || rec.Header().Get("Location") != "https://app.test.local/done?x=1&sid="+sid {
			t.Fatalf("submit_token: %d %s %s", rec.Code, rec.Header().Get("Location"), rec.Body.String())
		}
	}

	e.object(e.alice, http.MethodPost, "/_matrix/client/v3/account/3pid/add", add, http.StatusOK)

	list, _ := e.object(e.alice, http.MethodGet, "/_matrix/client/v3/account/3pid", "", http.StatusOK)["threepids"].([]any)
	if len(list) != 1 {
		t.Fatalf("threepids = %v", list)
	}

	threepid, _ := list[0].(map[string]any)
	if threepid["medium"] != "email" || threepid["address"] != "alice@example.org" ||
		threepid["validated_at"].(float64) <= 0 || threepid["added_at"].(float64) <= 0 {
		t.Fatalf("threepid = %v", threepid)
	}

	// Адрес занят: запрос письма и добавление чужой подтвержденной сессии.
	if got := e.requestToken("", "bobsecret", "ALICE@example.org", 1, "", http.StatusBadRequest); got["errcode"] != "M_THREEPID_IN_USE" {
		t.Fatalf("занятый адрес: %v", got)
	}

	stolen := `{"client_secret":"s3cret","sid":"` + sid + `","auth":` + passwordAuth(e.bobID) + `}`
	if got := e.object(e.bob, http.MethodPost, "/_matrix/client/v3/account/3pid/add", stolen, http.StatusBadRequest); got["errcode"] != "M_THREEPID_IN_USE" {
		t.Fatalf("чужая сессия: %v", got)
	}

	// Вход по email.
	login := e.object("", http.MethodPost, "/_matrix/client/v3/login",
		`{"type":"m.login.password","identifier":{"type":"m.id.thirdparty","medium":"email","address":"alice@EXAMPLE.org"},"password":"1234567890"}`,
		http.StatusOK)
	if login["user_id"] != e.aliceID {
		t.Fatalf("вход по email: %v", login)
	}

	// Email-пушер - только на свой подтвержденный адрес.
	pusher := `{"kind":"email","app_id":"m.email","pushkey":"alice@example.org","app_display_name":"Email Notifications",` +
		`"device_display_name":"alice@example.org","lang":"en","data":{}}`
	e.call(e.alice, http.MethodPost, "/_matrix/client/v3/pushers/set", pusher, http.StatusOK)

	if got := e.object(e.bob, http.MethodPost, "/_matrix/client/v3/pushers/set", pusher, http.StatusBadRequest); got["errcode"] != "M_THREEPID_NOT_FOUND" {
		t.Fatalf("пушер на чужой адрес: %v", got)
	}

	// Удаление: адрес и email-пушер на него.
	deleted := e.object(e.alice, http.MethodPost, "/_matrix/client/v3/account/3pid/delete",
		`{"medium":"email","address":"Alice@Example.org"}`, http.StatusOK)
	if deleted["id_server_unbind_result"] != "no-support" {
		t.Fatalf("delete: %v", deleted)
	}

	if list, _ := e.object(e.alice, http.MethodGet, "/_matrix/client/v3/account/3pid", "", http.StatusOK)["threepids"].([]any); len(list) != 0 {
		t.Fatalf("после удаления: %v", list)
	}

	if pushers, _ := e.object(e.alice, http.MethodGet, "/_matrix/client/v3/pushers", "", http.StatusOK)["pushers"].([]any); len(pushers) != 0 {
		t.Fatalf("пушеры после удаления адреса: %v", pushers)
	}

	// Ошибки ввода и телефон.
	for _, bad := range []struct{ secret, email, nextLink, errcode string }{
		{"bad secret", "a@example.org", "", "M_BAD_JSON"},
		{"s", "not-an-email", "", "M_BAD_JSON"},
		{"s", "a@example.org", "javascript:alert(1)", "M_INVALID_PARAM"},
	} {
		if got := e.requestToken("", bad.secret, bad.email, 1, bad.nextLink, http.StatusBadRequest); got["errcode"] != bad.errcode {
			t.Fatalf("%+v: %v", bad, got)
		}
	}

	if got := e.object("", http.MethodPost, "/_matrix/client/v3/account/3pid/msisdn/requestToken",
		`{"client_secret":"s","country":"RU","phone_number":"1","send_attempt":1}`, http.StatusBadRequest); got["errcode"] != "M_THREEPID_MEDIUM_NOT_SUPPORTED" {
		t.Fatalf("msisdn: %v", got)
	}
}

// TestEmailThreepidDisabled — без секции email добавить адрес нельзя (как
// Synapse без email-конфига), список 3PID работает.
func TestEmailThreepidDisabled(t *testing.T) {
	e := &emailEnv{clientEnv: &clientEnv{t: t, server: newIntegrationServer(t)}}
	alice := registerHTTP(t, e.server, "nalice", "A")

	if got := e.requestToken("", "s", "a@example.org", 1, "", http.StatusBadRequest); got["errcode"] != "M_THREEPID_MEDIUM_NOT_SUPPORTED" {
		t.Fatalf("requestToken: %v", got)
	}

	e.call("", http.MethodGet, submitTokenPath+"?sid=a&token=b&client_secret=c", "", http.StatusBadRequest)

	if list, _ := e.object(alice, http.MethodGet, "/_matrix/client/v3/account/3pid", "", http.StatusOK)["threepids"].([]any); list == nil || len(list) != 0 {
		t.Fatalf("threepids: %v", list)
	}
}

// TestEmailThreepidInhibitErrors — включённая privacy-настройка возвращает
// успешный фиктивный sid для занятого адреса и не отправляет письмо.
func TestEmailThreepidInhibitErrors(t *testing.T) {
	e := newEmailEnv(t, func(cfg *config.Config) {
		cfg.Server.RequestTokenInhibit3pidErrors = true
	})
	if _, err := e.server.db.Pool().Exec(t.Context(), `INSERT INTO user_threepids
		(user_id, medium, address, validated_at, added_at) VALUES ($1, 'email', 'alice@example.org', 1, 1)`, e.aliceID); err != nil {
		t.Fatal(err)
	}
	result := e.requestToken("", "secret", "alice@example.org", 1, "", http.StatusOK)
	if sid, _ := result["sid"].(string); len(sid) != 16 || len(e.smtp.Mails()) != 0 {
		t.Fatalf("inhibited response = %v, mails = %d", result, len(e.smtp.Mails()))
	}
}

// TestEmailRequestTokenAddressRateLimit — лимит привязан к canonical email,
// поэтому смена client_secret не позволяет продолжить отправку писем.
func TestEmailRequestTokenAddressRateLimit(t *testing.T) {
	e := newEmailEnv(t, func(cfg *config.Config) {
		cfg.RateLimit.RequestToken = config.RateLimitAction{Enabled: true, PerSecond: 0.0001, Burst: 1}
	})
	e.requestToken("", "first", " Alice@Example.org ", 1, "", http.StatusOK)
	result := e.requestToken("", "second", "alice@example.org", 1, "", http.StatusTooManyRequests)
	if result["errcode"] != ErrCodeLimitExceeded {
		t.Fatalf("rate limit response = %v", result)
	}
}

// TestEmailNotifications — письма о непрочитанном как EmailPusher Synapse:
// задержка notif_delay_before_mail, одно письмо на все непрочитанное, пауза
// комнаты (задержка, затем сутки), прочитанное не шлется, темы для одной и
// нескольких комнат и приглашения, ссылка отписки и List-Unsubscribe.
func TestEmailNotifications(t *testing.T) {
	e := newEmailEnv(t, func(cfg *config.Config) {
		cfg.Email.EnableNotifs = true
		cfg.Email.NotifDelayBeforeMail = config.Duration(time.Hour)
	})
	srv := e.server
	ctx := t.Context()
	pool := srv.db.Pool()

	if _, err := pool.Exec(ctx, `INSERT INTO user_threepids (user_id, medium, address, validated_at, added_at)
		VALUES ($1, 'email', 'alice@example.org', 1, 1)`, e.aliceID); err != nil {
		t.Fatal(err)
	}

	e.call(e.alice, http.MethodPost, "/_matrix/client/v3/pushers/set", `{"kind":"email","app_id":"m.email",`+
		`"pushkey":"alice@example.org","app_display_name":"Email Notifications","device_display_name":"alice@example.org",`+
		`"lang":"en","data":{}}`, http.StatusOK)

	planning := e.createRoom(e.bob, `{"preset":"public_chat","name":"Planning"}`)
	e.membership(e.alice, planning, "join", "", http.StatusOK)

	// process - разбор push-действий и проход по email-пушерам; age - события
	// и паузы "в прошлое" вместо ожидания.
	process := func() {
		t.Helper()

		if err := srv.pushActions.CatchUpNow(ctx); err != nil {
			t.Fatal(err)
		}

		srv.processEmailPushers(ctx)
	}

	age := func() {
		t.Helper()

		if _, err := pool.Exec(ctx, `UPDATE events SET received_at = now() - interval '2 hours';
			UPDATE email_pusher_throttle SET last_sent_ts = last_sent_ts - 7200000`); err != nil {
			t.Fatal(err)
		}
	}

	bobName := e.displayName(e.bobID)
	eventID := e.send(e.bob, planning, "t1", "hello", http.StatusOK)

	// Задержка notif_delay_before_mail (час) не прошла - письма нет.
	process()

	if mails := e.smtp.Mails(); len(mails) != 0 {
		t.Fatalf("письмо до задержки: %+v", mails)
	}

	age()
	process()

	mails := e.smtp.Wait(1, 10*time.Second)
	first := mails[0]

	if first.To != "alice@example.org" || first.Subject != "[Matrix] You have a message on Matrix from "+bobName+" in the Planning room..." ||
		!strings.Contains(first.Text, bobName+" (") || !strings.Contains(first.Text, "hello") ||
		!strings.Contains(first.Text, "View Planning at https://app.test.local/#/room/"+planning+"/"+eventID) ||
		!strings.Contains(first.Raw, "List-Unsubscribe: <https://matrix.test.local/_synapse/client/unsubscribe?") ||
		!strings.Contains(first.Raw, "List-Unsubscribe-Post: List-Unsubscribe=One-Click") {
		t.Fatalf("письмо: %+v", first)
	}

	// Повторный проход - то же уведомление второй раз не шлется.
	process()

	if mails := e.smtp.Mails(); len(mails) != 1 {
		t.Fatalf("повтор: %d писем", len(mails))
	}

	throttle := func(roomID string) int64 {
		t.Helper()

		var ms int64
		if err := pool.QueryRow(ctx, `SELECT throttle_ms FROM email_pusher_throttle WHERE user_id = $1 AND room_id = $2`,
			e.aliceID, roomID).Scan(&ms); err != nil {
			t.Fatal(err)
		}

		return ms
	}

	if got := throttle(planning); got != time.Hour.Milliseconds() {
		t.Fatalf("пауза после первого письма: %d", got)
	}

	// Пауза комнаты (час) не прошла - письма нет, хотя задержка уведомлений прошла.
	e.send(e.bob, planning, "t2", "second", http.StatusOK)
	e.send(e.bob, planning, "t3", "third", http.StatusOK)

	if _, err := pool.Exec(ctx, `UPDATE events SET received_at = now() - interval '2 hours'`); err != nil {
		t.Fatal(err)
	}

	process()

	if mails := e.smtp.Mails(); len(mails) != 1 {
		t.Fatalf("письмо в паузе комнаты: %d", len(mails))
	}

	age()
	process()

	mails = e.smtp.Wait(2, 10*time.Second)
	if mails[1].Subject != "[Matrix] You have messages on Matrix in the Planning room..." ||
		!strings.Contains(mails[1].Text, "second") || !strings.Contains(mails[1].Text, "third") {
		t.Fatalf("второе письмо: %+v", mails[1])
	}

	// Два уведомления комнаты в письме поднимают паузу дважды: час x144 - до суток.
	if got := throttle(planning); got != (24 * time.Hour).Milliseconds() {
		t.Fatalf("пауза после второго письма: %d", got)
	}

	// Прочитанное письма не порождает.
	read := e.send(e.bob, planning, "t4", "read me", http.StatusOK)
	e.call(e.alice, http.MethodPost, e.path(planning, "/receipt/m.read/"+url.PathEscape(read)), `{}`, http.StatusOK)

	if _, err := pool.Exec(ctx, `DELETE FROM email_pusher_throttle`); err != nil {
		t.Fatal(err)
	}

	age()
	process()

	if mails := e.smtp.Mails(); len(mails) != 2 {
		t.Fatalf("письмо о прочитанном: %d", len(mails))
	}

	// Несколько комнат: тема по комнате самого нового готового уведомления.
	ops := e.createRoom(e.bob, `{"preset":"public_chat","name":"Ops"}`)
	e.membership(e.alice, ops, "join", "", http.StatusOK)
	e.send(e.bob, planning, "t5", "in planning", http.StatusOK)
	e.send(e.bob, ops, "t6", "in ops", http.StatusOK)
	age()
	process()

	mails = e.smtp.Wait(3, 10*time.Second)
	if mails[2].Subject != "[Matrix] You have messages on Matrix in the Ops room and others..." ||
		!strings.Contains(mails[2].Text, "in planning") || !strings.Contains(mails[2].Text, "in ops") {
		t.Fatalf("письмо по двум комнатам: %+v", mails[2])
	}

	// Приглашение в комнату без имени.
	carol := registerHTTP(t, srv, "ecarol", "CAROL")
	carolID := e.userID(carol)
	unnamed := e.createRoom(carol, `{"preset":"private_chat"}`)
	e.membership(carol, unnamed, "invite", e.aliceID, http.StatusOK)

	if _, err := pool.Exec(ctx, `DELETE FROM email_pusher_throttle`); err != nil {
		t.Fatal(err)
	}

	age()
	process()

	mails = e.smtp.Wait(4, 10*time.Second)
	if want := "[Matrix] " + e.displayName(carolID) + " has invited you to chat on Matrix..."; mails[3].Subject != want ||
		!strings.Contains(mails[3].Text, "You've been invited, join at https://app.test.local/#/room/"+unnamed) {
		t.Fatalf("приглашение: %q, ожидали %q\n%s", mails[3].Subject, want, mails[3].Text)
	}

	// Отписка по ссылке: подделанная подпись - 403, верная - пушер удален вместе
	// с позицией и паузами; повтор (One-Click POST) - тоже 200.
	link := unsubscribeLinkPattern.FindString(mails[3].Text)
	if link == "" {
		t.Fatalf("нет ссылки отписки: %s", mails[3].Text)
	}

	path := localPath(t, link)

	if rec := do(t, srv, http.MethodGet, strings.Replace(path, "pushkey=alice", "pushkey=mallory", 1), "", ""); rec.Code != http.StatusForbidden {
		t.Fatalf("подделанная ссылка: %d %s", rec.Code, rec.Body.String())
	}

	for _, method := range []string{http.MethodGet, http.MethodPost} {
		rec := do(t, srv, method, path, "List-Unsubscribe=One-Click", "")
		if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "You have been unsubscribed") {
			t.Fatalf("отписка %s: %d %s", method, rec.Code, rec.Body.String())
		}
	}

	var left int
	if err := pool.QueryRow(ctx, `SELECT (SELECT count(*) FROM pushers WHERE user_id = $1)
		+ (SELECT count(*) FROM email_pusher_state WHERE user_id = $1)
		+ (SELECT count(*) FROM email_pusher_throttle WHERE user_id = $1)`, e.aliceID).Scan(&left); err != nil || left != 0 {
		t.Fatalf("после отписки осталось %d строк: %v", left, err)
	}
}
