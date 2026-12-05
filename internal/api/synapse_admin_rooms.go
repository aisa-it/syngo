package api

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/aisa-it/syngo/internal/core"
	"github.com/aisa-it/syngo/internal/store"
)

// Комнаты Admin API Synapse: список и сводка, участники, вход пользователя,
// права админа комнаты, удаление (v1 синхронно, v2 фоновой задачей со статусом)
// и purge истории.

const (
	defaultShutdownRoomName = "Content Violation Notification"
	defaultShutdownMessage  = "Sharing illegal content on this server is not permitted and rooms in violation will be blocked."
)

func (s *Server) registerSynapseAdminRoomRoutes(r chi.Router, v1, v2 string) {
	r.Get(v1+"/rooms", s.handleSynapseRooms)
	r.Get(v1+"/rooms/{roomId}", s.handleSynapseRoom)
	r.Delete(v1+"/rooms/{roomId}", s.handleSynapseDeleteRoomSync)
	r.Get(v1+"/rooms/{roomId}/members", s.handleSynapseRoomMembers)
	r.Post(v1+"/rooms/{roomId}/make_room_admin", s.handleSynapseMakeRoomAdmin)
	r.Post(v1+"/join/{roomId}", s.handleSynapseJoin)
	r.Delete(v2+"/rooms/{roomId}", s.handleSynapseDeleteRoom)
	r.Get(v2+"/rooms/{roomId}/delete_status", s.handleSynapseDeleteStatusByRoom)
	r.Get(v2+"/rooms/delete_status/{taskId}", s.handleSynapseDeleteStatus)
	r.Post(v1+"/purge_history/{roomId}", s.handleSynapsePurgeHistory)
	r.Post(v1+"/purge_history/{roomId}/{eventId}", s.handleSynapsePurgeHistory)
	r.Get(v1+"/purge_history_status/{taskId}", s.handleSynapsePurgeStatus)
}

// synapseRoomOrders - order_by списка комнат (RoomSortOrder Synapse).
var synapseRoomOrders = map[string]string{
	"name": "", "alphabetical": "", "size": "", "canonical_alias": "", "joined_members": "", "joined_local_members": "",
	"version": "", "creator": "", "encryption": "", "federatable": "", "public": "", "join_rules": "",
	"guest_access": "", "history_visibility": "", "state_events": "",
}

// synapseRoomView - комната в формате Synapse.
func synapseRoomView(room *core.AdminRoomInfo, details bool) map[string]any {
	view := map[string]any{
		"room_id": room.RoomID, "name": room.Name, "canonical_alias": room.CanonicalAlias,
		"joined_members": room.JoinedMembers, "joined_local_members": room.JoinedLocalMembers,
		"version": room.Version, "creator": room.Creator, "encryption": room.Encryption,
		"federatable": room.Federatable, "public": room.Public, "join_rules": room.JoinRules,
		"guest_access": room.GuestAccess, "history_visibility": room.HistoryVisibility,
		"state_events": room.StateEvents, "room_type": room.RoomType,
	}

	if details {
		view["avatar"] = room.Avatar
		view["topic"] = room.Topic
		view["joined_local_devices"] = room.JoinedLocalDevices
		view["forgotten"] = room.Forgotten
		view["tombstoned"] = room.Tombstoned
		view["replacement_room"] = room.ReplacementRoom
	}

	return view
}

// handleSynapseRooms - GET /v1/rooms.
func (s *Server) handleSynapseRooms(w http.ResponseWriter, r *http.Request) {
	from, ok := queryInt(w, r, "from", 0)
	if !ok {
		return
	}

	limit, ok := queryInt(w, r, "limit", 100)
	if !ok {
		return
	}

	orderBy, ok := queryEnum(w, r, "order_by", "name", synapseRoomOrders)
	if !ok {
		return
	}

	query := r.URL.Query()
	if values, present := query["search_term"]; present && values[0] == "" {
		writeMatrixError(w, http.StatusBadRequest, ErrCodeInvalidParam, "search_term cannot be an empty string")

		return
	}

	public, ok := queryBool(w, r, "public_rooms")
	if !ok {
		return
	}

	empty, ok := queryBool(w, r, "empty_rooms")
	if !ok {
		return
	}

	backwards, ok := queryDir(w, r)
	if !ok {
		return
	}

	rooms, total, err := s.db.SynapseAdminRooms(r.Context(), s.cfg.Matrix.ServerName, core.AdminRoomFilter{
		From: int(from), Limit: int(limit), OrderBy: orderBy, Backwards: backwards,
		SearchTerm: query.Get("search_term"), Public: public, Empty: empty,
	})
	if err != nil {
		s.writeSynapseAdminError(w, err)

		return
	}

	out := make([]map[string]any, 0, len(rooms))
	for i := range rooms {
		out = append(out, synapseRoomView(&rooms[i], false))
	}

	resp := map[string]any{"offset": from, "rooms": out, "total_rooms": total}
	if int(from+limit) < total {
		resp["next_batch"] = from + limit
	}

	if from > 0 {
		resp["prev_batch"] = max(from-limit, 0)
	}

	writeJSON(w, http.StatusOK, resp)
}

// handleSynapseRoom - GET /v1/rooms/{roomId}.
func (s *Server) handleSynapseRoom(w http.ResponseWriter, r *http.Request) {
	room, err := s.db.SynapseAdminRoom(r.Context(), s.cfg.Matrix.ServerName, pathParamValue(r, "roomId"))
	if errors.Is(err, core.ErrNotFound) {
		writeMatrixError(w, http.StatusNotFound, ErrCodeNotFound, "Room not found")

		return
	}

	if err != nil {
		s.writeSynapseAdminError(w, err)

		return
	}

	writeJSON(w, http.StatusOK, synapseRoomView(&room, true))
}

// handleSynapseRoomMembers - GET /v1/rooms/{roomId}/members.
func (s *Server) handleSynapseRoomMembers(w http.ResponseWriter, r *http.Request) {
	roomID := pathParamValue(r, "roomId")

	if _, err := s.db.SynapseAdminRoom(r.Context(), s.cfg.Matrix.ServerName, roomID); err != nil {
		if errors.Is(err, core.ErrNotFound) {
			writeMatrixError(w, http.StatusNotFound, ErrCodeNotFound, "Room not found")
		} else {
			s.writeSynapseAdminError(w, err)
		}

		return
	}

	members, err := s.db.RoomJoinedMembers(r.Context(), roomID)
	if err != nil {
		s.writeSynapseAdminError(w, err)

		return
	}

	if members == nil {
		members = []string{}
	}

	writeJSON(w, http.StatusOK, map[string]any{"members": members, "total": len(members)})
}

// resolveRoomIdentifier - room_id или алиас (ResolveRoomIdMixin Synapse).
func (s *Server) resolveRoomIdentifier(ctx context.Context, identifier string) (string, error) {
	switch {
	case strings.HasPrefix(identifier, "!"):
		return identifier, nil
	case strings.HasPrefix(identifier, "#") && s.isRemote(identifier):
		roomID, _, err := s.remoteAlias(ctx, identifier)
		if err != nil {
			return "", &core.RequestError{Kind: core.ErrNotFound, Message: "Room alias " + identifier + " not found"}
		}

		return roomID, nil
	case strings.HasPrefix(identifier, "#"):
		roomID, err := s.rooms.ResolveAlias(ctx, identifier)
		if err != nil {
			return "", &core.RequestError{Kind: core.ErrNotFound, Message: "Room alias " + identifier + " not found"}
		}

		return roomID, nil
	}

	return "", &core.RequestError{Kind: core.ErrInvalidParam, Message: identifier + " was not legal room ID or room alias"}
}

// joinRule - join_rule комнаты ("" - нет состояния).
func (s *Server) joinRule(ctx context.Context, roomID string) string {
	room, err := s.db.SynapseAdminRoom(ctx, s.cfg.Matrix.ServerName, roomID)
	if err != nil || room.JoinRules == nil {
		return ""
	}

	return *room.JoinRules
}

// handleSynapseJoin - POST /v1/join/{roomIdOrAlias} {"user_id"}: вход
// локального пользователя; в непубличную комнату его сначала приглашает админ
// (как в Synapse: админ должен иметь право приглашать).
func (s *Server) handleSynapseJoin(w http.ResponseWriter, r *http.Request) {
	var body struct {
		UserID string `json:"user_id"`
	}

	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxRoomsBodySize)).Decode(&body); err != nil || body.UserID == "" {
		writeMatrixError(w, http.StatusBadRequest, ErrCodeMissingParam, "Missing params: ['user_id']")

		return
	}

	if !strings.HasSuffix(body.UserID, ":"+s.cfg.Matrix.ServerName) {
		writeMatrixError(w, http.StatusBadRequest, ErrCodeUnknown, "This endpoint can only be used with local users")

		return
	}

	target, err := s.auth.UserByID(r.Context(), body.UserID)
	if err != nil {
		writeMatrixError(w, http.StatusNotFound, ErrCodeNotFound, "User not found")

		return
	}

	roomID, err := s.resolveRoomIdentifier(r.Context(), pathParamValue(r, "roomId"))
	if err != nil {
		s.writeSynapseAdminError(w, err)

		return
	}

	// Непубличная комната, о которой знаем: сначала приглашение от админа.
	if rule := s.joinRule(r.Context(), roomID); rule != "" && rule != "public" {
		if _, err := s.rooms.Invite(r.Context(), adminActor(r), roomID, body.UserID); err != nil {
			s.writeRoomError(w, err)

			return
		}
	}

	// Сам вход - как клиентский POST /join от имени пользователя: алиасы, чужие
	// комнаты по федерации, блокировка, рассылка.
	rec := httptest.NewRecorder()

	routeCtx := chi.NewRouteContext()
	routeCtx.URLParams.Add("roomIdOrAlias", roomID)

	ctx := context.WithValue(r.Context(), chi.RouteCtxKey, routeCtx)
	ctx = context.WithValue(ctx, sessionCtxKey{}, core.Session{UserID: target.UserID, Localpart: target.Localpart, DeviceID: core.AdminDeviceID})

	joinReq := r.Clone(ctx)
	joinReq.Body = http.NoBody
	joinReq.URL.RawQuery = ""

	if servers := r.URL.Query()["server_name"]; len(servers) > 0 {
		joinReq.URL.RawQuery = "server_name=" + strings.Join(servers, "&server_name=")
	}

	s.handleJoin(rec, joinReq)

	if rec.Code != http.StatusOK {
		copyRecorded(w, rec)

		return
	}

	s.audit(r, "join_user", body.UserID, map[string]any{"room_id": roomID})
	writeJSON(w, http.StatusOK, map[string]string{"room_id": roomID})
}

// copyRecorded отдает записанный ответ как есть.
func copyRecorded(w http.ResponseWriter, rec *httptest.ResponseRecorder) {
	for key, values := range rec.Header() {
		w.Header()[key] = values
	}

	w.WriteHeader(rec.Code)
	_, _ = w.Write(rec.Body.Bytes())
}

// handleSynapseMakeRoomAdmin - POST /v1/rooms/{roomIdOrAlias}/make_room_admin:
// локальный участник с наибольшим уровнем выдает пользователю (по умолчанию -
// самому админу) свой уровень; в непубличную комнату - еще и приглашение.
func (s *Server) handleSynapseMakeRoomAdmin(w http.ResponseWriter, r *http.Request) {
	var body struct {
		UserID string `json:"user_id"`
	}

	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxRoomsBodySize)).Decode(&body); err != nil && err.Error() != "EOF" {
		writeMatrixError(w, http.StatusBadRequest, ErrCodeNotJSON, "Content not JSON.")

		return
	}

	roomID, err := s.resolveRoomIdentifier(r.Context(), pathParamValue(r, "roomId"))
	if err != nil {
		s.writeSynapseAdminError(w, err)

		return
	}

	target := body.UserID
	if target == "" {
		target = adminActor(r)
	}

	if err := s.makeRoomAdmin(r.Context(), roomID, target); err != nil {
		var reqErr *core.RequestError
		if errors.As(err, &reqErr) {
			writeMatrixError(w, http.StatusBadRequest, ErrCodeUnknown, reqErr.Message)

			return
		}

		s.writeSynapseAdminError(w, err)

		return
	}

	s.audit(r, "make_room_admin", roomID, map[string]any{"user_id": target})
	writeJSON(w, http.StatusOK, map[string]any{})
}

// makeRoomAdmin - логика make_room_admin Synapse.
func (s *Server) makeRoomAdmin(ctx context.Context, roomID, target string) error {
	roomStore := store.NewRoomStore(s.db)

	create, err := roomStore.CurrentStateEvent(ctx, roomID, "m.room.create", "")
	if err != nil {
		return &core.RequestError{Kind: core.ErrInvalidParam, Message: "Server not in room"}
	}

	levelsEvent, err := roomStore.CurrentStateEvent(ctx, roomID, "m.room.power_levels", "")
	if err != nil && !errors.Is(err, core.ErrNotFound) {
		return err
	}

	levels := map[string]any{}
	if levelsEvent.Content != nil {
		_ = json.Unmarshal(levelsEvent.Content, &levels)
	}

	users, _ := levels["users"].(map[string]any)
	if users == nil {
		users = map[string]any{}
	}

	// Кандидаты - локальные пользователи из users (по возрастанию уровня) и
	// создатели комнаты v12; берется самый сильный, кто сейчас в комнате.
	type candidate struct {
		userID string
		level  float64
	}

	var candidates []candidate

	for userID, value := range users {
		if !strings.HasSuffix(userID, ":"+s.cfg.Matrix.ServerName) {
			continue
		}

		level, _ := value.(float64)
		candidates = append(candidates, candidate{userID, level})
	}

	if levelsEvent.Content == nil || roomVersionHasCreators(create.Content) {
		if strings.HasSuffix(create.Sender, ":"+s.cfg.Matrix.ServerName) {
			candidates = append(candidates, candidate{create.Sender, 1 << 53})
		}
	}

	if len(candidates) == 0 {
		return &core.RequestError{Kind: core.ErrInvalidParam, Message: "No local admin user in room"}
	}

	members, err := s.db.RoomJoinedMembers(ctx, roomID)
	if err != nil {
		return err
	}

	joined := map[string]bool{}
	for _, member := range members {
		joined[member] = true
	}

	adminUser := ""
	best := -1.0

	for _, c := range candidates {
		if joined[c.userID] && c.level > best {
			adminUser, best = c.userID, c.level
		}
	}

	if adminUser == "" {
		return &core.RequestError{Kind: core.ErrInvalidParam, Message: "No local admin user in room"}
	}

	newUsers := map[string]any{}
	for key, value := range users {
		newUsers[key] = value
	}

	if level, ok := users[adminUser]; ok {
		newUsers[target] = level
	} else {
		newUsers[target] = 100
	}

	levels["users"] = newUsers

	content, err := json.Marshal(levels)
	if err != nil {
		return err
	}

	if _, _, err := s.rooms.SendState(ctx, adminUser, core.AdminDeviceID, roomID, "m.room.power_levels", "",
		"", content); err != nil {
		if errors.Is(err, core.ErrNotAllowed) || errors.Is(err, core.ErrForbidden) {
			return &core.RequestError{
				Kind:    core.ErrInvalidParam,
				Message: "No local admin user in room with power to update power levels.",
			}
		}

		return err
	}

	s.eventsWritten(ctx)

	if s.joinRule(ctx, roomID) == "public" || joined[target] {
		return nil
	}

	if _, err := s.rooms.Invite(ctx, adminUser, roomID, target); err != nil {
		return err
	}

	s.eventsWritten(ctx)

	return nil
}

// roomVersionHasCreators - создатели комнаты имеют бесконечный уровень (v12).
func roomVersionHasCreators(createContent json.RawMessage) bool {
	var create struct {
		RoomVersion string `json:"room_version"`
	}

	_ = json.Unmarshal(createContent, &create)

	version, err := strconv.Atoi(create.RoomVersion)

	return err == nil && version >= core.HashRoomIDVersion
}

// deleteRoomParams - тело DELETE /rooms/{roomId}.
type deleteRoomParams struct {
	Block, Purge, ForcePurge bool
	NewRoomUserID            string
	RoomName, Message        string
}

// parseDeleteRoom проверяет тело DELETE /rooms/{roomId} (как Synapse).
func parseDeleteRoom(w http.ResponseWriter, r *http.Request) (deleteRoomParams, bool) {
	var raw map[string]json.RawMessage
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxRoomsBodySize)).Decode(&raw); err != nil || raw == nil {
		writeMatrixError(w, http.StatusBadRequest, ErrCodeNotJSON, "Content not JSON.")

		return deleteRoomParams{}, false
	}

	body := putUserBody{raw: raw}
	params := deleteRoomParams{}

	var ok bool

	if params.Block, ok = body.boolField("block", false); !ok {
		writeMatrixError(w, http.StatusBadRequest, ErrCodeBadJSON, "Param 'block' must be a boolean, if given")

		return deleteRoomParams{}, false
	}

	if params.Purge, ok = body.boolField("purge", true); !ok {
		writeMatrixError(w, http.StatusBadRequest, ErrCodeBadJSON, "Param 'purge' must be a boolean, if given")

		return deleteRoomParams{}, false
	}

	if params.ForcePurge, ok = body.boolField("force_purge", false); !ok {
		writeMatrixError(w, http.StatusBadRequest, ErrCodeBadJSON, "Param 'force_purge' must be a boolean, if given")

		return deleteRoomParams{}, false
	}

	params.NewRoomUserID, _ = body.stringField("new_room_user_id")
	params.RoomName, _ = body.stringField("room_name")
	params.Message, _ = body.stringField("message")

	return params, true
}

// shutdownResult - результат закрытия комнаты (shutdown_room Synapse).
type shutdownResult struct {
	KickedUsers       []string `json:"kicked_users"`
	FailedToKickUsers []string `json:"failed_to_kick_users"`
	LocalAliases      []string `json:"local_aliases"`
	NewRoomID         *string  `json:"new_room_id"`
}

// shutdownRoom - закрытие комнаты как shutdown_room Synapse: блокировка,
// выход и забывание локальных участников, при new_room_user_id - новая комната
// с сообщением, куда переходят участники и локальные алиасы; при purge - удаление.
func (s *Server) shutdownRoom(ctx context.Context, actor, roomID string, params deleteRoomParams) (shutdownResult, error) {
	result := shutdownResult{KickedUsers: []string{}, FailedToKickUsers: []string{}, LocalAliases: []string{}}

	_, roomErr := s.db.SynapseAdminRoom(ctx, s.cfg.Matrix.ServerName, roomID)
	if roomErr != nil && !errors.Is(roomErr, core.ErrNotFound) {
		return result, roomErr
	}

	if params.Block {
		if err := s.admin.SetRoomBlock(ctx, actor, roomID, true); err != nil {
			return result, err
		}
	}

	// Комнаты нет: блокировка - все, что можно сделать.
	if errors.Is(roomErr, core.ErrNotFound) {
		if params.Block {
			return result, nil
		}

		return result, &core.RequestError{Kind: core.ErrNotFound, Message: "Unknown room id " + roomID}
	}

	bypass := core.WithRoomBlockBypass(ctx)

	var newRoomID string

	if params.NewRoomUserID != "" {
		if !strings.HasSuffix(params.NewRoomUserID, ":"+s.cfg.Matrix.ServerName) {
			return result, &core.RequestError{Kind: core.ErrInvalidParam, Message: "User must be our own: " + params.NewRoomUserID}
		}

		name := params.RoomName
		if name == "" {
			name = defaultShutdownRoomName
		}

		var err error
		if newRoomID, err = s.rooms.CreateRoom(ctx, core.CreateRoomRequest{
			Creator: params.NewRoomUserID, Name: name, Preset: "public_chat", IsPublic: false,
			PowerLevelOverride: map[string]any{"users_default": -10},
		}); err != nil {
			return result, err
		}

		result.NewRoomID = &newRoomID
	}

	members, err := s.db.RoomJoinedMembers(ctx, roomID)
	if err != nil {
		return result, err
	}

	for _, userID := range members {
		if !strings.HasSuffix(userID, ":"+s.cfg.Matrix.ServerName) {
			continue
		}

		if _, err := s.rooms.Leave(bypass, userID, roomID); err != nil {
			s.log.WarnContext(ctx, "api: shutdown room: leave failed", "room_id", roomID, "user_id", userID, "error", err)
			result.FailedToKickUsers = append(result.FailedToKickUsers, userID)

			continue
		}

		_ = s.rooms.ForgetRoom(bypass, userID, roomID)

		if newRoomID != "" && userID != params.NewRoomUserID {
			if _, err := s.rooms.Join(ctx, userID, newRoomID); err != nil {
				s.log.WarnContext(ctx, "api: shutdown room: join new room failed", "user_id", userID, "error", err)
			}
		}

		result.KickedUsers = append(result.KickedUsers, userID)
	}

	if newRoomID != "" {
		message := params.Message
		if message == "" {
			message = defaultShutdownMessage
		}

		content, _ := json.Marshal(map[string]string{"msgtype": "m.text", "body": message})
		if _, _, err := s.rooms.SendMessage(ctx, params.NewRoomUserID, core.AdminDeviceID, newRoomID, "m.room.message",
			"shutdown:"+roomID, content); err != nil {
			s.log.WarnContext(ctx, "api: shutdown room: message failed", "room_id", newRoomID, "error", err)
		}

		roomStore := store.NewRoomStore(s.db)

		aliases, err := roomStore.AliasesByRoom(ctx, roomID)
		if err == nil {
			for _, alias := range aliases {
				// Алиас переезжает в новую комнату (update_aliases_for_room Synapse).
				if delErr := roomStore.DeleteAlias(ctx, alias); delErr != nil {
					continue
				}

				if moveErr := roomStore.CreateAlias(ctx, alias, newRoomID, actor); moveErr != nil {
					s.log.WarnContext(ctx, "api: shutdown room: move alias failed", "alias", alias, "error", moveErr)

					continue
				}

				result.LocalAliases = append(result.LocalAliases, alias)
			}
		}
	}

	s.eventsWritten(ctx)

	if params.Purge {
		if _, err := s.admin.PurgeRoom(ctx, actor, roomID, params.Block); err != nil && (!params.Block || !errors.Is(err, core.ErrNotFound)) {
			return result, err
		}
	}

	return result, nil
}

// handleSynapseDeleteRoomSync - DELETE /v1/rooms/{roomId}: закрытие синхронно.
func (s *Server) handleSynapseDeleteRoomSync(w http.ResponseWriter, r *http.Request) {
	params, ok := parseDeleteRoom(w, r)
	if !ok {
		return
	}

	roomID := pathParamValue(r, "roomId")

	result, err := s.shutdownRoom(r.Context(), adminActor(r), roomID, params)
	if err != nil {
		s.writeSynapseAdminError(w, err)

		return
	}

	s.audit(r, "delete_room", roomID, map[string]any{"block": params.Block, "purge": params.Purge})
	writeJSON(w, http.StatusOK, result)
}

// newTaskID - id фоновой задачи (как random_string(16) Synapse).
func newTaskID() string {
	buf := make([]byte, 8)
	_, _ = rand.Read(buf)

	return hex.EncodeToString(buf)
}

// roomTaskRunning - у комнаты уже идет удаление или purge.
func (s *Server) roomTaskRunning(ctx context.Context, roomID string) bool {
	for _, action := range []string{core.AdminTaskShutdownRoom, core.AdminTaskPurgeHistory} {
		tasks, err := s.db.AdminTasksForRoom(ctx, roomID, action)
		if err != nil {
			continue
		}

		for _, task := range tasks {
			if task.Status == core.AdminTaskScheduled || task.Status == core.AdminTaskActive {
				return true
			}
		}
	}

	return false
}

// runAdminTask выполняет фоновую задачу и пишет ее статус и результат.
// Запрос уже ответил: задача живет дольше него (без отмены, с таймаутом).
func (s *Server) runAdminTask(parent context.Context, task core.AdminTask, run func(ctx context.Context) (any, error)) {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(parent), time.Hour)

	go func() {
		defer cancel()

		_ = s.db.UpdateAdminTask(ctx, task.ID, core.AdminTaskActive, nil, "")

		result, err := run(ctx)
		if err != nil {
			s.log.WarnContext(ctx, "api: admin task failed", "task_id", task.ID, "action", task.Action, "room_id", task.RoomID, "error", err)
			_ = s.db.UpdateAdminTask(ctx, task.ID, core.AdminTaskFailed, result, err.Error())

			return
		}

		_ = s.db.UpdateAdminTask(ctx, task.ID, core.AdminTaskComplete, result, "")
	}()
}

// handleSynapseDeleteRoom - DELETE /v2/rooms/{roomId}: фоновое закрытие, {"delete_id"}.
func (s *Server) handleSynapseDeleteRoom(w http.ResponseWriter, r *http.Request) {
	params, ok := parseDeleteRoom(w, r)
	if !ok {
		return
	}

	roomID := pathParamValue(r, "roomId")
	if !strings.HasPrefix(roomID, "!") {
		writeMatrixError(w, http.StatusBadRequest, ErrCodeUnknown, roomID+" is not a legal room ID")

		return
	}

	if s.roomTaskRunning(r.Context(), roomID) {
		writeMatrixError(w, http.StatusBadRequest, ErrCodeUnknown, "Purge already in progress for "+roomID)

		return
	}

	task := core.AdminTask{
		ID: newTaskID(), Action: core.AdminTaskShutdownRoom, RoomID: roomID, Status: core.AdminTaskScheduled,
		Params: map[string]any{"block": params.Block, "purge": params.Purge, "new_room_user_id": params.NewRoomUserID},
	}
	if err := s.db.CreateAdminTask(r.Context(), task); err != nil {
		s.writeSynapseAdminError(w, err)

		return
	}

	actor := adminActor(r)
	s.runAdminTask(r.Context(), task, func(ctx context.Context) (any, error) {
		result, err := s.shutdownRoom(ctx, actor, roomID, params)

		return result, err
	})

	s.audit(r, "delete_room", roomID, map[string]any{"delete_id": task.ID, "block": params.Block, "purge": params.Purge})
	writeJSON(w, http.StatusOK, map[string]string{"delete_id": task.ID})
}

// deleteTaskView - задача удаления в формате Synapse.
func deleteTaskView(task core.AdminTask) map[string]any {
	var result any
	if len(task.Result) > 0 {
		result = json.RawMessage(task.Result)
	}

	return map[string]any{"delete_id": task.ID, "room_id": task.RoomID, "status": task.Status, "shutdown_room": result}
}

// handleSynapseDeleteStatus - GET /v2/rooms/delete_status/{deleteId}.
func (s *Server) handleSynapseDeleteStatus(w http.ResponseWriter, r *http.Request) {
	id := pathParamValue(r, "taskId")

	task, err := s.db.AdminTask(r.Context(), id)
	if err != nil || task.Action != core.AdminTaskShutdownRoom {
		writeMatrixError(w, http.StatusNotFound, ErrCodeNotFound, "delete id '"+id+"' not found")

		return
	}

	writeJSON(w, http.StatusOK, deleteTaskView(task))
}

// handleSynapseDeleteStatusByRoom - GET /v2/rooms/{roomId}/delete_status.
func (s *Server) handleSynapseDeleteStatusByRoom(w http.ResponseWriter, r *http.Request) {
	roomID := pathParamValue(r, "roomId")
	if !strings.HasPrefix(roomID, "!") {
		writeMatrixError(w, http.StatusBadRequest, ErrCodeUnknown, roomID+" is not a legal room ID")

		return
	}

	tasks, err := s.db.AdminTasksForRoom(r.Context(), roomID, core.AdminTaskShutdownRoom)
	if err != nil {
		s.writeSynapseAdminError(w, err)

		return
	}

	if len(tasks) == 0 {
		writeMatrixError(w, http.StatusNotFound, ErrCodeNotFound, "No delete task for room_id '"+roomID+"' found")

		return
	}

	results := make([]map[string]any, 0, len(tasks))
	for _, task := range tasks {
		results = append(results, deleteTaskView(task))
	}

	writeJSON(w, http.StatusOK, map[string]any{"results": results})
}

// handleSynapsePurgeHistory - POST /v1/purge_history/{roomId}[/{eventId}]: фоновое
// удаление истории до события или до purge_up_to_ts, {"purge_id"}.
func (s *Server) handleSynapsePurgeHistory(w http.ResponseWriter, r *http.Request) {
	roomID := pathParamValue(r, "roomId")

	var body map[string]json.RawMessage
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxRoomsBodySize)).Decode(&body); err != nil && err.Error() != "EOF" {
		writeMatrixError(w, http.StatusBadRequest, ErrCodeNotJSON, "Content not JSON.")

		return
	}

	deleteLocal, _ := putUserBody{raw: body}.boolField("delete_local_events", false)

	eventID := pathParamValue(r, "eventId")
	if eventID == "" {
		eventID, _ = putUserBody{raw: body}.stringField("purge_up_to_event_id")
	}

	var upTo int64

	switch {
	case eventID != "":
		position, err := s.db.EventStreamPosition(r.Context(), roomID, eventID)
		if err != nil {
			var reqErr *core.RequestError
			if errors.As(err, &reqErr) {
				writeMatrixError(w, http.StatusBadRequest, ErrCodeUnknown, reqErr.Message)
			} else {
				s.writeSynapseAdminError(w, err)
			}

			return
		}

		upTo = position
	case body["purge_up_to_ts"] != nil:
		ts, err := strconv.ParseInt(string(body["purge_up_to_ts"]), 10, 64)
		if err != nil {
			writeMatrixError(w, http.StatusBadRequest, ErrCodeBadJSON, "purge_up_to_ts must be an int")

			return
		}

		position, found, err := s.db.LastRoomEventBefore(r.Context(), roomID, ts)
		if err != nil {
			s.writeSynapseAdminError(w, err)

			return
		}

		if !found {
			writeMatrixError(w, http.StatusNotFound, ErrCodeNotFound, "there is no event to be purged")

			return
		}

		upTo = position
	default:
		writeMatrixError(w, http.StatusBadRequest, ErrCodeBadJSON, "must specify purge_up_to_event_id or purge_up_to_ts")

		return
	}

	if s.roomTaskRunning(r.Context(), roomID) {
		writeMatrixError(w, http.StatusBadRequest, ErrCodeUnknown, "History purge already in progress for "+roomID)

		return
	}

	task := core.AdminTask{
		ID: newTaskID(), Action: core.AdminTaskPurgeHistory, RoomID: roomID, Status: core.AdminTaskScheduled,
		Params: map[string]any{"up_to": upTo, "delete_local_events": deleteLocal},
	}
	if err := s.db.CreateAdminTask(r.Context(), task); err != nil {
		s.writeSynapseAdminError(w, err)

		return
	}

	s.runAdminTask(r.Context(), task, func(ctx context.Context) (any, error) {
		deleted, err := s.db.PurgeRoomHistory(ctx, roomID, s.cfg.Matrix.ServerName, upTo, deleteLocal)

		return map[string]int64{"deleted_events": deleted}, err
	})

	s.audit(r, "purge_history", roomID, map[string]any{"purge_id": task.ID, "up_to": upTo, "delete_local_events": deleteLocal})
	writeJSON(w, http.StatusOK, map[string]string{"purge_id": task.ID})
}

// handleSynapsePurgeStatus - GET /v1/purge_history_status/{purgeId}.
func (s *Server) handleSynapsePurgeStatus(w http.ResponseWriter, r *http.Request) {
	id := pathParamValue(r, "taskId")

	task, err := s.db.AdminTask(r.Context(), id)
	if err != nil || task.Action != core.AdminTaskPurgeHistory {
		writeMatrixError(w, http.StatusNotFound, ErrCodeNotFound, "purge id '"+id+"' not found")

		return
	}

	// Synapse отдает active/complete/failed: запланированная задача - уже active.
	status := task.Status
	if status == core.AdminTaskScheduled {
		status = core.AdminTaskActive
	}

	resp := map[string]any{"status": status}
	if task.Status == core.AdminTaskFailed && task.Error != "" {
		resp["error"] = task.Error
	}

	writeJSON(w, http.StatusOK, resp)
}
