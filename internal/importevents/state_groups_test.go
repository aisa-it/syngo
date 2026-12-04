package importevents_test

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/aisa-it/syngo/internal/importevents"
)

// groupWriter - fakeWriter с группами состояния: основа, которой еще нет,
// возвращается отложенной, как у StoreWriter.
type groupWriter struct {
	*fakeWriter

	groups   map[int64]importevents.StateGroup
	entries  map[int64]int
	pending  map[int64]int64
	finished bool
}

func newGroupWriter(rooms ...string) *groupWriter {
	return &groupWriter{
		fakeWriter: newFakeWriter(rooms...),
		groups:     map[int64]importevents.StateGroup{}, entries: map[int64]int{},
	}
}

func (w *groupWriter) InsertStateGroups(_ context.Context, groups []importevents.StateGroup) (map[int64]int64, error) {
	pending := map[int64]int64{}

	for _, g := range groups {
		if _, ok := w.groups[g.ID]; !ok {
			w.groups[g.ID] = g
		}

		w.entries[g.ID] += len(g.Entries)

		if g.PrevGroup != 0 {
			if _, ok := w.groups[g.PrevGroup]; !ok {
				pending[g.ID] = g.PrevGroup
			}
		}
	}

	return pending, nil
}

func (w *groupWriter) FinishStateGroups(_ context.Context, pending map[int64]int64) (groups, broken int64, err error) {
	w.finished, w.pending = true, pending

	for _, prev := range pending {
		if _, ok := w.groups[prev]; !ok {
			broken++
		}
	}

	return int64(len(w.groups)) - broken, broken, nil
}

func groupLine(room string, id, prev int64, entries ...string) string {
	quoted := make([]string, 0, len(entries))
	for _, e := range entries {
		quoted = append(quoted, fmt.Sprintf(`["m.room.member",%q,%q]`, e, "$"+e))
	}

	prevField := ""
	if prev != 0 {
		prevField = fmt.Sprintf(`,"prev_group":%d`, prev)
	}

	return fmt.Sprintf(`{"kind":"state_group","room_id":%q,"state_group":%d%s,"entries":[%s]}`,
		room, id, prevField, strings.Join(quoted, ","))
}

// TestImportStateGroupLines — строки kind=state_group: части одной группы
// собираются (группа считается один раз), основа с большим id откладывается и
// уходит в FinishStateGroups, событие получает свою группу (отклоненное - нет),
// группа неизвестной комнаты и строка без state_group - плохие строки.
func TestImportStateGroupLines(t *testing.T) {
	t.Parallel()

	const room = "!r:test.local"

	writer := newGroupWriter(room)

	rejected := strings.Replace(record(t, "event", room, "$bad", "m.room.message", 3),
		`"kind":"event"`, `"kind":"event","rejected_reason":"auth","state_group":10`, 1)

	dump := strings.Join([]string{
		groupLine(room, 10, 0, "a", "b"),
		groupLine(room, 10, 0, "c"), // вторая часть той же группы
		groupLine(room, 11, 12, "d"),
		groupLine(room, 12, 0),
		groupLine("!unknown:test.local", 13, 0, "e"),
		`{"kind":"state_group","room_id":"` + room + `"}`,
		strings.Replace(record(t, "event", room, "$e1", "m.room.message", 1), `"kind":"event"`, `"kind":"event","state_group":10`, 1),
		strings.Replace(record(t, "event", room, "$e2", "m.room.message", 2), `"kind":"event"`, `"kind":"event","state_group":11`, 1),
		rejected,
		`{"kind":"manifest","events":3,"state_rows":0,"state_groups":4}`,
	}, "\n")

	report, err := importevents.New(writer, importevents.Options{BatchSize: 2, ProgressEvery: -1}).
		Import(context.Background(), strings.NewReader(dump))
	if err != nil {
		t.Fatalf("импорт: %v\n%s", err, report.Text())
	}

	if len(writer.groups) != 3 || writer.entries[10] != 3 || writer.entries[11] != 1 {
		t.Fatalf("группы: %v, записи: %v", writer.groups, writer.entries)
	}

	if !writer.finished || writer.pending[11] != 12 {
		t.Fatalf("FinishStateGroups: вызван=%v отложенные=%v", writer.finished, writer.pending)
	}

	if report.StateGroups != 3 || report.StateGroupsBroken != 0 || report.Bad != 2 {
		t.Fatalf("отчет: %s", report.Text())
	}

	if writer.events["$e1"].StateGroup != 10 || writer.events["$e2"].StateGroup != 11 || writer.events["$bad"].StateGroup != 0 {
		t.Fatalf("группы событий: e1=%d e2=%d bad=%d",
			writer.events["$e1"].StateGroup, writer.events["$e2"].StateGroup, writer.events["$bad"].StateGroup)
	}

	if !strings.Contains(report.Text(), "state groups=3 broken=0") {
		t.Fatalf("в отчете нет групп: %s", report.Text())
	}
}

// TestImportStateGroupsManifestMismatch — групп в дампе меньше, чем в
// манифесте: дамп неполный.
func TestImportStateGroupsManifestMismatch(t *testing.T) {
	t.Parallel()

	const room = "!r:test.local"

	dump := groupLine(room, 10, 0, "a") + "\n" + `{"kind":"manifest","events":0,"state_rows":0,"state_groups":2}`

	_, err := importevents.New(newGroupWriter(room), importevents.Options{BatchSize: 2, ProgressEvery: -1}).
		Import(context.Background(), strings.NewReader(dump))
	if !errors.Is(err, importevents.ErrIncompleteDump) {
		t.Fatalf("неполный дамп групп: %v", err)
	}
}

// TestImportStateGroupsWithoutWriter — писатель без групп: строки групп
// считаются для манифеста, но не пишутся; события импортируются.
func TestImportStateGroupsWithoutWriter(t *testing.T) {
	t.Parallel()

	const room = "!r:test.local"

	writer := newFakeWriter(room)

	dump := strings.Join([]string{
		groupLine(room, 10, 0, "a"),
		strings.Replace(record(t, "event", room, "$e1", "m.room.message", 1), `"kind":"event"`, `"kind":"event","state_group":10`, 1),
		`{"kind":"manifest","events":1,"state_rows":0,"state_groups":1}`,
	}, "\n")

	report, err := importevents.New(writer, importevents.Options{BatchSize: 2, ProgressEvery: -1}).
		Import(context.Background(), strings.NewReader(dump))
	if err != nil || len(writer.events) != 1 || report.StateGroups != 0 {
		t.Fatalf("импорт без групп: %v, событий %d, %s", err, len(writer.events), report.Text())
	}
}

// TestImportStateGroupsResume — продолжение с чекпойнта: строки групп до него
// не пишутся заново, но учитываются в манифесте.
func TestImportStateGroupsResume(t *testing.T) {
	t.Parallel()

	const room = "!r:test.local"

	writer := newGroupWriter(room)

	dump := strings.Join([]string{
		groupLine(room, 10, 0, "a"),
		groupLine(room, 11, 10, "b"),
		`{"kind":"manifest","events":0,"state_rows":0,"state_groups":2}`,
	}, "\n")

	report, err := importevents.New(writer, importevents.Options{BatchSize: 2, ProgressEvery: -1, ResumeAfterLine: 1}).
		Import(context.Background(), strings.NewReader(dump))
	if err != nil {
		t.Fatalf("продолжение: %v", err)
	}

	if _, ok := writer.groups[10]; ok || len(writer.groups) != 1 || report.StateGroups != 0 || report.StateGroupsBroken != 1 {
		t.Fatalf("группы после продолжения: %v, %s", writer.groups, report.Text())
	}
}

// orderedGroupWriter - groupWriter, который проверяет порядок записи: событие
// с группой пишется только после самой группы (как требует связь
// event_state_groups в StoreWriter).
type orderedGroupWriter struct {
	*groupWriter

	orphans []string
}

func (w *orderedGroupWriter) InsertEvents(ctx context.Context, events []importevents.Event) (int64, error) {
	for i := range events {
		ev := &events[i]
		if ev.StateGroup == 0 {
			continue
		}

		if _, ok := w.groups[ev.StateGroup]; !ok {
			w.orphans = append(w.orphans, fmt.Sprintf("%s->%d", ev.EventID, ev.StateGroup))
		}
	}

	return w.fakeWriter.InsertEvents(ctx, events)
}

func (w *orderedGroupWriter) ReplaceRoomState(_ context.Context, _ string, _ []importevents.StateRow) ([]importevents.StateRow, error) {
	return nil, nil
}

// TestImportStateGroupsBeforeEvents — неполная пачка групп пишется раньше
// событий и тогда, когда события сбрасывает начало kind=state (строки
// current_state_events идут в дампе после событий). В v1.165.6 этот путь писал
// события раньше последней пачки групп, и у самых свежих событий не было связи с
// группой.
func TestImportStateGroupsBeforeEvents(t *testing.T) {
	t.Parallel()

	const room = "!r:test.local"

	writer := &orderedGroupWriter{groupWriter: newGroupWriter(room)}

	withGroup := func(id string, depth int64, group int) string {
		return strings.Replace(record(t, "event", room, id, "m.room.message", depth),
			`"kind":"event"`, fmt.Sprintf(`"kind":"event","state_group":%d`, group), 1)
	}

	dump := strings.Join([]string{
		groupLine(room, 10, 0, "a"),
		groupLine(room, 11, 10, "b"),
		withGroup("$e1", 1, 10),
		withGroup("$e2", 2, 11),
		withGroup("$e3", 3, 11),
		`{"kind":"state","room_id":"` + room + `","type":"m.room.message","state_key":"","event_id":"$e1"}`,
		`{"kind":"manifest","events":3,"state_rows":1,"state_groups":2}`,
	}, "\n")

	report, err := importevents.New(writer, importevents.Options{BatchSize: 100, ProgressEvery: -1}).
		Import(context.Background(), strings.NewReader(dump))
	if err != nil {
		t.Fatalf("импорт: %v\n%s", err, report.Text())
	}

	if len(writer.orphans) != 0 || len(writer.events) != 3 {
		t.Fatalf("события записаны раньше своих групп: %v (событий %d)", writer.orphans, len(writer.events))
	}
}
