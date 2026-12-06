//go:build integration

package main

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"testing"

	"github.com/aisa-it/syngo/internal/api"
	"github.com/aisa-it/syngo/internal/config"
	"github.com/aisa-it/syngo/internal/store"
	"github.com/aisa-it/syngo/internal/testdb"
)

// TestImportSynapseThreepids - user_threepids Synapse переносятся export.sql и
// syngo-import (повтор не дублирует, сверка threepids), email-пушер Synapse
// переносится как есть, и после переезда вход по email (m.id.thirdparty, адрес в
// любом регистре) попадает в ту же учетку; GET /account/3pid отдает адрес.
func TestImportSynapseThreepids(t *testing.T) {
	dsn := testdb.DSN(t)

	migrateSchema(t, dsn)

	ctx := context.Background()

	db, err := store.Open(ctx, dsn, 8, 0)
	if err != nil {
		t.Fatalf("open db: %v", err)
	}

	t.Cleanup(db.Close)

	loadUsersFixture(t, db.Pool())

	// 3PID удаленного пользователя (нет в users) не выгружается.
	if _, err := db.Pool().Exec(ctx, `INSERT INTO synapse.user_threepids (user_id, medium, address, validated_at, added_at) VALUES
		('@alice:fixture.local', 'email', 'alice@example.org', 1700000000000, 1700000001000),
		('@ghost:fixture.local', 'email', 'ghost@example.org', 1700000000000, 1700000001000);
		INSERT INTO synapse.pushers (id, user_name, profile_tag, kind, app_id, app_display_name, device_display_name,
			pushkey, ts, lang, data, last_stream_ordering, enabled)
		VALUES (900, '@alice:fixture.local', '', 'email', 'm.email', 'Email Notifications', 'alice@example.org',
			'alice@example.org', 1700000002000, 'en', '{"brand":"Element"}', 1, true)`); err != nil {
		t.Fatal(err)
	}

	dump := exportSynapse(t, db.Pool())

	for run := 1; run <= 2; run++ {
		im := newImporter(db, fixtureServer, 1000)
		if err := im.importFile(ctx, dump, 0); err != nil || len(im.errors) > 0 {
			t.Fatalf("импорт %d: %v %+v", run, err, im.errors)
		}

		if im.counts.Threepids != 1 {
			t.Fatalf("импорт %d: threepids = %d", run, im.counts.Threepids)
		}

		report, err := verifyUsers(ctx, db, im.userStats)
		if err != nil || len(report.Mismatches) > 0 || report.Checked["threepids"] != 1 {
			t.Fatalf("сверка %d: %+v %v", run, report, err)
		}
	}

	var (
		validatedAt, addedAt int64
		pusherKind           string
	)

	if err := db.Pool().QueryRow(ctx, `SELECT validated_at, added_at FROM user_threepids
		WHERE user_id = $1 AND medium = 'email' AND address = 'alice@example.org'`, alice).Scan(&validatedAt, &addedAt); err != nil ||
		validatedAt != 1700000000000 || addedAt != 1700000001000 {
		t.Fatalf("3PID alice: %d %d %v", validatedAt, addedAt, err)
	}

	if err := db.Pool().QueryRow(ctx, `SELECT kind FROM pushers WHERE user_id = $1 AND app_id = 'm.email'
		AND pushkey = 'alice@example.org'`, alice).Scan(&pusherKind); err != nil || pusherKind != "email" {
		t.Fatalf("email-пушер alice: %q %v", pusherKind, err)
	}

	cfg := config.Default()
	cfg.Matrix.ServerName = fixtureServer
	cfg.Auth.PasswordPepper = fixturePepper
	cfg.RateLimit = config.RateLimit{}
	cfg.Sync.TokenSecret = "integration-secret"
	cfg.Media.Directory = t.TempDir()

	c := client{t: t, handler: api.New(cfg, db, slog.New(slog.NewTextHandler(io.Discard, nil))).Handler()}

	login := c.ok(http.MethodPost, "/_matrix/client/v3/login", "",
		`{"type":"m.login.password","identifier":{"type":"m.id.thirdparty","medium":"email","address":" Alice@Example.ORG "},"password":"`+
			alicePassword+`"}`)
	if login["user_id"] != alice {
		t.Fatalf("вход по email: %v", login)
	}

	token, _ := login["access_token"].(string)

	threepids := c.ok(http.MethodGet, "/_matrix/client/v3/account/3pid", token, "")

	list, _ := threepids["threepids"].([]any)
	if len(list) != 1 || dig(list[0], "address") != "alice@example.org" || dig(list[0], "medium") != "email" {
		t.Fatalf("/account/3pid = %v", threepids)
	}

	// Чужой или неизвестный адрес и неверный пароль - 403 M_FORBIDDEN, как неверный пароль.
	for _, body := range []string{
		`{"type":"m.login.password","identifier":{"type":"m.id.thirdparty","medium":"email","address":"ghost@example.org"},"password":"x"}`,
		`{"type":"m.login.password","identifier":{"type":"m.id.thirdparty","medium":"email","address":"alice@example.org"},"password":"x"}`,
		`{"type":"m.login.password","medium":"email","address":"nobody@example.org","password":"x"}`,
	} {
		if code, resp := c.do(http.MethodPost, "/_matrix/client/v3/login", "", body); code != http.StatusForbidden || resp["errcode"] != "M_FORBIDDEN" {
			t.Fatalf("вход %s: %d %v", body, code, resp)
		}
	}
}
