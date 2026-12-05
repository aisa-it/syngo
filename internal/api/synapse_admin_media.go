package api

import (
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/aisa-it/syngo/internal/core"
	"github.com/aisa-it/syngo/internal/media"
)

// Медиа Admin API Synapse: медиа комнаты, карантин, удаление, очистка кеша
// чужих медиа и статистика по пользователям.

func (s *Server) registerSynapseAdminMediaRoutes(r chi.Router, v1 string) {
	r.Get(v1+"/room/{roomId}/media", s.handleSynapseRoomMedia)
	r.Post(v1+"/media/quarantine/{serverName}/{mediaId}", s.handleSynapseQuarantine(true))
	r.Post(v1+"/media/unquarantine/{serverName}/{mediaId}", s.handleSynapseQuarantine(false))
	r.Delete(v1+"/media/{serverName}/{mediaId}", s.handleSynapseDeleteMedia)
	r.Post(v1+"/purge_media_cache", s.handleSynapsePurgeMediaCache)
	r.Get(v1+"/statistics/users/media", s.handleSynapseUsersMedia)
}

// handleSynapseRoomMedia - GET /v1/room/{roomId}/media: mxc из событий комнаты,
// свои и чужие.
func (s *Server) handleSynapseRoomMedia(w http.ResponseWriter, r *http.Request) {
	uris, err := s.db.RoomMediaURIs(r.Context(), pathParamValue(r, "roomId"))
	if err != nil {
		s.writeSynapseAdminError(w, err)

		return
	}

	local, remote := []string{}, []string{}
	prefix := "mxc://" + s.cfg.Matrix.ServerName + "/"

	for _, uri := range uris {
		if strings.HasPrefix(uri, prefix) {
			local = append(local, uri)
		} else {
			remote = append(remote, uri)
		}
	}

	writeJSON(w, http.StatusOK, map[string]any{"local": local, "remote": remote})
}

// handleSynapseQuarantine - POST /v1/media/(un)quarantine/{serverName}/{mediaId}:
// медиа в карантине не скачивается; незнакомое медиа - без ошибки (как в Synapse).
func (s *Server) handleSynapseQuarantine(quarantine bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		serverName, mediaID := pathParamValue(r, "serverName"), pathParamValue(r, "mediaId")

		by := ""
		if quarantine {
			by = adminActor(r)
		}

		if err := s.db.SetMediaQuarantine(r.Context(), serverName, mediaID, by); err != nil && !errors.Is(err, core.ErrNotFound) {
			s.writeSynapseAdminError(w, err)

			return
		}

		action := "media_quarantine"
		if !quarantine {
			action = "media_unquarantine"
		}

		s.audit(r, action, "mxc://"+serverName+"/"+mediaID, nil)
		writeJSON(w, http.StatusOK, map[string]any{})
	}
}

// handleSynapseDeleteMedia - DELETE /v1/media/{serverName}/{mediaId}: только свои медиа.
func (s *Server) handleSynapseDeleteMedia(w http.ResponseWriter, r *http.Request) {
	serverName, mediaID := pathParamValue(r, "serverName"), pathParamValue(r, "mediaId")
	if serverName != s.cfg.Matrix.ServerName {
		writeMatrixError(w, http.StatusBadRequest, ErrCodeUnknown, "Can only delete local media")

		return
	}

	if s.media == nil {
		writeMatrixError(w, http.StatusNotFound, ErrCodeNotFound, "Unknown media")

		return
	}

	if err := s.media.Delete(r.Context(), serverName, mediaID); err != nil {
		if errors.Is(err, media.ErrNotFound) {
			writeMatrixError(w, http.StatusNotFound, ErrCodeNotFound, "Unknown media")

			return
		}

		s.writeSynapseAdminError(w, err)

		return
	}

	s.audit(r, "media_delete", "mxc://"+serverName+"/"+mediaID, nil)
	writeJSON(w, http.StatusOK, map[string]any{"deleted_media": []string{mediaID}, "total": 1})
}

// handleSynapsePurgeMediaCache - POST /v1/purge_media_cache?before_ts=<мс>:
// удаляет кеш чужих медиа без обращений с before_ts.
func (s *Server) handleSynapsePurgeMediaCache(w http.ResponseWriter, r *http.Request) {
	if r.URL.Query().Get("before_ts") == "" {
		writeMatrixError(w, http.StatusBadRequest, ErrCodeMissingParam, "Missing integer query parameter 'before_ts'")

		return
	}

	beforeTS, ok := queryInt(w, r, "before_ts", 0)
	if !ok {
		return
	}

	if beforeTS < 30_000_000_000 {
		writeMatrixError(w, http.StatusBadRequest, ErrCodeInvalidParam,
			"Query parameter before_ts you provided is from the year 1970. Double check that you are providing a timestamp in milliseconds.")

		return
	}

	deleted := 0

	if s.media != nil {
		var err error
		if deleted, err = s.media.PurgeRemoteCache(r.Context(), time.UnixMilli(beforeTS)); err != nil {
			s.writeSynapseAdminError(w, err)

			return
		}
	}

	s.audit(r, "purge_media_cache", "", map[string]any{"before_ts": beforeTS, "deleted": deleted})
	writeJSON(w, http.StatusOK, map[string]int{"deleted": deleted})
}

// synapseMediaUsageOrders - order_by статистики медиа (UserSortOrder Synapse).
var synapseMediaUsageOrders = map[string]string{"user_id": "", "displayname": "", "media_length": "", "media_count": ""}

// handleSynapseUsersMedia - GET /v1/statistics/users/media.
func (s *Server) handleSynapseUsersMedia(w http.ResponseWriter, r *http.Request) {
	orderBy, ok := queryEnum(w, r, "order_by", "user_id", synapseMediaUsageOrders)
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

	fromTS, ok := queryInt(w, r, "from_ts", 0)
	if !ok {
		return
	}

	var untilTS *int64

	if r.URL.Query().Get("until_ts") != "" {
		until, ok := queryInt(w, r, "until_ts", 0)
		if !ok {
			return
		}

		if until <= fromTS {
			writeMatrixError(w, http.StatusBadRequest, ErrCodeInvalidParam, "Query parameter until_ts must be greater than from_ts.")

			return
		}

		untilTS = &until
	}

	if values, present := r.URL.Query()["search_term"]; present && values[0] == "" {
		writeMatrixError(w, http.StatusBadRequest, ErrCodeInvalidParam, "Query parameter search_term cannot be an empty string.")

		return
	}

	backwards, ok := queryDir(w, r)
	if !ok {
		return
	}

	usage, total, err := s.db.UsersMediaUsage(r.Context(), core.MediaUsageFilter{
		From: int(from), Limit: int(limit), FromTS: fromTS, UntilTS: untilTS,
		SearchTerm: r.URL.Query().Get("search_term"), OrderBy: orderBy, Backwards: backwards,
	})
	if err != nil {
		s.writeSynapseAdminError(w, err)

		return
	}

	users := make([]map[string]any, 0, len(usage))
	for _, u := range usage {
		users = append(users, map[string]any{
			"user_id": u.UserID, "displayname": u.DisplayName, "media_count": u.MediaCount, "media_length": u.MediaLength,
		})
	}

	resp := map[string]any{"users": users, "total": total}
	if int(from+limit) < total {
		resp["next_token"] = int(from) + len(usage)
	}

	writeJSON(w, http.StatusOK, resp)
}
