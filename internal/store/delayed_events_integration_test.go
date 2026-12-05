//go:build integration

package store_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/aisa-it/syngo/internal/core"
)

// TestDelayedEventsStore — хранилище отложенных событий MSC4140: повтор txn,
// лимит с retry_after, отправка по сроку и восстановление после рестарта
// посреди отправки (помеченные отправляются снова), удаление дублей ключа
// состояния, отмена при деактивации и каскад при удалении комнаты.
func TestDelayedEventsStore(t *testing.T) {
	db := freshAdminDB(t)
	ctx := context.Background()

	adminExec(t, db, `INSERT INTO users (user_id, localpart, password_hash) VALUES ('@alice:test.local', 'alice', ''), ('@bob:test.local', 'bob', '')`)
	adminExec(t, db, `INSERT INTO rooms (room_id, creator) VALUES ('!r:test.local', '@alice:test.local'), ('!gone:test.local', '@alice:test.local')`)

	now := time.Now().UnixMilli()
	key := "@alice:test.local"
	event := func(id, room string, sendTS int64, stateKey *string, txn string) core.DelayedEvent {
		return core.DelayedEvent{
			DelayID: id, UserID: "@alice:test.local", DeviceID: "DEV", RoomID: room, Type: "m.call.member",
			StateKey: stateKey, Content: []byte(`{"n":"` + id + `"}`), Delay: time.Minute, SendTS: sendTS, TxnID: txn,
		}
	}

	for _, ev := range []core.DelayedEvent{
		event("syd_a", "!r:test.local", now-30, &key, "t1"),
		event("syd_b", "!r:test.local", now-20, &key, ""),
		event("syd_c", "!r:test.local", now+60_000, nil, ""),
	} {
		if _, err := db.InsertDelayedEvent(ctx, ev, 4); err != nil {
			t.Fatalf("insert %s: %v", ev.DelayID, err)
		}
	}

	// Повтор txn того же устройства - то же событие, не новое.
	if again, err := db.InsertDelayedEvent(ctx, event("syd_dup", "!r:test.local", now, &key, "t1"), 4); err != nil || again.DelayID != "syd_a" {
		t.Fatalf("повтор txn: %+v %v", again, err)
	}

	// Комната, которой нет, - не найдена.
	if _, err := db.InsertDelayedEvent(ctx, event("syd_x", "!nope:test.local", now, nil, ""), 4); !errors.Is(err, core.ErrNotFound) {
		t.Fatalf("неизвестная комната: %v", err)
	}

	if _, err := db.InsertDelayedEvent(ctx, event("syd_d", "!gone:test.local", now+120_000, nil, ""), 4); err != nil {
		t.Fatal(err)
	}

	// Лимит 4: retry_after - до отправки самого раннего события.
	var limit *core.DelayedEventsLimitError
	if _, err := db.InsertDelayedEvent(ctx, event("syd_e", "!r:test.local", now, nil, ""), 4); !errors.As(err, &limit) {
		t.Fatalf("лимит: %v", err)
	}

	if next, ok, err := db.NextDelayedEventSendTS(ctx); err != nil || !ok || next != now-30 {
		t.Fatalf("ближайшее: %d %v %v", next, ok, err)
	}

	// По сроку: a и b помечаются; повторный вызов без reprocess их не отдает,
	// с reprocess (рестарт посреди отправки) - отдает снова.
	due, err := db.TakeDueDelayedEvents(ctx, now, false)
	if err != nil || len(due) != 2 || due[0].DelayID != "syd_a" || due[0].StateKey == nil || string(due[0].Content) != `{"n": "syd_a"}` {
		t.Fatalf("по сроку: %+v %v", due, err)
	}

	if again, err := db.TakeDueDelayedEvents(ctx, now, false); err != nil || len(again) != 0 {
		t.Fatalf("помеченные повторно: %+v %v", again, err)
	}

	if again, err := db.TakeDueDelayedEvents(ctx, now, true); err != nil || len(again) != 2 {
		t.Fatalf("после рестарта: %+v %v", again, err)
	}

	// Помеченные не видны в списке, их нельзя отменить или продлить.
	if list, err := db.DelayedEvents(ctx, "@alice:test.local"); err != nil || len(list) != 2 || list[0].DelayID != "syd_c" {
		t.Fatalf("список: %+v %v", list, err)
	}

	if err := db.CancelDelayedEvent(ctx, "@alice:test.local", "syd_b"); !errors.Is(err, core.ErrNotFound) {
		t.Fatalf("отмена помеченного: %v", err)
	}

	if err := db.RestartDelayedEvent(ctx, "@alice:test.local", "syd_b", now); !errors.Is(err, core.ErrNotFound) {
		t.Fatalf("продление помеченного: %v", err)
	}

	// Отправлено a - дубль b того же ключа удаляется вместе с ним.
	if err := db.DeleteDelayedEvent(ctx, "syd_a"); err != nil {
		t.Fatal(err)
	}

	if err := db.DeleteTakenDelayedStateEvents(ctx, "!r:test.local", "m.call.member", key); err != nil {
		t.Fatal(err)
	}

	// Продление: send_ts = now + delay; чужой пользователь не видит события.
	if err := db.RestartDelayedEvent(ctx, "@alice:test.local", "syd_c", now); err != nil {
		t.Fatal(err)
	}

	if got, err := db.DelayedEvent(ctx, "@alice:test.local", "syd_c"); err != nil || got.SendTS != now+60_000 || got.DelayedSinceTS() != now {
		t.Fatalf("после продления: %+v %v", got, err)
	}

	if _, err := db.DelayedEvent(ctx, "@bob:test.local", "syd_c"); !errors.Is(err, core.ErrNotFound) {
		t.Fatalf("чужое событие: %v", err)
	}

	if _, err := db.TakeDelayedEvent(ctx, "@alice:test.local", "syd_c"); err != nil {
		t.Fatal(err)
	}

	if _, err := db.TakeDelayedEvent(ctx, "@alice:test.local", "syd_c"); !errors.Is(err, core.ErrNotFound) {
		t.Fatalf("повторная отправка: %v", err)
	}

	// Удаление комнаты убирает ее отложенные события.
	adminExec(t, db, `DELETE FROM rooms WHERE room_id = '!gone:test.local'`)

	var left int
	if err := db.Pool().QueryRow(ctx, `SELECT count(*) FROM delayed_events`).Scan(&left); err != nil || left != 1 {
		t.Fatalf("осталось %d (ожидали syd_c, помеченное к отправке), %v", left, err)
	}
}
