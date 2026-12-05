//go:build integration

package api

import (
	"encoding/json"
	"net/http"
	"net/url"
	"strings"
	"testing"
)

// clientEnv - сервер и действия пользователей через Client-Server API.
type clientEnv struct {
	t      *testing.T
	server *Server
}

func (e *clientEnv) call(token, method, path, body string, want int) []byte {
	e.t.Helper()

	rec := do(e.t, e.server, method, path, body, token)
	if rec.Code != want {
		e.t.Fatalf("%s %s: %d %s, ожидали %d", method, path, rec.Code, rec.Body.String(), want)
	}

	return rec.Body.Bytes()
}

func (e *clientEnv) userID(token string) string {
	e.t.Helper()

	var who struct {
		UserID string `json:"user_id"`
	}

	if err := json.Unmarshal(e.call(token, http.MethodGet, "/_matrix/client/v3/account/whoami", "", http.StatusOK), &who); err != nil {
		e.t.Fatalf("whoami: %v", err)
	}

	return who.UserID
}

func (e *clientEnv) createRoom(token, body string) string {
	e.t.Helper()

	var created struct {
		RoomID string `json:"room_id"`
	}

	if err := json.Unmarshal(e.call(token, http.MethodPost, "/_matrix/client/v3/createRoom", body, http.StatusOK), &created); err != nil {
		e.t.Fatalf("createRoom: %v", err)
	}

	return created.RoomID
}

func (e *clientEnv) path(roomID, rest string) string {
	return "/_matrix/client/v3/rooms/" + url.PathEscape(roomID) + rest
}

func (e *clientEnv) send(token, roomID, txn, text string, want int) string {
	e.t.Helper()

	body := e.call(token, http.MethodPut, e.path(roomID, "/send/m.room.message/"+txn),
		`{"msgtype":"m.text","body":"`+text+`"}`, want)

	var sent struct {
		EventID string `json:"event_id"`
	}

	_ = json.Unmarshal(body, &sent)

	return sent.EventID
}

func (e *clientEnv) membership(token, roomID, action, target string, want int) {
	e.t.Helper()

	body := `{}`
	if target != "" {
		body = `{"user_id":"` + target + `"}`
	}

	e.call(token, http.MethodPost, e.path(roomID, "/"+action), body, want)
}

// TestRoomV9 — комната v9 (так переезжают комнаты из Synapse): создание,
// сообщения и состояние, power_levels (от клиента - только целые, как в
// Synapse), полный цикл членства, redaction и knock_restricted, которого в v9
// нет.
func TestRoomV9(t *testing.T) {
	e := &clientEnv{t: t, server: newIntegrationServer(t)}

	alice := registerHTTP(t, e.server, "v9alice", "A")
	bob := registerHTTP(t, e.server, "v9bob", "B")
	carol := registerHTTP(t, e.server, "v9carol", "C")
	aliceID, bobID, carolID := e.userID(alice), e.userID(bob), e.userID(carol)

	roomID := e.createRoom(alice, `{"room_version":"9","preset":"private_chat","name":"v9"}`)

	var create struct {
		RoomVersion string `json:"room_version"`
		Creator     string `json:"creator"`
	}

	_ = json.Unmarshal(e.call(alice, http.MethodGet, e.path(roomID, "/state/m.room.create/"), "", http.StatusOK), &create)
	if create.RoomVersion != "9" || create.Creator != aliceID {
		t.Fatalf("create: %+v", create)
	}

	e.send(alice, roomID, "a1", "привет", http.StatusOK)
	e.call(alice, http.MethodPut, e.path(roomID, "/state/m.room.topic/"), `{"topic":"тема"}`, http.StatusOK)

	e.membership(alice, roomID, "invite", bobID, http.StatusOK)
	e.membership(bob, roomID, "join", "", http.StatusOK)
	bobMessage := e.send(bob, roomID, "b1", "сообщение bob", http.StatusOK)

	// Наш клиент пишет уровни только целыми числами - и в v9 (схема power_levels
	// EventValidator.validate_new в Synapse): строки допускают лишь правила
	// авторизации событий из федерации и истории.
	stringy := `{"users":{"` + aliceID + `":"100"},"state_default":"50"}`
	if body := string(e.call(alice, http.MethodPut, e.path(roomID, "/state/m.room.power_levels/"), stringy, http.StatusBadRequest)); !strings.Contains(body, "M_BAD_JSON") {
		t.Fatalf("power_levels со строками от клиента: %s", body)
	}

	levels := `{"users":{"` + aliceID + `":100,"` + bobID + `":50},"users_default":0,` +
		`"events":{"m.room.name":75,"m.room.power_levels":100},"events_default":0,"state_default":50,` +
		`"ban":50,"kick":50,"redact":50,"invite":0,"notifications":{"room":50}}`
	e.call(alice, http.MethodPut, e.path(roomID, "/state/m.room.power_levels/"), levels, http.StatusOK)

	// bob (50) меняет topic (state_default 50), но не name (75).
	e.call(bob, http.MethodPut, e.path(roomID, "/state/m.room.topic/"), `{"topic":"от bob"}`, http.StatusOK)
	e.call(bob, http.MethodPut, e.path(roomID, "/state/m.room.name/"), `{"name":"от bob"}`, http.StatusForbidden)

	// redact 50: alice удаляет чужое сообщение.
	e.call(alice, http.MethodPut, e.path(roomID, "/redact/"+url.PathEscape(bobMessage)+"/r1"), `{"reason":"тест"}`, http.StatusOK)

	var redacted struct {
		Content  map[string]any `json:"content"`
		Unsigned struct {
			RedactedBecause map[string]any `json:"redacted_because"`
		} `json:"unsigned"`
	}

	_ = json.Unmarshal(e.call(alice, http.MethodGet, e.path(roomID, "/event/"+url.PathEscape(bobMessage)), "", http.StatusOK), &redacted)
	if len(redacted.Content) != 0 || redacted.Unsigned.RedactedBecause == nil {
		t.Fatalf("redaction в v9: %+v", redacted)
	}

	// Членство: kick, приглашение и выход, ban и unban.
	e.membership(alice, roomID, "kick", bobID, http.StatusOK)
	e.send(bob, roomID, "b2", "после kick", http.StatusForbidden)

	e.membership(alice, roomID, "invite", carolID, http.StatusOK)
	e.membership(carol, roomID, "join", "", http.StatusOK)
	e.membership(carol, roomID, "leave", "", http.StatusOK)
	e.membership(alice, roomID, "ban", carolID, http.StatusOK)
	e.membership(carol, roomID, "join", "", http.StatusForbidden)
	e.membership(alice, roomID, "unban", carolID, http.StatusOK)

	// knock_restricted появился в v10: в v9 это неизвестное правило - вход
	// только по приглашению (стук проверяют правила авторизации, клиентского
	// /knock у syngo нет).
	e.call(alice, http.MethodPut, e.path(roomID, "/state/m.room.join_rules/"), `{"join_rule":"knock_restricted","allow":[]}`, http.StatusOK)
	e.membership(carol, roomID, "join", "", http.StatusForbidden)

	// Комната работает и после всего этого: alice пишет, /messages отдает историю.
	e.send(alice, roomID, "a2", "в конце", http.StatusOK)

	messages := string(e.call(alice, http.MethodGet, e.path(roomID, "/messages?dir=b&limit=50"), "", http.StatusOK))
	if !strings.Contains(messages, "в конце") || !strings.Contains(messages, "привет") {
		t.Fatalf("/messages в v9: %s", messages)
	}

	// v10: так же M_BAD_JSON.
	v10 := e.createRoom(alice, `{"room_version":"10","preset":"private_chat"}`)
	if body := string(e.call(alice, http.MethodPut, e.path(v10, "/state/m.room.power_levels/"), stringy, http.StatusBadRequest)); !strings.Contains(body, "M_BAD_JSON") {
		t.Fatalf("v10: power_levels со строками: %s", body)
	}

	// createRoom с уровнями строками в power_level_content_override - тоже отказ.
	rec := do(t, e.server, http.MethodPost, "/_matrix/client/v3/createRoom",
		`{"room_version":"9","power_level_content_override":{"state_default":"50"}}`, alice)
	if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), "M_BAD_JSON") {
		t.Fatalf("createRoom с уровнем-строкой: %d %s", rec.Code, rec.Body.String())
	}
}
