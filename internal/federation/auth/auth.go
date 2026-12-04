// Package auth реализует минимальные auth rules Matrix для комнат v10/v11 (ADR-0007 §4)
// и v12: создание комнаты, членство, power levels. Проверка state
// resolution — отдельный блок (5), здесь только авторизация одного события по auth_events.
//
// Правила v12 (MSC4289, MSC4291): создатели - отправитель m.room.create и
// content.additional_creators, их уровень бесконечен и не записывается в power_levels;
// room_id - хеш m.room.create без серверной части, create не входит в auth_events
// (вызывающий кладет его в состояние сам, как room_state у локальных событий).
package auth

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/aisa-it/syngo/internal/federation/signing"
	"github.com/aisa-it/syngo/internal/powerlevel"
)

// Event — минимальное представление события для проверки.
type Event struct {
	EventID  string
	RoomID   string
	Type     string
	Sender   string
	StateKey *string
	Content  json.RawMessage
	Prev     []string
	Depth    int64
}

// Ошибки авторизации.
var (
	ErrUnauthorized = fmt.Errorf("auth: event is not authorized")
	ErrBadEvent     = fmt.Errorf("auth: malformed event")
)

// CreatorLevel - уровень создателя комнаты v12: бесконечный, выше любого значения
// power_levels (MSC4289).
const CreatorLevel = math.MaxInt

// powerLevels — разобранные m.room.power_levels.
type powerLevels struct {
	Users         map[string]int `json:"users"`
	UsersDefault  *int           `json:"users_default"`
	Events        map[string]int `json:"events"`
	EventsDefault *int           `json:"events_default"`
	StateDefault  *int           `json:"state_default"`
	Ban           *int           `json:"ban"`
	Kick          *int           `json:"kick"`
	Invite        *int           `json:"invite"`
	Redact        *int           `json:"redact"`
	// creators - создатели комнаты v12 с бесконечным уровнем (не из content).
	creators map[string]struct{}
	// raw - content события m.room.power_levels как есть: из него правила
	// изменения уровней берут notifications, которых нет в полях выше.
	raw json.RawMessage
}

// UnmarshalJSON разбирает уровни как int() в Synapse: в комнатах до v10 значения
// бывают строками с числом ("50"). В v10+ такие power_levels не проходят
// авторизацию (validatePowerLevelsContent), поэтому мягкий разбор состояния
// правил v10 не ослабляет. null - как отсутствующий ключ.
func (p *powerLevels) UnmarshalJSON(data []byte) error {
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}

	scalars := map[string]**int{
		"users_default": &p.UsersDefault, "events_default": &p.EventsDefault, "state_default": &p.StateDefault,
		"ban": &p.Ban, "kick": &p.Kick, "invite": &p.Invite, "redact": &p.Redact,
	}

	for key, target := range scalars {
		value, present := raw[key]
		if !present || isJSONNull(value) {
			continue
		}

		level, ok := powerlevel.Parse(value)
		if !ok {
			return fmt.Errorf("power_levels.%s is not a power level", key)
		}

		converted := int(level)
		*target = &converted
	}

	var err error

	if p.Users, err = levelMap(raw["users"], "users"); err != nil {
		return err
	}

	p.Events, err = levelMap(raw["events"], "events")

	return err
}

// levelMap - объект users/events с уровнями (мягкий разбор, как int() в Synapse).
func levelMap(raw json.RawMessage, section string) (map[string]int, error) {
	if len(raw) == 0 || isJSONNull(raw) {
		return nil, nil
	}

	var values map[string]json.RawMessage
	if err := json.Unmarshal(raw, &values); err != nil {
		return nil, fmt.Errorf("power_levels.%s is not an object", section)
	}

	out := make(map[string]int, len(values))

	for key, value := range values {
		level, ok := powerlevel.Parse(value)
		if !ok {
			return nil, fmt.Errorf("power_levels.%s.%s is not a power level", section, key)
		}

		out[key] = int(level)
	}

	return out, nil
}

func isJSONNull(raw json.RawMessage) bool {
	return string(bytes.TrimSpace(raw)) == "null"
}

// IntegerPowerLevels - уровни в power_levels обязаны быть JSON-целыми
// (enforce_int_power_levels в Synapse): комнаты v10 и новее. До v10 допустимы
// строки с числом. Версию дает create из auth-состояния; без него (v12, где
// create вне auth_events) - правила новых версий.
func IntegerPowerLevels(state State) bool {
	return !legacyRoomVersion(state, 10)
}

// KnockRestrictedJoinRule - действует ли join_rule knock_restricted: появился в
// v10 (knock_restricted_join_rule в Synapse); в v9 и раньше это неизвестное
// правило - вход только по приглашению, стучаться нельзя.
func KnockRestrictedJoinRule(state State) bool {
	return !legacyRoomVersion(state, 10)
}

// legacyRoomVersion - комната числовой версии младше since (по create в
// auth-состоянии).
func legacyRoomVersion(state State, since int) bool {
	if state.Create == nil {
		return false
	}

	number, err := strconv.Atoi(createVersion(state.Create.Content))

	return err == nil && number < since
}

// State — авторизационное состояние комнаты, собранное по auth_events.
//
// Allow-список restricted join_rules здесь не нужен: по спеке auth rules
// требуют join_authorised_via_users_server, а членство вступающего в
// allow-комнатах проверяет сервер, который подписывает такой join.
type State struct {
	Create      *Event
	PowerLevels *powerLevels
	JoinRules   string
	// ThirdPartyInvites — content m.room.third_party_invite по токену (state_key).
	// Нужны публичные ключи, которыми подписан third_party_invite приглашения.
	ThirdPartyInvites map[string]json.RawMessage
	Members           map[string]string // userID → membership
}

// BuildState собирает состояние из auth_events (последние события по типу/ключу).
func BuildState(events []Event) (State, error) {
	state := State{Members: map[string]string{}}

	for i := range events {
		ev := events[i]

		switch ev.Type {
		case "m.room.create":
			state.Create = &events[i]
		case "m.room.power_levels":
			var levels powerLevels
			if err := json.Unmarshal(ev.Content, &levels); err != nil {
				return State{}, ErrBadEvent
			}

			levels.raw = ev.Content
			state.PowerLevels = &levels
		case "m.room.third_party_invite":
			if ev.StateKey == nil {
				continue
			}

			if state.ThirdPartyInvites == nil {
				state.ThirdPartyInvites = map[string]json.RawMessage{}
			}

			state.ThirdPartyInvites[*ev.StateKey] = ev.Content
		case "m.room.join_rules":
			var rules struct {
				JoinRule string `json:"join_rule"`
			}
			if err := json.Unmarshal(ev.Content, &rules); err == nil {
				state.JoinRules = rules.JoinRule
			}
		case "m.room.member":
			if ev.StateKey == nil {
				continue
			}

			var content struct {
				Membership string `json:"membership"`
			}
			if err := json.Unmarshal(ev.Content, &content); err == nil {
				state.Members[*ev.StateKey] = content.Membership
			}
		}
	}

	return state, nil
}

// StateKey - ключ состояния комнаты: тип события и state_key.
type StateKey struct {
	Type     string
	StateKey string
}

// AuthTypesForEvent - ключи состояния, которые выбирает алгоритм auth_events
// спецификации (Synapse auth_types_for_event): create (кроме комнат v12),
// power_levels и членство отправителя; для m.room.member еще членство цели,
// join_rules - только для join, invite и knock, m.room.third_party_invite по
// токену приглашения и членство join_authorised_via_users_server для join.
// Один источник для выбора auth_events своих событий и проверки чужих
// (правило 2.b).
func AuthTypesForEvent(ev Event) map[StateKey]struct{} {
	if ev.Type == "m.room.create" {
		return map[StateKey]struct{}{}
	}

	out := map[StateKey]struct{}{
		{Type: "m.room.power_levels"}:                {},
		{Type: "m.room.member", StateKey: ev.Sender}: {},
	}

	if !IsCreateHashRoomID(ev.RoomID) {
		out[StateKey{Type: "m.room.create"}] = struct{}{}
	}

	if ev.Type != "m.room.member" || ev.StateKey == nil {
		return out
	}

	var content struct {
		Membership       string `json:"membership"`
		ThirdPartyInvite *struct {
			Signed struct {
				Token string `json:"token"`
			} `json:"signed"`
		} `json:"third_party_invite"`
		Authorising string `json:"join_authorised_via_users_server"`
	}

	_ = json.Unmarshal(ev.Content, &content)

	switch content.Membership {
	case "join", "invite", "knock":
		out[StateKey{Type: "m.room.join_rules"}] = struct{}{}
	}

	out[StateKey{Type: "m.room.member", StateKey: *ev.StateKey}] = struct{}{}

	if content.Membership == "invite" && content.ThirdPartyInvite != nil {
		out[StateKey{Type: "m.room.third_party_invite", StateKey: content.ThirdPartyInvite.Signed.Token}] = struct{}{}
	}

	if content.Membership == "join" && content.Authorising != "" {
		out[StateKey{Type: "m.room.member", StateKey: content.Authorising}] = struct{}{}
	}

	return out
}

// allowedAuthTypes — типы событий, которые по спеке могут быть в auth_events.
var allowedAuthTypes = map[string]struct{}{
	"m.room.create":             {},
	"m.room.power_levels":       {},
	"m.room.join_rules":         {},
	"m.room.member":             {},
	"m.room.third_party_invite": {},
}

// ValidateAuthEvents проверяет сам набор auth_events события: без дублей, только
// из той же комнаты, только разрешённых типов, с create и собственным membership
// отправителя. Раньше принимался любой набор, и пир мог прислать событие с
// auth_events чужой комнаты или без create. В комнате v12 (room_id без
// домена) create, наоборот, в auth_events запрещен.
func ValidateAuthEvents(ev Event, authEvents []Event) error {
	if ev.Type == "m.room.create" {
		return nil
	}

	hashRoom := IsCreateHashRoomID(ev.RoomID)

	// В v12 create в auth_events не входит: у первого события создателя (его
	// join) набор пуст.
	if len(authEvents) == 0 && !hashRoom {
		return fmt.Errorf("%w: empty auth_events", ErrUnauthorized)
	}

	seen := make(map[string]struct{}, len(authEvents))

	// Спека, правило 2.a: два auth-события с одной парой (type, state_key) -
	// отказ. BuildState берет последнее из них, и отправитель мог сослаться на
	// старые power_levels рядом с текущими.
	seenKeys := make(map[[2]string]struct{}, len(authEvents))

	// Правило 2.b: только ключи алгоритма выбора auth_events. Synapse
	// отвергает, например, join_rules в auth_events leave или ban.
	expected := AuthTypesForEvent(ev)

	var hasCreate bool

	for i := range authEvents {
		authEvent := authEvents[i]

		if authEvent.EventID != "" {
			if _, dup := seen[authEvent.EventID]; dup {
				return fmt.Errorf("%w: duplicate auth_events %s", ErrUnauthorized, authEvent.EventID)
			}

			seen[authEvent.EventID] = struct{}{}
		}

		stateKey := ""
		if authEvent.StateKey != nil {
			stateKey = *authEvent.StateKey
		}

		key := [2]string{authEvent.Type, stateKey}
		if _, dup := seenKeys[key]; dup {
			return fmt.Errorf("%w: duplicate auth_events for (%s, %q)", ErrUnauthorized, authEvent.Type, stateKey)
		}

		seenKeys[key] = struct{}{}

		// create проверяется ниже отдельно (в v12 он запрещен, иначе обязателен).
		if authEvent.Type != "m.room.create" {
			if _, ok := expected[StateKey{Type: authEvent.Type, StateKey: stateKey}]; !ok {
				return fmt.Errorf("%w: unexpected auth_event for (%s, %q)", ErrUnauthorized, authEvent.Type, stateKey)
			}
		}

		if authEvent.RoomID != ev.RoomID {
			return fmt.Errorf("%w: auth_event %s from another room", ErrUnauthorized, authEvent.EventID)
		}

		if _, ok := allowedAuthTypes[authEvent.Type]; !ok {
			return fmt.Errorf("%w: auth_event %s of type %q", ErrUnauthorized, authEvent.EventID, authEvent.Type)
		}

		if authEvent.Type == "m.room.create" {
			hasCreate = true
		}
	}

	if hasCreate && hashRoom {
		return fmt.Errorf("%w: m.room.create in auth_events of v12 room", ErrUnauthorized)
	}

	if !hasCreate && !hashRoom {
		return fmt.Errorf("%w: auth_events without m.room.create", ErrUnauthorized)
	}

	// Собственный membership отправителя обязателен (кроме самого create и
	// приглашения отправителем себя — его запрещает checkInvite). Первый вход
	// или knock за себя членства еще не имеет: по алгоритму выбора auth_events
	// оно включается, только если есть (иначе в публичную комнату по
	// федерации было не войти без приглашения).
	if firstSelfMembership(ev) {
		return nil
	}

	for i := range authEvents {
		authEvent := authEvents[i]

		if authEvent.Type == "m.room.member" && authEvent.StateKey != nil && *authEvent.StateKey == ev.Sender {
			return nil
		}
	}

	return fmt.Errorf("%w: auth_events without sender membership", ErrUnauthorized)
}

// firstSelfMembership - join или knock отправителя за себя: событие, у
// которого собственного членства в auth_events может не быть.
func firstSelfMembership(ev Event) bool {
	if ev.Type != "m.room.member" || ev.StateKey == nil || *ev.StateKey != ev.Sender {
		return false
	}

	var content struct {
		Membership string `json:"membership"`
	}

	if err := json.Unmarshal(ev.Content, &content); err != nil {
		return false
	}

	return content.Membership == "join" || content.Membership == "knock"
}

// Check проверяет, авторизовано ли событие текущим состоянием.
//
// Минимальные правила v10/v11:
//   - m.room.create: без prev_events, домен sender'а = домен room_id;
//   - m.room.member: join по invite/public, leave для себя, kick/ban по power levels;
//   - m.room.power_levels: только участник с достаточным power level;
//   - прочие события: sender должен быть в комнате (join), state-события — power >= state_default.
func Check(ev Event, state State) error {
	if state.Create == nil {
		return fmt.Errorf("%w: no m.room.create in auth chain", ErrUnauthorized)
	}

	if ev.RoomID == "" || ev.Sender == "" {
		return ErrBadEvent
	}

	if ev.Type == "m.room.create" {
		if len(ev.Prev) > 0 {
			return fmt.Errorf("%w: create with prev_events", ErrUnauthorized)
		}

		// v12: room_id - хеш самого create, домена в нем нет; дополнительные
		// создатели обязаны быть корректными user_id.
		if CreatorsPrivileged(createVersion(ev.Content)) {
			return checkAdditionalCreators(ev.Content)
		}

		if domain(ev.Sender) != domain(ev.RoomID) {
			return fmt.Errorf("%w: create sender domain mismatch", ErrUnauthorized)
		}

		// creator в content, если есть, обязан совпадать с отправителем (v10; в v11
		// поля может не быть). Иначе пир назначает «создателя» из воздуха.
		var create struct {
			Creator  string `json:"creator"`
			Federate *bool  `json:"m.federate"`
		}

		if err := json.Unmarshal(ev.Content, &create); err != nil {
			return ErrBadEvent
		}

		if create.Creator != "" && create.Creator != ev.Sender {
			return fmt.Errorf("%w: create.creator %q != sender %q", ErrUnauthorized, create.Creator, ev.Sender)
		}

		return nil
	}

	// m.federate=false в create запрещает события с других серверов (спека v10+).
	if !federated(state, ev) {
		return fmt.Errorf("%w: room is not federated", ErrUnauthorized)
	}

	levels := effectiveLevels(state)
	senderLevel := levels.level(ev.Sender)

	// До появления m.room.power_levels создатель комнаты неявно имеет 100 (как в спеке);
	// в v12 его уровень и так бесконечен (levels.creators).
	if state.PowerLevels == nil && state.Create != nil && ev.Sender == creatorOf(state.Create) && senderLevel < 100 {
		senderLevel = 100
	}

	switch ev.Type {
	case "m.room.member":
		return checkMembership(ev, state, levels, senderLevel)
	case "m.room.power_levels":
		if state.Members[ev.Sender] != "join" {
			return fmt.Errorf("%w: sender is not joined", ErrUnauthorized)
		}

		// Synapse: требуемый уровень для power_levels = events["m.room.power_levels"],
		// иначе state_default (50), как get_send_level в event_auth.py.
		required := levels.stateDefault()

		if custom, ok := levels.Events["m.room.power_levels"]; ok {
			required = custom
		}

		if senderLevel < required {
			return fmt.Errorf("%w: power level %d < %d for power_levels", ErrUnauthorized, senderLevel, required)
		}

		return validatePowerLevelsContent(ev, levels, senderLevel, state.PowerLevels != nil, IntegerPowerLevels(state))
	case "m.room.third_party_invite":
		if state.Members[ev.Sender] != "join" {
			return fmt.Errorf("%w: sender is not joined", ErrUnauthorized)
		}

		// По спеке третьесторонний invite создаёт участник с invite-уровнем,
		// а не с state_default.
		return requireLevel(senderLevel, levels.invite(), "m.room.third_party_invite")
	default:
		// m.room.redaction идет сюда же: с комнат v3 правило redact-уровня не
		// входит в auth rules, нужен только уровень отправки. «Свое событие или
		// redact-уровень» проверяется при применении (store.applyRedactionTx,
		// core.RoomService.Redact), как recheck_redaction в Synapse.
		if state.Members[ev.Sender] != "join" {
			return fmt.Errorf("%w: sender is not joined", ErrUnauthorized)
		}

		// Порог зависит от вида события: для state — state_default, для обычных
		// (m.room.message и прочие) — events_default. Раньше для не-state событий
		// проверка не выполнялась вовсе, поэтому забаненный или понижённый
		// участник мог слать сообщения.
		required := levels.eventsDefault()

		if ev.StateKey != nil {
			required = levels.stateDefault()
		}

		if custom, ok := levels.Events[ev.Type]; ok {
			required = custom
		}

		if senderLevel < required {
			return fmt.Errorf("%w: power level %d < %d for %s", ErrUnauthorized, senderLevel, required, ev.Type)
		}

		// Спека: state_key, начинающийся с «@», принадлежит этому пользователю -
		// чужое такое состояние менять нельзя.
		if ev.StateKey != nil && strings.HasPrefix(*ev.StateKey, "@") && *ev.StateKey != ev.Sender {
			return fmt.Errorf("%w: state_key %q belongs to another user", ErrUnauthorized, *ev.StateKey)
		}

		return nil
	}
}

// SendLevel - уровень, нужный для отправки события типа eventType (events[type],
// иначе events_default или state_default), как get_send_level в Synapse.
func SendLevel(state State, eventType string, isState bool) int {
	if state.PowerLevels == nil {
		return 0 // без power_levels в Synapse любой уровень отправки - 0
	}

	if custom, ok := state.PowerLevels.Events[eventType]; ok {
		return custom
	}

	if isState {
		return state.PowerLevels.stateDefault()
	}

	return state.PowerLevels.eventsDefault()
}

// Level — эффективный power level пользователя в состоянии комнаты.
// До появления power_levels создатель неявно имеет 100; в v12 создатели имеют
// CreatorLevel всегда.
func Level(state State, userID string) int {
	if _, ok := Creators(state)[userID]; ok {
		return CreatorLevel
	}

	if state.PowerLevels == nil {
		if state.Create != nil && creatorOf(state.Create) == userID {
			return 100
		}

		return 0
	}

	return state.PowerLevels.level(userID)
}

// PowerLevelFor — требуемый уровень действия (ban, kick, redact, invite) из power_levels.
// Второе значение — задан ли уровень явно (иначе действует дефолт 50).
func PowerLevelFor(state State, action string) (int, bool) {
	if state.PowerLevels == nil {
		return 50, false
	}

	levels := state.PowerLevels

	switch action {
	case "ban":
		if levels.Ban != nil {
			return *levels.Ban, true
		}
	case "kick":
		if levels.Kick != nil {
			return *levels.Kick, true
		}
	case "redact":
		if levels.Redact != nil {
			return *levels.Redact, true
		}
	case "invite":
		if levels.Invite != nil {
			return *levels.Invite, true
		}
	}

	return 50, false
}

// checkMembership проверяет переходы membership.
func checkMembership(ev Event, state State, levels *powerLevels, senderLevel int) error {
	if ev.StateKey == nil {
		return fmt.Errorf("%w: membership event without state_key", ErrBadEvent)
	}

	target := *ev.StateKey
	joining := target == ev.Sender

	var content struct {
		Membership string `json:"membership"`
	}

	if err := json.Unmarshal(ev.Content, &content); err != nil {
		return ErrBadEvent
	}

	switch content.Membership {
	case "join":
		if !joining {
			return fmt.Errorf("%w: cannot join for another user", ErrUnauthorized)
		}

		// Бан блокирует вход даже в публичную комнату: раньше проверялся только
		// join_rule, и забаненный входил обратно.
		if state.Members[target] == "ban" {
			return fmt.Errorf("%w: banned user cannot join", ErrUnauthorized)
		}

		switch state.Members[target] {
		case "join", "invite":
			return nil
		}

		// Создатель входит без приглашения только первым событием после
		// m.room.create (единственное prev_event - create). Иначе выгнанный или
		// вышедший создатель возвращался в invite-only комнату когда угодно.
		if creatorFirstJoin(ev, state, target) {
			return nil
		}

		// По умолчанию join_rule = invite (как в спеке и Synapse): пустое значение
		// не означает «публичная комната».
		if state.JoinRules == "public" {
			return nil
		}

		// restricted: вход разрешён, если join подписан авторизующим участником
		// (join_authorised_via_users_server) с достаточным уровнем. Списки allow
		// проверяются при сборке состояния комнаты — здесь их нет.
		if state.JoinRules == "restricted" || (state.JoinRules == "knock_restricted" && KnockRestrictedJoinRule(state)) {
			return checkRestrictedJoin(ev, state, levels, target)
		}

		return fmt.Errorf("%w: join requires invite", ErrUnauthorized)
	case "leave":
		if joining {
			// Свой leave - только из invite, join или knock: забаненный не снимает
			// бан выходом, а выход без членства ничего не значит (спека 4.e.i).
			switch state.Members[target] {
			case "invite", "join", "knock":
				return nil
			}

			return fmt.Errorf("%w: cannot leave in state %q", ErrUnauthorized, state.Members[target])
		}

		// Кик и снятие бана делает только участник комнаты (спека 4.e.ii).
		if state.Members[ev.Sender] != "join" {
			return fmt.Errorf("%w: sender is not joined", ErrUnauthorized)
		}

		// Снятие бана - еще и порог ban (4.e.iii).
		if state.Members[target] == "ban" {
			if err := requireLevel(senderLevel, levels.banDuration(), "unban"); err != nil {
				return err
			}
		}

		// Порог kick и отправитель СТРОГО выше цели при любом текущем членстве
		// цели, в том числе leave или его отсутствии (4.e.iv): иначе равный по
		// уровню участник выкидывает другого.
		if err := requireLevel(senderLevel, levels.kick(), "leave (kick) for another user"); err != nil {
			return err
		}

		return requireHigher(senderLevel, levels.level(target), "kick")
	case "ban":
		// Банит только участник комнаты (спека 4.f.i): иначе вышедший бывший
		// модератор, чей уровень остался в power_levels, банил бы участников.
		if state.Members[ev.Sender] != "join" {
			return fmt.Errorf("%w: sender is not joined", ErrUnauthorized)
		}

		if err := requireLevel(senderLevel, levels.banDuration(), "ban"); err != nil {
			return err
		}

		// Банить можно только того, кто строго ниже по уровню.
		return requireHigher(senderLevel, levels.level(target), "ban")
	case "invite":
		return checkInvite(ev, state, levels, senderLevel, target)
	case "knock":
		if state.JoinRules != "knock" && (state.JoinRules != "knock_restricted" || !KnockRestrictedJoinRule(state)) {
			return fmt.Errorf("%w: knock is not allowed by join rules", ErrUnauthorized)
		}

		// Стучаться можно только за себя (спека 4.g.ii).
		if !joining {
			return fmt.Errorf("%w: cannot knock for another user", ErrUnauthorized)
		}

		switch state.Members[target] {
		case "ban", "invite", "join":
			return fmt.Errorf("%w: cannot knock in state %q", ErrUnauthorized, state.Members[target])
		}

		return nil
	default:
		return fmt.Errorf("%w: unknown membership %q", ErrBadEvent, content.Membership)
	}
}

// federated сообщает, разрешает ли комната федерацию: m.federate=false в create
// запрещает события с серверов, отличных от сервера комнаты.
func federated(state State, ev Event) bool {
	if state.Create == nil {
		return true
	}

	var create struct {
		Federate *bool `json:"m.federate"`
	}

	if err := json.Unmarshal(state.Create.Content, &create); err != nil || create.Federate == nil {
		return true
	}

	if *create.Federate {
		return true
	}

	// В v12 у room_id нет домена: сервер комнаты - сервер создателя.
	if IsCreateHashRoomID(ev.RoomID) {
		return domain(ev.Sender) == domain(state.Create.Sender)
	}

	return domain(ev.Sender) == domain(ev.RoomID)
}

// creatorFirstJoin - join создателя комнаты сразу после m.room.create: его
// единственное prev_event - create (спека 4.c.i, Synapse
// _is_membership_change_allowed).
func creatorFirstJoin(ev Event, state State, target string) bool {
	if state.Create == nil || creatorOf(state.Create) != target || len(ev.Prev) != 1 {
		return false
	}

	createID := state.Create.EventID
	if createID == "" && IsCreateHashRoomID(ev.RoomID) {
		// v12: event_id create - room_id с «$» вместо «!» (MSC4291).
		createID = "$" + ev.RoomID[1:]
	}

	return createID != "" && ev.Prev[0] == createID
}

// checkRestrictedJoin проверяет вход в restricted-комнату того, кто еще не
// joined и не приглашен.
//
// По спеке (4.c.v) нужен join_authorised_via_users_server: этот пользователь
// должен быть в комнате и иметь уровень не ниже invite. Членство вступающего в
// комнатах allow-списка auth rules не проверяют: это делает сервер
// авторизующего, прежде чем подписать join (make_join/send_join или локальный
// join).
func checkRestrictedJoin(ev Event, state State, levels *powerLevels, target string) error {
	var content struct {
		Authorised string `json:"join_authorised_via_users_server"`
	}

	if err := json.Unmarshal(ev.Content, &content); err != nil {
		return ErrBadEvent
	}

	if content.Authorised == "" {
		return fmt.Errorf("%w: restricted join without join_authorised_via_users_server", ErrUnauthorized)
	}

	if state.Members[content.Authorised] != "join" {
		return fmt.Errorf("%w: authorising user %s is not joined", ErrUnauthorized, content.Authorised)
	}

	if target == content.Authorised {
		return fmt.Errorf("%w: user cannot authorise own join", ErrUnauthorized)
	}

	if level := levels.level(content.Authorised); level < levels.invite() {
		return fmt.Errorf("%w: authorising user level %d < invite %d",
			ErrUnauthorized, level, levels.invite())
	}

	return nil
}

// checkInvite проверяет приглашение: отправитель в комнате, хватает invite-уровня,
// цель не забанена и ещё не в комнате. Раньше invite разрешался безусловно.
func checkInvite(ev Event, state State, levels *powerLevels, senderLevel int, target string) error {
	// Третьесторонний invite (спека v10/v11): приглашение подтверждено подписанным
	// third_party_invite, поэтому уровень invite не проверяется, но структура и
	// совпадение mxid с целью обязательны.
	if thirdPartyInvite(ev.Content) != nil {
		return validateThirdPartyInvite(ev, state, target)
	}

	if target == ev.Sender {
		return fmt.Errorf("%w: cannot invite yourself", ErrUnauthorized)
	}

	if state.Members[ev.Sender] != "join" {
		return fmt.Errorf("%w: inviter is not joined", ErrUnauthorized)
	}

	switch state.Members[target] {
	case "ban":
		return fmt.Errorf("%w: cannot invite banned user", ErrUnauthorized)
	case "join":
		return fmt.Errorf("%w: user already joined", ErrUnauthorized)
	}

	// Повторный invite уже приглашенного проверяется так же: спека и Synapse
	// отвергают только joined и забаненных, а invite-уровень нужен всегда.
	if err := requireLevel(senderLevel, levels.invite(), "invite"); err != nil {
		return err
	}

	return nil
}

// requireHigher требует, чтобы отправитель был строго выше цели по power level:
// иначе равный по уровню участник кикает или банит другого.
func requireHigher(senderLevel, targetLevel int, action string) error {
	if senderLevel <= targetLevel {
		return fmt.Errorf("%w: %s requires sender level > target (%d <= %d)",
			ErrUnauthorized, action, senderLevel, targetLevel)
	}

	return nil
}

// requireLevel проверяет достаточность power level.
func requireLevel(senderLevel, required int, action string) error {
	if senderLevel < required {
		return fmt.Errorf("%w: %s requires %d, sender has %d", ErrUnauthorized, action, required, senderLevel)
	}

	return nil
}

// level возвращает power level пользователя (с учётом users_default и создателей v12).
func (p *powerLevels) level(userID string) int {
	if _, ok := p.creators[userID]; ok {
		return CreatorLevel
	}

	if p.Users != nil {
		if level, ok := p.Users[userID]; ok {
			return level
		}
	}

	if p.UsersDefault != nil {
		return *p.UsersDefault
	}

	return 0
}

func (p *powerLevels) eventsDefault() int {
	if p.EventsDefault != nil {
		return *p.EventsDefault
	}

	return 0
}

func (p *powerLevels) stateDefault() int {
	if p.StateDefault != nil {
		return *p.StateDefault
	}

	return 50
}

func (p *powerLevels) kick() int {
	if p.Kick != nil {
		return *p.Kick
	}

	return 50
}

func (p *powerLevels) invite() int {
	if p.Invite != nil {
		return *p.Invite
	}

	return 0
}

func (p *powerLevels) banDuration() int {
	if p.Ban != nil {
		return *p.Ban
	}

	return 50
}

// creatorOf - создатель комнаты: creator из content m.room.create, а если поля
// нет (v11 убрал его из content), отправитель m.room.create.
func creatorOf(create *Event) string {
	var parsed struct {
		Creator string `json:"creator"`
	}

	if err := json.Unmarshal(create.Content, &parsed); err == nil && parsed.Creator != "" {
		return parsed.Creator
	}

	return create.Sender
}

// domain возвращает домен из идентификатора (@user:domain / !room:domain).
func domain(id string) string {
	if _, d, found := strings.Cut(id, ":"); found {
		return d
	}

	return ""
}

// validatePowerLevelsContent проверяет правила спеки для события m.room.power_levels:
// значения - уровни (в v10+ только JSON-целые, раньше и строки с числом, как
// int() в Synapse), ключи users - валидные user_id, и никто не может выдать
// уровень выше своего или изменить уровень участника не ниже своего.
func validatePowerLevelsContent(ev Event, current *powerLevels, senderLevel int, hasPrevious, integerOnly bool) error {
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(ev.Content, &raw); err != nil {
		return fmt.Errorf("%w: power_levels content is not an object", ErrBadEvent)
	}

	if integerOnly {
		if err := requireIntegerLevels(raw); err != nil {
			return err
		}
	}

	next, err := parseLevelValues(raw)
	if err != nil {
		return err
	}

	for userID := range next.users {
		if !strings.HasPrefix(userID, "@") || !strings.Contains(userID, ":") {
			return fmt.Errorf("%w: invalid user id %q in power_levels", ErrBadEvent, userID)
		}

		// v12: уровень создателя не задается в power_levels.
		if _, creator := current.creators[userID]; creator {
			return fmt.Errorf("%w: room creator %s in power_levels.users", ErrUnauthorized, userID)
		}
	}

	// Спека 9.iv: первые power_levels комнаты ограничены только форматом.
	if !hasPrevious {
		return nil
	}

	old := current.values()

	// v12: записи создателей в users не действуют (их уровень бесконечен) -
	// убрать такую запись можно.
	for creator := range current.creators {
		delete(old.users, creator)
	}

	return checkLevelChanges(ev.Sender, int64(senderLevel), old, next)
}

// requireIntegerLevels - правила v10 (enforce_int_power_levels): скаляры,
// значения users, events и notifications - JSON-целые, не строки.
func requireIntegerLevels(raw map[string]json.RawMessage) error {
	for field, value := range raw {
		switch field {
		case "users", "events":
			continue
		case "notifications":
			// notifications - объект уровней (room и др.), значения - целые числа
			// (объект целиком отклонялся как «не число», Complement
			// TestDemotingUsersViaUsersDefault).
			var levels map[string]json.RawMessage
			if json.Unmarshal(value, &levels) != nil {
				return fmt.Errorf("%w: power_levels.notifications must be an object", ErrBadEvent)
			}

			for key, level := range levels {
				if !powerlevel.IsInteger(level) {
					return fmt.Errorf("%w: power_levels.notifications.%s must be an integer", ErrBadEvent, key)
				}
			}

			continue
		}

		// Именованные уровни - только целые (type(v) is int в Synapse: ни строка,
		// ни true, ни null).
		if _, named := namedLevels[field]; named {
			if !powerlevel.IsInteger(value) {
				return fmt.Errorf("%w: power_levels.%s must be an integer", ErrBadEvent, field)
			}

			continue
		}

		trimmed := bytes.TrimSpace(value)
		if len(trimmed) > 0 && (trimmed[0] == '"' || trimmed[0] == '{' || trimmed[0] == '[') {
			return fmt.Errorf("%w: power_levels.%s must be an integer", ErrBadEvent, field)
		}
	}

	// Значения users и events - целые числа (спека 9.ii-iii).
	for _, section := range []string{"users", "events"} {
		if err := requireIntegerValues(raw[section], section); err != nil {
			return err
		}
	}

	return nil
}

// namedLevels - скалярные уровни power_levels, которые v10 требует целыми.
var namedLevels = map[string]struct{}{
	"users_default": {}, "events_default": {}, "state_default": {},
	"ban": {}, "redact": {}, "kick": {}, "invite": {},
}

// parseLevelValues - записанные в content уровни (int() в Synapse): скаляр
// или значение users/events/notifications, которое не разбирается в целое, -
// ошибка формата. null - как отсутствующий ключ.
func parseLevelValues(raw map[string]json.RawMessage) (levelValues, error) {
	next := levelValues{
		scalars: map[string]*int64{}, users: map[string]int64{}, events: map[string]int64{},
		notifications: map[string]int64{},
	}

	for field := range namedLevels {
		value, present := raw[field]
		if !present || isJSONNull(value) {
			continue
		}

		level, ok := powerlevel.Parse(value)
		if !ok {
			return levelValues{}, fmt.Errorf("%w: power_levels.%s is not an integer", ErrBadEvent, field)
		}

		next.scalars[field] = &level
	}

	sections := map[string]map[string]int64{"users": next.users, "events": next.events, "notifications": next.notifications}

	for section, out := range sections {
		value, present := raw[section]
		if !present || isJSONNull(value) {
			continue
		}

		var values map[string]json.RawMessage
		if json.Unmarshal(value, &values) != nil {
			return levelValues{}, fmt.Errorf("%w: power_levels.%s must be an object", ErrBadEvent, section)
		}

		for key, item := range values {
			level, ok := powerlevel.Parse(item)
			if !ok {
				return levelValues{}, fmt.Errorf("%w: power_levels.%s.%s is not an integer", ErrBadEvent, section, key)
			}

			out[key] = level
		}
	}

	return next, nil
}

// levelValues - уровни из content m.room.power_levels так, как они записаны:
// ключа нет - нет и значения (дефолт не подставляется), как в Synapse
// _check_power_levels.
type levelValues struct {
	scalars       map[string]*int64
	users         map[string]int64
	events        map[string]int64
	notifications map[string]int64
}

// values - записанные уровни текущих power_levels: скаляры-указатели и карты
// users/events разобраны из content без подстановки дефолтов; notifications
// берутся из исходного content (нечисловые значения пропускаются).
func (p *powerLevels) values() levelValues {
	scalar := func(value *int) *int64 {
		if value == nil {
			return nil
		}

		converted := int64(*value)

		return &converted
	}

	out := levelValues{
		scalars: map[string]*int64{
			"ban": scalar(p.Ban), "kick": scalar(p.Kick), "redact": scalar(p.Redact), "invite": scalar(p.Invite),
			"events_default": scalar(p.EventsDefault), "state_default": scalar(p.StateDefault),
			"users_default": scalar(p.UsersDefault),
		},
		users:  make(map[string]int64, len(p.Users)),
		events: make(map[string]int64, len(p.Events)),
	}

	for userID, level := range p.Users {
		out.users[userID] = int64(level)
	}

	for eventType, level := range p.Events {
		out.events[eventType] = int64(level)
	}

	var raw map[string]json.RawMessage
	if json.Unmarshal(p.raw, &raw) == nil {
		out.notifications = notificationLevels(raw["notifications"])
	}

	return out
}

// notificationLevels - целочисленные значения объекта notifications.
func notificationLevels(raw json.RawMessage) map[string]int64 {
	var values map[string]json.RawMessage
	if len(raw) == 0 || json.Unmarshal(raw, &values) != nil {
		return nil
	}

	out := make(map[string]int64, len(values))

	for key, value := range values {
		if number, ok := powerlevel.Parse(value); ok {
			out[key] = number
		}
	}

	return out
}

// requireIntegerValues - значения объекта section (users, events) записаны
// числами, а не строками.
func requireIntegerValues(raw json.RawMessage, section string) error {
	if len(raw) == 0 {
		return nil
	}

	var values map[string]json.RawMessage
	if err := json.Unmarshal(raw, &values); err != nil {
		return fmt.Errorf("%w: power_levels.%s must be an object", ErrBadEvent, section)
	}

	for key, value := range values {
		if !powerlevel.IsInteger(value) {
			return fmt.Errorf("%w: power_levels.%s.%s must be an integer", ErrBadEvent, section, key)
		}
	}

	return nil
}

// checkLevelChanges - правила изменения уровней (спека 9.v-ix, Synapse
// _check_power_levels): добавленное, измененное или удаленное значение не может
// быть выше уровня отправителя ни до, ни после изменения; чужую запись users,
// равную уровню отправителя, менять и удалять нельзя.
func checkLevelChanges(sender string, senderLevel int64, old, next levelValues) error {
	for field, oldValue := range old.scalars {
		if err := checkLevelChange(field, oldValue, next.scalars[field], senderLevel); err != nil {
			return err
		}
	}

	sections := []struct {
		name      string
		old, next map[string]int64
	}{
		{"events", old.events, next.events},
		{"notifications", old.notifications, next.notifications},
		{"users", old.users, next.users},
	}

	for _, section := range sections {
		keys := make(map[string]struct{}, len(section.old)+len(section.next))
		for key := range section.old {
			keys[key] = struct{}{}
		}

		for key := range section.next {
			keys[key] = struct{}{}
		}

		for key := range keys {
			oldValue, hadOld := section.old[key]
			newValue, hasNew := section.next[key]

			if hadOld && hasNew && oldValue == newValue {
				continue
			}

			if section.name == "users" && key != sender && hadOld && oldValue == senderLevel {
				return fmt.Errorf("%w: cannot change level of %s equal to own level %d",
					ErrUnauthorized, key, senderLevel)
			}

			var oldPtr, newPtr *int64
			if hadOld {
				oldPtr = &oldValue
			}

			if hasNew {
				newPtr = &newValue
			}

			if err := checkLevelChange(section.name+"."+key, oldPtr, newPtr, senderLevel); err != nil {
				return err
			}
		}
	}

	return nil
}

// checkLevelChange - одно значение power_levels: если оно меняется, ни старое,
// ни новое не может быть выше уровня отправителя.
func checkLevelChange(field string, oldValue, newValue *int64, senderLevel int64) error {
	switch {
	case oldValue == nil && newValue == nil:
		return nil
	case oldValue != nil && newValue != nil && *oldValue == *newValue:
		return nil
	case oldValue != nil && *oldValue > senderLevel:
		return fmt.Errorf("%w: cannot change %s from %d above own level %d",
			ErrUnauthorized, field, *oldValue, senderLevel)
	case newValue != nil && *newValue > senderLevel:
		return fmt.Errorf("%w: cannot set %s to %d above own level %d",
			ErrUnauthorized, field, *newValue, senderLevel)
	}

	return nil
}

// thirdPartyInvite достаёт блок third_party_invite из content, если он есть.
type thirdPartyInviteBlock struct {
	DisplayName string `json:"display_name"`
	Signed      struct {
		MXID       string          `json:"mxid"`
		Token      string          `json:"token"`
		Signatures map[string]any  `json:"signatures"`
		Raw        json.RawMessage `json:"-"`
	} `json:"signed"`
}

func thirdPartyInvite(content []byte) *thirdPartyInviteBlock {
	var parsed struct {
		ThirdPartyInvite *thirdPartyInviteBlock `json:"third_party_invite"`
	}
	if err := json.Unmarshal(content, &parsed); err != nil {
		return nil
	}

	if parsed.ThirdPartyInvite == nil {
		return nil
	}

	var signed struct {
		ThirdPartyInvite struct {
			Signed json.RawMessage `json:"signed"`
		} `json:"third_party_invite"`
	}

	if err := json.Unmarshal(content, &signed); err == nil {
		parsed.ThirdPartyInvite.Signed.Raw = signed.ThirdPartyInvite.Signed
	}

	return parsed.ThirdPartyInvite
}

// validateThirdPartyInvite проверяет структуру подписанного приглашения: mxid
// совпадает с целью, token и подписи непустые, приглашающий в комнате.
func validateThirdPartyInvite(ev Event, state State, target string) error {
	block := thirdPartyInvite(ev.Content)
	if block == nil {
		return nil
	}

	if block.Signed.MXID != target {
		return fmt.Errorf("%w: third_party_invite.mxid %q != target %q",
			ErrUnauthorized, block.Signed.MXID, target)
	}

	if block.Signed.Token == "" || len(block.Signed.Signatures) == 0 {
		return fmt.Errorf("%w: third_party_invite without token/signatures", ErrUnauthorized)
	}

	if state.Members[ev.Sender] != "join" {
		return fmt.Errorf("%w: third_party inviter is not joined", ErrUnauthorized)
	}

	// Подпись `signed` — ключом из m.room.third_party_invite с тем же токеном.
	// Без сверки любой пир присылал «приглашение» с любым mxid.
	stateContent, ok := state.ThirdPartyInvites[block.Signed.Token]
	if !ok {
		return fmt.Errorf("%w: no m.room.third_party_invite for token %q",
			ErrUnauthorized, block.Signed.Token)
	}

	if err := verifyThirdPartySignature(block.Signed.Raw, stateContent); err != nil {
		return err
	}

	return nil
}

// verifyThirdPartySignature проверяет, что `signed` подписан одним из публичных
// ключей события m.room.third_party_invite.
func verifyThirdPartySignature(signed, stateContent json.RawMessage) error {
	var keys struct {
		PublicKey  string `json:"public_key"`
		PublicKeys []struct {
			PublicKey string `json:"public_key"`
		} `json:"public_keys"`
	}

	if err := json.Unmarshal(stateContent, &keys); err != nil {
		return ErrBadEvent
	}

	candidates := make([]string, 0, 1+len(keys.PublicKeys))
	if keys.PublicKey != "" {
		candidates = append(candidates, keys.PublicKey)
	}

	for _, k := range keys.PublicKeys {
		if k.PublicKey != "" {
			candidates = append(candidates, k.PublicKey)
		}
	}

	if len(candidates) == 0 {
		return fmt.Errorf("%w: third_party_invite state without public keys", ErrUnauthorized)
	}

	var body struct {
		Signatures map[string]map[string]string `json:"signatures"`
	}

	if err := json.Unmarshal(signed, &body); err != nil || len(body.Signatures) == 0 {
		return fmt.Errorf("%w: third_party_invite without signatures", ErrUnauthorized)
	}

	// Подписывается `signed` без блока signatures (как в спе ке 3pid-инвайтов).
	var message map[string]json.RawMessage
	if err := json.Unmarshal(signed, &message); err != nil {
		return ErrBadEvent
	}

	delete(message, "signatures")

	canonical, err := signing.CanonicalJSON(message)
	if err != nil {
		return fmt.Errorf("%w: canonical signed: %w", ErrBadEvent, err)
	}

	for _, signatures := range body.Signatures {
		for keyID, signature := range signatures {
			if keyID == "" || signature == "" {
				continue
			}

			for _, publicKey := range candidates {
				if verifyErr := signing.VerifyEd25519(publicKey, string(canonical), signature); verifyErr == nil {
					return nil
				}
			}
		}
	}

	return fmt.Errorf("%w: third_party_invite signature does not match room key", ErrUnauthorized)
}

// IsCreateHashRoomID - room_id комнаты v12: «!» и хеш m.room.create без серверной
// части (MSC4291). У комнат ранних версий room_id всегда «!opaque:server».
func IsCreateHashRoomID(roomID string) bool {
	return len(roomID) > 1 && roomID[0] == '!' && !strings.Contains(roomID, ":")
}

// CreatorsPrivileged - действуют ли в версии комнаты правила создателей v12
// (MSC4289, MSC4291): версии 12 и выше и нестабильная org.matrix.hydra.11, под
// которой Synapse создавал такие комнаты до v12.
func CreatorsPrivileged(roomVersion string) bool {
	if roomVersion == "org.matrix.hydra.11" {
		return true
	}

	number, err := strconv.Atoi(roomVersion)

	return err == nil && number >= 12
}

// createVersion - room_version из content m.room.create (по спецификации без поля - "1").
func createVersion(content json.RawMessage) string {
	var body struct {
		RoomVersion string `json:"room_version"`
	}

	if err := json.Unmarshal(content, &body); err != nil || body.RoomVersion == "" {
		return "1"
	}

	return body.RoomVersion
}

// Creators - создатели комнаты v12: отправитель m.room.create и additional_creators.
// Для комнат ранних версий - nil: там уровень создателя задают power_levels.
func Creators(state State) map[string]struct{} {
	if state.Create == nil || !CreatorsPrivileged(createVersion(state.Create.Content)) {
		return nil
	}

	creators := map[string]struct{}{state.Create.Sender: {}}

	var body struct {
		AdditionalCreators []any `json:"additional_creators"`
	}

	if err := json.Unmarshal(state.Create.Content, &body); err == nil {
		for _, value := range body.AdditionalCreators {
			if userID, ok := value.(string); ok {
				creators[userID] = struct{}{}
			}
		}
	}

	return creators
}

// effectiveLevels - power_levels комнаты с создателями v12 (копия: State не меняется).
func effectiveLevels(state State) *powerLevels {
	levels := &powerLevels{}
	if state.PowerLevels != nil {
		copied := *state.PowerLevels
		levels = &copied
	}

	levels.creators = Creators(state)

	return levels
}

// checkAdditionalCreators - additional_creators create v12: массив корректных user_id.
func checkAdditionalCreators(content json.RawMessage) error {
	var body struct {
		AdditionalCreators json.RawMessage `json:"additional_creators"`
	}

	if err := json.Unmarshal(content, &body); err != nil {
		return ErrBadEvent
	}

	if len(body.AdditionalCreators) == 0 {
		return nil
	}

	var creators []any
	if err := json.Unmarshal(body.AdditionalCreators, &creators); err != nil {
		return fmt.Errorf("%w: additional_creators is not an array", ErrUnauthorized)
	}

	for _, value := range creators {
		userID, ok := value.(string)
		if !ok || !strings.HasPrefix(userID, "@") || !strings.Contains(userID, ":") {
			return fmt.Errorf("%w: invalid additional_creators entry %v", ErrUnauthorized, value)
		}
	}

	return nil
}
