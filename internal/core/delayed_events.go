package core

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"time"
)

// Отложенные события MSC4140 (Element Call). Клиент ставит событие с задержкой,
// сервер отправляет его от имени пользователя, если клиент раньше не отменил его
// (cancel), не отодвинул (restart) и не отправил сам (send). Так Element Call
// гарантирует выход из звонка (пустое состояние m.call.member), когда клиент
// пропал. Поведение - как DelayedEventsHandler Synapse 1.165.

var (
	// ErrDelayedEventsDisabled - отложенные события выключены (403 M_FORBIDDEN).
	ErrDelayedEventsDisabled = errors.New("core: delayed events are disabled")
	// ErrDelayTooLarge - задержка больше max_event_delay_duration
	// (400 ORG.MATRIX.MSC4140_DELAY_TOO_LARGE).
	ErrDelayTooLarge = errors.New("core: delay too large")
)

// DelayedEventsLimitError - у пользователя уже max_per_user отложенных событий
// (429 M_LIMIT_EXCEEDED). RetryAfter - когда освободится место (0 - неизвестно).
type DelayedEventsLimitError struct {
	RetryAfter time.Duration
}

func (e *DelayedEventsLimitError) Error() string {
	return "core: the maximum number of delayed events has been reached"
}

// DelayTooLargeError - задержка больше разрешенной; текст - как у Synapse.
type DelayTooLargeError struct {
	Requested, Max time.Duration
}

func (e *DelayTooLargeError) Error() string {
	return fmt.Sprintf("The requested delay (%dms) exceeds the allowed maximum (%dms)",
		e.Requested.Milliseconds(), e.Max.Milliseconds())
}

// Unwrap дает errors.Is(err, ErrDelayTooLarge).
func (e *DelayTooLargeError) Unwrap() error { return ErrDelayTooLarge }

// DelayedEvent - отложенное событие.
type DelayedEvent struct {
	DelayID  string
	UserID   string
	DeviceID string
	RoomID   string
	Type     string
	// StateKey - nil у обычного события.
	StateKey *string
	Content  json.RawMessage
	Delay    time.Duration
	// SendTS - когда отправить (мс).
	SendTS int64
	// TxnID - txn_id запроса постановки (повтор возвращает тот же delay_id).
	TxnID string
}

// DelayedSinceTS - с какого момента идет задержка (send_ts - delay), мс.
func (e DelayedEvent) DelayedSinceTS() int64 {
	return e.SendTS - e.Delay.Milliseconds()
}

// DelayedEventStore - хранилище отложенных событий.
type DelayedEventStore interface {
	// InsertDelayedEvent пишет событие, если у пользователя меньше limit
	// отложенных; при txn_id, который уже есть у устройства, возвращает
	// существующее. Иначе - *DelayedEventsLimitError.
	InsertDelayedEvent(ctx context.Context, ev DelayedEvent, limit int) (DelayedEvent, error)
	// DelayedEvent - еще не отправляемое событие пользователя (ErrNotFound).
	DelayedEvent(ctx context.Context, userID, delayID string) (DelayedEvent, error)
	// DelayedEvents - еще не отправляемые события пользователя по send_ts.
	DelayedEvents(ctx context.Context, userID string) ([]DelayedEvent, error)
	// CancelDelayedEvent удаляет еще не отправляемое событие (ErrNotFound).
	CancelDelayedEvent(ctx context.Context, userID, delayID string) error
	// RestartDelayedEvent переносит отправку на now + delay (ErrNotFound).
	RestartDelayedEvent(ctx context.Context, userID, delayID string, now int64) error
	// TakeDelayedEvent помечает событие пользователя отправляемым (ErrNotFound).
	TakeDelayedEvent(ctx context.Context, userID, delayID string) (DelayedEvent, error)
	// TakeDueDelayedEvents помечает отправляемыми события с send_ts <= now (по
	// send_ts); reprocess - и уже помеченные (рестарт посреди отправки).
	TakeDueDelayedEvents(ctx context.Context, now int64, reprocess bool) ([]DelayedEvent, error)
	// DeleteDelayedEvent удаляет отправленное событие.
	DeleteDelayedEvent(ctx context.Context, delayID string) error
	// DeleteTakenDelayedStateEvents удаляет помеченные события того же ключа
	// состояния: после отправки одного остальные уже не нужны.
	DeleteTakenDelayedStateEvents(ctx context.Context, roomID, eventType, stateKey string) error
	// NextDelayedEventSendTS - ближайший send_ts еще не отправляемых.
	NextDelayedEventSendTS(ctx context.Context) (int64, bool, error)
}

// DelayedEventSender отправляет событие от имени пользователя (api: SendMessage
// или SendState и рассылка push и /sync).
type DelayedEventSender func(ctx context.Context, ev DelayedEvent) error

// DelayedEventsOptions - лимиты (max_event_delay_duration и
// msc4140_max_delayed_events_per_user в Synapse). Отложенные события включены,
// если оба больше нуля.
type DelayedEventsOptions struct {
	MaxDelay   time.Duration
	MaxPerUser int
	Log        *slog.Logger
}

// DelayedEventsService - постановка, управление и отправка отложенных событий.
type DelayedEventsService struct {
	store DelayedEventStore
	rooms *RoomService
	opts  DelayedEventsOptions
	now   func() time.Time
	send  DelayedEventSender
	log   *slog.Logger
	// wake будит цикл отправки: ближайший send_ts мог измениться.
	wake chan struct{}
}

// NewDelayedEventsService создает сервис; send - отправка от имени пользователя.
func NewDelayedEventsService(store DelayedEventStore, rooms *RoomService, opts DelayedEventsOptions,
	send DelayedEventSender,
) *DelayedEventsService {
	log := opts.Log
	if log == nil {
		log = slog.Default()
	}

	return &DelayedEventsService{
		store: store, rooms: rooms, opts: opts, now: time.Now, send: send, log: log,
		wake: make(chan struct{}, 1),
	}
}

// Enabled - отложенные события включены (org.matrix.msc4140 в unstable_features).
func (d *DelayedEventsService) Enabled() bool {
	return d != nil && d.opts.MaxDelay > 0 && d.opts.MaxPerUser > 0
}

// Limits - max_delay_ms и max_scheduled для /capabilities.
func (d *DelayedEventsService) Limits() (maxDelay time.Duration, maxPerUser int) {
	if d == nil {
		return 0, 0
	}

	return d.opts.MaxDelay, d.opts.MaxPerUser
}

// AddDelayedEventRequest - постановка отложенного события.
type AddDelayedEventRequest struct {
	UserID, DeviceID, RoomID, Type string
	StateKey                       *string
	Content                        json.RawMessage
	Delay                          time.Duration
	TxnID                          string
}

// Add ставит событие и возвращает delay_id. Событие, которое нельзя отправить
// сейчас, не ставится (правила авторизации по текущему состоянию), кроме смены
// своего членства: ее правила проверяются при отправке (как в Synapse).
func (d *DelayedEventsService) Add(ctx context.Context, req AddDelayedEventRequest) (string, error) {
	if !d.Enabled() {
		return "", ErrDelayedEventsDisabled
	}

	if req.Delay <= 0 {
		return "", requestError(ErrInvalidParam, "The delay must be an integer greater than zero.")
	}

	if req.Delay > d.opts.MaxDelay {
		return "", &DelayTooLargeError{Requested: req.Delay, Max: d.opts.MaxDelay}
	}

	ownMembership := req.Type == "m.room.member" && req.StateKey != nil && *req.StateKey == req.UserID
	if ownMembership {
		if err := validateEvent(req.Type, req.Content); err != nil {
			return "", err
		}
	} else if err := d.rooms.CheckSend(ctx, req.UserID, req.RoomID, req.Type, req.StateKey, req.Content); err != nil {
		return "", err
	}

	delayID, err := newDelayID()
	if err != nil {
		return "", err
	}

	stored, err := d.store.InsertDelayedEvent(ctx, DelayedEvent{
		DelayID: delayID, UserID: req.UserID, DeviceID: req.DeviceID, RoomID: req.RoomID, Type: req.Type,
		StateKey: req.StateKey, Content: req.Content, Delay: req.Delay,
		SendTS: d.now().UnixMilli() + req.Delay.Milliseconds(), TxnID: req.TxnID,
	}, d.opts.MaxPerUser)
	if err != nil {
		return "", err
	}

	d.Wake()

	return stored.DelayID, nil
}

// Get - отложенное событие пользователя.
func (d *DelayedEventsService) Get(ctx context.Context, userID, delayID string) (DelayedEvent, error) {
	return d.store.DelayedEvent(ctx, userID, delayID)
}

// List - отложенные события пользователя по времени отправки.
func (d *DelayedEventsService) List(ctx context.Context, userID string) ([]DelayedEvent, error) {
	return d.store.DelayedEvents(ctx, userID)
}

// Cancel отменяет отправку.
func (d *DelayedEventsService) Cancel(ctx context.Context, userID, delayID string) error {
	if err := d.store.CancelDelayedEvent(ctx, userID, delayID); err != nil {
		return err
	}

	d.Wake()

	return nil
}

// Restart отсчитывает задержку заново с текущего момента.
func (d *DelayedEventsService) Restart(ctx context.Context, userID, delayID string) error {
	if err := d.store.RestartDelayedEvent(ctx, userID, delayID, d.now().UnixMilli()); err != nil {
		return err
	}

	d.Wake()

	return nil
}

// SendNow отправляет событие сразу, не дожидаясь задержки. Ошибка отправки
// (например, правила авторизации) возвращается клиенту, событие удаляется.
func (d *DelayedEventsService) SendNow(ctx context.Context, userID, delayID string) error {
	ev, err := d.store.TakeDelayedEvent(ctx, userID, delayID)
	if err != nil {
		return err
	}

	d.Wake()

	return d.deliver(ctx, ev)
}

// deliver отправляет помеченное событие и удаляет его в любом случае: повтор
// той же ошибки бессмысленен, а клиент узнает о выходе из звонка по состоянию.
func (d *DelayedEventsService) deliver(ctx context.Context, ev DelayedEvent) error {
	sendErr := d.send(ctx, ev)

	if err := d.store.DeleteDelayedEvent(context.WithoutCancel(ctx), ev.DelayID); err != nil {
		d.log.WarnContext(ctx, "delayed events: delete sent event failed", "delay_id", ev.DelayID, "error", err)
	}

	return sendErr
}

// Wake будит цикл отправки (ближайшее время отправки могло измениться).
func (d *DelayedEventsService) Wake() {
	if d == nil {
		return
	}

	select {
	case d.wake <- struct{}{}:
	default:
	}
}

// Run - цикл отправки: при старте отправляет все просроченные (и помеченные до
// рестарта), затем спит до ближайшего send_ts или пробуждения. Завершается с ctx.
func (d *DelayedEventsService) Run(ctx context.Context) {
	reprocess := true

	for {
		d.sendDue(ctx, reprocess)
		reprocess = false

		wait := time.Hour

		if next, ok, err := d.store.NextDelayedEventSendTS(ctx); err != nil {
			if ctx.Err() != nil {
				return
			}

			d.log.WarnContext(ctx, "delayed events: next send time failed", "error", err)

			wait = 5 * time.Second
		} else if ok {
			wait = max(time.Duration(next-d.now().UnixMilli())*time.Millisecond, 0)
		}

		timer := time.NewTimer(wait)

		select {
		case <-ctx.Done():
			timer.Stop()

			return
		case <-d.wake:
			timer.Stop()
		case <-timer.C:
		}
	}
}

// sendDue отправляет просроченные события. Из нескольких событий одного ключа
// состояния в пачке уходит первое, остальные удаляются (как _send_events Synapse).
func (d *DelayedEventsService) sendDue(ctx context.Context, reprocess bool) {
	events, err := d.store.TakeDueDelayedEvents(ctx, d.now().UnixMilli(), reprocess)
	if err != nil {
		if ctx.Err() == nil {
			d.log.WarnContext(ctx, "delayed events: take due events failed", "error", err)
		}

		return
	}

	type stateKey struct{ room, kind, key string }

	sent := map[stateKey]bool{}

	for i := range events {
		ev := &events[i]

		var key stateKey
		if ev.StateKey != nil {
			key = stateKey{ev.RoomID, ev.Type, *ev.StateKey}
			if sent[key] {
				continue
			}
		}

		if err := d.deliver(ctx, *ev); err != nil {
			d.log.WarnContext(ctx, "delayed events: send failed", "delay_id", ev.DelayID, "room_id", ev.RoomID,
				"type", ev.Type, "error", err)
		}

		if ev.StateKey != nil {
			sent[key] = true

			if err := d.store.DeleteTakenDelayedStateEvents(ctx, key.room, key.kind, key.key); err != nil {
				d.log.WarnContext(ctx, "delayed events: delete duplicate state events failed", "error", err)
			}
		}
	}
}

// newDelayID - непрозрачный delay_id (как syd_<20 случайных символов> Synapse).
func newDelayID() (string, error) {
	const alphabet = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ"

	buf := make([]byte, 20)
	if _, err := rand.Read(buf); err != nil {
		return "", fmt.Errorf("core: delay id: %w", err)
	}

	for i := range buf {
		buf[i] = alphabet[int(buf[i])%len(alphabet)]
	}

	return "syd_" + string(buf), nil
}
