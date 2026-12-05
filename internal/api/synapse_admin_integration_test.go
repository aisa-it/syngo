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
)

const (
	synV1 = "/_synapse/admin/v1"
	synV2 = "/_synapse/admin/v2"
)

// synapseAdminEnv - сервер с админом сервера и пользователями alice, bob.
type synapseAdminEnv struct {
	*clientEnv
	admin, alice, bob       string
	adminID, aliceID, bobID string
}

func newSynapseAdminEnv(t *testing.T, mutate func(*config.Config)) *synapseAdminEnv {
	t.Helper()

	srv := newIntegrationServerWithConfig(t, nil, mutate)
	srv.shadowBanDelay = func() time.Duration { return 0 }

	e := &synapseAdminEnv{clientEnv: &clientEnv{t: t, server: srv}}
	e.admin = registerHTTP(t, srv, "sadmin", "ADM")
	e.alice = registerHTTP(t, srv, "salice", "ALICE")
	e.bob = registerHTTP(t, srv, "sbob", "BOB")
	e.adminID, e.aliceID, e.bobID = e.userID(e.admin), e.userID(e.alice), e.userID(e.bob)

	if _, err := srv.db.Pool().Exec(t.Context(), `UPDATE users SET is_admin = true WHERE user_id = $1`, e.adminID); err != nil {
		t.Fatalf("admin: %v", err)
	}

	return e
}

// json - вызов от админа с разбором ответа.
func (e *synapseAdminEnv) json(method, path, body string, want int) map[string]any {
	e.t.Helper()

	var out map[string]any
	if err := json.Unmarshal(e.call(e.admin, method, path, body, want), &out); err != nil {
		e.t.Fatalf("%s %s: %v", method, path, err)
	}

	return out
}

// TestSynapseAdminAccess — Admin API только для админов сервера (токен
// пользователя, как в Synapse); admin.synapse_api: false выключает его.
func TestSynapseAdminAccess(t *testing.T) {
	e := newSynapseAdminEnv(t, nil)

	if code, msg := errcodeOf(t, e.call(e.alice, http.MethodGet, synV2+"/users", "", http.StatusForbidden)); code != "M_FORBIDDEN" ||
		msg != "You are not a server admin" {
		t.Fatalf("не админ: %s %s", code, msg)
	}

	e.call("", http.MethodGet, synV2+"/users", "", http.StatusUnauthorized)

	if version := e.json(http.MethodGet, synV1+"/server_version", "", http.StatusOK); version["server_version"] == "" {
		t.Fatalf("server_version: %v", version)
	}

	off := newSynapseAdminEnv(t, func(c *config.Config) { c.Admin.SynapseAPI = false })
	off.call(off.admin, http.MethodGet, synV2+"/users", "", http.StatusNotFound)
}

// TestSynapseAdminUsers — пользователи: список, карточка, создание и
// изменение (PUT), деактивация со стиранием, вход от имени, комнаты,
// устройства, свой лимит запросов и аудит.
func TestSynapseAdminUsers(t *testing.T) {
	e := newSynapseAdminEnv(t, func(c *config.Config) {
		c.RateLimit.Send = config.RateLimitAction{Enabled: true, PerSecond: 0.0001, Burst: 2}
	})

	// Список: формат Synapse, пагинация next_token, фильтр name, сортировка.
	list := e.json(http.MethodGet, synV2+"/users?limit=2&order_by=name", "", http.StatusOK)
	users, _ := list["users"].([]any)
	first, _ := users[0].(map[string]any)

	if list["total"] != float64(3) || len(users) != 2 || list["next_token"] != "2" || first["name"] != e.adminID ||
		first["admin"] != true || first["is_guest"] != false || first["creation_ts"].(float64) < 1e12 {
		t.Fatalf("список: %v", list)
	}

	if filtered := e.json(http.MethodGet, synV2+"/users?name=sali", "", http.StatusOK); filtered["total"] != float64(1) {
		t.Fatalf("фильтр name: %v", filtered)
	}

	e.call(e.admin, http.MethodGet, synV2+"/users?order_by=nonsense", "", http.StatusBadRequest)

	// Создание с паролем, 3PID, внешним ID и типом.
	carolID := "@scarol:test.local"
	created := e.json(http.MethodPut, synV2+"/users/"+url.PathEscape(carolID),
		`{"password":"carol-password-1","displayname":"Кэрол","threepids":[{"medium":"email","address":"carol@example.org"}],`+
			`"external_ids":[{"auth_provider":"oidc-corp","external_id":"carol"}],"user_type":"bot"}`, http.StatusCreated)

	if created["name"] != carolID || created["displayname"] != "Кэрол" || created["user_type"] != "bot" ||
		created["creation_ts"].(float64) > 1e11 || len(created["threepids"].([]any)) != 1 || len(created["external_ids"].([]any)) != 1 {
		t.Fatalf("создание: %v", created)
	}

	if status, _, _ := loginProbe(t, e.server, "scarol", "carol-password-1"); status != http.StatusOK {
		t.Fatalf("вход созданного пользователя: %d", status)
	}

	// Изменение: только указанные поля; 3PID заменяются; админ.
	modified := e.json(http.MethodPut, synV2+"/users/"+url.PathEscape(carolID),
		`{"displayname":"Carol","admin":true,"threepids":[{"medium":"email","address":"carol@new.example.org"}],"user_type":null}`,
		http.StatusOK)

	threepids, _ := modified["threepids"].([]any)
	if modified["displayname"] != "Carol" || modified["admin"] != true || modified["user_type"] != nil || len(threepids) != 1 ||
		threepids[0].(map[string]any)["address"] != "carol@new.example.org" {
		t.Fatalf("изменение: %v", modified)
	}

	// Отказы как в Synapse.
	e.call(e.admin, http.MethodPut, synV2+"/users/"+url.PathEscape(e.adminID), `{"admin":false}`, http.StatusBadRequest)
	e.call(e.admin, http.MethodPut, synV2+"/users/"+url.PathEscape(e.aliceID),
		`{"external_ids":[{"auth_provider":"oidc-corp","external_id":"carol"}]}`, http.StatusConflict)
	e.call(e.admin, http.MethodPut, synV2+"/users/"+url.PathEscape(e.aliceID), `{"locked":true}`, http.StatusBadRequest)
	e.call(e.admin, http.MethodPut, synV2+"/users/@x:other.example", `{}`, http.StatusBadRequest)
	e.call(e.admin, http.MethodGet, synV2+"/users/"+url.PathEscape("@nobody:test.local"), "", http.StatusNotFound)

	// Деактивация со стиранием.
	if result := e.json(http.MethodPost, synV1+"/deactivate/"+url.PathEscape(carolID), `{"erase":true}`, http.StatusOK); result["id_server_unbind_result"] != "success" {
		t.Fatalf("деактивация: %v", result)
	}

	if carol := e.json(http.MethodGet, synV2+"/users/"+url.PathEscape(carolID), "", http.StatusOK); carol["deactivated"] != true ||
		carol["erased"] != true || carol["displayname"] != nil {
		t.Fatalf("после деактивации: %v", carol)
	}

	// Вход от имени: токен работает как bob; от имени себя - нельзя.
	login := e.json(http.MethodPost, synV1+"/users/"+url.PathEscape(e.bobID)+"/login", `{}`, http.StatusOK)
	if token, _ := login["access_token"].(string); token == "" || e.userID(token) != e.bobID {
		t.Fatalf("вход от имени bob: %v", login)
	}

	e.call(e.admin, http.MethodPost, synV1+"/users/"+url.PathEscape(e.adminID)+"/login", `{}`, http.StatusBadRequest)

	// Комнаты пользователя.
	roomID := e.createRoom(e.alice, `{"preset":"private_chat"}`)
	if joined := e.json(http.MethodGet, synV1+"/users/"+url.PathEscape(e.aliceID)+"/joined_rooms", "", http.StatusOK); joined["total"] != float64(1) ||
		joined["joined_rooms"].([]any)[0] != roomID {
		t.Fatalf("joined_rooms: %v", joined)
	}

	// Устройства: список, создание, имя, удаление.
	devicesPath := synV2 + "/users/" + url.PathEscape(e.aliceID) + "/devices"
	if devices := e.json(http.MethodGet, devicesPath, "", http.StatusOK); devices["total"] != float64(1) {
		t.Fatalf("устройства: %v", devices)
	}

	e.call(e.admin, http.MethodPost, devicesPath, `{"device_id":"ADMINMADE"}`, http.StatusCreated)
	e.call(e.admin, http.MethodPut, devicesPath+"/ADMINMADE", `{"display_name":"от админа"}`, http.StatusOK)

	if device := e.json(http.MethodGet, devicesPath+"/ADMINMADE", "", http.StatusOK); device["display_name"] != "от админа" || device["user_id"] != e.aliceID {
		t.Fatalf("устройство: %v", device)
	}

	e.call(e.admin, http.MethodDelete, devicesPath+"/ADMINMADE", "", http.StatusOK)
	e.call(e.admin, http.MethodGet, devicesPath+"/ADMINMADE", "", http.StatusNotFound)
	e.call(e.admin, http.MethodPost, synV2+"/users/"+url.PathEscape(e.aliceID)+"/delete_devices", `{"devices":["NOPE"]}`, http.StatusOK)

	// Свой лимит: общий лимит отправки - 2 сообщения, 0/0 снимает его.
	ratelimitPath := synV1 + "/users/" + url.PathEscape(e.aliceID) + "/override_ratelimit"
	if current := e.json(http.MethodGet, ratelimitPath, "", http.StatusOK); len(current) != 0 {
		t.Fatalf("лимит по умолчанию: %v", current)
	}

	e.send(e.alice, roomID, "r1", "1", http.StatusOK)
	e.send(e.alice, roomID, "r2", "2", http.StatusOK)
	e.send(e.alice, roomID, "r3", "3", http.StatusTooManyRequests)

	if set := e.json(http.MethodPost, ratelimitPath, `{"messages_per_second":0,"burst_count":0}`, http.StatusOK); set["burst_count"] != float64(0) {
		t.Fatalf("установка лимита: %v", set)
	}

	for i := range 5 {
		e.send(e.alice, roomID, "u"+string(rune('a'+i)), "без лимита", http.StatusOK)
	}

	e.call(e.admin, http.MethodPost, ratelimitPath, `{"messages_per_second":-1}`, http.StatusBadRequest)
	e.call(e.admin, http.MethodDelete, ratelimitPath, "", http.StatusOK)
	e.send(e.alice, roomID, "r4", "снова лимит", http.StatusTooManyRequests)

	// Изменяющие запросы - в аудите от имени админа.
	var audited int
	if err := e.server.db.Pool().QueryRow(t.Context(), `SELECT count(*) FROM admin_audit
		WHERE actor = $1 AND details ->> 'api' = 'synapse'`, e.adminID).Scan(&audited); err != nil || audited < 8 {
		t.Fatalf("аудит: %d %v", audited, err)
	}
}

// TestSynapseAdminShadowBan — пользователь в shadow ban получает успешные
// ответы, но его сообщения, состояние, приглашения и набор текста никуда не
// идут; вход и выход - как обычно; снятие возвращает все.
func TestSynapseAdminShadowBan(t *testing.T) {
	e := newSynapseAdminEnv(t, nil)

	roomID := e.createRoom(e.alice, `{"preset":"public_chat"}`)
	e.membership(e.bob, roomID, "join", "", http.StatusOK)

	banPath := synV1 + "/users/" + url.PathEscape(e.bobID) + "/shadow_ban"
	e.json(http.MethodPost, banPath, `{}`, http.StatusOK)

	if user := e.json(http.MethodGet, synV2+"/users/"+url.PathEscape(e.bobID), "", http.StatusOK); user["shadow_banned"] != true {
		t.Fatalf("shadow_banned: %v", user)
	}

	fake := e.send(e.bob, roomID, "s1", "невидимое", http.StatusOK)
	if !strings.HasPrefix(fake, "$") {
		t.Fatalf("event_id shadow ban: %q", fake)
	}

	e.call(e.alice, http.MethodGet, e.path(roomID, "/event/"+url.PathEscape(fake)), "", http.StatusNotFound)
	e.call(e.bob, http.MethodPut, e.path(roomID, "/state/m.room.topic/"), `{"topic":"невидимая тема"}`, http.StatusOK)
	e.call(e.bob, http.MethodPut, e.path(roomID, "/typing/"+url.PathEscape(e.bobID)), `{"typing":true,"timeout":1000}`, http.StatusOK)
	e.membership(e.bob, roomID, "invite", e.adminID, http.StatusOK)

	messages := string(e.call(e.alice, http.MethodGet, e.path(roomID, "/messages?dir=b&limit=50"), "", http.StatusOK))
	if strings.Contains(messages, "невидимое") || strings.Contains(messages, "невидимая тема") || strings.Contains(messages, `"`+e.adminID+`"`) {
		t.Fatalf("события shadow ban дошли: %s", messages)
	}

	// Выход работает как обычно.
	e.membership(e.bob, roomID, "leave", "", http.StatusOK)

	if member := string(e.call(e.alice, http.MethodGet, e.path(roomID, "/state/m.room.member/"+url.PathEscape(e.bobID)), "", http.StatusOK)); !strings.Contains(member, "leave") {
		t.Fatalf("выход в shadow ban: %s", member)
	}

	// Снятие: события снова доходят.
	e.json(http.MethodDelete, banPath, "", http.StatusOK)
	e.membership(e.bob, roomID, "join", "", http.StatusOK)
	real := e.send(e.bob, roomID, "s2", "видимое", http.StatusOK)
	e.call(e.alice, http.MethodGet, e.path(roomID, "/event/"+url.PathEscape(real)), "", http.StatusOK)
}

// TestSynapseAdminRooms — комнаты: список и сводка, участники, вход
// пользователя, права админа комнаты, purge истории, удаление v1 и v2 с
// новой комнатой, переносом алиасов и статусом задачи.
func TestSynapseAdminRooms(t *testing.T) {
	e := newSynapseAdminEnv(t, nil)

	roomID := e.createRoom(e.alice, `{"preset":"public_chat","name":"Общая","room_alias_name":"obshaya","topic":"тема"}`)
	e.membership(e.bob, roomID, "join", "", http.StatusOK)

	list := e.json(http.MethodGet, synV1+"/rooms?order_by=joined_members&search_term=общ", "", http.StatusOK)
	rooms, _ := list["rooms"].([]any)

	if list["total_rooms"] != float64(1) || len(rooms) != 1 {
		t.Fatalf("список комнат: %v", list)
	}

	room := rooms[0].(map[string]any)
	if room["room_id"] != roomID || room["name"] != "Общая" || room["canonical_alias"] != "#obshaya:test.local" ||
		room["joined_members"] != float64(2) || room["joined_local_members"] != float64(2) || room["creator"] != e.aliceID ||
		room["join_rules"] != "public" || room["federatable"] != true || room["state_events"].(float64) < 5 {
		t.Fatalf("комната в списке: %v", room)
	}

	e.call(e.admin, http.MethodGet, synV1+"/rooms?search_term=", "", http.StatusBadRequest)

	details := e.json(http.MethodGet, synV1+"/rooms/"+url.PathEscape(roomID), "", http.StatusOK)
	if details["topic"] != "тема" || details["tombstoned"] != false || details["joined_local_devices"] != float64(2) {
		t.Fatalf("сводка комнаты: %v", details)
	}

	if members := e.json(http.MethodGet, synV1+"/rooms/"+url.PathEscape(roomID)+"/members", "", http.StatusOK); members["total"] != float64(2) {
		t.Fatalf("участники: %v", members)
	}

	e.call(e.admin, http.MethodGet, synV1+"/rooms/"+url.PathEscape("!nope:test.local"), "", http.StatusNotFound)

	// Вход пользователя по алиасу публичной комнаты.
	carol := registerHTTP(t, e.server, "scarol2", "C")
	carolID := e.userID(carol)

	if joined := e.json(http.MethodPost, synV1+"/join/"+url.PathEscape("#obshaya:test.local"), `{"user_id":"`+carolID+`"}`,
		http.StatusOK); joined["room_id"] != roomID {
		t.Fatalf("join: %v", joined)
	}

	// Права админа комнаты в приватной комнате alice: уровень 100 и приглашение.
	private := e.createRoom(e.alice, `{"preset":"private_chat"}`)
	e.json(http.MethodPost, synV1+"/rooms/"+url.PathEscape(private)+"/make_room_admin", `{}`, http.StatusOK)

	levels := string(e.call(e.alice, http.MethodGet, e.path(private, "/state/m.room.power_levels/"), "", http.StatusOK))
	if !strings.Contains(levels, `"`+e.adminID+`":100`) {
		t.Fatalf("make_room_admin: %s", levels)
	}

	e.membership(e.admin, private, "join", "", http.StatusOK)

	// Purge истории до события: сообщения уходят, состояние остается.
	old := e.send(e.alice, roomID, "p1", "старое сообщение", http.StatusOK)
	cut := e.send(e.alice, roomID, "p2", "граница", http.StatusOK)
	e.send(e.alice, roomID, "p3", "новое сообщение", http.StatusOK)

	purge := e.json(http.MethodPost, synV1+"/purge_history/"+url.PathEscape(roomID), `{"purge_up_to_event_id":"`+cut+`","delete_local_events":true}`,
		http.StatusOK)
	purgeID, _ := purge["purge_id"].(string)

	waitFor(t, 10*time.Second, "purge истории", func() bool {
		return e.json(http.MethodGet, synV1+"/purge_history_status/"+purgeID, "", http.StatusOK)["status"] == "complete"
	})

	messages := string(e.call(e.alice, http.MethodGet, e.path(roomID, "/messages?dir=b&limit=50"), "", http.StatusOK))
	if strings.Contains(messages, "старое сообщение") || !strings.Contains(messages, "новое сообщение") {
		t.Fatalf("после purge: %s", messages)
	}

	e.call(e.alice, http.MethodGet, e.path(roomID, "/event/"+url.PathEscape(old)), "", http.StatusNotFound)
	e.call(e.alice, http.MethodGet, e.path(roomID, "/state/m.room.name/"), "", http.StatusOK)

	// Удаление v2: новая комната с сообщением, участники и алиас туда, блокировка, purge.
	deletion := e.json(http.MethodDelete, synV2+"/rooms/"+url.PathEscape(roomID),
		`{"new_room_user_id":"`+e.adminID+`","room_name":"Закрыто","message":"комната закрыта","block":true,"purge":true}`, http.StatusOK)
	deleteID, _ := deletion["delete_id"].(string)

	var status map[string]any

	waitFor(t, 15*time.Second, "удаление комнаты", func() bool {
		status = e.json(http.MethodGet, synV2+"/rooms/delete_status/"+deleteID, "", http.StatusOK)

		return status["status"] == "complete" || status["status"] == "failed"
	})

	shutdown, _ := status["shutdown_room"].(map[string]any)
	if status["status"] != "complete" || status["room_id"] != roomID || len(shutdown["kicked_users"].([]any)) != 3 ||
		shutdown["new_room_id"] == nil || len(shutdown["local_aliases"].([]any)) != 1 {
		t.Fatalf("статус удаления: %v", status)
	}

	newRoom, _ := shutdown["new_room_id"].(string)
	if resolved := e.json(http.MethodGet, "/_matrix/client/v3/directory/room/"+url.PathEscape("#obshaya:test.local"), "", http.StatusOK); resolved["room_id"] != newRoom {
		t.Fatalf("алиас не переехал: %v", resolved)
	}

	newMessages := string(e.call(e.bob, http.MethodGet, e.path(newRoom, "/messages?dir=b&limit=20"), "", http.StatusOK))
	if !strings.Contains(newMessages, "комната закрыта") {
		t.Fatalf("сообщение новой комнаты: %s", newMessages)
	}

	e.call(e.admin, http.MethodGet, synV1+"/rooms/"+url.PathEscape(roomID), "", http.StatusNotFound)
	e.membership(e.bob, roomID, "join", "", http.StatusForbidden)

	if byRoom := e.json(http.MethodGet, synV2+"/rooms/"+url.PathEscape(roomID)+"/delete_status", "", http.StatusOK); len(byRoom["results"].([]any)) != 1 {
		t.Fatalf("статус по комнате: %v", byRoom)
	}

	e.call(e.admin, http.MethodGet, synV2+"/rooms/delete_status/nope", "", http.StatusNotFound)

	// Удаление v1 без purge: участники выходят, комната остается заблокированной.
	result := e.json(http.MethodDelete, synV1+"/rooms/"+url.PathEscape(private), `{"block":true,"purge":false}`, http.StatusOK)
	if len(result["kicked_users"].([]any)) != 2 {
		t.Fatalf("удаление v1: %v", result)
	}

	e.membership(e.alice, private, "join", "", http.StatusForbidden)
}

// TestSynapseAdminMedia — медиа: список медиа комнаты, карантин, удаление,
// очистка кеша чужих медиа и статистика по пользователям.
func TestSynapseAdminMedia(t *testing.T) {
	e := newSynapseAdminEnv(t, nil)

	upload := do(t, e.server, http.MethodPost, "/_matrix/media/v3/upload?filename=cat.png", "картинка-кота", e.alice)
	if upload.Code != http.StatusOK {
		t.Fatalf("upload: %d %s", upload.Code, upload.Body.String())
	}

	var uploaded struct {
		ContentURI string `json:"content_uri"`
	}

	_ = json.Unmarshal(upload.Body.Bytes(), &uploaded)
	mediaID := strings.TrimPrefix(uploaded.ContentURI, "mxc://test.local/")

	roomID := e.createRoom(e.alice, `{"preset":"private_chat"}`)
	e.call(e.alice, http.MethodPut, e.path(roomID, "/send/m.room.message/m1"),
		`{"msgtype":"m.image","body":"кот","url":"`+uploaded.ContentURI+`","info":{"thumbnail_url":"mxc://remote.example/thumb"}}`, http.StatusOK)

	roomMedia := e.json(http.MethodGet, synV1+"/room/"+url.PathEscape(roomID)+"/media", "", http.StatusOK)
	if local := roomMedia["local"].([]any); len(local) != 1 || local[0] != uploaded.ContentURI || len(roomMedia["remote"].([]any)) != 1 {
		t.Fatalf("медиа комнаты: %v", roomMedia)
	}

	stats := e.json(http.MethodGet, synV1+"/statistics/users/media?order_by=media_length&dir=b", "", http.StatusOK)
	statUsers := stats["users"].([]any)

	if stats["total"] != float64(1) || statUsers[0].(map[string]any)["user_id"] != e.aliceID ||
		statUsers[0].(map[string]any)["media_count"] != float64(1) {
		t.Fatalf("статистика медиа: %v", stats)
	}

	download := "/_matrix/client/v1/media/download/test.local/" + mediaID
	e.call(e.admin, http.MethodPost, synV1+"/media/quarantine/test.local/"+mediaID, `{}`, http.StatusOK)

	if rec := do(t, e.server, http.MethodGet, download, "", e.bob); rec.Code == http.StatusOK {
		t.Fatalf("скачивание из карантина: %d", rec.Code)
	}

	e.call(e.admin, http.MethodPost, synV1+"/media/unquarantine/test.local/"+mediaID, `{}`, http.StatusOK)
	e.call(e.bob, http.MethodGet, download, "", http.StatusOK)

	deleted := e.json(http.MethodDelete, synV1+"/media/test.local/"+mediaID, "", http.StatusOK)
	if deleted["total"] != float64(1) || deleted["deleted_media"].([]any)[0] != mediaID {
		t.Fatalf("удаление медиа: %v", deleted)
	}

	if rec := do(t, e.server, http.MethodGet, download, "", e.bob); rec.Code != http.StatusNotFound {
		t.Fatalf("скачивание удаленного: %d", rec.Code)
	}

	e.call(e.admin, http.MethodDelete, synV1+"/media/test.local/"+mediaID, "", http.StatusNotFound)
	e.call(e.admin, http.MethodDelete, synV1+"/media/remote.example/x", "", http.StatusBadRequest)

	e.call(e.admin, http.MethodPost, synV1+"/purge_media_cache?before_ts=1000", "", http.StatusBadRequest)
	e.call(e.admin, http.MethodPost, synV1+"/purge_media_cache", "", http.StatusBadRequest)

	if purged := e.json(http.MethodPost, synV1+"/purge_media_cache?before_ts=31000000000", "", http.StatusOK); purged["deleted"] != float64(0) {
		t.Fatalf("очистка кеша: %v", purged)
	}
}
