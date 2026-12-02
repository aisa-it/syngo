package store

import (
	"context"
	"fmt"
)

// outboxChannel - канал LISTEN/NOTIFY, по которому воркер outbox узнает о
// постановке в очередь. pg_notify в транзакции постановки доставляется только
// после ее коммита: воркер не просыпается раньше, чем строка станет видна, и
// пробуждение работает между инстансами.
const outboxChannel = "syngo_federation_outbox"

// notifyOutbox сообщает воркеру о новых элементах outbox (в транзакции - при
// ее коммите; ex - транзакция или пул). PostgreSQL схлопывает одинаковые
// уведомления одной транзакции.
func notifyOutbox(ctx context.Context, ex execer) error {
	if _, err := ex.Exec(ctx, `SELECT pg_notify($1, '')`, outboxChannel); err != nil {
		return fmt.Errorf("store: notify outbox: %w", err)
	}

	return nil
}

// ListenOutbox держит соединение с LISTEN на канале outbox и вызывает wake на
// каждое уведомление. Возвращается при отмене ctx или обрыве соединения:
// вызывающий переподключается, а опрос по таймеру воркера страхует пропуски.
//
// Раньше воркер только опрашивал очередь раз в 5 секунд, и каждое событие для
// других серверов ждало отправки до 5 секунд.
func (db *DB) ListenOutbox(ctx context.Context, wake func()) error {
	if db == nil || db.pool == nil {
		return ErrNotConfigured
	}

	conn, err := db.pool.Acquire(ctx)
	if err != nil {
		return fmt.Errorf("store: listen outbox: %w", err)
	}

	defer func() {
		// Соединение возвращается в пул без подписки (сломанное пул закроет сам).
		_, _ = conn.Exec(context.WithoutCancel(ctx), "UNLISTEN *")
		conn.Release()
	}()

	if _, err := conn.Exec(ctx, "LISTEN "+outboxChannel); err != nil {
		return fmt.Errorf("store: listen outbox: %w", err)
	}

	for {
		if _, err := conn.Conn().WaitForNotification(ctx); err != nil {
			return fmt.Errorf("store: wait outbox notification: %w", err)
		}

		wake()
	}
}
