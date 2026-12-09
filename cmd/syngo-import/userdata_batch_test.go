package main

import (
	"context"
	"encoding/json"
	"reflect"
	"strings"
	"testing"
)

// TestUserDataStagesBatch - запись данных пользователя встает в пачку, а не
// пишется сразу; счетчик растет только после записи пачки.
func TestUserDataStagesBatch(t *testing.T) {
	t.Parallel()

	im := &importer{batchSize: 100}
	ctx := context.Background()

	records := []dumpRecord{
		{Kind: "device", UserID: "@a:t", DeviceID: "D", line: 1},
		{Kind: "one_time_key", UserID: "@a:t", DeviceID: "D", Algorithm: "signed_curve25519", KeyID: "K", line: 2},
		{Kind: "fallback_key", UserID: "@a:t", DeviceID: "D", Algorithm: "signed_curve25519", KeyID: "F", line: 3},
		{Kind: "filter", UserID: "@a:t", FilterID: "0", line: 4},
	}

	for i := range records {
		handled, err := im.importUserData(ctx, &records[i])
		if !handled || err != nil {
			t.Fatalf("%s: handled=%v err=%v", records[i].Kind, handled, err)
		}
	}

	if len(im.pending) != 4 || im.counts.Devices != 0 {
		t.Fatalf("pending=%d devices=%d: запись должна ждать пачку", len(im.pending), im.counts.Devices)
	}

	for i, op := range im.pending {
		if op.line != records[i].line || op.kind != records[i].Kind || op.counter == nil || op.query == "" {
			t.Fatalf("op %d: %+v", i, op)
		}
	}

	// Ключи проверяют устройство и возвращают признак записи.
	if !im.pending[1].checked || !im.pending[2].checked || im.pending[0].checked || im.pending[3].checked {
		t.Fatalf("checked: %v %v %v %v", im.pending[0].checked, im.pending[1].checked, im.pending[2].checked, im.pending[3].checked)
	}

	if !strings.Contains(im.pending[1].query, "FROM devices") || !strings.Contains(im.pending[1].query, "SELECT ok FROM device") {
		t.Fatalf("one_time_key без проверки устройства:\n%s", im.pending[1].query)
	}

	// Пачка записана: ключ удаленного устройства - пропуск, остальное - в счетчики.
	im.pending[2].skipped = true
	im.applyUserOps(im.pending)

	if im.counts.Devices != 1 || im.counts.OneTimeKeys != 1 || im.counts.FallbackKeys != 0 || im.counts.Filters != 1 ||
		im.counts.Skipped != 1 || im.counts.OrphanDeviceKeys != 1 {
		t.Fatalf("счетчики: %+v", im.counts)
	}

	// Пустая пачка ничего не пишет (БД не нужна).
	im.pending = nil
	im.flushUserData(ctx)

	im.printUserData()
}

// TestToDeviceStaging - to-device с исходным stream_id - один запрос по ID;
// старый формат без stream_id нумерует одинаковые доставки при постановке в
// пачку, и номер хранится в аргументах (повтор пачки по одной его не сдвигает).
// Блокировка берется на получателя.
func TestToDeviceStaging(t *testing.T) {
	t.Parallel()

	im := &importer{}
	message := json.RawMessage(`{"type":"m.room_key_request","sender":"@b:t","content":{"n":1}}`)
	other := json.RawMessage(`{"type":"m.room_key_request","sender":"@b:t","content":{"n":2}}`)
	streamID := int64(42)

	stage := func(record dumpRecord) userOp {
		t.Helper()

		im.staged = userOp{}
		if err := im.importToDevice(&record); err != nil {
			t.Fatal(err)
		}

		return im.staged
	}

	op := stage(dumpRecord{UserID: "@a:t", DeviceID: "D", Message: message, SourceStreamID: &streamID})
	if op.query != toDeviceByStreamID || op.args[5] != streamID || op.inboxUser != "@a:t" || op.inboxDevice != "D" {
		t.Fatalf("по stream_id: %+v", op)
	}

	offsets := make([]any, 0, 4)
	for _, msg := range []json.RawMessage{message, message, other, message} {
		op := stage(dumpRecord{UserID: "@a:t", DeviceID: "D", Message: msg})
		if op.query != toDeviceLegacy {
			t.Fatalf("старый формат: %s", op.query)
		}

		offsets = append(offsets, op.args[5])
	}

	if want := []any{int64(0), int64(1), int64(0), int64(2)}; !reflect.DeepEqual(offsets, want) {
		t.Fatalf("номера одинаковых доставок %v, ожидали %v", offsets, want)
	}
}

// TestInboxLocks - блокировки получателей без повторов и по возрастанию.
func TestInboxLocks(t *testing.T) {
	t.Parallel()

	ops := []userOp{
		{inboxUser: "@b:t", inboxDevice: "X"},
		{},
		{inboxUser: "@a:t", inboxDevice: "Z"},
		{inboxUser: "@b:t", inboxDevice: "X"},
		{inboxUser: "@a:t", inboxDevice: "Y"},
		{inboxUser: "@b:t", inboxDevice: "W"},
	}

	got := inboxLocks(ops)
	want := [][2]string{{"@a:t", "Y"}, {"@a:t", "Z"}, {"@b:t", "W"}, {"@b:t", "X"}}

	if !reflect.DeepEqual(got, want) {
		t.Fatalf("блокировки %v, ожидали %v", got, want)
	}

	if inboxLocks([]userOp{{}}) != nil {
		t.Fatal("без to-device блокировок нет")
	}
}

// TestUserDataCounterKinds - счетчик есть у каждого вида данных пользователей и
// только у них.
func TestUserDataCounterKinds(t *testing.T) {
	t.Parallel()

	var c counters

	seen := map[*int]string{}

	for _, kind := range []string{
		"device", "access_token", "device_keys", "one_time_key", "fallback_key", "cross_signing_key",
		"cross_signing_signature", "room_keys_version", "room_key", "account_data", "push_rule",
		"pusher", "filter", "to_device", "user_external_id", "user_threepid", "receipt",
	} {
		counter := c.userDataCounter(kind)
		if counter == nil {
			t.Fatalf("%s: нет счетчика", kind)
		}

		if prev, dup := seen[counter]; dup {
			t.Fatalf("%s и %s - один счетчик", kind, prev)
		}

		seen[counter] = kind
	}

	for _, kind := range []string{"user", "room", "event", "membership", "media", "user_stats", "unknown"} {
		if c.userDataCounter(kind) != nil {
			t.Fatalf("%s: счетчик данных пользователей у чужого вида", kind)
		}
	}
}
