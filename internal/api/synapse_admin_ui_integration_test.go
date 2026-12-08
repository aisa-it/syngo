//go:build integration

package api

import (
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"
)

func TestSynapseAdminUIEndpoints(t *testing.T) {
	e := newSynapseAdminEnv(t, nil)
	ctx := t.Context()

	// Whois: подключения устройств с IP и последней активностью.
	if _, err := e.server.db.Pool().Exec(ctx, `UPDATE devices SET last_seen_ip='192.0.2.1', last_seen_at=now(),
		display_name='Alice phone' WHERE user_id=$1`, e.aliceID); err != nil {
		t.Fatal(err)
	}
	whois := e.json(http.MethodGet, synV1+"/whois/"+url.PathEscape(e.aliceID), "", http.StatusOK)
	if whois["user_id"] != e.aliceID || !strings.Contains(fmt.Sprint(whois["devices"]), "192.0.2.1") {
		t.Fatalf("whois = %v", whois)
	}

	// Media/pushers пользователя.
	if _, err := e.server.db.Pool().Exec(ctx, `INSERT INTO media
		(content_uri, media_id, server_name, uploader, content_type, size_bytes, storage_key)
		VALUES ('mxc://test.local/ui-media', 'ui-media', 'test.local', $1, 'image/png', 123, 'ui-media')`, e.aliceID); err != nil {
		t.Fatal(err)
	}
	media := e.json(http.MethodGet, synV1+"/users/"+url.PathEscape(e.aliceID)+"/media", "", http.StatusOK)
	if media["total"] != float64(1) || !strings.Contains(fmt.Sprint(media["media"]), "ui-media") {
		t.Fatalf("user media = %v", media)
	}
	pusher := `{"kind":"http","app_id":"org.example.ui","pushkey":"ui-push","app_display_name":"UI",` +
		`"device_display_name":"UI","lang":"en","data":{"url":"https://push.example.org/_matrix/push/v1/notify"}}`
	e.call(e.alice, http.MethodPost, "/_matrix/client/v3/pushers/set", pusher, http.StatusOK)
	pushers := e.json(http.MethodGet, synV1+"/users/"+url.PathEscape(e.aliceID)+"/pushers", "", http.StatusOK)
	if pushers["total"] != float64(1) || !strings.Contains(fmt.Sprint(pushers["pushers"]), "ui-push") {
		t.Fatalf("pushers = %v", pushers)
	}

	// Room state и forward extremities.
	roomID := e.createRoom(e.alice, `{"name":"UI room","preset":"public_chat"}`)
	e.membership(e.bob, roomID, "join", "", http.StatusOK)
	eventID := e.send(e.bob, roomID, "ui-message", "reported text", http.StatusOK)
	state := e.json(http.MethodGet, synV1+"/rooms/"+url.PathEscape(roomID)+"/state?type=m.room.name", "", http.StatusOK)
	if !strings.Contains(fmt.Sprint(state["state"]), "UI room") {
		t.Fatalf("room state = %v", state)
	}
	ext := e.json(http.MethodGet, synV1+"/rooms/"+url.PathEscape(roomID)+"/forward_extremities", "", http.StatusOK)
	if ext["count"].(float64) < 1 || !strings.Contains(fmt.Sprint(ext["results"]), eventID) {
		t.Fatalf("forward extremities = %v", ext)
	}
	deletedExt := e.json(http.MethodDelete, synV1+"/rooms/"+url.PathEscape(roomID)+"/forward_extremities", "", http.StatusOK)
	if deletedExt["deleted"].(float64) < 1 {
		t.Fatalf("delete extremities = %v", deletedExt)
	}

	// Клиент создаёт жалобу, админ фильтрует, читает и удаляет её.
	reportPath := "/_matrix/client/v3/rooms/" + url.PathEscape(roomID) + "/report/" + url.PathEscape(eventID)
	e.call(e.alice, http.MethodPost, reportPath, `{"reason":"abuse","score":-1}`, http.StatusOK)
	reports := e.json(http.MethodGet, synV1+"/event_reports?user_id="+url.QueryEscape(e.aliceID), "", http.StatusOK)
	items, _ := reports["event_reports"].([]any)
	if reports["total"] != float64(1) || len(items) != 1 {
		t.Fatalf("event reports = %v", reports)
	}
	report := items[0].(map[string]any)
	reportID := int64(report["id"].(float64))
	if report["event_sender_user_id"] != e.bobID || report["reason"] != "abuse" {
		t.Fatalf("report = %v", report)
	}
	detail := e.json(http.MethodGet, fmt.Sprintf("%s/event_reports/%d", synV1, reportID), "", http.StatusOK)
	if detail["event_id"] != eventID || detail["score"] != float64(-1) {
		t.Fatalf("report detail = %v", detail)
	}
	e.json(http.MethodDelete, fmt.Sprintf("%s/event_reports/%d", synV1, reportID), "", http.StatusOK)
	e.call(e.admin, http.MethodGet, fmt.Sprintf("%s/event_reports/%d", synV1, reportID), "", http.StatusNotFound)

	// Registration tokens: create/list/get/update/delete и valid-фильтр.
	future := time.Now().Add(time.Hour).UnixMilli()
	created := e.json(http.MethodPost, synV1+"/registration_tokens/new",
		fmt.Sprintf(`{"token":"ui-token","uses_allowed":2,"expiry_time":%d}`, future), http.StatusOK)
	if created["token"] != "ui-token" || created["uses_allowed"] != float64(2) {
		t.Fatalf("created token = %v", created)
	}
	valid := e.json(http.MethodGet, synV1+"/registration_tokens?valid=true", "", http.StatusOK)
	if !strings.Contains(fmt.Sprint(valid["registration_tokens"]), "ui-token") {
		t.Fatalf("valid tokens = %v", valid)
	}
	updated := e.json(http.MethodPut, synV1+"/registration_tokens/ui-token", `{"uses_allowed":3}`, http.StatusOK)
	if updated["uses_allowed"] != float64(3) {
		t.Fatalf("updated token = %v", updated)
	}
	e.json(http.MethodGet, synV1+"/registration_tokens/ui-token", "", http.StatusOK)
	e.json(http.MethodDelete, synV1+"/registration_tokens/ui-token", "", http.StatusOK)
	e.call(e.admin, http.MethodGet, synV1+"/registration_tokens/ui-token", "", http.StatusNotFound)

	// Прежний прямой POST тоже остаётся совместимым.
	legacy := e.json(http.MethodPost, synV1+"/registration_tokens", `{"token":"legacy-token"}`, http.StatusOK)
	if legacy["token"] != "legacy-token" {
		t.Fatalf("legacy create = %v", legacy)
	}
	e.json(http.MethodDelete, synV1+"/registration_tokens/legacy-token", "", http.StatusOK)

	// Protect = safe_from_quarantine; защищённое медиа карантин не блокирует.
	e.json(http.MethodPost, synV1+"/media/protect/ui-media", "", http.StatusOK)
	e.json(http.MethodPost, synV1+"/media/quarantine/test.local/ui-media", "", http.StatusOK)
	var safe, blocked bool
	if err := e.server.db.Pool().QueryRow(ctx, `SELECT safe_from_quarantine, blocked FROM media WHERE media_id='ui-media'`).Scan(&safe, &blocked); err != nil || !safe || blocked {
		t.Fatalf("protected media: safe=%v blocked=%v err=%v", safe, blocked, err)
	}
	e.json(http.MethodPost, synV1+"/media/unprotect/ui-media", "", http.StatusOK)
	e.json(http.MethodPost, synV1+"/media/quarantine/test.local/ui-media", "", http.StatusOK)
	if err := e.server.db.Pool().QueryRow(ctx, `SELECT safe_from_quarantine, blocked FROM media WHERE media_id='ui-media'`).Scan(&safe, &blocked); err != nil || safe || !blocked {
		t.Fatalf("unprotected media: safe=%v blocked=%v err=%v", safe, blocked, err)
	}

	// Server notices: отдельная системная учётка, одна комната на пользователя,
	// повторный PUT с тем же txnId возвращает тот же event_id.
	notice := `{"user_id":"` + e.aliceID + `","content":{"msgtype":"m.text","body":"maintenance"}}`
	first := e.json(http.MethodPost, synV1+"/send_server_notice", notice, http.StatusOK)
	second := e.json(http.MethodPut, synV1+"/send_server_notice/ui-notice-txn", notice, http.StatusOK)
	third := e.json(http.MethodPut, synV1+"/send_server_notice/ui-notice-txn", notice, http.StatusOK)
	if first["event_id"] == "" || second["event_id"] != third["event_id"] {
		t.Fatalf("notices = %v %v %v", first, second, third)
	}
	var noticeRooms int
	if err := e.server.db.Pool().QueryRow(ctx, `SELECT count(*) FROM server_notice_rooms WHERE user_id=$1`, e.aliceID).Scan(&noticeRooms); err != nil || noticeRooms != 1 {
		t.Fatalf("notice rooms = %d, %v", noticeRooms, err)
	}
}
