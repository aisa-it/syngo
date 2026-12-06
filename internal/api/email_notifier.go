// Derived from Synapse push/emailpusher.py and push/mailer.py at commit
// 40f63e0fb1813161c04a0e2c930ec611466e81f7.
// Copyright 2016 OpenMarket Ltd. Copyright (C) 2023 New Vector, Ltd.
// Modified and ported to Go by SYNGO contributors on 2026-12-06.
// SPDX-License-Identifier: AGPL-3.0-or-later

package api

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"html"
	"net/http"
	"net/url"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/aisa-it/syngo/internal/mail"
	"github.com/aisa-it/syngo/internal/store"
)

// Письма о непрочитанном (email-пушеры, kind=email), как EmailPusher и Mailer
// Synapse 1.165 (push/emailpusher.py, push/mailer.py):
//   - уведомление ждет notif_delay_before_mail, письмо по комнате - не раньше
//     окончания ее паузы; одно готовое уведомление отправляет одно письмо
//     со всеми непрочитанными (до 20 последних);
//   - после письма пауза каждой его комнаты растет: notif_delay_before_mail,
//     затем x144 до суток; каждое уведомление комнаты в письме поднимает паузу
//     еще раз. Сброса паузы после 12 часов тишины нет: в Synapse он не
//     срабатывает (get_time_of_last_push_action_before берет более позднее
//     уведомление, разница всегда не больше нуля);
//   - тема и текст - по правилам и шаблонам Synapse, со ссылкой отписки и
//     заголовками List-Unsubscribe.

const (
	emailThrottleMax        = 24 * time.Hour
	emailThrottleMultiplier = 144
	// emailAllAlone - имя комнаты без других участников (ALL_ALONE Synapse).
	emailAllAlone = "Empty Room"
	// unsubscribePath - отписка по ссылке из письма (как в Synapse).
	unsubscribePath = "/_synapse/client/unsubscribe"
)

// aliasPattern - _looks_like_an_alias Synapse.
var aliasPattern = regexp.MustCompile(`^#.*:.+$`)

// newMailer - отправка писем по секции email (nil - почта не настроена).
func (s *Server) newMailer() mail.Sender {
	cfg := s.cfg.Email
	if !cfg.Enabled() {
		return nil
	}

	sender, err := mail.NewSMTPSender(mail.Config{
		Host: cfg.SMTPHost, Port: cfg.SMTPPort, User: cfg.SMTPUser, Pass: cfg.SMTPPass,
		ForceTLS: cfg.ForceTLS, RequireTransportSecurity: cfg.RequireTransportSecurity,
		EnableTLS: cfg.EnableTLS, TLSName: cfg.TLSName,
		From: strings.ReplaceAll(cfg.NotifFrom, "%(app)s", cfg.AppName),
	})
	if err != nil {
		s.log.Error("email: sender is not configured", "error", err)

		return nil
	}

	return sender
}

// StartEmailNotifier запускает письма о непрочитанном (email.enable_notifs);
// interval - как часто проверять пушеры. Останавливает CloseEmailNotifier.
func (s *Server) StartEmailNotifier(interval time.Duration) {
	if !s.cfg.Email.EnableNotifs || s.mailer == nil || s.db == nil || s.emailStop != nil {
		return
	}

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	s.emailStop, s.emailDone = cancel, done

	go func() {
		defer close(done)

		ticker := time.NewTicker(interval)
		defer ticker.Stop()

		for {
			s.processEmailPushers(ctx)

			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
			}
		}
	}()
}

// CloseEmailNotifier останавливает письма о непрочитанном (до закрытия БД).
func (s *Server) CloseEmailNotifier(ctx context.Context) error {
	if s.emailStop == nil {
		return nil
	}

	s.emailStop()

	select {
	case <-s.emailDone:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// processEmailPushers - один проход по всем email-пушерам.
func (s *Server) processEmailPushers(ctx context.Context) {
	pushers, err := s.db.EmailPushers(ctx)
	if err != nil {
		if ctx.Err() == nil {
			s.log.WarnContext(ctx, "email: pushers failed", "error", err)
		}

		return
	}

	for _, p := range pushers {
		if err := s.processEmailPusher(ctx, p); err != nil && ctx.Err() == nil {
			s.log.WarnContext(ctx, "email: notification failed", "user_id", p.UserID, "error", err)
		}
	}
}

// processEmailPusher - _unsafe_process EmailPusher Synapse.
func (s *Server) processEmailPusher(ctx context.Context, p store.EmailPusher) error {
	position, err := s.db.EmailPusherPosition(ctx, p)
	if err != nil {
		return err
	}

	notifications, err := s.db.UnreadNotificationsAfter(ctx, p.UserID, position)
	if err != nil || len(notifications) == 0 {
		return err
	}

	throttles, err := s.db.EmailThrottles(ctx, p)
	if err != nil {
		return err
	}

	now := time.Now().UnixMilli()
	delay := s.cfg.Email.NotifDelayBeforeMail.Std().Milliseconds()

	var reason *store.EmailNotification

	for i := range notifications {
		n := &notifications[i]
		t := throttles[n.RoomID]

		if max(n.ReceivedTS+delay, t.LastSentTS+t.ThrottleMS) <= now {
			reason = n

			break
		}
	}

	if reason == nil {
		return nil
	}

	msg, err := s.composeNotificationEmail(ctx, p, notifications, reason)
	if err != nil {
		return err
	}

	if err := s.mailer.Send(ctx, msg); err != nil {
		return err
	}

	// Уведомления - от новых к старым: первое - самая дальняя позиция.
	if err := s.db.SetEmailPusherPosition(ctx, p, notifications[0].StreamOrdering); err != nil {
		return err
	}

	rooms := map[string]bool{}

	for i := range notifications {
		roomID := notifications[i].RoomID
		t := throttles[roomID]

		next := delay
		if t.ThrottleMS != 0 {
			next = min(t.ThrottleMS*emailThrottleMultiplier, emailThrottleMax.Milliseconds())
		}

		throttles[roomID] = store.EmailThrottle{LastSentTS: now, ThrottleMS: next}
		rooms[roomID] = true
	}

	for roomID := range rooms {
		if err := s.db.SetEmailThrottle(ctx, p, roomID, throttles[roomID]); err != nil {
			return err
		}
	}

	return nil
}

// emailRoom - комната письма.
type emailRoom struct {
	id     string
	state  store.EmailRoomState
	notifs []*store.EmailNotification
}

// member - членство пользователя в текущем состоянии комнаты.
func (r *emailRoom) member(userID string) (store.EmailRoomMember, bool) {
	for _, m := range r.state.Members {
		if m.UserID == userID {
			return m, true
		}
	}

	return store.EmailRoomMember{}, false
}

// composeNotificationEmail - send_notification_mail Synapse.
func (s *Server) composeNotificationEmail(ctx context.Context, p store.EmailPusher, notifications []store.EmailNotification,
	reason *store.EmailNotification,
) (mail.Message, error) {
	rooms := map[string]*emailRoom{}

	var order []string

	for i := range notifications {
		n := &notifications[i]

		room, ok := rooms[n.RoomID]
		if !ok {
			state, err := s.db.EmailRoomState(ctx, n.RoomID)
			if err != nil {
				return mail.Message{}, err
			}

			room = &emailRoom{id: n.RoomID, state: state}
			rooms[n.RoomID] = room
			order = append(order, n.RoomID)
		}

		room.notifs = append(room.notifs, n)
	}

	// Как в Synapse: по времени последнего в списке (самого старого) уведомления комнаты.
	sort.SliceStable(order, func(i, j int) bool {
		a, b := rooms[order[i]].notifs, rooms[order[j]].notifs

		return a[len(a)-1].ReceivedTS > b[len(b)-1].ReceivedTS
	})

	userName, err := s.db.UserDisplayName(ctx, p.UserID)
	if err != nil {
		return mail.Message{}, err
	}

	if userName == "" {
		userName = p.UserID
	}

	var summary string

	if len(rooms) == 1 {
		summary = s.emailSummarySingleRoom(rooms[order[0]], p.UserID)
	} else {
		reasonRoom := rooms[reason.RoomID]
		if name, ok := emailRoomName(reasonRoom, p.UserID, true); ok {
			summary = s.emailSubject("messages_in_room_and_others", map[string]string{"room": name})
		} else {
			summary = s.emailSummaryFromMembers(reasonRoom)
		}
	}

	unsubscribe := s.unsubscribeLink(p)

	var text, body strings.Builder

	text.WriteString("Hi " + userName + ",\n\n" + summary + "\n")
	body.WriteString("<html><body><p>Hi " + html.EscapeString(userName) + ",</p><p>" + html.EscapeString(summary) + "</p>")

	for _, roomID := range order {
		s.writeEmailRoom(&text, &body, rooms[roomID], p.UserID)
	}

	text.WriteString("\nYou can disable these notifications at " + unsubscribe + "\n")
	body.WriteString("<p><a href=\"" + html.EscapeString(unsubscribe) + "\">Unsubscribe</a></p></body></html>")

	return mail.Message{
		To: p.Pushkey, Subject: summary, Text: text.String(), HTML: body.String(),
		Headers: map[string]string{
			"List-Unsubscribe":      "<" + unsubscribe + ">",
			"List-Unsubscribe-Post": "List-Unsubscribe=One-Click",
		},
	}, nil
}

// writeEmailRoom - комната в тексте письма (room.txt и notif.txt Synapse):
// приглашение - ссылка для входа, иначе сообщения со ссылками на них.
func (s *Server) writeEmailRoom(text, body *strings.Builder, room *emailRoom, userID string) {
	title, _ := emailRoomName(room, userID, true)
	roomLink := s.emailLink(room.id, "")

	text.WriteString("\n" + title + "\n")
	body.WriteString("<h3>" + html.EscapeString(title) + "</h3>")

	if me, ok := room.member(userID); ok && me.Membership == "invite" {
		text.WriteString("    You've been invited, join at " + roomLink + "\n")
		body.WriteString("<p>You've been invited, <a href=\"" + html.EscapeString(roomLink) + "\">join</a></p>")

		return
	}

	for _, n := range room.notifs {
		if line, ok := s.emailMessageText(room, n); ok {
			text.WriteString(line + "\n")

			sender, message, _ := strings.Cut(line, "\n")
			body.WriteString("<p><b>" + html.EscapeString(sender) + "</b><br>" + html.EscapeString(message) + "</p>")
		}

		link := s.emailLink(room.id, n.EventID)
		text.WriteString("\nView " + title + " at " + link + "\n")
		body.WriteString("<p><a href=\"" + html.EscapeString(link) + "\">View " + html.EscapeString(title) + "</a></p>")
	}
}

// emailMessageText - сообщение в письме (_get_message_vars и notif.txt Synapse):
// "отправитель (ЧЧ:ММ)\nтекст"; ok == false - событие не сообщение.
func (s *Server) emailMessageText(room *emailRoom, n *store.EmailNotification) (string, bool) {
	switch n.Type {
	case "m.room.encrypted":
		return "An encrypted message.", true
	case "m.room.message":
	default:
		return "", false
	}

	var content struct {
		MsgType string `json:"msgtype"`
		Body    string `json:"body"`
	}

	_ = json.Unmarshal(n.Content, &content)

	sender := n.Sender
	if m, ok := room.member(n.Sender); ok {
		sender = memberName(m)
	}

	if content.MsgType == "m.emote" {
		sender = "*" + sender
	}

	line := sender + " (" + time.UnixMilli(n.OriginTS).Local().Format("15:04") + ")\n"

	switch content.MsgType {
	case "m.text", "m.emote", "m.notice", "m.image", "m.file":
		return line + content.Body, true
	default:
		return line + "A message with unrecognised content.", true
	}
}

// emailSummarySingleRoom - _make_summary_text_single_room Synapse.
func (s *Server) emailSummarySingleRoom(room *emailRoom, userID string) string {
	name, named := emailRoomName(room, userID, false)

	for _, n := range room.notifs {
		if n.Type != "m.room.member" || n.StateKey == nil || *n.StateKey != userID || membershipOf(n.Content) != "invite" {
			continue
		}

		inviter := n.Sender
		if m, ok := room.member(n.Sender); ok {
			inviter = memberName(m)
		}

		switch {
		case !named:
			return s.emailSubject("invite_from_person", map[string]string{"person": inviter})
		case room.state.IsSpace:
			return s.emailSubject("invite_from_person_to_space", map[string]string{"person": inviter, "space": name})
		default:
			return s.emailSubject("invite_from_person_to_room", map[string]string{"person": inviter, "room": name})
		}
	}

	if len(room.notifs) == 1 {
		if m, ok := room.member(room.notifs[0].Sender); ok {
			if named {
				return s.emailSubject("message_from_person_in_room", map[string]string{"person": memberName(m), "room": name})
			}

			return s.emailSubject("message_from_person", map[string]string{"person": memberName(m)})
		}

		if !named {
			name = room.id
		}

		return s.emailSubject("messages_in_room", map[string]string{"room": name})
	}

	if named {
		return s.emailSubject("messages_in_room", map[string]string{"room": name})
	}

	return s.emailSummaryFromMembers(room)
}

// emailSummaryFromMembers - _make_summary_text_from_member_events Synapse:
// по отправителям уведомлений комнаты.
func (s *Server) emailSummaryFromMembers(room *emailRoom) string {
	var (
		names []string
		seen  = map[string]bool{}
	)

	for _, n := range room.notifs {
		if seen[n.Sender] {
			continue
		}

		seen[n.Sender] = true

		if m, ok := room.member(n.Sender); ok {
			names = append(names, memberName(m))
		}
	}

	switch len(names) {
	case 0:
		return s.emailSubject("messages_in_room", map[string]string{"room": room.id})
	case 1:
		return s.emailSubject("messages_from_person", map[string]string{"person": names[0]})
	default:
		return s.emailSubject("messages_from_person_and_others", map[string]string{"person": names[0]})
	}
}

// emailRoomName - calculate_room_name Synapse: имя, канонический алиас, иначе
// (fallbackToMembers) приглашение или участники. ok == false - имени нет.
func emailRoomName(room *emailRoom, userID string, fallbackToMembers bool) (string, bool) {
	if room.state.Name != "" {
		return room.state.Name, true
	}

	if aliasPattern.MatchString(room.state.CanonicalAlias) {
		return room.state.CanonicalAlias, true
	}

	if !fallbackToMembers {
		return "", false
	}

	if me, ok := room.member(userID); ok && me.Membership == "invite" {
		if inviter, ok := room.member(me.Sender); ok {
			return "Invite from " + memberName(inviter), true
		}

		return "Room Invite", true
	}

	var others []store.EmailRoomMember

	for _, m := range room.state.Members {
		if (m.Membership == "join" || m.Membership == "invite") && m.UserID != userID {
			others = append(others, m)
		}
	}

	sort.SliceStable(others, func(i, j int) bool { return others[i].OriginTS < others[j].OriginTS })

	switch len(others) {
	case 0:
		return emailAllAlone, true
	case 1:
		return memberName(others[0]), true
	case 2:
		return memberName(others[0]) + " and " + memberName(others[1]), true
	default:
		return memberName(others[0]) + " and " + formatInt(len(others)-1) + " others", true
	}
}

// memberName - name_from_member_event Synapse: displayname, иначе user ID.
func memberName(m store.EmailRoomMember) string {
	if m.DisplayName != "" {
		return m.DisplayName
	}

	return m.UserID
}

// emailLink - ссылка на комнату или событие в веб-клиенте (client_base_url)
// или matrix.to, как _make_room_link и _make_notif_link Synapse.
func (s *Server) emailLink(roomID, eventID string) string {
	link := "https://matrix.to/#/" + roomID
	if base := strings.TrimRight(s.cfg.Email.ClientBaseURL, "/"); base != "" {
		link = base + "/#/room/" + roomID
	}

	if eventID != "" {
		link += "/" + eventID
	}

	return link
}

// unsubscribeLink - ссылка отписки от писем (_make_unsubscribe_link Synapse).
func (s *Server) unsubscribeLink(p store.EmailPusher) string {
	return strings.TrimRight(s.cfg.Server.PublicBaseurl, "/") + unsubscribePath + "?" + url.Values{
		"access_token": {s.unsubscribeToken(p.UserID, p.AppID, p.Pushkey)},
		"app_id":       {p.AppID},
		"pushkey":      {p.Pushkey},
	}.Encode()
}

// unsubscribeToken - подпись ссылки отписки: user ID и HMAC от user ID, app_id
// и pushkey (в Synapse - macaroon с теми же полями, срока нет).
func (s *Server) unsubscribeToken(userID, appID, pushkey string) string {
	mac := hmac.New(sha256.New, s.unsubscribeKey)
	mac.Write([]byte(userID + "\x00" + appID + "\x00" + pushkey))

	return base64.RawURLEncoding.EncodeToString([]byte(userID)) + "." + base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
}

// unsubscribeUser проверяет подпись ссылки отписки и возвращает пользователя.
func (s *Server) unsubscribeUser(token, appID, pushkey string) (string, bool) {
	encoded, _, _ := strings.Cut(token, ".")

	userID, err := base64.RawURLEncoding.DecodeString(encoded)
	if err != nil || len(userID) == 0 {
		return "", false
	}

	expected := s.unsubscribeToken(string(userID), appID, pushkey)

	return string(userID), hmac.Equal([]byte(expected), []byte(token))
}

// unsubscribeKey - ключ подписи ссылок отписки, производный от sync.token_secret.
func unsubscribeKey(secret []byte) []byte {
	mac := hmac.New(sha256.New, secret)
	mac.Write([]byte("syngo email unsubscribe v1"))

	return mac.Sum(nil)
}

// handleEmailUnsubscribe - GET и POST (List-Unsubscribe-Post) /_synapse/client/unsubscribe:
// удаляет email-пушер по подписанной ссылке из письма.
func (s *Server) handleEmailUnsubscribe(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()

	token, appID, pushkey := query.Get("access_token"), query.Get("app_id"), query.Get("pushkey")
	if token == "" || appID == "" || pushkey == "" {
		writeMatrixError(w, http.StatusBadRequest, ErrCodeMissingParam, "Missing access_token, app_id or pushkey")

		return
	}

	userID, ok := s.unsubscribeUser(token, appID, pushkey)
	if !ok {
		writeHTML(w, http.StatusForbidden, "<html><body>Invalid unsubscribe link</body></html>")

		return
	}

	if err := s.pushersService.Delete(r.Context(), userID, appID, pushkey); err != nil {
		s.writeRoomError(w, err)

		return
	}

	writeHTML(w, http.StatusOK, "<html><body>You have been unsubscribed</body></html>")
}
