package auth_test

import (
	"testing"

	"github.com/aisa-it/syngo/internal/federation/auth"
)

// roomState - состояние комнаты заданной версии: alice - создатель с уровнем
// из power_levels, join_rules - rule, bob уже в комнате.
func roomState(t *testing.T, version, levels, rule string) auth.State {
	t.Helper()

	state, err := auth.BuildState([]auth.Event{
		ev("m.room.create", "@alice:test.local", ptr(""), `{"creator":"@alice:test.local","room_version":"`+version+`"}`, nil),
		ev("m.room.power_levels", "@alice:test.local", ptr(""), levels, nil),
		ev("m.room.join_rules", "@alice:test.local", ptr(""), `{"join_rule":"`+rule+`"}`, nil),
		ev("m.room.member", "@alice:test.local", ptr("@alice:test.local"), `{"membership":"join"}`, nil),
		ev("m.room.member", "@bob:test.local", ptr("@bob:test.local"), `{"membership":"join"}`, nil),
	})
	if err != nil {
		t.Fatalf("состояние v%s: %v", version, err)
	}

	return state
}

// TestRoomV9StringPowerLevels — в комнатах до v10 уровни бывают строками с
// числом (int() в Synapse): такое состояние собирается, уровни действуют,
// power_levels со строками проходят. В v10 строки отклоняются
// (enforce_int_power_levels).
func TestRoomV9StringPowerLevels(t *testing.T) {
	t.Parallel()

	stringy := `{"users":{"@alice:test.local":"100","@bob:test.local":" 50 "},"state_default":"50",` +
		`"events":{"m.room.name":"75"},"ban":"50","kick":"50","redact":"50","invite":"0","users_default":"0"}`

	state := roomState(t, "9", stringy, "invite")

	// Уровень из строки: bob (50) меняет topic (state_default "50"), но не name ("75").
	if err := auth.Check(ev("m.room.topic", "@bob:test.local", ptr(""), `{"topic":"t"}`, nil), state); err != nil {
		t.Fatalf("v9: topic при уровне-строке 50: %v", err)
	}

	if err := auth.Check(ev("m.room.name", "@bob:test.local", ptr(""), `{"name":"n"}`, nil), state); err == nil {
		t.Fatal("v9: name при пороге \"75\" у участника с уровнем 50: ожидали отказ")
	}

	// Создатель (уровень "100") правит уровни строками и числами вперемешку.
	update := `{"users":{"@alice:test.local":100,"@bob:test.local":"+60"},"state_default":"50",` +
		`"events":{"m.room.name":"1_00"},"notifications":{"room":"50"},"ban":50}`
	if err := auth.Check(ev("m.room.power_levels", "@alice:test.local", ptr(""), update, nil), state); err != nil {
		t.Fatalf("v9: power_levels со строками: %v", err)
	}

	// Правила изменения уровней действуют и для строк: bob (50) не выдает 60.
	raise := `{"users":{"@alice:test.local":"100","@bob:test.local":"60"},"state_default":"50","ban":"50"}`
	if err := auth.Check(ev("m.room.power_levels", "@bob:test.local", ptr(""), raise, nil), state); err == nil {
		t.Fatal("v9: повышение себя выше своего уровня строкой: ожидали отказ")
	}

	for name, content := range map[string]string{
		"нечисловая строка": `{"users":{"@alice:test.local":"сто"}}`,
		"дробь":             `{"users":{"@alice:test.local":100},"ban":"50.5"}`,
		"объект":            `{"users":{"@alice:test.local":100},"kick":{}}`,
	} {
		if err := auth.Check(ev("m.room.power_levels", "@alice:test.local", ptr(""), content, nil), state); err == nil {
			t.Errorf("v9: %s в power_levels: ожидали отказ", name)
		}
	}

	// v10: строки в power_levels запрещены.
	v10 := roomState(t, "10", `{"users":{"@alice:test.local":100,"@bob:test.local":50},"state_default":50}`, "invite")

	for _, content := range []string{
		`{"users":{"@alice:test.local":100,"@bob:test.local":"50"}}`,
		`{"users":{"@alice:test.local":100},"ban":"50"}`,
		`{"users":{"@alice:test.local":100},"notifications":{"room":"50"}}`,
		`{"users":{"@alice:test.local":100},"kick":true}`,
	} {
		if err := auth.Check(ev("m.room.power_levels", "@alice:test.local", ptr(""), content, nil), v10); err == nil {
			t.Errorf("v10: %s: ожидали отказ", content)
		}
	}
}

// TestRoomV9KnockRestricted — knock_restricted появился в v10: в v9 это
// неизвестное правило, вход без приглашения и стук запрещены.
func TestRoomV9KnockRestricted(t *testing.T) {
	t.Parallel()

	levels := `{"users":{"@alice:test.local":100},"invite":0}`
	join := `{"membership":"join","join_authorised_via_users_server":"@alice:test.local"}`

	for version, allowed := range map[string]bool{"9": false, "10": true} {
		state := roomState(t, version, levels, "knock_restricted")

		joinErr := auth.Check(ev("m.room.member", "@carol:test.local", ptr("@carol:test.local"), join, nil), state)
		knockErr := auth.Check(ev("m.room.member", "@carol:test.local", ptr("@carol:test.local"), `{"membership":"knock"}`, nil), state)

		if allowed && (joinErr != nil || knockErr != nil) {
			t.Errorf("v%s: knock_restricted: join=%v knock=%v, ожидали допуск", version, joinErr, knockErr)
		}

		if !allowed && (joinErr == nil || knockErr == nil) {
			t.Errorf("v%s: knock_restricted: join=%v knock=%v, ожидали отказ", version, joinErr, knockErr)
		}
	}
}
