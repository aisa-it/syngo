//go:build integration

package store

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/pgx/v5"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	"github.com/jackc/pgx/v5"

	"github.com/aisa-it/syngo/internal/core"
	"github.com/aisa-it/syngo/internal/testdb"
)

// TestWriteRoomStateDropsRemovedMembership — ключ членства, которого нет в
// разрешенном состоянии, снимает и строку room_memberships. Раньше удалялась
// только строка room_state, а room_memberships хранил прежний join: пользователь,
// чей join не прошел разрешение форка, продолжал читать комнату.
func TestWriteRoomStateDropsRemovedMembership(t *testing.T) {
	dsn := testdb.DSN(t)

	m, err := migrate.New("file://../../migrations", "pgx5://"+strings.TrimPrefix(dsn, "postgres://"))
	if err != nil {
		t.Fatalf("migrate init: %v", err)
	}

	if err := m.Down(); err != nil && !errors.Is(err, migrate.ErrNoChange) {
		t.Fatalf("clean: %v", err)
	}

	if err := m.Up(); err != nil {
		t.Fatalf("up: %v", err)
	}

	t.Cleanup(func() {
		_ = m.Down()
		_, _ = m.Close()
	})

	ctx := context.Background()

	db, err := OpenWithOptions(ctx, Options{DSN: dsn, MaxConns: 2})
	if err != nil {
		t.Fatalf("open: %v", err)
	}

	t.Cleanup(db.Close)

	const roomID, userID = "!fork:remote.test", "@x:remote.test"

	for _, stmt := range []string{
		`INSERT INTO rooms (room_id, creator, room_version) VALUES ('` + roomID + `', '@alice:remote.test', '11')`,
		`INSERT INTO events (event_id, room_id, type, sender, state_key, content, prev_events, auth_events,
		                     depth, origin_server_ts, origin)
		 VALUES ('$x-join', '` + roomID + `', 'm.room.member', '` + userID + `', '` + userID + `',
		         '{"membership":"join"}', '{}', '{}', 2, 2, 'remote.test')`,
		`INSERT INTO room_state (room_id, type, state_key, event_id)
		 VALUES ('` + roomID + `', 'm.room.member', '` + userID + `', '$x-join')`,
		`INSERT INTO room_memberships (event_id, room_id, user_id, sender, membership)
		 VALUES ('$x-join', '` + roomID + `', '` + userID + `', '` + userID + `', 'join')`,
	} {
		if _, err := db.pool.Exec(ctx, stmt); err != nil {
			t.Fatalf("seed: %v", err)
		}
	}

	tx, err := db.pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}

	defer func() { _ = tx.Rollback(ctx) }()

	removed := []core.StateRow{{Type: "m.room.member", StateKey: userID}}
	if err := newRoomStateTx(tx, roomID).writeRoomState(ctx, removed); err != nil {
		t.Fatalf("writeRoomState: %v", err)
	}

	if err := tx.Commit(ctx); err != nil {
		t.Fatal(err)
	}

	var membership string

	err = db.pool.QueryRow(ctx,
		`SELECT membership FROM room_memberships WHERE room_id = $1 AND user_id = $2`, roomID, userID).Scan(&membership)
	if !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("членство после удаления ключа: %q, %v (ожидали отсутствие)", membership, err)
	}
}
