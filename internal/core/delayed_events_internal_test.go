package core

import (
	"context"
	"errors"
	"sort"
	"sync"
	"testing"
	"time"
)

// memDelayedStore - DelayedEventStore в памяти.
type memDelayedStore struct {
	mu        sync.Mutex
	events    map[string]DelayedEvent
	processed map[string]bool
	deleted   []string
}

func newMemDelayedStore() *memDelayedStore {
	return &memDelayedStore{events: map[string]DelayedEvent{}, processed: map[string]bool{}}
}

func (m *memDelayedStore) InsertDelayedEvent(_ context.Context, ev DelayedEvent, limit int) (DelayedEvent, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	count := 0

	for id := range m.events {
		existing := m.events[id]
		if existing.UserID != ev.UserID {
			continue
		}

		if ev.TxnID != "" && existing.TxnID == ev.TxnID && existing.DeviceID == ev.DeviceID {
			return existing, nil
		}

		count++
	}

	if count >= limit {
		return DelayedEvent{}, &DelayedEventsLimitError{RetryAfter: time.Second}
	}

	m.events[ev.DelayID] = ev

	return ev, nil
}

// has - событие еще в хранилище (под блокировкой: цикл отправки работает).
func (m *memDelayedStore) has(delayID string) bool {
	m.mu.Lock()
	defer m.mu.Unlock()

	_, ok := m.events[delayID]

	return ok
}

func (m *memDelayedStore) pending(userID, delayID string) (DelayedEvent, error) {
	ev, ok := m.events[delayID]
	if !ok || ev.UserID != userID || m.processed[delayID] {
		return DelayedEvent{}, requestError(ErrNotFound, "Delayed event not found")
	}

	return ev, nil
}

func (m *memDelayedStore) DelayedEvent(_ context.Context, userID, delayID string) (DelayedEvent, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	return m.pending(userID, delayID)
}

func (m *memDelayedStore) DelayedEvents(_ context.Context, userID string) ([]DelayedEvent, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	var out []DelayedEvent

	for id := range m.events {
		ev := m.events[id]
		if ev.UserID == userID && !m.processed[id] {
			out = append(out, ev)
		}
	}

	sort.Slice(out, func(i, j int) bool { return out[i].SendTS < out[j].SendTS })

	return out, nil
}

func (m *memDelayedStore) CancelDelayedEvent(_ context.Context, userID, delayID string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if _, err := m.pending(userID, delayID); err != nil {
		return err
	}

	delete(m.events, delayID)

	return nil
}

func (m *memDelayedStore) RestartDelayedEvent(_ context.Context, userID, delayID string, now int64) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	ev, err := m.pending(userID, delayID)
	if err != nil {
		return err
	}

	ev.SendTS = now + ev.Delay.Milliseconds()
	m.events[delayID] = ev

	return nil
}

func (m *memDelayedStore) TakeDelayedEvent(_ context.Context, userID, delayID string) (DelayedEvent, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	ev, err := m.pending(userID, delayID)
	if err != nil {
		return DelayedEvent{}, err
	}

	m.processed[delayID] = true

	return ev, nil
}

func (m *memDelayedStore) TakeDueDelayedEvents(_ context.Context, now int64, reprocess bool) ([]DelayedEvent, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	var out []DelayedEvent

	for id := range m.events {
		ev := m.events[id]
		if ev.SendTS <= now && (reprocess || !m.processed[id]) {
			m.processed[id] = true
			out = append(out, ev)
		}
	}

	sort.Slice(out, func(i, j int) bool { return out[i].SendTS < out[j].SendTS })

	return out, nil
}

func (m *memDelayedStore) DeleteDelayedEvent(_ context.Context, delayID string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	delete(m.events, delayID)
	m.deleted = append(m.deleted, delayID)

	return nil
}

func (m *memDelayedStore) DeleteTakenDelayedStateEvents(_ context.Context, roomID, eventType, stateKey string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	for id := range m.events {
		ev := m.events[id]
		if m.processed[id] && ev.RoomID == roomID && ev.Type == eventType && ev.StateKey != nil && *ev.StateKey == stateKey {
			delete(m.events, id)
		}
	}

	return nil
}

func (m *memDelayedStore) NextDelayedEventSendTS(_ context.Context) (sendTS int64, ok bool, err error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	for id := range m.events {
		ev := m.events[id]
		if !m.processed[id] && (!ok || ev.SendTS < sendTS) {
			sendTS, ok = ev.SendTS, true
		}
	}

	return sendTS, ok, nil
}

// TestDelayedEventsAdd — проверки постановки: выключены, задержка вне
// (0, max], лимит; смена своего членства ставится без проверки правил.
func TestDelayedEventsAdd(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	leave := "@alice:test"
	req := AddDelayedEventRequest{
		UserID: "@alice:test", DeviceID: "D", RoomID: "!r:test", Type: "m.room.member", StateKey: &leave,
		Content: []byte(`{"membership":"leave"}`), Delay: time.Minute,
	}

	disabled := NewDelayedEventsService(newMemDelayedStore(), nil, DelayedEventsOptions{}, nil)
	if _, err := disabled.Add(ctx, req); !errors.Is(err, ErrDelayedEventsDisabled) || disabled.Enabled() {
		t.Fatalf("выключены: %v", err)
	}

	store := newMemDelayedStore()
	d := NewDelayedEventsService(store, nil, DelayedEventsOptions{MaxDelay: time.Hour, MaxPerUser: 2}, nil)

	if maxDelay, perUser := d.Limits(); maxDelay != time.Hour || perUser != 2 {
		t.Fatalf("лимиты: %s %d", maxDelay, perUser)
	}

	tooLarge := req
	tooLarge.Delay = time.Hour + time.Millisecond

	var large *DelayTooLargeError
	if _, err := d.Add(ctx, tooLarge); !errors.As(err, &large) || !errors.Is(err, ErrDelayTooLarge) ||
		large.Error() != "The requested delay (3600001ms) exceeds the allowed maximum (3600000ms)" {
		t.Fatalf("слишком большая задержка: %v", err)
	}

	zero := req
	zero.Delay = 0

	if _, err := d.Add(ctx, zero); !errors.Is(err, ErrInvalidParam) {
		t.Fatalf("нулевая задержка: %v", err)
	}

	first, err := d.Add(ctx, req)
	if err != nil || len(first) != len("syd_")+20 {
		t.Fatalf("постановка: %q %v", first, err)
	}

	withTxn := req
	withTxn.TxnID = "t1"

	second, err := d.Add(ctx, withTxn)
	if err != nil {
		t.Fatal(err)
	}

	if again, err := d.Add(ctx, withTxn); err != nil || again != second {
		t.Fatalf("повтор txn: %q %v, ожидали %q", again, err, second)
	}

	var limit *DelayedEventsLimitError
	if _, err := d.Add(ctx, req); !errors.As(err, &limit) || limit.Error() == "" {
		t.Fatalf("лимит: %v", err)
	}

	bad := req
	bad.Content = []byte(`[1]`)

	if _, err := d.Add(ctx, bad); !errors.Is(err, ErrBadJSON) {
		t.Fatalf("content не объект: %v", err)
	}
}

// TestDelayedEventsSendLoop — цикл отправки: просроченные события уходят и
// удаляются (и при ошибке отправки), из событий одного ключа состояния уходит
// первое, при старте отправляются и помеченные до рестарта; send сразу
// отправляет, restart отодвигает, cancel убирает.
func TestDelayedEventsSendLoop(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	store := newMemDelayedStore()

	var (
		mu   sync.Mutex
		sent []string
	)

	send := func(_ context.Context, ev DelayedEvent) error {
		mu.Lock()
		defer mu.Unlock()

		sent = append(sent, ev.DelayID)

		if ev.DelayID == "fail" {
			return errors.New("auth rules")
		}

		return nil
	}

	now := time.Now().UnixMilli()
	member := "@alice:test"

	for _, ev := range []DelayedEvent{
		{DelayID: "first", UserID: "@alice:test", RoomID: "!r", Type: "m.call.member", StateKey: &member, SendTS: now - 20, Delay: time.Second},
		{DelayID: "dup", UserID: "@alice:test", RoomID: "!r", Type: "m.call.member", StateKey: &member, SendTS: now - 10, Delay: time.Second},
		{DelayID: "fail", UserID: "@alice:test", RoomID: "!r", Type: "m.room.message", SendTS: now - 5, Delay: time.Second},
		{DelayID: "crashed", UserID: "@alice:test", RoomID: "!r", Type: "m.room.message", SendTS: now - 1, Delay: time.Second},
		{DelayID: "later", UserID: "@alice:test", RoomID: "!r", Type: "m.room.message", SendTS: now + 3_600_000, Delay: time.Hour},
		{DelayID: "manual", UserID: "@alice:test", RoomID: "!r", Type: "m.room.message", SendTS: now + 3_600_000, Delay: time.Hour},
	} {
		store.events[ev.DelayID] = ev
	}

	// Рестарт посреди отправки: событие уже помечено, но не отправлено.
	store.processed["crashed"] = true

	d := NewDelayedEventsService(store, nil, DelayedEventsOptions{MaxDelay: time.Hour, MaxPerUser: 10}, send)

	done := make(chan struct{})

	go func() {
		defer close(done)

		d.Run(ctx)
	}()

	waitDelayed(t, func() bool {
		mu.Lock()
		defer mu.Unlock()

		return len(sent) == 3
	})

	mu.Lock()
	got := append([]string(nil), sent...)
	mu.Unlock()

	if want := []string{"first", "fail", "crashed"}; !equalStrings(got, want) {
		t.Fatalf("отправлены %v, ожидали %v (dup того же ключа - нет)", got, want)
	}

	if store.has("dup") {
		t.Fatal("дубль ключа состояния не удален")
	}

	if store.has("fail") {
		t.Fatal("событие с ошибкой отправки не удалено")
	}

	// restart отодвигает, send отправляет сразу, cancel убирает.
	if err := d.Restart(ctx, "@alice:test", "later"); err != nil {
		t.Fatal(err)
	}

	if err := d.SendNow(ctx, "@alice:test", "manual"); err != nil {
		t.Fatal(err)
	}

	if err := d.Cancel(ctx, "@alice:test", "later"); err != nil {
		t.Fatal(err)
	}

	if err := d.Cancel(ctx, "@alice:test", "later"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("повторная отмена: %v", err)
	}

	if _, err := d.Get(ctx, "@bob:test", "manual"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("чужое событие: %v", err)
	}

	if list, err := d.List(ctx, "@alice:test"); err != nil || len(list) != 0 {
		t.Fatalf("после всего: %v %v", list, err)
	}

	cancel()
	<-done
}

func waitDelayed(t *testing.T, cond func() bool) {
	t.Helper()

	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		if cond() {
			return
		}

		time.Sleep(10 * time.Millisecond)
	}

	t.Fatal("не дождались отправки")
}

func equalStrings(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}

	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}

	return true
}

// TestDelayedEventSince — delayed_since_ts = send_ts - delay.
func TestDelayedEventSince(t *testing.T) {
	t.Parallel()

	if got := (DelayedEvent{SendTS: 10_000, Delay: 3 * time.Second}).DelayedSinceTS(); got != 7_000 {
		t.Fatalf("delayed_since_ts = %d", got)
	}

	var nilService *DelayedEventsService
	nilService.Wake()

	if nilService.Enabled() {
		t.Fatal("nil-сервис включен")
	}
}
