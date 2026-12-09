package main

// Пакетная запись данных пользователей. Раньше каждая запись шла отдельной
// транзакцией: на 3.4 млн записей шаг 3.3a занимал 4 ч 38 мин (33 записи/с,
// упор в fsync на каждый commit). Теперь записи копятся по -batch штук и пишутся
// одной транзакцией одним пакетом запросов (pipeline pgx), как события в
// syngo-import-events. Если в пачке есть ошибочная запись, пачка откатывается и
// записывается заново по одной: ошибка попадает в отчет со своей строкой, а
// остальные записи пачки сохраняются, как раньше.

import (
	"context"
	"slices"

	"github.com/jackc/pgx/v5"
)

// userOp - одна запись данных пользователя в пачке.
type userOp struct {
	line    int
	kind    string
	counter *int
	query   string
	args    []any
	// checked - запрос возвращает bool; false - запись пропущена (ключ удаленного устройства).
	checked bool
	// inboxUser, inboxDevice - получатель to-device: на него берется та же
	// advisory-блокировка, что и раньше, чтобы два импорта не задвоили доставку.
	inboxUser, inboxDevice string
	skipped                bool
}

// queue ставит запрос текущей записи в пачку.
func (im *importer) queue(query string, args ...any) error {
	im.staged.query, im.staged.args = query, args

	return nil
}

// queueForDevice ставит в пачку вставку ключа устройства ($1 - user_id, $2 - device_id):
// запрос видит CTE device(ok) и пишет только при существующем устройстве. Synapse
// не удаляет one-time и fallback keys вместе с устройством, и раньше такие строки
// падали на внешнем ключе на devices (код возврата 1); теперь они - skipped.
func (im *importer) queueForDevice(insert string, args ...any) error {
	im.staged.checked = true

	return im.queue(`
		WITH device AS (
			SELECT EXISTS (SELECT 1 FROM devices WHERE user_id = $1::text AND device_id = $2::text) AS ok
		), written AS (`+insert+`)
		SELECT ok FROM device`, args...)
}

// flushUserData пишет накопленную пачку. Ошибки записей уходят в отчет.
func (im *importer) flushUserData(ctx context.Context) {
	if len(im.pending) == 0 {
		return
	}

	ops := im.pending
	im.pending = nil

	if err := im.writeUserOps(ctx, ops); err == nil {
		im.applyUserOps(ops)

		return
	}

	for i := range ops {
		one := ops[i : i+1]

		if err := im.writeUserOps(ctx, one); err != nil {
			im.errors = append(im.errors, importError{Line: ops[i].line, Kind: ops[i].kind, Error: err.Error()})

			continue
		}

		im.applyUserOps(one)
	}
}

// writeUserOps пишет записи одной транзакцией одним пакетом запросов.
func (im *importer) writeUserOps(ctx context.Context, ops []userOp) error {
	return pgx.BeginFunc(ctx, im.db.Pool(), func(tx pgx.Tx) error {
		batch := &pgx.Batch{}

		locks := inboxLocks(ops)
		for _, lock := range locks {
			batch.Queue(`SELECT pg_advisory_xact_lock(hashtextextended(jsonb_build_array($1::text, $2::text)::text, 179))`,
				lock[0], lock[1])
		}

		for i := range ops {
			batch.Queue(ops[i].query, ops[i].args...)
		}

		results := tx.SendBatch(ctx, batch)

		for range locks {
			if _, err := results.Exec(); err != nil {
				_ = results.Close()

				return err
			}
		}

		for i := range ops {
			if !ops[i].checked {
				if _, err := results.Exec(); err != nil {
					_ = results.Close()

					return err
				}

				continue
			}

			var ok bool
			if err := results.QueryRow().Scan(&ok); err != nil {
				_ = results.Close()

				return err
			}

			ops[i].skipped = !ok
		}

		return results.Close()
	})
}

// applyUserOps учитывает записанные записи в счетчиках.
func (im *importer) applyUserOps(ops []userOp) {
	for i := range ops {
		if ops[i].skipped {
			im.counts.Skipped++
			im.counts.OrphanDeviceKeys++

			continue
		}

		*ops[i].counter++
	}
}

// inboxLocks - получатели to-device пачки без повторов, по возрастанию: две
// параллельные пачки берут блокировки в одном порядке и не встают в deadlock.
func inboxLocks(ops []userOp) [][2]string {
	var locks [][2]string

	for i := range ops {
		if ops[i].inboxUser != "" {
			locks = append(locks, [2]string{ops[i].inboxUser, ops[i].inboxDevice})
		}
	}

	slices.SortFunc(locks, func(a, b [2]string) int {
		if a[0] != b[0] {
			if a[0] < b[0] {
				return -1
			}

			return 1
		}

		switch {
		case a[1] < b[1]:
			return -1
		case a[1] > b[1]:
			return 1
		}

		return 0
	})

	return slices.Compact(locks)
}
