package store

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/aisa-it/syngo/internal/core"
)

var _ core.DelayedEventStore = (*DB)(nil)

// delayedEventColumns - колонки отложенного события в порядке scanDelayedEvent.
const delayedEventColumns = `delay_id, user_id, coalesce(device_id, ''), room_id, event_type, state_key,
	content, delay_ms, send_ts, coalesce(txn_id, '')`

func scanDelayedEvent(row pgx.Row) (core.DelayedEvent, error) {
	var (
		ev      core.DelayedEvent
		content []byte
		delayMs int64
	)

	if err := row.Scan(&ev.DelayID, &ev.UserID, &ev.DeviceID, &ev.RoomID, &ev.Type, &ev.StateKey,
		&content, &delayMs, &ev.SendTS, &ev.TxnID); err != nil {
		return core.DelayedEvent{}, err
	}

	ev.Content = content
	ev.Delay = time.Duration(delayMs) * time.Millisecond

	return ev, nil
}

func collectDelayedEvents(rows pgx.Rows) ([]core.DelayedEvent, error) {
	defer rows.Close()

	var out []core.DelayedEvent

	for rows.Next() {
		ev, err := scanDelayedEvent(rows)
		if err != nil {
			return nil, err
		}

		out = append(out, ev)
	}

	return out, rows.Err()
}

func nullIfEmpty(value string) *string {
	if value == "" {
		return nil
	}

	return &value
}

// InsertDelayedEvent пишет отложенное событие. Повтор txn_id того же устройства
// возвращает уже стоящее событие. Лимит - на все события пользователя, включая
// отправляемые (как в Synapse); при превышении RetryAfter - когда отправится
// событие, после которого место освободится.
func (db *DB) InsertDelayedEvent(ctx context.Context, ev core.DelayedEvent, limit int) (core.DelayedEvent, error) {
	var stored core.DelayedEvent

	err := pgx.BeginFunc(ctx, db.pool, func(tx pgx.Tx) error {
		// Счет и вставка одного пользователя - последовательно: иначе параллельные
		// запросы обходили бы лимит.
		if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtext('delayed_events:' || $1))`, ev.UserID); err != nil {
			return err
		}

		if ev.TxnID != "" {
			existing, err := scanDelayedEvent(tx.QueryRow(ctx, `SELECT `+delayedEventColumns+` FROM delayed_events
				WHERE user_id = $1 AND device_id IS NOT DISTINCT FROM $2 AND txn_id = $3`,
				ev.UserID, nullIfEmpty(ev.DeviceID), ev.TxnID))
			if err == nil {
				stored = existing

				return nil
			}

			if !errors.Is(err, pgx.ErrNoRows) {
				return err
			}
		}

		var count int
		if err := tx.QueryRow(ctx, `SELECT count(*) FROM delayed_events WHERE user_id = $1`, ev.UserID).Scan(&count); err != nil {
			return err
		}

		if count >= limit {
			var threshold *int64
			if err := tx.QueryRow(ctx, `SELECT max(send_ts) FROM (
				SELECT send_ts FROM delayed_events WHERE user_id = $1 ORDER BY send_ts LIMIT $2) AS first`,
				ev.UserID, count-limit+1).Scan(&threshold); err != nil {
				return err
			}

			limitErr := &core.DelayedEventsLimitError{}
			if threshold != nil {
				if wait := *threshold - time.Now().UnixMilli(); wait > 0 {
					limitErr.RetryAfter = time.Duration(wait) * time.Millisecond
				}
			}

			return limitErr
		}

		_, err := tx.Exec(ctx, `INSERT INTO delayed_events
			(delay_id, user_id, device_id, room_id, event_type, state_key, content, delay_ms, send_ts, txn_id)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)`,
			ev.DelayID, ev.UserID, nullIfEmpty(ev.DeviceID), ev.RoomID, ev.Type, ev.StateKey, []byte(ev.Content),
			ev.Delay.Milliseconds(), ev.SendTS, nullIfEmpty(ev.TxnID))
		if err != nil {
			return err
		}

		stored = ev

		return nil
	})
	if err != nil {
		var limitErr *core.DelayedEventsLimitError
		if errors.As(err, &limitErr) {
			return core.DelayedEvent{}, limitErr
		}

		if isForeignKeyViolation(err) {
			return core.DelayedEvent{}, fmt.Errorf("store: delayed event room %s: %w", ev.RoomID, core.ErrNotFound)
		}

		return core.DelayedEvent{}, fmt.Errorf("store: insert delayed event: %w", err)
	}

	return stored, nil
}

// DelayedEvent - еще не отправляемое событие пользователя.
func (db *DB) DelayedEvent(ctx context.Context, userID, delayID string) (core.DelayedEvent, error) {
	ev, err := scanDelayedEvent(db.pool.QueryRow(ctx, `SELECT `+delayedEventColumns+` FROM delayed_events
		WHERE delay_id = $1 AND user_id = $2 AND NOT is_processed`, delayID, userID))
	if errors.Is(err, pgx.ErrNoRows) {
		return core.DelayedEvent{}, delayedEventNotFound()
	}

	if err != nil {
		return core.DelayedEvent{}, fmt.Errorf("store: delayed event: %w", err)
	}

	return ev, nil
}

// DelayedEvents - еще не отправляемые события пользователя по времени отправки.
func (db *DB) DelayedEvents(ctx context.Context, userID string) ([]core.DelayedEvent, error) {
	rows, err := db.pool.Query(ctx, `SELECT `+delayedEventColumns+` FROM delayed_events
		WHERE user_id = $1 AND NOT is_processed ORDER BY send_ts, delay_id`, userID)
	if err != nil {
		return nil, fmt.Errorf("store: delayed events: %w", err)
	}

	events, err := collectDelayedEvents(rows)
	if err != nil {
		return nil, fmt.Errorf("store: delayed events: %w", err)
	}

	return events, nil
}

// CancelDelayedEvent удаляет еще не отправляемое событие.
func (db *DB) CancelDelayedEvent(ctx context.Context, userID, delayID string) error {
	tag, err := db.pool.Exec(ctx, `DELETE FROM delayed_events
		WHERE delay_id = $1 AND user_id = $2 AND NOT is_processed`, delayID, userID)
	if err != nil {
		return fmt.Errorf("store: cancel delayed event: %w", err)
	}

	if tag.RowsAffected() == 0 {
		return delayedEventNotFound()
	}

	return nil
}

// RestartDelayedEvent переносит отправку на now + delay.
func (db *DB) RestartDelayedEvent(ctx context.Context, userID, delayID string, now int64) error {
	tag, err := db.pool.Exec(ctx, `UPDATE delayed_events SET send_ts = $3 + delay_ms
		WHERE delay_id = $1 AND user_id = $2 AND NOT is_processed`, delayID, userID, now)
	if err != nil {
		return fmt.Errorf("store: restart delayed event: %w", err)
	}

	if tag.RowsAffected() == 0 {
		return delayedEventNotFound()
	}

	return nil
}

// TakeDelayedEvent помечает событие пользователя отправляемым.
func (db *DB) TakeDelayedEvent(ctx context.Context, userID, delayID string) (core.DelayedEvent, error) {
	ev, err := scanDelayedEvent(db.pool.QueryRow(ctx, `UPDATE delayed_events SET is_processed = true
		WHERE delay_id = $1 AND user_id = $2 AND NOT is_processed RETURNING `+delayedEventColumns, delayID, userID))
	if errors.Is(err, pgx.ErrNoRows) {
		return core.DelayedEvent{}, delayedEventNotFound()
	}

	if err != nil {
		return core.DelayedEvent{}, fmt.Errorf("store: take delayed event: %w", err)
	}

	return ev, nil
}

// TakeDueDelayedEvents помечает отправляемыми события с send_ts <= now.
func (db *DB) TakeDueDelayedEvents(ctx context.Context, now int64, reprocess bool) ([]core.DelayedEvent, error) {
	rows, err := db.pool.Query(ctx, `WITH taken AS (
			UPDATE delayed_events SET is_processed = true
			WHERE send_ts <= $1 AND ($2 OR NOT is_processed)
			RETURNING `+delayedEventColumns+`
		) SELECT * FROM taken ORDER BY send_ts, delay_id`, now, reprocess)
	if err != nil {
		return nil, fmt.Errorf("store: take due delayed events: %w", err)
	}

	events, err := collectDelayedEvents(rows)
	if err != nil {
		return nil, fmt.Errorf("store: take due delayed events: %w", err)
	}

	return events, nil
}

// DeleteDelayedEvent удаляет отправленное событие.
func (db *DB) DeleteDelayedEvent(ctx context.Context, delayID string) error {
	if _, err := db.pool.Exec(ctx, `DELETE FROM delayed_events WHERE delay_id = $1`, delayID); err != nil {
		return fmt.Errorf("store: delete delayed event: %w", err)
	}

	return nil
}

// DeleteTakenDelayedStateEvents удаляет отправляемые события того же ключа состояния.
func (db *DB) DeleteTakenDelayedStateEvents(ctx context.Context, roomID, eventType, stateKey string) error {
	if _, err := db.pool.Exec(ctx, `DELETE FROM delayed_events
		WHERE room_id = $1 AND event_type = $2 AND state_key = $3 AND is_processed`,
		roomID, eventType, stateKey); err != nil {
		return fmt.Errorf("store: delete delayed state events: %w", err)
	}

	return nil
}

// NextDelayedEventSendTS - ближайшее время отправки.
func (db *DB) NextDelayedEventSendTS(ctx context.Context) (sendTS int64, ok bool, err error) {
	var next *int64
	if err := db.pool.QueryRow(ctx, `SELECT min(send_ts) FROM delayed_events WHERE NOT is_processed`).Scan(&next); err != nil {
		return 0, false, fmt.Errorf("store: next delayed event: %w", err)
	}

	if next == nil {
		return 0, false, nil
	}

	return *next, true, nil
}

func delayedEventNotFound() error {
	return &core.RequestError{Kind: core.ErrNotFound, Message: "Delayed event not found"}
}
