package store

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
)

// StateGroupEntryRow - запись импортируемой группы состояния.
type StateGroupEntryRow struct {
	Type     string
	StateKey string
	EventID  string
}

// StateGroupRow - импортируемая группа состояния источника (state_groups
// Synapse): id сохраняется, PrevGroup - основа дельты (0 - снимок).
type StateGroupRow struct {
	ID        int64
	RoomID    string
	PrevGroup int64
	Entries   []StateGroupEntryRow
}

// InsertStateGroups пишет группы состояния источника идемпотентно (повтор
// записи той же группы или ее части ничего не меняет). Основа ставится, если
// она уже есть; иначе ссылка возвращается отложенной (id -> prev_group) и
// проставляется в FinishStateGroups: prev_group ссылается на state_groups.
func (db *DB) InsertStateGroups(ctx context.Context, groups []StateGroupRow) (map[int64]int64, error) {
	if db == nil || db.pool == nil {
		return nil, ErrNotConfigured
	}

	if len(groups) == 0 {
		return nil, nil
	}

	const groupQuery = `
		INSERT INTO state_groups (id, room_id, prev_group, chain_len)
		SELECT $1, $2, (SELECT id FROM state_groups WHERE id = $3), 0
		ON CONFLICT (id) DO NOTHING`

	const entriesQuery = `
		INSERT INTO state_group_entries (state_group, type, state_key, event_id)
		SELECT $1, t, k, e FROM unnest($2::text[], $3::text[], $4::text[]) AS s(t, k, e)
		ON CONFLICT (state_group, type, state_key) DO NOTHING`

	// Пачка выполняется по порядку: основа, записанная выше в той же пачке,
	// уже видна дельте.
	batch := &pgx.Batch{}

	ids := make([]int64, 0, len(groups))

	for i := range groups {
		group := &groups[i]

		var prev any
		if group.PrevGroup != 0 {
			prev = group.PrevGroup
		}

		batch.Queue(groupQuery, group.ID, group.RoomID, prev)
		ids = append(ids, group.ID)

		if len(group.Entries) == 0 {
			continue
		}

		types := make([]string, len(group.Entries))
		keys := make([]string, len(group.Entries))
		events := make([]string, len(group.Entries))

		for j, entry := range group.Entries {
			types[j], keys[j], events[j] = entry.Type, entry.StateKey, entry.EventID
		}

		batch.Queue(entriesQuery, group.ID, types, keys, events)
	}

	if err := db.pool.SendBatch(ctx, batch).Close(); err != nil {
		return nil, fmt.Errorf("store: import state groups: %w", err)
	}

	// Отложенные ссылки: у группы источника есть основа, а в БД prev_group пуст.
	expected := make(map[int64]int64, len(groups))

	for i := range groups {
		if groups[i].PrevGroup != 0 {
			expected[groups[i].ID] = groups[i].PrevGroup
		}
	}

	if len(expected) == 0 {
		return nil, nil
	}

	rows, err := db.pool.Query(ctx,
		`SELECT id FROM state_groups WHERE id = ANY($1) AND prev_group IS NULL`, ids)
	if err != nil {
		return nil, fmt.Errorf("store: import state groups: %w", err)
	}

	missing, err := pgx.CollectRows(rows, pgx.RowTo[int64])
	if err != nil {
		return nil, fmt.Errorf("store: import state groups: %w", err)
	}

	pending := map[int64]int64{}

	for _, id := range missing {
		if prev, ok := expected[id]; ok {
			pending[id] = prev
		}
	}

	return pending, nil
}

// FinishStateGroups завершает импорт групп состояния: проставляет отложенные
// ссылки на основу; группы, чьей основы нет (дельта без основы неполна),
// удаляет вместе с потомками и связями событий (каскадом) - у таких событий
// состояние на позиции считается эвристикой, а не по неполной группе; считает
// chain_len по цепочкам и поднимает sequence state_groups выше импортированных
// id. Возвращает число групп в БД и число удаленных групп.
func (db *DB) FinishStateGroups(ctx context.Context, pending map[int64]int64) (groups, broken int64, err error) {
	if db == nil || db.pool == nil {
		return 0, 0, ErrNotConfigured
	}

	tx, err := db.pool.Begin(ctx)
	if err != nil {
		return 0, 0, fmt.Errorf("store: finish state groups: %w", err)
	}

	defer func() { _ = tx.Rollback(ctx) }()

	if len(pending) > 0 {
		ids := make([]int64, 0, len(pending))
		prevs := make([]int64, 0, len(pending))

		for id, prev := range pending {
			ids = append(ids, id)
			prevs = append(prevs, prev)
		}

		if _, err := tx.Exec(ctx, `
			UPDATE state_groups g SET prev_group = p.prev
			FROM unnest($1::bigint[], $2::bigint[]) AS p(id, prev)
			WHERE g.id = p.id AND EXISTS (SELECT 1 FROM state_groups b WHERE b.id = p.prev)`, ids, prevs); err != nil {
			return 0, 0, fmt.Errorf("store: state group edges: %w", err)
		}

		tag, err := tx.Exec(ctx, `
			WITH RECURSIVE bad (id) AS (
				SELECT p.id FROM unnest($1::bigint[], $2::bigint[]) AS p(id, prev)
				WHERE NOT EXISTS (SELECT 1 FROM state_groups b WHERE b.id = p.prev)
				UNION
				SELECT g.id FROM state_groups g JOIN bad ON g.prev_group = bad.id
			)
			DELETE FROM state_groups WHERE id IN (SELECT id FROM bad)`, ids, prevs)
		if err != nil {
			return 0, 0, fmt.Errorf("store: broken state groups: %w", err)
		}

		broken = tag.RowsAffected()
	}

	// chain_len - число дельт до снимка: по нему запись новых событий решает,
	// дельта или новый снимок.
	if _, err := tx.Exec(ctx, `
		WITH RECURSIVE chain (id, len) AS (
			SELECT id, 0 FROM state_groups WHERE prev_group IS NULL
			UNION ALL
			SELECT g.id, c.len + 1 FROM state_groups g JOIN chain c ON g.prev_group = c.id
		)
		UPDATE state_groups s SET chain_len = c.len FROM chain c
		WHERE s.id = c.id AND s.chain_len <> c.len`); err != nil {
		return 0, 0, fmt.Errorf("store: state group chains: %w", err)
	}

	if err := tx.QueryRow(ctx, `
		SELECT count(*), setval(pg_get_serial_sequence('state_groups', 'id'),
		                        greatest(coalesce(max(id), 1), 1))
		FROM state_groups`).Scan(&groups, new(int64)); err != nil {
		return 0, 0, fmt.Errorf("store: state groups sequence: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return 0, 0, fmt.Errorf("store: finish state groups: %w", err)
	}

	return groups, broken, nil
}
