// Derived from Synapse Admin API storage behaviour at commit
// 40f63e0fb1813161c04a0e2c930ec611466e81f7.
// Upstream copyright notices are preserved in NOTICE.
// Modified and ported to Go by SYNGO contributors on 2026-12-08.
// SPDX-License-Identifier: AGPL-3.0-or-later

package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/aisa-it/syngo/internal/core"
)

// AdminConnection - последнее подключение устройства для whois.
type AdminConnection struct {
	IP        string `json:"ip"`
	LastSeen  int64  `json:"last_seen"`
	UserAgent string `json:"user_agent"`
}

func (db *DB) AdminWhois(ctx context.Context, userID string) ([]AdminConnection, error) {
	rows, err := db.pool.Query(ctx, `SELECT coalesce(last_seen_ip, ''),
		coalesce((extract(epoch FROM last_seen_at) * 1000)::bigint, 0), coalesce(display_name, '')
		FROM devices WHERE user_id=$1 AND last_seen_at IS NOT NULL ORDER BY last_seen_at DESC`, userID)
	if err != nil {
		return nil, fmt.Errorf("store: admin whois: %w", err)
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[AdminConnection])
}

// AdminUserMedia - локальное медиа пользователя в формате Synapse.
type AdminUserMedia struct {
	MediaID            string `json:"media_id"`
	MediaType          string `json:"media_type"`
	MediaLength        int64  `json:"media_length"`
	UploadName         string `json:"upload_name"`
	CreatedTS          int64  `json:"created_ts"`
	LastAccessTS       int64  `json:"last_access_ts"`
	UserID             string `json:"user_id"`
	QuarantinedBy      string `json:"quarantined_by"`
	SafeFromQuarantine bool   `json:"safe_from_quarantine"`
	SHA256             string `json:"sha256"`
}

func (db *DB) AdminUserMedia(ctx context.Context, userID string, from, limit int, orderBy string, backwards bool) ([]AdminUserMedia, int, error) {
	column := map[string]string{
		"media_id": "m.media_id", "media_type": "m.content_type", "media_length": "m.size_bytes",
		"upload_name": "m.file_name", "created_ts": "m.created_at", "last_access_ts": "m.last_accessed_at",
		"quarantined_by": "m.quarantined_by", "safe_from_quarantine": "m.safe_from_quarantine", "sha256": "m.sha256",
	}[orderBy]
	if column == "" {
		column = "m.created_at"
	}
	direction := "ASC"
	if backwards {
		direction = "DESC"
	}
	query := fmt.Sprintf(`SELECT m.media_id, m.content_type, m.size_bytes, coalesce(m.file_name, ''),
		(extract(epoch FROM m.created_at)*1000)::bigint,
		coalesce((extract(epoch FROM m.last_accessed_at)*1000)::bigint, 0), $1,
		coalesce(m.quarantined_by, ''), m.safe_from_quarantine, coalesce(encode(m.sha256, 'hex'), ''), count(*) OVER ()
		FROM media m WHERE m.uploader=$1 AND NOT m.is_remote ORDER BY %s %s, m.media_id %s LIMIT $2 OFFSET $3`, column, direction, direction)
	rows, err := db.pool.Query(ctx, query, userID, limit, from)
	if err != nil {
		return nil, 0, fmt.Errorf("store: admin user media: %w", err)
	}
	defer rows.Close()
	var out []AdminUserMedia
	total := 0
	for rows.Next() {
		var item AdminUserMedia
		if err := rows.Scan(&item.MediaID, &item.MediaType, &item.MediaLength, &item.UploadName, &item.CreatedTS,
			&item.LastAccessTS, &item.UserID, &item.QuarantinedBy, &item.SafeFromQuarantine, &item.SHA256, &total); err != nil {
			return nil, 0, err
		}
		out = append(out, item)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}
	if len(out) == 0 {
		if err := db.pool.QueryRow(ctx, `SELECT count(*) FROM media WHERE uploader=$1 AND NOT is_remote`, userID).Scan(&total); err != nil {
			return nil, 0, err
		}
	}
	return out, total, nil
}

func (db *DB) AdminRoomState(ctx context.Context, roomID, eventType string) ([]core.Event, error) {
	query := `SELECT e.event_id, e.room_id, e.type, e.sender, e.state_key, e.content, e.prev_events, e.auth_events,
		e.depth, e.origin_server_ts, e.origin, e.stream_ordering, coalesce(e.redacted_by, '')
		FROM room_state s JOIN events e ON e.event_id=s.event_id WHERE s.room_id=$1`
	args := []any{roomID}
	if eventType != "" {
		query += ` AND s.type=$2`
		args = append(args, eventType)
	}
	query += ` ORDER BY s.type, s.state_key`
	rows, err := db.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("store: admin room state: %w", err)
	}
	return scanEventRows(rows)
}

// AdminForwardExtremity - текущий forward extremity и его state group.
type AdminForwardExtremity struct {
	EventID    string `json:"event_id"`
	StateGroup int64  `json:"state_group"`
	Depth      int64  `json:"depth"`
	ReceivedTS int64  `json:"received_ts"`
}

func (db *DB) AdminForwardExtremities(ctx context.Context, roomID string) ([]AdminForwardExtremity, error) {
	rows, err := db.pool.Query(ctx, `SELECT f.event_id, coalesce(g.state_group, 0), e.depth,
		(extract(epoch FROM e.received_at)*1000)::bigint FROM room_forward_extremities f
		JOIN events e ON e.event_id=f.event_id
		LEFT JOIN event_state_groups g ON g.event_id=f.event_id
		WHERE f.room_id=$1 ORDER BY f.event_id`, roomID)
	if err != nil {
		return nil, fmt.Errorf("store: admin forward extremities: %w", err)
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[AdminForwardExtremity])
}

func (db *DB) DeleteForwardExtremities(ctx context.Context, roomID string) (int, error) {
	tag, err := db.pool.Exec(ctx, `DELETE FROM room_forward_extremities WHERE room_id=$1`, roomID)
	if err != nil {
		return 0, fmt.Errorf("store: delete forward extremities: %w", err)
	}
	return int(tag.RowsAffected()), nil
}

// AdminEventReport - жалоба на событие в формате Synapse Admin API.
type AdminEventReport struct {
	ID                int64           `json:"id"`
	ReceivedTS        int64           `json:"received_ts"`
	RoomID            string          `json:"room_id"`
	EventID           string          `json:"event_id"`
	UserID            string          `json:"user_id"`
	EventSenderUserID string          `json:"event_sender_user_id"`
	Reason            *string         `json:"reason"`
	Score             *int            `json:"score"`
	Content           json.RawMessage `json:"content"`
}

func (db *DB) CreateEventReport(ctx context.Context, roomID, eventID, userID string, reason *string, score *int, content json.RawMessage, receivedTS int64) (int64, error) {
	var id int64
	err := db.pool.QueryRow(ctx, `INSERT INTO event_reports
		(room_id, event_id, user_id, reason, score, content, received_ts)
		SELECT e.room_id, e.event_id, $3, $4, $5, $6, $7 FROM events e
		JOIN room_state ms ON ms.room_id=e.room_id AND ms.type='m.room.member' AND ms.state_key=$3
		JOIN events me ON me.event_id=ms.event_id AND me.content->>'membership'='join'
		WHERE e.room_id=$1 AND e.event_id=$2 RETURNING id`,
		roomID, eventID, userID, reason, score, content, receivedTS).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, core.ErrNotFound
	}
	if err != nil {
		return 0, fmt.Errorf("store: create event report: %w", err)
	}
	return id, nil
}

func scanEventReport(row pgx.Row) (AdminEventReport, error) {
	var report AdminEventReport
	err := row.Scan(&report.ID, &report.ReceivedTS, &report.RoomID, &report.EventID, &report.UserID,
		&report.EventSenderUserID, &report.Reason, &report.Score, &report.Content)
	return report, err
}

const eventReportColumns = `r.id, r.received_ts, r.room_id, r.event_id, r.user_id, e.sender, r.reason, r.score, r.content`

func (db *DB) AdminEventReports(ctx context.Context, from, limit int, backwards bool, userID, roomID, sender string) ([]AdminEventReport, int, error) {
	where := []string{}
	args := []any{}
	arg := func(value any) string { args = append(args, value); return fmt.Sprintf("$%d", len(args)) }
	if userID != "" {
		where = append(where, "r.user_id="+arg(userID))
	}
	if roomID != "" {
		where = append(where, "r.room_id="+arg(roomID))
	}
	if sender != "" {
		where = append(where, "e.sender="+arg(sender))
	}
	filter := ""
	if len(where) > 0 {
		filter = " WHERE " + strings.Join(where, " AND ")
	}
	direction := "ASC"
	if backwards {
		direction = "DESC"
	}
	query := `SELECT ` + eventReportColumns + `, count(*) OVER () FROM event_reports r JOIN events e ON e.event_id=r.event_id` +
		filter + ` ORDER BY r.id ` + direction + ` LIMIT ` + arg(limit) + ` OFFSET ` + arg(from)
	rows, err := db.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, 0, fmt.Errorf("store: admin event reports: %w", err)
	}
	defer rows.Close()
	var out []AdminEventReport
	total := 0
	for rows.Next() {
		var report AdminEventReport
		if err := rows.Scan(&report.ID, &report.ReceivedTS, &report.RoomID, &report.EventID, &report.UserID,
			&report.EventSenderUserID, &report.Reason, &report.Score, &report.Content, &total); err != nil {
			return nil, 0, err
		}
		out = append(out, report)
	}
	if len(out) == 0 {
		countQuery := `SELECT count(*) FROM event_reports r JOIN events e ON e.event_id=r.event_id` + filter
		if err := db.pool.QueryRow(ctx, countQuery, args[:max(len(args)-2, 0)]...).Scan(&total); err != nil {
			return nil, 0, err
		}
	}
	return out, total, rows.Err()
}

func (db *DB) AdminEventReport(ctx context.Context, id int64) (AdminEventReport, error) {
	report, err := scanEventReport(db.pool.QueryRow(ctx, `SELECT `+eventReportColumns+
		` FROM event_reports r JOIN events e ON e.event_id=r.event_id WHERE r.id=$1`, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return AdminEventReport{}, core.ErrNotFound
	}
	return report, err
}

func (db *DB) DeleteEventReport(ctx context.Context, id int64) (bool, error) {
	tag, err := db.pool.Exec(ctx, `DELETE FROM event_reports WHERE id=$1`, id)
	return tag.RowsAffected() > 0, err
}

// RegistrationToken - registration token Synapse.
type RegistrationToken struct {
	Token       string `json:"token"`
	UsesAllowed *int   `json:"uses_allowed"`
	Pending     int    `json:"pending"`
	Completed   int    `json:"completed"`
	ExpiryTime  *int64 `json:"expiry_time"`
}

func scanRegistrationToken(row pgx.Row) (RegistrationToken, error) {
	var token RegistrationToken
	var uses sql.NullInt64
	var expiry sql.NullInt64
	if err := row.Scan(&token.Token, &uses, &token.Pending, &token.Completed, &expiry); err != nil {
		return RegistrationToken{}, err
	}
	if uses.Valid {
		value := int(uses.Int64)
		token.UsesAllowed = &value
	}
	if expiry.Valid {
		token.ExpiryTime = &expiry.Int64
	}
	return token, nil
}

// registrationTokenColumns - имена SQL-колонок, не credentials.
//
//nolint:gosec // G101 срабатывает на слово token в имени константы.
const registrationTokenColumns = `token, uses_allowed, pending, completed, expiry_time`

func (db *DB) RegistrationTokens(ctx context.Context, valid *bool, nowMS int64) ([]RegistrationToken, error) {
	query := `SELECT ` + registrationTokenColumns + ` FROM registration_tokens`
	args := []any{}
	if valid != nil {
		condition := `((expiry_time IS NULL OR expiry_time > $1) AND (uses_allowed IS NULL OR pending+completed < uses_allowed))`
		if !*valid {
			condition = `NOT ` + condition
		}
		query += ` WHERE ` + condition
		args = append(args, nowMS)
	}
	query += ` ORDER BY token`
	rows, err := db.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("store: registration tokens: %w", err)
	}
	defer rows.Close()
	var out []RegistrationToken
	for rows.Next() {
		token, err := scanRegistrationToken(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, token)
	}
	return out, rows.Err()
}

func (db *DB) RegistrationToken(ctx context.Context, value string) (RegistrationToken, error) {
	token, err := scanRegistrationToken(db.pool.QueryRow(ctx, `SELECT `+registrationTokenColumns+
		` FROM registration_tokens WHERE token=$1`, value))
	if errors.Is(err, pgx.ErrNoRows) {
		return RegistrationToken{}, core.ErrNotFound
	}
	return token, err
}

func (db *DB) CreateRegistrationToken(ctx context.Context, token RegistrationToken) (RegistrationToken, error) {
	created, err := scanRegistrationToken(db.pool.QueryRow(ctx, `INSERT INTO registration_tokens
		(token, uses_allowed, pending, completed, expiry_time) VALUES ($1,$2,$3,$4,$5) RETURNING `+registrationTokenColumns,
		token.Token, token.UsesAllowed, token.Pending, token.Completed, token.ExpiryTime))
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return RegistrationToken{}, core.ErrConflict
	}
	return created, err
}

func (db *DB) UpdateRegistrationToken(ctx context.Context, value string, setUses bool, uses *int, setExpiry bool, expiry *int64) (RegistrationToken, error) {
	token, err := scanRegistrationToken(db.pool.QueryRow(ctx, `UPDATE registration_tokens SET
		uses_allowed=CASE WHEN $2 THEN $3::integer ELSE uses_allowed END,
		expiry_time=CASE WHEN $4 THEN $5::bigint ELSE expiry_time END
		WHERE token=$1 RETURNING `+registrationTokenColumns, value, setUses, uses, setExpiry, expiry))
	if errors.Is(err, pgx.ErrNoRows) {
		return RegistrationToken{}, core.ErrNotFound
	}
	return token, err
}

func (db *DB) DeleteRegistrationToken(ctx context.Context, value string) (bool, error) {
	tag, err := db.pool.Exec(ctx, `DELETE FROM registration_tokens WHERE token=$1`, value)
	return tag.RowsAffected() > 0, err
}

func (db *DB) SetMediaSafe(ctx context.Context, serverName, mediaID string, safe bool) error {
	_, err := db.pool.Exec(ctx, `UPDATE media SET safe_from_quarantine=$3 WHERE server_name=$1 AND media_id=$2 AND NOT is_remote`,
		serverName, mediaID, safe)
	return err
}

func (db *DB) EnsureServerNoticeUser(ctx context.Context, serverName string) (string, error) {
	userID := "@server-notices:" + serverName
	_, err := db.pool.Exec(ctx, `INSERT INTO users (user_id, localpart, password_hash, display_name)
		VALUES ($1, 'server-notices', '', 'Server Notices') ON CONFLICT (user_id) DO NOTHING`, userID)
	return userID, err
}

func (db *DB) ServerNoticeRoom(ctx context.Context, userID string) (string, error) {
	var roomID string
	err := db.pool.QueryRow(ctx, `SELECT room_id FROM server_notice_rooms WHERE user_id=$1`, userID).Scan(&roomID)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", nil
	}
	return roomID, err
}

func (db *DB) SetServerNoticeRoom(ctx context.Context, userID, roomID string) error {
	_, err := db.pool.Exec(ctx, `INSERT INTO server_notice_rooms (user_id, room_id) VALUES ($1,$2)
		ON CONFLICT (user_id) DO UPDATE SET room_id=EXCLUDED.room_id`, userID, roomID)
	return err
}
