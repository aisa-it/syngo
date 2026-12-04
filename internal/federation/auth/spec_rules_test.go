package auth_test

import (
	"errors"
	"testing"

	"github.com/aisa-it/syngo/internal/federation/auth"
)

// TestSpecMembershipRules — правила членства по спеке (4.e-4.g), которые раньше
// расходились с Synapse: ban и kick только от joined-отправителя, свой leave
// только из invite/join/knock, kick вышедшего пользователя разрешен, снятие бана
// требует и ban, и kick, knock - только за себя и не из invite.
func TestSpecMembershipRules(t *testing.T) {
	t.Parallel()

	member := func(sender, target, membership string) auth.Event {
		return ev("m.room.member", sender, ptr(target), `{"membership":"`+membership+`"}`, nil)
	}

	withMembers := func(members map[string]string, extra ...auth.Event) auth.State {
		s := stateWith(t, extra...)
		for userID, membership := range members {
			s.Members[userID] = membership
		}

		return s
	}

	// @mod - уровень 100, но уже вышел из комнаты.
	leftAdmin := ev("m.room.power_levels", "@alice:test.local", ptr(""),
		`{"users":{"@alice:test.local":100,"@mod:remote.test":100},"kick":50,"ban":50}`, nil)

	cases := []struct {
		name      string
		state     auth.State
		event     auth.Event
		wantError bool
	}{
		{
			name:      "бан от вышедшего модератора отклонен",
			state:     withMembers(map[string]string{"@mod:remote.test": "leave"}, leftAdmin),
			event:     member("@mod:remote.test", "@carol:test.local", "ban"),
			wantError: true,
		},
		{
			name:      "кик от вышедшего модератора отклонен",
			state:     withMembers(map[string]string{"@mod:remote.test": "leave"}, leftAdmin),
			event:     member("@mod:remote.test", "@carol:test.local", "leave"),
			wantError: true,
		},
		{
			name:      "снятие бана от вышедшего модератора отклонено",
			state:     withMembers(map[string]string{"@mod:remote.test": "leave", "@bob:remote.test": "ban"}, leftAdmin),
			event:     member("@mod:remote.test", "@bob:remote.test", "leave"),
			wantError: true,
		},
		{
			name:      "бан от участника комнаты с уровнем разрешен",
			state:     stateWith(t),
			event:     member("@alice:test.local", "@carol:test.local", "ban"),
			wantError: false,
		},
		{
			name:      "свой leave без членства отклонен",
			state:     stateWith(t),
			event:     member("@bob:remote.test", "@bob:remote.test", "leave"),
			wantError: true,
		},
		{
			name:      "свой leave из leave отклонен",
			state:     withMembers(map[string]string{"@bob:remote.test": "leave"}),
			event:     member("@bob:remote.test", "@bob:remote.test", "leave"),
			wantError: true,
		},
		{
			name:      "свой leave из knock разрешен",
			state:     withMembers(map[string]string{"@bob:remote.test": "knock"}),
			event:     member("@bob:remote.test", "@bob:remote.test", "leave"),
			wantError: false,
		},
		{
			name:      "кик вышедшего пользователя разрешен",
			state:     withMembers(map[string]string{"@bob:remote.test": "leave"}),
			event:     member("@alice:test.local", "@bob:remote.test", "leave"),
			wantError: false,
		},
		{
			name: "снятие бана без kick-уровня отклонено",
			state: withMembers(map[string]string{"@bob:remote.test": "ban"},
				ev("m.room.power_levels", "@alice:test.local", ptr(""),
					`{"users":{"@alice:test.local":100,"@carol:test.local":50},"kick":75,"ban":50}`, nil)),
			event:     member("@carol:test.local", "@bob:remote.test", "leave"),
			wantError: true,
		},
		{
			name:      "knock за другого пользователя отклонен",
			state:     func() auth.State { s := stateWith(t); s.JoinRules = "knock"; return s }(),
			event:     member("@carol:test.local", "@bob:remote.test", "knock"),
			wantError: true,
		},
		{
			name: "knock приглашенного отклонен",
			state: func() auth.State {
				s := withMembers(map[string]string{"@bob:remote.test": "invite"})
				s.JoinRules = "knock"

				return s
			}(),
			event:     member("@bob:remote.test", "@bob:remote.test", "knock"),
			wantError: true,
		},
		{
			name:      "knock за себя разрешен",
			state:     func() auth.State { s := stateWith(t); s.JoinRules = "knock"; return s }(),
			event:     member("@bob:remote.test", "@bob:remote.test", "knock"),
			wantError: false,
		},
	}

	for _, tc := range cases {
		err := auth.Check(tc.event, tc.state)
		if tc.wantError && !errors.Is(err, auth.ErrUnauthorized) {
			t.Errorf("%s: ожидали отказ, получили %v", tc.name, err)
		}

		if !tc.wantError && err != nil {
			t.Errorf("%s: неожиданный отказ: %v", tc.name, err)
		}
	}
}

// TestStateKeyOwnedByUser — state_key, начинающийся с «@», меняет только сам
// этот пользователь (спека, правило 8).
func TestStateKeyOwnedByUser(t *testing.T) {
	t.Parallel()

	state := stateWith(t, ev("m.room.power_levels", "@alice:test.local", ptr(""),
		`{"users":{"@alice:test.local":100},"events":{"org.matrix.msc3401.call.member":0}}`, nil))

	foreign := ev("org.matrix.msc3401.call.member", "@carol:test.local", ptr("@alice:test.local"), `{}`, nil)
	if err := auth.Check(foreign, state); !errors.Is(err, auth.ErrUnauthorized) {
		t.Fatalf("чужое @-состояние принято: %v", err)
	}

	own := ev("org.matrix.msc3401.call.member", "@carol:test.local", ptr("@carol:test.local"), `{}`, nil)
	if err := auth.Check(own, state); err != nil {
		t.Fatalf("свое @-состояние отклонено: %v", err)
	}

	plain := ev("org.matrix.msc3401.call.member", "@carol:test.local", ptr("_@alice:test.local_dev"), `{}`, nil)
	if err := auth.Check(plain, state); err != nil {
		t.Fatalf("state_key без ведущего @ отклонен: %v", err)
	}
}

// TestPowerLevelsCannotTouchHigherLevels — модератор не понижает и не удаляет
// значения выше своего уровня: записи events, notifications и скаляры (спека
// 9.v-vi, Synapse _check_power_levels).
func TestPowerLevelsCannotTouchHigherLevels(t *testing.T) {
	t.Parallel()

	const current = `{"users":{"@alice:test.local":100,"@carol:test.local":50},` +
		`"events":{"m.room.power_levels":50,"m.room.tombstone":100,"m.room.name":50},` +
		`"notifications":{"room":100},"ban":100,"kick":50,"state_default":50}`

	state := stateWith(t, ev("m.room.power_levels", "@alice:test.local", ptr(""), current, nil))

	cases := []struct {
		name      string
		content   string
		wantError bool
	}{
		{
			name: "без изменений - разрешено",
			content: `{"users":{"@alice:test.local":100,"@carol:test.local":50},` +
				`"events":{"m.room.power_levels":50,"m.room.tombstone":100,"m.room.name":50},` +
				`"notifications":{"room":100},"ban":100,"kick":50,"state_default":50}`,
		},
		{
			name: "понижение своего уровня events - разрешено",
			content: `{"users":{"@alice:test.local":100,"@carol:test.local":50},` +
				`"events":{"m.room.power_levels":50,"m.room.tombstone":100,"m.room.name":0},` +
				`"notifications":{"room":100},"ban":100,"kick":50,"state_default":50}`,
		},
		{
			name: "понижение events выше своего уровня",
			content: `{"users":{"@alice:test.local":100,"@carol:test.local":50},` +
				`"events":{"m.room.power_levels":50,"m.room.tombstone":50,"m.room.name":50},` +
				`"notifications":{"room":100},"ban":100,"kick":50,"state_default":50}`,
			wantError: true,
		},
		{
			name: "удаление events выше своего уровня",
			content: `{"users":{"@alice:test.local":100,"@carol:test.local":50},` +
				`"events":{"m.room.power_levels":50,"m.room.name":50},` +
				`"notifications":{"room":100},"ban":100,"kick":50,"state_default":50}`,
			wantError: true,
		},
		{
			name: "удаление скаляра выше своего уровня",
			content: `{"users":{"@alice:test.local":100,"@carol:test.local":50},` +
				`"events":{"m.room.power_levels":50,"m.room.tombstone":100,"m.room.name":50},` +
				`"notifications":{"room":100},"kick":50,"state_default":50}`,
			wantError: true,
		},
		{
			name: "понижение notifications выше своего уровня",
			content: `{"users":{"@alice:test.local":100,"@carol:test.local":50},` +
				`"events":{"m.room.power_levels":50,"m.room.tombstone":100,"m.room.name":50},` +
				`"notifications":{"room":0},"ban":100,"kick":50,"state_default":50}`,
			wantError: true,
		},
		{
			name: "строка в events",
			content: `{"users":{"@alice:test.local":100,"@carol:test.local":50},` +
				`"events":{"m.room.power_levels":50,"m.room.tombstone":100,"m.room.name":"50"},` +
				`"notifications":{"room":100},"ban":100,"kick":50,"state_default":50}`,
			wantError: true,
		},
		{
			name: "строка в users",
			content: `{"users":{"@alice:test.local":100,"@carol:test.local":"50"},` +
				`"events":{"m.room.power_levels":50,"m.room.tombstone":100,"m.room.name":50},` +
				`"notifications":{"room":100},"ban":100,"kick":50,"state_default":50}`,
			wantError: true,
		},
	}

	for _, tc := range cases {
		event := ev("m.room.power_levels", "@carol:test.local", ptr(""), tc.content, nil)

		err := auth.Check(event, state)
		if tc.wantError && err == nil {
			t.Errorf("%s: ожидали отказ", tc.name)
		}

		if !tc.wantError && err != nil {
			t.Errorf("%s: неожиданный отказ: %v", tc.name, err)
		}
	}
}

// TestValidateAuthEventsDuplicateKey — два auth-события с одной парой (type,
// state_key) отвергаются (спека 2.a): иначе отправитель ссылается на старые
// power_levels рядом с текущими.
func TestValidateAuthEventsDuplicateKey(t *testing.T) {
	t.Parallel()

	create := ev("m.room.create", "@alice:test.local", ptr(""), `{"creator":"@alice:test.local","room_version":"10"}`, nil)
	create.EventID = "$create"

	oldLevels := ev("m.room.power_levels", "@alice:test.local", ptr(""), `{"users":{"@bob:remote.test":100}}`, nil)
	oldLevels.EventID = "$pl-old"

	newLevels := ev("m.room.power_levels", "@alice:test.local", ptr(""), `{"users":{"@alice:test.local":100}}`, nil)
	newLevels.EventID = "$pl-new"

	member := ev("m.room.member", "@bob:remote.test", ptr("@bob:remote.test"), `{"membership":"join"}`, nil)
	member.EventID = "$bob"

	message := ev("m.room.message", "@bob:remote.test", nil, `{"body":"x"}`, nil)

	err := auth.ValidateAuthEvents(message, []auth.Event{create, newLevels, oldLevels, member})
	if !errors.Is(err, auth.ErrUnauthorized) {
		t.Fatalf("два power_levels в auth_events приняты: %v", err)
	}

	if err := auth.ValidateAuthEvents(message, []auth.Event{create, newLevels, member}); err != nil {
		t.Fatalf("корректные auth_events отклонены: %v", err)
	}
}

// TestValidateAuthEventsUnexpectedKey — в auth_events только ключи алгоритма
// выбора (спека 2.b, Synapse auth_types_for_event): join_rules - для join,
// invite и knock, членство - отправителя, цели и авторизующего restricted join.
func TestValidateAuthEventsUnexpectedKey(t *testing.T) {
	t.Parallel()

	withID := func(event auth.Event, id string) auth.Event {
		event.EventID = id

		return event
	}

	create := withID(ev("m.room.create", "@alice:test.local", ptr(""), `{"creator":"@alice:test.local","room_version":"10"}`, nil), "$create")
	levels := withID(ev("m.room.power_levels", "@alice:test.local", ptr(""), `{"users":{"@alice:test.local":100}}`, nil), "$pl")
	rules := withID(ev("m.room.join_rules", "@alice:test.local", ptr(""), `{"join_rule":"restricted"}`, nil), "$jr")
	alice := withID(ev("m.room.member", "@alice:test.local", ptr("@alice:test.local"), `{"membership":"join"}`, nil), "$alice")
	bob := withID(ev("m.room.member", "@bob:remote.test", ptr("@bob:remote.test"), `{"membership":"join"}`, nil), "$bob")
	carol := withID(ev("m.room.member", "@carol:test.local", ptr("@carol:test.local"), `{"membership":"join"}`, nil), "$carol")

	member := func(sender, target, content string) auth.Event {
		return ev("m.room.member", sender, ptr(target), content, nil)
	}

	cases := []struct {
		name      string
		event     auth.Event
		auth      []auth.Event
		wantError bool
	}{
		{
			name:  "join_rules в своем join - ожидаемый ключ",
			event: member("@bob:remote.test", "@bob:remote.test", `{"membership":"join"}`),
			auth:  []auth.Event{create, levels, rules, bob},
		},
		{
			name:      "join_rules в своем leave - отказ",
			event:     member("@bob:remote.test", "@bob:remote.test", `{"membership":"leave"}`),
			auth:      []auth.Event{create, levels, rules, bob},
			wantError: true,
		},
		{
			name:      "join_rules в ban - отказ",
			event:     member("@alice:test.local", "@bob:remote.test", `{"membership":"ban"}`),
			auth:      []auth.Event{create, levels, rules, alice, bob},
			wantError: true,
		},
		{
			name:  "ban без join_rules - ожидаемые ключи",
			event: member("@alice:test.local", "@bob:remote.test", `{"membership":"ban"}`),
			auth:  []auth.Event{create, levels, alice, bob},
		},
		{
			name:      "членство постороннего в сообщении - отказ",
			event:     ev("m.room.message", "@bob:remote.test", nil, `{"body":"x"}`, nil),
			auth:      []auth.Event{create, levels, bob, carol},
			wantError: true,
		},
		{
			name: "членство авторизующего restricted join - ожидаемый ключ",
			event: member("@bob:remote.test", "@bob:remote.test",
				`{"membership":"join","join_authorised_via_users_server":"@carol:test.local"}`),
			auth: []auth.Event{create, levels, rules, carol},
		},
	}

	for _, tc := range cases {
		err := auth.ValidateAuthEvents(tc.event, tc.auth)
		if tc.wantError && !errors.Is(err, auth.ErrUnauthorized) {
			t.Errorf("%s: ожидали отказ, получили %v", tc.name, err)
		}

		if !tc.wantError && err != nil {
			t.Errorf("%s: неожиданный отказ: %v", tc.name, err)
		}
	}
}
