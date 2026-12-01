package auth

import "testing"

// TestReinviteRequiresInviteLevel — повторный invite уже приглашенного
// проверяется как обычный: спека и Synapse требуют invite-уровня всегда.
func TestReinviteRequiresInviteLevel(t *testing.T) {
	t.Parallel()

	invite50 := 50

	state := State{
		JoinRules: "invite",
		Members:   map[string]string{"@admin:test": "join", "@eve:test": "join", "@bob:test": "invite"},
	}

	levels := &powerLevels{Invite: &invite50, Users: map[string]int{"@eve:test": 0, "@admin:test": 50}}

	ev := Event{
		Type: "m.room.member", Sender: "@eve:test", StateKey: strPtr("@bob:test"),
		Content: []byte(`{"membership":"invite"}`),
	}

	if err := checkMembership(ev, state, levels, 0); err == nil {
		t.Fatal("повторный invite от участника ниже invite-уровня принят")
	}

	ev.Sender = "@admin:test"

	if err := checkMembership(ev, state, levels, 50); err != nil {
		t.Fatalf("повторный invite с invite-уровнем отклонен: %v", err)
	}
}
