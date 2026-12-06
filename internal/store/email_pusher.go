// Derived from Synapse email pusher storage behaviour at commit
// 40f63e0fb1813161c04a0e2c930ec611466e81f7.
// Copyright 2016 OpenMarket Ltd. Copyright (C) 2023 New Vector, Ltd.
// Modified and ported to Go by SYNGO contributors on 2026-12-06.
// SPDX-License-Identifier: AGPL-3.0-or-later

package store

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
)

// Данные писем о непрочитанном (email-пушеры, kind=email), как EmailPusher
// Synapse: позиция разбора уведомлений, паузы по комнатам и состояние комнаты
// для темы и текста письма.

// emailNotificationsLimit - сколько последних уведомлений попадает в письмо
// (get_unread_push_actions_for_user_in_range_for_email Synapse, limit 20).
const emailNotificationsLimit = 20

// EmailPusher - пушер kind=email (pushkey - адрес).
type EmailPusher struct {
	UserID, AppID, Pushkey string
}

// EmailPushers - все email-пушеры.
func (db *DB) EmailPushers(ctx context.Context) ([]EmailPusher, error) {
	rows, err := db.pool.Query(ctx, `SELECT user_id, app_id, pushkey FROM pushers WHERE kind = 'email'
		ORDER BY user_id, app_id, pushkey`)
	if err != nil {
		return nil, fmt.Errorf("store: email pushers: %w", err)
	}

	pushers, err := pgx.CollectRows(rows, pgx.RowToStructByPos[EmailPusher])
	if err != nil {
		return nil, fmt.Errorf("store: email pushers: %w", err)
	}

	return pushers, nil
}

// ResetEmailPusherPosition ставит позицию пушера на текущую: письма - только о
// новых уведомлениях (Synapse задает last_stream_ordering при каждом
// /pushers/set).
func (db *DB) ResetEmailPusherPosition(ctx context.Context, p EmailPusher) error {
	if _, err := db.pool.Exec(ctx, `INSERT INTO email_pusher_state (user_id, app_id, pushkey, last_stream_ordering)
		VALUES ($1, $2, $3, (SELECT coalesce(max(stream_ordering), 0) FROM events))
		ON CONFLICT (user_id, app_id, pushkey) DO UPDATE SET last_stream_ordering = EXCLUDED.last_stream_ordering`,
		p.UserID, p.AppID, p.Pushkey); err != nil {
		return fmt.Errorf("store: email pusher position: %w", err)
	}

	return nil
}

// EmailPusherPosition - позиция разбора уведомлений; у пушера без позиции
// (перенесен из Synapse) она становится текущей: старые уведомления писем не
// порождают.
func (db *DB) EmailPusherPosition(ctx context.Context, p EmailPusher) (int64, error) {
	var position int64

	err := db.pool.QueryRow(ctx, `INSERT INTO email_pusher_state (user_id, app_id, pushkey, last_stream_ordering)
		VALUES ($1, $2, $3, (SELECT coalesce(max(stream_ordering), 0) FROM events))
		ON CONFLICT (user_id, app_id, pushkey) DO UPDATE SET last_stream_ordering = email_pusher_state.last_stream_ordering
		RETURNING last_stream_ordering`, p.UserID, p.AppID, p.Pushkey).Scan(&position)
	if err != nil {
		return 0, fmt.Errorf("store: email pusher position: %w", err)
	}

	return position, nil
}

// SetEmailPusherPosition сдвигает позицию разбора вперед.
func (db *DB) SetEmailPusherPosition(ctx context.Context, p EmailPusher, position int64) error {
	if _, err := db.pool.Exec(ctx, `UPDATE email_pusher_state SET last_stream_ordering = greatest(last_stream_ordering, $4)
		WHERE user_id = $1 AND app_id = $2 AND pushkey = $3`, p.UserID, p.AppID, p.Pushkey, position); err != nil {
		return fmt.Errorf("store: email pusher position: %w", err)
	}

	return nil
}

// EmailNotification - непрочитанное уведомление для письма.
type EmailNotification struct {
	RoomID, EventID, Sender, Type string
	StateKey                      *string
	Content                       json.RawMessage
	StreamOrdering                int64
	// ReceivedTS - когда сервер получил событие (мс), OriginTS - origin_server_ts.
	ReceivedTS, OriginTS int64
}

// UnreadNotificationsAfter - последние (не более 20) непрочитанные уведомления
// пользователя после позиции, новые первыми, как в Synapse. Прочитанные строки
// event_push_actions удаляются в фоне: непрочитанное - выше позиции прочтения
// сводки (event_push_summary.read_upto) того же треда.
func (db *DB) UnreadNotificationsAfter(ctx context.Context, userID string, after int64) ([]EmailNotification, error) {
	rows, err := db.pool.Query(ctx, `SELECT a.room_id, a.event_id, e.sender, e.type, e.state_key, e.content,
			a.stream_ordering, (extract(epoch FROM e.received_at) * 1000)::bigint, e.origin_server_ts
		FROM event_push_actions a
		JOIN events e ON e.event_id = a.event_id
		LEFT JOIN event_push_summary s
			ON s.user_id = a.user_id AND s.room_id = a.room_id AND s.thread_id = a.thread_id
		WHERE a.user_id = $1 AND a.stream_ordering > $2 AND a.stream_ordering > coalesce(s.read_upto, 0)
		ORDER BY a.stream_ordering DESC LIMIT $3`, userID, after, emailNotificationsLimit)
	if err != nil {
		return nil, fmt.Errorf("store: unread notifications: %w", err)
	}

	notifications, err := pgx.CollectRows(rows, pgx.RowToStructByPos[EmailNotification])
	if err != nil {
		return nil, fmt.Errorf("store: unread notifications: %w", err)
	}

	return notifications, nil
}

// EmailThrottle - пауза писем по комнате.
type EmailThrottle struct {
	LastSentTS, ThrottleMS int64
}

// EmailThrottles - паузы писем пушера по комнатам.
func (db *DB) EmailThrottles(ctx context.Context, p EmailPusher) (map[string]EmailThrottle, error) {
	rows, err := db.pool.Query(ctx, `SELECT room_id, last_sent_ts, throttle_ms FROM email_pusher_throttle
		WHERE user_id = $1 AND app_id = $2 AND pushkey = $3`, p.UserID, p.AppID, p.Pushkey)
	if err != nil {
		return nil, fmt.Errorf("store: email throttle: %w", err)
	}

	defer rows.Close()

	out := map[string]EmailThrottle{}

	for rows.Next() {
		var (
			roomID string
			t      EmailThrottle
		)

		if err := rows.Scan(&roomID, &t.LastSentTS, &t.ThrottleMS); err != nil {
			return nil, fmt.Errorf("store: email throttle: %w", err)
		}

		out[roomID] = t
	}

	return out, rows.Err()
}

// SetEmailThrottle запоминает паузу комнаты.
func (db *DB) SetEmailThrottle(ctx context.Context, p EmailPusher, roomID string, t EmailThrottle) error {
	if _, err := db.pool.Exec(ctx, `INSERT INTO email_pusher_throttle (user_id, app_id, pushkey, room_id, last_sent_ts, throttle_ms)
		VALUES ($1, $2, $3, $4, $5, $6) ON CONFLICT (user_id, app_id, pushkey, room_id)
		DO UPDATE SET last_sent_ts = EXCLUDED.last_sent_ts, throttle_ms = EXCLUDED.throttle_ms`,
		p.UserID, p.AppID, p.Pushkey, roomID, t.LastSentTS, t.ThrottleMS); err != nil {
		return fmt.Errorf("store: email throttle: %w", err)
	}

	return nil
}

// EmailRoomMember - членство из текущего состояния комнаты.
type EmailRoomMember struct {
	UserID, Sender, Membership, DisplayName string
	OriginTS                                int64
}

// EmailRoomState - состояние комнаты для письма: имя, алиас, пространство ли,
// участники (все членства текущего состояния).
type EmailRoomState struct {
	Name, CanonicalAlias string
	IsSpace              bool
	Members              []EmailRoomMember
}

// EmailRoomState читает состояние комнаты для темы и текста письма
// (calculate_room_name Synapse).
func (db *DB) EmailRoomState(ctx context.Context, roomID string) (EmailRoomState, error) {
	rows, err := db.pool.Query(ctx, `SELECT s.type, s.state_key, e.sender, e.content, e.origin_server_ts
		FROM room_state s JOIN events e ON e.event_id = s.event_id
		WHERE s.room_id = $1 AND (s.type = 'm.room.member'
			OR (s.type IN ('m.room.name', 'm.room.canonical_alias', 'm.room.create') AND s.state_key = ''))`, roomID)
	if err != nil {
		return EmailRoomState{}, fmt.Errorf("store: email room state: %w", err)
	}

	defer rows.Close()

	var state EmailRoomState

	for rows.Next() {
		var (
			typ, stateKey, sender string
			content               []byte
			ts                    int64
		)

		if err := rows.Scan(&typ, &stateKey, &sender, &content, &ts); err != nil {
			return EmailRoomState{}, fmt.Errorf("store: email room state: %w", err)
		}

		var fields struct {
			Name        string `json:"name"`
			Alias       string `json:"alias"`
			Type        string `json:"type"`
			Membership  string `json:"membership"`
			DisplayName string `json:"displayname"`
		}

		if err := json.Unmarshal(content, &fields); err != nil {
			// Строковые поля другого типа (старые события) - как отсутствующие.
			var typeErr *json.UnmarshalTypeError
			if !errors.As(err, &typeErr) {
				continue
			}
		}

		switch typ {
		case "m.room.name":
			state.Name = fields.Name
		case "m.room.canonical_alias":
			state.CanonicalAlias = fields.Alias
		case "m.room.create":
			state.IsSpace = fields.Type == "m.space"
		default:
			state.Members = append(state.Members, EmailRoomMember{
				UserID: stateKey, Sender: sender, Membership: fields.Membership,
				DisplayName: fields.DisplayName, OriginTS: ts,
			})
		}
	}

	return state, rows.Err()
}

// UserDisplayName - глобальное отображаемое имя пользователя ("" - не задано).
func (db *DB) UserDisplayName(ctx context.Context, userID string) (string, error) {
	var name string

	err := db.pool.QueryRow(ctx, `SELECT display_name FROM users WHERE user_id = $1`, userID).Scan(&name)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", nil
	}

	if err != nil {
		return "", fmt.Errorf("store: user display name: %w", err)
	}

	return name, nil
}
