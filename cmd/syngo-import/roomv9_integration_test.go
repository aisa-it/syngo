//go:build integration

package main

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/aisa-it/syngo/internal/api"
	"github.com/aisa-it/syngo/internal/config"
	"github.com/aisa-it/syngo/internal/store"
	"github.com/aisa-it/syngo/internal/synapseexport"
	"github.com/aisa-it/syngo/internal/testdb"
)

// synapseV9Fixture - живой Synapse 1.165 с комнатой версии 9
// (tools/synapse-export/fixture/gen.sh, SCENARIO=v9).
const synapseV9Fixture = "testdata/synapse-1.165-v9.sql"

// TestImportSynapseRoomV9 - комната v9 переносится из живого Synapse (с группами
// состояния), сверка проходит, и после переезда комната работает полностью:
// сообщения, состояние по уровням из Synapse, членство (kick, invite, join,
// leave, ban, unban), redaction, power_levels (от клиента - только целые, как в
// Synapse) и замена на v10. Раньше syngo считал комнаты младше v10 комнатами
// v10, а уровни-строки v9 ломали сборку состояния.
func TestImportSynapseRoomV9(t *testing.T) {
	dsn := testdb.DSN(t)

	migrateSchema(t, dsn)

	ctx := context.Background()

	db, err := store.Open(ctx, dsn, 8, 0)
	if err != nil {
		t.Fatalf("open db: %v", err)
	}

	t.Cleanup(db.Close)

	loadDumpFixture(t, db.Pool(), synapseV9Fixture)

	var roomID string
	if err := db.Pool().QueryRow(ctx,
		`SELECT room_id FROM synapse.room_aliases WHERE room_alias = '#v9:fixture.local'`).Scan(&roomID); err != nil {
		t.Fatalf("комната фикстуры: %v", err)
	}

	im := newImporter(db, fixtureServer, 1000)
	if err := im.importFile(ctx, exportSynapse(t, db.Pool()), 0); err != nil {
		t.Fatalf("импорт: %v", err)
	}

	if len(im.errors) > 0 || im.counts.Rooms != 1 || im.counts.RoomVersions["9"] != 1 {
		t.Fatalf("импорт: комнат %d (%v), ошибки %+v", im.counts.Rooms, im.counts.RoomVersions, im.errors)
	}

	verifyV9AgainstSynapse(t, dsn, db)

	var version string
	var groups int
	if err := db.Pool().QueryRow(ctx, `SELECT r.room_version,
		(SELECT count(*) FROM event_state_groups g WHERE g.room_id = r.room_id)
		FROM rooms r WHERE r.room_id = $1`, roomID).Scan(&version, &groups); err != nil || version != "9" || groups == 0 {
		t.Fatalf("комната после импорта: версия %q, событий с группами %d, %v", version, groups, err)
	}

	cfg := config.Default()
	cfg.Matrix.ServerName = fixtureServer
	cfg.RateLimit = config.RateLimit{}
	cfg.Sync.TokenSecret = "integration-secret"
	cfg.Media.Directory = t.TempDir()

	c := client{t: t, handler: api.New(cfg, db, slog.New(slog.NewTextHandler(io.Discard, nil))).Handler()}

	aliceTok := sourceToken(t, db.Pool(), "ALICEDEV")
	bobTok := sourceToken(t, db.Pool(), "BOBDEV")
	carolTok := sourceToken(t, db.Pool(), "CAROLDEV")
	daveTok := sourceToken(t, db.Pool(), "DAVEDEV")

	// /sync и /messages отдают историю v9, удаленное сообщение - без текста.
	sync := c.ok(http.MethodGet, "/_matrix/client/v3/sync?timeout=0", aliceTok, "")
	timeline, _ := json.Marshal(dig(sync, "rooms", "join", roomID, "timeline"))

	if !strings.Contains(string(timeline), "dave здесь") {
		t.Fatalf("/sync: история v9: %s", timeline)
	}

	room := "/_matrix/client/v3/rooms/" + url.PathEscape(roomID)
	messages, _ := json.Marshal(c.ok(http.MethodGet, room+"/messages?dir=b&limit=100", bobTok, ""))

	for _, want := range []string{"привет из v9", "после модерации", `"room_version":"9"`} {
		if !strings.Contains(string(messages), want) {
			t.Fatalf("/messages: нет %s: %s", want, messages)
		}
	}

	if strings.Contains(string(messages), "лишнее сообщение carol") {
		t.Fatalf("/messages: текст удаленного сообщения виден: %s", messages)
	}

	// Уровни из Synapse: carol (50) меняет тему, но не имя (порог 75); alice меняет.
	c.ok(http.MethodPut, room+"/state/m.room.topic", carolTok, `{"topic":"тема после переезда"}`)

	if code, body := c.do(http.MethodPut, room+"/state/m.room.name", carolTok, `{"name":"от carol"}`); code != http.StatusForbidden {
		t.Fatalf("name от carol (50 < 75): %d %v", code, body)
	}

	c.ok(http.MethodPut, room+"/state/m.room.name", aliceTok, `{"name":"Комната v9 на SYNGO"}`)
	c.ok(http.MethodPut, room+"/send/m.room.message/n1", bobTok, `{"msgtype":"m.text","body":"bob на SYNGO"}`)

	// redaction: alice удаляет новое сообщение carol.
	sent := c.ok(http.MethodPut, room+"/send/m.room.message/n2", carolTok, `{"msgtype":"m.text","body":"удалю"}`)
	eventID, _ := sent["event_id"].(string)
	c.ok(http.MethodPut, room+"/redact/"+url.PathEscape(eventID)+"/r1", aliceTok, `{"reason":"после переезда"}`)

	if event := c.ok(http.MethodGet, room+"/event/"+url.PathEscape(eventID), aliceTok, ""); len(dig(event, "content").(map[string]any)) != 0 {
		t.Fatalf("redaction после переезда: %v", event)
	}

	// Членство: kick, повторное приглашение выгнанного в Synapse dave, выход, ban, unban.
	c.ok(http.MethodPost, room+"/kick", aliceTok, `{"user_id":"@bob:fixture.local"}`)

	if code, body := c.do(http.MethodPut, room+"/send/m.room.message/n3", bobTok, `{"msgtype":"m.text","body":"x"}`); code != http.StatusForbidden {
		t.Fatalf("сообщение выгнанного bob: %d %v", code, body)
	}

	c.ok(http.MethodPost, room+"/invite", aliceTok, `{"user_id":"@dave:fixture.local"}`)
	c.ok(http.MethodPost, "/_matrix/client/v3/join/"+url.PathEscape(roomID), daveTok, "{}")
	c.ok(http.MethodPost, room+"/leave", daveTok, "{}")
	c.ok(http.MethodPost, room+"/ban", aliceTok, `{"user_id":"@dave:fixture.local","reason":"тест"}`)

	if code, body := c.do(http.MethodPost, "/_matrix/client/v3/join/"+url.PathEscape(roomID), daveTok, "{}"); code != http.StatusForbidden {
		t.Fatalf("вход забаненного dave: %d %v", code, body)
	}

	c.ok(http.MethodPost, room+"/unban", aliceTok, `{"user_id":"@dave:fixture.local"}`)

	// power_levels: целые принимаются, строки от клиента - M_BAD_JSON (как в Synapse).
	levels := c.ok(http.MethodGet, room+"/state/m.room.power_levels", aliceTok, "")
	users, _ := levels["users"].(map[string]any)
	users["@carol:fixture.local"] = 75
	updated, _ := json.Marshal(levels)
	c.ok(http.MethodPut, room+"/state/m.room.power_levels", aliceTok, string(updated))
	c.ok(http.MethodPut, room+"/state/m.room.name", carolTok, `{"name":"теперь carol может"}`)

	users["@carol:fixture.local"] = "75"
	stringy, _ := json.Marshal(levels)

	if code, body := c.do(http.MethodPut, room+"/state/m.room.power_levels", aliceTok, string(stringy)); code != http.StatusBadRequest ||
		body["errcode"] != "M_BAD_JSON" {
		t.Fatalf("power_levels со строкой от клиента: %d %v", code, body)
	}

	// Замена комнаты v9 на v10.
	upgraded := c.ok(http.MethodPost, room+"/upgrade", aliceTok, `{"new_version":"10"}`)

	replacement, _ := upgraded["replacement_room"].(string)
	if replacement == "" {
		t.Fatalf("upgrade v9 -> v10: %v", upgraded)
	}

	if tombstone := c.ok(http.MethodGet, room+"/state/m.room.tombstone", aliceTok, ""); tombstone["replacement_room"] != replacement {
		t.Fatalf("tombstone: %v", tombstone)
	}

	newCreate := c.ok(http.MethodGet, "/_matrix/client/v3/rooms/"+url.PathEscape(replacement)+"/state/m.room.create", aliceTok, "")
	if newCreate["room_version"] != "10" || dig(newCreate, "predecessor", "room_id") != roomID {
		t.Fatalf("create замены: %v", newCreate)
	}
}

// verifyV9AgainstSynapse - syngo-verify-migration против схемы synapse фикстуры v9:
// события, состояние, алиасы, redaction и группы состояния сходятся.
func verifyV9AgainstSynapse(t *testing.T, dsn string, db *store.DB) {
	t.Helper()

	sep := "?"
	if strings.Contains(dsn, "?") {
		sep = "&"
	}

	src, err := pgxpool.New(context.Background(), dsn+sep+"search_path=synapse")
	if err != nil {
		t.Fatalf("пул Synapse: %v", err)
	}

	defer src.Close()

	report, err := synapseexport.Verify(context.Background(), src, db.Pool(),
		synapseexport.VerifyOptions{ServerName: fixtureServer, SkipMedia: true})
	if err != nil {
		t.Fatalf("сверка: %v", err)
	}

	if !report.OK() || report.RoomsChecked != 1 || report.Aliases == 0 || report.Redacted == 0 ||
		!report.StateGroupsChecked || report.StateGroups == 0 || report.StateGroups != report.TargetStateGroups {
		t.Fatalf("сверка с Synapse:\n%s", report.Text())
	}
}
