//go:build integration

package api

import (
	"encoding/json"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/aisa-it/syngo/internal/core"
	"github.com/aisa-it/syngo/internal/federation/eventjson"
	"github.com/aisa-it/syngo/internal/federation/signing"
)

const roomV9 = 9

// signV9 - событие remote.test по правилам v9 (формат v3+, redaction v9/v10).
func (e *fedEnv) signV9(t *testing.T, object map[string]any) (map[string]any, string) {
	t.Helper()

	hash, err := signing.ContentHash(object)
	if err != nil {
		t.Fatalf("content hash: %v", err)
	}

	object["hashes"] = map[string]any{"sha256": hash}

	signed, err := eventjson.SignVersioned(e.remoteKey, "remote.test", object, roomV9)
	if err != nil {
		t.Fatalf("sign: %v", err)
	}

	raw, err := json.Marshal(signed)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}

	var generic map[string]any
	if err := json.Unmarshal(raw, &generic); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}

	id, err := core.EventID(generic, roomV9)
	if err != nil {
		t.Fatalf("event id: %v", err)
	}

	return generic, id
}

// TestFederationV9OurRoomRemoteJoin — пользователь Synapse входит в нашу
// комнату v9 (make_join с ver=9, send_join) и пишет в нее по /send, в том
// числе power_levels с уровнями-строками; наш клиент работает поверх них.
func TestFederationV9OurRoomRemoteJoin(t *testing.T) {
	env := newFedEnv(t)
	alice := registerHTTP(t, env.server, "alice", "ALICE")

	rec := do(t, env.server, http.MethodPost, "/_matrix/client/v3/createRoom",
		`{"preset":"public_chat","room_version":"9","name":"v9"}`, alice)
	if rec.Code != http.StatusOK {
		t.Fatalf("createRoom v9: %d %s", rec.Code, rec.Body.String())
	}

	var created struct {
		RoomID string `json:"room_id"`
	}

	_ = json.Unmarshal(rec.Body.Bytes(), &created)
	roomID := created.RoomID
	room := url.PathEscape(roomID)

	// Сервер без v9 в ver - отказ с версией комнаты.
	rec = env.request(t, http.MethodGet, "/_matrix/federation/v1/make_join/"+room+"/@bob:remote.test?ver=10&ver=11", nil)
	if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), "M_INCOMPATIBLE_ROOM_VERSION") ||
		!strings.Contains(rec.Body.String(), `"room_version":"9"`) {
		t.Fatalf("make_join без ver=9: %d %s", rec.Code, rec.Body.String())
	}

	rec = env.request(t, http.MethodGet, "/_matrix/federation/v1/make_join/"+room+"/@bob:remote.test?ver=9&ver=10", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("make_join v9: %d %s", rec.Code, rec.Body.String())
	}

	var template struct {
		RoomVersion string         `json:"room_version"`
		Event       map[string]any `json:"event"`
	}

	if err := json.Unmarshal(rec.Body.Bytes(), &template); err != nil || template.RoomVersion != "9" {
		t.Fatalf("шаблон make_join v9: %v %s", err, rec.Body.String())
	}

	joinEvent, joinID := env.signV9(t, template.Event)

	rec = env.request(t, http.MethodPut, "/_matrix/federation/v2/send_join/"+room+"/"+joinID, joinEvent)
	if rec.Code != http.StatusOK {
		t.Fatalf("send_join v9: %d %s", rec.Code, rec.Body.String())
	}

	if got := membershipRow(t, env, roomID, "@bob:remote.test"); got != "join" {
		t.Fatalf("membership bob = %q", got)
	}

	// alice выдает bob 100 (наш клиент - только целые числа).
	aliceID := "@alice:test.local"
	levels := `{"users":{"` + aliceID + `":100,"@bob:remote.test":100},"state_default":50,"events_default":0,` +
		`"ban":50,"kick":50,"redact":50,"invite":0}`

	rec = do(t, env.server, http.MethodPut, "/_matrix/client/v3/rooms/"+room+"/state/m.room.power_levels/", levels, alice)
	if rec.Code != http.StatusOK {
		t.Fatalf("power_levels: %d %s", rec.Code, rec.Body.String())
	}

	var plSent struct {
		EventID string `json:"event_id"`
	}

	_ = json.Unmarshal(rec.Body.Bytes(), &plSent)

	createID := stateEventID(t, env, roomID, "m.room.create")

	pdu := func(eventType string, stateKey *string, content map[string]any, prev, pl string) (map[string]any, string) {
		object := map[string]any{
			"room_id": roomID, "type": eventType, "sender": "@bob:remote.test", "content": content,
			"depth": 100, "origin_server_ts": time.Now().UnixMilli(),
			"prev_events": []string{prev}, "auth_events": []string{createID, pl, joinID},
		}

		if stateKey != nil {
			object["state_key"] = *stateKey
		}

		return env.signV9(t, object)
	}

	// Сервер bob пишет уровни строками (правила v9 это допускают; так выглядят
	// power_levels старых комнат и других серверов).
	stringLevels, stringLevelsID := pdu("m.room.power_levels", strPtr(""), map[string]any{
		"users": map[string]any{aliceID: "100", "@bob:remote.test": " 100 "}, "state_default": "50",
		"events": map[string]any{"m.room.name": "75"}, "events_default": "0", "ban": "50", "kick": "50",
		"redact": "50", "invite": "0",
	}, plSent.EventID, plSent.EventID)
	message, messageID := pdu("m.room.message", nil, map[string]any{"msgtype": "m.text", "body": "привет из synapse"},
		stringLevelsID, stringLevelsID)
	topic, topicID := pdu("m.room.topic", strPtr(""), map[string]any{"topic": "тема от bob"}, messageID, stringLevelsID)

	rec = env.request(t, http.MethodPut, "/_matrix/federation/v1/send/v9-1",
		map[string]any{"origin": "remote.test", "pdus": []any{stringLevels, message, topic}})
	if rec.Code != http.StatusOK || strings.Contains(rec.Body.String(), `"error"`) {
		t.Fatalf("/send v9: %d %s", rec.Code, rec.Body.String())
	}

	var stored map[string]any

	rec = do(t, env.server, http.MethodGet, "/_matrix/client/v3/rooms/"+room+"/state/m.room.power_levels/", "", alice)
	_ = json.Unmarshal(rec.Body.Bytes(), &stored)

	if stored["state_default"] != "50" {
		t.Fatalf("power_levels bob со строками не применены: %s", rec.Body.String())
	}

	var gotTopic struct {
		Topic string `json:"topic"`
	}

	rec = do(t, env.server, http.MethodGet, "/_matrix/client/v3/rooms/"+room+"/state/m.room.topic/", "", alice)
	_ = json.Unmarshal(rec.Body.Bytes(), &gotTopic)

	if gotTopic.Topic != "тема от bob" {
		t.Fatalf("topic от bob (уровень \" 100 \") не применен: %s (событие %s)", rec.Body.String(), topicID)
	}

	// Наш клиент работает поверх уровней-строк: alice ("100") меняет name (порог "75").
	rec = do(t, env.server, http.MethodPut, "/_matrix/client/v3/rooms/"+room+"/state/m.room.name/", `{"name":"после строк"}`, alice)
	if rec.Code != http.StatusOK {
		t.Fatalf("name от alice поверх уровней-строк: %d %s", rec.Code, rec.Body.String())
	}

	rec = do(t, env.server, http.MethodPut, "/_matrix/client/v3/rooms/"+room+"/send/m.room.message/a1",
		`{"msgtype":"m.text","body":"ответ alice"}`, alice)
	if rec.Code != http.StatusOK {
		t.Fatalf("сообщение alice: %d %s", rec.Code, rec.Body.String())
	}

	rec = do(t, env.server, http.MethodGet, "/_matrix/client/v3/rooms/"+room+"/messages?dir=b&limit=20", "", alice)
	if !strings.Contains(rec.Body.String(), "привет из synapse") {
		t.Fatalf("сообщение bob не видно alice: %s", rec.Body.String())
	}
}

// stateEventID - event_id текущего события состояния (type, "") комнаты.
func stateEventID(t *testing.T, env *fedEnv, roomID, eventType string) string {
	t.Helper()

	var id string

	err := env.server.db.Pool().QueryRow(t.Context(),
		`SELECT event_id FROM room_state WHERE room_id = $1 AND type = $2 AND state_key = ''`, roomID, eventType).Scan(&id)
	if err != nil {
		t.Fatalf("%s комнаты: %v", eventType, err)
	}

	return id
}
