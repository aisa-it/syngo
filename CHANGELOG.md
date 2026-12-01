# Changelog

Versions follow `v1.<Synapse minor>.<syngo patch>`: the minor number is the Synapse release
that syngo is verified against (database migration with `syngo-export`/`syngo-import`,
federation interop, Client-Server API behaviour). Patch releases are syngo releases on the
same Synapse baseline. See "Versions and compatibility" in the README.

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
