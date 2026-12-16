# Changelog

Versions follow `v1.<Synapse minor>.<syngo patch>`: the minor number is the Synapse release
that syngo is verified against (database migration with `syngo-export`/`syngo-import`,
federation interop, Client-Server API behaviour). Patch releases are syngo releases on the
same Synapse baseline. See "Versions and compatibility" in the README.

## v1.165.16 - 2026-12-16

Patch release on the Synapse 1.165 baseline: history pagination end-of-timeline fix.

- Omitted `end` from `/messages` responses when no events are returned. Rust SDK/Element X
  treats a missing `end` as the start of the timeline; returning `end == start` left newly
  created rooms with a permanent history-loading spinner.

## v1.165.15 - 2026-12-09

Patch release on the Synapse 1.165 baseline: migration fixes found on a production-size rehearsal.

- **`syngo-import` writes user data in batches.** Step 3.3a (devices, tokens, E2EE keys, key
  backup, account data, push rules, pushers, filters, to-device, receipts) used one transaction
  per record: 3.4 million records took 4 h 38 min (33 records/s, bound by fsync). Records are now
  written `-batch` (500) at a time in one transaction as one pipelined request batch, like events
  in `syngo-import-events`. A failing record rolls back only its batch, which is then rewritten
  record by record, so the error is still reported with its line and the other records are kept.
  To-device messages take one statement per message instead of five round trips with a lookup in
  `device_inbox`. On a synthetic 30,000-record dump: 13,700 records/s instead of 900.
- **One-time and fallback keys of deleted devices no longer fail the import.** Synapse keeps them
  after the device is deleted; `syngo-import` failed on the `devices` foreign key and returned
  exit code 1. They are now skipped (`skipped`, `orphan_device_keys` in the report), and
  `export.sql` exports only keys of existing devices, as it already did for `device_keys`.
- **`event_id` of events with an empty `type`.** The reference hash kept the content of such
  events, while Synapse prunes it to `{}` as for any type without protected keys; the
  `event_id` of such an event did not match (`syngo-import-events`: `event_id mismatch=1`,
  exit code 1). The same function computes event ids of events received over federation, so the
  fix applies there too.
- **`export.sql` streams results.** `psql` kept the whole result of each query in memory
  (4.5 GB RSS for a 5.8 GB dump); the script now sets `FETCH_COUNT` 10000, and `psql` reads
  through a cursor.
- **`tools/migration-acceptance/run.sh synapse` runs step 3.3a** with `-verify`, as in the
  runbook, and checks the user's devices through the API. Import errors and verification
  mismatches fail the acceptance.

Upgrade notes: export again with the new `export.sql`. A dump made by the old script still
imports (orphaned keys are skipped), but `-verify` then reports a mismatch in `one_time_keys` or
`fallback_keys` for users with such keys, since the old `user_stats` counts them.

## v1.165.14 - 2026-12-08

Patch release on the Synapse 1.165 baseline: UI-compatible registration-token creation.

- Added `POST /_synapse/admin/v1/registration_tokens/new` as the UI-compatible alias for creating
  registration tokens, while retaining the existing direct POST route.

## v1.165.13 - 2026-12-08

Patch release on the Synapse 1.165 baseline: remaining synapse-admin UI endpoints.

- Added the remaining synapse-admin UI endpoints: whois, user media/pushers, room state,
  forward extremities, event reports (including client event reporting), registration-token CRUD,
  media protect/unprotect and server notices. Migration 0053 adds their persistent state.
  Registration-token CRUD is not yet connected to the `m.registration_token` UIA flow.

## v1.165.12 - 2026-12-08

Patch release on the Synapse 1.165 baseline: email/3PID support and unified operator utilities.

- Added email 3PID validation, login by email, unread notification mail and signed unsubscribe links.
  SMTP is configured in the `email` section; per-address request-token limits and optional
  3PID error inhibition protect the public endpoint. Email-based password reset, SMS and
  identity-server binding remain unsupported.
- Fixed batch push processing for invited local users so invitation notifications are recorded
  and emailed without subscribing the invitee to later room messages.
- Added a single `syngo-admin` binary with subcommands for user registration, password hashing,
  signing keys and recent-signup review. `make admin-tools` also creates the upstream-compatible
  symlinks `register_new_matrix_user`, `hash_password`, `generate_signing_key`,
  `export_signing_key` and `synapse_review_recent_signups`. The binary and links are included
  in the production image. See `docs/synapse-utilities.md` for the compatibility matrix.

## v1.165.11 - 2026-12-05
Patch release on the Synapse 1.165 baseline: Synapse-compatible admin API.

- **New `/_synapse/admin` API in Synapse 1.165 formats**, so synapse-admin and scripts written
  for Synapse keep working after the move.
  - **Access** works as in Synapse: the access token of a user with the admin flag; other
    users get `403 M_FORBIDDEN` "You are not a server admin".
  - **Switch:** `admin.synapse_api`, on by default and independent of the own admin contour
    (`admin.enabled`, `/_syngo/admin`).
  - **Audit:** every change is written to `admin_audit` on behalf of the admin.
  - **ADR-0008** has an amendment with the decision and the differences from Synapse.
- **Users:**
  - `GET /v2/users` (and v3) with filters, sorting and `next_token`;
  - `GET`/`PUT /v2/users/{userId}`: creating (201) and changing users, with password,
    display name, avatar, admin, deactivation, 3PIDs, SSO external IDs and `user_type`;
  - `POST /v1/deactivate/{userId}` with `erase`;
  - `POST /v1/users/{userId}/login`: a token on behalf of the user;
  - `GET /v1/users/{userId}/joined_rooms`;
  - devices: list, create, rename, delete, `delete_devices`;
  - `override_ratelimit`: a per-user rate limit, 0/0 removes it;
  - `shadow_ban`.
- **Shadow ban as in Synapse.** The user's messages, state, redactions, invites (also in
  `createRoom`) and typing get successful responses after a 1-10 s delay but do nothing. The
  user's profile changes are not sent to rooms. Joining and leaving work as usual.
- **Rooms:**
  - `GET /v1/rooms` (filters, sorting, pagination), `/v1/rooms/{roomId}` (summary) and
    `/members`;
  - `POST /v1/join/{roomIdOrAlias}`;
  - `POST /v1/rooms/{roomIdOrAlias}/make_room_admin`;
  - deleting a room:
    - variants: `DELETE /v1/rooms/{roomId}` (synchronous) and `DELETE /v2/rooms/{roomId}` (a
      background task with `delete_status` by id and by room);
    - what deletion does: local members leave; with `new_room_user_id`, they move to a new
      room with a message and the local aliases move too; block and purge are optional;
  - `POST /v1/purge_history/{roomId}` with `purge_history_status`.
- **Media:**
  - `GET /v1/room/{roomId}/media`;
  - quarantine and unquarantine;
  - `DELETE /v1/media/{server}/{mediaId}` for local media;
  - `POST /v1/purge_media_cache` (cache of other servers' media not accessed since
    `before_ts`);
  - `GET /v1/statistics/users/media`.
- **`GET /v1/server_version`.**
- **Migration 0051:**
  - users get `shadow_banned`, `user_type` and `erased`;
  - new tables `user_threepids` (3PIDs), `ratelimit_override` and `admin_tasks`.
- **Not supported:** locking users (`locked: true` returns 400) and guest users.

## v1.165.10 - 2026-12-05

Patch release on the Synapse 1.165 baseline: Element Call support (MSC4140, MSC4143).

- **Delayed events (MSC4140).** A client schedules an event with a delay. The server sends it
  as that user unless the client cancels it, restarts the delay or sends it itself. Element
  Call uses this to end a call for a participant whose client disappeared. Behaviour follows
  Synapse 1.165.
  - Scheduling:
    - `?org.matrix.msc4140.delay=<ms>` on `PUT /rooms/{roomId}/send/...` and
      `PUT /rooms/{roomId}/state/...`;
    - `PUT /_matrix/client/unstable/org.matrix.msc4140/rooms/{roomId}/delayed_event/{type}/{txnId}`
      with `delay_ms`, `content` and `state_key`.

    All three return `{"delay_id"}`. Repeating a request with the same transaction ID returns
    the same `delay_id`.
  - Management under `/_matrix/client/unstable/org.matrix.msc4140/delayed_events`:
    - list (with the legacy `delay` and `running_since` fields) and single;
    - `cancel`, `restart` and `send`, both as a `POST` with `{"action"}` and as their own
      paths.
  - An event that could not be sent now (auth rules against the current state) is refused
    when it is scheduled. A change of the user's own membership is checked when it is sent.
  - Errors:
    - `ORG.MATRIX.MSC4140_DELAY_TOO_LARGE` above the maximum delay;
    - `429 M_LIMIT_EXCEEDED` with `retry_after_ms` above the per-user limit;
    - `403 M_FORBIDDEN` when delayed events are disabled;
    - `404 M_NOT_FOUND` for an unknown or foreign `delay_id`.
  - Sending:
    - A background loop in `syngod` sends due events. Of several due events with the same
      state key, only the first is sent.
    - Events whose sending was interrupted by a restart are sent again after it. The send is
      keyed by `delay_id`, so this cannot produce a second event.
    - Deactivating a user cancels their pending events.
  - Advertised as `org.matrix.msc4140` in `/versions` `unstable_features` and as
    `org.matrix.msc4140.delayed_events` (`max_delay_ms`, `max_scheduled`) in `/capabilities`.
  - New config section `delayed_events`: `max_event_delay_duration` (0 = disabled, as in
    Synapse; Element Call recommends 24h) and `max_per_user` (default 100). New limiter
    `rate_limit.delayed_event_mgmt` (1/s, burst 5, like Synapse's `rc_delayed_event_mgmt`).
    New table `delayed_events` (migration 0050).
- **MatrixRTC transports (MSC4143).** `GET /_matrix/client/v1/rtc/transports` (`transports`)
  and `GET /_matrix/client/unstable/org.matrix.msc4143/rtc/transports` (`rtc_transports`, `{}`
  when none) serve the new `matrix_rtc.transports` config section. It is validated like
  Synapse's: `livekit` needs `url` or `livekit_service_url`, `m.livekit` needs `url`.
  `/versions` advertises `org.matrix.msc4143` and `org.matrix.msc4143.stable`.
- The runbook lists the matching Synapse settings. Delayed events pending in Synapse are not
  migrated; Element Call schedules them again when the user rejoins a call.

## v1.165.9 - 2026-12-05

Patch release on the Synapse 1.165 baseline: space creation policy.

- New config section `space_policy` replaces the Synapse module
  `space_policy.SpaceCreationPolicy`. It applies to rooms created with
  `creation_content.type = m.space`; ordinary rooms are not restricted.
  - `allowed_creators`: users who may create spaces. Empty means everyone.
  - `block_personal_favorites` with `favorites_names` (default: "Избранное", "Favorites",
    "Favourites"): spaces with such a name are refused, also for allowed creators. The name
    comes from `name` and from `m.room.name` in `initial_state`, compared case-insensitively
    without surrounding spaces.
  - A refusal is `403 M_FORBIDDEN` with `forbidden_message` or `favorites_message` from the
    config.
- The policy runs where Synapse calls a module's `user_may_create_room`:
  - in `createRoom`, where server admins are not checked;
  - when a space is replaced with `/upgrade`. This check applies to everyone, and the
    replacement stays a space.
- The runbook shows where to move the module settings from `homeserver.yaml`.

## v1.165.8 - 2026-12-04

Patch release on the Synapse 1.165 baseline: full support of room version 9.

- Rooms of version 9, as they come from older Synapse installations, work fully after
  migration: messages, state changes, membership (invite, join, leave, kick, ban, unban),
  redactions and room upgrade. Federation works too: `make_join` and `send_join` with `ver=9`,
  and `/send` into such rooms. Before, syngo treated rooms below v10 as v10, and imported v9
  rooms with string power levels could not be read at all. Version 9 can also be created
  (`room_version` in `createRoom`, upgrade target), matching `/capabilities`.
- Room v9 auth rules follow Synapse (`enforce_int_power_levels` and
  `knock_restricted_join_rule` only from v10):
  - power levels in events from federation and imported history may be strings with an
    integer (`"50"`), parsed like Python's `int()` in Synapse;
  - `knock_restricted` is not a join rule in v9, so joining needs an invite and knocking is
    not allowed;
  - in v10 and later rooms, the named levels must be JSON integers. `true` and `null` are now
    rejected too, as in Synapse.
- Power levels sent by local clients must be integers in any room version, as Synapse's
  event validator requires. This covers `power_levels` state and
  `power_level_content_override` in `createRoom`; other values get `400 M_BAD_JSON`.
- A single power level parser is shared by auth rules, state resolution, push rules,
  redactions and room upgrade. Before, there were four slightly different ones.
- `tools/synapse-export/fixture/gen.sh` has `SCENARIO=v9`: a v9 room from a live Synapse
  1.165 for `TestImportSynapseRoomV9`.
- Rooms of versions 1 to 8 are still imported as history only. Upgrade them in Synapse before
  the migration (see the runbook).

## v1.165.7 - 2026-12-04

Patch release on the Synapse 1.165 baseline: fixes the state group migration of v1.165.6.

- `syngo-import` failed on every dump from a real Synapse (and on `syngo-export` dumps) with
  "дамп неполный: в манифесте N групп состояния, в дампе 0". It skipped `kind=state_group`
  lines as unknown, so the manifest did not match. It now passes them to the event import.
- Events lost their state group link when the last partial batch of groups had not been
  written yet when the `kind=state` lines started. This affected `syngo-import-events` and
  `syngo-import`, and hit the newest events of the dump. Groups are now always written before
  the events that refer to them. `syngo-verify-migration` reported this as a mismatch of
  event links.
- The migration fixtures (`synapse-1.165-users.sql`, `synapse-1.165-v12.sql`) are regenerated
  from Synapse 1.165 with the state group tables. The `syngo-import` tests now cover state
  groups on real Synapse data, including the full verification.

If you migrated with v1.165.6, `syngo-import` stopped with an error and imported nothing. A
database imported with `syngo-import-events` v1.165.6 may lack links for the newest events.
`syngo-verify-migration` shows this as `state groups ... event links` mismatch. Re-run the
migration on a fresh database with v1.165.7.

## v1.165.6 - 2026-12-02

Patch release on the Synapse 1.165 baseline: migration of Synapse state groups.

- `syngo-synapse-export` exports Synapse's state groups (`state_groups`, `state_group_edges`,
  `state_groups_state`) as `kind=state_group` lines before the events, and the state group
  of each event (`event_to_state_groups`). Large groups are split across lines.
  `syngo-import-events` and `syngo-import` import them with the same ids and link events to
  them. The room state at a position in imported history (start of a `/sync` window,
  leaving a room) is now exact, instead of the per-key heuristic of v1.165.5.
- A group whose base was not exported would be incomplete. It is dropped together with its
  descendants and event links. The import report shows it as `state groups ... broken`, and
  `syngo-verify-migration` reports a state group mismatch.
- `syngo-verify-migration` compares the number of state groups and of event links.
- `syngo-export` exports syngo's state groups the same way, so a syngo-to-syngo move keeps
  them too.
- Dumps without state groups (older exports) import as before.

## v1.165.5 - 2026-12-02

Patch release on the Synapse 1.165 baseline: room state at a stream position.

- Room state at a stream position is now the state after the last timeline event at or
  before that position, read from its state group, as in Synapse. This covers the state at
  the start of a truncated `/sync` timeline and the state of a room the user left, in both
  `/sync` and sliding sync. Before, the state was the latest state event per key by stream
  order, which ignored state resolution. After a join over federation, an older version
  of a key from the auth chain, stored after the current state, could win: earlier power
  levels or memberships.
- History without state groups (imported from Synapse, or written before migration 0044)
  still picks the latest event per key, but by depth first and then stream order. An
  auth-chain outlier with a late stream position no longer overrides newer state.

## v1.165.4 - 2026-12-02

Patch release on the Synapse 1.165 baseline: migration of rooms created on other servers.

- With `-server-name`, `syngo-import` dropped rooms created on other servers together with
  their events, and local users lost every federated room after the migration. All rooms
  are now imported. So are all memberships, including remote members (syngo uses them for
  device lists, so E2EE with remote users keeps working), and the server's own aliases,
  including aliases that point to rooms of other servers. Users, media and user data are
  still filtered to the local server.
- Outlier events (state and auth chain received on a federated join) are imported into
  `events` with `outlier` set instead of `excluded_events`. They stay out of the timeline
  but are part of the room state. Before, `room_state` lost `m.room.create`,
  `m.room.power_levels` and members of rooms joined over federation.
- `export.sql` exports the membership sender (who invited or kicked).
- `syngo-verify-migration` classifies outliers stored in `events`, and counts redactions only
  between timeline events, as on the Synapse side.
- `syngo-export` marks all outliers, now that the import keeps them in `events`.

## v1.165.3 - 2026-12-02

Patch release on the Synapse 1.165 baseline: fixes from a review of `/sync`, sliding sync,
state resolution, the federation queue and the migration tools.

- `/sync` and sliding sync: changing a display name or avatar no longer makes every joined
  room look newly joined (a full timeline reload in Element, `initial` rooms in Element X).
  The join position is now kept on join→join, which also fixes push notification
  candidates and device-list changes after a profile change.
- To-device messages are deleted only after the client confirms them with the token of
  its next request, as in Synapse. Before, a response lost by a proxy or mobile network
  lost the `m.room_key` it carried. Two concurrent `/sync` requests of one device no longer
  receive the same to-device batch.
- The `/sync` timeline window is bounded in SQL by the response position. Events written
  while a response was built no longer push older events out of the window with
  `limited` left `false`.
- A database error while reading the sync position now returns a 500. Before, it issued a
  `next_batch` at position 0, and the next `/sync` started over.
- Long-poll `/sync` and sliding sync subscribe for wake-ups before the last position check.
  An event written in between no longer waits for the whole timeout.
- Room state at a stream position excludes rejected and soft-failed federation events. When
  state resolution removes a member key, the user's membership is removed too. Events of a
  federation batch are applied parents first, instead of by their claimed depth.
- Federation queue: a new event wakes the sender right after its transaction commits
  (PostgreSQL `LISTEN/NOTIFY`). Before, every outgoing event waited for a 5-second poll.
  Error text stored for a failed delivery is valid UTF-8 without NUL bytes, so a failing
  destination now reaches dead-letter instead of being retried forever.
- Migration tools:
  - `syngo-export` marks rejected and soft-failed events, and auth-chain outliers outside
    the current state, so a re-import keeps them out of the timeline.
  - `syngo-import` keeps who sent a membership event (kicks, inviters).
  - With `-server-name`, `syngo-import` keeps local users' data that mentions rooms or senders
    of other servers, such as key backups of federated rooms and invites from remote users.
  - `syngo-import` refuses media without `-server-name` instead of writing `mxc:///` URIs.
  - The per-type counts in the import report no longer go negative.

## v1.165.2 - 2026-12-01

Patch release on the Synapse 1.165 baseline: federation fix for membership events.

- Synapse rejected the membership changes syngo sent: a user leaving a room, bans, kicks,
  unbans and joins of a user who already had a membership, such as accepting an invite. Their
  `auth_events` listed `m.room.join_rules` for every membership and the sender's own
  membership twice (spec rules 2.a and 2.b). Users who left stayed joined on Synapse
  servers, and bans did not apply there. syngo now selects `auth_events` with the spec
  algorithm.
- Incoming events whose `auth_events` hold entries outside that algorithm are rejected, as
  Synapse does. Events from syngo v1.165.1 and earlier with this defect are now rejected by
  syngo too.
- Interop stand: a new scenario checks membership changes sent by syngo while Synapse stays
  in the room. State comparison retries until the states converge, instead of fixed sleeps.
  It fails when Synapse is expected in the room but has no state, so a failed rejoin no
  longer passes the following checks unnoticed. Each step of a scenario now counts, not
  only the last one. Rejoin passes `server_name`. The stand also starts on a fresh machine:
  the network has its subnet from the start, and key generation in a container has write
  access.

## v1.165.1 - 2026-12-01

Patch release on the Synapse 1.165 baseline.

- Event auth rules now match the spec and Synapse. A power_levels event can no longer change
  or remove values above the sender's level. Ban, kick and unban require the sender to be
  joined, and unban also needs the kick level. A user can leave only from invite, join or
  knock, and can knock only for themselves. A `state_key` starting with `@` can only be set
  by that user. Redactions need only the send level. The creator can join without an invite
  only as the first event after `m.room.create`. A re-invite requires the invite level.
  `auth_events` with duplicate `(type, state_key)` pairs are rejected.
- Local joins to restricted rooms check the allow list. The server picks
  `join_authorised_via_users_server` itself and ignores the value sent by the client.
- Admin login issues the token only to the account whose password was checked. Password login
  keeps the localpart's case, so the exact match wins when users differ only in case.
- An admin password reset also deletes the user's pushers. Refreshing a token no longer
  clears the device display name. The minimum password length at registration is counted
  in characters.
- User directory search treats `%` and `_` literally and reports `limited` correctly.
  `/leave` can rescind a knock.

## v1.165.0 - 2026-11-23

First versioned release. Compatible with Synapse 1.165.

- Licensed under `AGPL-3.0-or-later`; Synapse copyright and derivation notices are preserved
  in `NOTICE` and the ported state resolution files.
- Added the public `/_syngo/v1/source` license/source offer; the federation version endpoint
  reports the same fields. Container images include `LICENSE` and `NOTICE` in `/licenses`.

- Client-Server API v1.1-v1.11 for Element Web/Desktop and other clients: registration and
  login (password, UIA, refresh tokens, OIDC/SSO, LDAP), rooms and state, redactions,
  receipts, typing, account data, push rules and pushers, search, media, E2EE transport
  (keys, cross-signing, key backup, to-device).
- `/sync` with long-poll and simplified sliding sync (MSC4186) for Element X.
- Federation: server keys and request signing, server discovery, send/state/backfill/
  missing events, remote invite/join/leave, auth rules and state resolution v2/v2.1
  (room versions 10, 11, 12), EDUs, remote E2EE and media, persistent outbound queue.
- Migration from Synapse 1.165: users, devices, E2EE keys, account data, push rules,
  receipts, rooms and events, media; clients keep working with their old Synapse tokens
  (sync and pagination tokens are accepted after the switch).
- Load-tested against Synapse 1.165 on the same hardware (`docs/load-report-2026-11-22.md`).
- Changed the project license from MPL-2.0 to `AGPL-3.0-or-later`.
- Added Synapse copyright and derivation notices for the ported state resolution code and tests.
- Added the public `/_syngo/v1/source` license/source offer; the federation version endpoint
  reports the same fields. Container images include `LICENSE` and `NOTICE` in `/licenses`.
