-- Фикстура (v12): таблицы живого Synapse v1.165.0.
-- Сгенерирована tools/synapse-export/fixture/gen.sh, руками не править.
CREATE SCHEMA IF NOT EXISTS synapse;
--
-- PostgreSQL database dump
--


-- Dumped from database version 16.16
-- Dumped by pg_dump version 16.16

SET statement_timeout = 0;
SET lock_timeout = 0;
SET idle_in_transaction_session_timeout = 0;
SET client_encoding = 'UTF8';
SET standard_conforming_strings = on;
SET check_function_bodies = false;
SET xmloption = content;
SET client_min_messages = warning;
SET row_security = off;

SET default_tablespace = '';

SET default_table_access_method = heap;

--
-- Name: access_tokens; Type: TABLE; Schema: synapse; Owner: -
--

CREATE TABLE synapse.access_tokens (
    id bigint NOT NULL,
    user_id text NOT NULL,
    device_id text,
    token text NOT NULL,
    valid_until_ms bigint,
    puppets_user_id text,
    last_validated bigint,
    refresh_token_id bigint,
    used boolean
);


--
-- Name: account_data; Type: TABLE; Schema: synapse; Owner: -
--

CREATE TABLE synapse.account_data (
    user_id text NOT NULL,
    account_data_type text NOT NULL,
    stream_id bigint NOT NULL,
    content text NOT NULL,
    instance_name text
);


--
-- Name: current_state_events; Type: TABLE; Schema: synapse; Owner: -
--

CREATE TABLE synapse.current_state_events (
    event_id text NOT NULL,
    room_id text NOT NULL,
    type text NOT NULL,
    state_key text NOT NULL,
    membership text,
    event_stream_ordering bigint
);


--
-- Name: device_inbox; Type: TABLE; Schema: synapse; Owner: -
--

CREATE TABLE synapse.device_inbox (
    user_id text NOT NULL,
    device_id text NOT NULL,
    stream_id bigint NOT NULL,
    message_json text NOT NULL,
    instance_name text
);


--
-- Name: devices; Type: TABLE; Schema: synapse; Owner: -
--

CREATE TABLE synapse.devices (
    user_id text NOT NULL,
    device_id text NOT NULL,
    display_name text,
    last_seen bigint,
    ip text,
    user_agent text,
    hidden boolean DEFAULT false
);


--
-- Name: e2e_cross_signing_keys; Type: TABLE; Schema: synapse; Owner: -
--

CREATE TABLE synapse.e2e_cross_signing_keys (
    user_id text NOT NULL,
    keytype text NOT NULL,
    keydata text NOT NULL,
    stream_id bigint NOT NULL,
    updatable_without_uia_before_ms bigint,
    instance_name text
);


--
-- Name: e2e_cross_signing_signatures; Type: TABLE; Schema: synapse; Owner: -
--

CREATE TABLE synapse.e2e_cross_signing_signatures (
    user_id text NOT NULL,
    key_id text NOT NULL,
    target_user_id text NOT NULL,
    target_device_id text NOT NULL,
    signature text NOT NULL
);


--
-- Name: e2e_device_keys_json; Type: TABLE; Schema: synapse; Owner: -
--

CREATE TABLE synapse.e2e_device_keys_json (
    user_id text NOT NULL,
    device_id text NOT NULL,
    ts_added_ms bigint NOT NULL,
    key_json text NOT NULL
);


--
-- Name: e2e_fallback_keys_json; Type: TABLE; Schema: synapse; Owner: -
--

CREATE TABLE synapse.e2e_fallback_keys_json (
    user_id text NOT NULL,
    device_id text NOT NULL,
    algorithm text NOT NULL,
    key_id text NOT NULL,
    key_json text NOT NULL,
    used boolean DEFAULT false NOT NULL
);


--
-- Name: e2e_one_time_keys_json; Type: TABLE; Schema: synapse; Owner: -
--

CREATE TABLE synapse.e2e_one_time_keys_json (
    user_id text NOT NULL,
    device_id text NOT NULL,
    algorithm text NOT NULL,
    key_id text NOT NULL,
    ts_added_ms bigint NOT NULL,
    key_json text NOT NULL
);


--
-- Name: e2e_room_keys; Type: TABLE; Schema: synapse; Owner: -
--

CREATE TABLE synapse.e2e_room_keys (
    user_id text NOT NULL,
    room_id text NOT NULL,
    session_id text NOT NULL,
    version bigint NOT NULL,
    first_message_index integer,
    forwarded_count integer,
    is_verified boolean,
    session_data text NOT NULL
);


--
-- Name: e2e_room_keys_versions; Type: TABLE; Schema: synapse; Owner: -
--

CREATE TABLE synapse.e2e_room_keys_versions (
    user_id text NOT NULL,
    version bigint NOT NULL,
    algorithm text NOT NULL,
    auth_data text NOT NULL,
    deleted smallint DEFAULT 0 NOT NULL,
    etag bigint
);


--
-- Name: event_json; Type: TABLE; Schema: synapse; Owner: -
--

CREATE TABLE synapse.event_json (
    event_id text NOT NULL,
    room_id text NOT NULL,
    internal_metadata text NOT NULL,
    json text NOT NULL,
    format_version integer
);


--
-- Name: event_to_state_groups; Type: TABLE; Schema: synapse; Owner: -
--

CREATE TABLE synapse.event_to_state_groups (
    event_id text NOT NULL,
    state_group bigint NOT NULL
);


--
-- Name: events; Type: TABLE; Schema: synapse; Owner: -
--

CREATE TABLE synapse.events (
    topological_ordering bigint NOT NULL,
    event_id text NOT NULL,
    type text NOT NULL,
    room_id text NOT NULL,
    content text,
    unrecognized_keys text,
    processed boolean NOT NULL,
    outlier boolean NOT NULL,
    depth bigint DEFAULT 0 NOT NULL,
    origin_server_ts bigint,
    received_ts bigint,
    sender text,
    contains_url boolean,
    instance_name text,
    stream_ordering bigint,
    state_key text,
    rejection_reason text
);


--
-- Name: local_media_repository; Type: TABLE; Schema: synapse; Owner: -
--

CREATE TABLE synapse.local_media_repository (
    media_id text,
    media_type text,
    media_length integer,
    created_ts bigint,
    upload_name text,
    user_id text,
    quarantined_by text,
    url_cache text,
    last_access_ts bigint,
    safe_from_quarantine boolean DEFAULT false NOT NULL,
    authenticated boolean DEFAULT false NOT NULL,
    sha256 text
);


--
-- Name: profiles; Type: TABLE; Schema: synapse; Owner: -
--

CREATE TABLE synapse.profiles (
    user_id text NOT NULL,
    displayname text,
    avatar_url text,
    full_user_id text,
    fields jsonb
);


--
-- Name: push_rules; Type: TABLE; Schema: synapse; Owner: -
--

CREATE TABLE synapse.push_rules (
    id bigint NOT NULL,
    user_name text NOT NULL,
    rule_id text NOT NULL,
    priority_class smallint NOT NULL,
    priority integer DEFAULT 0 NOT NULL,
    conditions text NOT NULL,
    actions text NOT NULL
);


--
-- Name: push_rules_enable; Type: TABLE; Schema: synapse; Owner: -
--

CREATE TABLE synapse.push_rules_enable (
    id bigint NOT NULL,
    user_name text NOT NULL,
    rule_id text NOT NULL,
    enabled smallint
);


--
-- Name: pushers; Type: TABLE; Schema: synapse; Owner: -
--

CREATE TABLE synapse.pushers (
    id bigint NOT NULL,
    user_name text NOT NULL,
    access_token bigint,
    profile_tag text NOT NULL,
    kind text NOT NULL,
    app_id text NOT NULL,
    app_display_name text NOT NULL,
    device_display_name text NOT NULL,
    pushkey text NOT NULL,
    ts bigint NOT NULL,
    lang text,
    data text,
    last_stream_ordering bigint,
    last_success bigint,
    failing_since bigint,
    enabled boolean,
    device_id text,
    instance_name text
);


--
-- Name: receipts_linearized; Type: TABLE; Schema: synapse; Owner: -
--

CREATE TABLE synapse.receipts_linearized (
    stream_id bigint NOT NULL,
    room_id text NOT NULL,
    receipt_type text NOT NULL,
    user_id text NOT NULL,
    event_id text NOT NULL,
    data text NOT NULL,
    instance_name text,
    event_stream_ordering bigint,
    thread_id text
);


--
-- Name: redactions; Type: TABLE; Schema: synapse; Owner: -
--

CREATE TABLE synapse.redactions (
    event_id text NOT NULL,
    redacts text NOT NULL,
    have_censored boolean DEFAULT false NOT NULL,
    received_ts bigint,
    recheck boolean DEFAULT true NOT NULL
);


--
-- Name: refresh_tokens; Type: TABLE; Schema: synapse; Owner: -
--

CREATE TABLE synapse.refresh_tokens (
    id bigint NOT NULL,
    user_id text NOT NULL,
    device_id text NOT NULL,
    token text NOT NULL,
    next_token_id bigint,
    expiry_ts bigint,
    ultimate_session_expiry_ts bigint
);


--
-- Name: rejections; Type: TABLE; Schema: synapse; Owner: -
--

CREATE TABLE synapse.rejections (
    event_id text NOT NULL,
    reason text NOT NULL,
    last_check text NOT NULL
);


--
-- Name: room_account_data; Type: TABLE; Schema: synapse; Owner: -
--

CREATE TABLE synapse.room_account_data (
    user_id text NOT NULL,
    room_id text NOT NULL,
    account_data_type text NOT NULL,
    stream_id bigint NOT NULL,
    content text NOT NULL,
    instance_name text
);


--
-- Name: room_aliases; Type: TABLE; Schema: synapse; Owner: -
--

CREATE TABLE synapse.room_aliases (
    room_alias text NOT NULL,
    room_id text NOT NULL,
    creator text
);


--
-- Name: room_memberships; Type: TABLE; Schema: synapse; Owner: -
--

CREATE TABLE synapse.room_memberships (
    event_id text NOT NULL,
    user_id text NOT NULL,
    sender text NOT NULL,
    room_id text NOT NULL,
    membership text NOT NULL,
    forgotten integer DEFAULT 0,
    display_name text,
    avatar_url text,
    event_stream_ordering bigint,
    participant boolean DEFAULT false
);


--
-- Name: room_tags; Type: TABLE; Schema: synapse; Owner: -
--

CREATE TABLE synapse.room_tags (
    user_id text NOT NULL,
    room_id text NOT NULL,
    tag text NOT NULL,
    content text NOT NULL
);


--
-- Name: rooms; Type: TABLE; Schema: synapse; Owner: -
--

CREATE TABLE synapse.rooms (
    room_id text NOT NULL,
    is_public boolean,
    creator text,
    room_version text,
    has_auth_chain_index boolean
);


--
-- Name: state_group_edges; Type: TABLE; Schema: synapse; Owner: -
--

CREATE TABLE synapse.state_group_edges (
    state_group bigint NOT NULL,
    prev_state_group bigint NOT NULL
);


--
-- Name: state_groups; Type: TABLE; Schema: synapse; Owner: -
--

CREATE TABLE synapse.state_groups (
    id bigint NOT NULL,
    room_id text NOT NULL,
    event_id text NOT NULL
);


--
-- Name: state_groups_state; Type: TABLE; Schema: synapse; Owner: -
--

CREATE TABLE synapse.state_groups_state (
    state_group bigint NOT NULL,
    room_id text NOT NULL,
    type text NOT NULL,
    state_key text NOT NULL,
    event_id text NOT NULL
);
ALTER TABLE ONLY synapse.state_groups_state ALTER COLUMN state_group SET (n_distinct=-0.02);


--
-- Name: user_filters; Type: TABLE; Schema: synapse; Owner: -
--

CREATE TABLE synapse.user_filters (
    user_id text NOT NULL,
    filter_id bigint NOT NULL,
    filter_json bytea NOT NULL,
    full_user_id text
);


--
-- Name: users; Type: TABLE; Schema: synapse; Owner: -
--

CREATE TABLE synapse.users (
    name text,
    password_hash text,
    creation_ts bigint,
    admin smallint DEFAULT 0 NOT NULL,
    upgrade_ts bigint,
    is_guest smallint DEFAULT 0 NOT NULL,
    appservice_id text,
    consent_version text,
    consent_server_notice_sent text,
    user_type text,
    deactivated smallint DEFAULT 0 NOT NULL,
    shadow_banned boolean,
    consent_ts bigint,
    approved boolean,
    locked boolean DEFAULT false NOT NULL,
    suspended boolean DEFAULT false NOT NULL
);


--
-- Data for Name: access_tokens; Type: TABLE DATA; Schema: synapse; Owner: -
--

COPY synapse.access_tokens (id, user_id, device_id, token, valid_until_ms, puppets_user_id, last_validated, refresh_token_id, used) FROM stdin;
2	@alice:fixture.local	AYJHOWMYLY	syt_YWxpY2U_bQRXtZclFaqswVrtzAHX_2UUu03	\N	\N	1796402979122	\N	f
3	@bob:fixture.local	DRXSVMFRSJ	syt_Ym9i_abCkBIpOBsibjjMfcKLs_1BkUT1	\N	\N	1796402979754	\N	f
4	@carol:fixture.local	BFLOYKTYTN	syt_Y2Fyb2w_RHDalJXhHBvaSUQDJMcA_1e4ouL	\N	\N	1796402980423	\N	f
5	@dave:fixture.local	YKXHDLZKPT	syt_ZGF2ZQ_FJJJXbZLoTztJmYSGINC_49r5ZC	\N	\N	1796402981048	\N	f
9	@dave:fixture.local	DAVEDEV	syt_ZGF2ZQ_LbBMVTFHbwhJHyfylpdR_1gVCj1	\N	\N	1796402983613	\N	f
6	@alice:fixture.local	ALICEDEV	syt_YWxpY2U_eWODaONcrIzSYJntkPok_4B0DGt	\N	\N	1796402981737	\N	t
7	@bob:fixture.local	BOBDEV	syt_Ym9i_chpbyVgdjOTqPOeblGpM_2z7H1w	\N	\N	1796402982320	\N	t
8	@carol:fixture.local	CAROLDEV	syt_Y2Fyb2w_pancibfNTWWdVKrYrowL_2wKGyX	\N	\N	1796402983001	\N	t
\.


--
-- Data for Name: account_data; Type: TABLE DATA; Schema: synapse; Owner: -
--

COPY synapse.account_data (user_id, account_data_type, stream_id, content, instance_name) FROM stdin;
\.


--
-- Data for Name: current_state_events; Type: TABLE DATA; Schema: synapse; Owner: -
--

COPY synapse.current_state_events (event_id, room_id, type, state_key, membership, event_stream_ordering) FROM stdin;
$S3VxTe1IznAHkv6XCRqcgliUdgm3Il76ZMqqi2EyRlU	!S3VxTe1IznAHkv6XCRqcgliUdgm3Il76ZMqqi2EyRlU	m.room.create		\N	2
$uAW9ezgSjVjt8ATYnx9DgJKJhBN-kk8OwRzFzsrec5s	!S3VxTe1IznAHkv6XCRqcgliUdgm3Il76ZMqqi2EyRlU	m.room.member	@alice:fixture.local	join	3
$eM1qCxQ1QNpw0V2CjkahPieJKRQpUnXPAFoRURO5QpE	!S3VxTe1IznAHkv6XCRqcgliUdgm3Il76ZMqqi2EyRlU	m.room.guest_access		\N	7
$zj2MJpUOKe91OHgoVHI0iTt3XFX5J-YN5OAhDtg8gH0	!S3VxTe1IznAHkv6XCRqcgliUdgm3Il76ZMqqi2EyRlU	m.room.history_visibility		\N	6
$vUKDv0j4DyohNAd-iUHps7JuUVV9L-CuEELy1jpcXSI	!S3VxTe1IznAHkv6XCRqcgliUdgm3Il76ZMqqi2EyRlU	m.room.join_rules		\N	5
$7G9krOpnwJ2uzMlxnOcu9sofcxYGnojbUz-4G4j88bc	!S3VxTe1IznAHkv6XCRqcgliUdgm3Il76ZMqqi2EyRlU	m.room.name		\N	8
$zApj_kxSbmqUL36BpZY4qS6WVr8VdgpZQn5VTvmcVZo	!S3VxTe1IznAHkv6XCRqcgliUdgm3Il76ZMqqi2EyRlU	m.room.member	@bob:fixture.local	join	12
$AtZrR-I-21hXEhU9cBR2YThXYI-MQT6EEwRvgz8hx1Q	!S3VxTe1IznAHkv6XCRqcgliUdgm3Il76ZMqqi2EyRlU	m.room.member	@carol:fixture.local	join	13
$xyw4cXb37b5tBpikFa7jVHlc03twz9cfnxkdrx8eoJI	!S3VxTe1IznAHkv6XCRqcgliUdgm3Il76ZMqqi2EyRlU	m.room.power_levels		\N	16
$TFuoe7pSUuj0IksrZ2OoUagOj89vGR5s-FnKk-sMyrw	!S3VxTe1IznAHkv6XCRqcgliUdgm3Il76ZMqqi2EyRlU	m.room.topic		\N	17
$23k_uNNlE6qgiwKigBJ934pamlJEZDWfc0dBANm8Z_o	!S3VxTe1IznAHkv6XCRqcgliUdgm3Il76ZMqqi2EyRlU	m.room.member	@dave:fixture.local	invite	21
$E0b47xfTYqzMVO-09hXQbzjnP4Dz3MN6Do0mJ5IsEdg	!oCjqEhptFJrXucktAZ:fixture.local	m.room.create		\N	22
$pYOkbJuF66fFED18tOS9S3XEzjsAjoKPZxZkYfnlP8M	!oCjqEhptFJrXucktAZ:fixture.local	m.room.member	@alice:fixture.local	join	23
$mJDq6hzhdBkQre25kJgHNh8iUpDK4JuQNizrP20r2wI	!oCjqEhptFJrXucktAZ:fixture.local	m.room.guest_access		\N	27
$BMZKBFtuRpqtsbCNg8Cc_GO2z78g1kBfUl7OjGU8xUc	!oCjqEhptFJrXucktAZ:fixture.local	m.room.history_visibility		\N	26
$nIcsJ6Zk4QXFFIBKNU3ekkDaViKHl3Dl4HT_RjAyuHQ	!oCjqEhptFJrXucktAZ:fixture.local	m.room.join_rules		\N	25
$AxxkSTBW7pO2qTUiE-DZgPn2kQktC94Hr08VorFW_H4	!oCjqEhptFJrXucktAZ:fixture.local	m.room.name		\N	28
$wJB6bNtjYiehc-GoLEZpCSInOeZ-ZyCdPwnUNLPtq-w	!oCjqEhptFJrXucktAZ:fixture.local	m.room.member	@bob:fixture.local	join	30
$ld68qtMY3chkfFBqpZb8uXHQsrc-fY_wWWUXE-ceRZw	!ld68qtMY3chkfFBqpZb8uXHQsrc-fY_wWWUXE-ceRZw	m.room.create		\N	32
$OJhS9dyNxE-BKwmLiVJMNAom3gMBmcWIMl_XudGz8ss	!ld68qtMY3chkfFBqpZb8uXHQsrc-fY_wWWUXE-ceRZw	m.room.member	@alice:fixture.local	join	33
$zXzQ0NWCM925-Q2Db44QDKPnu9MB5_d41Kt80BvX5lE	!ld68qtMY3chkfFBqpZb8uXHQsrc-fY_wWWUXE-ceRZw	m.room.guest_access		\N	35
$hWCh5uxEgcPux0A_o7jrrCqnRIFougJV7PLL9_QFrBw	!ld68qtMY3chkfFBqpZb8uXHQsrc-fY_wWWUXE-ceRZw	m.room.history_visibility		\N	36
$NMelxC3T_Bzp9XDk6Q3aK0y0y6io6Ircitu21IX5khU	!ld68qtMY3chkfFBqpZb8uXHQsrc-fY_wWWUXE-ceRZw	m.room.join_rules		\N	37
$eodcHHrqy-6db0o4h_jeEbSaozOfV9xLJtIkj0hViHs	!ld68qtMY3chkfFBqpZb8uXHQsrc-fY_wWWUXE-ceRZw	m.room.name		\N	38
$9ptxwmcj-AOTMvoZtD1QlXOghjazKcX4ZlYtqPQpXxw	!ld68qtMY3chkfFBqpZb8uXHQsrc-fY_wWWUXE-ceRZw	m.room.power_levels		\N	34
$KO4cqqTAA98EuKk8ubAHlcOKGrM0hg27oRKRGZbxS_w	!oCjqEhptFJrXucktAZ:fixture.local	m.room.tombstone		\N	39
$d72H9G2m7DXJMz2jAcOUG1Pdcw5qG45b3o5EY4WKdXY	!oCjqEhptFJrXucktAZ:fixture.local	m.room.power_levels		\N	40
$DOHxp3B-7hWqsHXVqsbXUUpbSzulJpVHJRvUFO8BTAE	!ld68qtMY3chkfFBqpZb8uXHQsrc-fY_wWWUXE-ceRZw	m.room.member	@bob:fixture.local	join	42
\.


--
-- Data for Name: device_inbox; Type: TABLE DATA; Schema: synapse; Owner: -
--

COPY synapse.device_inbox (user_id, device_id, stream_id, message_json, instance_name) FROM stdin;
\.


--
-- Data for Name: devices; Type: TABLE DATA; Schema: synapse; Owner: -
--

COPY synapse.devices (user_id, device_id, display_name, last_seen, ip, user_agent, hidden) FROM stdin;
@alice:fixture.local	AYJHOWMYLY	\N	\N	\N	\N	f
@bob:fixture.local	DRXSVMFRSJ	\N	\N	\N	\N	f
@carol:fixture.local	BFLOYKTYTN	\N	\N	\N	\N	f
@dave:fixture.local	YKXHDLZKPT	\N	\N	\N	\N	f
@dave:fixture.local	DAVEDEV	Dave desktop	\N	\N	\N	f
@alice:fixture.local	ALICEDEV	Alice desktop	1796402983627	127.0.0.1	Python-urllib/3.13	f
@bob:fixture.local	BOBDEV	Bob desktop	1796402984097	127.0.0.1	Python-urllib/3.13	f
@carol:fixture.local	CAROLDEV	Carol desktop	1796402984173	127.0.0.1	Python-urllib/3.13	f
\.


--
-- Data for Name: e2e_cross_signing_keys; Type: TABLE DATA; Schema: synapse; Owner: -
--

COPY synapse.e2e_cross_signing_keys (user_id, keytype, keydata, stream_id, updatable_without_uia_before_ms, instance_name) FROM stdin;
\.


--
-- Data for Name: e2e_cross_signing_signatures; Type: TABLE DATA; Schema: synapse; Owner: -
--

COPY synapse.e2e_cross_signing_signatures (user_id, key_id, target_user_id, target_device_id, signature) FROM stdin;
\.


--
-- Data for Name: e2e_device_keys_json; Type: TABLE DATA; Schema: synapse; Owner: -
--

COPY synapse.e2e_device_keys_json (user_id, device_id, ts_added_ms, key_json) FROM stdin;
\.


--
-- Data for Name: e2e_fallback_keys_json; Type: TABLE DATA; Schema: synapse; Owner: -
--

COPY synapse.e2e_fallback_keys_json (user_id, device_id, algorithm, key_id, key_json, used) FROM stdin;
\.


--
-- Data for Name: e2e_one_time_keys_json; Type: TABLE DATA; Schema: synapse; Owner: -
--

COPY synapse.e2e_one_time_keys_json (user_id, device_id, algorithm, key_id, ts_added_ms, key_json) FROM stdin;
\.


--
-- Data for Name: e2e_room_keys; Type: TABLE DATA; Schema: synapse; Owner: -
--

COPY synapse.e2e_room_keys (user_id, room_id, session_id, version, first_message_index, forwarded_count, is_verified, session_data) FROM stdin;
\.


--
-- Data for Name: e2e_room_keys_versions; Type: TABLE DATA; Schema: synapse; Owner: -
--

COPY synapse.e2e_room_keys_versions (user_id, version, algorithm, auth_data, deleted, etag) FROM stdin;
\.


--
-- Data for Name: event_json; Type: TABLE DATA; Schema: synapse; Owner: -
--

COPY synapse.event_json (event_id, room_id, internal_metadata, json, format_version) FROM stdin;
$S3VxTe1IznAHkv6XCRqcgliUdgm3Il76ZMqqi2EyRlU	!S3VxTe1IznAHkv6XCRqcgliUdgm3Il76ZMqqi2EyRlU	{"device_id":"ALICEDEV"}	{"signatures":{"fixture.local":{"ed25519:a_tHGh":"2Ygo3sUEzR4dIw698j++JI7uFAC8P2FLZKiOhdeeoNJF1hj04UjMW4UkzA/7cKc2baFLR93CenpHnX26/CEmCA"}},"unsigned":{"age_ts":1796402983632},"auth_events":[],"prev_events":[],"content":{"additional_creators":["@bob:fixture.local"],"room_version":"12"},"depth":1,"hashes":{"sha256":"Lcq3QY5oqA1logEk81ElRGIEg6/FGdLfx33aj/ZJaZA"},"origin_server_ts":1796402983632,"sender":"@alice:fixture.local","state_key":"","type":"m.room.create"}	4
$uAW9ezgSjVjt8ATYnx9DgJKJhBN-kk8OwRzFzsrec5s	!S3VxTe1IznAHkv6XCRqcgliUdgm3Il76ZMqqi2EyRlU	{"device_id":"ALICEDEV"}	{"signatures":{"fixture.local":{"ed25519:a_tHGh":"Qb3pGIiDia8JOtbrAxqDfugFnrhQIrVEfwUBmpti+NuomymD98Mz+AVkP8nujR5bK8yLVlBWL1iHvzSEEGBUBQ"}},"unsigned":{"age_ts":1796402983740},"room_id":"!S3VxTe1IznAHkv6XCRqcgliUdgm3Il76ZMqqi2EyRlU","auth_events":[],"prev_events":["$S3VxTe1IznAHkv6XCRqcgliUdgm3Il76ZMqqi2EyRlU"],"content":{"displayname":"alice","membership":"join"},"depth":2,"hashes":{"sha256":"+fLHBpJFX8m2u1bN50tR02YOg3zsDMukGvoRrfuUYZc"},"origin_server_ts":1796402983740,"sender":"@alice:fixture.local","state_key":"@alice:fixture.local","type":"m.room.member"}	4
$ZXoJ8-NFqKEn8ixthU5H42sFTvixuCgVllOSnrXLAQM	!S3VxTe1IznAHkv6XCRqcgliUdgm3Il76ZMqqi2EyRlU	{"device_id":"ALICEDEV"}	{"signatures":{"fixture.local":{"ed25519:a_tHGh":"e4ge+xXpJl2m/F8cPMJTULhGkmhQ5AFrjSI+HUBSFdk751knFAlFcrLuiIAbXvaelu1dco//ffbJGT+BRctIBg"}},"unsigned":{"age_ts":1796402983817},"room_id":"!S3VxTe1IznAHkv6XCRqcgliUdgm3Il76ZMqqi2EyRlU","auth_events":["$uAW9ezgSjVjt8ATYnx9DgJKJhBN-kk8OwRzFzsrec5s"],"prev_events":["$uAW9ezgSjVjt8ATYnx9DgJKJhBN-kk8OwRzFzsrec5s"],"content":{"ban":50,"events":{"m.room.avatar":50,"m.room.canonical_alias":50,"m.room.encryption":100,"m.room.history_visibility":100,"m.room.name":50,"m.room.power_levels":100,"m.room.server_acl":100,"m.room.tombstone":150},"events_default":0,"historical":100,"invite":0,"kick":50,"redact":50,"state_default":50,"users":{},"users_default":0},"depth":3,"hashes":{"sha256":"UIeQE3nVfkQ/E6tiTV0RC5V1f0285SvhZO7z2YR8e0E"},"origin_server_ts":1796402983817,"sender":"@alice:fixture.local","state_key":"","type":"m.room.power_levels"}	4
$vUKDv0j4DyohNAd-iUHps7JuUVV9L-CuEELy1jpcXSI	!S3VxTe1IznAHkv6XCRqcgliUdgm3Il76ZMqqi2EyRlU	{"device_id":"ALICEDEV"}	{"signatures":{"fixture.local":{"ed25519:a_tHGh":"9pHeiDSARuOll/l9OfpFWIVPnz0xdPguNI2OoBIaMfWk7ERKdf5i/5Ha0SaucA5sCb/JnUv5hJmwoHa4LXS9Dg"}},"unsigned":{"age_ts":1796402983825},"room_id":"!S3VxTe1IznAHkv6XCRqcgliUdgm3Il76ZMqqi2EyRlU","auth_events":["$ZXoJ8-NFqKEn8ixthU5H42sFTvixuCgVllOSnrXLAQM","$uAW9ezgSjVjt8ATYnx9DgJKJhBN-kk8OwRzFzsrec5s"],"prev_events":["$ZXoJ8-NFqKEn8ixthU5H42sFTvixuCgVllOSnrXLAQM"],"content":{"join_rule":"invite"},"depth":4,"hashes":{"sha256":"HVjxeeigAJVwWRpDQSTnbNk1Ml14GV2HgT483jIR8Y4"},"origin_server_ts":1796402983825,"sender":"@alice:fixture.local","state_key":"","type":"m.room.join_rules"}	4
$zj2MJpUOKe91OHgoVHI0iTt3XFX5J-YN5OAhDtg8gH0	!S3VxTe1IznAHkv6XCRqcgliUdgm3Il76ZMqqi2EyRlU	{"device_id":"ALICEDEV"}	{"signatures":{"fixture.local":{"ed25519:a_tHGh":"rHOGcDbZBGmKbf1t5T5/gxfw6l5+OnfDelm/3HYuSqL7k2Ql5NPxnpN4eL01clSENbNfb2aMpuwvCXIIOwwXBg"}},"unsigned":{"age_ts":1796402983826},"room_id":"!S3VxTe1IznAHkv6XCRqcgliUdgm3Il76ZMqqi2EyRlU","auth_events":["$ZXoJ8-NFqKEn8ixthU5H42sFTvixuCgVllOSnrXLAQM","$uAW9ezgSjVjt8ATYnx9DgJKJhBN-kk8OwRzFzsrec5s"],"prev_events":["$vUKDv0j4DyohNAd-iUHps7JuUVV9L-CuEELy1jpcXSI"],"content":{"history_visibility":"shared"},"depth":5,"hashes":{"sha256":"m8k2rCAErtWRzgS6rUAOy6OUw8bQDC1sJCUjSWxgqvw"},"origin_server_ts":1796402983826,"sender":"@alice:fixture.local","state_key":"","type":"m.room.history_visibility"}	4
$eM1qCxQ1QNpw0V2CjkahPieJKRQpUnXPAFoRURO5QpE	!S3VxTe1IznAHkv6XCRqcgliUdgm3Il76ZMqqi2EyRlU	{"device_id":"ALICEDEV"}	{"signatures":{"fixture.local":{"ed25519:a_tHGh":"E8t+ixWZGTrcroaPqx9rWGlt+BpvR31MyVrKkaDHqmesmB7tnveKeEOeIpiw0Jy49HM4ezLFR25B+mkRxZIACA"}},"unsigned":{"age_ts":1796402983826},"room_id":"!S3VxTe1IznAHkv6XCRqcgliUdgm3Il76ZMqqi2EyRlU","auth_events":["$ZXoJ8-NFqKEn8ixthU5H42sFTvixuCgVllOSnrXLAQM","$uAW9ezgSjVjt8ATYnx9DgJKJhBN-kk8OwRzFzsrec5s"],"prev_events":["$zj2MJpUOKe91OHgoVHI0iTt3XFX5J-YN5OAhDtg8gH0"],"content":{"guest_access":"can_join"},"depth":6,"hashes":{"sha256":"ElpGQSksjWRi4Y/r0A5NOp9DKaXtsGVugHwDEW9NQA8"},"origin_server_ts":1796402983826,"sender":"@alice:fixture.local","state_key":"","type":"m.room.guest_access"}	4
$7G9krOpnwJ2uzMlxnOcu9sofcxYGnojbUz-4G4j88bc	!S3VxTe1IznAHkv6XCRqcgliUdgm3Il76ZMqqi2EyRlU	{"device_id":"ALICEDEV"}	{"signatures":{"fixture.local":{"ed25519:a_tHGh":"Wx7vqd+sO+HYPRLC5w+bHQhLZ4OlSEQZncR0fex3+QWVKsOUSpGFAvD4qDpYwit/l099GtLXU3pkZCK3wTPNBQ"}},"unsigned":{"age_ts":1796402983826},"room_id":"!S3VxTe1IznAHkv6XCRqcgliUdgm3Il76ZMqqi2EyRlU","auth_events":["$ZXoJ8-NFqKEn8ixthU5H42sFTvixuCgVllOSnrXLAQM","$uAW9ezgSjVjt8ATYnx9DgJKJhBN-kk8OwRzFzsrec5s"],"prev_events":["$eM1qCxQ1QNpw0V2CjkahPieJKRQpUnXPAFoRURO5QpE"],"content":{"name":"\\u041a\\u043e\\u043c\\u043d\\u0430\\u0442\\u0430 v12"},"depth":7,"hashes":{"sha256":"yS56UZbuoOT1I/Q4mMJ84wvhL+ydVlh+9iISWnbRUfc"},"origin_server_ts":1796402983826,"sender":"@alice:fixture.local","state_key":"","type":"m.room.name"}	4
$aoUdJT4hNe-cVVJqz7RvApYjNI3UQ9BM4mRWFkUd8Tc	!S3VxTe1IznAHkv6XCRqcgliUdgm3Il76ZMqqi2EyRlU	{"device_id":"ALICEDEV"}	{"signatures":{"fixture.local":{"ed25519:a_tHGh":"nR1Lhs22P3yyH/5hJe9inki0731LSSbp3XfslRtIikm1RZ8M42SIpfWJ0dDEVSYs7NvQk9vwgRemIhK5O2azDw"}},"unsigned":{"age_ts":1796402983827},"room_id":"!S3VxTe1IznAHkv6XCRqcgliUdgm3Il76ZMqqi2EyRlU","auth_events":["$ZXoJ8-NFqKEn8ixthU5H42sFTvixuCgVllOSnrXLAQM","$uAW9ezgSjVjt8ATYnx9DgJKJhBN-kk8OwRzFzsrec5s"],"prev_events":["$7G9krOpnwJ2uzMlxnOcu9sofcxYGnojbUz-4G4j88bc"],"content":{"m.topic":{"m.text":[{"body":"\\u0434\\u043e \\u043f\\u0435\\u0440\\u0435\\u0435\\u0437\\u0434\\u0430"}]},"topic":"\\u0434\\u043e \\u043f\\u0435\\u0440\\u0435\\u0435\\u0437\\u0434\\u0430"},"depth":8,"hashes":{"sha256":"27O7KRy7yZH4wvETL9VvzFbCc9XLLZLXo4q0xnPHo5M"},"origin_server_ts":1796402983827,"sender":"@alice:fixture.local","state_key":"","type":"m.room.topic"}	4
$N8wT1KNYflME7Ag4f_yHcApf8Q-7DlHGhx2eKwhHJGI	!S3VxTe1IznAHkv6XCRqcgliUdgm3Il76ZMqqi2EyRlU	{"device_id":"ALICEDEV"}	{"signatures":{"fixture.local":{"ed25519:a_tHGh":"7v+shnaMbCWoR4kIU2a0xt3ILWCZEvawXYRTPNMCb1ihlRnzp8jIxiM/CU14yRIz43589SJiYzMzMfLArsNzAA"}},"unsigned":{"age_ts":1796402983928,"invite_room_state":[{"content":{"additional_creators":["@bob:fixture.local"],"room_version":"12"},"sender":"@alice:fixture.local","state_key":"","type":"m.room.create"},{"content":{"join_rule":"invite"},"sender":"@alice:fixture.local","state_key":"","type":"m.room.join_rules"},{"content":{"name":"\\u041a\\u043e\\u043c\\u043d\\u0430\\u0442\\u0430 v12"},"sender":"@alice:fixture.local","state_key":"","type":"m.room.name"},{"content":{"m.topic":{"m.text":[{"body":"\\u0434\\u043e \\u043f\\u0435\\u0440\\u0435\\u0435\\u0437\\u0434\\u0430"}]},"topic":"\\u0434\\u043e \\u043f\\u0435\\u0440\\u0435\\u0435\\u0437\\u0434\\u0430"},"sender":"@alice:fixture.local","state_key":"","type":"m.room.topic"},{"content":{"displayname":"alice","membership":"join"},"sender":"@alice:fixture.local","state_key":"@alice:fixture.local","type":"m.room.member"}]},"room_id":"!S3VxTe1IznAHkv6XCRqcgliUdgm3Il76ZMqqi2EyRlU","auth_events":["$ZXoJ8-NFqKEn8ixthU5H42sFTvixuCgVllOSnrXLAQM","$vUKDv0j4DyohNAd-iUHps7JuUVV9L-CuEELy1jpcXSI","$uAW9ezgSjVjt8ATYnx9DgJKJhBN-kk8OwRzFzsrec5s"],"prev_events":["$aoUdJT4hNe-cVVJqz7RvApYjNI3UQ9BM4mRWFkUd8Tc"],"content":{"displayname":"bob","membership":"invite"},"depth":9,"hashes":{"sha256":"78uFAoBlkuuEr2Vy67EPpOCk+uP0Xqccmgp8Sdm2hY0"},"origin_server_ts":1796402983928,"sender":"@alice:fixture.local","state_key":"@bob:fixture.local","type":"m.room.member"}	4
$lK4yHU6CTwlFf76voKuAw6dCY8L4huSszr3R_pf5YRU	!S3VxTe1IznAHkv6XCRqcgliUdgm3Il76ZMqqi2EyRlU	{"device_id":"ALICEDEV"}	{"signatures":{"fixture.local":{"ed25519:a_tHGh":"yMEIdwwSAJGGu41n71OCf7U5aBkHZ3TuacJmIHqhixm2+EJwL5vavPh+aAVL7vTxMVa5JbSdA7ZXsysiTpuEBQ"}},"unsigned":{"age_ts":1796402984002,"invite_room_state":[{"content":{"displayname":"alice","membership":"join"},"sender":"@alice:fixture.local","state_key":"@alice:fixture.local","type":"m.room.member"},{"content":{"join_rule":"invite"},"sender":"@alice:fixture.local","state_key":"","type":"m.room.join_rules"},{"content":{"name":"\\u041a\\u043e\\u043c\\u043d\\u0430\\u0442\\u0430 v12"},"sender":"@alice:fixture.local","state_key":"","type":"m.room.name"},{"content":{"additional_creators":["@bob:fixture.local"],"room_version":"12"},"sender":"@alice:fixture.local","state_key":"","type":"m.room.create"},{"content":{"m.topic":{"m.text":[{"body":"\\u0434\\u043e \\u043f\\u0435\\u0440\\u0435\\u0435\\u0437\\u0434\\u0430"}]},"topic":"\\u0434\\u043e \\u043f\\u0435\\u0440\\u0435\\u0435\\u0437\\u0434\\u0430"},"sender":"@alice:fixture.local","state_key":"","type":"m.room.topic"}]},"room_id":"!S3VxTe1IznAHkv6XCRqcgliUdgm3Il76ZMqqi2EyRlU","auth_events":["$ZXoJ8-NFqKEn8ixthU5H42sFTvixuCgVllOSnrXLAQM","$vUKDv0j4DyohNAd-iUHps7JuUVV9L-CuEELy1jpcXSI","$uAW9ezgSjVjt8ATYnx9DgJKJhBN-kk8OwRzFzsrec5s"],"prev_events":["$N8wT1KNYflME7Ag4f_yHcApf8Q-7DlHGhx2eKwhHJGI"],"content":{"displayname":"carol","membership":"invite"},"depth":10,"hashes":{"sha256":"bibgn+opqOimG78eoeVeVkWM9ywUjCfN9gfz9jkMy/A"},"origin_server_ts":1796402984002,"sender":"@alice:fixture.local","state_key":"@carol:fixture.local","type":"m.room.member"}	4
$23k_uNNlE6qgiwKigBJ934pamlJEZDWfc0dBANm8Z_o	!S3VxTe1IznAHkv6XCRqcgliUdgm3Il76ZMqqi2EyRlU	{"device_id":"ALICEDEV"}	{"signatures":{"fixture.local":{"ed25519:a_tHGh":"OeJPdr4Vddd4x+fKtLnAGQPGPaTaCpQLXvxuzaMPk7YfvMx521KQQUalMZezH2aIrEPKasE1va4iw+5mjrr4CQ"}},"unsigned":{"age_ts":1796402984728,"invite_room_state":[{"content":{"additional_creators":["@bob:fixture.local"],"room_version":"12"},"sender":"@alice:fixture.local","state_key":"","type":"m.room.create"},{"content":{"join_rule":"invite"},"sender":"@alice:fixture.local","state_key":"","type":"m.room.join_rules"},{"content":{"name":"\\u041a\\u043e\\u043c\\u043d\\u0430\\u0442\\u0430 v12"},"sender":"@alice:fixture.local","state_key":"","type":"m.room.name"},{"content":{"topic":"\\u0442\\u0435\\u043c\\u0430 \\u043e\\u0442 carol"},"sender":"@carol:fixture.local","state_key":"","type":"m.room.topic"},{"content":{"displayname":"alice","membership":"join"},"sender":"@alice:fixture.local","state_key":"@alice:fixture.local","type":"m.room.member"}]},"room_id":"!S3VxTe1IznAHkv6XCRqcgliUdgm3Il76ZMqqi2EyRlU","auth_events":["$xyw4cXb37b5tBpikFa7jVHlc03twz9cfnxkdrx8eoJI","$vUKDv0j4DyohNAd-iUHps7JuUVV9L-CuEELy1jpcXSI","$uAW9ezgSjVjt8ATYnx9DgJKJhBN-kk8OwRzFzsrec5s"],"prev_events":["$8UId8TvmVsvOiYalRZ0rrPSI-PMhW9DjKYxPAPJgd-s"],"content":{"displayname":"dave","membership":"invite"},"depth":20,"hashes":{"sha256":"w9fifH3fF7Yjagt9gcHPKYvE79M59I6g8AXg4afu0F8"},"origin_server_ts":1796402984728,"sender":"@alice:fixture.local","state_key":"@dave:fixture.local","type":"m.room.member"}	4
$E0b47xfTYqzMVO-09hXQbzjnP4Dz3MN6Do0mJ5IsEdg	!oCjqEhptFJrXucktAZ:fixture.local	{"device_id":"ALICEDEV"}	{"signatures":{"fixture.local":{"ed25519:a_tHGh":"/HonWzavftbY8OFgM1qeXJZjwfrhcnW/bFB5AJj+B3jtpDb3aj88fTxENyiBqa4gEqPZb1o7jXgH247XjEDKBg"}},"unsigned":{"age_ts":1796402984803},"room_id":"!oCjqEhptFJrXucktAZ:fixture.local","auth_events":[],"prev_events":[],"content":{"room_version":"11"},"depth":1,"hashes":{"sha256":"hISKrBCnAGtm9Mubfc9T08s59jZiyZHRHB6ngGB68Ow"},"origin_server_ts":1796402984803,"sender":"@alice:fixture.local","state_key":"","type":"m.room.create"}	3
$KJDWVCU5dt2dD2I8sxTsRfsiHnIqXi4GV2564QoIVzc	!oCjqEhptFJrXucktAZ:fixture.local	{"device_id":"ALICEDEV"}	{"signatures":{"fixture.local":{"ed25519:a_tHGh":"GZW5rd3qjFjXqwfYHNEuHnpga9OgR8nrkNYDNN8bU3ZB1b7jV6/WQ8IgJRpUIZkSYARaMBBcmVg5kNrrUTe1Cw"}},"unsigned":{"age_ts":1796402985037,"invite_room_state":[{"content":{"room_version":"11"},"sender":"@alice:fixture.local","state_key":"","type":"m.room.create"},{"content":{"join_rule":"invite"},"sender":"@alice:fixture.local","state_key":"","type":"m.room.join_rules"},{"content":{"name":"Upgraded"},"sender":"@alice:fixture.local","state_key":"","type":"m.room.name"},{"content":{"displayname":"alice","membership":"join"},"sender":"@alice:fixture.local","state_key":"@alice:fixture.local","type":"m.room.member"}]},"room_id":"!oCjqEhptFJrXucktAZ:fixture.local","auth_events":["$r-hmC1RTS18E_8KILEwyQQ0VzwsEJ4VYepzu5NUlRQE","$nIcsJ6Zk4QXFFIBKNU3ekkDaViKHl3Dl4HT_RjAyuHQ","$E0b47xfTYqzMVO-09hXQbzjnP4Dz3MN6Do0mJ5IsEdg","$pYOkbJuF66fFED18tOS9S3XEzjsAjoKPZxZkYfnlP8M"],"prev_events":["$AxxkSTBW7pO2qTUiE-DZgPn2kQktC94Hr08VorFW_H4"],"content":{"displayname":"bob","membership":"invite"},"depth":8,"hashes":{"sha256":"JqhXoBnRd29f104RCnuVbMxyctGdWxaSuq8SqquvHq4"},"origin_server_ts":1796402985037,"sender":"@alice:fixture.local","state_key":"@bob:fixture.local","type":"m.room.member"}	3
$OJhS9dyNxE-BKwmLiVJMNAom3gMBmcWIMl_XudGz8ss	!ld68qtMY3chkfFBqpZb8uXHQsrc-fY_wWWUXE-ceRZw	{"device_id":"ALICEDEV"}	{"signatures":{"fixture.local":{"ed25519:a_tHGh":"1OBhdBuzouLo5tV8p+13y6KqWFb2o9vlxkv1OnqkaZW5TkbTa/iOrY1l4BOGGPMqFm6ktX0En7hUj+ZUJY4mBw"}},"unsigned":{"age_ts":1796402985300},"room_id":"!ld68qtMY3chkfFBqpZb8uXHQsrc-fY_wWWUXE-ceRZw","auth_events":[],"prev_events":["$ld68qtMY3chkfFBqpZb8uXHQsrc-fY_wWWUXE-ceRZw"],"content":{"displayname":"alice","membership":"join"},"depth":2,"hashes":{"sha256":"07TmHgOoLZG+wXam+trBPcgN5DGiFIlNf9p52ARG+b4"},"origin_server_ts":1796402985300,"sender":"@alice:fixture.local","state_key":"@alice:fixture.local","type":"m.room.member"}	4
$KO4cqqTAA98EuKk8ubAHlcOKGrM0hg27oRKRGZbxS_w	!oCjqEhptFJrXucktAZ:fixture.local	{"device_id":"ALICEDEV"}	{"signatures":{"fixture.local":{"ed25519:a_tHGh":"BpbmDUqIWr94Is+f40KMSnHrvi7Z82C/wYcEXb0dDk0gDVAqpBFKW1aAvvym8r0dG9IRuolzTsqwdPmfPRJCDw"}},"unsigned":{"age_ts":1796402985248},"room_id":"!oCjqEhptFJrXucktAZ:fixture.local","auth_events":["$r-hmC1RTS18E_8KILEwyQQ0VzwsEJ4VYepzu5NUlRQE","$E0b47xfTYqzMVO-09hXQbzjnP4Dz3MN6Do0mJ5IsEdg","$pYOkbJuF66fFED18tOS9S3XEzjsAjoKPZxZkYfnlP8M"],"prev_events":["$lC5-_p0XrElJHgR1nFn099KHuY2yDJLX6ebo4fW4dCo"],"content":{"body":"This room has been replaced","replacement_room":"!ld68qtMY3chkfFBqpZb8uXHQsrc-fY_wWWUXE-ceRZw"},"depth":11,"hashes":{"sha256":"9QlM20t9ByaSQj9brY3CdABTeQW/qFZ7nhZY58ipqEQ"},"origin_server_ts":1796402985248,"sender":"@alice:fixture.local","state_key":"","type":"m.room.tombstone"}	3
$zApj_kxSbmqUL36BpZY4qS6WVr8VdgpZQn5VTvmcVZo	!S3VxTe1IznAHkv6XCRqcgliUdgm3Il76ZMqqi2EyRlU	{"device_id":"BOBDEV"}	{"signatures":{"fixture.local":{"ed25519:a_tHGh":"XnNHm9hv/1cYEdRTo2QMhAnIYYY6Wz85Si9/iNNDn0Mnqle5FwtA0SBf3NFuXTEqX+hKEhjgn7tTvAEjK5JiBg"}},"unsigned":{"age_ts":1796402984111,"replaces_state":"$N8wT1KNYflME7Ag4f_yHcApf8Q-7DlHGhx2eKwhHJGI"},"room_id":"!S3VxTe1IznAHkv6XCRqcgliUdgm3Il76ZMqqi2EyRlU","auth_events":["$N8wT1KNYflME7Ag4f_yHcApf8Q-7DlHGhx2eKwhHJGI","$ZXoJ8-NFqKEn8ixthU5H42sFTvixuCgVllOSnrXLAQM","$vUKDv0j4DyohNAd-iUHps7JuUVV9L-CuEELy1jpcXSI"],"prev_events":["$lK4yHU6CTwlFf76voKuAw6dCY8L4huSszr3R_pf5YRU"],"content":{"displayname":"bob","membership":"join"},"depth":11,"hashes":{"sha256":"c7feLOSc5kD0mv4RdBwDSKFi/+mZeq3EQ/9NNe9TVfY"},"origin_server_ts":1796402984111,"sender":"@bob:fixture.local","state_key":"@bob:fixture.local","type":"m.room.member"}	4
$JUM0tWP8lzimjzQ4LkK3TsxhvKcIadaLP8SWE5pUBtA	!S3VxTe1IznAHkv6XCRqcgliUdgm3Il76ZMqqi2EyRlU	{"device_id":"BOBDEV","txn_id":"b1"}	{"signatures":{"fixture.local":{"ed25519:a_tHGh":"qGHeEi/otPwCVE38z6NAd3MbJ1jpTN4kd44TautsgwZZYJF6STLyhQzEFZZbVD7WEq0Z2eKzrlS72ta/HvERBQ"}},"unsigned":{"age_ts":1796402984323},"room_id":"!S3VxTe1IznAHkv6XCRqcgliUdgm3Il76ZMqqi2EyRlU","auth_events":["$zApj_kxSbmqUL36BpZY4qS6WVr8VdgpZQn5VTvmcVZo","$ZXoJ8-NFqKEn8ixthU5H42sFTvixuCgVllOSnrXLAQM"],"prev_events":["$1ExIibLy8COiFTXsE37Y6_xgHMsj4Q-s1MMjX4aWLLw"],"content":{"body":"\\u043e\\u0442\\u0432\\u0435\\u0442 \\u0434\\u043e\\u043f\\u043e\\u043b\\u043d\\u0438\\u0442\\u0435\\u043b\\u044c\\u043d\\u043e\\u0433\\u043e \\u0441\\u043e\\u0437\\u0434\\u0430\\u0442\\u0435\\u043b\\u044f","msgtype":"m.text"},"depth":14,"hashes":{"sha256":"o+wcy6Q7dcL4L30AwiLicVi6ArXclcAkQVQD/Xkx/H4"},"origin_server_ts":1796402984323,"sender":"@bob:fixture.local","type":"m.room.message"}	4
$RrC3JhZjYGwlOSswdlPBsJ7blfs2ejt0vveNm1Z2fNU	!S3VxTe1IznAHkv6XCRqcgliUdgm3Il76ZMqqi2EyRlU	{"device_id":"CAROLDEV","txn_id":"c1"}	{"signatures":{"fixture.local":{"ed25519:a_tHGh":"NA6pFf+NNyMa0+jy2L/aD0LyUEXluaB5tGtD4BmLE1DFhTYE38F0MbAM9iu0j6N4B6Va1MKORWnezwe9elWKAQ"}},"unsigned":{"age_ts":1796402984549},"room_id":"!S3VxTe1IznAHkv6XCRqcgliUdgm3Il76ZMqqi2EyRlU","auth_events":["$AtZrR-I-21hXEhU9cBR2YThXYI-MQT6EEwRvgz8hx1Q","$xyw4cXb37b5tBpikFa7jVHlc03twz9cfnxkdrx8eoJI"],"prev_events":["$TFuoe7pSUuj0IksrZ2OoUagOj89vGR5s-FnKk-sMyrw"],"content":{"body":"\\u043b\\u0438\\u0448\\u043d\\u0435\\u0435 \\u0441\\u043e\\u043e\\u0431\\u0449\\u0435\\u043d\\u0438\\u0435 carol","msgtype":"m.text"},"depth":17,"hashes":{"sha256":"LXTKrNkmeXrhnZNJ5EozwSquwYkEUlskIqemp1sv4qo"},"origin_server_ts":1796402984549,"sender":"@carol:fixture.local","type":"m.room.message"}	4
$8UId8TvmVsvOiYalRZ0rrPSI-PMhW9DjKYxPAPJgd-s	!S3VxTe1IznAHkv6XCRqcgliUdgm3Il76ZMqqi2EyRlU	{"device_id":"CAROLDEV","txn_id":"c2"}	{"signatures":{"fixture.local":{"ed25519:a_tHGh":"oaZ2EMadWl34CZW60JpEXzbjAbjcwW6Iw/5HS4nFTKbe6mylEPQIZT7dJE3/cJiyKTfO7VgfhElpKRjcdS0VAw"}},"unsigned":{"age_ts":1796402984681},"room_id":"!S3VxTe1IznAHkv6XCRqcgliUdgm3Il76ZMqqi2EyRlU","auth_events":["$AtZrR-I-21hXEhU9cBR2YThXYI-MQT6EEwRvgz8hx1Q","$xyw4cXb37b5tBpikFa7jVHlc03twz9cfnxkdrx8eoJI"],"prev_events":["$C2VDk0i0G_nTXm8Ozv9shVFa8s8uRm8k7-Z0FbOygB8"],"content":{"body":"\\u043f\\u043e\\u0441\\u043b\\u0435 \\u043c\\u043e\\u0434\\u0435\\u0440\\u0430\\u0446\\u0438\\u0438","msgtype":"m.text"},"depth":19,"hashes":{"sha256":"iefPU7OjKdgiNboFakHbVdqpMmO0eHzeYQUHeYHb4A0"},"origin_server_ts":1796402984681,"sender":"@carol:fixture.local","type":"m.room.message"}	4
$VJLwRloxIYwQ-xPUoFMg-2AximNPEc5aTs2NsrN4NI4	!ld68qtMY3chkfFBqpZb8uXHQsrc-fY_wWWUXE-ceRZw	{"device_id":"ALICEDEV"}	{"signatures":{"fixture.local":{"ed25519:a_tHGh":"Y3n1SvIbMwyZHKt+U2agxN+pXfnYfXIVnWTbY0VpWd63Yz4kEVlZtxRkN+6H45pFvvhuW/QXHH4Qltv2cve5Cw"}},"unsigned":{"age_ts":1796402985613,"invite_room_state":[{"content":{"predecessor":{"room_id":"!oCjqEhptFJrXucktAZ:fixture.local"},"room_version":"12"},"sender":"@alice:fixture.local","state_key":"","type":"m.room.create"},{"content":{"join_rule":"invite"},"sender":"@alice:fixture.local","state_key":"","type":"m.room.join_rules"},{"content":{"name":"Upgraded"},"sender":"@alice:fixture.local","state_key":"","type":"m.room.name"},{"content":{"displayname":"alice","membership":"join"},"sender":"@alice:fixture.local","state_key":"@alice:fixture.local","type":"m.room.member"}]},"room_id":"!ld68qtMY3chkfFBqpZb8uXHQsrc-fY_wWWUXE-ceRZw","auth_events":["$9ptxwmcj-AOTMvoZtD1QlXOghjazKcX4ZlYtqPQpXxw","$NMelxC3T_Bzp9XDk6Q3aK0y0y6io6Ircitu21IX5khU","$OJhS9dyNxE-BKwmLiVJMNAom3gMBmcWIMl_XudGz8ss"],"prev_events":["$eodcHHrqy-6db0o4h_jeEbSaozOfV9xLJtIkj0hViHs"],"content":{"displayname":"bob","membership":"invite"},"depth":8,"hashes":{"sha256":"ciNz/aD6WdEdiqxcfgFrDkXsuzM39r+D9xnwwG1axtc"},"origin_server_ts":1796402985613,"sender":"@alice:fixture.local","state_key":"@bob:fixture.local","type":"m.room.member"}	4
$DOHxp3B-7hWqsHXVqsbXUUpbSzulJpVHJRvUFO8BTAE	!ld68qtMY3chkfFBqpZb8uXHQsrc-fY_wWWUXE-ceRZw	{"device_id":"BOBDEV"}	{"signatures":{"fixture.local":{"ed25519:a_tHGh":"PD1h0v6vT+phfVqjrNLHMg+xRbXJmVNNVZ5t+6NtWxjKMy+KBxxPtQbF1Wd70ZrtXaULTws2biY+gKPXenN1AA"}},"unsigned":{"age_ts":1796402985686,"replaces_state":"$VJLwRloxIYwQ-xPUoFMg-2AximNPEc5aTs2NsrN4NI4"},"room_id":"!ld68qtMY3chkfFBqpZb8uXHQsrc-fY_wWWUXE-ceRZw","auth_events":["$VJLwRloxIYwQ-xPUoFMg-2AximNPEc5aTs2NsrN4NI4","$9ptxwmcj-AOTMvoZtD1QlXOghjazKcX4ZlYtqPQpXxw","$NMelxC3T_Bzp9XDk6Q3aK0y0y6io6Ircitu21IX5khU"],"prev_events":["$VJLwRloxIYwQ-xPUoFMg-2AximNPEc5aTs2NsrN4NI4"],"content":{"displayname":"bob","membership":"join"},"depth":9,"hashes":{"sha256":"wyKB4na9AJxXtBIcm+Xh8lt+LkV5IFwFuysb5KSoIEM"},"origin_server_ts":1796402985686,"sender":"@bob:fixture.local","state_key":"@bob:fixture.local","type":"m.room.member"}	4
$AtZrR-I-21hXEhU9cBR2YThXYI-MQT6EEwRvgz8hx1Q	!S3VxTe1IznAHkv6XCRqcgliUdgm3Il76ZMqqi2EyRlU	{"device_id":"CAROLDEV"}	{"signatures":{"fixture.local":{"ed25519:a_tHGh":"poPE0eGxw8jKEqAkt62HmfN2TD9kMsgl/dg1iV3Qah23r/SoOjcS1cexqVTyjJeNhdO3bqleAbG8N+ttX1PBAg"}},"unsigned":{"age_ts":1796402984182,"replaces_state":"$lK4yHU6CTwlFf76voKuAw6dCY8L4huSszr3R_pf5YRU"},"room_id":"!S3VxTe1IznAHkv6XCRqcgliUdgm3Il76ZMqqi2EyRlU","auth_events":["$lK4yHU6CTwlFf76voKuAw6dCY8L4huSszr3R_pf5YRU","$ZXoJ8-NFqKEn8ixthU5H42sFTvixuCgVllOSnrXLAQM","$vUKDv0j4DyohNAd-iUHps7JuUVV9L-CuEELy1jpcXSI"],"prev_events":["$zApj_kxSbmqUL36BpZY4qS6WVr8VdgpZQn5VTvmcVZo"],"content":{"displayname":"carol","membership":"join"},"depth":12,"hashes":{"sha256":"qsJQDNTRuumTqQTMnDDaDGs94l+FvLJRtzlyBA6DXXM"},"origin_server_ts":1796402984182,"sender":"@carol:fixture.local","state_key":"@carol:fixture.local","type":"m.room.member"}	4
$pYOkbJuF66fFED18tOS9S3XEzjsAjoKPZxZkYfnlP8M	!oCjqEhptFJrXucktAZ:fixture.local	{"device_id":"ALICEDEV"}	{"signatures":{"fixture.local":{"ed25519:a_tHGh":"D7SJq6g+vlqkj4VK+61UmT+vC/lEh9rRrlunPJIUWNKbxQ0FjpghMXYJWjX0il+b65I/e7rnr0a6v4qmjY8WCQ"}},"unsigned":{"age_ts":1796402984885},"room_id":"!oCjqEhptFJrXucktAZ:fixture.local","auth_events":["$E0b47xfTYqzMVO-09hXQbzjnP4Dz3MN6Do0mJ5IsEdg"],"prev_events":["$E0b47xfTYqzMVO-09hXQbzjnP4Dz3MN6Do0mJ5IsEdg"],"content":{"displayname":"alice","membership":"join"},"depth":2,"hashes":{"sha256":"KYwNWPreIHVDMZilIZqc/qM1tJgOoojjQTjJ6DXs2Hw"},"origin_server_ts":1796402984885,"sender":"@alice:fixture.local","state_key":"@alice:fixture.local","type":"m.room.member"}	3
$wJB6bNtjYiehc-GoLEZpCSInOeZ-ZyCdPwnUNLPtq-w	!oCjqEhptFJrXucktAZ:fixture.local	{"device_id":"BOBDEV"}	{"signatures":{"fixture.local":{"ed25519:a_tHGh":"EDOvUROoh0UHS2TuHWpnFRVOmb/iPcjF/dFY+JMRm5r23ZTbXOrY0D+6Ayvn/O05P+BgtH5QNr69um/idJq3CA"}},"unsigned":{"age_ts":1796402985129,"replaces_state":"$KJDWVCU5dt2dD2I8sxTsRfsiHnIqXi4GV2564QoIVzc"},"room_id":"!oCjqEhptFJrXucktAZ:fixture.local","auth_events":["$KJDWVCU5dt2dD2I8sxTsRfsiHnIqXi4GV2564QoIVzc","$r-hmC1RTS18E_8KILEwyQQ0VzwsEJ4VYepzu5NUlRQE","$nIcsJ6Zk4QXFFIBKNU3ekkDaViKHl3Dl4HT_RjAyuHQ","$E0b47xfTYqzMVO-09hXQbzjnP4Dz3MN6Do0mJ5IsEdg"],"prev_events":["$KJDWVCU5dt2dD2I8sxTsRfsiHnIqXi4GV2564QoIVzc"],"content":{"displayname":"bob","membership":"join"},"depth":9,"hashes":{"sha256":"G2p6vSAFKrrew8umoMnlr7dJRedv8C1ud4NkhuE3pUg"},"origin_server_ts":1796402985129,"sender":"@bob:fixture.local","state_key":"@bob:fixture.local","type":"m.room.member"}	3
$9ptxwmcj-AOTMvoZtD1QlXOghjazKcX4ZlYtqPQpXxw	!ld68qtMY3chkfFBqpZb8uXHQsrc-fY_wWWUXE-ceRZw	{"device_id":"ALICEDEV"}	{"signatures":{"fixture.local":{"ed25519:a_tHGh":"mOhtSjAfbo2lWtglYxmtU8UgBpeTHOomgL0OdWSd5+GjFTwIprnxdWKqoy0ska1NcLcWggBhH69szPCmLH8VCw"}},"unsigned":{"age_ts":1796402985338},"room_id":"!ld68qtMY3chkfFBqpZb8uXHQsrc-fY_wWWUXE-ceRZw","auth_events":["$OJhS9dyNxE-BKwmLiVJMNAom3gMBmcWIMl_XudGz8ss"],"prev_events":["$OJhS9dyNxE-BKwmLiVJMNAom3gMBmcWIMl_XudGz8ss"],"content":{"ban":50,"events":{"m.room.avatar":50,"m.room.canonical_alias":50,"m.room.encryption":100,"m.room.history_visibility":100,"m.room.name":50,"m.room.power_levels":100,"m.room.server_acl":100,"m.room.tombstone":100},"events_default":0,"historical":100,"invite":0,"kick":50,"redact":50,"state_default":50,"users":{},"users_default":0},"depth":3,"hashes":{"sha256":"kSXT5qIMoslzyHf8/JRxKpc2YeTCbRrcIV8lXQcTG/c"},"origin_server_ts":1796402985338,"sender":"@alice:fixture.local","state_key":"","type":"m.room.power_levels"}	4
$zXzQ0NWCM925-Q2Db44QDKPnu9MB5_d41Kt80BvX5lE	!ld68qtMY3chkfFBqpZb8uXHQsrc-fY_wWWUXE-ceRZw	{"device_id":"ALICEDEV"}	{"signatures":{"fixture.local":{"ed25519:a_tHGh":"+DKjk/e9TpxXrBGAzJQJlolFXq5zcqmbUIJ6dFrx+71/wL1hSoWsyk1olRpEl6xyxr4fFZ+yGUmE5u7L8e1gDQ"}},"unsigned":{"age_ts":1796402985376},"room_id":"!ld68qtMY3chkfFBqpZb8uXHQsrc-fY_wWWUXE-ceRZw","auth_events":["$9ptxwmcj-AOTMvoZtD1QlXOghjazKcX4ZlYtqPQpXxw","$OJhS9dyNxE-BKwmLiVJMNAom3gMBmcWIMl_XudGz8ss"],"prev_events":["$9ptxwmcj-AOTMvoZtD1QlXOghjazKcX4ZlYtqPQpXxw"],"content":{"guest_access":"can_join"},"depth":4,"hashes":{"sha256":"WCJ41KbCuNOANlrmez5ESzcdWnfSdh6bQAC/zb9V8mY"},"origin_server_ts":1796402985376,"sender":"@alice:fixture.local","state_key":"","type":"m.room.guest_access"}	4
$hWCh5uxEgcPux0A_o7jrrCqnRIFougJV7PLL9_QFrBw	!ld68qtMY3chkfFBqpZb8uXHQsrc-fY_wWWUXE-ceRZw	{"device_id":"ALICEDEV"}	{"signatures":{"fixture.local":{"ed25519:a_tHGh":"5bxnDCZuwCzZyG6iLK3jsMFt+hwOIZgt/T0xhVmKm/BmUfFCqnxkGR8l9BgtMTXw/duEEuRS0jeU6WZ4oDRoBg"}},"unsigned":{"age_ts":1796402985377},"room_id":"!ld68qtMY3chkfFBqpZb8uXHQsrc-fY_wWWUXE-ceRZw","auth_events":["$9ptxwmcj-AOTMvoZtD1QlXOghjazKcX4ZlYtqPQpXxw","$OJhS9dyNxE-BKwmLiVJMNAom3gMBmcWIMl_XudGz8ss"],"prev_events":["$zXzQ0NWCM925-Q2Db44QDKPnu9MB5_d41Kt80BvX5lE"],"content":{"history_visibility":"shared"},"depth":5,"hashes":{"sha256":"SksjKufj0hfKi50Yt1i695eB/2GvX0T+lrwcGUkg+L0"},"origin_server_ts":1796402985377,"sender":"@alice:fixture.local","state_key":"","type":"m.room.history_visibility"}	4
$NMelxC3T_Bzp9XDk6Q3aK0y0y6io6Ircitu21IX5khU	!ld68qtMY3chkfFBqpZb8uXHQsrc-fY_wWWUXE-ceRZw	{"device_id":"ALICEDEV"}	{"signatures":{"fixture.local":{"ed25519:a_tHGh":"4Pq4Z72OIJMXgbBGE79IgIDiTb1VB+ows7+WHvMAl2D1ClgqrSjR/Gn3JXASrsv+7KIqg0x/msgAzPprKCm9Ag"}},"unsigned":{"age_ts":1796402985377},"room_id":"!ld68qtMY3chkfFBqpZb8uXHQsrc-fY_wWWUXE-ceRZw","auth_events":["$9ptxwmcj-AOTMvoZtD1QlXOghjazKcX4ZlYtqPQpXxw","$OJhS9dyNxE-BKwmLiVJMNAom3gMBmcWIMl_XudGz8ss"],"prev_events":["$hWCh5uxEgcPux0A_o7jrrCqnRIFougJV7PLL9_QFrBw"],"content":{"join_rule":"invite"},"depth":6,"hashes":{"sha256":"KtkoGFokyLTEI/Uwc1wuObqOictgP2H9Ehf1OzPzHRE"},"origin_server_ts":1796402985377,"sender":"@alice:fixture.local","state_key":"","type":"m.room.join_rules"}	4
$eodcHHrqy-6db0o4h_jeEbSaozOfV9xLJtIkj0hViHs	!ld68qtMY3chkfFBqpZb8uXHQsrc-fY_wWWUXE-ceRZw	{"device_id":"ALICEDEV"}	{"signatures":{"fixture.local":{"ed25519:a_tHGh":"O0zP7CG1VUDXYWrATHTTsi8Roz3Wz0abp04xWycP06PPZDph360JnYaM8iWPpbG5BZdIe8Ue9IS50Qv1TkcaCA"}},"unsigned":{"age_ts":1796402985378},"room_id":"!ld68qtMY3chkfFBqpZb8uXHQsrc-fY_wWWUXE-ceRZw","auth_events":["$9ptxwmcj-AOTMvoZtD1QlXOghjazKcX4ZlYtqPQpXxw","$OJhS9dyNxE-BKwmLiVJMNAom3gMBmcWIMl_XudGz8ss"],"prev_events":["$NMelxC3T_Bzp9XDk6Q3aK0y0y6io6Ircitu21IX5khU"],"content":{"name":"Upgraded"},"depth":7,"hashes":{"sha256":"MVrOx88T59wI3aQbMykf+owYUdPi+7OIyCuY6pbwrQk"},"origin_server_ts":1796402985378,"sender":"@alice:fixture.local","state_key":"","type":"m.room.name"}	4
$d72H9G2m7DXJMz2jAcOUG1Pdcw5qG45b3o5EY4WKdXY	!oCjqEhptFJrXucktAZ:fixture.local	{"device_id":"ALICEDEV"}	{"signatures":{"fixture.local":{"ed25519:a_tHGh":"P8ATK5DZHxRLE4OW1ocT+AkbGGLgZQaKO3fz0K7DDwk9xHG7W0T3ySvSWalRkfM4A5rKI+cfyuaXngNzP27VCA"}},"unsigned":{"age_ts":1796402985510,"replaces_state":"$r-hmC1RTS18E_8KILEwyQQ0VzwsEJ4VYepzu5NUlRQE"},"room_id":"!oCjqEhptFJrXucktAZ:fixture.local","auth_events":["$r-hmC1RTS18E_8KILEwyQQ0VzwsEJ4VYepzu5NUlRQE","$E0b47xfTYqzMVO-09hXQbzjnP4Dz3MN6Do0mJ5IsEdg","$pYOkbJuF66fFED18tOS9S3XEzjsAjoKPZxZkYfnlP8M"],"prev_events":["$KO4cqqTAA98EuKk8ubAHlcOKGrM0hg27oRKRGZbxS_w"],"content":{"ban":50,"events":{"m.room.avatar":50,"m.room.canonical_alias":50,"m.room.encryption":100,"m.room.history_visibility":100,"m.room.name":50,"m.room.power_levels":100,"m.room.server_acl":100,"m.room.tombstone":100},"events_default":50,"historical":100,"invite":50,"kick":50,"redact":50,"state_default":50,"users":{"@alice:fixture.local":100},"users_default":0},"depth":12,"hashes":{"sha256":"6TebEHeoJstCa6hhXpgwlYT6/0Rlqvwn6caUSZ9BVh0"},"origin_server_ts":1796402985510,"sender":"@alice:fixture.local","state_key":"","type":"m.room.power_levels"}	3
$1ExIibLy8COiFTXsE37Y6_xgHMsj4Q-s1MMjX4aWLLw	!S3VxTe1IznAHkv6XCRqcgliUdgm3Il76ZMqqi2EyRlU	{"device_id":"ALICEDEV","txn_id":"a1"}	{"signatures":{"fixture.local":{"ed25519:a_tHGh":"aBTOSToMxWsQnozYcgFOQV31qeh9tXqqNoCFoTUS6FvMRNTfpXXkkS50CUD2Exvmu1skKFcwJG+hsb61bKYoDw"}},"unsigned":{"age_ts":1796402984234},"room_id":"!S3VxTe1IznAHkv6XCRqcgliUdgm3Il76ZMqqi2EyRlU","auth_events":["$ZXoJ8-NFqKEn8ixthU5H42sFTvixuCgVllOSnrXLAQM","$uAW9ezgSjVjt8ATYnx9DgJKJhBN-kk8OwRzFzsrec5s"],"prev_events":["$AtZrR-I-21hXEhU9cBR2YThXYI-MQT6EEwRvgz8hx1Q"],"content":{"body":"\\u043f\\u0440\\u0438\\u0432\\u0435\\u0442 \\u0438\\u0437 v12","msgtype":"m.text"},"depth":13,"hashes":{"sha256":"4F750kRwowG/m55ckbcWtNUyHXMMfZ4Mek3zfXEq8Yg"},"origin_server_ts":1796402984234,"sender":"@alice:fixture.local","type":"m.room.message"}	4
$xyw4cXb37b5tBpikFa7jVHlc03twz9cfnxkdrx8eoJI	!S3VxTe1IznAHkv6XCRqcgliUdgm3Il76ZMqqi2EyRlU	{"device_id":"ALICEDEV"}	{"signatures":{"fixture.local":{"ed25519:a_tHGh":"3yfPZdFQIw+rd+8ALDHTqskQfVkFu9jPlr3uFTVOovY1kJHfSpmcw9mpTeJrczdC/LrnIf6LugfCTN+fdpxJDA"}},"unsigned":{"age_ts":1796402984407,"replaces_state":"$ZXoJ8-NFqKEn8ixthU5H42sFTvixuCgVllOSnrXLAQM"},"room_id":"!S3VxTe1IznAHkv6XCRqcgliUdgm3Il76ZMqqi2EyRlU","auth_events":["$ZXoJ8-NFqKEn8ixthU5H42sFTvixuCgVllOSnrXLAQM","$uAW9ezgSjVjt8ATYnx9DgJKJhBN-kk8OwRzFzsrec5s"],"prev_events":["$JUM0tWP8lzimjzQ4LkK3TsxhvKcIadaLP8SWE5pUBtA"],"content":{"ban":50,"events":{"m.room.avatar":50,"m.room.canonical_alias":50,"m.room.encryption":100,"m.room.history_visibility":100,"m.room.name":50,"m.room.power_levels":100,"m.room.server_acl":100,"m.room.tombstone":150},"events_default":0,"historical":100,"invite":0,"kick":50,"redact":50,"state_default":50,"users":{"@carol:fixture.local":50},"users_default":0},"depth":15,"hashes":{"sha256":"i0Fx+XVjSU5gUwLfvIUvFD3FIIhN/YDcRKcznTbWHig"},"origin_server_ts":1796402984407,"sender":"@alice:fixture.local","state_key":"","type":"m.room.power_levels"}	4
$TFuoe7pSUuj0IksrZ2OoUagOj89vGR5s-FnKk-sMyrw	!S3VxTe1IznAHkv6XCRqcgliUdgm3Il76ZMqqi2EyRlU	{"device_id":"CAROLDEV"}	{"signatures":{"fixture.local":{"ed25519:a_tHGh":"tLOb+TY8gzWD1o/YjQfZ+YVtI6Kn16ldUfocOMi0+bbLQ4tbVDb34G882LapAzhcTkpNaN17WIjVpvY305wyAA"}},"unsigned":{"age_ts":1796402984486,"replaces_state":"$aoUdJT4hNe-cVVJqz7RvApYjNI3UQ9BM4mRWFkUd8Tc"},"room_id":"!S3VxTe1IznAHkv6XCRqcgliUdgm3Il76ZMqqi2EyRlU","auth_events":["$AtZrR-I-21hXEhU9cBR2YThXYI-MQT6EEwRvgz8hx1Q","$xyw4cXb37b5tBpikFa7jVHlc03twz9cfnxkdrx8eoJI"],"prev_events":["$xyw4cXb37b5tBpikFa7jVHlc03twz9cfnxkdrx8eoJI"],"content":{"topic":"\\u0442\\u0435\\u043c\\u0430 \\u043e\\u0442 carol"},"depth":16,"hashes":{"sha256":"Njh1kMSAaNbDsg61NJ8f4wfai4SJ97zWvDvvP8nnhHw"},"origin_server_ts":1796402984486,"sender":"@carol:fixture.local","state_key":"","type":"m.room.topic"}	4
$C2VDk0i0G_nTXm8Ozv9shVFa8s8uRm8k7-Z0FbOygB8	!S3VxTe1IznAHkv6XCRqcgliUdgm3Il76ZMqqi2EyRlU	{"device_id":"BOBDEV","txn_id":"r1"}	{"signatures":{"fixture.local":{"ed25519:a_tHGh":"XBGzbMJw2INWetniiajWvj+5HEp14qqfEblNX9P4KIIHm+MALmCw4SMOEgb/UB9mmpftvtt6yCY23fXYOCvMAw"}},"unsigned":{"age_ts":1796402984626},"room_id":"!S3VxTe1IznAHkv6XCRqcgliUdgm3Il76ZMqqi2EyRlU","auth_events":["$zApj_kxSbmqUL36BpZY4qS6WVr8VdgpZQn5VTvmcVZo","$xyw4cXb37b5tBpikFa7jVHlc03twz9cfnxkdrx8eoJI"],"prev_events":["$RrC3JhZjYGwlOSswdlPBsJ7blfs2ejt0vveNm1Z2fNU"],"content":{"reason":"\\u043c\\u043e\\u0434\\u0435\\u0440\\u0430\\u0446\\u0438\\u044f","redacts":"$RrC3JhZjYGwlOSswdlPBsJ7blfs2ejt0vveNm1Z2fNU"},"depth":18,"hashes":{"sha256":"zCbCv4qmDlJUZJGTEGuSu5sw9eauGz97Br2lE4ery1U"},"origin_server_ts":1796402984626,"sender":"@bob:fixture.local","type":"m.room.redaction"}	4
$r-hmC1RTS18E_8KILEwyQQ0VzwsEJ4VYepzu5NUlRQE	!oCjqEhptFJrXucktAZ:fixture.local	{"device_id":"ALICEDEV"}	{"signatures":{"fixture.local":{"ed25519:a_tHGh":"qOJ9H10rjW7GNbKBhpbx8We2LKF8iXTyXHeqEqq10gPpbvkgkjcyQj+oOBtkfoI0PjRapAerTjbhTZF3KMm0Cg"}},"unsigned":{"age_ts":1796402984968},"room_id":"!oCjqEhptFJrXucktAZ:fixture.local","auth_events":["$E0b47xfTYqzMVO-09hXQbzjnP4Dz3MN6Do0mJ5IsEdg","$pYOkbJuF66fFED18tOS9S3XEzjsAjoKPZxZkYfnlP8M"],"prev_events":["$pYOkbJuF66fFED18tOS9S3XEzjsAjoKPZxZkYfnlP8M"],"content":{"ban":50,"events":{"m.room.avatar":50,"m.room.canonical_alias":50,"m.room.encryption":100,"m.room.history_visibility":100,"m.room.name":50,"m.room.power_levels":100,"m.room.server_acl":100,"m.room.tombstone":100},"events_default":0,"historical":100,"invite":0,"kick":50,"redact":50,"state_default":50,"users":{"@alice:fixture.local":100},"users_default":0},"depth":3,"hashes":{"sha256":"ci+tnPDIIjId/fu4pGhAzrDowpVsOKlE03Kz2XoBDNE"},"origin_server_ts":1796402984968,"sender":"@alice:fixture.local","state_key":"","type":"m.room.power_levels"}	3
$nIcsJ6Zk4QXFFIBKNU3ekkDaViKHl3Dl4HT_RjAyuHQ	!oCjqEhptFJrXucktAZ:fixture.local	{"device_id":"ALICEDEV"}	{"signatures":{"fixture.local":{"ed25519:a_tHGh":"pexq55bxTTATaXvrnEiKSK4HpQQBr+e6fw2daraQAyQQ1HfUIMZBaQXrXavSNWCwoBmqyzH+De/JplzI+W1CCg"}},"unsigned":{"age_ts":1796402984979},"room_id":"!oCjqEhptFJrXucktAZ:fixture.local","auth_events":["$r-hmC1RTS18E_8KILEwyQQ0VzwsEJ4VYepzu5NUlRQE","$E0b47xfTYqzMVO-09hXQbzjnP4Dz3MN6Do0mJ5IsEdg","$pYOkbJuF66fFED18tOS9S3XEzjsAjoKPZxZkYfnlP8M"],"prev_events":["$r-hmC1RTS18E_8KILEwyQQ0VzwsEJ4VYepzu5NUlRQE"],"content":{"join_rule":"invite"},"depth":4,"hashes":{"sha256":"uy8FbC5KVkUV3bEVgnbFCxMatwvTXiTZRhzYdtnnRec"},"origin_server_ts":1796402984979,"sender":"@alice:fixture.local","state_key":"","type":"m.room.join_rules"}	3
$BMZKBFtuRpqtsbCNg8Cc_GO2z78g1kBfUl7OjGU8xUc	!oCjqEhptFJrXucktAZ:fixture.local	{"device_id":"ALICEDEV"}	{"signatures":{"fixture.local":{"ed25519:a_tHGh":"VyvJaijkTgVyzmPPT8oeM8/ktvchY1hbQX/n7Rrad8dSupwkD7Y1DzZqpcHxE2F++mG1S0mvovLrlV4pag7jCw"}},"unsigned":{"age_ts":1796402984980},"room_id":"!oCjqEhptFJrXucktAZ:fixture.local","auth_events":["$r-hmC1RTS18E_8KILEwyQQ0VzwsEJ4VYepzu5NUlRQE","$E0b47xfTYqzMVO-09hXQbzjnP4Dz3MN6Do0mJ5IsEdg","$pYOkbJuF66fFED18tOS9S3XEzjsAjoKPZxZkYfnlP8M"],"prev_events":["$nIcsJ6Zk4QXFFIBKNU3ekkDaViKHl3Dl4HT_RjAyuHQ"],"content":{"history_visibility":"shared"},"depth":5,"hashes":{"sha256":"OM/Ey3EpiFZ+p62hdpIF5Cw8rdcbbm5p5R7L6I4LlTI"},"origin_server_ts":1796402984980,"sender":"@alice:fixture.local","state_key":"","type":"m.room.history_visibility"}	3
$mJDq6hzhdBkQre25kJgHNh8iUpDK4JuQNizrP20r2wI	!oCjqEhptFJrXucktAZ:fixture.local	{"device_id":"ALICEDEV"}	{"signatures":{"fixture.local":{"ed25519:a_tHGh":"QHhGfoLa9TNB/mpa86sXhVQHXtAH8xsgn1v/1XU/2DrMPn5zqQCH51AKnELhrxSTusH/0bBmBILYZ80bvYZGCQ"}},"unsigned":{"age_ts":1796402984981},"room_id":"!oCjqEhptFJrXucktAZ:fixture.local","auth_events":["$r-hmC1RTS18E_8KILEwyQQ0VzwsEJ4VYepzu5NUlRQE","$E0b47xfTYqzMVO-09hXQbzjnP4Dz3MN6Do0mJ5IsEdg","$pYOkbJuF66fFED18tOS9S3XEzjsAjoKPZxZkYfnlP8M"],"prev_events":["$BMZKBFtuRpqtsbCNg8Cc_GO2z78g1kBfUl7OjGU8xUc"],"content":{"guest_access":"can_join"},"depth":6,"hashes":{"sha256":"HXq3oU5M13oDGIDSU/OEEjezkAx4TwpZpHGY+dIihLc"},"origin_server_ts":1796402984981,"sender":"@alice:fixture.local","state_key":"","type":"m.room.guest_access"}	3
$AxxkSTBW7pO2qTUiE-DZgPn2kQktC94Hr08VorFW_H4	!oCjqEhptFJrXucktAZ:fixture.local	{"device_id":"ALICEDEV"}	{"signatures":{"fixture.local":{"ed25519:a_tHGh":"FdgiMwmzIO1IdjxaXMhiUPuZrw+kVtB9/bPX4zAIZrhjKEqwsqEzFO7y0aMvWsf95GzRSh5H1AS3RGKGExJQDA"}},"unsigned":{"age_ts":1796402984981},"room_id":"!oCjqEhptFJrXucktAZ:fixture.local","auth_events":["$r-hmC1RTS18E_8KILEwyQQ0VzwsEJ4VYepzu5NUlRQE","$E0b47xfTYqzMVO-09hXQbzjnP4Dz3MN6Do0mJ5IsEdg","$pYOkbJuF66fFED18tOS9S3XEzjsAjoKPZxZkYfnlP8M"],"prev_events":["$mJDq6hzhdBkQre25kJgHNh8iUpDK4JuQNizrP20r2wI"],"content":{"name":"Upgraded"},"depth":7,"hashes":{"sha256":"56hziRtZwH33ujTIkDnpVj7Vq2aPoWhUh/FQSdYzPDo"},"origin_server_ts":1796402984981,"sender":"@alice:fixture.local","state_key":"","type":"m.room.name"}	3
$lC5-_p0XrElJHgR1nFn099KHuY2yDJLX6ebo4fW4dCo	!oCjqEhptFJrXucktAZ:fixture.local	{"device_id":"ALICEDEV","txn_id":"u1"}	{"signatures":{"fixture.local":{"ed25519:a_tHGh":"T+Ggz0TKKgVarN7xvcCsx7OsfUWq6DiPCagWS06ZwgKaAfR+G5kJmBi7Q8MvW4XT1ykIen6bItwMsQDzBvoeBA"}},"unsigned":{"age_ts":1796402985202},"room_id":"!oCjqEhptFJrXucktAZ:fixture.local","auth_events":["$r-hmC1RTS18E_8KILEwyQQ0VzwsEJ4VYepzu5NUlRQE","$E0b47xfTYqzMVO-09hXQbzjnP4Dz3MN6Do0mJ5IsEdg","$pYOkbJuF66fFED18tOS9S3XEzjsAjoKPZxZkYfnlP8M"],"prev_events":["$wJB6bNtjYiehc-GoLEZpCSInOeZ-ZyCdPwnUNLPtq-w"],"content":{"body":"\\u0434\\u043e \\u0437\\u0430\\u043c\\u0435\\u043d\\u044b","msgtype":"m.text"},"depth":10,"hashes":{"sha256":"TQA/R1ABOQDuFL7yiUMqIh+sIRr65VpPwG8cvSsW13s"},"origin_server_ts":1796402985202,"sender":"@alice:fixture.local","type":"m.room.message"}	3
$ld68qtMY3chkfFBqpZb8uXHQsrc-fY_wWWUXE-ceRZw	!ld68qtMY3chkfFBqpZb8uXHQsrc-fY_wWWUXE-ceRZw	{"device_id":"ALICEDEV"}	{"signatures":{"fixture.local":{"ed25519:a_tHGh":"eVZMl2mPOYElEFQ2QfFICP11WZCzuoqpSLax6IMeOYxkIZifwQ11P6zjr1mwGRZvztMgCgCFziyxPVn/35FQAQ"}},"unsigned":{"age_ts":1796402985239},"auth_events":[],"prev_events":[],"content":{"predecessor":{"room_id":"!oCjqEhptFJrXucktAZ:fixture.local"},"room_version":"12"},"depth":1,"hashes":{"sha256":"nxEeet4Jsnq0pnyoUBn6JGViMQpJhSIxu4lYjNjH9UA"},"origin_server_ts":1796402985239,"sender":"@alice:fixture.local","state_key":"","type":"m.room.create"}	4
$JSzfKIyz69mK7EP0vlPvpaPvwn89icd1kmWgqqtVN2o	!ld68qtMY3chkfFBqpZb8uXHQsrc-fY_wWWUXE-ceRZw	{"device_id":"BOBDEV","txn_id":"u2"}	{"signatures":{"fixture.local":{"ed25519:a_tHGh":"C7wCNUremcuKDbd0jCNLi5p4VKrGxKvU3awyFcIjt3VQbEJ8vPF/BLBWiLs2eRDAhtGAo4cnNw9lGu9YrGgIDg"}},"unsigned":{"age_ts":1796402985733},"room_id":"!ld68qtMY3chkfFBqpZb8uXHQsrc-fY_wWWUXE-ceRZw","auth_events":["$DOHxp3B-7hWqsHXVqsbXUUpbSzulJpVHJRvUFO8BTAE","$9ptxwmcj-AOTMvoZtD1QlXOghjazKcX4ZlYtqPQpXxw"],"prev_events":["$DOHxp3B-7hWqsHXVqsbXUUpbSzulJpVHJRvUFO8BTAE"],"content":{"body":"\\u043f\\u043e\\u0441\\u043b\\u0435 \\u0437\\u0430\\u043c\\u0435\\u043d\\u044b","msgtype":"m.text"},"depth":10,"hashes":{"sha256":"ZxYgie0IoJLcSWz5GCzUfb3iajeuDZYO7lvDn0CzRj0"},"origin_server_ts":1796402985733,"sender":"@bob:fixture.local","type":"m.room.message"}	4
\.


--
-- Data for Name: event_to_state_groups; Type: TABLE DATA; Schema: synapse; Owner: -
--

COPY synapse.event_to_state_groups (event_id, state_group) FROM stdin;
$S3VxTe1IznAHkv6XCRqcgliUdgm3Il76ZMqqi2EyRlU	2
$uAW9ezgSjVjt8ATYnx9DgJKJhBN-kk8OwRzFzsrec5s	3
$ZXoJ8-NFqKEn8ixthU5H42sFTvixuCgVllOSnrXLAQM	4
$vUKDv0j4DyohNAd-iUHps7JuUVV9L-CuEELy1jpcXSI	5
$zj2MJpUOKe91OHgoVHI0iTt3XFX5J-YN5OAhDtg8gH0	6
$eM1qCxQ1QNpw0V2CjkahPieJKRQpUnXPAFoRURO5QpE	7
$7G9krOpnwJ2uzMlxnOcu9sofcxYGnojbUz-4G4j88bc	8
$aoUdJT4hNe-cVVJqz7RvApYjNI3UQ9BM4mRWFkUd8Tc	9
$N8wT1KNYflME7Ag4f_yHcApf8Q-7DlHGhx2eKwhHJGI	10
$lK4yHU6CTwlFf76voKuAw6dCY8L4huSszr3R_pf5YRU	11
$zApj_kxSbmqUL36BpZY4qS6WVr8VdgpZQn5VTvmcVZo	12
$AtZrR-I-21hXEhU9cBR2YThXYI-MQT6EEwRvgz8hx1Q	13
$1ExIibLy8COiFTXsE37Y6_xgHMsj4Q-s1MMjX4aWLLw	13
$JUM0tWP8lzimjzQ4LkK3TsxhvKcIadaLP8SWE5pUBtA	13
$xyw4cXb37b5tBpikFa7jVHlc03twz9cfnxkdrx8eoJI	14
$TFuoe7pSUuj0IksrZ2OoUagOj89vGR5s-FnKk-sMyrw	15
$RrC3JhZjYGwlOSswdlPBsJ7blfs2ejt0vveNm1Z2fNU	15
$C2VDk0i0G_nTXm8Ozv9shVFa8s8uRm8k7-Z0FbOygB8	15
$8UId8TvmVsvOiYalRZ0rrPSI-PMhW9DjKYxPAPJgd-s	15
$23k_uNNlE6qgiwKigBJ934pamlJEZDWfc0dBANm8Z_o	16
$E0b47xfTYqzMVO-09hXQbzjnP4Dz3MN6Do0mJ5IsEdg	18
$pYOkbJuF66fFED18tOS9S3XEzjsAjoKPZxZkYfnlP8M	19
$r-hmC1RTS18E_8KILEwyQQ0VzwsEJ4VYepzu5NUlRQE	20
$nIcsJ6Zk4QXFFIBKNU3ekkDaViKHl3Dl4HT_RjAyuHQ	21
$BMZKBFtuRpqtsbCNg8Cc_GO2z78g1kBfUl7OjGU8xUc	22
$mJDq6hzhdBkQre25kJgHNh8iUpDK4JuQNizrP20r2wI	23
$AxxkSTBW7pO2qTUiE-DZgPn2kQktC94Hr08VorFW_H4	24
$KJDWVCU5dt2dD2I8sxTsRfsiHnIqXi4GV2564QoIVzc	25
$wJB6bNtjYiehc-GoLEZpCSInOeZ-ZyCdPwnUNLPtq-w	26
$lC5-_p0XrElJHgR1nFn099KHuY2yDJLX6ebo4fW4dCo	26
$ld68qtMY3chkfFBqpZb8uXHQsrc-fY_wWWUXE-ceRZw	28
$OJhS9dyNxE-BKwmLiVJMNAom3gMBmcWIMl_XudGz8ss	30
$9ptxwmcj-AOTMvoZtD1QlXOghjazKcX4ZlYtqPQpXxw	31
$zXzQ0NWCM925-Q2Db44QDKPnu9MB5_d41Kt80BvX5lE	32
$hWCh5uxEgcPux0A_o7jrrCqnRIFougJV7PLL9_QFrBw	33
$NMelxC3T_Bzp9XDk6Q3aK0y0y6io6Ircitu21IX5khU	34
$eodcHHrqy-6db0o4h_jeEbSaozOfV9xLJtIkj0hViHs	35
$KO4cqqTAA98EuKk8ubAHlcOKGrM0hg27oRKRGZbxS_w	29
$d72H9G2m7DXJMz2jAcOUG1Pdcw5qG45b3o5EY4WKdXY	36
$VJLwRloxIYwQ-xPUoFMg-2AximNPEc5aTs2NsrN4NI4	38
$DOHxp3B-7hWqsHXVqsbXUUpbSzulJpVHJRvUFO8BTAE	39
$JSzfKIyz69mK7EP0vlPvpaPvwn89icd1kmWgqqtVN2o	39
\.


--
-- Data for Name: events; Type: TABLE DATA; Schema: synapse; Owner: -
--

COPY synapse.events (topological_ordering, event_id, type, room_id, content, unrecognized_keys, processed, outlier, depth, origin_server_ts, received_ts, sender, contains_url, instance_name, stream_ordering, state_key, rejection_reason) FROM stdin;
1	$S3VxTe1IznAHkv6XCRqcgliUdgm3Il76ZMqqi2EyRlU	m.room.create	!S3VxTe1IznAHkv6XCRqcgliUdgm3Il76ZMqqi2EyRlU	\N	\N	t	f	1	1796402983632	1796402983691	@alice:fixture.local	f	master	2		\N
2	$uAW9ezgSjVjt8ATYnx9DgJKJhBN-kk8OwRzFzsrec5s	m.room.member	!S3VxTe1IznAHkv6XCRqcgliUdgm3Il76ZMqqi2EyRlU	\N	\N	t	f	2	1796402983740	1796402983772	@alice:fixture.local	f	master	3	@alice:fixture.local	\N
3	$ZXoJ8-NFqKEn8ixthU5H42sFTvixuCgVllOSnrXLAQM	m.room.power_levels	!S3VxTe1IznAHkv6XCRqcgliUdgm3Il76ZMqqi2EyRlU	\N	\N	t	f	3	1796402983817	1796402983881	@alice:fixture.local	f	master	4		\N
4	$vUKDv0j4DyohNAd-iUHps7JuUVV9L-CuEELy1jpcXSI	m.room.join_rules	!S3VxTe1IznAHkv6XCRqcgliUdgm3Il76ZMqqi2EyRlU	\N	\N	t	f	4	1796402983825	1796402983881	@alice:fixture.local	f	master	5		\N
5	$zj2MJpUOKe91OHgoVHI0iTt3XFX5J-YN5OAhDtg8gH0	m.room.history_visibility	!S3VxTe1IznAHkv6XCRqcgliUdgm3Il76ZMqqi2EyRlU	\N	\N	t	f	5	1796402983826	1796402983881	@alice:fixture.local	f	master	6		\N
6	$eM1qCxQ1QNpw0V2CjkahPieJKRQpUnXPAFoRURO5QpE	m.room.guest_access	!S3VxTe1IznAHkv6XCRqcgliUdgm3Il76ZMqqi2EyRlU	\N	\N	t	f	6	1796402983826	1796402983881	@alice:fixture.local	f	master	7		\N
7	$7G9krOpnwJ2uzMlxnOcu9sofcxYGnojbUz-4G4j88bc	m.room.name	!S3VxTe1IznAHkv6XCRqcgliUdgm3Il76ZMqqi2EyRlU	\N	\N	t	f	7	1796402983826	1796402983881	@alice:fixture.local	f	master	8		\N
8	$aoUdJT4hNe-cVVJqz7RvApYjNI3UQ9BM4mRWFkUd8Tc	m.room.topic	!S3VxTe1IznAHkv6XCRqcgliUdgm3Il76ZMqqi2EyRlU	\N	\N	t	f	8	1796402983827	1796402983881	@alice:fixture.local	f	master	9		\N
9	$N8wT1KNYflME7Ag4f_yHcApf8Q-7DlHGhx2eKwhHJGI	m.room.member	!S3VxTe1IznAHkv6XCRqcgliUdgm3Il76ZMqqi2EyRlU	\N	\N	t	f	9	1796402983928	1796402983954	@alice:fixture.local	f	master	10	@bob:fixture.local	\N
10	$lK4yHU6CTwlFf76voKuAw6dCY8L4huSszr3R_pf5YRU	m.room.member	!S3VxTe1IznAHkv6XCRqcgliUdgm3Il76ZMqqi2EyRlU	\N	\N	t	f	10	1796402984002	1796402984035	@alice:fixture.local	f	master	11	@carol:fixture.local	\N
11	$zApj_kxSbmqUL36BpZY4qS6WVr8VdgpZQn5VTvmcVZo	m.room.member	!S3VxTe1IznAHkv6XCRqcgliUdgm3Il76ZMqqi2EyRlU	\N	\N	t	f	11	1796402984111	1796402984132	@bob:fixture.local	f	master	12	@bob:fixture.local	\N
12	$AtZrR-I-21hXEhU9cBR2YThXYI-MQT6EEwRvgz8hx1Q	m.room.member	!S3VxTe1IznAHkv6XCRqcgliUdgm3Il76ZMqqi2EyRlU	\N	\N	t	f	12	1796402984182	1796402984194	@carol:fixture.local	f	master	13	@carol:fixture.local	\N
13	$1ExIibLy8COiFTXsE37Y6_xgHMsj4Q-s1MMjX4aWLLw	m.room.message	!S3VxTe1IznAHkv6XCRqcgliUdgm3Il76ZMqqi2EyRlU	\N	\N	t	f	13	1796402984234	1796402984285	@alice:fixture.local	f	master	14	\N	\N
14	$JUM0tWP8lzimjzQ4LkK3TsxhvKcIadaLP8SWE5pUBtA	m.room.message	!S3VxTe1IznAHkv6XCRqcgliUdgm3Il76ZMqqi2EyRlU	\N	\N	t	f	14	1796402984323	1796402984370	@bob:fixture.local	f	master	15	\N	\N
15	$xyw4cXb37b5tBpikFa7jVHlc03twz9cfnxkdrx8eoJI	m.room.power_levels	!S3VxTe1IznAHkv6XCRqcgliUdgm3Il76ZMqqi2EyRlU	\N	\N	t	f	15	1796402984407	1796402984440	@alice:fixture.local	f	master	16		\N
16	$TFuoe7pSUuj0IksrZ2OoUagOj89vGR5s-FnKk-sMyrw	m.room.topic	!S3VxTe1IznAHkv6XCRqcgliUdgm3Il76ZMqqi2EyRlU	\N	\N	t	f	16	1796402984486	1796402984510	@carol:fixture.local	f	master	17		\N
17	$RrC3JhZjYGwlOSswdlPBsJ7blfs2ejt0vveNm1Z2fNU	m.room.message	!S3VxTe1IznAHkv6XCRqcgliUdgm3Il76ZMqqi2EyRlU	\N	\N	t	f	17	1796402984549	1796402984593	@carol:fixture.local	f	master	18	\N	\N
18	$C2VDk0i0G_nTXm8Ozv9shVFa8s8uRm8k7-Z0FbOygB8	m.room.redaction	!S3VxTe1IznAHkv6XCRqcgliUdgm3Il76ZMqqi2EyRlU	\N	\N	t	f	18	1796402984626	1796402984639	@bob:fixture.local	f	master	19	\N	\N
19	$8UId8TvmVsvOiYalRZ0rrPSI-PMhW9DjKYxPAPJgd-s	m.room.message	!S3VxTe1IznAHkv6XCRqcgliUdgm3Il76ZMqqi2EyRlU	\N	\N	t	f	19	1796402984681	1796402984701	@carol:fixture.local	f	master	20	\N	\N
20	$23k_uNNlE6qgiwKigBJ934pamlJEZDWfc0dBANm8Z_o	m.room.member	!S3VxTe1IznAHkv6XCRqcgliUdgm3Il76ZMqqi2EyRlU	\N	\N	t	f	20	1796402984728	1796402984756	@alice:fixture.local	f	master	21	@dave:fixture.local	\N
1	$E0b47xfTYqzMVO-09hXQbzjnP4Dz3MN6Do0mJ5IsEdg	m.room.create	!oCjqEhptFJrXucktAZ:fixture.local	\N	\N	t	f	1	1796402984803	1796402984824	@alice:fixture.local	f	master	22		\N
2	$pYOkbJuF66fFED18tOS9S3XEzjsAjoKPZxZkYfnlP8M	m.room.member	!oCjqEhptFJrXucktAZ:fixture.local	\N	\N	t	f	2	1796402984885	1796402984907	@alice:fixture.local	f	master	23	@alice:fixture.local	\N
3	$r-hmC1RTS18E_8KILEwyQQ0VzwsEJ4VYepzu5NUlRQE	m.room.power_levels	!oCjqEhptFJrXucktAZ:fixture.local	\N	\N	t	f	3	1796402984968	1796402985010	@alice:fixture.local	f	master	24		\N
4	$nIcsJ6Zk4QXFFIBKNU3ekkDaViKHl3Dl4HT_RjAyuHQ	m.room.join_rules	!oCjqEhptFJrXucktAZ:fixture.local	\N	\N	t	f	4	1796402984979	1796402985010	@alice:fixture.local	f	master	25		\N
5	$BMZKBFtuRpqtsbCNg8Cc_GO2z78g1kBfUl7OjGU8xUc	m.room.history_visibility	!oCjqEhptFJrXucktAZ:fixture.local	\N	\N	t	f	5	1796402984980	1796402985010	@alice:fixture.local	f	master	26		\N
6	$mJDq6hzhdBkQre25kJgHNh8iUpDK4JuQNizrP20r2wI	m.room.guest_access	!oCjqEhptFJrXucktAZ:fixture.local	\N	\N	t	f	6	1796402984981	1796402985010	@alice:fixture.local	f	master	27		\N
7	$AxxkSTBW7pO2qTUiE-DZgPn2kQktC94Hr08VorFW_H4	m.room.name	!oCjqEhptFJrXucktAZ:fixture.local	\N	\N	t	f	7	1796402984981	1796402985010	@alice:fixture.local	f	master	28		\N
8	$KJDWVCU5dt2dD2I8sxTsRfsiHnIqXi4GV2564QoIVzc	m.room.member	!oCjqEhptFJrXucktAZ:fixture.local	\N	\N	t	f	8	1796402985037	1796402985090	@alice:fixture.local	f	master	29	@bob:fixture.local	\N
9	$wJB6bNtjYiehc-GoLEZpCSInOeZ-ZyCdPwnUNLPtq-w	m.room.member	!oCjqEhptFJrXucktAZ:fixture.local	\N	\N	t	f	9	1796402985129	1796402985146	@bob:fixture.local	f	master	30	@bob:fixture.local	\N
10	$lC5-_p0XrElJHgR1nFn099KHuY2yDJLX6ebo4fW4dCo	m.room.message	!oCjqEhptFJrXucktAZ:fixture.local	\N	\N	t	f	10	1796402985202	1796402985220	@alice:fixture.local	f	master	31	\N	\N
1	$ld68qtMY3chkfFBqpZb8uXHQsrc-fY_wWWUXE-ceRZw	m.room.create	!ld68qtMY3chkfFBqpZb8uXHQsrc-fY_wWWUXE-ceRZw	\N	\N	t	f	1	1796402985239	1796402985278	@alice:fixture.local	f	master	32		\N
2	$OJhS9dyNxE-BKwmLiVJMNAom3gMBmcWIMl_XudGz8ss	m.room.member	!ld68qtMY3chkfFBqpZb8uXHQsrc-fY_wWWUXE-ceRZw	\N	\N	t	f	2	1796402985300	1796402985314	@alice:fixture.local	f	master	33	@alice:fixture.local	\N
3	$9ptxwmcj-AOTMvoZtD1QlXOghjazKcX4ZlYtqPQpXxw	m.room.power_levels	!ld68qtMY3chkfFBqpZb8uXHQsrc-fY_wWWUXE-ceRZw	\N	\N	t	f	3	1796402985338	1796402985403	@alice:fixture.local	f	master	34		\N
4	$zXzQ0NWCM925-Q2Db44QDKPnu9MB5_d41Kt80BvX5lE	m.room.guest_access	!ld68qtMY3chkfFBqpZb8uXHQsrc-fY_wWWUXE-ceRZw	\N	\N	t	f	4	1796402985376	1796402985403	@alice:fixture.local	f	master	35		\N
5	$hWCh5uxEgcPux0A_o7jrrCqnRIFougJV7PLL9_QFrBw	m.room.history_visibility	!ld68qtMY3chkfFBqpZb8uXHQsrc-fY_wWWUXE-ceRZw	\N	\N	t	f	5	1796402985377	1796402985403	@alice:fixture.local	f	master	36		\N
6	$NMelxC3T_Bzp9XDk6Q3aK0y0y6io6Ircitu21IX5khU	m.room.join_rules	!ld68qtMY3chkfFBqpZb8uXHQsrc-fY_wWWUXE-ceRZw	\N	\N	t	f	6	1796402985377	1796402985403	@alice:fixture.local	f	master	37		\N
7	$eodcHHrqy-6db0o4h_jeEbSaozOfV9xLJtIkj0hViHs	m.room.name	!ld68qtMY3chkfFBqpZb8uXHQsrc-fY_wWWUXE-ceRZw	\N	\N	t	f	7	1796402985378	1796402985403	@alice:fixture.local	f	master	38		\N
12	$d72H9G2m7DXJMz2jAcOUG1Pdcw5qG45b3o5EY4WKdXY	m.room.power_levels	!oCjqEhptFJrXucktAZ:fixture.local	\N	\N	t	f	12	1796402985510	1796402985539	@alice:fixture.local	f	master	40		\N
11	$KO4cqqTAA98EuKk8ubAHlcOKGrM0hg27oRKRGZbxS_w	m.room.tombstone	!oCjqEhptFJrXucktAZ:fixture.local	\N	\N	t	f	11	1796402985248	1796402985445	@alice:fixture.local	f	master	39		\N
8	$VJLwRloxIYwQ-xPUoFMg-2AximNPEc5aTs2NsrN4NI4	m.room.member	!ld68qtMY3chkfFBqpZb8uXHQsrc-fY_wWWUXE-ceRZw	\N	\N	t	f	8	1796402985613	1796402985639	@alice:fixture.local	f	master	41	@bob:fixture.local	\N
9	$DOHxp3B-7hWqsHXVqsbXUUpbSzulJpVHJRvUFO8BTAE	m.room.member	!ld68qtMY3chkfFBqpZb8uXHQsrc-fY_wWWUXE-ceRZw	\N	\N	t	f	9	1796402985686	1796402985703	@bob:fixture.local	f	master	42	@bob:fixture.local	\N
10	$JSzfKIyz69mK7EP0vlPvpaPvwn89icd1kmWgqqtVN2o	m.room.message	!ld68qtMY3chkfFBqpZb8uXHQsrc-fY_wWWUXE-ceRZw	\N	\N	t	f	10	1796402985733	1796402985752	@bob:fixture.local	f	master	43	\N	\N
\.


--
-- Data for Name: local_media_repository; Type: TABLE DATA; Schema: synapse; Owner: -
--

COPY synapse.local_media_repository (media_id, media_type, media_length, created_ts, upload_name, user_id, quarantined_by, url_cache, last_access_ts, safe_from_quarantine, authenticated, sha256) FROM stdin;
\.


--
-- Data for Name: profiles; Type: TABLE DATA; Schema: synapse; Owner: -
--

COPY synapse.profiles (user_id, displayname, avatar_url, full_user_id, fields) FROM stdin;
alice	alice	\N	@alice:fixture.local	\N
bob	bob	\N	@bob:fixture.local	\N
carol	carol	\N	@carol:fixture.local	\N
dave	dave	\N	@dave:fixture.local	\N
\.


--
-- Data for Name: push_rules; Type: TABLE DATA; Schema: synapse; Owner: -
--

COPY synapse.push_rules (id, user_name, rule_id, priority_class, priority, conditions, actions) FROM stdin;
\.


--
-- Data for Name: push_rules_enable; Type: TABLE DATA; Schema: synapse; Owner: -
--

COPY synapse.push_rules_enable (id, user_name, rule_id, enabled) FROM stdin;
\.


--
-- Data for Name: pushers; Type: TABLE DATA; Schema: synapse; Owner: -
--

COPY synapse.pushers (id, user_name, access_token, profile_tag, kind, app_id, app_display_name, device_display_name, pushkey, ts, lang, data, last_stream_ordering, last_success, failing_since, enabled, device_id, instance_name) FROM stdin;
\.


--
-- Data for Name: receipts_linearized; Type: TABLE DATA; Schema: synapse; Owner: -
--

COPY synapse.receipts_linearized (stream_id, room_id, receipt_type, user_id, event_id, data, instance_name, event_stream_ordering, thread_id) FROM stdin;
\.


--
-- Data for Name: redactions; Type: TABLE DATA; Schema: synapse; Owner: -
--

COPY synapse.redactions (event_id, redacts, have_censored, received_ts, recheck) FROM stdin;
$C2VDk0i0G_nTXm8Ozv9shVFa8s8uRm8k7-Z0FbOygB8	$RrC3JhZjYGwlOSswdlPBsJ7blfs2ejt0vveNm1Z2fNU	f	1796402984647	f
\.


--
-- Data for Name: refresh_tokens; Type: TABLE DATA; Schema: synapse; Owner: -
--

COPY synapse.refresh_tokens (id, user_id, device_id, token, next_token_id, expiry_ts, ultimate_session_expiry_ts) FROM stdin;
\.


--
-- Data for Name: rejections; Type: TABLE DATA; Schema: synapse; Owner: -
--

COPY synapse.rejections (event_id, reason, last_check) FROM stdin;
\.


--
-- Data for Name: room_account_data; Type: TABLE DATA; Schema: synapse; Owner: -
--

COPY synapse.room_account_data (user_id, room_id, account_data_type, stream_id, content, instance_name) FROM stdin;
\.


--
-- Data for Name: room_aliases; Type: TABLE DATA; Schema: synapse; Owner: -
--

COPY synapse.room_aliases (room_alias, room_id, creator) FROM stdin;
#v12:fixture.local	!S3VxTe1IznAHkv6XCRqcgliUdgm3Il76ZMqqi2EyRlU	@alice:fixture.local
\.


--
-- Data for Name: room_memberships; Type: TABLE DATA; Schema: synapse; Owner: -
--

COPY synapse.room_memberships (event_id, user_id, sender, room_id, membership, forgotten, display_name, avatar_url, event_stream_ordering, participant) FROM stdin;
$N8wT1KNYflME7Ag4f_yHcApf8Q-7DlHGhx2eKwhHJGI	@bob:fixture.local	@alice:fixture.local	!S3VxTe1IznAHkv6XCRqcgliUdgm3Il76ZMqqi2EyRlU	invite	0	bob	\N	10	f
$lK4yHU6CTwlFf76voKuAw6dCY8L4huSszr3R_pf5YRU	@carol:fixture.local	@alice:fixture.local	!S3VxTe1IznAHkv6XCRqcgliUdgm3Il76ZMqqi2EyRlU	invite	0	carol	\N	11	f
$uAW9ezgSjVjt8ATYnx9DgJKJhBN-kk8OwRzFzsrec5s	@alice:fixture.local	@alice:fixture.local	!S3VxTe1IznAHkv6XCRqcgliUdgm3Il76ZMqqi2EyRlU	join	0	alice	\N	3	t
$zApj_kxSbmqUL36BpZY4qS6WVr8VdgpZQn5VTvmcVZo	@bob:fixture.local	@bob:fixture.local	!S3VxTe1IznAHkv6XCRqcgliUdgm3Il76ZMqqi2EyRlU	join	0	bob	\N	12	t
$AtZrR-I-21hXEhU9cBR2YThXYI-MQT6EEwRvgz8hx1Q	@carol:fixture.local	@carol:fixture.local	!S3VxTe1IznAHkv6XCRqcgliUdgm3Il76ZMqqi2EyRlU	join	0	carol	\N	13	t
$23k_uNNlE6qgiwKigBJ934pamlJEZDWfc0dBANm8Z_o	@dave:fixture.local	@alice:fixture.local	!S3VxTe1IznAHkv6XCRqcgliUdgm3Il76ZMqqi2EyRlU	invite	0	dave	\N	21	f
$KJDWVCU5dt2dD2I8sxTsRfsiHnIqXi4GV2564QoIVzc	@bob:fixture.local	@alice:fixture.local	!oCjqEhptFJrXucktAZ:fixture.local	invite	0	bob	\N	29	f
$wJB6bNtjYiehc-GoLEZpCSInOeZ-ZyCdPwnUNLPtq-w	@bob:fixture.local	@bob:fixture.local	!oCjqEhptFJrXucktAZ:fixture.local	join	0	bob	\N	30	f
$pYOkbJuF66fFED18tOS9S3XEzjsAjoKPZxZkYfnlP8M	@alice:fixture.local	@alice:fixture.local	!oCjqEhptFJrXucktAZ:fixture.local	join	0	alice	\N	23	t
$OJhS9dyNxE-BKwmLiVJMNAom3gMBmcWIMl_XudGz8ss	@alice:fixture.local	@alice:fixture.local	!ld68qtMY3chkfFBqpZb8uXHQsrc-fY_wWWUXE-ceRZw	join	0	alice	\N	33	f
$VJLwRloxIYwQ-xPUoFMg-2AximNPEc5aTs2NsrN4NI4	@bob:fixture.local	@alice:fixture.local	!ld68qtMY3chkfFBqpZb8uXHQsrc-fY_wWWUXE-ceRZw	invite	0	bob	\N	41	f
$DOHxp3B-7hWqsHXVqsbXUUpbSzulJpVHJRvUFO8BTAE	@bob:fixture.local	@bob:fixture.local	!ld68qtMY3chkfFBqpZb8uXHQsrc-fY_wWWUXE-ceRZw	join	0	bob	\N	42	t
\.


--
-- Data for Name: room_tags; Type: TABLE DATA; Schema: synapse; Owner: -
--

COPY synapse.room_tags (user_id, room_id, tag, content) FROM stdin;
\.


--
-- Data for Name: rooms; Type: TABLE DATA; Schema: synapse; Owner: -
--

COPY synapse.rooms (room_id, is_public, creator, room_version, has_auth_chain_index) FROM stdin;
!S3VxTe1IznAHkv6XCRqcgliUdgm3Il76ZMqqi2EyRlU	f	@alice:fixture.local	12	t
!oCjqEhptFJrXucktAZ:fixture.local	f	@alice:fixture.local	11	t
!ld68qtMY3chkfFBqpZb8uXHQsrc-fY_wWWUXE-ceRZw	f	@alice:fixture.local	12	t
\.


--
-- Data for Name: state_group_edges; Type: TABLE DATA; Schema: synapse; Owner: -
--

COPY synapse.state_group_edges (state_group, prev_state_group) FROM stdin;
2	1
3	2
4	3
5	4
6	5
7	6
8	7
9	8
10	9
11	10
12	11
13	12
14	13
15	14
16	15
18	17
19	18
20	19
21	20
22	21
23	22
24	23
25	24
26	25
28	27
29	26
30	28
31	30
32	31
33	32
34	33
35	34
36	29
37	35
38	35
39	38
\.


--
-- Data for Name: state_groups; Type: TABLE DATA; Schema: synapse; Owner: -
--

COPY synapse.state_groups (id, room_id, event_id) FROM stdin;
1	!S3VxTe1IznAHkv6XCRqcgliUdgm3Il76ZMqqi2EyRlU	$S3VxTe1IznAHkv6XCRqcgliUdgm3Il76ZMqqi2EyRlU
2	!S3VxTe1IznAHkv6XCRqcgliUdgm3Il76ZMqqi2EyRlU	$S3VxTe1IznAHkv6XCRqcgliUdgm3Il76ZMqqi2EyRlU
3	!S3VxTe1IznAHkv6XCRqcgliUdgm3Il76ZMqqi2EyRlU	$uAW9ezgSjVjt8ATYnx9DgJKJhBN-kk8OwRzFzsrec5s
4	!S3VxTe1IznAHkv6XCRqcgliUdgm3Il76ZMqqi2EyRlU	$ZXoJ8-NFqKEn8ixthU5H42sFTvixuCgVllOSnrXLAQM
5	!S3VxTe1IznAHkv6XCRqcgliUdgm3Il76ZMqqi2EyRlU	$vUKDv0j4DyohNAd-iUHps7JuUVV9L-CuEELy1jpcXSI
6	!S3VxTe1IznAHkv6XCRqcgliUdgm3Il76ZMqqi2EyRlU	$zj2MJpUOKe91OHgoVHI0iTt3XFX5J-YN5OAhDtg8gH0
7	!S3VxTe1IznAHkv6XCRqcgliUdgm3Il76ZMqqi2EyRlU	$eM1qCxQ1QNpw0V2CjkahPieJKRQpUnXPAFoRURO5QpE
8	!S3VxTe1IznAHkv6XCRqcgliUdgm3Il76ZMqqi2EyRlU	$7G9krOpnwJ2uzMlxnOcu9sofcxYGnojbUz-4G4j88bc
9	!S3VxTe1IznAHkv6XCRqcgliUdgm3Il76ZMqqi2EyRlU	$aoUdJT4hNe-cVVJqz7RvApYjNI3UQ9BM4mRWFkUd8Tc
10	!S3VxTe1IznAHkv6XCRqcgliUdgm3Il76ZMqqi2EyRlU	$N8wT1KNYflME7Ag4f_yHcApf8Q-7DlHGhx2eKwhHJGI
11	!S3VxTe1IznAHkv6XCRqcgliUdgm3Il76ZMqqi2EyRlU	$lK4yHU6CTwlFf76voKuAw6dCY8L4huSszr3R_pf5YRU
12	!S3VxTe1IznAHkv6XCRqcgliUdgm3Il76ZMqqi2EyRlU	$zApj_kxSbmqUL36BpZY4qS6WVr8VdgpZQn5VTvmcVZo
13	!S3VxTe1IznAHkv6XCRqcgliUdgm3Il76ZMqqi2EyRlU	$AtZrR-I-21hXEhU9cBR2YThXYI-MQT6EEwRvgz8hx1Q
14	!S3VxTe1IznAHkv6XCRqcgliUdgm3Il76ZMqqi2EyRlU	$xyw4cXb37b5tBpikFa7jVHlc03twz9cfnxkdrx8eoJI
15	!S3VxTe1IznAHkv6XCRqcgliUdgm3Il76ZMqqi2EyRlU	$TFuoe7pSUuj0IksrZ2OoUagOj89vGR5s-FnKk-sMyrw
16	!S3VxTe1IznAHkv6XCRqcgliUdgm3Il76ZMqqi2EyRlU	$23k_uNNlE6qgiwKigBJ934pamlJEZDWfc0dBANm8Z_o
17	!oCjqEhptFJrXucktAZ:fixture.local	$E0b47xfTYqzMVO-09hXQbzjnP4Dz3MN6Do0mJ5IsEdg
18	!oCjqEhptFJrXucktAZ:fixture.local	$E0b47xfTYqzMVO-09hXQbzjnP4Dz3MN6Do0mJ5IsEdg
19	!oCjqEhptFJrXucktAZ:fixture.local	$pYOkbJuF66fFED18tOS9S3XEzjsAjoKPZxZkYfnlP8M
20	!oCjqEhptFJrXucktAZ:fixture.local	$r-hmC1RTS18E_8KILEwyQQ0VzwsEJ4VYepzu5NUlRQE
21	!oCjqEhptFJrXucktAZ:fixture.local	$nIcsJ6Zk4QXFFIBKNU3ekkDaViKHl3Dl4HT_RjAyuHQ
22	!oCjqEhptFJrXucktAZ:fixture.local	$BMZKBFtuRpqtsbCNg8Cc_GO2z78g1kBfUl7OjGU8xUc
23	!oCjqEhptFJrXucktAZ:fixture.local	$mJDq6hzhdBkQre25kJgHNh8iUpDK4JuQNizrP20r2wI
24	!oCjqEhptFJrXucktAZ:fixture.local	$AxxkSTBW7pO2qTUiE-DZgPn2kQktC94Hr08VorFW_H4
25	!oCjqEhptFJrXucktAZ:fixture.local	$KJDWVCU5dt2dD2I8sxTsRfsiHnIqXi4GV2564QoIVzc
26	!oCjqEhptFJrXucktAZ:fixture.local	$wJB6bNtjYiehc-GoLEZpCSInOeZ-ZyCdPwnUNLPtq-w
27	!ld68qtMY3chkfFBqpZb8uXHQsrc-fY_wWWUXE-ceRZw	$ld68qtMY3chkfFBqpZb8uXHQsrc-fY_wWWUXE-ceRZw
28	!ld68qtMY3chkfFBqpZb8uXHQsrc-fY_wWWUXE-ceRZw	$ld68qtMY3chkfFBqpZb8uXHQsrc-fY_wWWUXE-ceRZw
29	!oCjqEhptFJrXucktAZ:fixture.local	$KO4cqqTAA98EuKk8ubAHlcOKGrM0hg27oRKRGZbxS_w
30	!ld68qtMY3chkfFBqpZb8uXHQsrc-fY_wWWUXE-ceRZw	$OJhS9dyNxE-BKwmLiVJMNAom3gMBmcWIMl_XudGz8ss
31	!ld68qtMY3chkfFBqpZb8uXHQsrc-fY_wWWUXE-ceRZw	$9ptxwmcj-AOTMvoZtD1QlXOghjazKcX4ZlYtqPQpXxw
32	!ld68qtMY3chkfFBqpZb8uXHQsrc-fY_wWWUXE-ceRZw	$zXzQ0NWCM925-Q2Db44QDKPnu9MB5_d41Kt80BvX5lE
33	!ld68qtMY3chkfFBqpZb8uXHQsrc-fY_wWWUXE-ceRZw	$hWCh5uxEgcPux0A_o7jrrCqnRIFougJV7PLL9_QFrBw
34	!ld68qtMY3chkfFBqpZb8uXHQsrc-fY_wWWUXE-ceRZw	$NMelxC3T_Bzp9XDk6Q3aK0y0y6io6Ircitu21IX5khU
35	!ld68qtMY3chkfFBqpZb8uXHQsrc-fY_wWWUXE-ceRZw	$eodcHHrqy-6db0o4h_jeEbSaozOfV9xLJtIkj0hViHs
36	!oCjqEhptFJrXucktAZ:fixture.local	$d72H9G2m7DXJMz2jAcOUG1Pdcw5qG45b3o5EY4WKdXY
37	!ld68qtMY3chkfFBqpZb8uXHQsrc-fY_wWWUXE-ceRZw	$KSLVxzx4FZY4ELMdFmspGFF4QLUVCfrHX2n0B0pDaa8
38	!ld68qtMY3chkfFBqpZb8uXHQsrc-fY_wWWUXE-ceRZw	$VJLwRloxIYwQ-xPUoFMg-2AximNPEc5aTs2NsrN4NI4
39	!ld68qtMY3chkfFBqpZb8uXHQsrc-fY_wWWUXE-ceRZw	$DOHxp3B-7hWqsHXVqsbXUUpbSzulJpVHJRvUFO8BTAE
\.


--
-- Data for Name: state_groups_state; Type: TABLE DATA; Schema: synapse; Owner: -
--

COPY synapse.state_groups_state (state_group, room_id, type, state_key, event_id) FROM stdin;
2	!S3VxTe1IznAHkv6XCRqcgliUdgm3Il76ZMqqi2EyRlU	m.room.create		$S3VxTe1IznAHkv6XCRqcgliUdgm3Il76ZMqqi2EyRlU
3	!S3VxTe1IznAHkv6XCRqcgliUdgm3Il76ZMqqi2EyRlU	m.room.member	@alice:fixture.local	$uAW9ezgSjVjt8ATYnx9DgJKJhBN-kk8OwRzFzsrec5s
4	!S3VxTe1IznAHkv6XCRqcgliUdgm3Il76ZMqqi2EyRlU	m.room.power_levels		$ZXoJ8-NFqKEn8ixthU5H42sFTvixuCgVllOSnrXLAQM
5	!S3VxTe1IznAHkv6XCRqcgliUdgm3Il76ZMqqi2EyRlU	m.room.join_rules		$vUKDv0j4DyohNAd-iUHps7JuUVV9L-CuEELy1jpcXSI
6	!S3VxTe1IznAHkv6XCRqcgliUdgm3Il76ZMqqi2EyRlU	m.room.history_visibility		$zj2MJpUOKe91OHgoVHI0iTt3XFX5J-YN5OAhDtg8gH0
7	!S3VxTe1IznAHkv6XCRqcgliUdgm3Il76ZMqqi2EyRlU	m.room.guest_access		$eM1qCxQ1QNpw0V2CjkahPieJKRQpUnXPAFoRURO5QpE
8	!S3VxTe1IznAHkv6XCRqcgliUdgm3Il76ZMqqi2EyRlU	m.room.name		$7G9krOpnwJ2uzMlxnOcu9sofcxYGnojbUz-4G4j88bc
9	!S3VxTe1IznAHkv6XCRqcgliUdgm3Il76ZMqqi2EyRlU	m.room.topic		$aoUdJT4hNe-cVVJqz7RvApYjNI3UQ9BM4mRWFkUd8Tc
10	!S3VxTe1IznAHkv6XCRqcgliUdgm3Il76ZMqqi2EyRlU	m.room.member	@bob:fixture.local	$N8wT1KNYflME7Ag4f_yHcApf8Q-7DlHGhx2eKwhHJGI
11	!S3VxTe1IznAHkv6XCRqcgliUdgm3Il76ZMqqi2EyRlU	m.room.member	@carol:fixture.local	$lK4yHU6CTwlFf76voKuAw6dCY8L4huSszr3R_pf5YRU
12	!S3VxTe1IznAHkv6XCRqcgliUdgm3Il76ZMqqi2EyRlU	m.room.member	@bob:fixture.local	$zApj_kxSbmqUL36BpZY4qS6WVr8VdgpZQn5VTvmcVZo
13	!S3VxTe1IznAHkv6XCRqcgliUdgm3Il76ZMqqi2EyRlU	m.room.member	@carol:fixture.local	$AtZrR-I-21hXEhU9cBR2YThXYI-MQT6EEwRvgz8hx1Q
14	!S3VxTe1IznAHkv6XCRqcgliUdgm3Il76ZMqqi2EyRlU	m.room.power_levels		$xyw4cXb37b5tBpikFa7jVHlc03twz9cfnxkdrx8eoJI
15	!S3VxTe1IznAHkv6XCRqcgliUdgm3Il76ZMqqi2EyRlU	m.room.topic		$TFuoe7pSUuj0IksrZ2OoUagOj89vGR5s-FnKk-sMyrw
16	!S3VxTe1IznAHkv6XCRqcgliUdgm3Il76ZMqqi2EyRlU	m.room.member	@dave:fixture.local	$23k_uNNlE6qgiwKigBJ934pamlJEZDWfc0dBANm8Z_o
18	!oCjqEhptFJrXucktAZ:fixture.local	m.room.create		$E0b47xfTYqzMVO-09hXQbzjnP4Dz3MN6Do0mJ5IsEdg
19	!oCjqEhptFJrXucktAZ:fixture.local	m.room.member	@alice:fixture.local	$pYOkbJuF66fFED18tOS9S3XEzjsAjoKPZxZkYfnlP8M
20	!oCjqEhptFJrXucktAZ:fixture.local	m.room.power_levels		$r-hmC1RTS18E_8KILEwyQQ0VzwsEJ4VYepzu5NUlRQE
21	!oCjqEhptFJrXucktAZ:fixture.local	m.room.join_rules		$nIcsJ6Zk4QXFFIBKNU3ekkDaViKHl3Dl4HT_RjAyuHQ
22	!oCjqEhptFJrXucktAZ:fixture.local	m.room.history_visibility		$BMZKBFtuRpqtsbCNg8Cc_GO2z78g1kBfUl7OjGU8xUc
23	!oCjqEhptFJrXucktAZ:fixture.local	m.room.guest_access		$mJDq6hzhdBkQre25kJgHNh8iUpDK4JuQNizrP20r2wI
24	!oCjqEhptFJrXucktAZ:fixture.local	m.room.name		$AxxkSTBW7pO2qTUiE-DZgPn2kQktC94Hr08VorFW_H4
25	!oCjqEhptFJrXucktAZ:fixture.local	m.room.member	@bob:fixture.local	$KJDWVCU5dt2dD2I8sxTsRfsiHnIqXi4GV2564QoIVzc
26	!oCjqEhptFJrXucktAZ:fixture.local	m.room.member	@bob:fixture.local	$wJB6bNtjYiehc-GoLEZpCSInOeZ-ZyCdPwnUNLPtq-w
28	!ld68qtMY3chkfFBqpZb8uXHQsrc-fY_wWWUXE-ceRZw	m.room.create		$ld68qtMY3chkfFBqpZb8uXHQsrc-fY_wWWUXE-ceRZw
29	!oCjqEhptFJrXucktAZ:fixture.local	m.room.tombstone		$KO4cqqTAA98EuKk8ubAHlcOKGrM0hg27oRKRGZbxS_w
30	!ld68qtMY3chkfFBqpZb8uXHQsrc-fY_wWWUXE-ceRZw	m.room.member	@alice:fixture.local	$OJhS9dyNxE-BKwmLiVJMNAom3gMBmcWIMl_XudGz8ss
31	!ld68qtMY3chkfFBqpZb8uXHQsrc-fY_wWWUXE-ceRZw	m.room.power_levels		$9ptxwmcj-AOTMvoZtD1QlXOghjazKcX4ZlYtqPQpXxw
32	!ld68qtMY3chkfFBqpZb8uXHQsrc-fY_wWWUXE-ceRZw	m.room.guest_access		$zXzQ0NWCM925-Q2Db44QDKPnu9MB5_d41Kt80BvX5lE
33	!ld68qtMY3chkfFBqpZb8uXHQsrc-fY_wWWUXE-ceRZw	m.room.history_visibility		$hWCh5uxEgcPux0A_o7jrrCqnRIFougJV7PLL9_QFrBw
34	!ld68qtMY3chkfFBqpZb8uXHQsrc-fY_wWWUXE-ceRZw	m.room.join_rules		$NMelxC3T_Bzp9XDk6Q3aK0y0y6io6Ircitu21IX5khU
35	!ld68qtMY3chkfFBqpZb8uXHQsrc-fY_wWWUXE-ceRZw	m.room.name		$eodcHHrqy-6db0o4h_jeEbSaozOfV9xLJtIkj0hViHs
36	!oCjqEhptFJrXucktAZ:fixture.local	m.room.power_levels		$d72H9G2m7DXJMz2jAcOUG1Pdcw5qG45b3o5EY4WKdXY
37	!ld68qtMY3chkfFBqpZb8uXHQsrc-fY_wWWUXE-ceRZw	m.room.power_levels		$KSLVxzx4FZY4ELMdFmspGFF4QLUVCfrHX2n0B0pDaa8
38	!ld68qtMY3chkfFBqpZb8uXHQsrc-fY_wWWUXE-ceRZw	m.room.member	@bob:fixture.local	$VJLwRloxIYwQ-xPUoFMg-2AximNPEc5aTs2NsrN4NI4
39	!ld68qtMY3chkfFBqpZb8uXHQsrc-fY_wWWUXE-ceRZw	m.room.member	@bob:fixture.local	$DOHxp3B-7hWqsHXVqsbXUUpbSzulJpVHJRvUFO8BTAE
\.


--
-- Data for Name: user_filters; Type: TABLE DATA; Schema: synapse; Owner: -
--

COPY synapse.user_filters (user_id, filter_id, filter_json, full_user_id) FROM stdin;
\.


--
-- Data for Name: users; Type: TABLE DATA; Schema: synapse; Owner: -
--

COPY synapse.users (name, password_hash, creation_ts, admin, upgrade_ts, is_guest, appservice_id, consent_version, consent_server_notice_sent, user_type, deactivated, shadow_banned, consent_ts, approved, locked, suspended) FROM stdin;
@alice:fixture.local	$2b$12$tGx0jaIn2PznbcrbvJPT7.T.aEnV1vt6HXgwuQ1TL1QODLXMff/gO	1796402979	0	\N	0	\N	\N	\N	\N	0	f	\N	t	f	f
@bob:fixture.local	$2b$12$8mVHNh.TMUt0IlXsL75jM.1kgq89vK6S2gl7S9AfMVWlDSiontwFW	1796402979	0	\N	0	\N	\N	\N	\N	0	f	\N	t	f	f
@carol:fixture.local	$2b$12$mlBOiebtKDuhxX7PhrFkDuz3oQUHY3WMwT4xQUFJ8qcQiBwOGjY4i	1796402980	0	\N	0	\N	\N	\N	\N	0	f	\N	t	f	f
@dave:fixture.local	$2b$12$LFYstLFnW6WqiXO88GCxVOioRi2ILikWyhMRfrnI6q0mj9DB.qzSq	1796402981	0	\N	0	\N	\N	\N	\N	0	f	\N	t	f	f
\.


--
-- Name: access_tokens access_tokens_pkey; Type: CONSTRAINT; Schema: synapse; Owner: -
--

ALTER TABLE ONLY synapse.access_tokens
    ADD CONSTRAINT access_tokens_pkey PRIMARY KEY (id);


--
-- Name: access_tokens access_tokens_token_key; Type: CONSTRAINT; Schema: synapse; Owner: -
--

ALTER TABLE ONLY synapse.access_tokens
    ADD CONSTRAINT access_tokens_token_key UNIQUE (token);


--
-- Name: account_data account_data_uniqueness; Type: CONSTRAINT; Schema: synapse; Owner: -
--

ALTER TABLE ONLY synapse.account_data
    ADD CONSTRAINT account_data_uniqueness UNIQUE (user_id, account_data_type);


--
-- Name: current_state_events current_state_events_event_id_key; Type: CONSTRAINT; Schema: synapse; Owner: -
--

ALTER TABLE ONLY synapse.current_state_events
    ADD CONSTRAINT current_state_events_event_id_key UNIQUE (event_id);


--
-- Name: current_state_events current_state_events_room_id_type_state_key_key; Type: CONSTRAINT; Schema: synapse; Owner: -
--

ALTER TABLE ONLY synapse.current_state_events
    ADD CONSTRAINT current_state_events_room_id_type_state_key_key UNIQUE (room_id, type, state_key);


--
-- Name: devices device_uniqueness; Type: CONSTRAINT; Schema: synapse; Owner: -
--

ALTER TABLE ONLY synapse.devices
    ADD CONSTRAINT device_uniqueness UNIQUE (user_id, device_id);


--
-- Name: e2e_device_keys_json e2e_device_keys_json_uniqueness; Type: CONSTRAINT; Schema: synapse; Owner: -
--

ALTER TABLE ONLY synapse.e2e_device_keys_json
    ADD CONSTRAINT e2e_device_keys_json_uniqueness UNIQUE (user_id, device_id);


--
-- Name: e2e_fallback_keys_json e2e_fallback_keys_json_uniqueness; Type: CONSTRAINT; Schema: synapse; Owner: -
--

ALTER TABLE ONLY synapse.e2e_fallback_keys_json
    ADD CONSTRAINT e2e_fallback_keys_json_uniqueness UNIQUE (user_id, device_id, algorithm);


--
-- Name: e2e_one_time_keys_json e2e_one_time_keys_json_uniqueness; Type: CONSTRAINT; Schema: synapse; Owner: -
--

ALTER TABLE ONLY synapse.e2e_one_time_keys_json
    ADD CONSTRAINT e2e_one_time_keys_json_uniqueness UNIQUE (user_id, device_id, algorithm, key_id);


--
-- Name: event_json event_json_event_id_key; Type: CONSTRAINT; Schema: synapse; Owner: -
--

ALTER TABLE ONLY synapse.event_json
    ADD CONSTRAINT event_json_event_id_key UNIQUE (event_id);


--
-- Name: event_to_state_groups event_to_state_groups_event_id_key; Type: CONSTRAINT; Schema: synapse; Owner: -
--

ALTER TABLE ONLY synapse.event_to_state_groups
    ADD CONSTRAINT event_to_state_groups_event_id_key UNIQUE (event_id);


--
-- Name: events events_event_id_key; Type: CONSTRAINT; Schema: synapse; Owner: -
--

ALTER TABLE ONLY synapse.events
    ADD CONSTRAINT events_event_id_key UNIQUE (event_id);


--
-- Name: profiles full_user_id_not_null; Type: CHECK CONSTRAINT; Schema: synapse; Owner: -
--

ALTER TABLE synapse.profiles
    ADD CONSTRAINT full_user_id_not_null CHECK ((full_user_id IS NOT NULL)) NOT VALID;


--
-- Name: user_filters full_user_id_not_null; Type: CHECK CONSTRAINT; Schema: synapse; Owner: -
--

ALTER TABLE synapse.user_filters
    ADD CONSTRAINT full_user_id_not_null CHECK ((full_user_id IS NOT NULL)) NOT VALID;


--
-- Name: local_media_repository local_media_repository_media_id_key; Type: CONSTRAINT; Schema: synapse; Owner: -
--

ALTER TABLE ONLY synapse.local_media_repository
    ADD CONSTRAINT local_media_repository_media_id_key UNIQUE (media_id);


--
-- Name: profiles profiles_user_id_key; Type: CONSTRAINT; Schema: synapse; Owner: -
--

ALTER TABLE ONLY synapse.profiles
    ADD CONSTRAINT profiles_user_id_key UNIQUE (user_id);


--
-- Name: push_rules_enable push_rules_enable_pkey; Type: CONSTRAINT; Schema: synapse; Owner: -
--

ALTER TABLE ONLY synapse.push_rules_enable
    ADD CONSTRAINT push_rules_enable_pkey PRIMARY KEY (id);


--
-- Name: push_rules_enable push_rules_enable_user_name_rule_id_key; Type: CONSTRAINT; Schema: synapse; Owner: -
--

ALTER TABLE ONLY synapse.push_rules_enable
    ADD CONSTRAINT push_rules_enable_user_name_rule_id_key UNIQUE (user_name, rule_id);


--
-- Name: push_rules push_rules_pkey; Type: CONSTRAINT; Schema: synapse; Owner: -
--

ALTER TABLE ONLY synapse.push_rules
    ADD CONSTRAINT push_rules_pkey PRIMARY KEY (id);


--
-- Name: push_rules push_rules_user_name_rule_id_key; Type: CONSTRAINT; Schema: synapse; Owner: -
--

ALTER TABLE ONLY synapse.push_rules
    ADD CONSTRAINT push_rules_user_name_rule_id_key UNIQUE (user_name, rule_id);


--
-- Name: pushers pushers2_app_id_pushkey_user_name_key; Type: CONSTRAINT; Schema: synapse; Owner: -
--

ALTER TABLE ONLY synapse.pushers
    ADD CONSTRAINT pushers2_app_id_pushkey_user_name_key UNIQUE (app_id, pushkey, user_name);


--
-- Name: pushers pushers2_pkey; Type: CONSTRAINT; Schema: synapse; Owner: -
--

ALTER TABLE ONLY synapse.pushers
    ADD CONSTRAINT pushers2_pkey PRIMARY KEY (id);


--
-- Name: receipts_linearized receipts_linearized_uniqueness_thread; Type: CONSTRAINT; Schema: synapse; Owner: -
--

ALTER TABLE ONLY synapse.receipts_linearized
    ADD CONSTRAINT receipts_linearized_uniqueness_thread UNIQUE (room_id, receipt_type, user_id, thread_id);


--
-- Name: redactions redactions_event_id_key; Type: CONSTRAINT; Schema: synapse; Owner: -
--

ALTER TABLE ONLY synapse.redactions
    ADD CONSTRAINT redactions_event_id_key UNIQUE (event_id);


--
-- Name: refresh_tokens refresh_tokens_pkey; Type: CONSTRAINT; Schema: synapse; Owner: -
--

ALTER TABLE ONLY synapse.refresh_tokens
    ADD CONSTRAINT refresh_tokens_pkey PRIMARY KEY (id);


--
-- Name: refresh_tokens refresh_tokens_token_key; Type: CONSTRAINT; Schema: synapse; Owner: -
--

ALTER TABLE ONLY synapse.refresh_tokens
    ADD CONSTRAINT refresh_tokens_token_key UNIQUE (token);


--
-- Name: rejections rejections_event_id_key; Type: CONSTRAINT; Schema: synapse; Owner: -
--

ALTER TABLE ONLY synapse.rejections
    ADD CONSTRAINT rejections_event_id_key UNIQUE (event_id);


--
-- Name: room_account_data room_account_data_uniqueness; Type: CONSTRAINT; Schema: synapse; Owner: -
--

ALTER TABLE ONLY synapse.room_account_data
    ADD CONSTRAINT room_account_data_uniqueness UNIQUE (user_id, room_id, account_data_type);


--
-- Name: room_aliases room_aliases_room_alias_key; Type: CONSTRAINT; Schema: synapse; Owner: -
--

ALTER TABLE ONLY synapse.room_aliases
    ADD CONSTRAINT room_aliases_room_alias_key UNIQUE (room_alias);


--
-- Name: room_memberships room_memberships_event_id_key; Type: CONSTRAINT; Schema: synapse; Owner: -
--

ALTER TABLE ONLY synapse.room_memberships
    ADD CONSTRAINT room_memberships_event_id_key UNIQUE (event_id);


--
-- Name: room_tags room_tag_uniqueness; Type: CONSTRAINT; Schema: synapse; Owner: -
--

ALTER TABLE ONLY synapse.room_tags
    ADD CONSTRAINT room_tag_uniqueness UNIQUE (user_id, room_id, tag);


--
-- Name: rooms rooms_pkey; Type: CONSTRAINT; Schema: synapse; Owner: -
--

ALTER TABLE ONLY synapse.rooms
    ADD CONSTRAINT rooms_pkey PRIMARY KEY (room_id);


--
-- Name: state_groups state_groups_pkey; Type: CONSTRAINT; Schema: synapse; Owner: -
--

ALTER TABLE ONLY synapse.state_groups
    ADD CONSTRAINT state_groups_pkey PRIMARY KEY (id);


--
-- Name: users users_name_key; Type: CONSTRAINT; Schema: synapse; Owner: -
--

ALTER TABLE ONLY synapse.users
    ADD CONSTRAINT users_name_key UNIQUE (name);


--
-- Name: access_tokens_device_id; Type: INDEX; Schema: synapse; Owner: -
--

CREATE INDEX access_tokens_device_id ON synapse.access_tokens USING btree (user_id, device_id);


--
-- Name: account_data_stream_id; Type: INDEX; Schema: synapse; Owner: -
--

CREATE INDEX account_data_stream_id ON synapse.account_data USING btree (user_id, stream_id);


--
-- Name: current_state_events_member_index; Type: INDEX; Schema: synapse; Owner: -
--

CREATE INDEX current_state_events_member_index ON synapse.current_state_events USING btree (state_key) WHERE (type = 'm.room.member'::text);


--
-- Name: device_inbox_stream_id_user_id; Type: INDEX; Schema: synapse; Owner: -
--

CREATE INDEX device_inbox_stream_id_user_id ON synapse.device_inbox USING btree (stream_id, user_id);


--
-- Name: device_inbox_user_stream_id; Type: INDEX; Schema: synapse; Owner: -
--

CREATE INDEX device_inbox_user_stream_id ON synapse.device_inbox USING btree (user_id, device_id, stream_id);


--
-- Name: e2e_cross_signing_keys_idx; Type: INDEX; Schema: synapse; Owner: -
--

CREATE UNIQUE INDEX e2e_cross_signing_keys_idx ON synapse.e2e_cross_signing_keys USING btree (user_id, keytype, stream_id);


--
-- Name: e2e_cross_signing_keys_stream_idx; Type: INDEX; Schema: synapse; Owner: -
--

CREATE UNIQUE INDEX e2e_cross_signing_keys_stream_idx ON synapse.e2e_cross_signing_keys USING btree (stream_id);


--
-- Name: e2e_cross_signing_signatures2_idx; Type: INDEX; Schema: synapse; Owner: -
--

CREATE INDEX e2e_cross_signing_signatures2_idx ON synapse.e2e_cross_signing_signatures USING btree (user_id, target_user_id, target_device_id);


--
-- Name: e2e_room_keys_versions_idx; Type: INDEX; Schema: synapse; Owner: -
--

CREATE UNIQUE INDEX e2e_room_keys_versions_idx ON synapse.e2e_room_keys_versions USING btree (user_id, version);


--
-- Name: e2e_room_keys_with_version_idx; Type: INDEX; Schema: synapse; Owner: -
--

CREATE UNIQUE INDEX e2e_room_keys_with_version_idx ON synapse.e2e_room_keys USING btree (user_id, version, room_id, session_id);


--
-- Name: event_contains_url_index; Type: INDEX; Schema: synapse; Owner: -
--

CREATE INDEX event_contains_url_index ON synapse.events USING btree (room_id, topological_ordering, stream_ordering) WHERE ((contains_url = true) AND (outlier = false));


--
-- Name: event_to_state_groups_sg_index; Type: INDEX; Schema: synapse; Owner: -
--

CREATE INDEX event_to_state_groups_sg_index ON synapse.event_to_state_groups USING btree (state_group);


--
-- Name: events_order_room; Type: INDEX; Schema: synapse; Owner: -
--

CREATE INDEX events_order_room ON synapse.events USING btree (room_id, topological_ordering, stream_ordering);


--
-- Name: events_room_stream; Type: INDEX; Schema: synapse; Owner: -
--

CREATE INDEX events_room_stream ON synapse.events USING btree (room_id, stream_ordering);


--
-- Name: events_stream_ordering; Type: INDEX; Schema: synapse; Owner: -
--

CREATE UNIQUE INDEX events_stream_ordering ON synapse.events USING btree (stream_ordering);


--
-- Name: events_ts; Type: INDEX; Schema: synapse; Owner: -
--

CREATE INDEX events_ts ON synapse.events USING btree (origin_server_ts, stream_ordering);


--
-- Name: local_media_repository_url_idx; Type: INDEX; Schema: synapse; Owner: -
--

CREATE INDEX local_media_repository_url_idx ON synapse.local_media_repository USING btree (created_ts) WHERE (url_cache IS NOT NULL);


--
-- Name: public_room_index; Type: INDEX; Schema: synapse; Owner: -
--

CREATE INDEX public_room_index ON synapse.rooms USING btree (is_public);


--
-- Name: push_rules_enable_user_name; Type: INDEX; Schema: synapse; Owner: -
--

CREATE INDEX push_rules_enable_user_name ON synapse.push_rules_enable USING btree (user_name);


--
-- Name: push_rules_user_name; Type: INDEX; Schema: synapse; Owner: -
--

CREATE INDEX push_rules_user_name ON synapse.push_rules USING btree (user_name);


--
-- Name: receipts_linearized_id; Type: INDEX; Schema: synapse; Owner: -
--

CREATE INDEX receipts_linearized_id ON synapse.receipts_linearized USING btree (stream_id);


--
-- Name: receipts_linearized_room_stream; Type: INDEX; Schema: synapse; Owner: -
--

CREATE INDEX receipts_linearized_room_stream ON synapse.receipts_linearized USING btree (room_id, stream_id);


--
-- Name: receipts_linearized_unique_index; Type: INDEX; Schema: synapse; Owner: -
--

CREATE UNIQUE INDEX receipts_linearized_unique_index ON synapse.receipts_linearized USING btree (room_id, receipt_type, user_id) WHERE (thread_id IS NULL);


--
-- Name: receipts_linearized_user; Type: INDEX; Schema: synapse; Owner: -
--

CREATE INDEX receipts_linearized_user ON synapse.receipts_linearized USING btree (user_id);


--
-- Name: redactions_have_censored_ts; Type: INDEX; Schema: synapse; Owner: -
--

CREATE INDEX redactions_have_censored_ts ON synapse.redactions USING btree (received_ts) WHERE (NOT have_censored);


--
-- Name: redactions_redacts; Type: INDEX; Schema: synapse; Owner: -
--

CREATE INDEX redactions_redacts ON synapse.redactions USING btree (redacts);


--
-- Name: refresh_tokens_next_token_id; Type: INDEX; Schema: synapse; Owner: -
--

CREATE INDEX refresh_tokens_next_token_id ON synapse.refresh_tokens USING btree (next_token_id) WHERE (next_token_id IS NOT NULL);


--
-- Name: room_account_data_stream_id; Type: INDEX; Schema: synapse; Owner: -
--

CREATE INDEX room_account_data_stream_id ON synapse.room_account_data USING btree (user_id, stream_id);


--
-- Name: room_aliases_id; Type: INDEX; Schema: synapse; Owner: -
--

CREATE INDEX room_aliases_id ON synapse.room_aliases USING btree (room_id);


--
-- Name: room_memberships_room_id; Type: INDEX; Schema: synapse; Owner: -
--

CREATE INDEX room_memberships_room_id ON synapse.room_memberships USING btree (room_id);


--
-- Name: room_memberships_user_id; Type: INDEX; Schema: synapse; Owner: -
--

CREATE INDEX room_memberships_user_id ON synapse.room_memberships USING btree (user_id);


--
-- Name: room_memberships_user_room_forgotten; Type: INDEX; Schema: synapse; Owner: -
--

CREATE INDEX room_memberships_user_room_forgotten ON synapse.room_memberships USING btree (user_id, room_id) WHERE (forgotten = 1);


--
-- Name: state_group_edges_prev_idx; Type: INDEX; Schema: synapse; Owner: -
--

CREATE INDEX state_group_edges_prev_idx ON synapse.state_group_edges USING btree (prev_state_group);


--
-- Name: state_group_edges_unique_idx; Type: INDEX; Schema: synapse; Owner: -
--

CREATE UNIQUE INDEX state_group_edges_unique_idx ON synapse.state_group_edges USING btree (state_group, prev_state_group);


--
-- Name: state_groups_room_id_idx; Type: INDEX; Schema: synapse; Owner: -
--

CREATE INDEX state_groups_room_id_idx ON synapse.state_groups USING btree (room_id);


--
-- Name: state_groups_state_type_idx; Type: INDEX; Schema: synapse; Owner: -
--

CREATE INDEX state_groups_state_type_idx ON synapse.state_groups_state USING btree (state_group, type, state_key);


--
-- Name: user_filters_unique; Type: INDEX; Schema: synapse; Owner: -
--

CREATE UNIQUE INDEX user_filters_unique ON synapse.user_filters USING btree (user_id, filter_id);


--
-- Name: users_creation_ts; Type: INDEX; Schema: synapse; Owner: -
--

CREATE INDEX users_creation_ts ON synapse.users USING btree (creation_ts);


--
-- Name: users_have_local_media; Type: INDEX; Schema: synapse; Owner: -
--

CREATE INDEX users_have_local_media ON synapse.local_media_repository USING btree (user_id, created_ts);


--
-- Name: current_state_events check_event_stream_ordering; Type: TRIGGER; Schema: synapse; Owner: -
--



--
-- Name: room_memberships check_event_stream_ordering; Type: TRIGGER; Schema: synapse; Owner: -
--



--
-- Name: access_tokens access_tokens_refresh_token_id_fkey; Type: FK CONSTRAINT; Schema: synapse; Owner: -
--

ALTER TABLE ONLY synapse.access_tokens
    ADD CONSTRAINT access_tokens_refresh_token_id_fkey FOREIGN KEY (refresh_token_id) REFERENCES synapse.refresh_tokens(id) ON DELETE CASCADE;


--
-- Name: current_state_events event_stream_ordering_fkey; Type: FK CONSTRAINT; Schema: synapse; Owner: -
--

ALTER TABLE ONLY synapse.current_state_events
    ADD CONSTRAINT event_stream_ordering_fkey FOREIGN KEY (event_stream_ordering) REFERENCES synapse.events(stream_ordering) NOT VALID;


--
-- Name: room_memberships event_stream_ordering_fkey; Type: FK CONSTRAINT; Schema: synapse; Owner: -
--

ALTER TABLE ONLY synapse.room_memberships
    ADD CONSTRAINT event_stream_ordering_fkey FOREIGN KEY (event_stream_ordering) REFERENCES synapse.events(stream_ordering) NOT VALID;


--
-- Name: refresh_tokens refresh_tokens_next_token_id_fkey; Type: FK CONSTRAINT; Schema: synapse; Owner: -
--

ALTER TABLE ONLY synapse.refresh_tokens
    ADD CONSTRAINT refresh_tokens_next_token_id_fkey FOREIGN KEY (next_token_id) REFERENCES synapse.refresh_tokens(id) ON DELETE CASCADE;


--
-- PostgreSQL database dump complete
--


