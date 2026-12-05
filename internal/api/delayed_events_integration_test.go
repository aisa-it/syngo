//go:build integration

package api

import (
	"encoding/json"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/aisa-it/syngo/internal/config"
	"github.com/aisa-it/syngo/internal/store"
)

// delayedPrefix - unstable-префикс MSC4140.
const delayedPrefix = "/_matrix/client/unstable/org.matrix.msc4140"

// newDelayedEventsServer - сервер с включенными отложенными событиями и
// запущенным циклом отправки.
func newDelayedEventsServer(t *testing.T, maxPerUser int) *Server {
	t.Helper()

	srv := newIntegrationServerWithConfig(t, nil, func(c *config.Config) {
		c.DelayedEvents = config.DelayedEvents{MaxEventDelayDuration: config.Duration(time.Hour), MaxPerUser: maxPerUser}
		c.MatrixRTC.Transports = []map[string]any{{"type": "livekit", "livekit_service_url": "https://livekit-jwt.example.org"}}
	})

	srv.StartDelayedEvents()
	t.Cleanup(func() { _ = srv.CloseDelayedEvents(t.Context()) })

	return srv
}

// errcodeOf - errcode и error ответа.
func errcodeOf(t *testing.T, body []byte) (code, message string) {
	t.Helper()

	var resp struct {
		Errcode string `json:"errcode"`
		Error   string `json:"error"`
	}

	_ = json.Unmarshal(body, &resp)

	return resp.Errcode, resp.Error
}

// waitFor ждет условия до timeout (отправка по таймеру идет в фоне).
func waitFor(t *testing.T, timeout time.Duration, what string, cond func() bool) {
	t.Helper()

	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		if cond() {
			return
		}

		time.Sleep(50 * time.Millisecond)
	}

	t.Fatalf("не дождались: %s", what)
}

// TestDelayedEventsElementCall — сценарий Element Call (MSC4140): участник
// звонка публикует m.call.member и ставит отложенный «выход» (пустое состояние);
// пока клиент жив, он продлевает задержку (restart); клиент пропал - выход
// уходит сам. Плюс объявление в /versions и /capabilities.
func TestDelayedEventsElementCall(t *testing.T) {
	srv := newDelayedEventsServer(t, 10)
	e := &clientEnv{t: t, server: srv}

	alice := registerHTTP(t, srv, "dealice", "ALICEDEV")
	aliceID := e.userID(alice)
	roomID := e.createRoom(alice, `{"preset":"private_chat","name":"звонок"}`)

	versions := string(e.call("", http.MethodGet, "/_matrix/client/versions", "", http.StatusOK))
	for _, want := range []string{`"org.matrix.msc4140":true`, `"org.matrix.msc4143":true`, `"org.matrix.msc4143.stable":true`} {
		if !strings.Contains(versions, want) {
			t.Fatalf("/versions без %s: %s", want, versions)
		}
	}

	var caps struct {
		Capabilities map[string]json.RawMessage `json:"capabilities"`
	}

	_ = json.Unmarshal(e.call(alice, http.MethodGet, "/_matrix/client/v3/capabilities", "", http.StatusOK), &caps)
	if got := string(caps.Capabilities["org.matrix.msc4140.delayed_events"]); got != `{"max_delay_ms":3600000,"max_scheduled":10}` {
		t.Fatalf("capabilities MSC4140: %s", got)
	}

	stateKey := "_" + aliceID + "_ALICEDEV"
	statePath := e.path(roomID, "/state/org.matrix.msc3401.call.member/"+url.PathEscape(stateKey))

	e.call(alice, http.MethodPut, statePath, `{"application":"m.call","call_id":"","device_id":"ALICEDEV","focus_active":{"type":"livekit"}}`, http.StatusOK)

	var added struct {
		DelayID string `json:"delay_id"`
	}

	_ = json.Unmarshal(e.call(alice, http.MethodPut, statePath+"?org.matrix.msc4140.delay=1500", `{}`, http.StatusOK), &added)
	if !strings.HasPrefix(added.DelayID, "syd_") {
		t.Fatalf("delay_id = %q", added.DelayID)
	}

	// Список: поля MSC4140 и устаревшие delay/running_since (как в Synapse).
	var list struct {
		DelayedEvents []map[string]any `json:"delayed_events"`
	}

	_ = json.Unmarshal(e.call(alice, http.MethodGet, delayedPrefix+"/delayed_events", "", http.StatusOK), &list)
	if len(list.DelayedEvents) != 1 || list.DelayedEvents[0]["state_key"] != stateKey || list.DelayedEvents[0]["delay_ms"] != float64(1500) ||
		list.DelayedEvents[0]["delay"] != float64(1500) || list.DelayedEvents[0]["running_since"] == nil ||
		list.DelayedEvents[0]["room_id"] != roomID {
		t.Fatalf("список отложенных: %+v", list.DelayedEvents)
	}

	member := func() string {
		return strings.TrimSpace(string(e.call(alice, http.MethodGet, statePath, "", http.StatusOK)))
	}

	// Клиент жив: продлевает задержку дольше исходных 1.5 с - выход не уходит.
	for range 4 {
		time.Sleep(600 * time.Millisecond)
		e.call(alice, http.MethodPost, delayedPrefix+"/delayed_events/"+added.DelayID+"/restart", `{}`, http.StatusOK)
	}

	if !strings.Contains(member(), "focus_active") {
		t.Fatalf("выход ушел, хотя задержку продлевали: %s", member())
	}

	// Клиент пропал: выход уходит сам, отложенное событие исчезает.
	waitFor(t, 5*time.Second, "отложенный выход из звонка", func() bool { return member() == "{}" })

	_ = json.Unmarshal(e.call(alice, http.MethodGet, delayedPrefix+"/delayed_events", "", http.StatusOK), &list)
	if len(list.DelayedEvents) != 0 {
		t.Fatalf("после отправки в списке осталось: %+v", list.DelayedEvents)
	}

	if code, _ := errcodeOf(t, e.call(alice, http.MethodPost, delayedPrefix+"/delayed_events/"+added.DelayID+"/restart", `{}`,
		http.StatusNotFound)); code != "M_NOT_FOUND" {
		t.Fatalf("restart отправленного: %s", code)
	}
}

// TestDelayedEventsManagement — постановка тремя способами, cancel, send,
// повтор txn, лимиты и ошибки (коды - как в Synapse).
func TestDelayedEventsManagement(t *testing.T) {
	srv := newDelayedEventsServer(t, 3)
	e := &clientEnv{t: t, server: srv}

	alice := registerHTTP(t, srv, "dmalice", "A")
	bob := registerHTTP(t, srv, "dmbob", "B")
	aliceID, bobID := e.userID(alice), e.userID(bob)
	roomID := e.createRoom(alice, `{"preset":"private_chat"}`)

	e.membership(alice, roomID, "invite", bobID, http.StatusOK)
	e.membership(bob, roomID, "join", "", http.StatusOK)

	delayID := func(body []byte) string {
		var resp struct {
			DelayID string `json:"delay_id"`
		}

		_ = json.Unmarshal(body, &resp)

		return resp.DelayID
	}

	// /send с задержкой и новый эндпоинт delayed_event; повтор txn - тот же delay_id.
	sent := delayID(e.call(alice, http.MethodPut, e.path(roomID, "/send/m.room.message/t1?org.matrix.msc4140.delay=3600000"),
		`{"msgtype":"m.text","body":"отложенное"}`, http.StatusOK))
	newAPI := delayedPrefix + "/rooms/" + url.PathEscape(roomID) + "/delayed_event/m.room.message/t2"
	viaNew := delayID(e.call(alice, http.MethodPut, newAPI, `{"delay_ms":3600000,"content":{"msgtype":"m.text","body":"через новый API"}}`, http.StatusOK))

	if again := delayID(e.call(alice, http.MethodPut, newAPI, `{"delay_ms":3600000,"content":{"msgtype":"m.text","body":"через новый API"}}`,
		http.StatusOK)); again != viaNew || viaNew == sent {
		t.Fatalf("повтор txn: %q и %q (первое %q)", viaNew, again, sent)
	}

	// Одно событие: формат без устаревших полей.
	var one map[string]any

	_ = json.Unmarshal(e.call(alice, http.MethodGet, delayedPrefix+"/delayed_events/"+viaNew, "", http.StatusOK), &one)
	if one["type"] != "m.room.message" || one["delay_ms"] != float64(3600000) || one["delay"] != nil || one["state_key"] != nil {
		t.Fatalf("отложенное событие: %v", one)
	}

	// send - сразу; cancel - не уйдет.
	e.call(alice, http.MethodPost, delayedPrefix+"/delayed_events/"+sent, `{"action":"send"}`, http.StatusOK)
	e.call(alice, http.MethodPost, delayedPrefix+"/delayed_events/"+viaNew, `{"action":"cancel"}`, http.StatusOK)

	messages := string(e.call(alice, http.MethodGet, e.path(roomID, "/messages?dir=b&limit=20"), "", http.StatusOK))
	if !strings.Contains(messages, "отложенное") || strings.Contains(messages, "через новый API") {
		t.Fatalf("после send и cancel: %s", messages)
	}

	if code, msg := errcodeOf(t, e.call(alice, http.MethodGet, delayedPrefix+"/delayed_events/"+viaNew, "", http.StatusNotFound)); code != "M_NOT_FOUND" ||
		msg != "Delayed event not found" {
		t.Fatalf("отмененное: %s %s", code, msg)
	}

	// Чужой delay_id - как несуществующий.
	foreign := delayID(e.call(alice, http.MethodPut, e.path(roomID, "/send/m.room.message/t3?org.matrix.msc4140.delay=3600000"), `{"body":"x"}`, http.StatusOK))
	e.call(bob, http.MethodPost, delayedPrefix+"/delayed_events/"+foreign+"/cancel", `{}`, http.StatusNotFound)

	// Ошибки параметров и действия.
	for _, bad := range []string{"0", "-5", "abc"} {
		if code, _ := errcodeOf(t, e.call(alice, http.MethodPut, e.path(roomID, "/send/m.room.message/b"+bad+"?org.matrix.msc4140.delay="+bad),
			`{"body":"x"}`, http.StatusBadRequest)); code != "M_INVALID_PARAM" {
			t.Fatalf("delay=%s: %s", bad, code)
		}
	}

	if code, _ := errcodeOf(t, e.call(alice, http.MethodPut, e.path(roomID, "/send/m.room.message/big?org.matrix.msc4140.delay=3600001"),
		`{"body":"x"}`, http.StatusBadRequest)); code != "ORG.MATRIX.MSC4140_DELAY_TOO_LARGE" {
		t.Fatalf("слишком большая задержка: %s", code)
	}

	if code, _ := errcodeOf(t, e.call(alice, http.MethodPost, delayedPrefix+"/delayed_events/"+foreign, `{}`, http.StatusBadRequest)); code != "M_MISSING_PARAM" {
		t.Fatalf("без action: %s", code)
	}

	if code, _ := errcodeOf(t, e.call(alice, http.MethodPost, delayedPrefix+"/delayed_events/"+foreign, `{"action":"later"}`, http.StatusBadRequest)); code != "M_INVALID_PARAM" {
		t.Fatalf("неизвестное action: %s", code)
	}

	// Событие, которое нельзя отправить сейчас, не ставится: bob (0) не меняет имя.
	e.call(bob, http.MethodPut, e.path(roomID, "/state/m.room.name/?org.matrix.msc4140.delay=1000"), `{"name":"от bob"}`, http.StatusForbidden)

	// Смена своего членства ставится без проверки (правила - при отправке): отложенный выход bob.
	leave := delayID(e.call(bob, http.MethodPut, e.path(roomID, "/state/m.room.member/"+url.PathEscape(bobID)+"?org.matrix.msc4140.delay=3600000"),
		`{"membership":"leave"}`, http.StatusOK))
	e.call(bob, http.MethodPost, delayedPrefix+"/delayed_events/"+leave+"/send", `{}`, http.StatusOK)

	if member := string(e.call(alice, http.MethodGet, e.path(roomID, "/state/m.room.member/"+url.PathEscape(bobID)), "", http.StatusOK)); !strings.Contains(member, `"leave"`) {
		t.Fatalf("отложенный выход bob: %s", member)
	}

	// Лимит 3 на пользователя: foreign и еще два, четвертое - 429 с retry_after_ms.
	e.call(alice, http.MethodPut, e.path(roomID, "/send/m.room.message/l1?org.matrix.msc4140.delay=3600000"), `{"body":"1"}`, http.StatusOK)
	e.call(alice, http.MethodPut, e.path(roomID, "/send/m.room.message/l2?org.matrix.msc4140.delay=3600000"), `{"body":"2"}`, http.StatusOK)

	var limited struct {
		Errcode    string `json:"errcode"`
		RetryAfter int64  `json:"retry_after_ms"`
	}

	_ = json.Unmarshal(e.call(alice, http.MethodPut, e.path(roomID, "/send/m.room.message/l3?org.matrix.msc4140.delay=3600000"), `{"body":"3"}`,
		http.StatusTooManyRequests), &limited)
	if limited.Errcode != "M_LIMIT_EXCEEDED" || limited.RetryAfter <= 0 {
		t.Fatalf("лимит отложенных: %+v", limited)
	}

	// Деактивация отменяет отложенные события пользователя.
	var pending int
	if err := srv.db.Pool().QueryRow(t.Context(), `SELECT count(*) FROM delayed_events WHERE user_id = $1`, aliceID).Scan(&pending); err != nil || pending != 3 {
		t.Fatalf("до деактивации: %d %v", pending, err)
	}

	if err := srvStoreDeactivate(t, srv, aliceID); err != nil {
		t.Fatalf("деактивация: %v", err)
	}

	if err := srv.db.Pool().QueryRow(t.Context(), `SELECT count(*) FROM delayed_events WHERE user_id = $1`, aliceID).Scan(&pending); err != nil || pending != 0 {
		t.Fatalf("после деактивации: %d %v", pending, err)
	}
}

// TestDelayedEventsDisabled — без delayed_events параметр задержки - 403, а
// /versions не объявляет MSC4140; транспорты MatrixRTC без конфига пусты.
func TestDelayedEventsDisabled(t *testing.T) {
	srv := newIntegrationServer(t)
	e := &clientEnv{t: t, server: srv}

	alice := registerHTTP(t, srv, "ddalice", "A")
	roomID := e.createRoom(alice, `{"preset":"private_chat"}`)

	code, msg := errcodeOf(t, e.call(alice, http.MethodPut, e.path(roomID, "/send/m.room.message/t1?org.matrix.msc4140.delay=1000"),
		`{"body":"x"}`, http.StatusForbidden))
	if code != "M_FORBIDDEN" || msg != "Sending delayed events is disabled on this homeserver" {
		t.Fatalf("выключены: %s %s", code, msg)
	}

	e.call(alice, http.MethodPut, delayedPrefix+"/rooms/"+url.PathEscape(roomID)+"/delayed_event/m.room.message/t2",
		`{"delay_ms":1000,"content":{}}`, http.StatusForbidden)

	if versions := string(e.call("", http.MethodGet, "/_matrix/client/versions", "", http.StatusOK)); !strings.Contains(versions, `"org.matrix.msc4140":false`) {
		t.Fatalf("/versions: %s", versions)
	}

	if got := strings.TrimSpace(string(e.call(alice, http.MethodGet, "/_matrix/client/v1/rtc/transports", "", http.StatusOK))); got != `{"transports":[]}` {
		t.Fatalf("транспорты без конфига: %s", got)
	}

	if got := strings.TrimSpace(string(e.call(alice, http.MethodGet, "/_matrix/client/unstable/org.matrix.msc4143/rtc/transports", "", http.StatusOK))); got != `{}` {
		t.Fatalf("unstable-транспорты без конфига: %s", got)
	}
}

// TestRTCTransports — транспорты MatrixRTC из matrix_rtc.transports: стабильный
// и unstable эндпоинты (MSC4143), только с авторизацией.
func TestRTCTransports(t *testing.T) {
	srv := newDelayedEventsServer(t, 10)
	e := &clientEnv{t: t, server: srv}
	alice := registerHTTP(t, srv, "rtcalice", "A")

	want := `[{"livekit_service_url":"https://livekit-jwt.example.org","type":"livekit"}]`

	if got := strings.TrimSpace(string(e.call(alice, http.MethodGet, "/_matrix/client/v1/rtc/transports", "", http.StatusOK))); got != `{"transports":`+want+`}` {
		t.Fatalf("v1/rtc/transports: %s", got)
	}

	if got := strings.TrimSpace(string(e.call(alice, http.MethodGet, "/_matrix/client/unstable/org.matrix.msc4143/rtc/transports", "", http.StatusOK))); got != `{"rtc_transports":`+want+`}` {
		t.Fatalf("unstable rtc/transports: %s", got)
	}

	e.call("", http.MethodGet, "/_matrix/client/v1/rtc/transports", "", http.StatusUnauthorized)
}

// srvStoreDeactivate деактивирует пользователя тем же путем, что
// POST /account/deactivate.
func srvStoreDeactivate(t *testing.T, srv *Server, userID string) error {
	t.Helper()

	return store.NewAuthStore(srv.db).DeactivateUser(t.Context(), userID)
}
