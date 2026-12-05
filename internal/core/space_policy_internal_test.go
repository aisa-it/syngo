package core

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
)

// TestSpacePolicy — политика пространств: обычные комнаты не ограничены,
// пространство - только создателям из списка, админ в createRoom проходит без
// проверки, а в /upgrade - нет (как user_may_create_room в Synapse); личные
// «Избранное» запрещены по имени (без регистра и пробелов, из name и
// initial_state) и для разрешенных создателей.
func TestSpacePolicy(t *testing.T) {
	t.Parallel()

	admins := map[string]bool{"@admin:test": true}
	isAdmin := func(_ context.Context, userID string) (bool, error) { return admins[userID], nil }

	s := (&RoomService{}).WithSpacePolicy(SpacePolicy{
		AllowedCreators:        []string{"@alice:test"},
		BlockPersonalFavorites: true,
		FavoritesNames:         []string{"Избранное", "Favorites"},
		FavoritesMessage:       "Личное «Избранное» создавать нельзя",
	}, isAdmin)

	space := map[string]any{"type": "m.space"}
	named := func(name string) []StateEventRequest {
		content, _ := json.Marshal(map[string]string{"name": name})

		return []StateEventRequest{{Type: "m.room.name", Content: content}}
	}

	cases := []struct {
		name    string
		req     CreateRoomRequest
		message string // "" - разрешено
	}{
		{"обычная комната - любому", CreateRoomRequest{Creator: "@bob:test", Name: "Избранное"}, ""},
		{"пространство из списка", CreateRoomRequest{Creator: "@alice:test", CreationExtras: space, Name: "Отдел"}, ""},
		{"пространство вне списка", CreateRoomRequest{Creator: "@bob:test", CreationExtras: space}, DefaultSpaceForbiddenMessage},
		{"админ в createRoom", CreateRoomRequest{Creator: "@admin:test", CreationExtras: space, Name: "Избранное"}, ""},
		{"админ в upgrade", CreateRoomRequest{Creator: "@admin:test", CreationExtras: space, upgrade: true}, DefaultSpaceForbiddenMessage},
		{"«Избранное» по name", CreateRoomRequest{Creator: "@alice:test", CreationExtras: space, Name: "  избранное "}, "Личное «Избранное» создавать нельзя"},
		{"Favorites в initial_state", CreateRoomRequest{Creator: "@alice:test", CreationExtras: space, InitialState: named("FAVORITES")}, "Личное «Избранное» создавать нельзя"},
		{"«Избранное» при замене", CreateRoomRequest{Creator: "@alice:test", CreationExtras: space, InitialState: named("Избранное"), upgrade: true}, "Личное «Избранное» создавать нельзя"},
		{"похожее имя", CreateRoomRequest{Creator: "@alice:test", CreationExtras: space, Name: "Избранное отдела"}, ""},
		{"type не m.space", CreateRoomRequest{Creator: "@bob:test", CreationExtras: map[string]any{"type": "org.example.room"}}, ""},
	}

	for _, tc := range cases {
		err := s.checkSpacePolicy(context.Background(), &tc.req)

		var denied *SpacePolicyError

		switch {
		case tc.message == "" && err != nil:
			t.Errorf("%s: неожиданный отказ: %v", tc.name, err)
		case tc.message != "" && (!errors.As(err, &denied) || denied.Message != tc.message):
			t.Errorf("%s: %v, ожидали отказ %q", tc.name, err, tc.message)
		}
	}
}

// TestSpacePolicyInactive — пустая политика ничего не включает; ошибка проверки
// админа не превращается в разрешение.
func TestSpacePolicyInactive(t *testing.T) {
	t.Parallel()

	req := CreateRoomRequest{Creator: "@bob:test", CreationExtras: map[string]any{"type": "m.space"}, Name: "Избранное"}

	s := (&RoomService{}).WithSpacePolicy(SpacePolicy{FavoritesNames: []string{"Избранное"}}, nil)
	if s.spacePolicy != nil || s.checkSpacePolicy(context.Background(), &req) != nil {
		t.Fatal("политика без allowed_creators и без block_personal_favorites не должна ничего ограничивать")
	}

	failing := func(context.Context, string) (bool, error) { return false, errors.New("db down") }

	s = (&RoomService{}).WithSpacePolicy(SpacePolicy{AllowedCreators: []string{"@alice:test"}}, failing)
	if err := s.checkSpacePolicy(context.Background(), &req); err == nil {
		t.Fatal("ошибка проверки админа: ожидали ошибку, а не разрешение")
	}
}
