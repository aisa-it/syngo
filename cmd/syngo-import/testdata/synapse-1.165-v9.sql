-- Фикстура (v9): таблицы живого Synapse v1.165.0.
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
2	@alice:fixture.local	ZTIZBRLEST	syt_YWxpY2U_lOeoHCVGLvDCaYTwsKlB_4GxMaT	\N	\N	1796402787589	\N	f
3	@bob:fixture.local	HXVMFNTUZC	syt_Ym9i_AiuaedeTQyRNmgWvHeHh_4fkS73	\N	\N	1796402787951	\N	f
4	@carol:fixture.local	NHUEWJSZYV	syt_Y2Fyb2w_HpRCOlAbjVKLiCjeyeLt_2CqZAS	\N	\N	1796402788411	\N	f
5	@dave:fixture.local	FWENQKWPTV	syt_ZGF2ZQ_jijwcfBaVDzpwOqABuoq_3hfJrN	\N	\N	1796402788788	\N	f
6	@alice:fixture.local	ALICEDEV	syt_YWxpY2U_YtlXRyPKoPAKwxvERBYZ_0g66K4	\N	\N	1796402789278	\N	t
7	@bob:fixture.local	BOBDEV	syt_Ym9i_lHjDeqBllOpzYSEVmIfI_1p2rur	\N	\N	1796402789739	\N	t
8	@carol:fixture.local	CAROLDEV	syt_Y2Fyb2w_cyvteJOwDtYWYftTdgyx_2KcFl9	\N	\N	1796402790155	\N	t
9	@dave:fixture.local	DAVEDEV	syt_ZGF2ZQ_XtPPJQYnxNTevDlJoJMu_1i8mwu	\N	\N	1796402790673	\N	t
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
$Cw6WopevDdgZFNYo2Yu8xVpH4aVBrK8vFltH3ZD0oh4	!paxDoaRNdDiTpfxgWW:fixture.local	m.room.create		\N	2
$XzY5c8VXZD70VoNsnqrKNrlkY07Ll9z5agRGYxty9u8	!paxDoaRNdDiTpfxgWW:fixture.local	m.room.member	@alice:fixture.local	join	3
$qr9aKqjuSkPWMaj24im7MIN_Qer3mESD_bDmU5gExgo	!paxDoaRNdDiTpfxgWW:fixture.local	m.room.guest_access		\N	7
$8pBH8lPf_-Pxuy8Bfw_YaW0XT2QvaqyPRFMTVrsWKog	!paxDoaRNdDiTpfxgWW:fixture.local	m.room.history_visibility		\N	6
$VgTwtJ9kd9Z6Texdnd-BVbglLwvB5ZPvjUHHd50CSMQ	!paxDoaRNdDiTpfxgWW:fixture.local	m.room.join_rules		\N	5
$KW1oX73dWl-Osdpi2GkvV9TDYoynHFEAcRuI3U4AgyM	!paxDoaRNdDiTpfxgWW:fixture.local	m.room.name		\N	8
$HDtqEByBDy8O7r3MASY8l9MFdBms1HSfxGHQFCqcn1I	!paxDoaRNdDiTpfxgWW:fixture.local	m.room.member	@bob:fixture.local	join	12
$vxCEz0Y7u4iJUFllUNNA_5SkkOXA2j1f2aYLQ_qIbEE	!paxDoaRNdDiTpfxgWW:fixture.local	m.room.member	@carol:fixture.local	join	13
$RFNJ0UsIzUg-9nfqZ_vQrMOBQemCFXB75nOMUj4PPug	!paxDoaRNdDiTpfxgWW:fixture.local	m.room.power_levels		\N	16
$EXnrDvj2-IyoM93roV-47RDtviDU5u1b_uJDPIYyPsw	!paxDoaRNdDiTpfxgWW:fixture.local	m.room.topic		\N	17
$S9puKsQsAcpoQPaJ7Pc2jfHShHNpdSSH_upAvj5x430	!paxDoaRNdDiTpfxgWW:fixture.local	m.room.member	@dave:fixture.local	leave	24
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
@alice:fixture.local	ZTIZBRLEST	\N	\N	\N	\N	f
@bob:fixture.local	HXVMFNTUZC	\N	\N	\N	\N	f
@carol:fixture.local	NHUEWJSZYV	\N	\N	\N	\N	f
@dave:fixture.local	FWENQKWPTV	\N	\N	\N	\N	f
@alice:fixture.local	ALICEDEV	Alice desktop	1796402790685	127.0.0.1	Python-urllib/3.13	f
@bob:fixture.local	BOBDEV	Bob desktop	1796402791178	127.0.0.1	Python-urllib/3.13	f
@carol:fixture.local	CAROLDEV	Carol desktop	1796402791234	127.0.0.1	Python-urllib/3.13	f
@dave:fixture.local	DAVEDEV	Dave desktop	1796402791869	127.0.0.1	Python-urllib/3.13	f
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
$Cw6WopevDdgZFNYo2Yu8xVpH4aVBrK8vFltH3ZD0oh4	!paxDoaRNdDiTpfxgWW:fixture.local	{"device_id":"ALICEDEV"}	{"signatures":{"fixture.local":{"ed25519:a_hgsp":"a7XemwEpzTeXK8sKIdnxh2+1rIcY6NyZlSaweA6tfnv0Udx0t1iTS9abYknb8vvKxEiQgTZiLs8WQIJWKb8pCQ"}},"unsigned":{"age_ts":1796402790692},"room_id":"!paxDoaRNdDiTpfxgWW:fixture.local","auth_events":[],"prev_events":[],"content":{"creator":"@alice:fixture.local","room_version":"9"},"depth":1,"hashes":{"sha256":"klT7Ym1txxDcBxTbnLr9Z1Pm4tw/Y2VXHCneY3hEY1k"},"origin_server_ts":1796402790692,"sender":"@alice:fixture.local","state_key":"","type":"m.room.create"}	3
$XzY5c8VXZD70VoNsnqrKNrlkY07Ll9z5agRGYxty9u8	!paxDoaRNdDiTpfxgWW:fixture.local	{"device_id":"ALICEDEV"}	{"signatures":{"fixture.local":{"ed25519:a_hgsp":"oSh5yqmDiHl/YfVidMcepEpICg4X8YOkR0s86mU4krZb5RpGBpXaCg68OY2AQtHF3LTneSb9ZZ4CT6VSqukfAg"}},"unsigned":{"age_ts":1796402790778},"room_id":"!paxDoaRNdDiTpfxgWW:fixture.local","auth_events":["$Cw6WopevDdgZFNYo2Yu8xVpH4aVBrK8vFltH3ZD0oh4"],"prev_events":["$Cw6WopevDdgZFNYo2Yu8xVpH4aVBrK8vFltH3ZD0oh4"],"content":{"displayname":"alice","membership":"join"},"depth":2,"hashes":{"sha256":"7Gc2DTbrW/o6lVE+CQXlC5WFN5YjtE3eEcHq5eQRmWg"},"origin_server_ts":1796402790778,"sender":"@alice:fixture.local","state_key":"@alice:fixture.local","type":"m.room.member"}	3
$H0CuIEG7OvXh11lGrhkNMLz7_dx0Q3qDMo3INYq9BT8	!paxDoaRNdDiTpfxgWW:fixture.local	{"device_id":"ALICEDEV"}	{"signatures":{"fixture.local":{"ed25519:a_hgsp":"I4XLXbh8zgHtDaXsogYDuWnd9zvG3J6ftefhdxoc9kpRd8Q6AXllbI01cwcS21/EaNP6uekQRx76Fu+0yQzDBg"}},"unsigned":{"age_ts":1796402790837},"room_id":"!paxDoaRNdDiTpfxgWW:fixture.local","auth_events":["$Cw6WopevDdgZFNYo2Yu8xVpH4aVBrK8vFltH3ZD0oh4","$XzY5c8VXZD70VoNsnqrKNrlkY07Ll9z5agRGYxty9u8"],"prev_events":["$XzY5c8VXZD70VoNsnqrKNrlkY07Ll9z5agRGYxty9u8"],"content":{"ban":50,"events":{"m.room.avatar":50,"m.room.canonical_alias":50,"m.room.encryption":100,"m.room.history_visibility":100,"m.room.name":50,"m.room.power_levels":100,"m.room.server_acl":100,"m.room.tombstone":100},"events_default":0,"historical":100,"invite":0,"kick":50,"redact":50,"state_default":50,"users":{"@alice:fixture.local":100},"users_default":0},"depth":3,"hashes":{"sha256":"NyHv0PTi+g4g1FjAg+W0yGXG4R+vDKIXDdrGShfj5NA"},"origin_server_ts":1796402790837,"sender":"@alice:fixture.local","state_key":"","type":"m.room.power_levels"}	3
$VgTwtJ9kd9Z6Texdnd-BVbglLwvB5ZPvjUHHd50CSMQ	!paxDoaRNdDiTpfxgWW:fixture.local	{"device_id":"ALICEDEV"}	{"signatures":{"fixture.local":{"ed25519:a_hgsp":"rm40Hft8Cks/WgfFvZMih4gP7/mFLSc3hDJbXcmA3f0btz5DzA1higvwn7nN2ZZvIfKl/htfAD646AKQc955Bw"}},"unsigned":{"age_ts":1796402790849},"room_id":"!paxDoaRNdDiTpfxgWW:fixture.local","auth_events":["$H0CuIEG7OvXh11lGrhkNMLz7_dx0Q3qDMo3INYq9BT8","$Cw6WopevDdgZFNYo2Yu8xVpH4aVBrK8vFltH3ZD0oh4","$XzY5c8VXZD70VoNsnqrKNrlkY07Ll9z5agRGYxty9u8"],"prev_events":["$H0CuIEG7OvXh11lGrhkNMLz7_dx0Q3qDMo3INYq9BT8"],"content":{"join_rule":"invite"},"depth":4,"hashes":{"sha256":"Ad9//lNsTS7MJ3yv72A+HlGAOr+YXU63zFpweVbD9RI"},"origin_server_ts":1796402790849,"sender":"@alice:fixture.local","state_key":"","type":"m.room.join_rules"}	3
$8pBH8lPf_-Pxuy8Bfw_YaW0XT2QvaqyPRFMTVrsWKog	!paxDoaRNdDiTpfxgWW:fixture.local	{"device_id":"ALICEDEV"}	{"signatures":{"fixture.local":{"ed25519:a_hgsp":"qmREVjAQa7M1AZs/ZTSssEbehVnIL10kZvyn3sTVVjWX9pugJRnmYGAwC72rUOB3mFjVDDPOqhXlSS011xYoCQ"}},"unsigned":{"age_ts":1796402790849},"room_id":"!paxDoaRNdDiTpfxgWW:fixture.local","auth_events":["$H0CuIEG7OvXh11lGrhkNMLz7_dx0Q3qDMo3INYq9BT8","$Cw6WopevDdgZFNYo2Yu8xVpH4aVBrK8vFltH3ZD0oh4","$XzY5c8VXZD70VoNsnqrKNrlkY07Ll9z5agRGYxty9u8"],"prev_events":["$VgTwtJ9kd9Z6Texdnd-BVbglLwvB5ZPvjUHHd50CSMQ"],"content":{"history_visibility":"shared"},"depth":5,"hashes":{"sha256":"T3Texup2H3b0mPCiVT1tj3bYbyr8pYEnTnTJGz2u2xc"},"origin_server_ts":1796402790849,"sender":"@alice:fixture.local","state_key":"","type":"m.room.history_visibility"}	3
$qr9aKqjuSkPWMaj24im7MIN_Qer3mESD_bDmU5gExgo	!paxDoaRNdDiTpfxgWW:fixture.local	{"device_id":"ALICEDEV"}	{"signatures":{"fixture.local":{"ed25519:a_hgsp":"8bG7YJ0N7O/qce/g0dg8e/cWmdeVA61CQZN44A7//EQMuGMr9r2wmhHIiDiu3QceM3iZsLfvI5iwCsrCLQagAQ"}},"unsigned":{"age_ts":1796402790850},"room_id":"!paxDoaRNdDiTpfxgWW:fixture.local","auth_events":["$H0CuIEG7OvXh11lGrhkNMLz7_dx0Q3qDMo3INYq9BT8","$Cw6WopevDdgZFNYo2Yu8xVpH4aVBrK8vFltH3ZD0oh4","$XzY5c8VXZD70VoNsnqrKNrlkY07Ll9z5agRGYxty9u8"],"prev_events":["$8pBH8lPf_-Pxuy8Bfw_YaW0XT2QvaqyPRFMTVrsWKog"],"content":{"guest_access":"can_join"},"depth":6,"hashes":{"sha256":"oIsW1iPq4Di9Ucn2NdIU71cKeruRpDT6u4coXvBzfp0"},"origin_server_ts":1796402790850,"sender":"@alice:fixture.local","state_key":"","type":"m.room.guest_access"}	3
$KW1oX73dWl-Osdpi2GkvV9TDYoynHFEAcRuI3U4AgyM	!paxDoaRNdDiTpfxgWW:fixture.local	{"device_id":"ALICEDEV"}	{"signatures":{"fixture.local":{"ed25519:a_hgsp":"btGpM8l2t1x554Q/mE5dzB00VhQu5YINb+DI7r/LC8k+F28XQdI425HEGtZLKyC+jZhPZxPyLYqDeeNSsRiXCg"}},"unsigned":{"age_ts":1796402790850},"room_id":"!paxDoaRNdDiTpfxgWW:fixture.local","auth_events":["$H0CuIEG7OvXh11lGrhkNMLz7_dx0Q3qDMo3INYq9BT8","$Cw6WopevDdgZFNYo2Yu8xVpH4aVBrK8vFltH3ZD0oh4","$XzY5c8VXZD70VoNsnqrKNrlkY07Ll9z5agRGYxty9u8"],"prev_events":["$qr9aKqjuSkPWMaj24im7MIN_Qer3mESD_bDmU5gExgo"],"content":{"name":"\\u041a\\u043e\\u043c\\u043d\\u0430\\u0442\\u0430 v9"},"depth":7,"hashes":{"sha256":"+0Xx3FWs+geLpMp+CqJTq2WZKcqCxJINUqJHNXHJHdY"},"origin_server_ts":1796402790850,"sender":"@alice:fixture.local","state_key":"","type":"m.room.name"}	3
$pTy9vsccFTehUnVQAMSQ73uaxa-XqQWJaItqivgf1rA	!paxDoaRNdDiTpfxgWW:fixture.local	{"device_id":"ALICEDEV"}	{"signatures":{"fixture.local":{"ed25519:a_hgsp":"GWW4Hz+Gbg30tVxtdFTc1F/7jUvwBdQYgNrbWufpjpcquUb86NSyDTwUeaU33n54Vzm5bVase+e/Wr36gLLGCA"}},"unsigned":{"age_ts":1796402790851},"room_id":"!paxDoaRNdDiTpfxgWW:fixture.local","auth_events":["$H0CuIEG7OvXh11lGrhkNMLz7_dx0Q3qDMo3INYq9BT8","$Cw6WopevDdgZFNYo2Yu8xVpH4aVBrK8vFltH3ZD0oh4","$XzY5c8VXZD70VoNsnqrKNrlkY07Ll9z5agRGYxty9u8"],"prev_events":["$KW1oX73dWl-Osdpi2GkvV9TDYoynHFEAcRuI3U4AgyM"],"content":{"m.topic":{"m.text":[{"body":"\\u0434\\u043e \\u043f\\u0435\\u0440\\u0435\\u0435\\u0437\\u0434\\u0430"}]},"topic":"\\u0434\\u043e \\u043f\\u0435\\u0440\\u0435\\u0435\\u0437\\u0434\\u0430"},"depth":8,"hashes":{"sha256":"CiSo0FdauwEaXIyh3AntYQ+V24IDo3TrBQoXaZDfjp0"},"origin_server_ts":1796402790851,"sender":"@alice:fixture.local","state_key":"","type":"m.room.topic"}	3
$HDtqEByBDy8O7r3MASY8l9MFdBms1HSfxGHQFCqcn1I	!paxDoaRNdDiTpfxgWW:fixture.local	{"device_id":"BOBDEV"}	{"signatures":{"fixture.local":{"ed25519:a_hgsp":"3pRj89aWm+eZLGbUhacVLeGlM0pEFYjLRlaOPE5OWER1Afb1Dkpc0Iz2oJ3waGpWQVne51YWJ9Bothu0y86wAg"}},"unsigned":{"age_ts":1796402791193,"replaces_state":"$wwXTsMWkUzPNl8TK6S7gWpZF1FUTLxuLn8CV6-h69P0"},"room_id":"!paxDoaRNdDiTpfxgWW:fixture.local","auth_events":["$H0CuIEG7OvXh11lGrhkNMLz7_dx0Q3qDMo3INYq9BT8","$wwXTsMWkUzPNl8TK6S7gWpZF1FUTLxuLn8CV6-h69P0","$Cw6WopevDdgZFNYo2Yu8xVpH4aVBrK8vFltH3ZD0oh4","$VgTwtJ9kd9Z6Texdnd-BVbglLwvB5ZPvjUHHd50CSMQ"],"prev_events":["$3172pexpAgIeK0lp1QzZs4BB5ZUkVa_uRkfe9tU2TJA"],"content":{"displayname":"bob","membership":"join"},"depth":11,"hashes":{"sha256":"TtKLYRVrHUE/aEGX6rTYDjPvDgV+y98XE7RVffy1n+0"},"origin_server_ts":1796402791193,"sender":"@bob:fixture.local","state_key":"@bob:fixture.local","type":"m.room.member"}	3
$wwXTsMWkUzPNl8TK6S7gWpZF1FUTLxuLn8CV6-h69P0	!paxDoaRNdDiTpfxgWW:fixture.local	{"device_id":"ALICEDEV"}	{"signatures":{"fixture.local":{"ed25519:a_hgsp":"ZVVDZiBVPOk3yIF4Y3ffTDKV1RN9phGi/cm3c/xx881qvNWIWpw18pPyrZ7hoqEhwgI6sMSe+FflX/KY0gNYDw"}},"unsigned":{"age_ts":1796402790942,"invite_room_state":[{"content":{"creator":"@alice:fixture.local","room_version":"9"},"sender":"@alice:fixture.local","state_key":"","type":"m.room.create"},{"content":{"join_rule":"invite"},"sender":"@alice:fixture.local","state_key":"","type":"m.room.join_rules"},{"content":{"name":"\\u041a\\u043e\\u043c\\u043d\\u0430\\u0442\\u0430 v9"},"sender":"@alice:fixture.local","state_key":"","type":"m.room.name"},{"content":{"m.topic":{"m.text":[{"body":"\\u0434\\u043e \\u043f\\u0435\\u0440\\u0435\\u0435\\u0437\\u0434\\u0430"}]},"topic":"\\u0434\\u043e \\u043f\\u0435\\u0440\\u0435\\u0435\\u0437\\u0434\\u0430"},"sender":"@alice:fixture.local","state_key":"","type":"m.room.topic"},{"content":{"displayname":"alice","membership":"join"},"sender":"@alice:fixture.local","state_key":"@alice:fixture.local","type":"m.room.member"}]},"room_id":"!paxDoaRNdDiTpfxgWW:fixture.local","auth_events":["$VgTwtJ9kd9Z6Texdnd-BVbglLwvB5ZPvjUHHd50CSMQ","$Cw6WopevDdgZFNYo2Yu8xVpH4aVBrK8vFltH3ZD0oh4","$H0CuIEG7OvXh11lGrhkNMLz7_dx0Q3qDMo3INYq9BT8","$XzY5c8VXZD70VoNsnqrKNrlkY07Ll9z5agRGYxty9u8"],"prev_events":["$pTy9vsccFTehUnVQAMSQ73uaxa-XqQWJaItqivgf1rA"],"content":{"displayname":"bob","membership":"invite"},"depth":9,"hashes":{"sha256":"vD3NxgO5qX53ekI/68WjsE18MCbYRqUGr3SrsUWMdgw"},"origin_server_ts":1796402790942,"sender":"@alice:fixture.local","state_key":"@bob:fixture.local","type":"m.room.member"}	3
$3172pexpAgIeK0lp1QzZs4BB5ZUkVa_uRkfe9tU2TJA	!paxDoaRNdDiTpfxgWW:fixture.local	{"device_id":"ALICEDEV"}	{"signatures":{"fixture.local":{"ed25519:a_hgsp":"sUHjSuOgJUOA0h0uhOF0+leIRh7e2m348QlGm3binPyM+HXW3pOKNKTrQSeN+LMz1jtmYkLeQnRLlBg7ZH05BQ"}},"unsigned":{"age_ts":1796402791069,"invite_room_state":[{"content":{"join_rule":"invite"},"sender":"@alice:fixture.local","state_key":"","type":"m.room.join_rules"},{"content":{"name":"\\u041a\\u043e\\u043c\\u043d\\u0430\\u0442\\u0430 v9"},"sender":"@alice:fixture.local","state_key":"","type":"m.room.name"},{"content":{"displayname":"alice","membership":"join"},"sender":"@alice:fixture.local","state_key":"@alice:fixture.local","type":"m.room.member"},{"content":{"m.topic":{"m.text":[{"body":"\\u0434\\u043e \\u043f\\u0435\\u0440\\u0435\\u0435\\u0437\\u0434\\u0430"}]},"topic":"\\u0434\\u043e \\u043f\\u0435\\u0440\\u0435\\u0435\\u0437\\u0434\\u0430"},"sender":"@alice:fixture.local","state_key":"","type":"m.room.topic"},{"content":{"creator":"@alice:fixture.local","room_version":"9"},"sender":"@alice:fixture.local","state_key":"","type":"m.room.create"}]},"room_id":"!paxDoaRNdDiTpfxgWW:fixture.local","auth_events":["$VgTwtJ9kd9Z6Texdnd-BVbglLwvB5ZPvjUHHd50CSMQ","$Cw6WopevDdgZFNYo2Yu8xVpH4aVBrK8vFltH3ZD0oh4","$H0CuIEG7OvXh11lGrhkNMLz7_dx0Q3qDMo3INYq9BT8","$XzY5c8VXZD70VoNsnqrKNrlkY07Ll9z5agRGYxty9u8"],"prev_events":["$wwXTsMWkUzPNl8TK6S7gWpZF1FUTLxuLn8CV6-h69P0"],"content":{"displayname":"carol","membership":"invite"},"depth":10,"hashes":{"sha256":"8FKmq6Ib2jiJ7JlDr/Pa8k33UNO50aYxnMobTULcROA"},"origin_server_ts":1796402791069,"sender":"@alice:fixture.local","state_key":"@carol:fixture.local","type":"m.room.member"}	3
$RFNJ0UsIzUg-9nfqZ_vQrMOBQemCFXB75nOMUj4PPug	!paxDoaRNdDiTpfxgWW:fixture.local	{"device_id":"ALICEDEV"}	{"signatures":{"fixture.local":{"ed25519:a_hgsp":"ukZzmPEy73xeuW1h+K6l42hPkqbmw219mhzdG3xso7uC1WGKzwFuty3ekbWuwUeQMyR3m7Rfnvo9jk4K7pCwAA"}},"unsigned":{"age_ts":1796402791520,"replaces_state":"$H0CuIEG7OvXh11lGrhkNMLz7_dx0Q3qDMo3INYq9BT8"},"room_id":"!paxDoaRNdDiTpfxgWW:fixture.local","auth_events":["$H0CuIEG7OvXh11lGrhkNMLz7_dx0Q3qDMo3INYq9BT8","$Cw6WopevDdgZFNYo2Yu8xVpH4aVBrK8vFltH3ZD0oh4","$XzY5c8VXZD70VoNsnqrKNrlkY07Ll9z5agRGYxty9u8"],"prev_events":["$Qunr1nE3zso9aA3VqMRCgh3rdaOQoUaPqlTwV7wPKVk"],"content":{"ban":50,"events":{"m.room.avatar":50,"m.room.canonical_alias":50,"m.room.encryption":100,"m.room.history_visibility":100,"m.room.name":75,"m.room.power_levels":100,"m.room.server_acl":100,"m.room.tombstone":100},"events_default":0,"historical":100,"invite":0,"kick":50,"redact":50,"state_default":50,"users":{"@alice:fixture.local":100,"@carol:fixture.local":50},"users_default":0},"depth":15,"hashes":{"sha256":"0tfMWXwRbLWqAimpVz/Qvi8pIm69UL6hWXbmQhXAabY"},"origin_server_ts":1796402791520,"sender":"@alice:fixture.local","state_key":"","type":"m.room.power_levels"}	3
$CSYHBXQX2SfDPvdwe1HwFQqm6-0qM9qwoGXUf_d3DsY	!paxDoaRNdDiTpfxgWW:fixture.local	{"device_id":"CAROLDEV","txn_id":"c1"}	{"signatures":{"fixture.local":{"ed25519:a_hgsp":"a+ajzWyZxx5xdOdqc+OhL4i8rxguiOH0Du0kLj3fpnL1yV4LmdF/v+NniXpkGcXnFZbbGLn8E0TcMzvRMohWBg"}},"unsigned":{"age_ts":1796402791706},"room_id":"!paxDoaRNdDiTpfxgWW:fixture.local","auth_events":["$RFNJ0UsIzUg-9nfqZ_vQrMOBQemCFXB75nOMUj4PPug","$Cw6WopevDdgZFNYo2Yu8xVpH4aVBrK8vFltH3ZD0oh4","$vxCEz0Y7u4iJUFllUNNA_5SkkOXA2j1f2aYLQ_qIbEE"],"prev_events":["$EXnrDvj2-IyoM93roV-47RDtviDU5u1b_uJDPIYyPsw"],"content":{"body":"\\u043b\\u0438\\u0448\\u043d\\u0435\\u0435 \\u0441\\u043e\\u043e\\u0431\\u0449\\u0435\\u043d\\u0438\\u0435 carol","msgtype":"m.text"},"depth":17,"hashes":{"sha256":"QLtwPkI/1iFXZ0bizUpUxe0mrytDi03oQeOOS1chLQw"},"origin_server_ts":1796402791706,"sender":"@carol:fixture.local","type":"m.room.message"}	3
$f7lLtgA72iEr3B-nT5x0URyOrc7ysYnpJF9txFsOtfw	!paxDoaRNdDiTpfxgWW:fixture.local	{"device_id":"ALICEDEV"}	{"signatures":{"fixture.local":{"ed25519:a_hgsp":"k9YmUc7StvCjGfuYEEcsNLeCyDnP3LovliTSd0hbZ46bkVOLqT2lugws8UVea+pzsAqEXKx3+r6FdS7xvq66AQ"}},"unsigned":{"age_ts":1796402791830,"invite_room_state":[{"content":{"creator":"@alice:fixture.local","room_version":"9"},"sender":"@alice:fixture.local","state_key":"","type":"m.room.create"},{"content":{"join_rule":"invite"},"sender":"@alice:fixture.local","state_key":"","type":"m.room.join_rules"},{"content":{"name":"\\u041a\\u043e\\u043c\\u043d\\u0430\\u0442\\u0430 v9"},"sender":"@alice:fixture.local","state_key":"","type":"m.room.name"},{"content":{"topic":"\\u0442\\u0435\\u043c\\u0430 \\u043e\\u0442 carol"},"sender":"@carol:fixture.local","state_key":"","type":"m.room.topic"},{"content":{"displayname":"alice","membership":"join"},"sender":"@alice:fixture.local","state_key":"@alice:fixture.local","type":"m.room.member"}]},"room_id":"!paxDoaRNdDiTpfxgWW:fixture.local","auth_events":["$VgTwtJ9kd9Z6Texdnd-BVbglLwvB5ZPvjUHHd50CSMQ","$Cw6WopevDdgZFNYo2Yu8xVpH4aVBrK8vFltH3ZD0oh4","$RFNJ0UsIzUg-9nfqZ_vQrMOBQemCFXB75nOMUj4PPug","$XzY5c8VXZD70VoNsnqrKNrlkY07Ll9z5agRGYxty9u8"],"prev_events":["$wclO6FKyd3KMQN9VWJGF-f-ztHAg8kzbigeL0XKyJnc"],"content":{"displayname":"dave","membership":"invite"},"depth":20,"hashes":{"sha256":"mELmK1MLzgmaoBykf6tlscoSW0CQ0wMw6oC6PVo29EM"},"origin_server_ts":1796402791830,"sender":"@alice:fixture.local","state_key":"@dave:fixture.local","type":"m.room.member"}	3
$iILFccRuzBWeQbK5uCLuci47rdm24lFEvCJDG6qIosM	!paxDoaRNdDiTpfxgWW:fixture.local	{"device_id":"DAVEDEV","txn_id":"d1"}	{"signatures":{"fixture.local":{"ed25519:a_hgsp":"3Xnxp1Hxit1wrS3/FWmaFgAbFibdu6WBGSnPpAb1fl5X9PthW+pnToesb+OHxhNbFvz3tFl356dBGoUgX7GrBQ"}},"unsigned":{"age_ts":1796402791914},"room_id":"!paxDoaRNdDiTpfxgWW:fixture.local","auth_events":["$RFNJ0UsIzUg-9nfqZ_vQrMOBQemCFXB75nOMUj4PPug","$gEXpfBCETeQkQzNgYf4Xox_rgU66L0uKxA5JEjTv1aE","$Cw6WopevDdgZFNYo2Yu8xVpH4aVBrK8vFltH3ZD0oh4"],"prev_events":["$gEXpfBCETeQkQzNgYf4Xox_rgU66L0uKxA5JEjTv1aE"],"content":{"body":"dave \\u0437\\u0434\\u0435\\u0441\\u044c","msgtype":"m.text"},"depth":22,"hashes":{"sha256":"CHJ8+m6xK1JDpeyJUU68+tI7nYG4ad8HuaKIp84uq+I"},"origin_server_ts":1796402791914,"sender":"@dave:fixture.local","type":"m.room.message"}	3
$vxCEz0Y7u4iJUFllUNNA_5SkkOXA2j1f2aYLQ_qIbEE	!paxDoaRNdDiTpfxgWW:fixture.local	{"device_id":"CAROLDEV"}	{"signatures":{"fixture.local":{"ed25519:a_hgsp":"q0XbEGXeZucSj8/P4lx4kyaxqit95zotb6xlZd90F0CpXCEFR4YnPrjp4DLKDGHvKTB4n3SaQdUTpn4PO9k6BA"}},"unsigned":{"age_ts":1796402791243,"replaces_state":"$3172pexpAgIeK0lp1QzZs4BB5ZUkVa_uRkfe9tU2TJA"},"room_id":"!paxDoaRNdDiTpfxgWW:fixture.local","auth_events":["$H0CuIEG7OvXh11lGrhkNMLz7_dx0Q3qDMo3INYq9BT8","$Cw6WopevDdgZFNYo2Yu8xVpH4aVBrK8vFltH3ZD0oh4","$3172pexpAgIeK0lp1QzZs4BB5ZUkVa_uRkfe9tU2TJA","$VgTwtJ9kd9Z6Texdnd-BVbglLwvB5ZPvjUHHd50CSMQ"],"prev_events":["$HDtqEByBDy8O7r3MASY8l9MFdBms1HSfxGHQFCqcn1I"],"content":{"displayname":"carol","membership":"join"},"depth":12,"hashes":{"sha256":"3Q9PcmKUluMHZ1g6Jufl8gRFuKoJmWVg30XV13LP0Tg"},"origin_server_ts":1796402791243,"sender":"@carol:fixture.local","state_key":"@carol:fixture.local","type":"m.room.member"}	3
$MTvo0hxg9dj6YteBHVyu4TrMfuNpvFbvhKqoKqmRCZA	!paxDoaRNdDiTpfxgWW:fixture.local	{"device_id":"ALICEDEV","txn_id":"r1"}	{"signatures":{"fixture.local":{"ed25519:a_hgsp":"rOgW8qKbIpuPjuWDDB2QNMsITNUBjYE2+L0dWXg8Euu4qJ5yJlxtQ+3i5I9NxbqcjzmLW+aXd4bRJ24kYmDXCg"}},"unsigned":{"age_ts":1796402791743},"room_id":"!paxDoaRNdDiTpfxgWW:fixture.local","auth_events":["$RFNJ0UsIzUg-9nfqZ_vQrMOBQemCFXB75nOMUj4PPug","$Cw6WopevDdgZFNYo2Yu8xVpH4aVBrK8vFltH3ZD0oh4","$XzY5c8VXZD70VoNsnqrKNrlkY07Ll9z5agRGYxty9u8"],"prev_events":["$CSYHBXQX2SfDPvdwe1HwFQqm6-0qM9qwoGXUf_d3DsY"],"content":{"reason":"\\u043c\\u043e\\u0434\\u0435\\u0440\\u0430\\u0446\\u0438\\u044f"},"depth":18,"hashes":{"sha256":"+xUvBONDLqg24GxH+/2K+0hRhAh9SBDiOg+dZlBYjmg"},"origin_server_ts":1796402791743,"sender":"@alice:fixture.local","type":"m.room.redaction","redacts":"$CSYHBXQX2SfDPvdwe1HwFQqm6-0qM9qwoGXUf_d3DsY"}	3
$nsOdH-2jzfQro3zj_el3WsQosg8qFLZ-bnV5w-nqQCQ	!paxDoaRNdDiTpfxgWW:fixture.local	{"device_id":"ALICEDEV","txn_id":"a1"}	{"signatures":{"fixture.local":{"ed25519:a_hgsp":"cwzwLKgiV6RYL8QwC+QjPzxNTKPEQ/JSeFGqVNhmUoiF0eOqtTXrX6ACWzRCpcPzPaMEeQ+1C8Kf3Mvfz6EhDg"}},"unsigned":{"age_ts":1796402791327},"room_id":"!paxDoaRNdDiTpfxgWW:fixture.local","auth_events":["$H0CuIEG7OvXh11lGrhkNMLz7_dx0Q3qDMo3INYq9BT8","$Cw6WopevDdgZFNYo2Yu8xVpH4aVBrK8vFltH3ZD0oh4","$XzY5c8VXZD70VoNsnqrKNrlkY07Ll9z5agRGYxty9u8"],"prev_events":["$vxCEz0Y7u4iJUFllUNNA_5SkkOXA2j1f2aYLQ_qIbEE"],"content":{"body":"\\u043f\\u0440\\u0438\\u0432\\u0435\\u0442 \\u0438\\u0437 v9","msgtype":"m.text"},"depth":13,"hashes":{"sha256":"s2wlBwx75bnp2lgrdtmQ8M0PwpIJMXq2xrbFFUiTzzc"},"origin_server_ts":1796402791327,"sender":"@alice:fixture.local","type":"m.room.message"}	3
$Qunr1nE3zso9aA3VqMRCgh3rdaOQoUaPqlTwV7wPKVk	!paxDoaRNdDiTpfxgWW:fixture.local	{"device_id":"BOBDEV","txn_id":"b1"}	{"signatures":{"fixture.local":{"ed25519:a_hgsp":"50CSjWc2OIt4jfWt64kVLNj15+piZdPpbplYCtNomyl4wWRkItmg30jBS3sU+ARXd5REj2sZQv2NzMIEFQH/BQ"}},"unsigned":{"age_ts":1796402791401},"room_id":"!paxDoaRNdDiTpfxgWW:fixture.local","auth_events":["$H0CuIEG7OvXh11lGrhkNMLz7_dx0Q3qDMo3INYq9BT8","$HDtqEByBDy8O7r3MASY8l9MFdBms1HSfxGHQFCqcn1I","$Cw6WopevDdgZFNYo2Yu8xVpH4aVBrK8vFltH3ZD0oh4"],"prev_events":["$nsOdH-2jzfQro3zj_el3WsQosg8qFLZ-bnV5w-nqQCQ"],"content":{"body":"\\u043e\\u0442\\u0432\\u0435\\u0442 bob","msgtype":"m.text"},"depth":14,"hashes":{"sha256":"amEo79JQNDZgxwnQaHddsHn/4JeDZuQ5sfACXtEqJAQ"},"origin_server_ts":1796402791401,"sender":"@bob:fixture.local","type":"m.room.message"}	3
$EXnrDvj2-IyoM93roV-47RDtviDU5u1b_uJDPIYyPsw	!paxDoaRNdDiTpfxgWW:fixture.local	{"device_id":"CAROLDEV"}	{"signatures":{"fixture.local":{"ed25519:a_hgsp":"jXKKTpM3m7C8AVTrSTtMsqfTl9EgDzOWb9Gmn2piLr/sZzOGsqUXkGaWG/O8KtVQeDPNcPJ/AJuuf0DhinfdCg"}},"unsigned":{"age_ts":1796402791610,"replaces_state":"$pTy9vsccFTehUnVQAMSQ73uaxa-XqQWJaItqivgf1rA"},"room_id":"!paxDoaRNdDiTpfxgWW:fixture.local","auth_events":["$RFNJ0UsIzUg-9nfqZ_vQrMOBQemCFXB75nOMUj4PPug","$Cw6WopevDdgZFNYo2Yu8xVpH4aVBrK8vFltH3ZD0oh4","$vxCEz0Y7u4iJUFllUNNA_5SkkOXA2j1f2aYLQ_qIbEE"],"prev_events":["$RFNJ0UsIzUg-9nfqZ_vQrMOBQemCFXB75nOMUj4PPug"],"content":{"topic":"\\u0442\\u0435\\u043c\\u0430 \\u043e\\u0442 carol"},"depth":16,"hashes":{"sha256":"zaxFPcltD8YHg617PwLuAWe26dYSwNV9EUDVTeyhYWU"},"origin_server_ts":1796402791610,"sender":"@carol:fixture.local","state_key":"","type":"m.room.topic"}	3
$wclO6FKyd3KMQN9VWJGF-f-ztHAg8kzbigeL0XKyJnc	!paxDoaRNdDiTpfxgWW:fixture.local	{"device_id":"CAROLDEV","txn_id":"c2"}	{"signatures":{"fixture.local":{"ed25519:a_hgsp":"H/6Cm7wrcOS96cHDk/S/ptLzTRh6rRgFg76pWpBvAAu+pluZb2O4xCGetCGaaV9Pb1fdxNSqnuh61yXoljOIAw"}},"unsigned":{"age_ts":1796402791796},"room_id":"!paxDoaRNdDiTpfxgWW:fixture.local","auth_events":["$RFNJ0UsIzUg-9nfqZ_vQrMOBQemCFXB75nOMUj4PPug","$Cw6WopevDdgZFNYo2Yu8xVpH4aVBrK8vFltH3ZD0oh4","$vxCEz0Y7u4iJUFllUNNA_5SkkOXA2j1f2aYLQ_qIbEE"],"prev_events":["$MTvo0hxg9dj6YteBHVyu4TrMfuNpvFbvhKqoKqmRCZA"],"content":{"body":"\\u043f\\u043e\\u0441\\u043b\\u0435 \\u043c\\u043e\\u0434\\u0435\\u0440\\u0430\\u0446\\u0438\\u0438","msgtype":"m.text"},"depth":19,"hashes":{"sha256":"J6ylWzhY6SBKtN6XqML4LFoEm7T0oaMEP3frOcjh65E"},"origin_server_ts":1796402791796,"sender":"@carol:fixture.local","type":"m.room.message"}	3
$gEXpfBCETeQkQzNgYf4Xox_rgU66L0uKxA5JEjTv1aE	!paxDoaRNdDiTpfxgWW:fixture.local	{"device_id":"DAVEDEV"}	{"signatures":{"fixture.local":{"ed25519:a_hgsp":"RLE/c4lGzNO2qWp/q7vzdbX7AweEZJQ3X5JWgiipblE3HG4s20SUrvBzN4txJYh/ipLXkBHxEDN7DM9HzH19Cg"}},"unsigned":{"age_ts":1796402791878,"replaces_state":"$f7lLtgA72iEr3B-nT5x0URyOrc7ysYnpJF9txFsOtfw"},"room_id":"!paxDoaRNdDiTpfxgWW:fixture.local","auth_events":["$RFNJ0UsIzUg-9nfqZ_vQrMOBQemCFXB75nOMUj4PPug","$f7lLtgA72iEr3B-nT5x0URyOrc7ysYnpJF9txFsOtfw","$Cw6WopevDdgZFNYo2Yu8xVpH4aVBrK8vFltH3ZD0oh4","$VgTwtJ9kd9Z6Texdnd-BVbglLwvB5ZPvjUHHd50CSMQ"],"prev_events":["$f7lLtgA72iEr3B-nT5x0URyOrc7ysYnpJF9txFsOtfw"],"content":{"displayname":"dave","membership":"join"},"depth":21,"hashes":{"sha256":"HZpRLk6PnP3MHztVIFo7LXHRUPa22ejgVunfbFRIa48"},"origin_server_ts":1796402791878,"sender":"@dave:fixture.local","state_key":"@dave:fixture.local","type":"m.room.member"}	3
$S9puKsQsAcpoQPaJ7Pc2jfHShHNpdSSH_upAvj5x430	!paxDoaRNdDiTpfxgWW:fixture.local	{"device_id":"ALICEDEV"}	{"signatures":{"fixture.local":{"ed25519:a_hgsp":"zI8e1g3pVrVI2D2fZknoIcNCpfui6NdaTHxWAdbH26SJY3r3K62oLN6PWPbva2leyXpE/mcHYLQHZ+gHv4U5Dw"}},"unsigned":{"age_ts":1796402791967,"replaces_state":"$gEXpfBCETeQkQzNgYf4Xox_rgU66L0uKxA5JEjTv1aE"},"room_id":"!paxDoaRNdDiTpfxgWW:fixture.local","auth_events":["$RFNJ0UsIzUg-9nfqZ_vQrMOBQemCFXB75nOMUj4PPug","$gEXpfBCETeQkQzNgYf4Xox_rgU66L0uKxA5JEjTv1aE","$Cw6WopevDdgZFNYo2Yu8xVpH4aVBrK8vFltH3ZD0oh4","$XzY5c8VXZD70VoNsnqrKNrlkY07Ll9z5agRGYxty9u8"],"prev_events":["$iILFccRuzBWeQbK5uCLuci47rdm24lFEvCJDG6qIosM"],"content":{"membership":"leave","reason":"\\u0442\\u0435\\u0441\\u0442"},"depth":23,"hashes":{"sha256":"sV3/yHSxD5HkBaKXMfXUGzwno0cWwsS7drm2GegzbK8"},"origin_server_ts":1796402791967,"sender":"@alice:fixture.local","state_key":"@dave:fixture.local","type":"m.room.member"}	3
\.


--
-- Data for Name: event_to_state_groups; Type: TABLE DATA; Schema: synapse; Owner: -
--

COPY synapse.event_to_state_groups (event_id, state_group) FROM stdin;
$Cw6WopevDdgZFNYo2Yu8xVpH4aVBrK8vFltH3ZD0oh4	2
$XzY5c8VXZD70VoNsnqrKNrlkY07Ll9z5agRGYxty9u8	3
$H0CuIEG7OvXh11lGrhkNMLz7_dx0Q3qDMo3INYq9BT8	4
$VgTwtJ9kd9Z6Texdnd-BVbglLwvB5ZPvjUHHd50CSMQ	5
$8pBH8lPf_-Pxuy8Bfw_YaW0XT2QvaqyPRFMTVrsWKog	6
$qr9aKqjuSkPWMaj24im7MIN_Qer3mESD_bDmU5gExgo	7
$KW1oX73dWl-Osdpi2GkvV9TDYoynHFEAcRuI3U4AgyM	8
$pTy9vsccFTehUnVQAMSQ73uaxa-XqQWJaItqivgf1rA	9
$wwXTsMWkUzPNl8TK6S7gWpZF1FUTLxuLn8CV6-h69P0	10
$3172pexpAgIeK0lp1QzZs4BB5ZUkVa_uRkfe9tU2TJA	11
$HDtqEByBDy8O7r3MASY8l9MFdBms1HSfxGHQFCqcn1I	12
$vxCEz0Y7u4iJUFllUNNA_5SkkOXA2j1f2aYLQ_qIbEE	13
$nsOdH-2jzfQro3zj_el3WsQosg8qFLZ-bnV5w-nqQCQ	13
$Qunr1nE3zso9aA3VqMRCgh3rdaOQoUaPqlTwV7wPKVk	13
$RFNJ0UsIzUg-9nfqZ_vQrMOBQemCFXB75nOMUj4PPug	14
$EXnrDvj2-IyoM93roV-47RDtviDU5u1b_uJDPIYyPsw	15
$CSYHBXQX2SfDPvdwe1HwFQqm6-0qM9qwoGXUf_d3DsY	15
$MTvo0hxg9dj6YteBHVyu4TrMfuNpvFbvhKqoKqmRCZA	15
$wclO6FKyd3KMQN9VWJGF-f-ztHAg8kzbigeL0XKyJnc	15
$f7lLtgA72iEr3B-nT5x0URyOrc7ysYnpJF9txFsOtfw	17
$gEXpfBCETeQkQzNgYf4Xox_rgU66L0uKxA5JEjTv1aE	18
$iILFccRuzBWeQbK5uCLuci47rdm24lFEvCJDG6qIosM	18
$S9puKsQsAcpoQPaJ7Pc2jfHShHNpdSSH_upAvj5x430	19
\.


--
-- Data for Name: events; Type: TABLE DATA; Schema: synapse; Owner: -
--

COPY synapse.events (topological_ordering, event_id, type, room_id, content, unrecognized_keys, processed, outlier, depth, origin_server_ts, received_ts, sender, contains_url, instance_name, stream_ordering, state_key, rejection_reason) FROM stdin;
1	$Cw6WopevDdgZFNYo2Yu8xVpH4aVBrK8vFltH3ZD0oh4	m.room.create	!paxDoaRNdDiTpfxgWW:fixture.local	\N	\N	t	f	1	1796402790692	1796402790733	@alice:fixture.local	f	master	2		\N
2	$XzY5c8VXZD70VoNsnqrKNrlkY07Ll9z5agRGYxty9u8	m.room.member	!paxDoaRNdDiTpfxgWW:fixture.local	\N	\N	t	f	2	1796402790778	1796402790804	@alice:fixture.local	f	master	3	@alice:fixture.local	\N
3	$H0CuIEG7OvXh11lGrhkNMLz7_dx0Q3qDMo3INYq9BT8	m.room.power_levels	!paxDoaRNdDiTpfxgWW:fixture.local	\N	\N	t	f	3	1796402790837	1796402790907	@alice:fixture.local	f	master	4		\N
4	$VgTwtJ9kd9Z6Texdnd-BVbglLwvB5ZPvjUHHd50CSMQ	m.room.join_rules	!paxDoaRNdDiTpfxgWW:fixture.local	\N	\N	t	f	4	1796402790849	1796402790907	@alice:fixture.local	f	master	5		\N
5	$8pBH8lPf_-Pxuy8Bfw_YaW0XT2QvaqyPRFMTVrsWKog	m.room.history_visibility	!paxDoaRNdDiTpfxgWW:fixture.local	\N	\N	t	f	5	1796402790849	1796402790907	@alice:fixture.local	f	master	6		\N
6	$qr9aKqjuSkPWMaj24im7MIN_Qer3mESD_bDmU5gExgo	m.room.guest_access	!paxDoaRNdDiTpfxgWW:fixture.local	\N	\N	t	f	6	1796402790850	1796402790907	@alice:fixture.local	f	master	7		\N
7	$KW1oX73dWl-Osdpi2GkvV9TDYoynHFEAcRuI3U4AgyM	m.room.name	!paxDoaRNdDiTpfxgWW:fixture.local	\N	\N	t	f	7	1796402790850	1796402790907	@alice:fixture.local	f	master	8		\N
8	$pTy9vsccFTehUnVQAMSQ73uaxa-XqQWJaItqivgf1rA	m.room.topic	!paxDoaRNdDiTpfxgWW:fixture.local	\N	\N	t	f	8	1796402790851	1796402790907	@alice:fixture.local	f	master	9		\N
9	$wwXTsMWkUzPNl8TK6S7gWpZF1FUTLxuLn8CV6-h69P0	m.room.member	!paxDoaRNdDiTpfxgWW:fixture.local	\N	\N	t	f	9	1796402790942	1796402791004	@alice:fixture.local	f	master	10	@bob:fixture.local	\N
10	$3172pexpAgIeK0lp1QzZs4BB5ZUkVa_uRkfe9tU2TJA	m.room.member	!paxDoaRNdDiTpfxgWW:fixture.local	\N	\N	t	f	10	1796402791069	1796402791107	@alice:fixture.local	f	master	11	@carol:fixture.local	\N
11	$HDtqEByBDy8O7r3MASY8l9MFdBms1HSfxGHQFCqcn1I	m.room.member	!paxDoaRNdDiTpfxgWW:fixture.local	\N	\N	t	f	11	1796402791193	1796402791208	@bob:fixture.local	f	master	12	@bob:fixture.local	\N
12	$vxCEz0Y7u4iJUFllUNNA_5SkkOXA2j1f2aYLQ_qIbEE	m.room.member	!paxDoaRNdDiTpfxgWW:fixture.local	\N	\N	t	f	12	1796402791243	1796402791281	@carol:fixture.local	f	master	13	@carol:fixture.local	\N
13	$nsOdH-2jzfQro3zj_el3WsQosg8qFLZ-bnV5w-nqQCQ	m.room.message	!paxDoaRNdDiTpfxgWW:fixture.local	\N	\N	t	f	13	1796402791327	1796402791369	@alice:fixture.local	f	master	14	\N	\N
14	$Qunr1nE3zso9aA3VqMRCgh3rdaOQoUaPqlTwV7wPKVk	m.room.message	!paxDoaRNdDiTpfxgWW:fixture.local	\N	\N	t	f	14	1796402791401	1796402791420	@bob:fixture.local	f	master	15	\N	\N
15	$RFNJ0UsIzUg-9nfqZ_vQrMOBQemCFXB75nOMUj4PPug	m.room.power_levels	!paxDoaRNdDiTpfxgWW:fixture.local	\N	\N	t	f	15	1796402791520	1796402791587	@alice:fixture.local	f	master	16		\N
16	$EXnrDvj2-IyoM93roV-47RDtviDU5u1b_uJDPIYyPsw	m.room.topic	!paxDoaRNdDiTpfxgWW:fixture.local	\N	\N	t	f	16	1796402791610	1796402791627	@carol:fixture.local	f	master	17		\N
17	$CSYHBXQX2SfDPvdwe1HwFQqm6-0qM9qwoGXUf_d3DsY	m.room.message	!paxDoaRNdDiTpfxgWW:fixture.local	\N	\N	t	f	17	1796402791706	1796402791719	@carol:fixture.local	f	master	18	\N	\N
18	$MTvo0hxg9dj6YteBHVyu4TrMfuNpvFbvhKqoKqmRCZA	m.room.redaction	!paxDoaRNdDiTpfxgWW:fixture.local	\N	\N	t	f	18	1796402791743	1796402791774	@alice:fixture.local	f	master	19	\N	\N
19	$wclO6FKyd3KMQN9VWJGF-f-ztHAg8kzbigeL0XKyJnc	m.room.message	!paxDoaRNdDiTpfxgWW:fixture.local	\N	\N	t	f	19	1796402791796	1796402791806	@carol:fixture.local	f	master	20	\N	\N
20	$f7lLtgA72iEr3B-nT5x0URyOrc7ysYnpJF9txFsOtfw	m.room.member	!paxDoaRNdDiTpfxgWW:fixture.local	\N	\N	t	f	20	1796402791830	1796402791848	@alice:fixture.local	f	master	21	@dave:fixture.local	\N
21	$gEXpfBCETeQkQzNgYf4Xox_rgU66L0uKxA5JEjTv1aE	m.room.member	!paxDoaRNdDiTpfxgWW:fixture.local	\N	\N	t	f	21	1796402791878	1796402791890	@dave:fixture.local	f	master	22	@dave:fixture.local	\N
22	$iILFccRuzBWeQbK5uCLuci47rdm24lFEvCJDG6qIosM	m.room.message	!paxDoaRNdDiTpfxgWW:fixture.local	\N	\N	t	f	22	1796402791914	1796402791928	@dave:fixture.local	f	master	23	\N	\N
23	$S9puKsQsAcpoQPaJ7Pc2jfHShHNpdSSH_upAvj5x430	m.room.member	!paxDoaRNdDiTpfxgWW:fixture.local	\N	\N	t	f	23	1796402791967	1796402791989	@alice:fixture.local	f	master	24	@dave:fixture.local	\N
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
$MTvo0hxg9dj6YteBHVyu4TrMfuNpvFbvhKqoKqmRCZA	$CSYHBXQX2SfDPvdwe1HwFQqm6-0qM9qwoGXUf_d3DsY	f	1796402791779	f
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
#v9:fixture.local	!paxDoaRNdDiTpfxgWW:fixture.local	@alice:fixture.local
\.


--
-- Data for Name: room_memberships; Type: TABLE DATA; Schema: synapse; Owner: -
--

COPY synapse.room_memberships (event_id, user_id, sender, room_id, membership, forgotten, display_name, avatar_url, event_stream_ordering, participant) FROM stdin;
$wwXTsMWkUzPNl8TK6S7gWpZF1FUTLxuLn8CV6-h69P0	@bob:fixture.local	@alice:fixture.local	!paxDoaRNdDiTpfxgWW:fixture.local	invite	0	bob	\N	10	f
$3172pexpAgIeK0lp1QzZs4BB5ZUkVa_uRkfe9tU2TJA	@carol:fixture.local	@alice:fixture.local	!paxDoaRNdDiTpfxgWW:fixture.local	invite	0	carol	\N	11	f
$XzY5c8VXZD70VoNsnqrKNrlkY07Ll9z5agRGYxty9u8	@alice:fixture.local	@alice:fixture.local	!paxDoaRNdDiTpfxgWW:fixture.local	join	0	alice	\N	3	t
$HDtqEByBDy8O7r3MASY8l9MFdBms1HSfxGHQFCqcn1I	@bob:fixture.local	@bob:fixture.local	!paxDoaRNdDiTpfxgWW:fixture.local	join	0	bob	\N	12	t
$vxCEz0Y7u4iJUFllUNNA_5SkkOXA2j1f2aYLQ_qIbEE	@carol:fixture.local	@carol:fixture.local	!paxDoaRNdDiTpfxgWW:fixture.local	join	0	carol	\N	13	t
$f7lLtgA72iEr3B-nT5x0URyOrc7ysYnpJF9txFsOtfw	@dave:fixture.local	@alice:fixture.local	!paxDoaRNdDiTpfxgWW:fixture.local	invite	0	dave	\N	21	f
$gEXpfBCETeQkQzNgYf4Xox_rgU66L0uKxA5JEjTv1aE	@dave:fixture.local	@dave:fixture.local	!paxDoaRNdDiTpfxgWW:fixture.local	join	0	dave	\N	22	t
$S9puKsQsAcpoQPaJ7Pc2jfHShHNpdSSH_upAvj5x430	@dave:fixture.local	@alice:fixture.local	!paxDoaRNdDiTpfxgWW:fixture.local	leave	0	\N	\N	24	f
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
!paxDoaRNdDiTpfxgWW:fixture.local	f	@alice:fixture.local	9	t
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
17	15
18	17
19	18
\.


--
-- Data for Name: state_groups; Type: TABLE DATA; Schema: synapse; Owner: -
--

COPY synapse.state_groups (id, room_id, event_id) FROM stdin;
1	!paxDoaRNdDiTpfxgWW:fixture.local	$Cw6WopevDdgZFNYo2Yu8xVpH4aVBrK8vFltH3ZD0oh4
2	!paxDoaRNdDiTpfxgWW:fixture.local	$Cw6WopevDdgZFNYo2Yu8xVpH4aVBrK8vFltH3ZD0oh4
3	!paxDoaRNdDiTpfxgWW:fixture.local	$XzY5c8VXZD70VoNsnqrKNrlkY07Ll9z5agRGYxty9u8
4	!paxDoaRNdDiTpfxgWW:fixture.local	$H0CuIEG7OvXh11lGrhkNMLz7_dx0Q3qDMo3INYq9BT8
5	!paxDoaRNdDiTpfxgWW:fixture.local	$VgTwtJ9kd9Z6Texdnd-BVbglLwvB5ZPvjUHHd50CSMQ
6	!paxDoaRNdDiTpfxgWW:fixture.local	$8pBH8lPf_-Pxuy8Bfw_YaW0XT2QvaqyPRFMTVrsWKog
7	!paxDoaRNdDiTpfxgWW:fixture.local	$qr9aKqjuSkPWMaj24im7MIN_Qer3mESD_bDmU5gExgo
8	!paxDoaRNdDiTpfxgWW:fixture.local	$KW1oX73dWl-Osdpi2GkvV9TDYoynHFEAcRuI3U4AgyM
9	!paxDoaRNdDiTpfxgWW:fixture.local	$pTy9vsccFTehUnVQAMSQ73uaxa-XqQWJaItqivgf1rA
10	!paxDoaRNdDiTpfxgWW:fixture.local	$wwXTsMWkUzPNl8TK6S7gWpZF1FUTLxuLn8CV6-h69P0
11	!paxDoaRNdDiTpfxgWW:fixture.local	$3172pexpAgIeK0lp1QzZs4BB5ZUkVa_uRkfe9tU2TJA
12	!paxDoaRNdDiTpfxgWW:fixture.local	$HDtqEByBDy8O7r3MASY8l9MFdBms1HSfxGHQFCqcn1I
13	!paxDoaRNdDiTpfxgWW:fixture.local	$vxCEz0Y7u4iJUFllUNNA_5SkkOXA2j1f2aYLQ_qIbEE
14	!paxDoaRNdDiTpfxgWW:fixture.local	$RFNJ0UsIzUg-9nfqZ_vQrMOBQemCFXB75nOMUj4PPug
15	!paxDoaRNdDiTpfxgWW:fixture.local	$EXnrDvj2-IyoM93roV-47RDtviDU5u1b_uJDPIYyPsw
16	!paxDoaRNdDiTpfxgWW:fixture.local	$Wc5DnmdWkvHrLelk4bkvfFiaVNfaIhSKbIzhtcJlNTw
17	!paxDoaRNdDiTpfxgWW:fixture.local	$f7lLtgA72iEr3B-nT5x0URyOrc7ysYnpJF9txFsOtfw
18	!paxDoaRNdDiTpfxgWW:fixture.local	$gEXpfBCETeQkQzNgYf4Xox_rgU66L0uKxA5JEjTv1aE
19	!paxDoaRNdDiTpfxgWW:fixture.local	$S9puKsQsAcpoQPaJ7Pc2jfHShHNpdSSH_upAvj5x430
\.


--
-- Data for Name: state_groups_state; Type: TABLE DATA; Schema: synapse; Owner: -
--

COPY synapse.state_groups_state (state_group, room_id, type, state_key, event_id) FROM stdin;
2	!paxDoaRNdDiTpfxgWW:fixture.local	m.room.create		$Cw6WopevDdgZFNYo2Yu8xVpH4aVBrK8vFltH3ZD0oh4
3	!paxDoaRNdDiTpfxgWW:fixture.local	m.room.member	@alice:fixture.local	$XzY5c8VXZD70VoNsnqrKNrlkY07Ll9z5agRGYxty9u8
4	!paxDoaRNdDiTpfxgWW:fixture.local	m.room.power_levels		$H0CuIEG7OvXh11lGrhkNMLz7_dx0Q3qDMo3INYq9BT8
5	!paxDoaRNdDiTpfxgWW:fixture.local	m.room.join_rules		$VgTwtJ9kd9Z6Texdnd-BVbglLwvB5ZPvjUHHd50CSMQ
6	!paxDoaRNdDiTpfxgWW:fixture.local	m.room.history_visibility		$8pBH8lPf_-Pxuy8Bfw_YaW0XT2QvaqyPRFMTVrsWKog
7	!paxDoaRNdDiTpfxgWW:fixture.local	m.room.guest_access		$qr9aKqjuSkPWMaj24im7MIN_Qer3mESD_bDmU5gExgo
8	!paxDoaRNdDiTpfxgWW:fixture.local	m.room.name		$KW1oX73dWl-Osdpi2GkvV9TDYoynHFEAcRuI3U4AgyM
9	!paxDoaRNdDiTpfxgWW:fixture.local	m.room.topic		$pTy9vsccFTehUnVQAMSQ73uaxa-XqQWJaItqivgf1rA
10	!paxDoaRNdDiTpfxgWW:fixture.local	m.room.member	@bob:fixture.local	$wwXTsMWkUzPNl8TK6S7gWpZF1FUTLxuLn8CV6-h69P0
11	!paxDoaRNdDiTpfxgWW:fixture.local	m.room.member	@carol:fixture.local	$3172pexpAgIeK0lp1QzZs4BB5ZUkVa_uRkfe9tU2TJA
12	!paxDoaRNdDiTpfxgWW:fixture.local	m.room.member	@bob:fixture.local	$HDtqEByBDy8O7r3MASY8l9MFdBms1HSfxGHQFCqcn1I
13	!paxDoaRNdDiTpfxgWW:fixture.local	m.room.member	@carol:fixture.local	$vxCEz0Y7u4iJUFllUNNA_5SkkOXA2j1f2aYLQ_qIbEE
14	!paxDoaRNdDiTpfxgWW:fixture.local	m.room.power_levels		$RFNJ0UsIzUg-9nfqZ_vQrMOBQemCFXB75nOMUj4PPug
15	!paxDoaRNdDiTpfxgWW:fixture.local	m.room.topic		$EXnrDvj2-IyoM93roV-47RDtviDU5u1b_uJDPIYyPsw
16	!paxDoaRNdDiTpfxgWW:fixture.local	m.room.name		$Wc5DnmdWkvHrLelk4bkvfFiaVNfaIhSKbIzhtcJlNTw
17	!paxDoaRNdDiTpfxgWW:fixture.local	m.room.member	@dave:fixture.local	$f7lLtgA72iEr3B-nT5x0URyOrc7ysYnpJF9txFsOtfw
18	!paxDoaRNdDiTpfxgWW:fixture.local	m.room.member	@dave:fixture.local	$gEXpfBCETeQkQzNgYf4Xox_rgU66L0uKxA5JEjTv1aE
19	!paxDoaRNdDiTpfxgWW:fixture.local	m.room.member	@dave:fixture.local	$S9puKsQsAcpoQPaJ7Pc2jfHShHNpdSSH_upAvj5x430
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
@alice:fixture.local	$2b$12$iszDi5PpdkFfdJzfzd.Y3uzu5BfKeU2GTwBLv8y2ObZ72VDIpgHk.	1796402787	0	\N	0	\N	\N	\N	\N	0	f	\N	t	f	f
@bob:fixture.local	$2b$12$92uYyetNNuMfH9Hb9wLvRuDyxrYftIKb3Xco9vQ9Y0iFAAzhuWfoq	1796402787	0	\N	0	\N	\N	\N	\N	0	f	\N	t	f	f
@carol:fixture.local	$2b$12$ZGj6V3FDi4r1MJ9FKSDmq.sffK.hk9Kf1VGx7BchDwTMlqtSgXumO	1796402788	0	\N	0	\N	\N	\N	\N	0	f	\N	t	f	f
@dave:fixture.local	$2b$12$Vg73Tiw2/n3x5.zZIo3Wg.sRNjtWUMw4ZSOmmdCt1BqcvY.NFCVFK	1796402788	0	\N	0	\N	\N	\N	\N	0	f	\N	t	f	f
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


