-- Недостающие endpoint-ы synapse-admin UI: жалобы на события, registration
-- tokens, защита медиа от карантина и комнаты server notices.

ALTER TABLE media ADD COLUMN safe_from_quarantine boolean NOT NULL DEFAULT false;

CREATE TABLE event_reports (
    id          bigserial PRIMARY KEY,
    room_id     text NOT NULL,
    event_id    text NOT NULL REFERENCES events (event_id) ON DELETE CASCADE,
    user_id     text NOT NULL REFERENCES users (user_id) ON DELETE CASCADE,
    reason      text,
    score       integer,
    content     jsonb NOT NULL,
    received_ts bigint NOT NULL
);
CREATE INDEX event_reports_room_idx ON event_reports (room_id, id);
CREATE INDEX event_reports_user_idx ON event_reports (user_id, id);
CREATE INDEX event_reports_event_idx ON event_reports (event_id);

CREATE TABLE registration_tokens (
    token        text PRIMARY KEY,
    uses_allowed integer CHECK (uses_allowed IS NULL OR uses_allowed >= 0),
    pending      integer NOT NULL DEFAULT 0 CHECK (pending >= 0),
    completed    integer NOT NULL DEFAULT 0 CHECK (completed >= 0),
    expiry_time  bigint
);

CREATE TABLE server_notice_rooms (
    user_id text PRIMARY KEY REFERENCES users (user_id) ON DELETE CASCADE,
    room_id text NOT NULL UNIQUE REFERENCES rooms (room_id) ON DELETE CASCADE
);
