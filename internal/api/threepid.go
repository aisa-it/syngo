// Derived from Synapse rest/client/account.py at commit
// 40f63e0fb1813161c04a0e2c930ec611466e81f7.
// Copyright 2017 Vector Creations Ltd. Copyright 2015, 2016 OpenMarket Ltd.
// Copyright (C) 2023 New Vector, Ltd.
// Modified and ported to Go by SYNGO contributors on 2026-12-06.
// SPDX-License-Identifier: AGPL-3.0-or-later

package api

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"html"
	"math/big"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/aisa-it/syngo/internal/core"
	"github.com/aisa-it/syngo/internal/mail"
	"github.com/aisa-it/syngo/internal/store"
)

// 3PID (email) пользователя, как в Synapse 1.165 (rest/client/account.py):
// список, добавление через письмо со ссылкой подтверждения и пароль (UIA),
// удаление. SMS (msisdn) и сервер идентификации не поддерживаются.

const (
	errCodeThreepidInUse        = "M_THREEPID_IN_USE"
	errCodeThreepidAuthFailed   = "M_THREEPID_AUTH_FAILED"
	errCodeThreepidNotSupported = "M_THREEPID_MEDIUM_NOT_SUPPORTED"
	errCodeThreepidNotFound     = "M_THREEPID_NOT_FOUND"
	submitTokenPath             = "/_matrix/client/unstable/add_threepid/email/submit_token"
)

// clientSecretPattern - client_secret по спецификации ([0-9a-zA-Z.=_-], до 255).
var clientSecretPattern = regexp.MustCompile(`^[0-9a-zA-Z.=_-]{1,255}$`)

// canonicalEmail - адрес в нижнем регистре без пробелов (canonicalise_email Synapse);
// "" - не адрес.
func canonicalEmail(address string) string {
	address = strings.TrimSpace(address)

	at := strings.LastIndex(address, "@")
	if at <= 0 || at == len(address)-1 || strings.ContainsAny(address, " \t\r\n<>") {
		return ""
	}

	return strings.ToLower(address)
}

// randomAlnum - случайная строка [a-zA-Z] (random_string Synapse).
func randomAlnum(n int) string {
	const alphabet = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ"

	out := make([]byte, n)
	for i := range out {
		v, _ := rand.Int(rand.Reader, big.NewInt(int64(len(alphabet))))
		out[i] = alphabet[v.Int64()]
	}

	return string(out)
}

// registerThreepidRoutes - эндпоинты 3PID (/account/3pid*).
func (s *Server) registerThreepidRoutes(r chi.Router) {
	if s.db == nil {
		r.With(s.requireAuth).Get("/account/3pid", func(w http.ResponseWriter, _ *http.Request) {
			writeJSON(w, http.StatusOK, map[string]any{"threepids": []any{}})
		})

		return
	}

	r.With(s.requireAuth).Get("/account/3pid", s.handleThreepids)
	r.With(s.rateLimit(limitRegisterIP, ipKey)).Post("/account/3pid/email/requestToken", s.handleThreepidEmailRequestToken)
	r.Post("/account/3pid/msisdn/requestToken", func(w http.ResponseWriter, _ *http.Request) {
		writeMatrixError(w, http.StatusBadRequest, errCodeThreepidNotSupported, "Adding phone numbers is not supported on this server")
	})
	r.With(s.requireAuth).Post("/account/3pid/add", s.handleThreepidAdd)
	r.With(s.requireAuth).Post("/account/3pid/delete", s.handleThreepidDelete)
}

// handleThreepids - GET /account/3pid.
func (s *Server) handleThreepids(w http.ResponseWriter, r *http.Request) {
	session, _ := sessionFrom(r.Context())

	threepids, err := s.db.Threepids(r.Context(), session.UserID)
	if err != nil {
		s.writeRoomError(w, err)

		return
	}

	if threepids == nil {
		threepids = []core.Threepid{}
	}

	writeJSON(w, http.StatusOK, map[string]any{"threepids": threepids})
}

// handleThreepidEmailRequestToken - POST /account/3pid/email/requestToken:
// письмо со ссылкой подтверждения, ответ {"sid"}.
func (s *Server) handleThreepidEmailRequestToken(w http.ResponseWriter, r *http.Request) {
	if s.mailer == nil {
		writeMatrixError(w, http.StatusBadRequest, errCodeThreepidNotSupported,
			"Adding an email to your account is disabled on this server")

		return
	}

	var body struct {
		ClientSecret string      `json:"client_secret"`
		Email        string      `json:"email"`
		SendAttempt  json.Number `json:"send_attempt"`
		NextLink     string      `json:"next_link"`
	}

	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxRoomsBodySize))
	decoder.UseNumber()

	if err := decoder.Decode(&body); err != nil {
		writeMatrixError(w, http.StatusBadRequest, ErrCodeNotJSON, "Content not JSON.")

		return
	}

	attempt, err := body.SendAttempt.Int64()
	if err != nil || !clientSecretPattern.MatchString(body.ClientSecret) {
		writeMatrixError(w, http.StatusBadRequest, ErrCodeBadJSON, "Invalid client_secret or send_attempt")

		return
	}

	email := canonicalEmail(body.Email)
	if email == "" {
		writeMatrixError(w, http.StatusBadRequest, ErrCodeBadJSON, "Unable to parse email address")

		return
	}

	if limiter := s.limiters[limitRequestToken]; limiter != nil {
		decision := limiter.Allow("email:" + email)
		if !decision.Allowed {
			s.writeLimitExceeded(w, r, limitRequestToken, decision.RetryAfter)
			return
		}
	}

	if body.NextLink != "" && !s.validNextLink(body.NextLink) {
		writeMatrixError(w, http.StatusBadRequest, ErrCodeInvalidParam,
			"'next_link' domain not included in whitelist, or not http(s)")

		return
	}

	ctx := r.Context()

	owner, err := s.db.UserIDByThreepid(ctx, "email", email)
	if err != nil {
		s.writeRoomError(w, err)

		return
	}

	if owner != "" {
		if s.cfg.Server.RequestTokenInhibit3pidErrors {
			inhibitThreepidDelay(r.Context())
			writeJSON(w, http.StatusOK, map[string]string{"sid": randomAlnum(16)})
			return
		}
		writeMatrixError(w, http.StatusBadRequest, errCodeThreepidInUse, "Email is already in use")

		return
	}

	sid, err := s.sendThreepidValidation(ctx, email, body.ClientSecret, attempt, body.NextLink)
	if err != nil {
		s.log.WarnContext(ctx, "api: threepid validation email failed", "error", err)
		writeMatrixError(w, http.StatusInternalServerError, ErrCodeUnknown, "An error was encountered when sending the email")

		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"sid": sid})
}

// validNextLink проверяет http(s) и необязательный whitelist доменов.
func (s *Server) validNextLink(raw string) bool {
	parsed, err := url.Parse(raw)
	if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Hostname() == "" {
		return false
	}
	whitelist := s.cfg.Server.NextLinkDomainWhitelist
	if whitelist == nil {
		return true
	}
	for _, domain := range whitelist {
		if strings.EqualFold(parsed.Hostname(), strings.TrimSpace(domain)) {
			return true
		}
	}
	return false
}

// inhibitThreepidDelay выравнивает ответ скрытия занятого адреса с реальной
// отправкой письма (100-1000 мс, как Synapse).
func inhibitThreepidDelay(ctx context.Context) {
	delay := 100 * time.Millisecond
	if n, err := rand.Int(rand.Reader, big.NewInt(900)); err == nil {
		delay += time.Duration(n.Int64()) * time.Millisecond
	}
	timer := time.NewTimer(delay)
	defer timer.Stop()
	select {
	case <-ctx.Done():
	case <-timer.C:
	}
}

// sendThreepidValidation - send_threepid_validation Synapse: повтор с тем же
// client_secret и send_attempt не выше прежнего возвращает ту же сессию без письма.
func (s *Server) sendThreepidValidation(ctx context.Context, email, clientSecret string, attempt int64, nextLink string) (string, error) {
	existing, found, err := s.db.UnvalidatedThreepidSession(ctx, "email", clientSecret, email)
	if err != nil {
		return "", err
	}

	sid := randomAlnum(16)

	if found {
		if attempt <= existing.LastSendAttempt {
			return existing.SessionID, nil
		}

		sid = existing.SessionID
	}

	if nextLink != "" {
		separator := "?"
		if strings.Contains(nextLink, "?") {
			separator = "&"
		}

		nextLink += separator + "sid=" + url.QueryEscape(sid)
	}

	token := randomAlnum(32)

	link := strings.TrimRight(s.cfg.Server.PublicBaseurl, "/") + submitTokenPath + "?" + url.Values{
		"token": {token}, "client_secret": {clientSecret}, "sid": {sid},
	}.Encode()

	// Текст - шаблоны add_threepid.txt/html Synapse.
	subject := s.emailSubject("email_validation", nil)
	text := "A request to add an email address to your Matrix account has been received. If this was you,\n" +
		"please click the link below to confirm adding this email:\n\n" + link +
		"\n\nIf this was not you, you can safely ignore this email. Thank you.\n"
	htmlBody := "<html><body><p>A request to add an email address to your Matrix account has been received. " +
		"If this was you, please click the link below to confirm adding this email:</p><a href=\"" +
		html.EscapeString(link) + "\">" + html.EscapeString(link) + "</a>" +
		"<p>If this was not you, you can safely ignore this email. Thank you.</p></body></html>"

	if err := s.mailer.Send(ctx, mail.Message{To: email, Subject: subject, Text: text, HTML: htmlBody}); err != nil {
		return "", err
	}

	expires := time.Now().Add(s.cfg.Email.ValidationTokenLifetime.Std())
	if err := s.db.StartThreepidValidation(ctx, store.ThreepidValidationSession{
		SessionID: sid, Medium: "email", Address: email, ClientSecret: clientSecret, LastSendAttempt: attempt,
	}, token, nextLink, expires); err != nil {
		return "", err
	}

	return sid, nil
}

// handleThreepidSubmitToken - GET .../add_threepid/email/submit_token: переход
// по ссылке из письма.
func (s *Server) handleThreepidSubmitToken(w http.ResponseWriter, r *http.Request) {
	if s.mailer == nil {
		writeMatrixError(w, http.StatusBadRequest, errCodeThreepidNotSupported,
			"Adding an email to your account is disabled on this server")

		return
	}

	query := r.URL.Query()
	sid, token, secret := query.Get("sid"), query.Get("token"), query.Get("client_secret")

	if sid == "" || token == "" || !clientSecretPattern.MatchString(secret) {
		writeMatrixError(w, http.StatusBadRequest, ErrCodeMissingParam, "Missing or invalid sid, token or client_secret")

		return
	}

	nextLink, err := s.db.ValidateThreepidSession(r.Context(), sid, secret, token, time.Now())
	if err != nil {
		reason := "An internal error occurred"
		if errors.Is(err, store.ErrThreepidValidation) {
			reason = strings.TrimPrefix(err.Error(), store.ErrThreepidValidation.Error()+": ")
		}

		writeHTML(w, http.StatusBadRequest, "<html><body><p>The request failed for the following reason: "+
			html.EscapeString(reason)+".</p><p>No changes have been made to your account.</p></body></html>")

		return
	}

	if nextLink != "" {
		// Повторная проверка защищает и старые записи, созданные до смены whitelist.
		if !s.validNextLink(nextLink) {
			writeHTML(w, http.StatusBadRequest, "<html><body><p>The request failed: invalid next_link.</p></body></html>")
			return
		}
		// #nosec G710 -- http(s) и настроенный domain whitelist проверены выше.
		http.Redirect(w, r, nextLink, http.StatusFound)

		return
	}

	writeHTML(w, http.StatusOK, "<html><body><p>Your email has now been validated, please return to your client. "+
		"You may now close this window.</p></body></html>")
}

func writeHTML(w http.ResponseWriter, status int, body string) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	_, _ = w.Write([]byte(body))
}

// handleThreepidAdd - POST /account/3pid/add {client_secret, sid, auth}: UIA
// паролем, затем подтвержденный адрес привязывается к пользователю.
func (s *Server) handleThreepidAdd(w http.ResponseWriter, r *http.Request) {
	session, _ := sessionFrom(r.Context())

	var body struct {
		ClientSecret string       `json:"client_secret"`
		SID          string       `json:"sid"`
		Auth         *accountAuth `json:"auth"`
	}

	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxRoomsBodySize)).Decode(&body); err != nil {
		writeMatrixError(w, http.StatusBadRequest, ErrCodeNotJSON, "Content not JSON.")

		return
	}

	if !clientSecretPattern.MatchString(body.ClientSecret) || body.SID == "" {
		writeMatrixError(w, http.StatusBadRequest, ErrCodeBadJSON, "Invalid client_secret or sid")

		return
	}

	if !s.passwordUIA(w, r, session.UserID, body.Auth) {
		return
	}

	sess, found, err := s.db.ValidatedThreepidSession(r.Context(), body.ClientSecret, body.SID)
	if err != nil {
		s.writeRoomError(w, err)

		return
	}

	if !found {
		writeMatrixError(w, http.StatusBadRequest, errCodeThreepidAuthFailed, "No validated 3pid session found")

		return
	}

	err = s.db.AddThreepid(r.Context(), session.UserID, core.Threepid{
		Medium: sess.Medium, Address: sess.Address, ValidatedAt: sess.ValidatedAt, AddedAt: time.Now().UnixMilli(),
	})
	if errors.Is(err, core.ErrConflict) {
		writeMatrixError(w, http.StatusBadRequest, errCodeThreepidInUse, "Email is already in use")

		return
	}

	if err != nil {
		s.writeRoomError(w, err)

		return
	}

	writeJSON(w, http.StatusOK, map[string]any{})
}

// handleThreepidDelete - POST /account/3pid/delete {medium, address}.
func (s *Server) handleThreepidDelete(w http.ResponseWriter, r *http.Request) {
	session, _ := sessionFrom(r.Context())

	var body struct {
		Medium  string `json:"medium"`
		Address string `json:"address"`
	}

	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxRoomsBodySize)).Decode(&body); err != nil || body.Medium == "" || body.Address == "" {
		writeMatrixError(w, http.StatusBadRequest, ErrCodeBadJSON, "Missing medium or address")

		return
	}

	address := body.Address
	if body.Medium == "email" {
		if canonical := canonicalEmail(address); canonical != "" {
			address = canonical
		}
	}

	if _, err := s.db.DeleteThreepid(r.Context(), session.UserID, body.Medium, address); err != nil {
		s.writeRoomError(w, err)

		return
	}

	// Сервера идентификации нет: отвязывать там нечего.
	writeJSON(w, http.StatusOK, map[string]string{"id_server_unbind_result": "no-support"})
}

// emailSubject - тема письма из email.subjects (по умолчанию - как в Synapse) с
// подстановкой %(name)s; app и server_name подставляются всегда.
func (s *Server) emailSubject(kind string, vars map[string]string) string {
	subject := s.cfg.Email.Subjects[kind]
	if subject == "" {
		subject = defaultEmailSubjects[kind]
	}

	all := map[string]string{"app": s.cfg.Email.AppName, "server_name": s.cfg.Matrix.ServerName}
	for key, value := range vars {
		all[key] = value
	}

	return percentFormat(subject, all)
}

// percentFormat - подстановка в стиле Python "%(name)s" % vars за один проход
// (значения не разбираются повторно); "%%" - знак процента, неизвестное имя
// остается как есть.
func percentFormat(format string, vars map[string]string) string {
	var out strings.Builder

	for i := 0; i < len(format); i++ {
		if format[i] != '%' || i+1 >= len(format) {
			out.WriteByte(format[i])

			continue
		}

		if format[i+1] == '%' {
			out.WriteByte('%')
			i++

			continue
		}

		if format[i+1] == '(' {
			if end := strings.Index(format[i:], ")s"); end > 0 {
				if value, ok := vars[format[i+2:i+end]]; ok {
					out.WriteString(value)
					i += end + 1

					continue
				}
			}
		}

		out.WriteByte(format[i])
	}

	return out.String()
}

// defaultEmailSubjects - темы писем Synapse по умолчанию (emailconfig.py).
var defaultEmailSubjects = map[string]string{
	"message_from_person_in_room":     "[%(app)s] You have a message on %(app)s from %(person)s in the %(room)s room...",
	"message_from_person":             "[%(app)s] You have a message on %(app)s from %(person)s...",
	"messages_from_person":            "[%(app)s] You have messages on %(app)s from %(person)s...",
	"messages_in_room":                "[%(app)s] You have messages on %(app)s in the %(room)s room...",
	"messages_in_room_and_others":     "[%(app)s] You have messages on %(app)s in the %(room)s room and others...",
	"messages_from_person_and_others": "[%(app)s] You have messages on %(app)s from %(person)s and others...",
	"invite_from_person":              "[%(app)s] %(person)s has invited you to chat on %(app)s...",
	"invite_from_person_to_room":      "[%(app)s] %(person)s has invited you to join the %(room)s room on %(app)s...",
	"invite_from_person_to_space":     "[%(app)s] %(person)s has invited you to join the %(space)s space on %(app)s...",
	"email_validation":                "[%(server_name)s] Validate your email",
}

// threepidLoginUser - владелец email для входа m.id.thirdparty ("" - нет).
func (s *Server) threepidLoginUser(ctx context.Context, medium, address string) string {
	if s.db == nil || medium != "email" {
		return ""
	}

	email := canonicalEmail(address)
	if email == "" {
		return ""
	}

	owner, err := s.db.UserIDByThreepid(ctx, "email", email)
	if err != nil {
		return ""
	}

	return owner
}

// emailPusherOwner - email-пушер можно завести только на свой подтвержденный
// адрес (Synapse: 400 M_THREEPID_NOT_FOUND "Email not found").
func (s *Server) emailPusherOwner(ctx context.Context, userID, address string) error {
	email := canonicalEmail(address)

	owner, err := s.db.UserIDByThreepid(ctx, "email", email)
	if err != nil {
		return err
	}

	if email == "" || owner != userID {
		return &core.RequestError{Kind: core.ErrNotFound, Message: "Email not found"}
	}

	return nil
}

// formatInt - число строкой (для шаблонов писем).
func formatInt(n int) string { return strconv.Itoa(n) }
