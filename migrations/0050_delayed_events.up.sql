-- Отложенные события MSC4140 (Element Call): событие уходит от имени пользователя
-- через delay_ms, если клиент раньше не отменил, не перезапустил и не отправил его
-- сам. is_processed - отправка началась: после нее строка удаляется, а при
-- рестарте сервера такие строки отправляются заново (как в Synapse).
CREATE TABLE delayed_events (
    delay_id     text PRIMARY KEY,
    user_id      text NOT NULL REFERENCES users (user_id) ON DELETE CASCADE,
    device_id    text,
    room_id      text NOT NULL REFERENCES rooms (room_id) ON DELETE CASCADE,
    event_type   text NOT NULL,
    state_key    text,
    content      jsonb NOT NULL,
    delay_ms     bigint NOT NULL CHECK (delay_ms > 0),
    send_ts      bigint NOT NULL,
    txn_id       text,
    is_processed boolean NOT NULL DEFAULT false
);

CREATE INDEX delayed_events_send_ts_idx ON delayed_events (send_ts) WHERE NOT is_processed;
CREATE INDEX delayed_events_user_idx ON delayed_events (user_id, send_ts);

-- Повтор запроса с тем же txn_id того же устройства возвращает тот же delay_id.
CREATE UNIQUE INDEX delayed_events_txn_idx ON delayed_events (user_id, device_id, txn_id)
    WHERE txn_id IS NOT NULL;
