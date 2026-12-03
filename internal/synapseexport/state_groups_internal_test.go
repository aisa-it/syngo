package synapseexport

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
)

// fakeRows - строки ответа в памяти (pgx.Rows).
type fakeRows struct {
	rows [][]any
	pos  int
	err  error
}

func (r *fakeRows) Close()                                       {}
func (r *fakeRows) Err() error                                   { return r.err }
func (r *fakeRows) CommandTag() pgconn.CommandTag                { return pgconn.CommandTag{} }
func (r *fakeRows) FieldDescriptions() []pgconn.FieldDescription { return nil }
func (r *fakeRows) Values() ([]any, error)                       { return r.rows[r.pos-1], nil }
func (r *fakeRows) RawValues() [][]byte                          { return nil }
func (r *fakeRows) Conn() *pgx.Conn                              { return nil }
func (r *fakeRows) TypeMap() *pgtype.Map                         { return nil }

func (r *fakeRows) Next() bool {
	if r.pos >= len(r.rows) {
		return false
	}

	r.pos++

	return true
}

func (r *fakeRows) Scan(dest ...any) error { return assign(r.rows[r.pos-1], dest) }

// fakeRow - одна строка (pgx.Row).
type fakeRow struct {
	values []any
	err    error
}

func (r fakeRow) Scan(dest ...any) error {
	if r.err != nil {
		return r.err
	}

	return assign(r.values, dest)
}

func assign(values, dest []any) error {
	if len(values) != len(dest) {
		return fmt.Errorf("fake: %d значений на %d колонок", len(values), len(dest))
	}

	for i, value := range values {
		switch d := dest[i].(type) {
		case *int64:
			*d, _ = value.(int64)
		case *string:
			*d, _ = value.(string)
		case *bool:
			*d, _ = value.(bool)
		case **int64:
			if v, ok := value.(int64); ok {
				*d = &v
			} else {
				*d = nil
			}
		default:
			return fmt.Errorf("fake: колонка %d типа %T", i, dest[i])
		}
	}

	return nil
}

// fakeQuerier отвечает по первому совпавшему фрагменту SQL.
type fakeQuerier struct {
	rows map[string][][]any
	row  map[string][]any
	fail string // фрагмент SQL, на котором запрос падает
}

func (q *fakeQuerier) match(sql string) string {
	for key := range q.rows {
		if strings.Contains(sql, key) {
			return key
		}
	}

	return ""
}

func (q *fakeQuerier) Query(_ context.Context, sql string, _ ...any) (pgx.Rows, error) {
	if q.fail != "" && strings.Contains(sql, q.fail) {
		return nil, errors.New("fake: отказ запроса")
	}

	key := q.match(sql)
	if key == "" {
		return nil, fmt.Errorf("fake: нет ответа на %s", sql)
	}

	rows := q.rows[key]
	// Пачка групп - один раз: следующий запрос (курсор) пуст.
	if strings.Contains(sql, "g.id > $1") || strings.Contains(sql, "id > $1") {
		q.rows[key] = nil
	}

	return &fakeRows{rows: rows}, nil
}

func (q *fakeQuerier) QueryRow(_ context.Context, sql string, args ...any) pgx.Row {
	if q.fail != "" && strings.Contains(sql, q.fail) {
		return fakeRow{err: errors.New("fake: отказ запроса")}
	}

	// Проверки схемы: information_schema - по имени таблицы/колонки.
	if strings.Contains(sql, "information_schema") {
		name, _ := args[0].(string)
		_, ok := q.row["table:"+name]

		return fakeRow{values: []any{ok}}
	}

	// Самый длинный совпавший фрагмент: короткий ключ может входить в длинный запрос.
	best := ""

	for key := range q.row {
		if strings.Contains(sql, key) && len(key) > len(best) {
			best = key
		}
	}

	if best == "" {
		return fakeRow{err: fmt.Errorf("fake: нет строки на %s", sql)}
	}

	return fakeRow{values: q.row[best]}
}

func groupSource() *fakeQuerier {
	return &fakeQuerier{
		rows: map[string][][]any{
			"FROM state_groups g": {
				{int64(1), "!r:s", nil}, {int64(2), "!r:s", nil}, {int64(3), "!r:s", int64(1)},
			},
			"FROM state_groups_state": {
				{int64(1), "m.room.create", "", "$c"},
				{int64(1), "m.room.member", "@a:s", "$a"},
				{int64(1), "m.room.member", "@b:s", "$b"},
				{int64(3), "m.room.topic", "", "$t"},
			},
		},
		row: map[string][]any{
			"SELECT count(*) FROM state_groups": {int64(3)},
			"table:state_groups":                nil, "table:state_group_edges": nil,
			"table:state_groups_state": nil, "table:event_to_state_groups": nil,
		},
	}
}

// TestWriteStateGroups — группы по возрастанию id, записи большой группы -
// несколькими строками по chunk, группа без записей - пустой строкой, основа -
// в prev_group.
func TestWriteStateGroups(t *testing.T) {
	t.Parallel()

	var out bytes.Buffer

	enc := json.NewEncoder(&out)

	written, err := exportStateGroups(context.Background(), groupSource(), enc, Options{StateGroupChunk: 2})
	if err != nil || written != 3 {
		t.Fatalf("выгрузка: %d групп, %v", written, err)
	}

	raws := strings.Split(strings.TrimSpace(out.String()), "\n")
	lines := make([]string, 0, len(raws))

	for _, raw := range raws {
		var line StateGroupLine
		if err := json.Unmarshal([]byte(raw), &line); err != nil {
			t.Fatalf("строка %s: %v", raw, err)
		}

		prev := int64(0)
		if line.PrevGroup != nil {
			prev = *line.PrevGroup
		}

		lines = append(lines, fmt.Sprintf("%d/%d/%d", line.StateGroup, prev, len(line.Entries)))
	}

	want := "1/0/2 1/0/1 2/0/0 3/1/1"
	if strings.Join(lines, " ") != want {
		t.Fatalf("строки групп: %v, ожидали %s", lines, want)
	}
}

// TestWriteStateGroupsErrors — расхождение с подсчетом в снимке и отказы
// запросов прерывают выгрузку; без таблиц групп выгружать нечего.
func TestWriteStateGroupsErrors(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	enc := json.NewEncoder(&bytes.Buffer{})

	changed := groupSource()
	changed.row["SELECT count(*) FROM state_groups"] = []any{int64(4)}

	if _, err := WriteStateGroups(ctx, changed, enc, synapseStateGroups, 2, nil); !errors.Is(err, ErrSnapshotChanged) {
		t.Fatalf("группы изменились во время выгрузки: %v", err)
	}

	for _, fail := range []string{"SELECT count(*) FROM state_groups", "FROM state_groups g", "FROM state_groups_state"} {
		source := groupSource()
		source.fail = fail

		if _, err := WriteStateGroups(ctx, source, enc, synapseStateGroups, 2, nil); err == nil {
			t.Fatalf("отказ на %q не прервал выгрузку", fail)
		}
	}

	bare := &fakeQuerier{rows: map[string][][]any{}, row: map[string][]any{}}
	if written, err := exportStateGroups(ctx, bare, enc, Options{}); err != nil || written != 0 {
		t.Fatalf("схема без групп: %d, %v", written, err)
	}

	// Запись вне пачки (данные разошлись) - ошибка, а не потеря группы.
	stray := groupSource()
	stray.rows["FROM state_groups_state"] = append(stray.rows["FROM state_groups_state"], []any{int64(9), "x", "", "$x"})

	if _, err := WriteStateGroups(ctx, stray, enc, synapseStateGroups, 2, nil); err == nil {
		t.Fatal("запись группы вне пачки не замечена")
	}
}

// TestVerifyStateGroups — сверка групп: совпадение без проблем, расхождение
// числа групп или связей - проблема; без таблиц групп - не проверяется.
func TestVerifyStateGroups(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	source := func() *fakeQuerier {
		q := groupSource()
		q.row["(SELECT count(*) FROM state_groups),\n\t\t       (SELECT count(*) FROM event_to_state_groups"] = []any{int64(3), int64(5)}

		return q
	}

	target := func(groups, links int64) *fakeQuerier {
		return &fakeQuerier{rows: map[string][][]any{}, row: map[string][]any{
			"(SELECT count(*) FROM event_state_groups)": {groups, links},
		}}
	}

	var ok VerifyReport
	if err := ok.verifyStateGroups(ctx, source(), target(3, 5), VerifyOptions{}); err != nil || !ok.StateGroupsChecked || len(ok.Problems) != 0 {
		t.Fatalf("совпадение: %v %+v", err, ok)
	}

	var bad VerifyReport
	if err := bad.verifyStateGroups(ctx, source(), target(2, 5), VerifyOptions{}); err != nil || len(bad.Problems) != 1 {
		t.Fatalf("расхождение: %v %v", err, bad.Problems)
	}

	if !strings.Contains(bad.Text(), "state groups: synapse=3 syngo=2") {
		t.Fatalf("отчет: %s", bad.Text())
	}

	var skipped VerifyReport
	bare := &fakeQuerier{rows: map[string][][]any{}, row: map[string][]any{}}

	if err := skipped.verifyStateGroups(ctx, bare, target(0, 0), VerifyOptions{}); err != nil || skipped.StateGroupsChecked {
		t.Fatalf("без групп: %v %+v", err, skipped)
	}

	if !strings.Contains(skipped.Text(), "state groups: not checked") {
		t.Fatalf("отчет без групп: %s", skipped.Text())
	}
}
