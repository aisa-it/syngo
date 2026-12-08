package store

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/aisa-it/syngo/internal/core"
)

// adminRoomSelect - комната со сводкой состояния, как get_rooms_paginate и
// get_room_with_stats Synapse ($1 - имя сервера для локальных участников).
const adminRoomSelect = `
WITH info AS (
	SELECT r.room_id, r.room_version, r.creator, r.is_public,
		st.content ->> 'name' AS name,
		ca.content ->> 'alias' AS canonical_alias,
		jr.content ->> 'join_rule' AS join_rules,
		ga.content ->> 'guest_access' AS guest_access,
		hv.content ->> 'history_visibility' AS history_visibility,
		enc.content ->> 'algorithm' AS encryption,
		av.content ->> 'url' AS avatar,
		tp.content ->> 'topic' AS topic,
		cr.content ->> 'type' AS room_type,
		coalesce(cr.content ->> 'm.federate', 'true') <> 'false' AS federatable,
		(SELECT count(*) FROM room_state s JOIN room_memberships m ON m.event_id = s.event_id
		 WHERE s.room_id = r.room_id AND s.type = 'm.room.member' AND m.membership = 'join') AS joined_members,
		(SELECT count(*) FROM room_state s JOIN room_memberships m ON m.event_id = s.event_id
		 WHERE s.room_id = r.room_id AND s.type = 'm.room.member' AND m.membership = 'join'
		   AND split_part(m.user_id, ':', 2) = $1) AS joined_local_members,
		(SELECT count(*) FROM room_state s WHERE s.room_id = r.room_id) AS state_events
	FROM rooms r
	LEFT JOIN LATERAL (SELECT e.content FROM room_state s JOIN events e ON e.event_id = s.event_id
		WHERE s.room_id = r.room_id AND s.type = 'm.room.name' AND s.state_key = '') st ON true
	LEFT JOIN LATERAL (SELECT e.content FROM room_state s JOIN events e ON e.event_id = s.event_id
		WHERE s.room_id = r.room_id AND s.type = 'm.room.canonical_alias' AND s.state_key = '') ca ON true
	LEFT JOIN LATERAL (SELECT e.content FROM room_state s JOIN events e ON e.event_id = s.event_id
		WHERE s.room_id = r.room_id AND s.type = 'm.room.join_rules' AND s.state_key = '') jr ON true
	LEFT JOIN LATERAL (SELECT e.content FROM room_state s JOIN events e ON e.event_id = s.event_id
		WHERE s.room_id = r.room_id AND s.type = 'm.room.guest_access' AND s.state_key = '') ga ON true
	LEFT JOIN LATERAL (SELECT e.content FROM room_state s JOIN events e ON e.event_id = s.event_id
		WHERE s.room_id = r.room_id AND s.type = 'm.room.history_visibility' AND s.state_key = '') hv ON true
	LEFT JOIN LATERAL (SELECT e.content FROM room_state s JOIN events e ON e.event_id = s.event_id
		WHERE s.room_id = r.room_id AND s.type = 'm.room.encryption' AND s.state_key = '') enc ON true
	LEFT JOIN LATERAL (SELECT e.content FROM room_state s JOIN events e ON e.event_id = s.event_id
		WHERE s.room_id = r.room_id AND s.type = 'm.room.avatar' AND s.state_key = '') av ON true
	LEFT JOIN LATERAL (SELECT e.content FROM room_state s JOIN events e ON e.event_id = s.event_id
		WHERE s.room_id = r.room_id AND s.type = 'm.room.topic' AND s.state_key = '') tp ON true
	LEFT JOIN LATERAL (SELECT e.content FROM room_state s JOIN events e ON e.event_id = s.event_id
		WHERE s.room_id = r.room_id AND s.type = 'm.room.create' AND s.state_key = '') cr ON true
)
SELECT room_id, room_version, creator, is_public, name, canonical_alias, join_rules, guest_access,
	history_visibility, encryption, avatar, topic, room_type, federatable, joined_members,
	joined_local_members, state_events`

func scanAdminRoom(row pgx.Row, extra ...any) (core.AdminRoomInfo, error) {
	var r core.AdminRoomInfo

	dest := make([]any, 0, 17+len(extra))
	dest = append(dest,
		&r.RoomID, &r.Version, &r.Creator, &r.Public, &r.Name, &r.CanonicalAlias, &r.JoinRules,
		&r.GuestAccess, &r.HistoryVisibility, &r.Encryption, &r.Avatar, &r.Topic, &r.RoomType, &r.Federatable,
		&r.JoinedMembers, &r.JoinedLocalMembers, &r.StateEvents)

	err := row.Scan(append(dest, extra...)...)

	return r, err
}

// adminRoomOrder - order_by GET /_synapse/admin/v1/rooms (RoomSortOrder Synapse).
var adminRoomOrder = map[string]string{
	"name": "name", "alphabetical": "name", "canonical_alias": "canonical_alias",
	"joined_members": "joined_members", "size": "joined_members", "joined_local_members": "joined_local_members",
	"version": "room_version", "creator": "creator", "encryption": "encryption", "federatable": "federatable",
	"public": "is_public", "join_rules": "join_rules", "guest_access": "guest_access",
	"history_visibility": "history_visibility", "state_events": "state_events",
}

// SynapseAdminRooms - комнаты страницей (GET /_synapse/admin/v1/rooms).
func (db *DB) SynapseAdminRooms(ctx context.Context, serverName string, f core.AdminRoomFilter) ([]core.AdminRoomInfo, int, error) {
	args := []any{serverName}
	arg := func(value any) string {
		args = append(args, value)

		return fmt.Sprintf("$%d", len(args))
	}

	var where []string

	if f.SearchTerm != "" {
		pattern := arg("%" + strings.ToLower(escapeLike(f.SearchTerm)) + "%")
		where = append(where, "(lower(name) LIKE "+pattern+" OR lower(canonical_alias) LIKE "+pattern+
			" OR room_id = "+arg(f.SearchTerm)+")")
	}

	if f.Public != nil {
		where = append(where, "is_public = "+arg(*f.Public))
	}

	if f.Empty != nil {
		if *f.Empty {
			where = append(where, "joined_members = 0")
		} else {
			where = append(where, "joined_members > 0")
		}
	}

	column, ok := adminRoomOrder[f.OrderBy]
	if !ok {
		column = "name"
	}

	dir := "ASC"
	if f.Backwards {
		dir = "DESC"
	}

	// Размер комнаты Synapse сортирует по убыванию по умолчанию.
	if f.OrderBy == "size" || f.OrderBy == "joined_members" || f.OrderBy == "joined_local_members" || f.OrderBy == "state_events" {
		if f.Backwards {
			dir = "ASC"
		} else {
			dir = "DESC"
		}
	}

	query := adminRoomSelect + `, count(*) OVER () FROM info`
	if len(where) > 0 {
		query += " WHERE " + strings.Join(where, " AND ")
	}

	query += fmt.Sprintf(" ORDER BY %s %s NULLS LAST, room_id %s LIMIT %s OFFSET %s", column, dir, dir, arg(f.Limit), arg(f.From))

	rows, err := db.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, 0, fmt.Errorf("store: admin rooms: %w", err)
	}

	defer rows.Close()

	var (
		rooms []core.AdminRoomInfo
		total int
	)

	for rows.Next() {
		room, err := scanAdminRoom(rows, &total)
		if err != nil {
			return nil, 0, fmt.Errorf("store: admin rooms: %w", err)
		}

		rooms = append(rooms, room)
	}

	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("store: admin rooms: %w", err)
	}

	if len(rooms) == 0 {
		countQuery := adminRoomSelect + ` FROM info`
		if len(where) > 0 {
			countQuery += " WHERE " + strings.Join(where, " AND ")
		}

		if err := db.pool.QueryRow(ctx, `SELECT count(*) FROM (`+countQuery+`) AS c`, args[:len(args)-2]...).Scan(&total); err != nil {
			return nil, 0, fmt.Errorf("store: admin rooms: %w", err)
		}
	}

	return rooms, total, nil
}

// SynapseAdminRoom - комната со сводкой (GET /_synapse/admin/v1/rooms/{roomId}).
func (db *DB) SynapseAdminRoom(ctx context.Context, serverName, roomID string) (core.AdminRoomInfo, error) {
	room, err := scanAdminRoom(db.pool.QueryRow(ctx, adminRoomSelect+` FROM info WHERE room_id = $2`, serverName, roomID))
	if errors.Is(err, pgx.ErrNoRows) {
		return core.AdminRoomInfo{}, fmt.Errorf("store: admin room %s: %w", roomID, core.ErrNotFound)
	}

	if err != nil {
		return core.AdminRoomInfo{}, fmt.Errorf("store: admin room: %w", err)
	}

	var tombstone []byte

	err = db.pool.QueryRow(ctx, `SELECT
		(SELECT count(*) FROM devices d WHERE d.user_id IN (
			SELECT m.user_id FROM room_state s JOIN room_memberships m ON m.event_id = s.event_id
			WHERE s.room_id = $1 AND s.type = 'm.room.member' AND m.membership = 'join')),
		coalesce((SELECT bool_and(m.forgotten) FROM room_state s JOIN room_memberships m ON m.event_id = s.event_id
			WHERE s.room_id = $1 AND s.type = 'm.room.member' AND split_part(m.user_id, ':', 2) = $2), false),
		(SELECT e.content FROM room_state s JOIN events e ON e.event_id = s.event_id
			WHERE s.room_id = $1 AND s.type = 'm.room.tombstone' AND s.state_key = '')`,
		roomID, serverName).Scan(&room.JoinedLocalDevices, &room.Forgotten, &tombstone)
	if err != nil {
		return core.AdminRoomInfo{}, fmt.Errorf("store: admin room details: %w", err)
	}

	if tombstone != nil {
		room.Tombstoned = true

		var content struct {
			Replacement string `json:"replacement_room"`
		}

		if json.Unmarshal(tombstone, &content) == nil && content.Replacement != "" {
			room.ReplacementRoom = &content.Replacement
		}
	}

	return room, nil
}

// RoomJoinedMembers - участники комнаты с членством join.
func (db *DB) RoomJoinedMembers(ctx context.Context, roomID string) ([]string, error) {
	rows, err := db.pool.Query(ctx, `SELECT m.user_id FROM room_state s JOIN room_memberships m ON m.event_id = s.event_id
		WHERE s.room_id = $1 AND s.type = 'm.room.member' AND m.membership = 'join' ORDER BY m.user_id`, roomID)
	if err != nil {
		return nil, fmt.Errorf("store: room members: %w", err)
	}

	members, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return nil, fmt.Errorf("store: room members: %w", err)
	}

	return members, nil
}

// CreateAdminTask заводит фоновую задачу Admin API.
func (db *DB) CreateAdminTask(ctx context.Context, task core.AdminTask) error {
	params, err := json.Marshal(task.Params)
	if err != nil {
		return err
	}

	now := time.Now().UnixMilli()
	if _, err := db.pool.Exec(ctx, `INSERT INTO admin_tasks (task_id, action, room_id, status, params, created_ts, updated_ts)
		VALUES ($1, $2, $3, $4, $5, $6, $6)`, task.ID, task.Action, task.RoomID, task.Status, params, now); err != nil {
		return fmt.Errorf("store: create admin task: %w", err)
	}

	return nil
}

// UpdateAdminTask меняет статус задачи и ее результат.
func (db *DB) UpdateAdminTask(ctx context.Context, id, status string, result any, taskErr string) error {
	var raw []byte

	if result != nil {
		var err error
		if raw, err = json.Marshal(result); err != nil {
			return err
		}
	}

	if _, err := db.pool.Exec(ctx, `UPDATE admin_tasks SET status = $2, result = coalesce($3, result),
		error = nullif($4, ''), updated_ts = $5 WHERE task_id = $1`, id, status, raw, taskErr, time.Now().UnixMilli()); err != nil {
		return fmt.Errorf("store: update admin task: %w", err)
	}

	return nil
}

const adminTaskColumns = `task_id, action, room_id, status, result, coalesce(error, ''), created_ts`

func scanAdminTask(row pgx.Row) (core.AdminTask, error) {
	var (
		task   core.AdminTask
		result []byte
	)

	if err := row.Scan(&task.ID, &task.Action, &task.RoomID, &task.Status, &result, &task.Error, &task.CreatedTS); err != nil {
		return core.AdminTask{}, err
	}

	task.Result = result

	return task, nil
}

// AdminTask - задача по id.
func (db *DB) AdminTask(ctx context.Context, id string) (core.AdminTask, error) {
	task, err := scanAdminTask(db.pool.QueryRow(ctx, `SELECT `+adminTaskColumns+` FROM admin_tasks WHERE task_id = $1`, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return core.AdminTask{}, fmt.Errorf("store: admin task %s: %w", id, core.ErrNotFound)
	}

	if err != nil {
		return core.AdminTask{}, fmt.Errorf("store: admin task: %w", err)
	}

	return task, nil
}

// AdminTasksForRoom - задачи комнаты с действием action (по времени создания).
func (db *DB) AdminTasksForRoom(ctx context.Context, roomID, action string) ([]core.AdminTask, error) {
	rows, err := db.pool.Query(ctx, `SELECT `+adminTaskColumns+` FROM admin_tasks
		WHERE room_id = $1 AND action = $2 ORDER BY created_ts, task_id`, roomID, action)
	if err != nil {
		return nil, fmt.Errorf("store: admin tasks: %w", err)
	}

	defer rows.Close()

	var tasks []core.AdminTask

	for rows.Next() {
		task, err := scanAdminTask(rows)
		if err != nil {
			return nil, fmt.Errorf("store: admin tasks: %w", err)
		}

		tasks = append(tasks, task)
	}

	return tasks, rows.Err()
}

// EventStreamPosition - stream_ordering события комнаты.
func (db *DB) EventStreamPosition(ctx context.Context, roomID, eventID string) (int64, error) {
	var (
		position int64
		room     string
	)

	err := db.pool.QueryRow(ctx, `SELECT stream_ordering, room_id FROM events WHERE event_id = $1`, eventID).Scan(&position, &room)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, fmt.Errorf("store: event %s: %w", eventID, core.ErrNotFound)
	}

	if err != nil {
		return 0, fmt.Errorf("store: event position: %w", err)
	}

	if room != roomID {
		return 0, &core.RequestError{Kind: core.ErrInvalidParam, Message: "Event is for wrong room."}
	}

	return position, nil
}

// LastRoomEventBefore - stream_ordering последнего события комнаты, полученного
// до ts (мс); ok == false - таких нет.
func (db *DB) LastRoomEventBefore(ctx context.Context, roomID string, ts int64) (position int64, ok bool, err error) {
	err = db.pool.QueryRow(ctx, `SELECT stream_ordering FROM events WHERE room_id = $1 AND origin_server_ts < $2
		ORDER BY stream_ordering DESC LIMIT 1`, roomID, ts).Scan(&position)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, false, nil
	}

	if err != nil {
		return 0, false, fmt.Errorf("store: last event before: %w", err)
	}

	return position, true, nil
}

// PurgeRoomHistory удаляет события комнаты до позиции upTo включительно, кроме
// событий текущего состояния и событий, на которые оно опирается (как
// purge_history Synapse: состояние остается, сообщения уходят). Локальные события
// удаляются, только если deleteLocal. Возвращает число удаленных.
func (db *DB) PurgeRoomHistory(ctx context.Context, roomID, serverName string, upTo int64, deleteLocal bool) (int64, error) {
	tag, err := db.pool.Exec(ctx, `DELETE FROM events e
		WHERE e.room_id = $1 AND e.stream_ordering <= $2 AND e.state_key IS NULL
		  AND ($4 OR split_part(e.sender, ':', 2) <> $3)
		  AND NOT EXISTS (SELECT 1 FROM room_state s WHERE s.event_id = e.event_id)`,
		roomID, upTo, serverName, deleteLocal)
	if err != nil {
		return 0, fmt.Errorf("store: purge history: %w", err)
	}

	return tag.RowsAffected(), nil
}

// RoomMediaURIs - mxc-адреса медиа, на которые ссылаются события комнаты (url и
// info.thumbnail_url, как get_media_mxcs_in_room Synapse).
func (db *DB) RoomMediaURIs(ctx context.Context, roomID string) ([]string, error) {
	rows, err := db.pool.Query(ctx, `SELECT DISTINCT uri FROM (
			SELECT e.content ->> 'url' AS uri FROM events e WHERE e.room_id = $1
			UNION ALL
			SELECT e.content -> 'info' ->> 'thumbnail_url' FROM events e WHERE e.room_id = $1
		) AS refs WHERE uri LIKE 'mxc://%' ORDER BY uri`, roomID)
	if err != nil {
		return nil, fmt.Errorf("store: room media: %w", err)
	}

	uris, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return nil, fmt.Errorf("store: room media: %w", err)
	}

	return uris, nil
}

// SetMediaQuarantine помещает медиа в карантин (by - кто) или снимает его (by == "").
// Нет медиа - core.ErrNotFound.
func (db *DB) SetMediaQuarantine(ctx context.Context, serverName, mediaID, by string) error {
	tag, err := db.pool.Exec(ctx, `UPDATE media SET blocked = $3 <> '', quarantined_by = nullif($3, '')
		WHERE server_name = $1 AND media_id = $2 AND ($3 = '' OR NOT safe_from_quarantine)`, serverName, mediaID, by)
	if err != nil {
		return fmt.Errorf("store: media quarantine: %w", err)
	}

	if tag.RowsAffected() == 0 {
		return fmt.Errorf("store: media %s/%s: %w", serverName, mediaID, core.ErrNotFound)
	}

	return nil
}

// UsersMediaUsage - число и объем локальных медиа по пользователям
// (GET /_synapse/admin/v1/statistics/users/media).
func (db *DB) UsersMediaUsage(ctx context.Context, f core.MediaUsageFilter) ([]core.UserMediaUsage, int, error) {
	args := []any{}
	arg := func(value any) string {
		args = append(args, value)

		return fmt.Sprintf("$%d", len(args))
	}

	where := []string{"NOT m.is_remote", "m.uploader IS NOT NULL"}
	where = append(where, "m.created_at >= to_timestamp("+arg(float64(f.FromTS)/1000)+")")

	if f.UntilTS != nil {
		where = append(where, "m.created_at <= to_timestamp("+arg(float64(*f.UntilTS)/1000)+")")
	}

	if f.SearchTerm != "" {
		pattern := arg("%" + escapeLike(f.SearchTerm) + "%")
		where = append(where, "(m.uploader LIKE "+pattern+" OR u.display_name LIKE "+pattern+")")
	}

	column := map[string]string{
		"media_length": "media_length", "media_count": "media_count",
		"user_id": "m.uploader", "displayname": "u.display_name",
	}[f.OrderBy]
	if column == "" {
		column = "m.uploader"
	}

	dir := "ASC"
	if f.Backwards {
		dir = "DESC"
	}

	query := `SELECT m.uploader, u.display_name, count(*) AS media_count, coalesce(sum(m.size_bytes), 0)::bigint AS media_length,
		count(*) OVER ()
		FROM media m LEFT JOIN users u ON u.user_id = m.uploader
		WHERE ` + strings.Join(where, " AND ") + `
		GROUP BY m.uploader, u.display_name
		ORDER BY ` + column + " " + dir + ", m.uploader " + dir + " LIMIT " + arg(f.Limit) + " OFFSET " + arg(f.From)

	rows, err := db.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, 0, fmt.Errorf("store: media usage: %w", err)
	}

	defer rows.Close()

	var (
		out   []core.UserMediaUsage
		total int
	)

	for rows.Next() {
		var (
			usage   core.UserMediaUsage
			display *string
		)

		if err := rows.Scan(&usage.UserID, &display, &usage.MediaCount, &usage.MediaLength, &total); err != nil {
			return nil, 0, fmt.Errorf("store: media usage: %w", err)
		}

		usage.DisplayName = display
		out = append(out, usage)
	}

	return out, total, rows.Err()
}
