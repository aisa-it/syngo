// Derived from Synapse Admin API and client reporting at commit
// 40f63e0fb1813161c04a0e2c930ec611466e81f7.
// Upstream copyright notices are preserved in NOTICE.
// Modified and ported to Go by SYNGO contributors on 2026-12-08.
// SPDX-License-Identifier: AGPL-3.0-or-later

package api

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/aisa-it/syngo/internal/core"
	matrixpushers "github.com/aisa-it/syngo/internal/pushers"
	"github.com/aisa-it/syngo/internal/store"
)

// Дополнительные endpoint-ы synapse-admin UI: whois, пользовательские
// media/pushers, room state/extremities, event reports, registration tokens,
// protect media и server notices.
func (s *Server) registerSynapseAdminUIRoutes(r chi.Router, v1 string) {
	r.Get(v1+"/whois/{userId}", s.handleSynapseWhois)
	r.Get(v1+"/users/{userId}/media", s.handleSynapseUserMedia)
	r.Get(v1+"/users/{userId}/pushers", s.handleSynapseUserPushers)
	r.Get(v1+"/rooms/{roomId}/state", s.handleSynapseRoomState)
	r.Get(v1+"/rooms/{roomId}/forward_extremities", s.handleSynapseForwardExtremities)
	r.Delete(v1+"/rooms/{roomId}/forward_extremities", s.handleSynapseDeleteForwardExtremities)
	r.Get(v1+"/event_reports", s.handleSynapseEventReports)
	r.Get(v1+"/event_reports/{reportId}", s.handleSynapseEventReport)
	r.Delete(v1+"/event_reports/{reportId}", s.handleSynapseDeleteEventReport)
	r.Get(v1+"/registration_tokens", s.handleSynapseRegistrationTokens)
	r.Post(v1+"/registration_tokens", s.handleSynapseCreateRegistrationToken)
	r.Post(v1+"/registration_tokens/new", s.handleSynapseCreateRegistrationToken)
	r.Get(v1+"/registration_tokens/{token}", s.handleSynapseRegistrationToken)
	r.Put(v1+"/registration_tokens/{token}", s.handleSynapseUpdateRegistrationToken)
	r.Delete(v1+"/registration_tokens/{token}", s.handleSynapseDeleteRegistrationToken)
	r.Post(v1+"/media/protect/{mediaId}", s.handleSynapseProtectMedia(true))
	r.Post(v1+"/media/unprotect/{mediaId}", s.handleSynapseProtectMedia(false))
	r.Post(v1+"/send_server_notice", s.handleSynapseSendServerNotice)
	r.Put(v1+"/send_server_notice/{txnId}", s.handleSynapseSendServerNotice)
}

// registerSynapseAdminClientRoutes - клиентская жалоба, данные которой видит UI.
func (s *Server) registerSynapseAdminClientRoutes(r chi.Router) {
	r.With(s.requireAuth).Post("/rooms/{roomId}/report/{eventId}", s.handleClientReportEvent)
}

func (s *Server) handleSynapseWhois(w http.ResponseWriter, r *http.Request) {
	userID, ok := s.existingLocalUser(w, r, "Can only whois a local user", "User not found")
	if !ok {
		return
	}
	connections, err := s.db.AdminWhois(r.Context(), userID)
	if err != nil {
		s.writeSynapseAdminError(w, err)
		return
	}
	if connections == nil {
		connections = []store.AdminConnection{}
	}
	writeJSON(w, http.StatusOK, map[string]any{"user_id": userID, "devices": map[string]any{
		"": map[string]any{"sessions": []any{map[string]any{"connections": connections}}},
	}})
}

var synapseUserMediaOrders = map[string]string{
	"media_id": "", "media_type": "", "media_length": "", "upload_name": "", "created_ts": "",
	"last_access_ts": "", "quarantined_by": "", "safe_from_quarantine": "", "sha256": "",
}

func (s *Server) handleSynapseUserMedia(w http.ResponseWriter, r *http.Request) {
	userID, ok := s.existingLocalUser(w, r, "Can only look up local users", "Unknown user")
	if !ok {
		return
	}
	from, ok := queryInt(w, r, "from", 0)
	if !ok {
		return
	}
	limit, ok := queryInt(w, r, "limit", 100)
	if !ok {
		return
	}
	orderBy, ok := queryEnum(w, r, "created_ts", synapseUserMediaOrders)
	if !ok {
		return
	}
	backwards, ok := queryDir(w, r)
	if !ok {
		return
	}
	if r.URL.Query().Get("order_by") == "" && r.URL.Query().Get("dir") == "" {
		backwards = true
	}
	media, total, err := s.db.AdminUserMedia(r.Context(), userID, int(from), int(limit), orderBy, backwards)
	if err != nil {
		s.writeSynapseAdminError(w, err)
		return
	}
	if media == nil {
		media = []store.AdminUserMedia{}
	}
	resp := map[string]any{"media": media, "total": total}
	if int(from+limit) < total {
		resp["next_token"] = from + int64(len(media))
	}
	writeJSON(w, http.StatusOK, resp)
}

func (s *Server) handleSynapseUserPushers(w http.ResponseWriter, r *http.Request) {
	userID, ok := s.existingLocalUser(w, r, "Can only look up local users", "User not found")
	if !ok {
		return
	}
	pushers, err := s.db.Pushers(r.Context(), userID)
	if err != nil {
		s.writeSynapseAdminError(w, err)
		return
	}
	if pushers == nil {
		pushers = []matrixpushers.Pusher{}
	}
	writeJSON(w, http.StatusOK, map[string]any{"pushers": pushers, "total": len(pushers)})
}

func adminStateEventView(event *core.Event) map[string]any {
	view := map[string]any{
		"event_id": event.EventID, "room_id": event.RoomID, "type": event.Type,
		"sender": event.Sender, "origin_server_ts": event.OriginServerTS, "content": event.Content,
	}
	if event.StateKey != nil {
		view["state_key"] = *event.StateKey
	}
	return view
}

func (s *Server) handleSynapseRoomState(w http.ResponseWriter, r *http.Request) {
	roomID := pathParamValue(r, "roomId")
	if _, err := s.db.SynapseAdminRoom(r.Context(), s.cfg.Matrix.ServerName, roomID); err != nil {
		s.writeSynapseAdminError(w, err)
		return
	}
	events, err := s.db.AdminRoomState(r.Context(), roomID, r.URL.Query().Get("type"))
	if err != nil {
		s.writeSynapseAdminError(w, err)
		return
	}
	out := make([]map[string]any, 0, len(events))
	for i := range events {
		out = append(out, adminStateEventView(&events[i]))
	}
	writeJSON(w, http.StatusOK, map[string]any{"state": out})
}

func (s *Server) adminRoomIdentifier(ctxRequest *http.Request) (string, error) {
	return s.resolveRoomIdentifier(ctxRequest.Context(), pathParamValue(ctxRequest, "roomId"))
}

func (s *Server) handleSynapseForwardExtremities(w http.ResponseWriter, r *http.Request) {
	roomID, err := s.adminRoomIdentifier(r)
	if err != nil {
		s.writeSynapseAdminError(w, err)
		return
	}
	extremities, err := s.db.AdminForwardExtremities(r.Context(), roomID)
	if err != nil {
		s.writeSynapseAdminError(w, err)
		return
	}
	if extremities == nil {
		extremities = []store.AdminForwardExtremity{}
	}
	writeJSON(w, http.StatusOK, map[string]any{"count": len(extremities), "results": extremities})
}

func (s *Server) handleSynapseDeleteForwardExtremities(w http.ResponseWriter, r *http.Request) {
	roomID, err := s.adminRoomIdentifier(r)
	if err != nil {
		s.writeSynapseAdminError(w, err)
		return
	}
	deleted, err := s.db.DeleteForwardExtremities(r.Context(), roomID)
	if err != nil {
		s.writeSynapseAdminError(w, err)
		return
	}
	s.audit(r, "forward_extremities_delete", roomID, map[string]any{"deleted": deleted})
	writeJSON(w, http.StatusOK, map[string]int{"deleted": deleted})
}

func (s *Server) handleClientReportEvent(w http.ResponseWriter, r *http.Request) {
	session, _ := sessionFrom(r.Context())
	var body struct {
		Reason *string `json:"reason"`
		Score  *int    `json:"score"`
	}
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxRoomsBodySize))
	if err := decoder.Decode(&body); err != nil {
		writeMatrixError(w, http.StatusBadRequest, ErrCodeBadJSON, "Invalid report body")
		return
	}
	content, _ := json.Marshal(body)
	_, err := s.db.CreateEventReport(r.Context(), pathParamValue(r, "roomId"), pathParamValue(r, "eventId"),
		session.UserID, body.Reason, body.Score, content, time.Now().UnixMilli())
	if errors.Is(err, core.ErrNotFound) {
		writeMatrixError(w, http.StatusNotFound, ErrCodeNotFound, "Unable to report event: it does not exist or you aren't able to see it.")
		return
	}
	if err != nil {
		s.writeSynapseAdminError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{})
}

func parseReportID(w http.ResponseWriter, r *http.Request) (int64, bool) {
	id, err := strconv.ParseInt(pathParamValue(r, "reportId"), 10, 64)
	if err != nil || id < 0 {
		writeMatrixError(w, http.StatusBadRequest, ErrCodeInvalidParam, "The report_id parameter must be a string representing a positive integer.")
		return 0, false
	}
	return id, true
}

func (s *Server) handleSynapseEventReports(w http.ResponseWriter, r *http.Request) {
	from, ok := queryInt(w, r, "from", 0)
	if !ok {
		return
	}
	limit, ok := queryInt(w, r, "limit", 100)
	if !ok {
		return
	}
	backwards, ok := queryDir(w, r)
	if !ok {
		return
	}
	if r.URL.Query().Get("dir") == "" {
		backwards = true
	}
	reports, total, err := s.db.AdminEventReports(r.Context(), int(from), int(limit), backwards,
		r.URL.Query().Get("user_id"), r.URL.Query().Get("room_id"), r.URL.Query().Get("event_sender_user_id"))
	if err != nil {
		s.writeSynapseAdminError(w, err)
		return
	}
	if reports == nil {
		reports = []store.AdminEventReport{}
	}
	resp := map[string]any{"event_reports": reports, "total": total}
	if int(from+limit) < total {
		resp["next_token"] = from + int64(len(reports))
	}
	writeJSON(w, http.StatusOK, resp)
}

func (s *Server) handleSynapseEventReport(w http.ResponseWriter, r *http.Request) {
	id, ok := parseReportID(w, r)
	if !ok {
		return
	}
	report, err := s.db.AdminEventReport(r.Context(), id)
	if errors.Is(err, core.ErrNotFound) {
		writeMatrixError(w, http.StatusNotFound, ErrCodeNotFound, "Event report not found")
		return
	}
	if err != nil {
		s.writeSynapseAdminError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, report)
}

func (s *Server) handleSynapseDeleteEventReport(w http.ResponseWriter, r *http.Request) {
	id, ok := parseReportID(w, r)
	if !ok {
		return
	}
	deleted, err := s.db.DeleteEventReport(r.Context(), id)
	if err != nil {
		s.writeSynapseAdminError(w, err)
		return
	}
	if !deleted {
		writeMatrixError(w, http.StatusNotFound, ErrCodeNotFound, "Event report not found")
		return
	}
	s.audit(r, "event_report_delete", strconv.FormatInt(id, 10), nil)
	writeJSON(w, http.StatusOK, map[string]any{})
}

func randomRegistrationToken() (string, error) {
	raw := make([]byte, 16)
	if _, err := rand.Read(raw); err != nil {
		return "", err
	}
	return hex.EncodeToString(raw), nil
}

func validRegistrationToken(value string) bool {
	if value == "" || len(value) > 512 {
		return false
	}
	for _, r := range value {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9':
		case strings.ContainsRune("-_~=.+", r):
		default:
			return false
		}
	}
	return true
}

func (s *Server) handleSynapseRegistrationTokens(w http.ResponseWriter, r *http.Request) {
	valid, ok := queryBool(w, r, "valid")
	if !ok {
		return
	}
	tokens, err := s.db.RegistrationTokens(r.Context(), valid, time.Now().UnixMilli())
	if err != nil {
		s.writeSynapseAdminError(w, err)
		return
	}
	if tokens == nil {
		tokens = []store.RegistrationToken{}
	}
	writeJSON(w, http.StatusOK, map[string]any{"registration_tokens": tokens})
}

func (s *Server) handleSynapseCreateRegistrationToken(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Token       string `json:"token"`
		UsesAllowed *int   `json:"uses_allowed"`
		ExpiryTime  *int64 `json:"expiry_time"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxRoomsBodySize)).Decode(&body); err != nil {
		writeMatrixError(w, http.StatusBadRequest, ErrCodeBadJSON, "Invalid JSON")
		return
	}
	if body.UsesAllowed != nil && *body.UsesAllowed < 0 {
		writeMatrixError(w, http.StatusBadRequest, ErrCodeInvalidParam, "uses_allowed must be a non-negative integer or null")
		return
	}
	if body.ExpiryTime != nil && *body.ExpiryTime < time.Now().UnixMilli() {
		writeMatrixError(w, http.StatusBadRequest, ErrCodeInvalidParam, "expiry_time must not be in the past")
		return
	}
	var err error
	if body.Token == "" {
		body.Token, err = randomRegistrationToken()
		if err != nil {
			s.writeSynapseAdminError(w, err)
			return
		}
	}
	if !validRegistrationToken(body.Token) {
		writeMatrixError(w, http.StatusBadRequest, ErrCodeInvalidParam, "Invalid registration token")
		return
	}
	token, err := s.db.CreateRegistrationToken(r.Context(), store.RegistrationToken{
		Token:       body.Token,
		UsesAllowed: body.UsesAllowed, ExpiryTime: body.ExpiryTime,
	})
	if errors.Is(err, core.ErrConflict) {
		writeMatrixError(w, http.StatusBadRequest, ErrCodeInvalidParam, "Token already exists: "+body.Token)
		return
	}
	if err != nil {
		s.writeSynapseAdminError(w, err)
		return
	}
	s.audit(r, "registration_token_create", token.Token, nil)
	writeJSON(w, http.StatusOK, token)
}

func (s *Server) handleSynapseRegistrationToken(w http.ResponseWriter, r *http.Request) {
	token, err := s.db.RegistrationToken(r.Context(), pathParamValue(r, "token"))
	if errors.Is(err, core.ErrNotFound) {
		writeMatrixError(w, http.StatusNotFound, ErrCodeNotFound, "No such registration token")
		return
	}
	if err != nil {
		s.writeSynapseAdminError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, token)
}

func (s *Server) handleSynapseUpdateRegistrationToken(w http.ResponseWriter, r *http.Request) {
	var body map[string]json.RawMessage
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxRoomsBodySize)).Decode(&body); err != nil {
		writeMatrixError(w, http.StatusBadRequest, ErrCodeBadJSON, "Invalid JSON")
		return
	}
	setUses, setExpiry := false, false
	var uses *int
	var expiry *int64
	if raw, present := body["uses_allowed"]; present {
		setUses = true
		if string(raw) != "null" {
			var value int
			if err := json.Unmarshal(raw, &value); err != nil || value < 0 {
				writeMatrixError(w, http.StatusBadRequest, ErrCodeInvalidParam, "uses_allowed must be a non-negative integer or null")
				return
			}
			uses = &value
		}
	}
	if raw, present := body["expiry_time"]; present {
		setExpiry = true
		if string(raw) != "null" {
			var value int64
			if err := json.Unmarshal(raw, &value); err != nil || value < time.Now().UnixMilli() {
				writeMatrixError(w, http.StatusBadRequest, ErrCodeInvalidParam, "expiry_time must be a future integer or null")
				return
			}
			expiry = &value
		}
	}
	value := pathParamValue(r, "token")
	var token store.RegistrationToken
	var err error
	if setUses || setExpiry {
		token, err = s.db.UpdateRegistrationToken(r.Context(), value, setUses, uses, setExpiry, expiry)
	} else {
		token, err = s.db.RegistrationToken(r.Context(), value)
	}
	if errors.Is(err, core.ErrNotFound) {
		writeMatrixError(w, http.StatusNotFound, ErrCodeNotFound, "No such registration token")
		return
	}
	if err != nil {
		s.writeSynapseAdminError(w, err)
		return
	}
	if setUses || setExpiry {
		s.audit(r, "registration_token_update", value, nil)
	}
	writeJSON(w, http.StatusOK, token)
}

func (s *Server) handleSynapseDeleteRegistrationToken(w http.ResponseWriter, r *http.Request) {
	value := pathParamValue(r, "token")
	deleted, err := s.db.DeleteRegistrationToken(r.Context(), value)
	if err != nil {
		s.writeSynapseAdminError(w, err)
		return
	}
	if !deleted {
		writeMatrixError(w, http.StatusNotFound, ErrCodeNotFound, "No such registration token")
		return
	}
	s.audit(r, "registration_token_delete", value, nil)
	writeJSON(w, http.StatusOK, map[string]any{})
}

func (s *Server) handleSynapseProtectMedia(protect bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		mediaID := pathParamValue(r, "mediaId")
		if err := s.db.SetMediaSafe(r.Context(), s.cfg.Matrix.ServerName, mediaID, protect); err != nil {
			s.writeSynapseAdminError(w, err)
			return
		}
		action := "media_protect"
		if !protect {
			action = "media_unprotect"
		}
		s.audit(r, action, "mxc://"+s.cfg.Matrix.ServerName+"/"+mediaID, nil)
		writeJSON(w, http.StatusOK, map[string]any{})
	}
}

func (s *Server) handleSynapseSendServerNotice(w http.ResponseWriter, r *http.Request) {
	var body struct {
		UserID   string          `json:"user_id"`
		Content  json.RawMessage `json:"content"`
		Type     string          `json:"type"`
		StateKey *string         `json:"state_key"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxRoomsBodySize)).Decode(&body); err != nil || body.UserID == "" || len(body.Content) == 0 {
		writeMatrixError(w, http.StatusBadRequest, ErrCodeBadJSON, "user_id and content are required")
		return
	}
	if !strings.HasSuffix(body.UserID, ":"+s.cfg.Matrix.ServerName) {
		writeMatrixError(w, http.StatusBadRequest, ErrCodeUnknown, "Server notices can only be sent to local users")
		return
	}
	if _, err := s.auth.UserByID(r.Context(), body.UserID); err != nil {
		writeMatrixError(w, http.StatusNotFound, ErrCodeNotFound, "User not found")
		return
	}

	s.serverNoticeMu.Lock()
	defer s.serverNoticeMu.Unlock()
	noticeUser, err := s.db.EnsureServerNoticeUser(r.Context(), s.cfg.Matrix.ServerName)
	if err != nil {
		s.writeSynapseAdminError(w, err)
		return
	}
	roomID, err := s.db.ServerNoticeRoom(r.Context(), body.UserID)
	if err != nil {
		s.writeSynapseAdminError(w, err)
		return
	}
	if roomID == "" {
		roomID, err = s.rooms.CreateRoom(r.Context(), core.CreateRoomRequest{
			Creator: noticeUser, Name: "Server Notices",
			Preset: "private_chat", Invite: []string{body.UserID}, IsDirect: true,
		})
		if err != nil {
			s.writeSynapseAdminError(w, err)
			return
		}
		if err := s.db.SetServerNoticeRoom(r.Context(), body.UserID, roomID); err != nil {
			s.writeSynapseAdminError(w, err)
			return
		}
	}

	txnID := pathParamValue(r, "txnId")
	if txnID == "" {
		txnID, err = randomRegistrationToken()
		if err != nil {
			s.writeSynapseAdminError(w, err)
			return
		}
	}
	eventType := body.Type
	if eventType == "" {
		eventType = "m.room.message"
	}
	var eventID string
	if body.StateKey != nil {
		eventID, _, err = s.rooms.SendState(r.Context(), noticeUser, "SERVER_NOTICES", roomID, eventType, *body.StateKey, txnID, body.Content)
	} else {
		eventID, _, err = s.rooms.SendMessage(r.Context(), noticeUser, "SERVER_NOTICES", roomID, eventType, txnID, body.Content)
	}
	if err != nil {
		s.writeSynapseAdminError(w, err)
		return
	}
	s.audit(r, "server_notice", body.UserID, map[string]any{"room_id": roomID, "event_id": eventID})
	writeJSON(w, http.StatusOK, map[string]string{"event_id": eventID})
}
