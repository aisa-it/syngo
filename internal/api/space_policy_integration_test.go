//go:build integration

package api

import (
	"encoding/json"
	"net/http"
	"net/url"
	"strings"
	"testing"

	"github.com/aisa-it/syngo/internal/config"
)

// TestSpacePolicy — политика создания пространств (замена модуля Synapse
// space_policy.SpaceCreationPolicy) через Client-Server API:
//   - пространство создает только пользователь из allowed_creators, остальным -
//     403 M_FORBIDDEN с текстом из конфига; обычные комнаты - всем;
//   - личное «Избранное» запрещено по имени и разрешенным создателям;
//   - админ сервера создает пространство в обход политики (как в Synapse), но
//     не заменяет его через /upgrade, если его нет в списке;
//   - замена пространства (/upgrade) проходит политику, как createRoom.
func TestSpacePolicy(t *testing.T) {
	srv := newIntegrationServerWithConfig(t, nil, func(c *config.Config) {
		c.SpacePolicy = config.SpacePolicy{
			AllowedCreators:        []string{"@spalice:test.local"},
			BlockPersonalFavorites: true,
			FavoritesNames:         []string{"Избранное", "Favorites"},
			ForbiddenMessage:       "Пространства создают только назначенные сотрудники",
			FavoritesMessage:       "Личное «Избранное» создавать нельзя",
		}
	})
	e := &clientEnv{t: t, server: srv}

	alice := registerHTTP(t, srv, "spalice", "A")
	bob := registerHTTP(t, srv, "spbob", "B")
	admin := registerHTTP(t, srv, "spadmin", "C")
	bobID, adminID := e.userID(bob), e.userID(admin)

	if _, err := srv.db.Pool().Exec(t.Context(), `UPDATE users SET is_admin = true WHERE user_id = $1`, adminID); err != nil {
		t.Fatalf("admin: %v", err)
	}

	denied := func(token, body, message string) {
		t.Helper()

		rec := do(t, srv, http.MethodPost, "/_matrix/client/v3/createRoom", body, token)

		var resp struct {
			Errcode string `json:"errcode"`
			Error   string `json:"error"`
		}

		_ = json.Unmarshal(rec.Body.Bytes(), &resp)

		if rec.Code != http.StatusForbidden || resp.Errcode != "M_FORBIDDEN" || resp.Error != message {
			t.Fatalf("createRoom %s: %d %s, ожидали 403 M_FORBIDDEN %q", body, rec.Code, rec.Body.String(), message)
		}
	}

	// Разрешенный создатель - пространство; остальные - отказ с текстом из конфига.
	space := e.createRoom(alice, `{"name":"Отдел разработки","creation_content":{"type":"m.space"},"preset":"private_chat"}`)
	denied(bob, `{"name":"Свое","creation_content":{"type":"m.space"}}`, "Пространства создают только назначенные сотрудники")

	// Обычные комнаты - без ограничений, и с именем «Избранное» тоже.
	e.createRoom(bob, `{"name":"Избранное","preset":"private_chat"}`)

	// Личное «Избранное» - отказ и разрешенному создателю, имя и в initial_state.
	denied(alice, `{"name":" избранное ","creation_content":{"type":"m.space"}}`, "Личное «Избранное» создавать нельзя")
	denied(alice, `{"creation_content":{"type":"m.space"},"initial_state":[{"type":"m.room.name","state_key":"","content":{"name":"FAVORITES"}}]}`,
		"Личное «Избранное» создавать нельзя")

	// Админ сервера создает пространство в обход политики (Synapse не зовет для
	// админов user_may_create_room в createRoom).
	adminSpace := e.createRoom(admin, `{"name":"Избранное","creation_content":{"type":"m.space"}}`)

	// Замена пространства проходит политику, и для админа тоже.
	rec := do(t, srv, http.MethodPost, e.path(adminSpace, "/upgrade"), `{"new_version":"11"}`, admin)
	if rec.Code != http.StatusForbidden || !strings.Contains(rec.Body.String(), "M_FORBIDDEN") {
		t.Fatalf("upgrade пространства админом вне списка: %d %s", rec.Code, rec.Body.String())
	}

	// bob с уровнем 100 в пространстве alice не может его заменить: он вне списка.
	e.membership(alice, space, "invite", bobID, http.StatusOK)
	e.membership(bob, space, "join", "", http.StatusOK)

	var levels map[string]any

	_ = json.Unmarshal(e.call(alice, http.MethodGet, e.path(space, "/state/m.room.power_levels/"), "", http.StatusOK), &levels)
	users, _ := levels["users"].(map[string]any)
	users[bobID] = 100
	raw, _ := json.Marshal(levels)
	e.call(alice, http.MethodPut, e.path(space, "/state/m.room.power_levels/"), string(raw), http.StatusOK)

	rec = do(t, srv, http.MethodPost, e.path(space, "/upgrade"), `{"new_version":"11"}`, bob)
	if rec.Code != http.StatusForbidden || !strings.Contains(rec.Body.String(), "Пространства создают только назначенные сотрудники") {
		t.Fatalf("upgrade пространства bob: %d %s", rec.Code, rec.Body.String())
	}

	// alice (в списке) заменяет пространство: замена - тоже пространство.
	var upgraded struct {
		ReplacementRoom string `json:"replacement_room"`
	}

	_ = json.Unmarshal(e.call(alice, http.MethodPost, e.path(space, "/upgrade"), `{"new_version":"11"}`, http.StatusOK), &upgraded)

	var create struct {
		Type string `json:"type"`
	}

	_ = json.Unmarshal(e.call(alice, http.MethodGet, "/_matrix/client/v3/rooms/"+url.PathEscape(upgraded.ReplacementRoom)+"/state/m.room.create/", "",
		http.StatusOK), &create)
	if create.Type != "m.space" {
		t.Fatalf("замена пространства - не пространство: %+v", create)
	}
}

// TestSpacePolicyDisabled — без space_policy пространства создают все.
func TestSpacePolicyDisabled(t *testing.T) {
	e := &clientEnv{t: t, server: newIntegrationServer(t)}
	bob := registerHTTP(t, e.server, "spfree", "B")

	e.createRoom(bob, `{"name":"Избранное","creation_content":{"type":"m.space"}}`)
}
