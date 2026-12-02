//go:build integration

package store_test

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"slices"
	"sort"
	"testing"

	"github.com/golang-migrate/migrate/v4"
	"github.com/jackc/pgx/v5"

	"github.com/aisa-it/syngo/internal/core"
	"github.com/aisa-it/syngo/internal/store"
	"github.com/aisa-it/syngo/internal/testdb"
)

// queryCounter - трейсер, который считает запросы одного вызова через контекст
// (counterKey) и записывает их текст с аргументами (recordKey) - для проверки
// планов. Подключен к пулу openDB: раньше пул открывался без
// трейсера, и счетчик TestSyncLoaderQueryCountIsConstant всегда был 0.
type queryCounter struct{}

type counterKey struct{}

type recordKey struct{}

// recordedQuery - запрос, выполненный под recordKey.
type recordedQuery struct {
	SQL  string
	Args []any
}

func (queryCounter) TraceQueryStart(ctx context.Context, _ *pgx.Conn, data pgx.TraceQueryStartData) context.Context {
	if counter, ok := ctx.Value(counterKey{}).(*int); ok {
		*counter++
	}

	if recorded, ok := ctx.Value(recordKey{}).(*[]recordedQuery); ok {
		*recorded = append(*recorded, recordedQuery{SQL: data.SQL, Args: data.Args})
	}

	return ctx
}

func (queryCounter) TraceQueryEnd(context.Context, *pgx.Conn, pgx.TraceQueryEndData) {}

// openCountingDB открывает пул с трейсером queryCounter: запросы, выполненные с
// контекстом, где лежит counterKey, увеличивают счетчик вызова.
func openCountingDB(t *testing.T) *store.DB {
	t.Helper()

	db, err := store.OpenWithOptions(context.Background(), store.Options{
		DSN: testdb.DSN(t), MaxConns: 4, Tracer: queryCounter{},
	})
	if err != nil {
		t.Fatalf("open db: %v", err)
	}

	t.Cleanup(db.Close)

	return db
}

// freshSyncStore поднимает схему с нуля и возвращает хранилище данных /sync.
func freshSyncStore(t *testing.T) *store.SyncStore {
	t.Helper()

	migrator := newMigrator(t)

	if err := migrator.Down(); err != nil && !errors.Is(err, migrate.ErrNoChange) {
		t.Fatalf("clean before up: %v", err)
	}

	if err := migrator.Up(); err != nil {
		t.Fatalf("up: %v", err)
	}

	t.Cleanup(func() {
		_ = migrator.Down()
		_, _ = migrator.Close()
	})

	return store.NewSyncStore(openCountingDB(t))
}

// seedRooms создаёт user комнат по eventsPerRoom событий и членство пользователя.
func seedRooms(t *testing.T, syncStore *store.SyncStore, rooms, eventsPerRoom int) string {
	t.Helper()

	ctx := context.Background()
	db := openDB(t)

	const userID = benchUserID

	if _, err := db.Pool().Exec(ctx,
		`INSERT INTO users (user_id, localpart, password_hash) VALUES ($1, 'bench', 'x')
		 ON CONFLICT (user_id) DO NOTHING`, userID); err != nil {
		t.Fatalf("insert user: %v", err)
	}

	if _, err := db.Pool().Exec(ctx,
		`INSERT INTO rooms (room_id, room_version, creator, is_public)
		 SELECT '!bench' || i || ':test.local', '10', $1, false FROM generate_series(1, $2) i
		 ON CONFLICT (room_id) DO NOTHING`, userID, rooms); err != nil {
		t.Fatalf("insert rooms: %v", err)
	}

	if _, err := db.Pool().Exec(ctx,
		`INSERT INTO events (event_id, room_id, type, sender, content, depth, origin_server_ts, origin)
		 SELECT '$e' || r || '_' || k || ':test.local', '!bench' || r || ':test.local',
		        'm.room.message', $1, '{"body":"x"}'::jsonb, k, 1700000000000 + k, 'test.local'
		 FROM generate_series(1, $2) r, generate_series(1, $3) k
		 ON CONFLICT (event_id) DO NOTHING`, userID, rooms, eventsPerRoom); err != nil {
		t.Fatalf("insert events: %v", err)
	}

	if _, err := db.Pool().Exec(ctx,
		`INSERT INTO room_memberships (event_id, room_id, user_id, sender, membership)
		 SELECT (SELECT e.event_id FROM events e WHERE e.room_id = '!bench' || r || ':test.local'
		         ORDER BY e.stream_ordering DESC LIMIT 1),
		        '!bench' || r || ':test.local', $1, $1, 'join'
		 FROM generate_series(1, $2) r
		 ON CONFLICT (room_id, user_id) DO UPDATE SET membership = 'join'`, userID, rooms); err != nil {
		t.Fatalf("insert memberships: %v", err)
	}

	return userID
}

// TestSyncLoaderQueryCountIsConstant — число SQL-запросов на сборку
// данных /sync не растет с числом комнат. Замер и initial, и incremental.
func TestSyncLoaderQueryCountIsConstant(t *testing.T) {
	syncStore := freshSyncStore(t)
	loader := core.NewSyncDataLoader(syncStore)
	ctx := context.Background()

	measure := func(rooms int) int {
		userID := seedRooms(t, syncStore, rooms, 3)

		var queries int

		callCtx := context.WithValue(ctx, counterKey{}, &queries)

		data, err := loader.Load(callCtx, userID, 0, 5)
		if err != nil {
			t.Fatalf("Load(%d комнат) error: %v", rooms, err)
		}

		if len(data.Memberships) != rooms {
			t.Fatalf("членств %d, ожидали %d", len(data.Memberships), rooms)
		}

		if len(data.Timeline) != rooms {
			t.Fatalf("комнат с событиями %d, ожидали %d", len(data.Timeline), rooms)
		}

		return queries
	}

	small := measure(10)
	large := measure(100)

	// Пустой счетчик значит, что трейсер не подключен: тогда сравнение 0 == 0
	// ничего не доказывает.
	if small == 0 || large == 0 {
		t.Fatalf("трейсер не посчитал запросы: 10 комнат → %d, 100 комнат → %d", small, large)
	}

	if small != large {
		t.Fatalf("запросов на sync зависит от числа комнат: 10 комнат → %d, 100 комнат → %d", small, large)
	}

	if small > syncLoadQueryBudget {
		t.Fatalf("запросов на sync %d, SLO - не больше %d", small, syncLoadQueryBudget)
	}

	// Incremental: новые события в каждой комнате и рост числа комнат не
	// добавляют запросов.
	position, err := syncStore.StreamPosition(ctx)
	if err != nil {
		t.Fatalf("StreamPosition() error: %v", err)
	}

	incremental := func(rooms int) int {
		seedRooms(t, syncStore, rooms, 4) // по новому событию в каждой из rooms комнат

		var queries int

		data, err := loader.Load(context.WithValue(ctx, counterKey{}, &queries), benchUserID, position, 5)
		if err != nil {
			t.Fatalf("Load(delta, %d комнат) error: %v", rooms, err)
		}

		if len(data.Timeline) == 0 {
			t.Fatalf("дельта по %d комнатам пуста", rooms)
		}

		return queries
	}

	deltaSmall := incremental(10)
	deltaLarge := incremental(100)

	if deltaSmall == 0 || deltaSmall != deltaLarge || deltaSmall > syncLoadQueryBudget {
		t.Fatalf("incremental: запросов 10 комнат → %d, 100 комнат → %d (бюджет %d, не должно зависеть от комнат)",
			deltaSmall, deltaLarge, syncLoadQueryBudget)
	}
}

// syncLoadQueryBudget - SLO ADR-0005 §2: SQL-запросов на сборку данных /sync.
const syncLoadQueryBudget = 8

// benchUserID - пользователь, которого создает seedRooms.
const benchUserID = "@bench:test.local"

// TestSyncLoaderDelta — incremental-сборка отдаёт только новые события и состояние
// затронутых комнат.
func TestSyncLoaderDelta(t *testing.T) {
	syncStore := freshSyncStore(t)
	loader := core.NewSyncDataLoader(syncStore)
	ctx := context.Background()

	userID := seedRooms(t, syncStore, 5, 3)

	position, err := syncStore.StreamPosition(ctx)
	if err != nil {
		t.Fatalf("StreamPosition() error: %v", err)
	}

	// Ничего нового: timeline пуст, состояние не запрашивается.
	empty, err := loader.Load(ctx, userID, position, 5)
	if err != nil {
		t.Fatalf("Load(empty) error: %v", err)
	}

	if len(empty.Timeline) != 0 || len(empty.State) != 0 {
		t.Fatalf("пустая дельта не пуста: timeline=%d state=%d", len(empty.Timeline), len(empty.State))
	}

	db := openDB(t)

	for i := 1; i <= 5; i++ {
		if _, err := db.Pool().Exec(ctx,
			`INSERT INTO events (event_id, room_id, type, sender, content, depth, origin_server_ts, origin)
			 VALUES ($1, $2, 'm.room.message', $3, '{"body":"new"}'::jsonb, 100, 1700000001000, 'test.local')`,
			fmt.Sprintf("$delta%d:test.local", i), fmt.Sprintf("!bench%d:test.local", i), userID); err != nil {
			t.Fatalf("insert delta: %v", err)
		}
	}

	delta, err := loader.Load(ctx, userID, position, 5)
	if err != nil {
		t.Fatalf("Load(delta) error: %v", err)
	}

	if len(delta.Timeline) != 5 {
		t.Fatalf("комнат с новыми событиями %d, ожидали 5", len(delta.Timeline))
	}

	for roomID, events := range delta.Timeline {
		if len(events) != 1 {
			t.Fatalf("в комнате %s событий %d, ожидали 1", roomID, len(events))
		}

		if events[0].Content == nil {
			t.Fatalf("событие без content: %+v", events[0])
		}
	}

	// Состояние запрошено для затронутых комнат (в комнатах есть membership-события нет,
	// поэтому state пуст — проверяем только что карта создана без ошибок).
	if delta.State == nil {
		t.Fatal("State должен быть не nil")
	}
}

// TestStateAtStreamPicksLastBeforePosition — состояние на позицию берёт последнее
// state-событие каждого ключа не позже pos (state на начало обрезанного
// timeline в initial sync).
func TestStateAtStreamPicksLastBeforePosition(t *testing.T) {
	syncStore := freshSyncStore(t)
	ctx := context.Background()
	db := openDB(t)

	const roomID = "!stateat:test.local"

	if _, err := db.Pool().Exec(ctx,
		`INSERT INTO rooms (room_id, room_version, creator) VALUES ($1,'10','@a:test.local')`, roomID); err != nil {
		t.Fatalf("room: %v", err)
	}

	seed := []struct {
		id, typ, key, content string
		pos                   int64
	}{
		{"$name-old:test.local", "m.room.name", "", `{"name":"old"}`, 5},
		{"$name-new:test.local", "m.room.name", "", `{"name":"new"}`, 9},
		{"$topic:test.local", "m.room.topic", "", `{"topic":"t"}`, 6},
	}

	for _, ev := range seed {
		if _, err := db.Pool().Exec(ctx, `
			INSERT INTO events (event_id, room_id, type, sender, state_key, content, prev_events,
			                    auth_events, depth, origin_server_ts, origin, stream_ordering)
			VALUES ($1,$2,$3,'@a:test.local',$4,$5,'{}','{}',1,$6,'test',$6)`,
			ev.id, roomID, ev.typ, ev.key, ev.content, ev.pos); err != nil {
			t.Fatalf("seed %s: %v", ev.id, err)
		}
	}

	states, err := syncStore.StateAtRoomsStream(ctx, map[string]int64{roomID: 7})
	if err != nil {
		t.Fatalf("StateAtRoomsStream: %v", err)
	}

	got := map[string]string{}
	for _, ev := range states[roomID] {
		got[ev.Type] = ev.EventID
	}

	if got["m.room.name"] != "$name-old:test.local" {
		t.Fatalf("name на позиции 7 = %s, ожидали старое", got["m.room.name"])
	}

	if got["m.room.topic"] != "$topic:test.local" {
		t.Fatalf("topic отсутствует: %v", got)
	}
}

// TestStateAtStreamSkipsRejected — в состояние на позицию не попадают
// отвергнутые и soft-failed события федерации (они хранятся как outlier с
// пометкой), а outlier из send_join (состояние до входа) - попадает. Раньше
// отвергнутое m.room.name становилось состоянием в начальном /sync с обрезанным
// timeline и в состоянии на момент выхода.
func TestStateAtStreamSkipsRejected(t *testing.T) {
	syncStore := freshSyncStore(t)
	ctx := context.Background()
	db := openDB(t)
	rooms := store.NewRoomStore(db)

	const roomID = "!rejected:test.local"

	if _, err := db.Pool().Exec(ctx,
		`INSERT INTO rooms (room_id, room_version, creator) VALUES ($1,'10','@a:test.local')`, roomID); err != nil {
		t.Fatalf("room: %v", err)
	}

	seed := []struct {
		id, typ, content, rejected string
		pos                        int64
		outlier, softFailed        bool
	}{
		{"$name-joinstate:test.local", "m.room.name", `{"name":"send_join"}`, "", 3, true, false},
		{"$name-rejected:test.local", "m.room.name", `{"name":"rejected"}`, "auth", 5, true, false},
		{"$topic-ok:test.local", "m.room.topic", `{"topic":"ok"}`, "", 4, false, false},
		{"$topic-softfail:test.local", "m.room.topic", `{"topic":"softfail"}`, "", 6, true, true},
	}

	for _, ev := range seed {
		var rejected any
		if ev.rejected != "" {
			rejected = ev.rejected
		}

		if _, err := db.Pool().Exec(ctx, `
			INSERT INTO events (event_id, room_id, type, sender, state_key, content, prev_events,
			                    auth_events, depth, origin_server_ts, origin, stream_ordering,
			                    outlier, soft_failed, rejected_reason)
			VALUES ($1,$2,$3,'@a:remote.test','',$4,'{}','{}',1,$5,'remote.test',$5,$6,$7,$8)`,
			ev.id, roomID, ev.typ, ev.content, ev.pos, ev.outlier, ev.softFailed, rejected); err != nil {
			t.Fatalf("seed %s: %v", ev.id, err)
		}
	}

	want := map[string]string{"m.room.name": "$name-joinstate:test.local", "m.room.topic": "$topic-ok:test.local"}

	states, err := syncStore.StateAtRoomsStream(ctx, map[string]int64{roomID: 10})
	if err != nil {
		t.Fatalf("StateAtRoomsStream: %v", err)
	}

	single, err := rooms.StateAtStream(ctx, roomID, 10)
	if err != nil {
		t.Fatalf("StateAtStream: %v", err)
	}

	for name, events := range map[string][]core.Event{"StateAtRoomsStream": states[roomID], "StateAtStream": single} {
		got := map[string]string{}
		for _, ev := range events {
			got[ev.Type] = ev.EventID
		}

		for typ, id := range want {
			if got[typ] != id {
				t.Errorf("%s: %s = %s, ожидали %s (отвергнутые и soft-failed - не состояние)", name, typ, got[typ], id)
			}
		}
	}
}

// TestStateAtStreamUsesStateGroups — состояние на позиции берется из группы
// состояния после последнего события timeline не позже позиции, а не как
// последнее state-событие по ключу:
//   - комната с группами: power_levels выбран разрешением (группа), хотя и
//     stream_ordering, и depth указывают на другой (проигравший форк, auth
//     chain из send_join, записанный позже состояния);
//   - группа - дельта к снимку: ключи собираются по цепочке prev_group;
//   - lazy_load_members: членство только перечисленных;
//   - комната без групп (импорт из Synapse): по ключу, depth важнее
//     stream_ordering - outlier auth chain с поздним stream_ordering не побеждает.
func TestStateAtStreamUsesStateGroups(t *testing.T) {
	syncStore := freshSyncStore(t)
	ctx := context.Background()
	db := openDB(t)
	rooms := store.NewRoomStore(db)

	exec := func(sql string, args ...any) {
		t.Helper()

		if _, err := db.Pool().Exec(ctx, sql, args...); err != nil {
			t.Fatalf("%s: %v", sql, err)
		}
	}

	const grouped, plain = "!grouped:remote.test", "!plain:remote.test"

	exec(`INSERT INTO rooms (room_id, room_version, creator) VALUES ($1,'10','@bob:remote.test'), ($2,'10','@bob:remote.test')`,
		grouped, plain)

	type ev struct {
		id, room, typ, key string
		stream, depth      int64
		outlier            bool
	}

	for _, e := range []ev{
		// Комната с группами: состояние из send_join (outlier) и вход (timeline).
		{"$g-create", grouped, "m.room.create", "", 1, 1, true},
		{"$g-pl-chosen", grouped, "m.room.power_levels", "", 2, 4, true},
		{"$g-pl-lost", grouped, "m.room.power_levels", "", 3, 5, true}, // auth chain: позже и глубже
		{"$g-bob", grouped, "m.room.member", "@bob:remote.test", 4, 2, true},
		{"$g-alice", grouped, "m.room.member", "@alice:test.local", 5, 6, false},
		{"$g-topic", grouped, "m.room.topic", "", 6, 7, false},
		{"$g-msg", grouped, "m.room.message", "-", 7, 8, false},
		// Комната без групп.
		{"$p-create", plain, "m.room.create", "", 1, 1, true},
		{"$p-pl-new", plain, "m.room.power_levels", "", 2, 3, true},
		{"$p-pl-old", plain, "m.room.power_levels", "", 3, 2, true}, // auth chain: позже, но мельче
		{"$p-alice", plain, "m.room.member", "@alice:test.local", 4, 4, false},
	} {
		var stateKey any = e.key
		if e.key == "-" {
			stateKey = nil
		}

		exec(`
			INSERT INTO events (event_id, room_id, type, sender, state_key, content, depth, origin_server_ts, origin,
			                    stream_ordering, outlier)
			VALUES ($1, $2, $3, '@bob:remote.test', $4, '{}', $5, $6, 'remote.test', $6, $7)`,
			e.id, e.room, e.typ, stateKey, e.depth, e.stream, e.outlier)
	}

	// Группа после входа alice - снимок разрешенного состояния; после topic -
	// дельта к нему; сообщение - та же группа.
	var snapshot, delta int64
	if err := db.Pool().QueryRow(ctx,
		`INSERT INTO state_groups (room_id, chain_len) VALUES ($1, 0) RETURNING id`, grouped).Scan(&snapshot); err != nil {
		t.Fatal(err)
	}

	if err := db.Pool().QueryRow(ctx,
		`INSERT INTO state_groups (room_id, prev_group, chain_len) VALUES ($1, $2, 1) RETURNING id`, grouped, snapshot).Scan(&delta); err != nil {
		t.Fatal(err)
	}

	exec(`INSERT INTO state_group_entries (state_group, type, state_key, event_id) VALUES
		($1, 'm.room.create', '', '$g-create'), ($1, 'm.room.power_levels', '', '$g-pl-chosen'),
		($1, 'm.room.member', '@bob:remote.test', '$g-bob'), ($1, 'm.room.member', '@alice:test.local', '$g-alice'),
		($2, 'm.room.topic', '', '$g-topic')`, snapshot, delta)
	exec(`INSERT INTO event_state_groups (event_id, room_id, state_group) VALUES
		('$g-alice', $1, $2), ('$g-topic', $1, $3), ('$g-msg', $1, $3)`, grouped, snapshot, delta)

	byKey := func(events []core.Event) map[string]string {
		out := map[string]string{}
		for _, e := range events {
			out[e.Type+"|"+*e.StateKey] = e.EventID
		}

		return out
	}

	states, err := syncStore.StateAtRoomsStream(ctx, map[string]int64{grouped: 7, plain: 10})
	if err != nil {
		t.Fatalf("StateAtRoomsStream: %v", err)
	}

	want := map[string]string{
		"m.room.create|": "$g-create", "m.room.power_levels|": "$g-pl-chosen", "m.room.topic|": "$g-topic",
		"m.room.member|@bob:remote.test": "$g-bob", "m.room.member|@alice:test.local": "$g-alice",
	}

	if got := byKey(states[grouped]); !maps.Equal(got, want) {
		t.Errorf("комната с группами: %v\nожидали %v", got, want)
	}

	if got := byKey(states[plain]); got["m.room.power_levels|"] != "$p-pl-new" || len(got) != 3 {
		t.Errorf("комната без групп: %v (power_levels ожидали $p-pl-new: глубже, хотя раньше по stream)", got)
	}

	// До topic - снимок без него.
	single, err := rooms.StateAtStream(ctx, grouped, 5)
	if err != nil {
		t.Fatalf("StateAtStream: %v", err)
	}

	if got := byKey(single); got["m.room.topic|"] != "" || got["m.room.power_levels|"] != "$g-pl-chosen" || len(got) != 4 {
		t.Errorf("состояние на позиции 5: %v", got)
	}

	// lazy_load_members: только alice.
	lazy, err := syncStore.StateAtRoomsStreamMembers(ctx, map[string]int64{grouped: 7}, []string{"@alice:test.local"})
	if err != nil {
		t.Fatalf("StateAtRoomsStreamMembers: %v", err)
	}

	got := byKey(lazy[grouped])
	if got["m.room.member|@alice:test.local"] != "$g-alice" || got["m.room.member|@bob:remote.test"] != "" ||
		got["m.room.power_levels|"] != "$g-pl-chosen" {
		t.Errorf("lazy members: %v", got)
	}
}

// TestSafePositionSkipsUncommitted — выданный, но не закоммиченный номер не
// попадает в безопасную позицию: /sync не перескочит его.
func TestSafePositionSkipsUncommitted(t *testing.T) {
	_ = freshSyncStore(t) // поднимает схему
	db := openDB(t)
	ctx := context.Background()

	base, err := db.SyncPosition(ctx)
	if err != nil {
		t.Fatalf("SyncPosition: %v", err)
	}

	// Имитируем выданный, но не записанный в БД номер.
	db.RegisterPendingForTest(base + 100)

	safe, err := db.SyncPosition(ctx)
	if err != nil {
		t.Fatalf("SyncPosition: %v", err)
	}

	if safe >= base+100 {
		t.Fatalf("safe position %d перескочила незакоммиченный номер %d", safe, base+100)
	}

	if safe > base {
		t.Fatalf("safe position %d выше базовой %d без видимых событий", safe, base)
	}

	// Залипший номер не должен держать позицию вечно: по истечении TTL
	// ограничение снимается, даже если событие так и не появилось.
	db.ExpirePendingForTest()

	if safeAfterTTL, err := db.SyncPosition(ctx); err != nil {
		t.Fatalf("SyncPosition после TTL: %v", err)
	} else if safeAfterTTL != base {
		t.Fatalf("после TTL safe position %d, ожидали %d", safeAfterTTL, base)
	}
}

// TestEventsSinceHonoursLeaveBound — верхняя граница из `upper`
// отсекает события после выхода прямо в SQL, поэтому даже при ошибке в хендлере
// вышедший не получит переписку комнаты.
func TestEventsSinceHonoursLeaveBound(t *testing.T) {
	syncStore := freshSyncStore(t)

	ctx := context.Background()
	userID := seedRooms(t, syncStore, 1, 5)
	db := openDB(t)

	const roomID = "!bench1:test.local"

	// Позиция выхода — третье по счёту событие комнаты.
	var leaveStream int64

	if err := db.Pool().QueryRow(ctx,
		`SELECT stream_ordering FROM events WHERE room_id = $1 ORDER BY stream_ordering LIMIT 1 OFFSET 2`,
		roomID).Scan(&leaveStream); err != nil {
		t.Fatalf("read leave stream: %v", err)
	}

	events, err := syncStore.EventsSince(ctx, []string{roomID}, 0, 100, map[string]int64{roomID: leaveStream})
	if err != nil {
		t.Fatalf("EventsSince() error: %v", err)
	}

	if got := len(events[roomID]); got != 3 {
		t.Fatalf("после границы выхода пришло %d событий, ожидали 3", got)
	}

	for i := range events[roomID] {
		if events[roomID][i].StreamOrdering > leaveStream {
			t.Fatalf("событие %d за границей выхода (граница %d)",
				events[roomID][i].StreamOrdering, leaveStream)
		}

		if events[roomID][i].Sender == "" {
			t.Fatal("событие без sender")
		}
	}

	// Без границы — все пять событий (join-комната читает историю целиком).
	all, err := syncStore.EventsSince(ctx, []string{roomID}, 0, 100, nil)
	if err != nil {
		t.Fatalf("EventsSince() without bound: %v", err)
	}

	if got := len(all[roomID]); got != 5 {
		t.Fatalf("без границы пришло %d событий, ожидали 5", got)
	}

	_ = userID
}

// TestLazyMembersStateInSQL - lazy_load_members в SQL: текущее
// состояние и состояние на позиции отдают из m.room.member только перечисленных
// пользователей, остальное состояние - целиком.
func TestLazyMembersStateInSQL(t *testing.T) {
	syncStore := freshSyncStore(t)
	ctx := context.Background()
	db := openDB(t)

	const roomID = "!lazy:test.local"

	if _, err := db.Pool().Exec(ctx,
		`INSERT INTO rooms (room_id, room_version, creator) VALUES ($1,'10','@a:test.local')`, roomID); err != nil {
		t.Fatalf("room: %v", err)
	}

	seed := []struct {
		id, typ, key string
		pos          int64
	}{
		{"$create:test.local", "m.room.create", "", 1},
		{"$ma:test.local", "m.room.member", "@a:test.local", 2},
		{"$mb:test.local", "m.room.member", "@b:test.local", 3},
		{"$mc:test.local", "m.room.member", "@c:test.local", 4},
	}

	for _, ev := range seed {
		if _, err := db.Pool().Exec(ctx, `
			INSERT INTO events (event_id, room_id, type, sender, state_key, content, prev_events,
			                    auth_events, depth, origin_server_ts, origin, stream_ordering)
			VALUES ($1,$2,$3,'@a:test.local',$4,'{"membership":"join"}','{}','{}',1,$5,'test',$5)`,
			ev.id, roomID, ev.typ, ev.key, ev.pos); err != nil {
			t.Fatalf("seed %s: %v", ev.id, err)
		}

		if _, err := db.Pool().Exec(ctx,
			`INSERT INTO room_state (room_id, type, state_key, event_id) VALUES ($1,$2,$3,$4)`,
			roomID, ev.typ, ev.key, ev.id); err != nil {
			t.Fatalf("state %s: %v", ev.id, err)
		}
	}

	ids := func(events []core.Event) []string {
		out := make([]string, 0, len(events))
		for i := range events {
			out = append(out, events[i].EventID)
		}

		sort.Strings(out)

		return out
	}

	want := []string{"$create:test.local", "$mb:test.local"}

	current, err := syncStore.StateMembersForRooms(ctx, []string{roomID}, []string{"@b:test.local"})
	if err != nil {
		t.Fatalf("StateMembersForRooms: %v", err)
	}

	if got := ids(current[roomID]); !slices.Equal(got, want) {
		t.Fatalf("текущее состояние: %v, ожидали %v", got, want)
	}

	atStream, err := syncStore.StateAtRoomsStreamMembers(ctx, map[string]int64{roomID: 10}, []string{"@b:test.local"})
	if err != nil {
		t.Fatalf("StateAtRoomsStreamMembers: %v", err)
	}

	if got := ids(atStream[roomID]); !slices.Equal(got, want) {
		t.Fatalf("состояние на позиции: %v, ожидали %v", got, want)
	}

	all, err := syncStore.StateAtRoomsStream(ctx, map[string]int64{roomID: 10})
	if err != nil || len(all[roomID]) != 4 {
		t.Fatalf("без фильтра: %v %v", ids(all[roomID]), err)
	}
}
