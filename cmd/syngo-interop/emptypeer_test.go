package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

// TestSynapseStateEmpty — после выхода пира /state отдаёт 200 с пустым списком:
// это не расхождение.
func TestSynapseStateEmpty(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"state":[]}`))
	}))
	defer srv.Close()

	state, _, err := synapseState(t.Context(), srv.URL, "t", "!r:test")
	if err != nil {
		t.Fatalf("synapseState: %v", err)
	}

	if len(state) != 0 {
		t.Fatalf("ожидали пустой state, получили %d", len(state))
	}
}

// TestAbsentPeerReport — пустое состояние у Synapse после его выхода не
// расхождение, но если сценарий ждет Synapse в комнате (-require-peer), это
// расхождение: иначе неудачный повторный вход Synapse маскировал проверки.
func TestAbsentPeerReport(t *testing.T) {
	t.Parallel()

	if rep := absentPeerReport("!r:test", "https://s", "1.165", "state у пира пуст (left)", false); !rep.Equal {
		t.Fatalf("без require-peer пустой state пира - расхождение: %+v", rep)
	}

	rep := absentPeerReport("!r:test", "https://s", "1.165", "state у пира пуст (left)", true)
	if rep.Equal {
		t.Fatalf("с require-peer пустой state пира принят как совпадение: %+v", rep)
	}

	if rep.Note == "" {
		t.Fatal("расхождение без пояснения")
	}
}
