//go:build integration

package importevents_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/aisa-it/syngo/internal/importevents"
	"github.com/aisa-it/syngo/internal/store"
	"github.com/aisa-it/syngo/internal/synapseexport"
	"github.com/aisa-it/syngo/internal/testdb"
)

// TestImportSynapseStateGroups — группы состояния Synapse переносятся с
// событиями: состояние на позиции импортированной истории берется из группы,
// а не эвристикой по ключу.
//
// Комната: состояние из send_join (outlier), где проигравший разрешение
// power_levels и глубже, и позже по stream_ordering; вход и topic - timeline.
// Группы: снимок после входа (записи режутся на строки по 2), дельта с topic,
// дельта с основой большего id (ссылка откладывается до конца импорта) и
// дельта с невыгруженной основой (неполна - удаляется вместе со связями).
// Отклоненное событие с группой у Synapse связи не получает: оно в
// excluded_events.
func TestImportSynapseStateGroups(t *testing.T) {
	db := freshDB(t)
	src := synapseStateGroupSchema(t, db)
	ctx := context.Background()

	const roomID = "!sg:remote.test"

	if _, err := db.Pool().Exec(ctx,
		`INSERT INTO rooms (room_id, room_version, creator) VALUES ($1, '10', '@bob:remote.test')`, roomID); err != nil {
		t.Fatal(err)
	}

	exec := func(sql string, args ...any) {
		t.Helper()

		if _, err := src.Exec(ctx, sql, args...); err != nil {
			t.Fatalf("%s: %v", sql, err)
		}
	}

	type ev struct {
		id, typ, stateKey string
		stream, depth     int64
		outlier, rejected bool
	}

	events := []ev{
		{"$create", "m.room.create", "", 1, 1, true, false},
		{"$pl-chosen", "m.room.power_levels", "", 2, 4, true, false},
		{"$pl-lost", "m.room.power_levels", "", 3, 5, true, false},
		{"$bob", "m.room.member", "@bob:remote.test", 4, 2, true, false},
		{"$alice", "m.room.member", "@alice:test.local", 5, 6, false, false},
		{"$topic", "m.room.topic", "", 6, 7, false, false},
		{"$msg", "m.room.message", "-", 7, 8, false, false},
		{"$rejected", "m.room.topic", "", 8, 9, false, true},
		{"$orphan", "m.room.message", "-", 9, 10, false, false},
	}

	for _, e := range events {
		var stateKey any = e.stateKey
		if e.stateKey == "-" {
			stateKey = nil
		}

		pdu := map[string]any{
			"type": e.typ, "room_id": roomID, "sender": "@bob:remote.test", "content": map[string]any{},
			"prev_events": []string{}, "auth_events": []string{}, "depth": e.depth, "origin_server_ts": e.stream,
		}
		if stateKey != nil {
			pdu["state_key"] = stateKey
		}

		body, err := json.Marshal(pdu)
		if err != nil {
			t.Fatal(err)
		}

		var reason any
		if e.rejected {
			reason = "auth_error"
		}

		exec(`INSERT INTO events (event_id, room_id, type, sender, state_key, origin_server_ts, depth, stream_ordering, outlier, rejection_reason)
			VALUES ($1, $2, $3, '@bob:remote.test', $4, $5, $6, $5, $7, $8)`,
			e.id, roomID, e.typ, stateKey, e.stream, e.depth, e.outlier, reason)
		exec(`INSERT INTO event_json (event_id, room_id, json, internal_metadata, format_version) VALUES ($1, $2, $3, '{}', 3)`,
			e.id, roomID, string(body))
	}

	for _, row := range [][2]string{{"m.room.create", "$create"}, {"m.room.power_levels", "$pl-chosen"}, {"m.room.topic", "$topic"}} {
		exec(`INSERT INTO current_state_events (room_id, type, state_key, event_id) VALUES ($1, $2, '', $3)`, roomID, row[0], row[1])
	}

	groups := []struct {
		id, prev int64
		entries  [][3]string
	}{
		{10, 0, [][3]string{
			{"m.room.create", "", "$create"}, {"m.room.power_levels", "", "$pl-chosen"},
			{"m.room.member", "@bob:remote.test", "$bob"}, {"m.room.member", "@alice:test.local", "$alice"},
		}},
		{11, 10, [][3]string{{"m.room.topic", "", "$topic"}}},
		{12, 13, [][3]string{{"m.room.topic", "", "$topic"}}}, // основа с большим id
		{13, 0, [][3]string{{"m.room.create", "", "$create"}, {"m.room.power_levels", "", "$pl-chosen"}}},
		{14, 99, [][3]string{{"m.room.topic", "", "$topic"}}}, // основы 99 нет
	}

	for _, g := range groups {
		exec(`INSERT INTO state_groups (id, room_id, event_id) VALUES ($1, $2, '$x')`, g.id, roomID)

		if g.prev != 0 {
			exec(`INSERT INTO state_group_edges (state_group, prev_state_group) VALUES ($1, $2)`, g.id, g.prev)
		}

		for _, e := range g.entries {
			exec(`INSERT INTO state_groups_state (state_group, room_id, type, state_key, event_id) VALUES ($1, $2, $3, $4, $5)`,
				g.id, roomID, e[0], e[1], e[2])
		}
	}

	for event, group := range map[string]int64{"$alice": 10, "$topic": 11, "$msg": 11, "$rejected": 11, "$orphan": 14} {
		exec(`INSERT INTO event_to_state_groups (event_id, state_group) VALUES ($1, $2)`, event, group)
	}

	var dump bytes.Buffer

	manifest, err := synapseexport.ExportEvents(ctx, src, &dump, synapseexport.Options{BatchSize: 3, StateGroupChunk: 2})
	if err != nil {
		t.Fatalf("выгрузка: %v", err)
	}

	if manifest.StateGroups != 5 || strings.Count(dump.String(), `"kind":"state_group"`) != 6 {
		t.Fatalf("выгружено групп %d (строк %d), ожидали 5 групп в 6 строках",
			manifest.StateGroups, strings.Count(dump.String(), `"kind":"state_group"`))
	}

	report, err := importevents.New(importevents.NewStoreWriter(db), importevents.Options{BatchSize: 4, ProgressEvery: -1}).
		Import(ctx, &dump)
	if err != nil {
		t.Fatalf("импорт: %v\n%s", err, report.Text())
	}

	if report.StateGroups != 4 || report.StateGroupsBroken != 1 {
		t.Fatalf("групп %d, битых %d; ожидали 4 и 1\n%s", report.StateGroups, report.StateGroupsBroken, report.Text())
	}

	pool := db.Pool()

	chains := map[int64]string{}

	rows, err := pool.Query(ctx, `SELECT id, coalesce(prev_group, 0), chain_len FROM state_groups ORDER BY id`)
	if err != nil {
		t.Fatal(err)
	}

	for rows.Next() {
		var id, prev, chain int64
		if err := rows.Scan(&id, &prev, &chain); err != nil {
			t.Fatal(err)
		}

		chains[id] = fmt.Sprintf("prev=%d chain=%d", prev, chain)
	}

	rows.Close()

	wantChains := map[int64]string{10: "prev=0 chain=0", 11: "prev=10 chain=1", 12: "prev=13 chain=1", 13: "prev=0 chain=0"}
	if fmt.Sprint(chains) != fmt.Sprint(wantChains) {
		t.Fatalf("группы: %v, ожидали %v", chains, wantChains)
	}

	links := map[string]int64{}

	rows, err = pool.Query(ctx, `SELECT event_id, state_group FROM event_state_groups`)
	if err != nil {
		t.Fatal(err)
	}

	for rows.Next() {
		var event string

		var group int64
		if err := rows.Scan(&event, &group); err != nil {
			t.Fatal(err)
		}

		links[event] = group
	}

	rows.Close()

	wantLinks := map[string]int64{"$alice": 10, "$topic": 11, "$msg": 11}
	if fmt.Sprint(links) != fmt.Sprint(wantLinks) {
		t.Fatalf("связи событий: %v, ожидали %v (без отклоненного и без битой группы)", links, wantLinks)
	}

	// Новые группы syngo получат id выше импортированных.
	var next int64
	if err := pool.QueryRow(ctx, `SELECT nextval(pg_get_serial_sequence('state_groups', 'id'))`).Scan(&next); err != nil || next <= 13 {
		t.Fatalf("sequence state_groups: следующий id %d (%v), ожидали больше 13", next, err)
	}

	// Состояние на позиции сообщения - из группы: выбранные power_levels, хотя
	// проигравшие и глубже, и позже по stream_ordering.
	state, err := store.NewRoomStore(db).StateAtStream(ctx, roomID, 7)
	if err != nil {
		t.Fatalf("StateAtStream: %v", err)
	}

	got := map[string]string{}
	for _, e := range state {
		got[e.Type+"|"+*e.StateKey] = e.EventID
	}

	if got["m.room.power_levels|"] != "$pl-chosen" || got["m.room.topic|"] != "$topic" || len(got) != 5 {
		t.Fatalf("состояние на позиции 7: %v", got)
	}

	// Сверка с источником: все сходится, кроме удаленной битой группы и ее
	// связи - это расхождение и должно быть видно.
	verify, err := synapseexport.Verify(ctx, src, pool, synapseexport.VerifyOptions{ServerName: "test.local"})
	if err != nil {
		t.Fatalf("сверка: %v", err)
	}

	if !verify.StateGroupsChecked || verify.StateGroups != 5 || verify.TargetStateGroups != 4 ||
		verify.StateGroupLinks != 4 || verify.TargetStateGroupLinks != 3 ||
		len(verify.Problems) != 1 || !strings.Contains(verify.Problems[0], "группы состояния") {
		t.Fatalf("сверка групп состояния:\n%s", verify.Text())
	}
}

// synapseStateGroupSchema - схема Synapse с таблицами, которые читает
// выгрузка событий, и таблицами групп состояния.
func synapseStateGroupSchema(t *testing.T, db *store.DB) *pgxpool.Pool {
	t.Helper()

	ctx := context.Background()

	if _, err := db.Pool().Exec(ctx, `
		DROP SCHEMA IF EXISTS synapse_sg CASCADE;
		CREATE SCHEMA synapse_sg;
		CREATE TABLE synapse_sg.events (
			event_id text NOT NULL, room_id text NOT NULL, type text NOT NULL, sender text, state_key text,
			origin_server_ts bigint, depth bigint NOT NULL, stream_ordering bigint, outlier boolean NOT NULL,
			rejection_reason text);
		CREATE TABLE synapse_sg.event_json (
			event_id text NOT NULL, room_id text NOT NULL, json text NOT NULL, internal_metadata text NOT NULL,
			format_version integer);
		CREATE TABLE synapse_sg.rejections (event_id text NOT NULL, reason text NOT NULL);
		CREATE TABLE synapse_sg.current_state_events (
			event_id text NOT NULL, room_id text NOT NULL, type text NOT NULL, state_key text NOT NULL,
			membership text);
		CREATE TABLE synapse_sg.redactions (
			event_id text NOT NULL, redacts text NOT NULL, have_censored boolean NOT NULL DEFAULT false,
			received_ts bigint, recheck boolean NOT NULL DEFAULT true);
		CREATE TABLE synapse_sg.users (name text, deactivated smallint NOT NULL DEFAULT 0);
		CREATE TABLE synapse_sg.room_aliases (room_alias text NOT NULL, room_id text NOT NULL, creator text);
		CREATE TABLE synapse_sg.state_groups (id bigint NOT NULL, room_id text NOT NULL, event_id text NOT NULL);
		CREATE TABLE synapse_sg.state_group_edges (state_group bigint NOT NULL, prev_state_group bigint NOT NULL);
		CREATE TABLE synapse_sg.state_groups_state (
			state_group bigint, room_id text, type text, state_key text, event_id text);
		CREATE TABLE synapse_sg.event_to_state_groups (event_id text NOT NULL, state_group bigint NOT NULL);`); err != nil {
		t.Fatalf("схема Synapse: %v", err)
	}

	t.Cleanup(func() {
		_, _ = db.Pool().Exec(context.Background(), "DROP SCHEMA IF EXISTS synapse_sg CASCADE")
	})

	dsn := testdb.DSN(t)

	sep := "?"
	if strings.Contains(dsn, "?") {
		sep = "&"
	}

	src, err := pgxpool.New(ctx, dsn+sep+"search_path=synapse_sg")
	if err != nil {
		t.Fatalf("пул Synapse: %v", err)
	}

	t.Cleanup(src.Close)

	return src
}
