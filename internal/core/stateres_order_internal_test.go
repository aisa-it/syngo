package core

import (
	"testing"

	"github.com/aisa-it/syngo/internal/state"
)

// TestSortParentsFirst — событие пачки обрабатывается после своих prev_events
// из пачки, даже если удаленный сервер занизил его depth; независимые события -
// по depth, затем по event_id.
func TestSortParentsFirst(t *testing.T) {
	t.Parallel()

	events := []state.Event{
		{ID: "$child", Depth: 5, Prev: []string{"$parent"}},
		{ID: "$grandchild", Depth: 1, Prev: []string{"$child", "$parent"}},
		{ID: "$parent", Depth: 10, Prev: []string{"$outside"}},
		{ID: "$b-lone", Depth: 3},
		{ID: "$a-lone", Depth: 3},
	}

	sorted := sortParentsFirst(events)

	got := make([]string, 0, len(sorted))
	for i := range sorted {
		got = append(got, sorted[i].ID)
	}

	want := []string{"$a-lone", "$b-lone", "$parent", "$child", "$grandchild"}
	if len(got) != len(want) {
		t.Fatalf("порядок %v, ожидали %v", got, want)
	}

	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("порядок %v, ожидали %v", got, want)
		}
	}

	// Цикл (чужие данные) не теряет событий.
	cycle := []state.Event{
		{ID: "$x", Depth: 2, Prev: []string{"$y"}},
		{ID: "$y", Depth: 1, Prev: []string{"$x"}},
		{ID: "$z", Depth: 1},
	}

	if out := sortParentsFirst(cycle); len(out) != 3 || out[0].ID != "$z" {
		t.Fatalf("пачка с циклом: %v", out)
	}
}
