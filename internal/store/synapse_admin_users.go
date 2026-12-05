package store

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/aisa-it/syngo/internal/core"
)

// adminUserColumns - поля пользователя для Admin API Synapse (порядок -
// scanAdminUser): created_at в секундах, last_seen - мс последней активности устройств.
const adminUserColumns = `u.user_id, u.display_name, coalesce(u.avatar_url, ''), u.is_admin, u.deactivated,
	u.shadow_banned, coalesce(u.user_type, ''), u.erased, extract(epoch FROM u.created_at)::bigint,
	coalesce((SELECT (extract(epoch FROM max(d.last_seen_at)) * 1000)::bigint FROM devices d WHERE d.user_id = u.user_id), 0)`

func scanAdminUser(row pgx.Row, extra ...any) (core.AdminUserInfo, error) {
	var u core.AdminUserInfo

	dest := make([]any, 0, 10+len(extra))
	dest = append(dest, &u.UserID, &u.DisplayName, &u.AvatarURL, &u.Admin, &u.Deactivated, &u.ShadowBanned,
		&u.UserType, &u.Erased, &u.CreationTS, &u.LastSeenTS)

	err := row.Scan(append(dest, extra...)...)

	return u, err
}

// adminUserOrder - сортировка списка пользователей по order_by Synapse.
var adminUserOrder = map[string]string{
	"name":          "u.user_id",
	"displayname":   "u.display_name",
	"guest":         "u.user_id",
	"admin":         "u.is_admin",
	"deactivated":   "u.deactivated",
	"user_type":     "u.user_type",
	"avatar_url":    "u.avatar_url",
	"shadow_banned": "u.shadow_banned",
	"creation_ts":   "u.created_at",
	"last_seen_ts":  "10",
	"locked":        "u.user_id",
}

// SynapseAdminUsers - локальные пользователи страницей (GET /_synapse/admin/v2/users).
func (db *DB) SynapseAdminUsers(ctx context.Context, f core.AdminUserFilter) ([]core.AdminUserInfo, int, error) {
	var (
		where []string
		args  []any
	)

	arg := func(value any) string {
		args = append(args, value)

		return fmt.Sprintf("$%d", len(args))
	}

	if f.UserID != "" {
		where = append(where, "u.user_id ILIKE "+arg("%"+escapeLike(f.UserID)+"%"))
	}

	if f.Name != "" {
		pattern := arg("%" + escapeLike(f.Name) + "%")
		where = append(where, "(u.user_id ILIKE "+pattern+" OR u.display_name ILIKE "+pattern+")")
	}

	if f.Deactivated != nil {
		where = append(where, "u.deactivated = "+arg(*f.Deactivated))
	}

	if f.Admins != nil {
		where = append(where, "u.is_admin = "+arg(*f.Admins))
	}

	column, ok := adminUserOrder[f.OrderBy]
	if !ok {
		column = "u.user_id"
	}

	dir := "ASC"
	if f.Backwards {
		dir = "DESC"
	}

	query := `SELECT ` + adminUserColumns + `, count(*) OVER () FROM users u`
	if len(where) > 0 {
		query += " WHERE " + strings.Join(where, " AND ")
	}

	query += fmt.Sprintf(" ORDER BY %s %s, u.user_id %s LIMIT %s OFFSET %s", column, dir, dir, arg(f.Limit), arg(f.From))

	rows, err := db.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, 0, fmt.Errorf("store: admin users: %w", err)
	}

	defer rows.Close()

	var (
		users []core.AdminUserInfo
		total int
	)

	for rows.Next() {
		user, err := scanAdminUser(rows, &total)
		if err != nil {
			return nil, 0, fmt.Errorf("store: admin users: %w", err)
		}

		users = append(users, user)
	}

	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("store: admin users: %w", err)
	}

	// Страница за концом списка: total отдельным запросом.
	if len(users) == 0 && f.From > 0 {
		countQuery := `SELECT count(*) FROM users u`
		if len(where) > 0 {
			countQuery += " WHERE " + strings.Join(where, " AND ")
		}

		if err := db.pool.QueryRow(ctx, countQuery, args[:len(args)-2]...).Scan(&total); err != nil {
			return nil, 0, fmt.Errorf("store: admin users: %w", err)
		}
	}

	return users, total, nil
}

// SynapseAdminUser - пользователь с 3PID и внешними ID (GET /_synapse/admin/v2/users/{id}).
func (db *DB) SynapseAdminUser(ctx context.Context, userID string) (core.AdminUserInfo, error) {
	user, err := scanAdminUser(db.pool.QueryRow(ctx, `SELECT `+adminUserColumns+` FROM users u WHERE u.user_id = $1`, userID))
	if errors.Is(err, pgx.ErrNoRows) {
		return core.AdminUserInfo{}, fmt.Errorf("store: admin user %s: %w", userID, core.ErrNotFound)
	}

	if err != nil {
		return core.AdminUserInfo{}, fmt.Errorf("store: admin user: %w", err)
	}

	if user.Threepids, err = db.Threepids(ctx, userID); err != nil {
		return core.AdminUserInfo{}, err
	}

	rows, err := db.pool.Query(ctx, `SELECT auth_provider, external_id FROM user_external_ids
		WHERE user_id = $1 ORDER BY auth_provider, external_id`, userID)
	if err != nil {
		return core.AdminUserInfo{}, fmt.Errorf("store: admin user external ids: %w", err)
	}

	defer rows.Close()

	for rows.Next() {
		var id core.ExternalID
		if err := rows.Scan(&id.AuthProvider, &id.ExternalID); err != nil {
			return core.AdminUserInfo{}, fmt.Errorf("store: admin user external ids: %w", err)
		}

		user.ExternalIDs = append(user.ExternalIDs, id)
	}

	return user, rows.Err()
}

// Threepids - 3PID пользователя.
func (db *DB) Threepids(ctx context.Context, userID string) ([]core.Threepid, error) {
	rows, err := db.pool.Query(ctx, `SELECT medium, address, added_at, validated_at FROM user_threepids
		WHERE user_id = $1 ORDER BY added_at, medium, address`, userID)
	if err != nil {
		return nil, fmt.Errorf("store: threepids: %w", err)
	}

	defer rows.Close()

	var out []core.Threepid

	for rows.Next() {
		var tp core.Threepid
		if err := rows.Scan(&tp.Medium, &tp.Address, &tp.AddedAt, &tp.ValidatedAt); err != nil {
			return nil, fmt.Errorf("store: threepids: %w", err)
		}

		out = append(out, tp)
	}

	return out, rows.Err()
}

// ReplaceThreepids заменяет 3PID пользователя набором wanted: новые добавляются с
// added_at = validated_at = now, лишние удаляются. Адрес чужого пользователя -
// core.ErrConflict.
func (db *DB) ReplaceThreepids(ctx context.Context, userID string, wanted []core.Threepid, now int64) error {
	return pgx.BeginFunc(ctx, db.pool, func(tx pgx.Tx) error {
		mediums := make([]string, 0, len(wanted))
		addresses := make([]string, 0, len(wanted))

		for _, tp := range wanted {
			mediums = append(mediums, tp.Medium)
			addresses = append(addresses, tp.Address)

			tag, err := tx.Exec(ctx, `INSERT INTO user_threepids (user_id, medium, address, validated_at, added_at)
				VALUES ($1, $2, $3, $4, $4)
				ON CONFLICT (medium, address) DO UPDATE SET user_id = user_threepids.user_id
				WHERE user_threepids.user_id = EXCLUDED.user_id`, userID, tp.Medium, tp.Address, now)
			if err != nil {
				return fmt.Errorf("store: threepid %s: %w", tp.Medium, err)
			}

			if tag.RowsAffected() == 0 {
				return fmt.Errorf("store: threepid %s %s of another user: %w", tp.Medium, tp.Address, core.ErrConflict)
			}
		}

		_, err := tx.Exec(ctx, `DELETE FROM user_threepids WHERE user_id = $1
			AND (medium, address) NOT IN (SELECT * FROM unnest($2::text[], $3::text[]))`, userID, mediums, addresses)

		return err
	})
}

// ReplaceExternalIDs заменяет внешние ID пользователя (SSO); ID другого
// пользователя - core.ErrConflict (409 в Synapse).
func (db *DB) ReplaceExternalIDs(ctx context.Context, userID string, ids []core.ExternalID) error {
	err := pgx.BeginFunc(ctx, db.pool, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `DELETE FROM user_external_ids WHERE user_id = $1`, userID); err != nil {
			return err
		}

		for _, id := range ids {
			if _, err := tx.Exec(ctx, `INSERT INTO user_external_ids (auth_provider, external_id, user_id)
				VALUES ($1, $2, $3)`, id.AuthProvider, id.ExternalID, userID); err != nil {
				return err
			}
		}

		return nil
	})

	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return fmt.Errorf("store: external id is already in use: %w", core.ErrConflict)
	}

	if err != nil {
		return fmt.Errorf("store: replace external ids: %w", err)
	}

	return nil
}

// SetUserFlags меняет shadow_banned, user_type и erased (nil - не трогать).
func (db *DB) SetUserFlags(ctx context.Context, userID string, flags core.AdminUserFlags) error {
	tag, err := db.pool.Exec(ctx, `UPDATE users SET
		shadow_banned = coalesce($2, shadow_banned),
		user_type = CASE WHEN $3 THEN nullif($4, '') ELSE user_type END,
		erased = coalesce($5, erased)
		WHERE user_id = $1`,
		userID, flags.ShadowBanned, flags.UserType != nil, deref(flags.UserType), flags.Erased)
	if err != nil {
		return fmt.Errorf("store: user flags: %w", err)
	}

	if tag.RowsAffected() == 0 {
		return fmt.Errorf("store: user %s: %w", userID, core.ErrNotFound)
	}

	return nil
}

func deref(value *string) string {
	if value == nil {
		return ""
	}

	return *value
}

// UserShadowBanned - пользователь в shadow ban.
func (db *DB) UserShadowBanned(ctx context.Context, userID string) (bool, error) {
	var banned bool

	err := db.pool.QueryRow(ctx, `SELECT shadow_banned FROM users WHERE user_id = $1`, userID).Scan(&banned)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}

	if err != nil {
		return false, fmt.Errorf("store: shadow banned: %w", err)
	}

	return banned, nil
}

// RatelimitOverrides - переопределенные лимиты всех пользователей.
func (db *DB) RatelimitOverrides(ctx context.Context) (map[string]core.RatelimitOverride, error) {
	rows, err := db.pool.Query(ctx, `SELECT user_id, messages_per_second, burst_count FROM ratelimit_override`)
	if err != nil {
		return nil, fmt.Errorf("store: ratelimit overrides: %w", err)
	}

	defer rows.Close()

	out := map[string]core.RatelimitOverride{}

	for rows.Next() {
		var (
			userID string
			o      core.RatelimitOverride
		)

		if err := rows.Scan(&userID, &o.MessagesPerSecond, &o.BurstCount); err != nil {
			return nil, fmt.Errorf("store: ratelimit overrides: %w", err)
		}

		out[userID] = o
	}

	return out, rows.Err()
}

// SetRatelimitOverride задает лимит пользователя.
func (db *DB) SetRatelimitOverride(ctx context.Context, userID string, o core.RatelimitOverride) error {
	if _, err := db.pool.Exec(ctx, `INSERT INTO ratelimit_override (user_id, messages_per_second, burst_count)
		VALUES ($1, $2, $3) ON CONFLICT (user_id) DO UPDATE
		SET messages_per_second = EXCLUDED.messages_per_second, burst_count = EXCLUDED.burst_count`,
		userID, o.MessagesPerSecond, o.BurstCount); err != nil {
		return fmt.Errorf("store: set ratelimit override: %w", err)
	}

	return nil
}

// DeleteRatelimitOverride убирает лимит пользователя.
func (db *DB) DeleteRatelimitOverride(ctx context.Context, userID string) error {
	if _, err := db.pool.Exec(ctx, `DELETE FROM ratelimit_override WHERE user_id = $1`, userID); err != nil {
		return fmt.Errorf("store: delete ratelimit override: %w", err)
	}

	return nil
}
