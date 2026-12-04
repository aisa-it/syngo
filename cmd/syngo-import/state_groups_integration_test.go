//go:build integration

package main

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/aisa-it/syngo/internal/store"
	"github.com/aisa-it/syngo/internal/testdb"
)

// TestImportStateGroupLines - строки kind=state_group дампа (syngo-synapse-export
// и syngo-export с v1.165.6) доходят до импорта событий: группы переносятся с теми
// же id, события связываются с ними, манифест сходится. В v1.165.6 syngo-import
// пропускал такие строки как неизвестные, и импорт любого настоящего Synapse
// падал с «дамп неполный: в манифесте N групп состояния, в дампе 0».
func TestImportStateGroupLines(t *testing.T) {
	dsn := testdb.DSN(t)

	migrateSchema(t, dsn)

	ctx := context.Background()

	db, err := store.Open(ctx, dsn, 8, 0)
	if err != nil {
		t.Fatalf("open db: %v", err)
	}

	t.Cleanup(db.Close)

	path := writeDump(t,
		`{"kind":"user","user_id":"@alice:test.local","localpart":"alice"}`,
		`{"kind":"room","room_id":"!r:test.local","room_version":"10","creator":"@alice:test.local"}`,
		`{"kind":"state_group","room_id":"!r:test.local","state_group":40,"entries":[["m.room.create","","$c"]]}`,
		`{"kind":"state_group","room_id":"!r:test.local","state_group":41,"prev_group":40,"entries":[["m.room.member","@alice:test.local","$j"]]}`,
		`{"kind":"event","room_id":"!r:test.local","event_id":"$c","type":"m.room.create","sender":"@alice:test.local","state_key":"","content":{"creator":"@alice:test.local","room_version":"10"},"depth":1,"origin_server_ts":1,"stream_ordering":1,"state_group":40}`,
		`{"kind":"event","room_id":"!r:test.local","event_id":"$j","type":"m.room.member","sender":"@alice:test.local","state_key":"@alice:test.local","content":{"membership":"join"},"depth":2,"origin_server_ts":2,"stream_ordering":2,"prev_events":["$c"],"state_group":41}`,
		`{"kind":"manifest","events":2,"state_rows":0,"state_groups":2}`,
	)

	report := filepath.Join(t.TempDir(), "r.json")

	if err := runCmd(t, "-dsn", dsn, "-file", path, "-dry-run", "-report", report); err != nil {
		t.Fatalf("dry-run: %v", err)
	}

	if err := runCmd(t, "-dsn", dsn, "-file", path, "-report", report); err != nil {
		t.Fatalf("импорт дампа с группами состояния: %v", err)
	}

	var groups, chain, links int
	if err := db.Pool().QueryRow(ctx, `SELECT
		(SELECT count(*) FROM state_groups),
		(SELECT chain_len FROM state_groups WHERE id = 41 AND prev_group = 40),
		(SELECT count(*) FROM event_state_groups)`).Scan(&groups, &chain, &links); err != nil {
		t.Fatalf("группы после импорта: %v", err)
	}

	if groups != 2 || chain != 1 || links != 2 {
		t.Fatalf("группы %d, chain_len %d, связей %d; ожидали 2, 1, 2", groups, chain, links)
	}
}
