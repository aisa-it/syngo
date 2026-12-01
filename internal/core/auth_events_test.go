package core_test

import (
	"context"
	"testing"

	"github.com/aisa-it/syngo/internal/coretest"
)

// TestMembershipAuthEventsFollowSpec — auth_events своих membership-событий
// выбираются по алгоритму спецификации: без двух событий одного ключа и с
// join_rules только для join, invite и knock. Раньше join_rules шел в любой
// m.room.member, а членство отправителя в своем событии - дважды, и Synapse
// отвергал leave, ban, kick и unban syngo (правила 2.a и 2.b).
func TestMembershipAuthEventsFollowSpec(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	rooms, store := newRoomService(t)
	roomID := createRoom(t, rooms)

	const carol = "@carol:test.local"

	if _, err := rooms.Invite(ctx, alice, roomID, bob); err != nil {
		t.Fatalf("Invite bob: %v", err)
	}

	joinID, err := rooms.Join(ctx, bob, roomID)
	if err != nil {
		t.Fatalf("Join bob: %v", err)
	}

	joinEvent := memberEventID(t, store, roomID, bob)
	if joinID != roomID {
		t.Fatalf("Join вернул %q, ожидали room_id", joinID)
	}

	banID, _, err := rooms.SendMembership(ctx, alice, "DEV", roomID, carol, "ban", "", "ban-carol")
	if err != nil {
		t.Fatalf("ban carol: %v", err)
	}

	unbanID, _, err := rooms.SendMembership(ctx, alice, "DEV", roomID, carol, "leave", "", "unban-carol")
	if err != nil {
		t.Fatalf("unban carol: %v", err)
	}

	leaveID, err := rooms.Leave(ctx, bob, roomID)
	if err != nil {
		t.Fatalf("Leave bob: %v", err)
	}

	cases := []struct {
		name          string
		eventID       string
		wantJoinRules bool
	}{
		{"join после приглашения", joinEvent, true},
		{"ban", banID, false},
		{"unban", unbanID, false},
		{"свой leave", leaveID, false},
	}

	for _, tc := range cases {
		keys := authKeys(t, store, roomID, tc.eventID)

		if _, ok := keys["m.room.join_rules\x00"]; ok != tc.wantJoinRules {
			t.Errorf("%s: join_rules в auth_events = %v, ожидали %v (%v)", tc.name, ok, tc.wantJoinRules, keys)
		}

		for _, required := range []string{"m.room.create\x00", "m.room.power_levels\x00"} {
			if keys[required] != 1 {
				t.Errorf("%s: %q в auth_events %d раз, ожидали 1", tc.name, required, keys[required])
			}
		}
	}
}

// authKeys - (type\x00state_key) auth-событий события и число их повторов.
// Повтор события или ключа - сразу ошибка теста.
func authKeys(t *testing.T, store *coretest.MemRoomStore, roomID, eventID string) map[string]int {
	t.Helper()

	event, err := store.EventByID(context.Background(), roomID, eventID)
	if err != nil {
		t.Fatalf("событие %s: %v", eventID, err)
	}

	keys := map[string]int{}
	seen := map[string]bool{}

	for _, id := range event.AuthEvents {
		if seen[id] {
			t.Fatalf("%s: auth-событие %s повторяется: %v", eventID, id, event.AuthEvents)
		}

		seen[id] = true

		authEvent, err := store.EventByID(context.Background(), roomID, id)
		if err != nil {
			t.Fatalf("auth-событие %s: %v", id, err)
		}

		stateKey := ""
		if authEvent.StateKey != nil {
			stateKey = *authEvent.StateKey
		}

		key := authEvent.Type + "\x00" + stateKey
		keys[key]++

		if keys[key] > 1 {
			t.Fatalf("%s: два auth-события ключа %q: %v", eventID, key, event.AuthEvents)
		}
	}

	return keys
}

// memberEventID - текущее m.room.member пользователя в комнате.
func memberEventID(t *testing.T, store *coretest.MemRoomStore, roomID, userID string) string {
	t.Helper()

	events, err := store.StateEvents(context.Background(), roomID)
	if err != nil {
		t.Fatalf("состояние комнаты: %v", err)
	}

	for i := range events {
		if events[i].Type == "m.room.member" && events[i].StateKey != nil && *events[i].StateKey == userID {
			return events[i].EventID
		}
	}

	t.Fatalf("нет m.room.member %s", userID)

	return ""
}
