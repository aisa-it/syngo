package api

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/aisa-it/syngo/internal/build"
	"github.com/aisa-it/syngo/internal/core"
	"github.com/aisa-it/syngo/internal/store"
)

// Synapse-совместимый Admin API (/_synapse/admin): инструменты администрирования
// Synapse (synapse-admin, скрипты) работают с syngo как есть. Форматы, коды и
// проверки - как в Synapse 1.165 (synapse/rest/admin). Доступ - access token
// пользователя с флагом админа (как в Synapse); выключается admin.synapse_api.
// Изменяющие запросы пишутся в admin_audit от имени админа.

const errNotServerAdmin = "You are not a server admin"

// requireSynapseAdmin - запрос от админа сервера (assert_requester_is_admin).
func (s *Server) requireSynapseAdmin(next http.Handler) http.Handler {
	return s.requireAuth(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !s.cfg.Admin.SynapseAPI {
			writeMatrixError(w, http.StatusNotFound, ErrCodeUnrecognized, "Unrecognized request")

			return
		}

		session, _ := sessionFrom(r.Context())

		user, err := s.auth.UserByID(r.Context(), session.UserID)
		if err != nil || !user.IsAdmin {
			writeMatrixError(w, http.StatusForbidden, ErrCodeForbidden, errNotServerAdmin)

			return
		}

		next.ServeHTTP(w, r)
	}))
}

// registerSynapseAdminRoutes - маршруты /_synapse/admin (кроме shared-secret
// регистрации /v1/register: она без токена и регистрируется отдельно).
func (s *Server) registerSynapseAdminRoutes(r chi.Router) {
	if s.db == nil {
		return
	}

	r.Group(func(r chi.Router) {
		r.Use(s.requireSynapseAdmin)

		const v1, v2 = "/_synapse/admin/v1", "/_synapse/admin/v2"

		r.Get(v1+"/server_version", s.handleSynapseServerVersion)

		r.Get(v2+"/users", s.handleSynapseUsers(false))
		r.Get("/_synapse/admin/v3/users", s.handleSynapseUsers(true))
		r.Get(v2+"/users/{userId}", s.handleSynapseUser)
		r.Put(v2+"/users/{userId}", s.handleSynapsePutUser)
		r.Post(v1+"/deactivate/{userId}", s.handleSynapseDeactivate)
		r.Post(v1+"/users/{userId}/login", s.handleSynapseLoginAs)
		r.Get(v1+"/users/{userId}/joined_rooms", s.handleSynapseJoinedRooms)
		r.Get(v2+"/users/{userId}/devices", s.handleSynapseDevices)
		r.Post(v2+"/users/{userId}/devices", s.handleSynapseCreateDevice)
		r.Post(v2+"/users/{userId}/delete_devices", s.handleSynapseDeleteDevices)
		r.Get(v2+"/users/{userId}/devices/{deviceId}", s.handleSynapseDevice)
		r.Put(v2+"/users/{userId}/devices/{deviceId}", s.handleSynapseUpdateDevice)
		r.Delete(v2+"/users/{userId}/devices/{deviceId}", s.handleSynapseDeleteDevice)
		r.Get(v1+"/users/{userId}/override_ratelimit", s.handleSynapseGetRatelimit)
		r.Post(v1+"/users/{userId}/override_ratelimit", s.handleSynapseSetRatelimit)
		r.Delete(v1+"/users/{userId}/override_ratelimit", s.handleSynapseDeleteRatelimit)
		r.Post(v1+"/users/{userId}/shadow_ban", s.handleSynapseShadowBan(true))
		r.Delete(v1+"/users/{userId}/shadow_ban", s.handleSynapseShadowBan(false))

		s.registerSynapseAdminRoomRoutes(r, v1, v2)
		s.registerSynapseAdminMediaRoutes(r, v1)
		s.registerSynapseAdminUIRoutes(r, v1)
	})
}

// handleSynapseServerVersion - GET /v1/server_version: версия syngo (по ней
// инструменты Synapse определяют возможности; база - Synapse 1.165).
func (s *Server) handleSynapseServerVersion(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"server_version": build.Semver()})
}

// adminActor - user_id админа, который делает запрос.
func adminActor(r *http.Request) string {
	session, _ := sessionFrom(r.Context())

	return session.UserID
}

// localUserParam - {userId} пути: только локальные пользователи (иначе 400 с
// текстом msg, как в Synapse).
func (s *Server) localUserParam(w http.ResponseWriter, r *http.Request, msg string) (string, bool) {
	userID := pathParamValue(r, "userId")
	if !strings.HasPrefix(userID, "@") || !strings.HasSuffix(userID, ":"+s.cfg.Matrix.ServerName) {
		writeMatrixError(w, http.StatusBadRequest, ErrCodeUnknown, msg)

		return "", false
	}

	return userID, true
}

// existingLocalUser - локальный пользователь, который есть (404 notFound).
func (s *Server) existingLocalUser(w http.ResponseWriter, r *http.Request, badMsg, notFound string) (string, bool) {
	userID, ok := s.localUserParam(w, r, badMsg)
	if !ok {
		return "", false
	}

	if _, err := s.auth.UserByID(r.Context(), userID); err != nil {
		if errors.Is(err, core.ErrNotFound) {
			writeMatrixError(w, http.StatusNotFound, ErrCodeNotFound, notFound)
		} else {
			s.writeSynapseAdminError(w, err)
		}

		return "", false
	}

	return userID, true
}

// writeSynapseAdminError - ошибка сервиса в ответ Admin API.
func (s *Server) writeSynapseAdminError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, core.ErrConflict):
		writeMatrixError(w, http.StatusConflict, ErrCodeUnknown, "External id is already in use.")
	case errors.Is(err, core.ErrLastAdmin):
		writeMatrixError(w, http.StatusForbidden, ErrCodeForbidden, "Cannot remove the last admin")
	default:
		s.writeRoomError(w, err)
	}
}

// authStore - хранилище учетных записей (создание пользователя, устройства).
func (s *Server) authStore() *store.AuthStore {
	return store.NewAuthStore(s.db)
}

// audit пишет изменяющее действие Admin API в admin_audit (сбой - в лог).
func (s *Server) audit(r *http.Request, action, target string, details map[string]any) {
	if details == nil {
		details = map[string]any{}
	}

	details["api"] = "synapse"

	if err := s.admin.RecordAudit(r.Context(), adminActor(r), action, target, details); err != nil {
		s.log.WarnContext(r.Context(), "api: synapse admin audit failed", "action", action, "target", target, "error", err)
	}
}

// queryInt - целый неотрицательный query-параметр (как parse_integer Synapse).
func queryInt(w http.ResponseWriter, r *http.Request, name string, def int64) (int64, bool) {
	raw := r.URL.Query().Get(name)
	if raw == "" {
		return def, true
	}

	value, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || value < 0 {
		writeMatrixError(w, http.StatusBadRequest, ErrCodeInvalidParam, "Query parameter \""+name+"\" must be a positive integer.")

		return 0, false
	}

	return value, true
}

// queryBool - логический query-параметр (true/false), nil - не задан.
func queryBool(w http.ResponseWriter, r *http.Request, name string) (*bool, bool) {
	switch r.URL.Query().Get(name) {
	case "":
		return nil, true
	case "true":
		value := true

		return &value, true
	case "false":
		value := false

		return &value, true
	}

	writeMatrixError(w, http.StatusBadRequest, ErrCodeInvalidParam, "Boolean query parameter \""+name+"\" must be one of ['true', 'false']")

	return nil, false
}

// queryDir - направление dir (f по умолчанию, b - назад).
func queryDir(w http.ResponseWriter, r *http.Request) (backwards, ok bool) {
	switch r.URL.Query().Get("dir") {
	case "", "f":
		return false, true
	case "b":
		return true, true
	}

	writeMatrixError(w, http.StatusBadRequest, ErrCodeInvalidParam, "Unknown direction: "+r.URL.Query().Get("dir"))

	return false, false
}

// queryEnum - строковый параметр из допустимых значений.
func queryEnum(w http.ResponseWriter, r *http.Request, def string, allowed map[string]string) (string, bool) {
	value := r.URL.Query().Get("order_by")
	if value == "" {
		return def, true
	}

	if _, ok := allowed[value]; !ok {
		writeMatrixError(w, http.StatusBadRequest, ErrCodeInvalidParam, "Query parameter \"order_by\" must be one of the allowed values")

		return "", false
	}

	return value, true
}

// synapseUserOrders - order_by списка пользователей (UserSortOrder Synapse).
var synapseUserOrders = map[string]string{
	"name": "", "displayname": "", "guest": "", "admin": "", "deactivated": "", "user_type": "",
	"avatar_url": "", "shadow_banned": "", "creation_ts": "", "last_seen_ts": "", "locked": "",
}

func nullString(value string) any {
	if value == "" {
		return nil
	}

	return value
}

func nullInt(value int64) any {
	if value == 0 {
		return nil
	}

	return value
}

// handleSynapseUsers - GET /v2/users (v3: deactivated фильтрует в обе стороны).
func (s *Server) handleSynapseUsers(v3 bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		from, ok := queryInt(w, r, "from", 0)
		if !ok {
			return
		}

		limit, ok := queryInt(w, r, "limit", 100)
		if !ok {
			return
		}

		deactivated, ok := queryBool(w, r, "deactivated")
		if !ok {
			return
		}

		// v2: deactivated=true - все, иначе только активные; v3 - фильтр как есть.
		if !v3 {
			if deactivated != nil && *deactivated {
				deactivated = nil
			} else {
				active := false
				deactivated = &active
			}
		}

		admins, ok := queryBool(w, r, "admins")
		if !ok {
			return
		}

		if _, ok := queryBool(w, r, "guests"); !ok {
			return
		}

		orderBy, ok := queryEnum(w, r, "name", synapseUserOrders)
		if !ok {
			return
		}

		backwards, ok := queryDir(w, r)
		if !ok {
			return
		}

		users, total, err := s.db.SynapseAdminUsers(r.Context(), core.AdminUserFilter{
			From: int(from), Limit: int(limit), UserID: r.URL.Query().Get("user_id"), Name: r.URL.Query().Get("name"),
			Deactivated: deactivated, Admins: admins, OrderBy: orderBy, Backwards: backwards,
		})
		if err != nil {
			s.writeSynapseAdminError(w, err)

			return
		}

		out := make([]map[string]any, 0, len(users))
		for i := range users {
			u := &users[i]
			out = append(out, map[string]any{
				"name": u.UserID, "user_type": nullString(u.UserType), "is_guest": false, "admin": u.Admin,
				"deactivated": u.Deactivated, "shadow_banned": u.ShadowBanned, "displayname": nullString(u.DisplayName),
				"avatar_url": nullString(u.AvatarURL), "creation_ts": u.CreationTS * 1000, "erased": u.Erased,
				"last_seen_ts": nullInt(u.LastSeenTS), "locked": false,
			})
		}

		resp := map[string]any{"users": out, "total": total}
		if int(from+limit) < total {
			resp["next_token"] = strconv.Itoa(int(from) + len(users))
		}

		writeJSON(w, http.StatusOK, resp)
	}
}

// synapseUserView - пользователь в формате get_user Synapse.
func synapseUserView(u core.AdminUserInfo) map[string]any {
	threepids := u.Threepids
	if threepids == nil {
		threepids = []core.Threepid{}
	}

	externalIDs := u.ExternalIDs
	if externalIDs == nil {
		externalIDs = []core.ExternalID{}
	}

	return map[string]any{
		"name": u.UserID, "admin": u.Admin, "deactivated": u.Deactivated, "locked": false,
		"shadow_banned": u.ShadowBanned, "creation_ts": u.CreationTS, "appservice_id": nil,
		"consent_server_notice_sent": nil, "consent_version": nil, "consent_ts": nil,
		"user_type": nullString(u.UserType), "is_guest": false, "suspended": false,
		"displayname": nullString(u.DisplayName), "avatar_url": nullString(u.AvatarURL),
		"threepids": threepids, "external_ids": externalIDs, "erased": u.Erased, "last_seen_ts": nullInt(u.LastSeenTS),
	}
}

// handleSynapseUser - GET /v2/users/{userId}.
func (s *Server) handleSynapseUser(w http.ResponseWriter, r *http.Request) {
	userID, ok := s.localUserParam(w, r, "Can only look up local users")
	if !ok {
		return
	}

	user, err := s.db.SynapseAdminUser(r.Context(), userID)
	if errors.Is(err, core.ErrNotFound) {
		writeMatrixError(w, http.StatusNotFound, ErrCodeNotFound, "User not found")

		return
	}

	if err != nil {
		s.writeSynapseAdminError(w, err)

		return
	}

	writeJSON(w, http.StatusOK, synapseUserView(user))
}

// putUserBody - тело PUT /v2/users/{userId}: поле указано - меняется.
type putUserBody struct {
	raw map[string]json.RawMessage
}

func (b putUserBody) has(key string) bool {
	_, ok := b.raw[key]

	return ok
}

// boolField - логическое поле (по умолчанию def); не bool - ошибка.
func (b putUserBody) boolField(key string, def bool) (value, ok bool) {
	raw, present := b.raw[key]
	if !present {
		return def, true
	}

	if json.Unmarshal(raw, &value) != nil {
		return false, false
	}

	return value, true
}

// stringField - строковое поле (null - "").
func (b putUserBody) stringField(key string) (string, bool) {
	value, ok := b.raw[key]
	if !ok || string(value) == "null" {
		return "", true
	}

	var out string
	if json.Unmarshal(value, &out) != nil {
		return "", false
	}

	return out, true
}

// synapseUserTypes - user_type, которые знает Synapse (bot, support).
var synapseUserTypes = map[string]bool{"bot": true, "support": true}

// handleSynapsePutUser - PUT /v2/users/{userId}: создать (201) или изменить (200).
func (s *Server) handleSynapsePutUser(w http.ResponseWriter, r *http.Request) {
	userID, ok := s.localUserParam(w, r, "This endpoint can only be used with local users")
	if !ok {
		return
	}

	var body putUserBody
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxRoomsBodySize)).Decode(&body.raw); err != nil || body.raw == nil {
		writeMatrixError(w, http.StatusBadRequest, ErrCodeNotJSON, "Content not JSON.")

		return
	}

	req, ok := s.parsePutUser(w, body)
	if !ok {
		return
	}

	existing, err := s.db.SynapseAdminUser(r.Context(), userID)

	switch {
	case errors.Is(err, core.ErrNotFound):
		if err := s.createSynapseUser(r, userID, body, req); err != nil {
			s.writeSynapseAdminError(w, err)

			return
		}

		s.audit(r, "create_user", userID, map[string]any{"admin": req.admin})
		s.respondSynapseUser(w, r, userID, http.StatusCreated)
	case err != nil:
		s.writeSynapseAdminError(w, err)
	default:
		if body.has("admin") && !req.admin && existing.Admin && userID == adminActor(r) {
			writeMatrixError(w, http.StatusBadRequest, ErrCodeUnknown, "You may not demote yourself.")

			return
		}

		if err := s.modifySynapseUser(r, existing, body, req); err != nil {
			s.writeSynapseAdminError(w, err)

			return
		}

		s.audit(r, "modify_user", userID, map[string]any{"fields": fieldNames(body)})
		s.respondSynapseUser(w, r, userID, http.StatusOK)
	}
}

// putUserRequest - проверенные поля PUT /v2/users.
type putUserRequest struct {
	admin, deactivated, logoutDevices bool
	password                          *string
	displayName, avatarURL            string
	userType                          string
	threepids                         []core.Threepid
	externalIDs                       []core.ExternalID
}

// parsePutUser проверяет тело как Synapse (типы полей, user_type, пароль до 512).
func (s *Server) parsePutUser(w http.ResponseWriter, body putUserBody) (putUserRequest, bool) {
	var req putUserRequest

	bad := func(msg string) (putUserRequest, bool) {
		writeMatrixError(w, http.StatusBadRequest, ErrCodeBadJSON, msg)

		return putUserRequest{}, false
	}

	var ok bool

	if req.admin, ok = body.boolField("admin", false); !ok {
		return bad("Param 'admin' must be a boolean, if given")
	}

	if req.logoutDevices, ok = body.boolField("logout_devices", true); !ok {
		return bad("'logout_devices' parameter is not of type boolean")
	}

	if req.deactivated, ok = body.boolField("deactivated", false); !ok {
		return bad("'deactivated' parameter is not of type boolean")
	}

	locked, ok := body.boolField("locked", false)
	if !ok {
		return bad("'locked' parameter is not of type boolean")
	}

	if locked {
		if req.deactivated {
			return bad("An user can't be deactivated and locked")
		}

		// Блокировки (locked) в syngo нет: учетки locked переносятся
		// деактивированными; новую блокировку ставить нечем.
		return bad("Locking users is not supported, deactivate the user instead")
	}

	if body.has("password") {
		password, ok := body.stringField("password")
		if !ok || len(password) > 512 || password == "" {
			return bad("Invalid password")
		}

		req.password = &password
	}

	if req.displayName, ok = body.stringField("displayname"); !ok {
		return bad("Invalid displayname")
	}

	if req.avatarURL, ok = body.stringField("avatar_url"); !ok {
		return bad("Invalid avatar_url")
	}

	if req.userType, ok = body.stringField("user_type"); !ok || (req.userType != "" && !synapseUserTypes[req.userType]) {
		return bad("Invalid user type")
	}

	if raw, present := body.raw["threepids"]; present && string(raw) != "null" {
		if json.Unmarshal(raw, &req.threepids) != nil {
			return bad("Invalid threepids")
		}

		for _, tp := range req.threepids {
			if tp.Medium == "" || tp.Address == "" {
				return bad("Missing params: ['medium', 'address']")
			}
		}

		if req.threepids == nil {
			req.threepids = []core.Threepid{}
		}
	}

	if raw, present := body.raw["external_ids"]; present && string(raw) != "null" {
		if json.Unmarshal(raw, &req.externalIDs) != nil {
			return bad("Invalid external_ids")
		}

		for _, id := range req.externalIDs {
			if id.AuthProvider == "" || id.ExternalID == "" {
				return bad("Missing params: ['auth_provider', 'external_id']")
			}
		}

		if req.externalIDs == nil {
			req.externalIDs = []core.ExternalID{}
		}
	}

	return req, true
}

func fieldNames(body putUserBody) []string {
	names := make([]string, 0, len(body.raw))
	for key := range body.raw {
		if key != "password" {
			names = append(names, key)
		}
	}

	return names
}

// createSynapseUser - новый пользователь (register_user by_admin).
func (s *Server) createSynapseUser(r *http.Request, userID string, body putUserBody, req putUserRequest) error {
	ctx := r.Context()

	hash := ""

	if req.password != nil {
		var err error
		if hash, err = s.auth.HashAdminPassword(*req.password); err != nil {
			return err
		}
	}

	localpart := strings.TrimPrefix(strings.TrimSuffix(userID, ":"+s.cfg.Matrix.ServerName), "@")

	displayName := req.displayName
	if !body.has("displayname") || displayName == "" {
		displayName = localpart
	}

	if _, err := s.authStore().CreateUser(ctx, core.User{
		UserID: userID, Localpart: localpart, PasswordHash: hash, DisplayName: displayName,
		AvatarURL: req.avatarURL, IsAdmin: req.admin,
	}); err != nil {
		return err
	}

	if req.userType != "" {
		userType := req.userType
		if err := s.db.SetUserFlags(ctx, userID, core.AdminUserFlags{UserType: &userType}); err != nil {
			return err
		}
	}

	if req.threepids != nil {
		if err := s.db.ReplaceThreepids(ctx, userID, req.threepids, time.Now().UnixMilli()); err != nil {
			return err
		}
	}

	if req.externalIDs != nil {
		if err := s.db.ReplaceExternalIDs(ctx, userID, req.externalIDs); err != nil {
			return err
		}
	}

	if req.deactivated {
		return s.admin.SetUserDeactivated(ctx, adminActor(r), userID, true)
	}

	return nil
}

// modifySynapseUser - изменение существующего пользователя (только указанные поля).
func (s *Server) modifySynapseUser(r *http.Request, user core.AdminUserInfo, body putUserBody, req putUserRequest) error {
	ctx := r.Context()
	actor := adminActor(r)
	userID := user.UserID

	profileChanged := false

	if body.has("displayname") && req.displayName != user.DisplayName {
		if err := s.profiles.UpdateDisplayName(ctx, userID, req.displayName); err != nil {
			return err
		}

		profileChanged = true
	}

	if body.has("avatar_url") && req.avatarURL != user.AvatarURL {
		if err := s.profiles.UpdateAvatarURL(ctx, userID, req.avatarURL); err != nil {
			return err
		}

		profileChanged = true
	}

	if profileChanged {
		s.propagateProfileAsync(ctx, userID)
	}

	if req.threepids != nil {
		if err := s.db.ReplaceThreepids(ctx, userID, req.threepids, time.Now().UnixMilli()); err != nil {
			return err
		}
	}

	if req.externalIDs != nil {
		if err := s.db.ReplaceExternalIDs(ctx, userID, req.externalIDs); err != nil {
			return err
		}
	}

	if body.has("admin") && req.admin != user.Admin {
		if err := s.admin.SetUserAdmin(ctx, actor, userID, req.admin); err != nil {
			return err
		}
	}

	if req.password != nil {
		hash, err := s.auth.HashAdminPassword(*req.password)
		if err != nil {
			return err
		}

		if err := s.admin.SetUserPasswordHash(ctx, actor, userID, hash); err != nil {
			return err
		}

		if req.logoutDevices {
			if _, err := s.auth.LogoutAll(ctx, userID); err != nil {
				return err
			}
		}
	}

	if body.has("deactivated") && req.deactivated != user.Deactivated {
		if err := s.admin.SetUserDeactivated(ctx, actor, userID, req.deactivated); err != nil {
			return err
		}
	}

	if body.has("user_type") {
		userType := req.userType
		if err := s.db.SetUserFlags(ctx, userID, core.AdminUserFlags{UserType: &userType}); err != nil {
			return err
		}
	}

	return nil
}

// respondSynapseUser отдает пользователя после изменения.
func (s *Server) respondSynapseUser(w http.ResponseWriter, r *http.Request, userID string, status int) {
	user, err := s.db.SynapseAdminUser(r.Context(), userID)
	if err != nil {
		s.writeSynapseAdminError(w, err)

		return
	}

	writeJSON(w, status, synapseUserView(user))
}

// handleSynapseDeactivate - POST /v1/deactivate/{userId} {"erase"}.
func (s *Server) handleSynapseDeactivate(w http.ResponseWriter, r *http.Request) {
	userID, ok := s.existingLocalUser(w, r, "Can only deactivate local users", "User not found")
	if !ok {
		return
	}

	var body map[string]json.RawMessage
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxRoomsBodySize)).Decode(&body); err != nil && err.Error() != "EOF" {
		writeMatrixError(w, http.StatusBadRequest, ErrCodeNotJSON, "Content not JSON.")

		return
	}

	erase, ok := putUserBody{raw: body}.boolField("erase", false)
	if !ok {
		writeMatrixError(w, http.StatusBadRequest, ErrCodeBadJSON, "Param 'erase' must be a boolean, if given")

		return
	}

	ctx := r.Context()
	if err := s.admin.SetUserDeactivated(ctx, adminActor(r), userID, true); err != nil {
		s.writeSynapseAdminError(w, err)

		return
	}

	if erase {
		// Стирание (GDPR, как в Synapse): профиль очищается, пользователь помечен erased.
		erased := true
		if err := s.db.SetUserFlags(ctx, userID, core.AdminUserFlags{Erased: &erased}); err != nil {
			s.writeSynapseAdminError(w, err)

			return
		}

		_ = s.profiles.UpdateDisplayName(ctx, userID, "")
		_ = s.profiles.UpdateAvatarURL(ctx, userID, "")
	}

	s.audit(r, "deactivate", userID, map[string]any{"erase": erase})
	writeJSON(w, http.StatusOK, map[string]string{"id_server_unbind_result": "success"})
}

// handleSynapseLoginAs - POST /v1/users/{userId}/login: токен от имени
// пользователя (без пароля), с valid_until_ms.
func (s *Server) handleSynapseLoginAs(w http.ResponseWriter, r *http.Request) {
	userID, ok := s.localUserParam(w, r, "Only local users can be logged in as")
	if !ok {
		return
	}

	user, err := s.auth.UserByID(r.Context(), userID)
	if errors.Is(err, core.ErrNotFound) {
		writeMatrixError(w, http.StatusNotFound, ErrCodeNotFound, "User not found")

		return
	}

	if err != nil {
		s.writeSynapseAdminError(w, err)

		return
	}

	var body struct {
		ValidUntilMS *json.Number `json:"valid_until_ms"`
	}

	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxRoomsBodySize))
	decoder.UseNumber()

	if err := decoder.Decode(&body); err != nil && err.Error() != "EOF" {
		writeMatrixError(w, http.StatusBadRequest, ErrCodeUnknown, "'valid_until_ms' parameter must be an int")

		return
	}

	var ttl time.Duration

	if body.ValidUntilMS != nil {
		until, err := body.ValidUntilMS.Int64()
		if err != nil {
			writeMatrixError(w, http.StatusBadRequest, ErrCodeUnknown, "'valid_until_ms' parameter must be an int")

			return
		}

		if ttl = time.Until(time.UnixMilli(until)); ttl <= 0 {
			ttl = time.Millisecond
		}
	}

	if userID == adminActor(r) {
		writeMatrixError(w, http.StatusBadRequest, ErrCodeUnknown, "Cannot use admin API to login as self")

		return
	}

	result, err := s.auth.IssueToken(r.Context(), user, core.AdminDeviceID, "", "", ttl)
	if err != nil {
		s.writeAuthError(w, err)

		return
	}

	s.audit(r, "login_as", userID, map[string]any{"valid_until_ms": body.ValidUntilMS})
	writeJSON(w, http.StatusOK, map[string]string{"access_token": result.AccessToken})
}

// handleSynapseJoinedRooms - GET /v1/users/{userId}/joined_rooms.
func (s *Server) handleSynapseJoinedRooms(w http.ResponseWriter, r *http.Request) {
	userID := pathParamValue(r, "userId")

	rooms, err := s.memberships.JoinedRooms(r.Context(), userID)
	if err != nil {
		s.writeSynapseAdminError(w, err)

		return
	}

	if rooms == nil {
		rooms = []string{}
	}

	writeJSON(w, http.StatusOK, map[string]any{"joined_rooms": rooms, "total": len(rooms)})
}

// synapseDeviceView - устройство в формате Synapse (get_devices_by_user).
func synapseDeviceView(userID string, device core.DeviceInfo) map[string]any {
	view := newDeviceView(device)

	var lastSeen any
	if view.LastSeenTS != nil {
		lastSeen = *view.LastSeenTS
	}

	return map[string]any{
		"user_id": userID, "device_id": view.DeviceID, "display_name": nullString(view.DisplayName),
		"last_seen_ip": nullString(view.LastSeenIP), "last_seen_ts": lastSeen, "last_seen_user_agent": nil,
	}
}

// handleSynapseDevices - GET /v2/users/{userId}/devices.
func (s *Server) handleSynapseDevices(w http.ResponseWriter, r *http.Request) {
	userID, ok := s.existingLocalUser(w, r, "Can only lookup local users", "Unknown user")
	if !ok {
		return
	}

	devices, err := s.profiles.Devices(r.Context(), userID)
	if err != nil {
		s.writeSynapseAdminError(w, err)

		return
	}

	out := make([]map[string]any, 0, len(devices))
	for _, device := range devices {
		out = append(out, synapseDeviceView(userID, device))
	}

	writeJSON(w, http.StatusOK, map[string]any{"devices": out, "total": len(out)})
}

// handleSynapseCreateDevice - POST /v2/users/{userId}/devices {"device_id"} (201).
func (s *Server) handleSynapseCreateDevice(w http.ResponseWriter, r *http.Request) {
	userID, ok := s.existingLocalUser(w, r, "Can only create devices for local users", "Unknown user")
	if !ok {
		return
	}

	var body map[string]json.RawMessage
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxRoomsBodySize)).Decode(&body); err != nil || body == nil {
		writeMatrixError(w, http.StatusBadRequest, ErrCodeNotJSON, "Content not JSON.")

		return
	}

	raw, present := body["device_id"]

	var deviceID string
	if !present || string(raw) == "null" || string(raw) == `""` {
		writeMatrixError(w, http.StatusBadRequest, ErrCodeUnknown, "Missing device_id")

		return
	}

	if json.Unmarshal(raw, &deviceID) != nil {
		writeMatrixError(w, http.StatusBadRequest, ErrCodeUnknown, "device_id must be a string")

		return
	}

	if err := s.authStore().UpsertDevice(r.Context(), core.Device{UserID: userID, DeviceID: deviceID}); err != nil {
		s.writeSynapseAdminError(w, err)

		return
	}

	s.audit(r, "create_device", userID, map[string]any{"device_id": deviceID})
	writeJSON(w, http.StatusCreated, map[string]any{})
}

// handleSynapseDevice - GET /v2/users/{userId}/devices/{deviceId}.
func (s *Server) handleSynapseDevice(w http.ResponseWriter, r *http.Request) {
	userID, ok := s.existingLocalUser(w, r, "Can only lookup local users", "Unknown user")
	if !ok {
		return
	}

	device, err := s.profiles.Device(r.Context(), userID, pathParamValue(r, "deviceId"))
	if errors.Is(err, core.ErrNotFound) {
		writeMatrixError(w, http.StatusNotFound, ErrCodeNotFound, "No device found")

		return
	}

	if err != nil {
		s.writeSynapseAdminError(w, err)

		return
	}

	writeJSON(w, http.StatusOK, synapseDeviceView(userID, device))
}

// handleSynapseUpdateDevice - PUT /v2/users/{userId}/devices/{deviceId} {"display_name"}.
func (s *Server) handleSynapseUpdateDevice(w http.ResponseWriter, r *http.Request) {
	userID, ok := s.existingLocalUser(w, r, "Can only lookup local users", "Unknown user")
	if !ok {
		return
	}

	var body struct {
		DisplayName *string `json:"display_name"`
	}

	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxRoomsBodySize)).Decode(&body); err != nil && err.Error() != "EOF" {
		writeMatrixError(w, http.StatusBadRequest, ErrCodeNotJSON, "Content not JSON.")

		return
	}

	deviceID := pathParamValue(r, "deviceId")

	if body.DisplayName != nil {
		if err := s.profiles.UpdateDeviceDisplayName(r.Context(), userID, deviceID, *body.DisplayName); err != nil {
			if errors.Is(err, core.ErrNotFound) {
				writeMatrixError(w, http.StatusNotFound, ErrCodeNotFound, "No device found")

				return
			}

			s.writeSynapseAdminError(w, err)

			return
		}
	}

	s.audit(r, "update_device", userID, map[string]any{"device_id": deviceID})
	writeJSON(w, http.StatusOK, map[string]any{})
}

// handleSynapseDeleteDevice - DELETE /v2/users/{userId}/devices/{deviceId}.
func (s *Server) handleSynapseDeleteDevice(w http.ResponseWriter, r *http.Request) {
	userID, ok := s.existingLocalUser(w, r, "Can only lookup local users", "Unknown user")
	if !ok {
		return
	}

	deviceID := pathParamValue(r, "deviceId")
	if err := s.deleteUserDevices(r.Context(), userID, []string{deviceID}); err != nil {
		s.writeSynapseAdminError(w, err)

		return
	}

	s.audit(r, "delete_device", userID, map[string]any{"device_id": deviceID})
	writeJSON(w, http.StatusOK, map[string]any{})
}

// handleSynapseDeleteDevices - POST /v2/users/{userId}/delete_devices {"devices"}.
func (s *Server) handleSynapseDeleteDevices(w http.ResponseWriter, r *http.Request) {
	userID, ok := s.existingLocalUser(w, r, "Can only lookup local users", "Unknown user")
	if !ok {
		return
	}

	var body struct {
		Devices *[]string `json:"devices"`
	}

	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxRoomsBodySize)).Decode(&body); err != nil || body.Devices == nil {
		writeMatrixError(w, http.StatusBadRequest, ErrCodeMissingParam, "Missing params: ['devices']")

		return
	}

	if err := s.deleteUserDevices(r.Context(), userID, *body.Devices); err != nil {
		s.writeSynapseAdminError(w, err)

		return
	}

	s.audit(r, "delete_devices", userID, map[string]any{"devices": *body.Devices})
	writeJSON(w, http.StatusOK, map[string]any{})
}

// deleteUserDevices удаляет устройства (токены, ключи E2EE) как клиентский
// DELETE /devices; несуществующие пропускаются (как delete_devices Synapse).
func (s *Server) deleteUserDevices(ctx context.Context, userID string, deviceIDs []string) error {
	for _, deviceID := range deviceIDs {
		if err := s.profiles.DeleteDevice(ctx, userID, deviceID); err != nil {
			if errors.Is(err, core.ErrNotFound) {
				continue
			}

			return err
		}

		s.sendDeviceListUpdate(ctx, userID, []string{deviceID}, true)
	}

	return nil
}

// handleSynapseGetRatelimit - GET /v1/users/{userId}/override_ratelimit.
func (s *Server) handleSynapseGetRatelimit(w http.ResponseWriter, r *http.Request) {
	userID, ok := s.existingLocalUser(w, r, "Can only look up local users", "User not found")
	if !ok {
		return
	}

	override, found := s.ratelimitOverride(userID)
	if !found {
		writeJSON(w, http.StatusOK, map[string]any{})

		return
	}

	writeJSON(w, http.StatusOK, override)
}

// handleSynapseSetRatelimit - POST /v1/users/{userId}/override_ratelimit.
func (s *Server) handleSynapseSetRatelimit(w http.ResponseWriter, r *http.Request) {
	userID, ok := s.existingLocalUser(w, r, "Only local users can be ratelimited", "User not found")
	if !ok {
		return
	}

	var body map[string]json.RawMessage

	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxRoomsBodySize))
	if err := decoder.Decode(&body); err != nil && err.Error() != "EOF" {
		writeMatrixError(w, http.StatusBadRequest, ErrCodeNotJSON, "Content not JSON.")

		return
	}

	field := func(key string) (int64, bool) {
		raw, present := body[key]
		if !present {
			return 0, true
		}

		value, err := strconv.ParseInt(string(raw), 10, 64)
		if err != nil || value < 0 {
			writeMatrixError(w, http.StatusBadRequest, ErrCodeInvalidParam, string(raw)+" parameter must be a positive int")

			return 0, false
		}

		return value, true
	}

	perSecond, ok := field("messages_per_second")
	if !ok {
		return
	}

	burst, ok := field("burst_count")
	if !ok {
		return
	}

	override := core.RatelimitOverride{MessagesPerSecond: perSecond, BurstCount: burst}
	if err := s.db.SetRatelimitOverride(r.Context(), userID, override); err != nil {
		s.writeSynapseAdminError(w, err)

		return
	}

	s.setRatelimitOverride(userID, &override)
	s.audit(r, "override_ratelimit", userID, map[string]any{"messages_per_second": perSecond, "burst_count": burst})
	writeJSON(w, http.StatusOK, override)
}

// handleSynapseDeleteRatelimit - DELETE /v1/users/{userId}/override_ratelimit.
func (s *Server) handleSynapseDeleteRatelimit(w http.ResponseWriter, r *http.Request) {
	userID, ok := s.existingLocalUser(w, r, "Only local users can be ratelimited", "User not found")
	if !ok {
		return
	}

	if err := s.db.DeleteRatelimitOverride(r.Context(), userID); err != nil {
		s.writeSynapseAdminError(w, err)

		return
	}

	s.setRatelimitOverride(userID, nil)
	s.audit(r, "delete_ratelimit_override", userID, nil)
	writeJSON(w, http.StatusOK, map[string]any{})
}

// handleSynapseShadowBan - POST/DELETE /v1/users/{userId}/shadow_ban.
func (s *Server) handleSynapseShadowBan(banned bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID, ok := s.localUserParam(w, r, "Only local users can be shadow-banned")
		if !ok {
			return
		}

		if err := s.db.SetUserFlags(r.Context(), userID, core.AdminUserFlags{ShadowBanned: &banned}); err != nil {
			if errors.Is(err, core.ErrNotFound) {
				writeMatrixError(w, http.StatusNotFound, ErrCodeNotFound, "User not found")

				return
			}

			s.writeSynapseAdminError(w, err)

			return
		}

		action := "shadow_ban"
		if !banned {
			action = "shadow_unban"
		}

		s.audit(r, action, userID, nil)
		writeJSON(w, http.StatusOK, map[string]any{})
	}
}
