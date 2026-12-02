//go:build integration

package main

import (
	"context"
	"encoding/json"
	"path/filepath"
	"slices"
	"testing"

	"github.com/aisa-it/syngo/internal/store"
	"github.com/aisa-it/syngo/internal/testdb"
)

// TestImportForeignRoom — комната, созданная на другом сервере, переносится с
// -server-name целиком: сама комната, ее события, состояние из send_join
// (в Synapse это outlier), членство локальных и удаленных участников с
// отправителем и свой алиас на нее. После переезда комната живая: состояние
// полное, outlier не видны в timeline, события уходят на сервер удаленного
// участника.
//
// Раньше такая комната отбрасывалась фильтром -server-name вместе с событиями,
// а outlier уходили в excluded_events - room_state терял create, power_levels и
// участников.
func TestImportForeignRoom(t *testing.T) {
	dsn := testdb.DSN(t)

	migrateSchema(t, dsn)

	db, err := store.Open(context.Background(), dsn, 4, 0)
	if err != nil {
		t.Fatalf("open db: %v", err)
	}

	t.Cleanup(db.Close)

	const roomID = "!foreign:remote.test"

	event := func(id, typ, sender string, stateKey *string, content string, stream int64, outlier bool, prev, auth []string) string {
		rec := map[string]any{
			"kind": "event", "room_id": roomID, "event_id": id, "type": typ, "sender": sender,
			"content": json.RawMessage(content), "origin_server_ts": 1_700_000_000_000 + stream, "depth": stream,
			"stream_ordering": stream, "prev_events": prev, "auth_events": auth, "outlier": outlier,
		}
		if stateKey != nil {
			rec["state_key"] = *stateKey
		}

		raw, err := json.Marshal(rec)
		if err != nil {
			t.Fatal(err)
		}

		return string(raw)
	}

	key := func(s string) *string { return &s }
	empty := key("")

	lines := []string{
		`{"kind":"user","user_id":"@alice:test.local","localpart":"alice"}`,
		`{"kind":"user","user_id":"@bob:remote.test","localpart":"bob"}`,
		`{"kind":"room","room_id":"` + roomID + `","room_version":"10","creator":"@bob:remote.test"}`,
		`{"kind":"room_alias","alias":"#hq:test.local","room_id":"` + roomID + `","creator":"@alice:test.local"}`,
		// Состояние из send_join (outlier в Synapse).
		event("$create", "m.room.create", "@bob:remote.test", empty,
			`{"creator":"@bob:remote.test","room_version":"10"}`, 1, true, nil, nil),
		event("$bobjoin", "m.room.member", "@bob:remote.test", key("@bob:remote.test"),
			`{"membership":"join"}`, 2, true, []string{"$create"}, []string{"$create"}),
		event("$pl", "m.room.power_levels", "@bob:remote.test", empty,
			`{"users":{"@bob:remote.test":100}}`, 3, true, []string{"$bobjoin"}, []string{"$create", "$bobjoin"}),
		event("$jr", "m.room.join_rules", "@bob:remote.test", empty,
			`{"join_rule":"public"}`, 4, true, []string{"$pl"}, []string{"$create", "$bobjoin", "$pl"}),
		// Вход нашего пользователя и сообщение - timeline.
		event("$alicejoin", "m.room.member", "@alice:test.local", key("@alice:test.local"),
			`{"membership":"join"}`, 5, false, []string{"$jr"}, []string{"$create", "$pl", "$jr"}),
		event("$msg", "m.room.message", "@bob:remote.test", nil,
			`{"msgtype":"m.text","body":"привет"}`, 6, false, []string{"$alicejoin"}, []string{"$create", "$bobjoin", "$pl"}),
		`{"kind":"state","room_id":"` + roomID + `","type":"m.room.create","state_key":"","event_id":"$create"}`,
		`{"kind":"state","room_id":"` + roomID + `","type":"m.room.power_levels","state_key":"","event_id":"$pl"}`,
		`{"kind":"state","room_id":"` + roomID + `","type":"m.room.join_rules","state_key":"","event_id":"$jr"}`,
		`{"kind":"state","room_id":"` + roomID + `","type":"m.room.member","state_key":"@bob:remote.test","event_id":"$bobjoin"}`,
		`{"kind":"state","room_id":"` + roomID + `","type":"m.room.member","state_key":"@alice:test.local","event_id":"$alicejoin"}`,
		`{"kind":"manifest","events":6,"min_stream":1,"max_stream":6,"null_stream":0,"rooms":1,"state_rows":5}`,
		`{"kind":"membership","room_id":"` + roomID + `","user_id":"@alice:test.local","sender":"@alice:test.local","membership":"join","forgotten":false,"event_id":"$alicejoin"}`,
		`{"kind":"membership","room_id":"` + roomID + `","user_id":"@bob:remote.test","sender":"@bob:remote.test","membership":"join","forgotten":false,"event_id":"$bobjoin"}`,
	}

	if err := runCmd(t, "-dsn", dsn, "-file", writeDump(t, lines...), "-server-name", "test.local",
		"-report", filepath.Join(t.TempDir(), "r.json")); err != nil {
		t.Fatalf("импорт: %v", err)
	}

	ctx := context.Background()
	pool := db.Pool()

	var users, rooms int
	if err := pool.QueryRow(ctx, `SELECT (SELECT count(*) FROM users), (SELECT count(*) FROM rooms WHERE room_id = $1)`,
		roomID).Scan(&users, &rooms); err != nil {
		t.Fatal(err)
	}

	if users != 1 || rooms != 1 {
		t.Fatalf("пользователей %d (ожидали 1: только свой), комната другого сервера: %d", users, rooms)
	}

	// Состояние полное: все ключи, включая outlier из send_join.
	var stateRows int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM room_state WHERE room_id = $1`, roomID).Scan(&stateRows); err != nil {
		t.Fatal(err)
	}

	if stateRows != 5 {
		t.Fatalf("room_state комнаты другого сервера: %d строк, ожидали 5 (create, power_levels, join_rules, 2 участника)", stateRows)
	}

	// outlier - в events с outlier и не видны в timeline.
	var outliers int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM events WHERE room_id = $1 AND outlier`, roomID).Scan(&outliers); err != nil {
		t.Fatal(err)
	}

	if outliers != 4 {
		t.Fatalf("outlier в events: %d, ожидали 4", outliers)
	}

	timeline, err := store.NewRoomStore(db).RoomEvents(ctx, roomID, 1<<40, 100, true)
	if err != nil {
		t.Fatalf("timeline: %v", err)
	}

	var ids []string
	for i := range timeline {
		ids = append(ids, timeline[i].EventID)
	}

	slices.Sort(ids)

	if !slices.Equal(ids, []string{"$alicejoin", "$msg"}) {
		t.Fatalf("timeline = %v, ожидали только $alicejoin и $msg", ids)
	}

	// Членство локального и удаленного участника с отправителем.
	rows, err := pool.Query(ctx, `
		SELECT user_id || '=' || membership || '/' || sender FROM room_memberships WHERE room_id = $1 ORDER BY user_id`, roomID)
	if err != nil {
		t.Fatal(err)
	}

	var memberships []string

	for rows.Next() {
		var m string
		if err := rows.Scan(&m); err != nil {
			t.Fatal(err)
		}

		memberships = append(memberships, m)
	}

	rows.Close()

	want := []string{"@alice:test.local=join/@alice:test.local", "@bob:remote.test=join/@bob:remote.test"}
	if !slices.Equal(memberships, want) {
		t.Fatalf("членство = %v, ожидали %v", memberships, want)
	}

	// Свой алиас на комнату другого сервера.
	var aliasRoom string
	if err := pool.QueryRow(ctx, `SELECT room_id FROM room_aliases WHERE room_alias = '#hq:test.local'`).Scan(&aliasRoom); err != nil || aliasRoom != roomID {
		t.Fatalf("алиас: %q, %v", aliasRoom, err)
	}

	// Федерация после переезда: события комнаты уходят на сервер участника.
	destinations, err := db.DestinationsForRoom(ctx, roomID, "test.local")
	if err != nil {
		t.Fatalf("DestinationsForRoom: %v", err)
	}

	if !slices.Equal(destinations, []string{"remote.test"}) {
		t.Fatalf("получатели событий комнаты: %v, ожидали [remote.test]", destinations)
	}
}
