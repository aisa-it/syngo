-- Synapse-совместимый Admin API (/_synapse/admin): поля пользователя, которые
-- отдает и меняет Synapse.
ALTER TABLE users ADD COLUMN shadow_banned boolean NOT NULL DEFAULT false;
ALTER TABLE users ADD COLUMN user_type text;
ALTER TABLE users ADD COLUMN erased boolean NOT NULL DEFAULT false;

-- 3PID пользователей (email, msisdn), как user_threepids Synapse: их отдает и
-- меняет Admin API, позже - /account/3pid.
CREATE TABLE user_threepids (
    user_id      text   NOT NULL REFERENCES users (user_id) ON DELETE CASCADE,
    medium       text   NOT NULL,
    address      text   NOT NULL,
    validated_at bigint NOT NULL,
    added_at     bigint NOT NULL,
    PRIMARY KEY (medium, address)
);

CREATE INDEX user_threepids_user_idx ON user_threepids (user_id);

-- Свой лимит запросов пользователя (ratelimit_override Synapse); 0/0 - без лимита.
CREATE TABLE ratelimit_override (
    user_id             text   PRIMARY KEY REFERENCES users (user_id) ON DELETE CASCADE,
    messages_per_second bigint NOT NULL CHECK (messages_per_second >= 0),
    burst_count         bigint NOT NULL CHECK (burst_count >= 0)
);

-- Фоновые задачи Admin API (scheduled_tasks Synapse): удаление комнаты и purge
-- истории. Статус - scheduled, active, complete, failed.
CREATE TABLE admin_tasks (
    task_id    text   PRIMARY KEY,
    action     text   NOT NULL,
    room_id    text   NOT NULL,
    status     text   NOT NULL,
    params     jsonb  NOT NULL DEFAULT '{}',
    result     jsonb,
    error      text,
    created_ts bigint NOT NULL,
    updated_ts bigint NOT NULL
);

CREATE INDEX admin_tasks_room_idx ON admin_tasks (room_id, created_ts);
