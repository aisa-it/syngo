//go:build integration

package main

import (
	"context"
	"testing"

	"github.com/aisa-it/syngo/internal/store"
	"github.com/aisa-it/syngo/internal/testdb"
)

// TestImportUserDataBatch - данные пользователей пишутся пачками:
//   - one-time и fallback keys удаленного устройства (в Synapse остаются без
//     строки в devices) пропускаются как skipped, а не падают на внешнем ключе
//     с кодом возврата 1;
//   - ошибочная запись откатывает только свою пачку: пачка записывается заново по
//     одной, ошибка попадает в отчет со своей строкой, соседние записи сохраняются;
//   - повтор того же дампа ничего не дублирует.
func TestImportUserDataBatch(t *testing.T) {
	dsn := testdb.DSN(t)
	migrateSchema(t, dsn)

	ctx := context.Background()

	db, err := store.Open(ctx, dsn, 8, 0)
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(db.Close)

	path := writeDump(t,
		`{"kind":"user","user_id":"@alice:test.local","localpart":"alice"}`,
		`{"kind":"device","user_id":"@alice:test.local","device_id":"PHONE","display_name":"Phone"}`,
		`{"kind":"one_time_key","user_id":"@alice:test.local","device_id":"PHONE","algorithm":"signed_curve25519","key_id":"A","key_json":{"key":"a"}}`,
		`{"kind":"one_time_key","user_id":"@alice:test.local","device_id":"GONE","algorithm":"signed_curve25519","key_id":"B","key_json":{"key":"b"}}`,
		`{"kind":"fallback_key","user_id":"@alice:test.local","device_id":"GONE","algorithm":"signed_curve25519","key_id":"C","key_json":{"key":"c"},"used":false}`,
		// Токен удаленного устройства - ошибка внешнего ключа (строка 6).
		`{"kind":"access_token","user_id":"@alice:test.local","device_id":"GONE","token":"syt_gone"}`,
		`{"kind":"access_token","user_id":"@alice:test.local","device_id":"PHONE","token":"syt_phone"}`,
		`{"kind":"filter","user_id":"@alice:test.local","filter_id":"0","filter":{"room":{}}}`,
		`{"kind":"to_device","user_id":"@alice:test.local","device_id":"PHONE","stream_id":7,"message":{"type":"m.room_key_request","sender":"@bob:test.local","content":{"n":1}}}`,
	)

	for run := 1; run <= 2; run++ {
		im := newImporter(db, "test.local", 3)
		if err := im.importFile(ctx, path, 0); err != nil {
			t.Fatal(err)
		}

		if len(im.errors) != 1 || im.errors[0].Line != 6 || im.errors[0].Kind != "access_token" {
			t.Fatalf("прогон %d: ошибки %+v, ожидали одну - access_token на строке 6", run, im.errors)
		}

		if im.counts.OrphanDeviceKeys != 2 || im.counts.OneTimeKeys != 1 || im.counts.FallbackKeys != 0 {
			t.Fatalf("прогон %d: orphan=%d otk=%d fallback=%d", run,
				im.counts.OrphanDeviceKeys, im.counts.OneTimeKeys, im.counts.FallbackKeys)
		}

		if im.counts.AccessTokens != 1 || im.counts.Filters != 1 || im.counts.ToDevice != 1 || im.counts.Devices != 1 {
			t.Fatalf("прогон %d: счетчики %+v", run, im.counts)
		}

		var otk, fallback, tokens, filters, inbox int
		if err := db.Pool().QueryRow(ctx, `SELECT
			(SELECT count(*) FROM one_time_keys), (SELECT count(*) FROM e2e_fallback_keys),
			(SELECT count(*) FROM access_tokens), (SELECT count(*) FROM user_filters),
			(SELECT count(*) FROM device_inbox)`).Scan(&otk, &fallback, &tokens, &filters, &inbox); err != nil {
			t.Fatal(err)
		}

		if otk != 1 || fallback != 0 || tokens != 1 || filters != 1 || inbox != 1 {
			t.Fatalf("прогон %d: otk=%d fallback=%d tokens=%d filters=%d inbox=%d", run, otk, fallback, tokens, filters, inbox)
		}
	}
}
