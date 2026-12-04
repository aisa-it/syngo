-- Фикстура (users): таблицы живого Synapse v1.165.0.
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
2	@alice:fixture.local	TKKZLZKZUI	syt_YWxpY2U_mQSVorizhQXzZPHaDmhu_1hBldt	\N	\N	1796403185185	\N	f
3	@bob:fixture.local	WEEOJMGCNW	syt_Ym9i_pSwZKyTaJxHYAVUjCBPE_0eXuic	\N	\N	1796403185749	\N	f
6	@eve:fixture.local	CGOQPJDWIJ	syt_ZXZl_pDaIwqGSJzNphiRzwqyn_2huJox	\N	\N	1796403187673	\N	f
7	@frank:fixture.local	SXOAWRRYJE	syt_ZnJhbms_KUMObhnHKAecYwfulWiL_3Has4K	\N	\N	1796403188433	\N	f
4	@carol:fixture.local	SVQGQXBIGB	syt_Y2Fyb2w_zbVuZotfKZkDAblJBprm_1yRG6B	\N	\N	1796403186360	\N	t
9	@alice:fixture.local	ALICELAPTOP	syt_YWxpY2U_DZBdjNkmbehwHKktIgkO_1upG0H	\N	\N	1796403190024	\N	t
8	@alice:fixture.local	ALICEPHONE	syt_YWxpY2U_rQZzegBHVwSfkofitQml_0UAg9F	1796403489252	\N	1796403189273	2	t
10	@bob:fixture.local	BOBDEV	syt_Ym9i_jkNMkAYlKbuKXQGaYICT_2ucT3p	\N	\N	1796403190581	\N	t
\.


--
-- Data for Name: account_data; Type: TABLE DATA; Schema: synapse; Owner: -
--

COPY synapse.account_data (user_id, account_data_type, stream_id, content, instance_name) FROM stdin;
@alice:fixture.local	m.direct	2	{"@bob:fixture.local":["!QKRXeGyjlZUxQjAlFa:fixture.local"]}	\N
@alice:fixture.local	m.secret_storage.default_key	3	{"key":"SSSSKEY"}	\N
@alice:fixture.local	m.secret_storage.key.SSSSKEY	4	{"algorithm":"m.secret_storage.v1.aes-hmac-sha2","iv":"aXY","mac":"bWFj"}	\N
@alice:fixture.local	m.cross_signing.master	5	{"encrypted":{"SSSSKEY":{"iv":"aXY","ciphertext":"Y3Q","mac":"bWFj"}}}	\N
@alice:fixture.local	m.megolm_backup.v1	6	{"encrypted":{"SSSSKEY":{"iv":"aXY","ciphertext":"Ymt1cA","mac":"bWFj"}}}	\N
@alice:fixture.local	im.vector.setting.breadcrumbs	7	{"recent_rooms":["!QKRXeGyjlZUxQjAlFa:fixture.local"]}	\N
\.


--
-- Data for Name: current_state_events; Type: TABLE DATA; Schema: synapse; Owner: -
--

COPY synapse.current_state_events (event_id, room_id, type, state_key, membership, event_stream_ordering) FROM stdin;
$wAaad4uW-AGmlJP8Q_Gj1YRhqerMrDIzjzpwhhK5UZo	!QKRXeGyjlZUxQjAlFa:fixture.local	m.room.create		\N	2
$FjlXav247zGkAuzA9BEiBqPgs5iM436WGxz3IotdkjQ	!QKRXeGyjlZUxQjAlFa:fixture.local	m.room.guest_access		\N	7
$CjyTysgui91t2M-8u9IRExyzLhrpF0ozZQq_Sch2kBY	!QKRXeGyjlZUxQjAlFa:fixture.local	m.room.history_visibility		\N	6
$D-TGxXmWvv3LNcYsizp5hfoRwozud1LiCoam81pHeRE	!QKRXeGyjlZUxQjAlFa:fixture.local	m.room.join_rules		\N	5
$lwxnIeuuaKECoANFi5NnsTQj1aJjJWlvKzSlWr2ZS7A	!QKRXeGyjlZUxQjAlFa:fixture.local	m.room.name		\N	8
$MAb8t6gKC7vmWc-iFeiuqJLY_EMRnapJ6Q48g7Cm_pM	!QKRXeGyjlZUxQjAlFa:fixture.local	m.room.power_levels		\N	4
$CSpU3tixU4eZJaWwV1OLmXmDzXtXi88OlGAGzKbBzkY	!QKRXeGyjlZUxQjAlFa:fixture.local	m.room.member	@bob:fixture.local	join	10
$Tooy4qzL-y329PJEk50erYWcE51NFmE5tK-J8hpP3hQ	!QKRXeGyjlZUxQjAlFa:fixture.local	m.room.member	@alice:fixture.local	join	13
\.


--
-- Data for Name: device_inbox; Type: TABLE DATA; Schema: synapse; Owner: -
--

COPY synapse.device_inbox (user_id, device_id, stream_id, message_json, instance_name) FROM stdin;
@alice:fixture.local	ALICEPHONE	2	{"content":{"action":"request","request_id":"req1","requesting_device_id":"BOBDEV"},"type":"m.room_key_request","sender":"@bob:fixture.local"}	master
\.


--
-- Data for Name: devices; Type: TABLE DATA; Schema: synapse; Owner: -
--

COPY synapse.devices (user_id, device_id, display_name, last_seen, ip, user_agent, hidden) FROM stdin;
@alice:fixture.local	TKKZLZKZUI	\N	\N	\N	\N	f
@bob:fixture.local	WEEOJMGCNW	\N	\N	\N	\N	f
@eve:fixture.local	CGOQPJDWIJ	\N	\N	\N	\N	f
@frank:fixture.local	SXOAWRRYJE	\N	\N	\N	\N	f
@alice:fixture.local	2YiukF/ktSOj4nYGkF6XytuUgZ89rv0cBFghLgO1Vg8	master signing key	\N	\N	\N	t
@alice:fixture.local	m1B2pjOCSYX8RI6q+H4novEZq4wkkRt5NnmDOiH0BHk	self_signing signing key	\N	\N	\N	t
@alice:fixture.local	2pWcvjjLAZ4QBSiIRosg5ZH5QAqso/9APyzASgbRRJY	user_signing signing key	\N	\N	\N	t
@bob:fixture.local	aBNedkWzv9HuvOD4OqRlpBqZycdE2f5R+httPEEx7zE	master signing key	\N	\N	\N	t
@bob:fixture.local	Cc4rRmC+g02XFKMUP23Kw/eejLz1vxXDtxFYwiTPHG4	self_signing signing key	\N	\N	\N	t
@bob:fixture.local	uN3QHUGTiY4V6MX3eoSVy3+LaM+2WLq4g6AwKtNtUIc	user_signing signing key	\N	\N	\N	t
@carol:fixture.local	SVQGQXBIGB	\N	1796403188449	127.0.0.1	Python-urllib/3.13	f
@alice:fixture.local	ALICELAPTOP	Alice laptop	1796403190591	127.0.0.1	Python-urllib/3.13	f
@alice:fixture.local	ALICEPHONE	Alice phone	1796403190599	127.0.0.1	Python-urllib/3.13	f
@bob:fixture.local	BOBDEV	Bob desktop	1796403190661	127.0.0.1	Python-urllib/3.13	f
\.


--
-- Data for Name: e2e_cross_signing_keys; Type: TABLE DATA; Schema: synapse; Owner: -
--

COPY synapse.e2e_cross_signing_keys (user_id, keytype, keydata, stream_id, updatable_without_uia_before_ms, instance_name) FROM stdin;
@alice:fixture.local	master	{"user_id":"@alice:fixture.local","usage":["master"],"keys":{"ed25519:2YiukF/ktSOj4nYGkF6XytuUgZ89rv0cBFghLgO1Vg8":"2YiukF/ktSOj4nYGkF6XytuUgZ89rv0cBFghLgO1Vg8"}}	2	\N	master
@alice:fixture.local	self_signing	{"user_id":"@alice:fixture.local","usage":["self_signing"],"keys":{"ed25519:m1B2pjOCSYX8RI6q+H4novEZq4wkkRt5NnmDOiH0BHk":"m1B2pjOCSYX8RI6q+H4novEZq4wkkRt5NnmDOiH0BHk"},"signatures":{"@alice:fixture.local":{"ed25519:2YiukF/ktSOj4nYGkF6XytuUgZ89rv0cBFghLgO1Vg8":"a+buhq1ark8sLuzg2bX/L+YhEFNmCqukHlTU9T7gGY1yndh8VhqQYgGJnAA+ihFR2Z0oRSQVOL9hCmPg6LNNAg"}}}	3	\N	master
@alice:fixture.local	user_signing	{"user_id":"@alice:fixture.local","usage":["user_signing"],"keys":{"ed25519:2pWcvjjLAZ4QBSiIRosg5ZH5QAqso/9APyzASgbRRJY":"2pWcvjjLAZ4QBSiIRosg5ZH5QAqso/9APyzASgbRRJY"},"signatures":{"@alice:fixture.local":{"ed25519:2YiukF/ktSOj4nYGkF6XytuUgZ89rv0cBFghLgO1Vg8":"L2bDqg0ochHby9V6ygpK+6ELhlo7AQPi3GI3OzB3iiFWV/rDmS8CqVtO93SsmEAIYbvkY44yRKt/h2oUtkrcDA"}}}	4	\N	master
@bob:fixture.local	master	{"user_id":"@bob:fixture.local","usage":["master"],"keys":{"ed25519:aBNedkWzv9HuvOD4OqRlpBqZycdE2f5R+httPEEx7zE":"aBNedkWzv9HuvOD4OqRlpBqZycdE2f5R+httPEEx7zE"}}	5	\N	master
@bob:fixture.local	self_signing	{"user_id":"@bob:fixture.local","usage":["self_signing"],"keys":{"ed25519:Cc4rRmC+g02XFKMUP23Kw/eejLz1vxXDtxFYwiTPHG4":"Cc4rRmC+g02XFKMUP23Kw/eejLz1vxXDtxFYwiTPHG4"},"signatures":{"@bob:fixture.local":{"ed25519:aBNedkWzv9HuvOD4OqRlpBqZycdE2f5R+httPEEx7zE":"01yQOdlqRSGPG7q+zPxj7hdeJnko5t0hwBL85DnUi33FSmqQEeF6MrF7SCWhlToLH9l4zI/St+PBHOaHP0hWCQ"}}}	6	\N	master
@bob:fixture.local	user_signing	{"user_id":"@bob:fixture.local","usage":["user_signing"],"keys":{"ed25519:uN3QHUGTiY4V6MX3eoSVy3+LaM+2WLq4g6AwKtNtUIc":"uN3QHUGTiY4V6MX3eoSVy3+LaM+2WLq4g6AwKtNtUIc"},"signatures":{"@bob:fixture.local":{"ed25519:aBNedkWzv9HuvOD4OqRlpBqZycdE2f5R+httPEEx7zE":"ita8dXMkkRdSjhfiIk1bd4DNwNsaE3JAyJSl+C4QvzzFBaFosahjll+Ovphi+HSHJPnSGDf7DlL5gcUePtH2AA"}}}	7	\N	master
\.


--
-- Data for Name: e2e_cross_signing_signatures; Type: TABLE DATA; Schema: synapse; Owner: -
--

COPY synapse.e2e_cross_signing_signatures (user_id, key_id, target_user_id, target_device_id, signature) FROM stdin;
@alice:fixture.local	ed25519:m1B2pjOCSYX8RI6q+H4novEZq4wkkRt5NnmDOiH0BHk	@alice:fixture.local	ALICELAPTOP	LKZNdVy0nCpQXdWsXvlPz7j+nezkkTLkakYXdCpI5tOlRWVQKGL1Y0p/8VNiQQNJEOfiJoDCY2KD3tewZ+8CAw
@alice:fixture.local	ed25519:ALICELAPTOP	@alice:fixture.local	2YiukF/ktSOj4nYGkF6XytuUgZ89rv0cBFghLgO1Vg8	i1oo/H3wVJBIVZl5XuNN2ds8xMF5ce+pY7EwBgmqDL/luDmZglAQZL3fob22okns8wGM2otuozUQ6l8zs4bBBA
@alice:fixture.local	ed25519:2pWcvjjLAZ4QBSiIRosg5ZH5QAqso/9APyzASgbRRJY	@bob:fixture.local	aBNedkWzv9HuvOD4OqRlpBqZycdE2f5R+httPEEx7zE	chplNh1SdqbgOTqt7QKYmEro3M3c4/6aabT4aoVtijSwgbayRTr7xXwVXE/kIrlDd/oRLjsLxULGA7MI0N3bCg
@bob:fixture.local	ed25519:Cc4rRmC+g02XFKMUP23Kw/eejLz1vxXDtxFYwiTPHG4	@bob:fixture.local	BOBDEV	eMpx7EcEtCbf7X8w/MGYAZJFdcD7QJzjjyoTmD7yxw/GtnfXGRJLA0xq27ReTb2RjZEmXgmJpZSpdTwXhqCFBQ
\.


--
-- Data for Name: e2e_device_keys_json; Type: TABLE DATA; Schema: synapse; Owner: -
--

COPY synapse.e2e_device_keys_json (user_id, device_id, ts_added_ms, key_json) FROM stdin;
@alice:fixture.local	ALICEPHONE	1796403190601	{"algorithms":["m.olm.v1.curve25519-aes-sha2","m.megolm.v1.aes-sha2"],"device_id":"ALICEPHONE","keys":{"curve25519:ALICEPHONE":"UGuLHty+O3q4KSH1nuxEP3Vsg/WKnKdLpcxQsTtTch8","ed25519:ALICEPHONE":"YDCV5ITYor6TWDVsKQ+Z285TLdpaBOdNj4pxnGt2QBM"},"signatures":{"@alice:fixture.local":{"ed25519:ALICEPHONE":"ZrXBGu5uVxrpXindgRa0U6ymhrrkDV45kVu70TNSS9lr8+/G4tt8OPrcg1w+kS9L5QMd14z1m1YDV0FkPq8lDw"}},"user_id":"@alice:fixture.local"}
@alice:fixture.local	ALICELAPTOP	1796403190630	{"algorithms":["m.olm.v1.curve25519-aes-sha2","m.megolm.v1.aes-sha2"],"device_id":"ALICELAPTOP","keys":{"curve25519:ALICELAPTOP":"ignW++NiQ+gzhpASFFABzQHGTEd3lv4SINR2bwgF0xQ","ed25519:ALICELAPTOP":"xMn23FDgles9iqGCJz4me8z3tfHHTCw0pCU73ptCfJ8"},"signatures":{"@alice:fixture.local":{"ed25519:ALICELAPTOP":"aOqbvwMPOImtHIGbGhH6r+7ZHSrsV444xjew1GGM8xJwJboqV3PYywJn5s9TO23knEZEjUXMz44QPaTeiITuAQ"}},"user_id":"@alice:fixture.local"}
@bob:fixture.local	BOBDEV	1796403190662	{"algorithms":["m.olm.v1.curve25519-aes-sha2","m.megolm.v1.aes-sha2"],"device_id":"BOBDEV","keys":{"curve25519:BOBDEV":"dKA8UBZGBEioA0sZd3r3YsdTxa2Tg/+QCR7H7X3aukw","ed25519:BOBDEV":"Yf0WKzqlNctlr3psuNGDxaoYYCpU9RUBFiOnZieCGe0"},"signatures":{"@bob:fixture.local":{"ed25519:BOBDEV":"bo/YUHxJjWvyg2jeTWFSDjqEnMrdYVqDjbMpMINkssboGbE7AY4oldDhEL9nLuleOV7RFwIj1teFouO1HAsJDg"}},"user_id":"@bob:fixture.local"}
\.


--
-- Data for Name: e2e_fallback_keys_json; Type: TABLE DATA; Schema: synapse; Owner: -
--

COPY synapse.e2e_fallback_keys_json (user_id, device_id, algorithm, key_id, key_json, used) FROM stdin;
@alice:fixture.local	ALICEPHONE	signed_curve25519	ALICEPHONEFB	{"key":"/zd5u7XSmeqpiEVP67UQcKMw8EsHw7SLbOZrntXnYHU","signatures":{"@alice:fixture.local":{"ed25519:ALICEPHONE":"6muQidm/awKa69d/pXjFdRxlxJ8WNOLI7viDDCFkfyn17vQf6vsev8I8EVfAa4lXSSMpxU8bTa8u/e6Rn1fiDg"}},"fallback":true}	f
@alice:fixture.local	ALICELAPTOP	signed_curve25519	ALICELAPTOPFB	{"key":"GKWjfGnDicGkn26G/7zcLDej9w2obzn2rG0NxwpaHCc","signatures":{"@alice:fixture.local":{"ed25519:ALICELAPTOP":"VjTigIkjm0ep6jPECjOuwsERspUPPM5LQZOjtzKg77nEGyQHoM19ge0aq3z1djtuTRNKgKv4i+iIOER5FP8ZBQ"}},"fallback":true}	f
@bob:fixture.local	BOBDEV	signed_curve25519	BOBDEVFB	{"key":"OqFgiA9HEUaFJMs93EVFJbjyYSMQNHRdvSE0+7DSwws","signatures":{"@bob:fixture.local":{"ed25519:BOBDEV":"pbxt76/SJiWkh3h+La5bw/P3ehVU6kg0bGBJQDKumoEQjv4GhOBs05qitF40TAR768hsLQyYJBNKm+SMdNcrCQ"}},"fallback":true}	f
\.


--
-- Data for Name: e2e_one_time_keys_json; Type: TABLE DATA; Schema: synapse; Owner: -
--

COPY synapse.e2e_one_time_keys_json (user_id, device_id, algorithm, key_id, ts_added_ms, key_json) FROM stdin;
@alice:fixture.local	ALICEPHONE	signed_curve25519	ALICEPHONEOTK0	1796403190601	{"key":"Ty/IIypZYyqrYCGO11jg+4jpeLNINElEj5XnNo5f6Qk","signatures":{"@alice:fixture.local":{"ed25519:ALICEPHONE":"0B7ubG1iETQxH8mhQ0hNmXlu66x2de6WKKQbzuXjjxrQQGF0rm9H7YfpIiXd/vcXU6w9hP8a0GvSXG4bN635AA"}}}
@alice:fixture.local	ALICEPHONE	signed_curve25519	ALICEPHONEOTK1	1796403190601	{"key":"nIJ2GxTYf47ABE8mpWCcROwZ4eHM0O1pjriXX5+iNQU","signatures":{"@alice:fixture.local":{"ed25519:ALICEPHONE":"NhP5sXpE9QPuCLTMHYwS2muj7gmjwdDU59uSi3anHlbM+/9AcF6A2s6PfISH8pYsS66ZnzsF9UHFV5mlcHIrAQ"}}}
@alice:fixture.local	ALICEPHONE	signed_curve25519	ALICEPHONEOTK2	1796403190601	{"key":"Qq9j6uAExqVuIyuSMRRyjWBS2N5riyQfAjJFWNHdKjk","signatures":{"@alice:fixture.local":{"ed25519:ALICEPHONE":"VOUbd4Dn+xB4stWNaVRH5Xph1Inr9hx9BRUIRMOvOvdY6wW+ZgRpw8QOHBSrhfAw+ViLuNBMOWMr26eyK9JBBw"}}}
@alice:fixture.local	ALICELAPTOP	signed_curve25519	ALICELAPTOPOTK1	1796403190630	{"key":"MxEHA1hJmoI0shkWBGyV6qoHfx8pJ9I+n8rtoDpkSko","signatures":{"@alice:fixture.local":{"ed25519:ALICELAPTOP":"zwPFNdwAgAJb+r1IFU0KK5YtKyy/yek7R2MmJNz5sIq2raoL28ZB22ocn9IfnxFK5K59D07s9mL+VxrMWQYJCA"}}}
@alice:fixture.local	ALICELAPTOP	signed_curve25519	ALICELAPTOPOTK2	1796403190630	{"key":"WYcQss7nhwXeoJTxM9P3enZRkDlDM6dvtEsxm1sUCAA","signatures":{"@alice:fixture.local":{"ed25519:ALICELAPTOP":"WJWkeZ0VH8Zn7oa1IlXyIT9N+LgT7GtrCqjOR/Xd7LQr35R9oTKiN3NrI9NkuMTb1NGvp+p8fF+mMXK/mvwdAA"}}}
@bob:fixture.local	BOBDEV	signed_curve25519	BOBDEVOTK0	1796403190662	{"key":"ma3LCFpsGp2Hh+/sKQXQhKND4G9jc/3odZTN3vPGjzM","signatures":{"@bob:fixture.local":{"ed25519:BOBDEV":"gi/ycfljMxxWHjkmT3dGpsA8qKNK9YARoPYn8IG+wJDZHQC6k9/F8yYecns0wY8quCQ3nZrgI8/9PdX//uzcCg"}}}
@bob:fixture.local	BOBDEV	signed_curve25519	BOBDEVOTK1	1796403190662	{"key":"+6186jQfjeznGKZEY4ey4xcKpL5Gce++8vKrGI1I9lA","signatures":{"@bob:fixture.local":{"ed25519:BOBDEV":"Vms46OLyopJhuEgIAlGea+DvbAJzy1x06Xsi9BiIuQGSU8gWgYe5R+OQlpl9QaGMqyE2Yln5TlHjQJ3mkCAlDQ"}}}
@bob:fixture.local	BOBDEV	signed_curve25519	BOBDEVOTK2	1796403190662	{"key":"E0whXgZQLT/+GFfX1XysbG0S1Cxj9J8MDsoo8QthQTA","signatures":{"@bob:fixture.local":{"ed25519:BOBDEV":"d+e/CImsmLsyFqXicQKmk6brD89q8hbadoTEzw0ZD6GecZan74vaxf6Q22zfuNd8Rt2ieLej2ruO7NEfWewSCw"}}}
\.


--
-- Data for Name: e2e_room_keys; Type: TABLE DATA; Schema: synapse; Owner: -
--

COPY synapse.e2e_room_keys (user_id, room_id, session_id, version, first_message_index, forwarded_count, is_verified, session_data) FROM stdin;
@alice:fixture.local	!QKRXeGyjlZUxQjAlFa:fixture.local	session0	2	0	0	t	{"ephemeral":"eph0","ciphertext":"ct0","mac":"mac0"}
@alice:fixture.local	!QKRXeGyjlZUxQjAlFa:fixture.local	session1	2	1	0	f	{"ephemeral":"eph1","ciphertext":"ct1","mac":"mac1"}
\.


--
-- Data for Name: e2e_room_keys_versions; Type: TABLE DATA; Schema: synapse; Owner: -
--

COPY synapse.e2e_room_keys_versions (user_id, version, algorithm, auth_data, deleted, etag) FROM stdin;
@alice:fixture.local	1	m.megolm_backup.v1.curve25519-aes-sha2	{"public_key":"8IH8pLN6DMDyHLp87KP8zZqAdd3JiCaYl0uQflZAzRY"}	1	\N
@alice:fixture.local	2	m.megolm_backup.v1.curve25519-aes-sha2	{"public_key":"8IH8pLN6DMDyHLp87KP8zZqAdd3JiCaYl0uQflZAzRY"}	0	1
\.


--
-- Data for Name: event_json; Type: TABLE DATA; Schema: synapse; Owner: -
--

COPY synapse.event_json (event_id, room_id, internal_metadata, json, format_version) FROM stdin;
$wAaad4uW-AGmlJP8Q_Gj1YRhqerMrDIzjzpwhhK5UZo	!QKRXeGyjlZUxQjAlFa:fixture.local	{"device_id":"ALICELAPTOP"}	{"signatures":{"fixture.local":{"ed25519:a_SQqp":"Ku9niPAtHcqDpDFs8rBJ7R74ch3Q5i5J8vTVccCOLziiczkCpxJ6huUATRdVzvheKSjW/+RVQVyheGn/mHOMCQ"}},"unsigned":{"age_ts":1796403190904},"room_id":"!QKRXeGyjlZUxQjAlFa:fixture.local","auth_events":[],"prev_events":[],"content":{"creator":"@alice:fixture.local","room_version":"10"},"depth":1,"hashes":{"sha256":"uVIaNdPWK1tgnoxI2xy8iQRe+dkIEIt9X1pSjcGkg1c"},"origin_server_ts":1796403190904,"sender":"@alice:fixture.local","state_key":"","type":"m.room.create"}	3
$6_vhtDj_dMJwOIIKXSeIFPHlP3MoHMn_qVC9uOPr-PE	!QKRXeGyjlZUxQjAlFa:fixture.local	{"device_id":"ALICELAPTOP"}	{"signatures":{"fixture.local":{"ed25519:a_SQqp":"b9oZKtfVDHRFKM6XtWSZI5S7dRlSiiHC6JkPse3xZZzLeotIQqdrnlVsAf67oNEEv2Xtdl6OSM9/++IHR04iAQ"}},"unsigned":{"age_ts":1796403191016},"room_id":"!QKRXeGyjlZUxQjAlFa:fixture.local","auth_events":["$wAaad4uW-AGmlJP8Q_Gj1YRhqerMrDIzjzpwhhK5UZo"],"prev_events":["$wAaad4uW-AGmlJP8Q_Gj1YRhqerMrDIzjzpwhhK5UZo"],"content":{"displayname":"alice","membership":"join"},"depth":2,"hashes":{"sha256":"C1IVd2w2YDFIed0kB1HzCbqCMVLQhOjz4A9dM23zaFE"},"origin_server_ts":1796403191016,"sender":"@alice:fixture.local","state_key":"@alice:fixture.local","type":"m.room.member"}	3
$MAb8t6gKC7vmWc-iFeiuqJLY_EMRnapJ6Q48g7Cm_pM	!QKRXeGyjlZUxQjAlFa:fixture.local	{"device_id":"ALICELAPTOP"}	{"signatures":{"fixture.local":{"ed25519:a_SQqp":"S82khP/VQQv4o/e7vgtyVpBmXoxjRLQhprexa4KYlt+cwxM4j7zKBQsWomaNZcMbH6OIiFEVaEPevrbKM27oAQ"}},"unsigned":{"age_ts":1796403191096},"room_id":"!QKRXeGyjlZUxQjAlFa:fixture.local","auth_events":["$6_vhtDj_dMJwOIIKXSeIFPHlP3MoHMn_qVC9uOPr-PE","$wAaad4uW-AGmlJP8Q_Gj1YRhqerMrDIzjzpwhhK5UZo"],"prev_events":["$6_vhtDj_dMJwOIIKXSeIFPHlP3MoHMn_qVC9uOPr-PE"],"content":{"ban":50,"events":{"m.room.avatar":50,"m.room.canonical_alias":50,"m.room.encryption":100,"m.room.history_visibility":100,"m.room.name":50,"m.room.power_levels":100,"m.room.server_acl":100,"m.room.tombstone":100},"events_default":0,"historical":100,"invite":0,"kick":50,"redact":50,"state_default":50,"users":{"@alice:fixture.local":100},"users_default":0},"depth":3,"hashes":{"sha256":"lAEci8mH8FU1LTjag5JZC+3QEs6kchnfVjN8yYH8J2c"},"origin_server_ts":1796403191096,"sender":"@alice:fixture.local","state_key":"","type":"m.room.power_levels"}	3
$D-TGxXmWvv3LNcYsizp5hfoRwozud1LiCoam81pHeRE	!QKRXeGyjlZUxQjAlFa:fixture.local	{"device_id":"ALICELAPTOP"}	{"signatures":{"fixture.local":{"ed25519:a_SQqp":"n+H/ziQzSZX+K6nIPqebMNZb9i8EYdu1ZyM15Z39DHtrzBoY35cL2cqIdVm/Tf7BQ5MhQyN/glut4b4Tr8uMAg"}},"unsigned":{"age_ts":1796403191115},"room_id":"!QKRXeGyjlZUxQjAlFa:fixture.local","auth_events":["$6_vhtDj_dMJwOIIKXSeIFPHlP3MoHMn_qVC9uOPr-PE","$wAaad4uW-AGmlJP8Q_Gj1YRhqerMrDIzjzpwhhK5UZo","$MAb8t6gKC7vmWc-iFeiuqJLY_EMRnapJ6Q48g7Cm_pM"],"prev_events":["$MAb8t6gKC7vmWc-iFeiuqJLY_EMRnapJ6Q48g7Cm_pM"],"content":{"join_rule":"invite"},"depth":4,"hashes":{"sha256":"piy4cVd3lZTPYTz/mim9ycBFsDbFdptc1xR3HVHIBDM"},"origin_server_ts":1796403191115,"sender":"@alice:fixture.local","state_key":"","type":"m.room.join_rules"}	3
$CjyTysgui91t2M-8u9IRExyzLhrpF0ozZQq_Sch2kBY	!QKRXeGyjlZUxQjAlFa:fixture.local	{"device_id":"ALICELAPTOP"}	{"signatures":{"fixture.local":{"ed25519:a_SQqp":"BUOIP7Nvo/r/pCuh4VKRcKmIQMCdYVOb1suajjSF7W6kVbLW8dwyiUWwV6tMwjXh5o1mzIIlmS04tc6NeQY4Dw"}},"unsigned":{"age_ts":1796403191116},"room_id":"!QKRXeGyjlZUxQjAlFa:fixture.local","auth_events":["$6_vhtDj_dMJwOIIKXSeIFPHlP3MoHMn_qVC9uOPr-PE","$wAaad4uW-AGmlJP8Q_Gj1YRhqerMrDIzjzpwhhK5UZo","$MAb8t6gKC7vmWc-iFeiuqJLY_EMRnapJ6Q48g7Cm_pM"],"prev_events":["$D-TGxXmWvv3LNcYsizp5hfoRwozud1LiCoam81pHeRE"],"content":{"history_visibility":"shared"},"depth":5,"hashes":{"sha256":"trwMXD5ncu+AqQ+MEz7yNRRiDJIaukyxwf21k/qVRQ8"},"origin_server_ts":1796403191116,"sender":"@alice:fixture.local","state_key":"","type":"m.room.history_visibility"}	3
$FjlXav247zGkAuzA9BEiBqPgs5iM436WGxz3IotdkjQ	!QKRXeGyjlZUxQjAlFa:fixture.local	{"device_id":"ALICELAPTOP"}	{"signatures":{"fixture.local":{"ed25519:a_SQqp":"6XqfLD5mQ1rETYVinjuML3CYYUa7509NzjqaM6+RtywlfvXpp851P7r5BS2ORBzjUoObsgzU8/tR2G5k+15SAA"}},"unsigned":{"age_ts":1796403191117},"room_id":"!QKRXeGyjlZUxQjAlFa:fixture.local","auth_events":["$6_vhtDj_dMJwOIIKXSeIFPHlP3MoHMn_qVC9uOPr-PE","$wAaad4uW-AGmlJP8Q_Gj1YRhqerMrDIzjzpwhhK5UZo","$MAb8t6gKC7vmWc-iFeiuqJLY_EMRnapJ6Q48g7Cm_pM"],"prev_events":["$CjyTysgui91t2M-8u9IRExyzLhrpF0ozZQq_Sch2kBY"],"content":{"guest_access":"can_join"},"depth":6,"hashes":{"sha256":"AvI04xzDgOgKxQTHdnw4jf+7qcYC5wjK5Gs+h3t82Qs"},"origin_server_ts":1796403191117,"sender":"@alice:fixture.local","state_key":"","type":"m.room.guest_access"}	3
$lwxnIeuuaKECoANFi5NnsTQj1aJjJWlvKzSlWr2ZS7A	!QKRXeGyjlZUxQjAlFa:fixture.local	{"device_id":"ALICELAPTOP"}	{"signatures":{"fixture.local":{"ed25519:a_SQqp":"UhVmQXBrxzyljiLBDFM/2SF05gqoTqAeN/us+3vof9Bg/poSt2shk0dt1xXNJR4ZiJvMyYHGDjLTDCQdE25qDw"}},"unsigned":{"age_ts":1796403191118},"room_id":"!QKRXeGyjlZUxQjAlFa:fixture.local","auth_events":["$6_vhtDj_dMJwOIIKXSeIFPHlP3MoHMn_qVC9uOPr-PE","$wAaad4uW-AGmlJP8Q_Gj1YRhqerMrDIzjzpwhhK5UZo","$MAb8t6gKC7vmWc-iFeiuqJLY_EMRnapJ6Q48g7Cm_pM"],"prev_events":["$FjlXav247zGkAuzA9BEiBqPgs5iM436WGxz3IotdkjQ"],"content":{"name":"Fixture"},"depth":7,"hashes":{"sha256":"qYiQ6tCM16raYnFU2aFZh7VTmqEnysGSsB+bWf3zXLM"},"origin_server_ts":1796403191118,"sender":"@alice:fixture.local","state_key":"","type":"m.room.name"}	3
$ykFfDUH0k2XC_Vp8IKSPhuvUYES1mdmkrZR_o6Ce5rA	!QKRXeGyjlZUxQjAlFa:fixture.local	{"device_id":"ALICELAPTOP"}	{"signatures":{"fixture.local":{"ed25519:a_SQqp":"5RF2d29w8k7sQn4vgP0PasvKaPGy13M7hfRD4Fj4zuNuEGyBxxLzF9VYO4N11SFTj9w1o0xGVMAlkbl599dHDw"}},"unsigned":{"age_ts":1796403191248,"invite_room_state":[{"content":{"creator":"@alice:fixture.local","room_version":"10"},"sender":"@alice:fixture.local","state_key":"","type":"m.room.create"},{"content":{"join_rule":"invite"},"sender":"@alice:fixture.local","state_key":"","type":"m.room.join_rules"},{"content":{"name":"Fixture"},"sender":"@alice:fixture.local","state_key":"","type":"m.room.name"},{"content":{"displayname":"alice","membership":"join"},"sender":"@alice:fixture.local","state_key":"@alice:fixture.local","type":"m.room.member"}]},"room_id":"!QKRXeGyjlZUxQjAlFa:fixture.local","auth_events":["$wAaad4uW-AGmlJP8Q_Gj1YRhqerMrDIzjzpwhhK5UZo","$MAb8t6gKC7vmWc-iFeiuqJLY_EMRnapJ6Q48g7Cm_pM","$6_vhtDj_dMJwOIIKXSeIFPHlP3MoHMn_qVC9uOPr-PE","$D-TGxXmWvv3LNcYsizp5hfoRwozud1LiCoam81pHeRE"],"prev_events":["$lwxnIeuuaKECoANFi5NnsTQj1aJjJWlvKzSlWr2ZS7A"],"content":{"displayname":"bob","membership":"invite"},"depth":8,"hashes":{"sha256":"vKEr4zJp1BBDMCk7T/QsyQ+XE8WkTJKkBXwjVnYdHuE"},"origin_server_ts":1796403191248,"sender":"@alice:fixture.local","state_key":"@bob:fixture.local","type":"m.room.member"}	3
$CSpU3tixU4eZJaWwV1OLmXmDzXtXi88OlGAGzKbBzkY	!QKRXeGyjlZUxQjAlFa:fixture.local	{"device_id":"BOBDEV"}	{"signatures":{"fixture.local":{"ed25519:a_SQqp":"kzfCkEktf/FNA3vhcVWU/P9gRHuILcezfXlcqhwo0LOz9XbBub10uVavdAUfDRNzdyrrT49JF8CyZRwNY1GkAw"}},"unsigned":{"age_ts":1796403191383,"replaces_state":"$ykFfDUH0k2XC_Vp8IKSPhuvUYES1mdmkrZR_o6Ce5rA"},"room_id":"!QKRXeGyjlZUxQjAlFa:fixture.local","auth_events":["$ykFfDUH0k2XC_Vp8IKSPhuvUYES1mdmkrZR_o6Ce5rA","$D-TGxXmWvv3LNcYsizp5hfoRwozud1LiCoam81pHeRE","$wAaad4uW-AGmlJP8Q_Gj1YRhqerMrDIzjzpwhhK5UZo","$MAb8t6gKC7vmWc-iFeiuqJLY_EMRnapJ6Q48g7Cm_pM"],"prev_events":["$ykFfDUH0k2XC_Vp8IKSPhuvUYES1mdmkrZR_o6Ce5rA"],"content":{"displayname":"bob","membership":"join"},"depth":9,"hashes":{"sha256":"MO+vbNDXHZ6w2iozWiDvMPkPwVYR8Z+Hfuz6ZduUf6c"},"origin_server_ts":1796403191383,"sender":"@bob:fixture.local","state_key":"@bob:fixture.local","type":"m.room.member"}	3
$bHZ5XzYBdeNOd19x60XvfCBjLcUqEBw-C5qF4eflDyg	!QKRXeGyjlZUxQjAlFa:fixture.local	{"device_id":"ALICELAPTOP","txn_id":"m1"}	{"signatures":{"fixture.local":{"ed25519:a_SQqp":"yYySDO6QXKstCbN1yM6jwoJuLMRaySd9ekmVdWHkG0BROvkLCoDwdle/SWgckLZzr5QPtX2zgZcCnbSWi4tUAQ"}},"unsigned":{"age_ts":1796403191483},"room_id":"!QKRXeGyjlZUxQjAlFa:fixture.local","auth_events":["$6_vhtDj_dMJwOIIKXSeIFPHlP3MoHMn_qVC9uOPr-PE","$wAaad4uW-AGmlJP8Q_Gj1YRhqerMrDIzjzpwhhK5UZo","$MAb8t6gKC7vmWc-iFeiuqJLY_EMRnapJ6Q48g7Cm_pM"],"prev_events":["$CSpU3tixU4eZJaWwV1OLmXmDzXtXi88OlGAGzKbBzkY"],"content":{"body":"\\u0434\\u043e \\u043f\\u0435\\u0440\\u0435\\u0435\\u0437\\u0434\\u0430","msgtype":"m.text"},"depth":10,"hashes":{"sha256":"UqWFQqYvUThz81ORiTONfYAFRn6iYZtjv9WrSiFSOJw"},"origin_server_ts":1796403191483,"sender":"@alice:fixture.local","type":"m.room.message"}	3
$L1_BxkCDhTf44jbNsypBdFk4wvvSEroc3P_8FDAuUeg	!QKRXeGyjlZUxQjAlFa:fixture.local	{"device_id":"ALICELAPTOP","txn_id":"m2"}	{"signatures":{"fixture.local":{"ed25519:a_SQqp":"+YEKA6z6IOPGOpa9JVaeALyH6ujbhaQDeAq37ZSSBhWLwEY/+v4FbFh+1YK1prlmZmqiMtCkjVfuDLUWRAa7BA"}},"unsigned":{"age_ts":1796403191576},"room_id":"!QKRXeGyjlZUxQjAlFa:fixture.local","auth_events":["$6_vhtDj_dMJwOIIKXSeIFPHlP3MoHMn_qVC9uOPr-PE","$wAaad4uW-AGmlJP8Q_Gj1YRhqerMrDIzjzpwhhK5UZo","$MAb8t6gKC7vmWc-iFeiuqJLY_EMRnapJ6Q48g7Cm_pM"],"prev_events":["$bHZ5XzYBdeNOd19x60XvfCBjLcUqEBw-C5qF4eflDyg"],"content":{"algorithm":"m.megolm.v1.aes-sha2","ciphertext":"Y2lwaGVy","device_id":"ALICELAPTOP","sender_key":"c2s","session_id":"session0"},"depth":11,"hashes":{"sha256":"d6ggxV+EKmB01HnBKJUIsc05qHBg+XL5FQ9NWaWqLe4"},"origin_server_ts":1796403191576,"sender":"@alice:fixture.local","type":"m.room.encrypted"}	3
$Tooy4qzL-y329PJEk50erYWcE51NFmE5tK-J8hpP3hQ	!QKRXeGyjlZUxQjAlFa:fixture.local	{}	{"signatures":{"fixture.local":{"ed25519:a_SQqp":"9PfAZZevcN48fPJ1bGmnJqsT0mUj+eurO0uRsFpHBEqy/p9U3I6lxj0Vjbr/7qhZgCxkxjWd2zH6GJiOXXFvCQ"}},"unsigned":{"age_ts":1796403192016,"replaces_state":"$6_vhtDj_dMJwOIIKXSeIFPHlP3MoHMn_qVC9uOPr-PE"},"room_id":"!QKRXeGyjlZUxQjAlFa:fixture.local","auth_events":["$6_vhtDj_dMJwOIIKXSeIFPHlP3MoHMn_qVC9uOPr-PE","$D-TGxXmWvv3LNcYsizp5hfoRwozud1LiCoam81pHeRE","$wAaad4uW-AGmlJP8Q_Gj1YRhqerMrDIzjzpwhhK5UZo","$MAb8t6gKC7vmWc-iFeiuqJLY_EMRnapJ6Q48g7Cm_pM"],"prev_events":["$L1_BxkCDhTf44jbNsypBdFk4wvvSEroc3P_8FDAuUeg"],"content":{"avatar_url":"mxc://fixture.local/avatar1","displayname":"\\u0410\\u043b\\u0438\\u0441\\u0430","membership":"join"},"depth":12,"hashes":{"sha256":"HiQWnyuqnbNFCvjND6m8zCBw/0ujv5yBVaIXB9kb0+s"},"origin_server_ts":1796403192016,"sender":"@alice:fixture.local","state_key":"@alice:fixture.local","type":"m.room.member"}	3
\.


--
-- Data for Name: event_to_state_groups; Type: TABLE DATA; Schema: synapse; Owner: -
--

COPY synapse.event_to_state_groups (event_id, state_group) FROM stdin;
$wAaad4uW-AGmlJP8Q_Gj1YRhqerMrDIzjzpwhhK5UZo	2
$6_vhtDj_dMJwOIIKXSeIFPHlP3MoHMn_qVC9uOPr-PE	3
$MAb8t6gKC7vmWc-iFeiuqJLY_EMRnapJ6Q48g7Cm_pM	4
$D-TGxXmWvv3LNcYsizp5hfoRwozud1LiCoam81pHeRE	5
$CjyTysgui91t2M-8u9IRExyzLhrpF0ozZQq_Sch2kBY	6
$FjlXav247zGkAuzA9BEiBqPgs5iM436WGxz3IotdkjQ	7
$lwxnIeuuaKECoANFi5NnsTQj1aJjJWlvKzSlWr2ZS7A	8
$ykFfDUH0k2XC_Vp8IKSPhuvUYES1mdmkrZR_o6Ce5rA	9
$CSpU3tixU4eZJaWwV1OLmXmDzXtXi88OlGAGzKbBzkY	10
$bHZ5XzYBdeNOd19x60XvfCBjLcUqEBw-C5qF4eflDyg	10
$L1_BxkCDhTf44jbNsypBdFk4wvvSEroc3P_8FDAuUeg	10
$Tooy4qzL-y329PJEk50erYWcE51NFmE5tK-J8hpP3hQ	11
\.


--
-- Data for Name: events; Type: TABLE DATA; Schema: synapse; Owner: -
--

COPY synapse.events (topological_ordering, event_id, type, room_id, content, unrecognized_keys, processed, outlier, depth, origin_server_ts, received_ts, sender, contains_url, instance_name, stream_ordering, state_key, rejection_reason) FROM stdin;
1	$wAaad4uW-AGmlJP8Q_Gj1YRhqerMrDIzjzpwhhK5UZo	m.room.create	!QKRXeGyjlZUxQjAlFa:fixture.local	\N	\N	t	f	1	1796403190904	1796403190950	@alice:fixture.local	f	master	2		\N
2	$6_vhtDj_dMJwOIIKXSeIFPHlP3MoHMn_qVC9uOPr-PE	m.room.member	!QKRXeGyjlZUxQjAlFa:fixture.local	\N	\N	t	f	2	1796403191016	1796403191040	@alice:fixture.local	f	master	3	@alice:fixture.local	\N
3	$MAb8t6gKC7vmWc-iFeiuqJLY_EMRnapJ6Q48g7Cm_pM	m.room.power_levels	!QKRXeGyjlZUxQjAlFa:fixture.local	\N	\N	t	f	3	1796403191096	1796403191187	@alice:fixture.local	f	master	4		\N
4	$D-TGxXmWvv3LNcYsizp5hfoRwozud1LiCoam81pHeRE	m.room.join_rules	!QKRXeGyjlZUxQjAlFa:fixture.local	\N	\N	t	f	4	1796403191115	1796403191187	@alice:fixture.local	f	master	5		\N
5	$CjyTysgui91t2M-8u9IRExyzLhrpF0ozZQq_Sch2kBY	m.room.history_visibility	!QKRXeGyjlZUxQjAlFa:fixture.local	\N	\N	t	f	5	1796403191116	1796403191187	@alice:fixture.local	f	master	6		\N
6	$FjlXav247zGkAuzA9BEiBqPgs5iM436WGxz3IotdkjQ	m.room.guest_access	!QKRXeGyjlZUxQjAlFa:fixture.local	\N	\N	t	f	6	1796403191117	1796403191187	@alice:fixture.local	f	master	7		\N
7	$lwxnIeuuaKECoANFi5NnsTQj1aJjJWlvKzSlWr2ZS7A	m.room.name	!QKRXeGyjlZUxQjAlFa:fixture.local	\N	\N	t	f	7	1796403191118	1796403191187	@alice:fixture.local	f	master	8		\N
8	$ykFfDUH0k2XC_Vp8IKSPhuvUYES1mdmkrZR_o6Ce5rA	m.room.member	!QKRXeGyjlZUxQjAlFa:fixture.local	\N	\N	t	f	8	1796403191248	1796403191308	@alice:fixture.local	f	master	9	@bob:fixture.local	\N
9	$CSpU3tixU4eZJaWwV1OLmXmDzXtXi88OlGAGzKbBzkY	m.room.member	!QKRXeGyjlZUxQjAlFa:fixture.local	\N	\N	t	f	9	1796403191383	1796403191406	@bob:fixture.local	f	master	10	@bob:fixture.local	\N
10	$bHZ5XzYBdeNOd19x60XvfCBjLcUqEBw-C5qF4eflDyg	m.room.message	!QKRXeGyjlZUxQjAlFa:fixture.local	\N	\N	t	f	10	1796403191483	1796403191518	@alice:fixture.local	f	master	11	\N	\N
11	$L1_BxkCDhTf44jbNsypBdFk4wvvSEroc3P_8FDAuUeg	m.room.encrypted	!QKRXeGyjlZUxQjAlFa:fixture.local	\N	\N	t	f	11	1796403191576	1796403191599	@alice:fixture.local	f	master	12	\N	\N
12	$Tooy4qzL-y329PJEk50erYWcE51NFmE5tK-J8hpP3hQ	m.room.member	!QKRXeGyjlZUxQjAlFa:fixture.local	\N	\N	t	f	12	1796403192016	1796403192086	@alice:fixture.local	f	master	13	@alice:fixture.local	\N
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
bob	bob	\N	@bob:fixture.local	\N
carol	carol	\N	@carol:fixture.local	\N
dave	dave	\N	@dave:fixture.local	\N
eve	eve	\N	@eve:fixture.local	\N
frank	frank	\N	@frank:fixture.local	\N
ldapuser	LDAP User	\N	@ldapuser:fixture.local	\N
alice	Алиса	mxc://fixture.local/avatar1	@alice:fixture.local	\N
\.


--
-- Data for Name: push_rules; Type: TABLE DATA; Schema: synapse; Owner: -
--

COPY synapse.push_rules (id, user_name, rule_id, priority_class, priority, conditions, actions) FROM stdin;
2	@alice:fixture.local	global/override/second	5	0	[{"kind":"event_match","key":"type","pattern":"m.second"}]	[]
3	@alice:fixture.local	global/override/first	5	1	[{"kind":"event_match","key":"type","pattern":"m.first"}]	["notify"]
4	@alice:fixture.local	global/content/coffee	4	0	[{"kind":"event_match","key":"content.body","pattern":"coffee"}]	["notify",{"set_tweak":"highlight"}]
5	@alice:fixture.local	global/room/!QKRXeGyjlZUxQjAlFa:fixture.local	3	0	[{"kind":"event_match","key":"room_id","pattern":"!QKRXeGyjlZUxQjAlFa:fixture.local"}]	[]
6	@alice:fixture.local	global/underride/.m.rule.message	-1	1	[]	[]
\.


--
-- Data for Name: push_rules_enable; Type: TABLE DATA; Schema: synapse; Owner: -
--

COPY synapse.push_rules_enable (id, user_name, rule_id, enabled) FROM stdin;
2	@alice:fixture.local	global/override/second	1
4	@alice:fixture.local	global/content/coffee	1
5	@alice:fixture.local	global/room/!QKRXeGyjlZUxQjAlFa:fixture.local	1
6	@alice:fixture.local	global/override/.m.rule.invite_for_me	0
7	@alice:fixture.local	global/underride/.m.rule.message	1
3	@alice:fixture.local	global/override/first	0
\.


--
-- Data for Name: pushers; Type: TABLE DATA; Schema: synapse; Owner: -
--

COPY synapse.pushers (id, user_name, access_token, profile_tag, kind, app_id, app_display_name, device_display_name, pushkey, ts, lang, data, last_stream_ordering, last_success, failing_since, enabled, device_id, instance_name) FROM stdin;
3	@alice:fixture.local	\N		http	im.vector.app.android	Element	Alice laptop	pushkey-alice-1	1796403191867	ru	{"url":"https://push.example.org/_matrix/push/v1/notify","format":"event_id_only"}	12	\N	\N	t	ALICELAPTOP	master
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
\.


--
-- Data for Name: refresh_tokens; Type: TABLE DATA; Schema: synapse; Owner: -
--

COPY synapse.refresh_tokens (id, user_id, device_id, token, next_token_id, expiry_ts, ultimate_session_expiry_ts) FROM stdin;
2	@alice:fixture.local	ALICEPHONE	syr_YWxpY2U_dSTpKKsMArzdgXOhZSAC_0VRzGX	\N	\N	\N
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
@alice:fixture.local	!QKRXeGyjlZUxQjAlFa:fixture.local	org.example.room.note	8	{"note":"\\u0437\\u0430\\u043c\\u0435\\u0442\\u043a\\u0430"}	\N
\.


--
-- Data for Name: room_aliases; Type: TABLE DATA; Schema: synapse; Owner: -
--

COPY synapse.room_aliases (room_alias, room_id, creator) FROM stdin;
#fixture:fixture.local	!QKRXeGyjlZUxQjAlFa:fixture.local	@alice:fixture.local
\.


--
-- Data for Name: room_memberships; Type: TABLE DATA; Schema: synapse; Owner: -
--

COPY synapse.room_memberships (event_id, user_id, sender, room_id, membership, forgotten, display_name, avatar_url, event_stream_ordering, participant) FROM stdin;
$ykFfDUH0k2XC_Vp8IKSPhuvUYES1mdmkrZR_o6Ce5rA	@bob:fixture.local	@alice:fixture.local	!QKRXeGyjlZUxQjAlFa:fixture.local	invite	0	bob	\N	9	f
$CSpU3tixU4eZJaWwV1OLmXmDzXtXi88OlGAGzKbBzkY	@bob:fixture.local	@bob:fixture.local	!QKRXeGyjlZUxQjAlFa:fixture.local	join	0	bob	\N	10	f
$6_vhtDj_dMJwOIIKXSeIFPHlP3MoHMn_qVC9uOPr-PE	@alice:fixture.local	@alice:fixture.local	!QKRXeGyjlZUxQjAlFa:fixture.local	join	0	alice	\N	3	t
$Tooy4qzL-y329PJEk50erYWcE51NFmE5tK-J8hpP3hQ	@alice:fixture.local	@alice:fixture.local	!QKRXeGyjlZUxQjAlFa:fixture.local	join	0	Алиса	mxc://fixture.local/avatar1	13	f
\.


--
-- Data for Name: room_tags; Type: TABLE DATA; Schema: synapse; Owner: -
--

COPY synapse.room_tags (user_id, room_id, tag, content) FROM stdin;
@alice:fixture.local	!QKRXeGyjlZUxQjAlFa:fixture.local	m.favourite	{"order":0.5}
@alice:fixture.local	!QKRXeGyjlZUxQjAlFa:fixture.local	u.work	{}
\.


--
-- Data for Name: rooms; Type: TABLE DATA; Schema: synapse; Owner: -
--

COPY synapse.rooms (room_id, is_public, creator, room_version, has_auth_chain_index) FROM stdin;
!QKRXeGyjlZUxQjAlFa:fixture.local	f	@alice:fixture.local	10	t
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
\.


--
-- Data for Name: state_groups; Type: TABLE DATA; Schema: synapse; Owner: -
--

COPY synapse.state_groups (id, room_id, event_id) FROM stdin;
1	!QKRXeGyjlZUxQjAlFa:fixture.local	$wAaad4uW-AGmlJP8Q_Gj1YRhqerMrDIzjzpwhhK5UZo
2	!QKRXeGyjlZUxQjAlFa:fixture.local	$wAaad4uW-AGmlJP8Q_Gj1YRhqerMrDIzjzpwhhK5UZo
3	!QKRXeGyjlZUxQjAlFa:fixture.local	$6_vhtDj_dMJwOIIKXSeIFPHlP3MoHMn_qVC9uOPr-PE
4	!QKRXeGyjlZUxQjAlFa:fixture.local	$MAb8t6gKC7vmWc-iFeiuqJLY_EMRnapJ6Q48g7Cm_pM
5	!QKRXeGyjlZUxQjAlFa:fixture.local	$D-TGxXmWvv3LNcYsizp5hfoRwozud1LiCoam81pHeRE
6	!QKRXeGyjlZUxQjAlFa:fixture.local	$CjyTysgui91t2M-8u9IRExyzLhrpF0ozZQq_Sch2kBY
7	!QKRXeGyjlZUxQjAlFa:fixture.local	$FjlXav247zGkAuzA9BEiBqPgs5iM436WGxz3IotdkjQ
8	!QKRXeGyjlZUxQjAlFa:fixture.local	$lwxnIeuuaKECoANFi5NnsTQj1aJjJWlvKzSlWr2ZS7A
9	!QKRXeGyjlZUxQjAlFa:fixture.local	$ykFfDUH0k2XC_Vp8IKSPhuvUYES1mdmkrZR_o6Ce5rA
10	!QKRXeGyjlZUxQjAlFa:fixture.local	$CSpU3tixU4eZJaWwV1OLmXmDzXtXi88OlGAGzKbBzkY
11	!QKRXeGyjlZUxQjAlFa:fixture.local	$Tooy4qzL-y329PJEk50erYWcE51NFmE5tK-J8hpP3hQ
\.


--
-- Data for Name: state_groups_state; Type: TABLE DATA; Schema: synapse; Owner: -
--

COPY synapse.state_groups_state (state_group, room_id, type, state_key, event_id) FROM stdin;
2	!QKRXeGyjlZUxQjAlFa:fixture.local	m.room.create		$wAaad4uW-AGmlJP8Q_Gj1YRhqerMrDIzjzpwhhK5UZo
3	!QKRXeGyjlZUxQjAlFa:fixture.local	m.room.member	@alice:fixture.local	$6_vhtDj_dMJwOIIKXSeIFPHlP3MoHMn_qVC9uOPr-PE
4	!QKRXeGyjlZUxQjAlFa:fixture.local	m.room.power_levels		$MAb8t6gKC7vmWc-iFeiuqJLY_EMRnapJ6Q48g7Cm_pM
5	!QKRXeGyjlZUxQjAlFa:fixture.local	m.room.join_rules		$D-TGxXmWvv3LNcYsizp5hfoRwozud1LiCoam81pHeRE
6	!QKRXeGyjlZUxQjAlFa:fixture.local	m.room.history_visibility		$CjyTysgui91t2M-8u9IRExyzLhrpF0ozZQq_Sch2kBY
7	!QKRXeGyjlZUxQjAlFa:fixture.local	m.room.guest_access		$FjlXav247zGkAuzA9BEiBqPgs5iM436WGxz3IotdkjQ
8	!QKRXeGyjlZUxQjAlFa:fixture.local	m.room.name		$lwxnIeuuaKECoANFi5NnsTQj1aJjJWlvKzSlWr2ZS7A
9	!QKRXeGyjlZUxQjAlFa:fixture.local	m.room.member	@bob:fixture.local	$ykFfDUH0k2XC_Vp8IKSPhuvUYES1mdmkrZR_o6Ce5rA
10	!QKRXeGyjlZUxQjAlFa:fixture.local	m.room.member	@bob:fixture.local	$CSpU3tixU4eZJaWwV1OLmXmDzXtXi88OlGAGzKbBzkY
11	!QKRXeGyjlZUxQjAlFa:fixture.local	m.room.member	@alice:fixture.local	$Tooy4qzL-y329PJEk50erYWcE51NFmE5tK-J8hpP3hQ
\.


--
-- Data for Name: user_filters; Type: TABLE DATA; Schema: synapse; Owner: -
--

COPY synapse.user_filters (user_id, filter_id, filter_json, full_user_id) FROM stdin;
alice	0	\\x7b22726f6f6d223a7b2274696d656c696e65223a7b226c696d6974223a377d7d7d	@alice:fixture.local
\.


--
-- Data for Name: users; Type: TABLE DATA; Schema: synapse; Owner: -
--

COPY synapse.users (name, password_hash, creation_ts, admin, upgrade_ts, is_guest, appservice_id, consent_version, consent_server_notice_sent, user_type, deactivated, shadow_banned, consent_ts, approved, locked, suspended) FROM stdin;
@alice:fixture.local	$2b$12$gRPmFPgeke2LhSJO6tFIQuo0jy2RAOKD2C7vtRCxq8nB8p5/l6M3a	1796403185	0	\N	0	\N	\N	\N	\N	0	f	\N	t	f	f
@bob:fixture.local	$2b$12$vFyc/YQe.SrO2sX2zwl3e.rs12Q9WcI6aEoKSFe.adWMZABXodVhO	1796403185	0	\N	0	\N	\N	\N	\N	0	f	\N	t	f	f
@carol:fixture.local	$2b$12$GKiNiMzmMoZ/r3gFI9DGY.SXTe7IYR7v7SMwyPYNs3stWvaExsKpe	1796403186	1	\N	0	\N	\N	\N	\N	0	f	\N	t	f	f
@dave:fixture.local	\N	1796403186	0	\N	0	\N	\N	\N	\N	1	f	\N	t	f	f
@eve:fixture.local	$2b$12$ZXjSg8KY6iq7Wi.5kdkbN.XEUxvj6Wzj45WH9HYwD2wYUqf4CQUYa	1796403187	0	\N	0	\N	\N	\N	\N	0	f	\N	t	t	f
@frank:fixture.local	$2b$12$UjKSEYmnPJsUz5uYjNgzIuoLvw2NlZEB4w/69XqAy9PyFc6b4IUde	1796403188	0	\N	0	\N	\N	\N	\N	0	t	\N	t	f	f
@ldapuser:fixture.local	\N	1796403188	0	\N	0	\N	\N	\N	\N	0	f	\N	t	f	f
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


