package api

import (
	"encoding/json"
	"net/http"
	"net/url"
	"testing"
)

// TestMessagesOmitEndWhenHistoryExhausted — /messages без событий не отдаёт
// end (спека: конец истории). Rust SDK/Element X считает hit_end_of_timeline
// только при отсутствии end; end == start оставлял вечную загрузку в новой
// комнате.
func TestMessagesOmitEndWhenHistoryExhausted(t *testing.T) {
	t.Parallel()

	server, _ := newSyncServer(t)
	alice := registerUser(t, server, "alice", "correct horse battery")
	roomID := createRoomWith(t, server, alice.AccessToken, `{"name":"new room"}`)

	rec := do(t, server, http.MethodGet, "/_matrix/client/v3/sync", "", alice.AccessToken)
	if rec.Code != http.StatusOK {
		t.Fatalf("sync: %d %s", rec.Code, rec.Body.String())
	}

	resp := decodeSync(t, rec.Body.Bytes())
	prevBatch := resp.Rooms.Join[roomID].Timeline.PrevBatch
	if prevBatch == "" {
		t.Fatal("prev_batch пуст")
	}

	// Начало новой комнаты: от prev_batch назад событий нет — end должен
	// отсутствовать, а start остаётся переданным токеном.
	path := "/_matrix/client/v3/rooms/" + url.PathEscape(roomID) + "/messages?dir=b&limit=50&from=" + url.QueryEscape(prevBatch)
	rec = do(t, server, http.MethodGet, path, "", alice.AccessToken)
	if rec.Code != http.StatusOK {
		t.Fatalf("messages: %d %s", rec.Code, rec.Body.String())
	}

	var raw map[string]json.RawMessage
	if err := json.Unmarshal(rec.Body.Bytes(), &raw); err != nil {
		t.Fatalf("decode: %v", err)
	}

	if _, ok := raw["end"]; ok {
		t.Fatalf("end не должен отдаваться в конце истории: %s", rec.Body.String())
	}

	var start string
	if err := json.Unmarshal(raw["start"], &start); err != nil || start != prevBatch {
		t.Fatalf("start = %q, ожидали исходный токен %q", start, prevBatch)
	}
}
