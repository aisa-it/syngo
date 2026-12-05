package api

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/aisa-it/syngo/internal/core"
)

// Отложенные события MSC4140 (Element Call) - как в Synapse 1.165:
//   - постановка: ?org.matrix.msc4140.delay=<мс> у PUT /send и PUT /state и
//     PUT /unstable/org.matrix.msc4140/rooms/{roomId}/delayed_event/{type}/{txnId};
//   - управление: /unstable/org.matrix.msc4140/delayed_events[/{delay_id}[/cancel|restart|send]].

const (
	// delayParam - query-параметр задержки у /send и /state.
	delayParam = "org.matrix.msc4140.delay"
	// errCodeDelayTooLarge - задержка больше max_event_delay_duration.
	errCodeDelayTooLarge = "ORG.MATRIX.MSC4140_DELAY_TOO_LARGE"
	// msgDelayedEventsDisabled - отказ, когда отложенные события выключены.
	msgDelayedEventsDisabled = "Sending delayed events is disabled on this homeserver"
	// delayedEventsPrefix - unstable-префикс управления.
	delayedEventsPrefix = "/unstable/org.matrix.msc4140"
)

// newDelayedEvents - сервис отложенных событий; отправка - от имени пользователя
// с рассылкой push и пробуждением /sync, как у клиентских /send и /state.
func (s *Server) newDelayedEvents() *core.DelayedEventsService {
	return core.NewDelayedEventsService(s.db, s.rooms, core.DelayedEventsOptions{
		MaxDelay:   s.cfg.DelayedEvents.MaxEventDelayDuration.Std(),
		MaxPerUser: s.cfg.DelayedEvents.MaxPerUser,
		Log:        s.log,
	}, s.sendDelayedEvent)
}

// StartDelayedEvents запускает отправку отложенных событий (если они включены).
// Останавливает CloseDelayedEvents.
func (s *Server) StartDelayedEvents() {
	if !s.delayed.Enabled() || s.delayedStop != nil {
		return
	}

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	s.delayedStop, s.delayedDone = cancel, done

	go func() {
		defer close(done)

		s.delayed.Run(ctx)
	}()
}

// CloseDelayedEvents останавливает отправку отложенных событий (до закрытия БД).
func (s *Server) CloseDelayedEvents(ctx context.Context) error {
	if s.delayedStop == nil {
		return nil
	}

	s.delayedStop()

	select {
	case <-s.delayedDone:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// sendDelayedEvent отправляет отложенное событие. Ключ транзакции - delay_id:
// повторная отправка после рестарта посреди отправки не дает второго события.
func (s *Server) sendDelayedEvent(ctx context.Context, ev core.DelayedEvent) error {
	txnID := "delayed:" + ev.DelayID

	// Shadow ban: событие «уходит» без действия (ShadowBanError в _send_event
	// Synapse), смена своего членства - как обычно.
	if ev.Type != "m.room.member" {
		if banned, err := s.db.UserShadowBanned(ctx, ev.UserID); err != nil || banned {
			return err
		}
	}

	if ev.StateKey != nil {
		eventID, duplicate, err := s.rooms.SendState(ctx, ev.UserID, ev.DeviceID, ev.RoomID, ev.Type, *ev.StateKey, txnID, ev.Content)
		if err != nil || duplicate {
			return err
		}

		s.dispatchStoredPush(ctx, ev.RoomID, eventID)
		s.eventsWritten(ctx)

		return nil
	}

	eventID, duplicate, err := s.rooms.SendMessage(ctx, ev.UserID, ev.DeviceID, ev.RoomID, ev.Type, txnID, ev.Content)
	if err != nil || duplicate {
		return err
	}

	s.dispatchPushes(ctx, core.Event{EventID: eventID, RoomID: ev.RoomID, Type: ev.Type, Sender: ev.UserID, Content: ev.Content})
	s.eventsWritten(ctx)

	return nil
}

// requestedDelay - ?org.matrix.msc4140.delay: ok == false - параметра нет;
// ответ уже записан, если written.
func (s *Server) requestedDelay(w http.ResponseWriter, r *http.Request) (delay time.Duration, ok, written bool) {
	raw, present := r.URL.Query()[delayParam]
	if !present {
		return 0, false, false
	}

	if !s.delayed.Enabled() {
		writeMatrixError(w, http.StatusForbidden, ErrCodeForbidden, msgDelayedEventsDisabled)

		return 0, false, true
	}

	ms, err := strconv.ParseInt(raw[0], 10, 64)
	if err != nil {
		writeMatrixError(w, http.StatusBadRequest, ErrCodeInvalidParam, "Query parameter "+delayParam+" must be an integer")

		return 0, false, true
	}

	if ms <= 0 {
		writeMatrixError(w, http.StatusBadRequest, ErrCodeInvalidParam,
			"Query parameter "+delayParam+" must be an integer greater than zero.")

		return 0, false, true
	}

	return time.Duration(ms) * time.Millisecond, true, false
}

// addDelayedEvent ставит событие и отвечает {"delay_id"}.
func (s *Server) addDelayedEvent(w http.ResponseWriter, r *http.Request, req core.AddDelayedEventRequest) {
	delayID, err := s.delayed.Add(r.Context(), req)
	if err != nil {
		s.writeDelayedEventError(w, err)

		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"delay_id": delayID})
}

// writeDelayedEventError - ошибки отложенных событий в коды Synapse.
func (s *Server) writeDelayedEventError(w http.ResponseWriter, err error) {
	var (
		tooLarge *core.DelayTooLargeError
		limit    *core.DelayedEventsLimitError
	)

	switch {
	case errors.Is(err, core.ErrDelayedEventsDisabled):
		writeMatrixError(w, http.StatusForbidden, ErrCodeForbidden, msgDelayedEventsDisabled)
	case errors.As(err, &tooLarge):
		writeMatrixError(w, http.StatusBadRequest, errCodeDelayTooLarge, tooLarge.Error())
	case errors.As(err, &limit):
		body := map[string]any{"errcode": "M_LIMIT_EXCEEDED", "error": "The maximum number of delayed events has been reached."}
		if limit.RetryAfter > 0 {
			body["retry_after_ms"] = limit.RetryAfter.Milliseconds()
			w.Header().Set("Retry-After", strconv.FormatInt(int64(limit.RetryAfter.Seconds()+0.999), 10))
		}

		writeJSON(w, http.StatusTooManyRequests, body)
	default:
		s.writeRoomError(w, err)
	}
}

// handleRoomDelayedEvent - PUT .../rooms/{roomId}/delayed_event/{eventType}/{txnId}:
// тело {delay_ms, content, state_key?}.
func (s *Server) handleRoomDelayedEvent(w http.ResponseWriter, r *http.Request) {
	session, ok := sessionFrom(r.Context())
	if !ok {
		writeMatrixError(w, http.StatusUnauthorized, ErrCodeMissingToken, "Missing access token")

		return
	}

	if !s.delayed.Enabled() {
		writeMatrixError(w, http.StatusForbidden, ErrCodeForbidden, msgDelayedEventsDisabled)

		return
	}

	var body struct {
		DelayMs  *json.Number    `json:"delay_ms"`
		Content  json.RawMessage `json:"content"`
		StateKey *string         `json:"state_key"`
	}

	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxRoomsBodySize))
	decoder.UseNumber()

	if err := decoder.Decode(&body); err != nil {
		writeMatrixError(w, http.StatusBadRequest, ErrCodeNotJSON, "Could not parse request body")

		return
	}

	delayMs, err := strconv.ParseInt(string(derefNumber(body.DelayMs)), 10, 64)
	if err != nil || delayMs <= 0 {
		writeMatrixError(w, http.StatusBadRequest, ErrCodeBadJSON, "delay_ms must be a positive integer")

		return
	}

	content, err := normalizeJSON(body.Content)
	if err != nil || len(body.Content) == 0 || body.Content[0] != '{' {
		writeMatrixError(w, http.StatusBadRequest, ErrCodeBadJSON, "content must be a JSON object")

		return
	}

	roomID := roomIDParam(r)
	eventType := pathParamValue(r, "eventType")

	s.addDelayedEvent(w, r, core.AddDelayedEventRequest{
		UserID: session.UserID, DeviceID: session.DeviceID, RoomID: roomID, Type: eventType,
		StateKey: body.StateKey, Content: content, Delay: time.Duration(delayMs) * time.Millisecond,
		TxnID: "delayed_event:" + roomID + ":" + eventType + ":" + pathParamValue(r, "txnId"),
	})
}

func derefNumber(n *json.Number) json.Number {
	if n == nil {
		return ""
	}

	return *n
}

// delayedEventView - отложенное событие в формате ответа Synapse.
func delayedEventView(ev core.DelayedEvent, legacy bool) map[string]any {
	view := map[string]any{
		"delay_id": ev.DelayID, "room_id": ev.RoomID, "type": ev.Type, "content": ev.Content,
		"delay_ms": ev.Delay.Milliseconds(), "delayed_since_ts": ev.DelayedSinceTS(),
	}

	if ev.StateKey != nil {
		view["state_key"] = *ev.StateKey
	}

	// Поля ранних редакций MSC4140 в списке (Synapse отдает их для старых клиентов).
	if legacy {
		view["delay"] = ev.Delay.Milliseconds()
		view["running_since"] = ev.DelayedSinceTS()
	}

	return view
}

// handleDelayedEvents - GET .../delayed_events: отложенные события пользователя.
func (s *Server) handleDelayedEvents(w http.ResponseWriter, r *http.Request) {
	session, _ := sessionFrom(r.Context())

	events, err := s.delayed.List(r.Context(), session.UserID)
	if err != nil {
		s.writeDelayedEventError(w, err)

		return
	}

	out := make([]map[string]any, 0, len(events))
	for i := range events {
		out = append(out, delayedEventView(events[i], true))
	}

	writeJSON(w, http.StatusOK, map[string]any{"delayed_events": out})
}

// handleDelayedEvent - GET .../delayed_events/{delayId}.
func (s *Server) handleDelayedEvent(w http.ResponseWriter, r *http.Request) {
	session, _ := sessionFrom(r.Context())

	ev, err := s.delayed.Get(r.Context(), session.UserID, pathParamValue(r, "delayId"))
	if err != nil {
		s.writeDelayedEventError(w, err)

		return
	}

	writeJSON(w, http.StatusOK, delayedEventView(ev, false))
}

// handleUpdateDelayedEvent - POST .../delayed_events/{delayId} с {"action"}.
func (s *Server) handleUpdateDelayedEvent(w http.ResponseWriter, r *http.Request) {
	var body map[string]json.RawMessage
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxRoomsBodySize)).Decode(&body); err != nil || body == nil {
		writeMatrixError(w, http.StatusBadRequest, ErrCodeNotJSON, "Content not JSON.")

		return
	}

	raw, present := body["action"]
	if !present {
		writeMatrixError(w, http.StatusBadRequest, ErrCodeMissingParam, "'action' is missing")

		return
	}

	var action string
	_ = json.Unmarshal(raw, &action)

	switch action {
	case "cancel", "restart", "send":
		s.delayedAction(w, r, action)
	default:
		writeMatrixError(w, http.StatusBadRequest, ErrCodeInvalidParam, "'action' is not one of 'cancel', 'restart', 'send'")
	}
}

// delayedActionHandler - POST .../delayed_events/{delayId}/{cancel|restart|send}.
func (s *Server) delayedActionHandler(action string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) { s.delayedAction(w, r, action) }
}

func (s *Server) delayedAction(w http.ResponseWriter, r *http.Request, action string) {
	session, _ := sessionFrom(r.Context())
	delayID := pathParamValue(r, "delayId")

	var err error

	switch action {
	case "cancel":
		err = s.delayed.Cancel(r.Context(), session.UserID, delayID)
	case "restart":
		err = s.delayed.Restart(r.Context(), session.UserID, delayID)
	default:
		err = s.delayed.SendNow(r.Context(), session.UserID, delayID)
	}

	if err != nil {
		s.writeDelayedEventError(w, err)

		return
	}

	writeJSON(w, http.StatusOK, map[string]any{})
}

// registerDelayedEventRoutes - управление отложенными событиями (unstable MSC4140).
func (s *Server) registerDelayedEventRoutes(r chi.Router) {
	// Без БД сервиса нет: маршруты не регистрируются (как и прочие с хранилищем).
	if s.delayed == nil {
		return
	}

	r.Route(delayedEventsPrefix, func(r chi.Router) {
		r.Use(s.requireAuth)
		r.With(s.rateLimit(limitSend, userOrIPKey)).
			Put("/rooms/{roomId}/delayed_event/{eventType}/{txnId}", s.handleRoomDelayedEvent)

		r.Group(func(r chi.Router) {
			r.Use(s.rateLimit(limitDelayedEventMgmt, userOrIPKey))
			r.Get("/delayed_events", s.handleDelayedEvents)
			r.Get("/delayed_events/{delayId}", s.handleDelayedEvent)
			r.Post("/delayed_events/{delayId}", s.handleUpdateDelayedEvent)
			r.Post("/delayed_events/{delayId}/cancel", s.delayedActionHandler("cancel"))
			r.Post("/delayed_events/{delayId}/restart", s.delayedActionHandler("restart"))
			r.Post("/delayed_events/{delayId}/send", s.delayedActionHandler("send"))
		})
	})
}

// handleRTCTransports - GET /_matrix/client/v1/rtc/transports (MSC4143, стабильный):
// транспорты MatrixRTC из matrix_rtc.transports.
func (s *Server) handleRTCTransports(w http.ResponseWriter, _ *http.Request) {
	transports := s.cfg.MatrixRTC.Transports
	if transports == nil {
		transports = []map[string]any{}
	}

	writeJSON(w, http.StatusOK, map[string]any{"transports": transports})
}

// handleRTCTransportsUnstable - GET /unstable/org.matrix.msc4143/rtc/transports:
// {"rtc_transports": [...]}, без транспортов - {} (как в Synapse).
func (s *Server) handleRTCTransportsUnstable(w http.ResponseWriter, _ *http.Request) {
	if len(s.cfg.MatrixRTC.Transports) == 0 {
		writeJSON(w, http.StatusOK, map[string]any{})

		return
	}

	writeJSON(w, http.StatusOK, map[string]any{"rtc_transports": s.cfg.MatrixRTC.Transports})
}
