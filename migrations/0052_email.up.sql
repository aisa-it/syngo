-- Подтверждение адреса при добавлении 3PID (threepid_validation_session и
-- threepid_validation_token Synapse): письмо со ссылкой, переход по ней
-- отмечает сессию подтвержденной, затем /account/3pid/add добавляет адрес.
CREATE TABLE threepid_validation_sessions (
    session_id        text   PRIMARY KEY,
    medium            text   NOT NULL,
    address           text   NOT NULL,
    client_secret     text   NOT NULL,
    last_send_attempt bigint NOT NULL,
    validated_at      bigint,
    created_ts        bigint NOT NULL
);

CREATE INDEX threepid_validation_sessions_secret_idx
    ON threepid_validation_sessions (client_secret, medium, address);

CREATE TABLE threepid_validation_tokens (
    token      text   PRIMARY KEY,
    session_id text   NOT NULL REFERENCES threepid_validation_sessions (session_id) ON DELETE CASCADE,
    next_link  text,
    expires_ts bigint NOT NULL
);

-- Email-пушеры (kind=email): до какой позиции уведомления разобраны и пауза
-- между письмами по комнатам (pushers.last_stream_ordering и pusher_throttle
-- Synapse). Удаление пушера удаляет и их.
CREATE TABLE email_pusher_state (
    user_id              text   NOT NULL,
    app_id               text   NOT NULL,
    pushkey              text   NOT NULL,
    last_stream_ordering bigint NOT NULL,
    PRIMARY KEY (user_id, app_id, pushkey),
    FOREIGN KEY (user_id, app_id, pushkey) REFERENCES pushers (user_id, app_id, pushkey) ON DELETE CASCADE
);

CREATE TABLE email_pusher_throttle (
    user_id      text   NOT NULL,
    app_id       text   NOT NULL,
    pushkey      text   NOT NULL,
    room_id      text   NOT NULL,
    last_sent_ts bigint NOT NULL,
    throttle_ms  bigint NOT NULL,
    PRIMARY KEY (user_id, app_id, pushkey, room_id),
    FOREIGN KEY (user_id, app_id, pushkey) REFERENCES pushers (user_id, app_id, pushkey) ON DELETE CASCADE
);
