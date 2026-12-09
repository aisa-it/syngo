package core_test

import (
	"encoding/json"
	"testing"

	"github.com/aisa-it/syngo/internal/core"
)

// TestEventIDKeepsLegacyTopLevelFields — в комнатах v1-v10 top-level origin,
// membership и prev_state входят в reference hash, в v11 - нет.
func TestEventIDKeepsLegacyTopLevelFields(t *testing.T) {
	t.Parallel()

	mk := func(extra map[string]any) map[string]any {
		obj := map[string]any{
			"auth_events": []string{"$a"}, "content": json.RawMessage(`{}`), "depth": 5,
			"hashes": map[string]string{"sha256": "x"}, "origin_server_ts": 1, "prev_events": []string{"$p"},
			"room_id": "!r:test.local", "sender": "@alice:test.local", "type": "m.room.message",
		}
		for k, v := range extra {
			obj[k] = v
		}

		return obj
	}

	for _, field := range []string{"origin", "membership", "prev_state"} {
		with10, _ := core.EventID(mk(map[string]any{field: "x"}), 10)
		without10, _ := core.EventID(mk(nil), 10)

		if with10 == without10 {
			t.Errorf("v10: %s не входит в reference hash", field)
		}

		with11, _ := core.EventID(mk(map[string]any{field: "x"}), 11)
		without11, _ := core.EventID(mk(nil), 11)

		if with11 != without11 {
			t.Errorf("v11: %s не должен входить в reference hash", field)
		}
	}
}

// TestEventIDEmptyTypePrunesContent - событие с пустым type: Synapse prune_event
// вырезает content целиком, как у любого типа без защищенных ключей. Раньше
// content оставался, и event_id такого события из живой базы (комната v9) не
// совпадал с reference hash. Ожидаемый id посчитан по алгоритму Synapse
// (prune_event_dict, canonical JSON, sha256) независимо от кода SYNGO.
func TestEventIDEmptyTypePrunesContent(t *testing.T) {
	t.Parallel()

	event := map[string]any{
		"auth_events": []string{"$a"}, "content": map[string]any{"body": "hello", "msgtype": "m.text"},
		"depth": 5, "hashes": map[string]string{"sha256": "x"}, "origin": "test.local", "origin_server_ts": 1,
		"prev_events": []string{"$p"}, "room_id": "!r:test.local", "sender": "@alice:test.local", "type": "",
		"signatures": map[string]any{"test.local": map[string]string{"ed25519:a": "sig"}},
		"unsigned":   map[string]any{"age": 1},
	}

	got, err := core.EventID(event, 9)
	if err != nil {
		t.Fatal(err)
	}

	if want := "$YQyZE_OWPXQxS2_8ORzCQHkNr8m6GFc8qGJ-dyfeTmI"; got != want {
		t.Fatalf("event_id = %s, want %s", got, want)
	}
}
