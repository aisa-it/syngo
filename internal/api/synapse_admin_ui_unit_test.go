package api

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"

	"github.com/aisa-it/syngo/internal/config"
	"github.com/aisa-it/syngo/internal/core"
)

func TestAdminUIHelpersUnit(t *testing.T) {
	for token, want := range map[string]bool{
		"abcDEF123-_~=. +": false, "abcDEF123-_~=.": true, "": false, "has space": false, "slash/": false,
	} {
		if got := validRegistrationToken(token); got != want {
			t.Errorf("validRegistrationToken(%q) = %v, want %v", token, got, want)
		}
	}
	first, err := randomRegistrationToken()
	if err != nil || len(first) != 32 {
		t.Fatalf("randomRegistrationToken = %q, %v", first, err)
	}
	if _, err := hex.DecodeString(first); err != nil {
		t.Fatal(err)
	}
	second, _ := randomRegistrationToken()
	if first == second {
		t.Fatal("registration tokens are not random")
	}

	stateKey := "state"
	event := &core.Event{
		EventID: "$e", RoomID: "!r:test", Type: "m.room.name", Sender: "@a:test",
		StateKey: &stateKey, OriginServerTS: 123, Content: json.RawMessage(`{"name":"Room"}`),
	}
	view := adminStateEventView(&core.Event{
		EventID: event.EventID, RoomID: event.RoomID, Type: event.Type,
		Sender: event.Sender, StateKey: event.StateKey, OriginServerTS: event.OriginServerTS, Content: event.Content,
	})
	if view["state_key"] != stateKey || view["origin_server_ts"] != int64(123) {
		t.Fatalf("event view = %v", view)
	}
}

func TestAdminReportIDUnit(t *testing.T) {
	for value, wantStatus := range map[string]int{"12": 0, "bad": http.StatusBadRequest, "-1": http.StatusBadRequest} {
		req := httptest.NewRequest(http.MethodGet, "/", http.NoBody)
		routeCtx := chi.NewRouteContext()
		routeCtx.URLParams.Add("reportId", value)
		req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, routeCtx))
		rec := httptest.NewRecorder()
		id, ok := parseReportID(rec, req)
		if wantStatus == 0 {
			if !ok || id != 12 {
				t.Fatalf("parseReportID(%q) = %d, %v", value, id, ok)
			}
		} else if ok || rec.Code != wantStatus {
			t.Fatalf("parseReportID(%q): ok=%v status=%d", value, ok, rec.Code)
		}
	}
}

func TestAdminUIHandlerValidationUnit(t *testing.T) {
	srv := &Server{cfg: config.Default()}
	srv.cfg.Matrix.ServerName = "test.local"

	request := func(method, target, body string, params map[string]string) (*httptest.ResponseRecorder, *http.Request) {
		req := httptest.NewRequest(method, target, strings.NewReader(body))
		routeCtx := chi.NewRouteContext()
		for key, value := range params {
			routeCtx.URLParams.Add(key, value)
		}
		req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, routeCtx))
		return httptest.NewRecorder(), req
	}

	tests := []struct {
		name    string
		handler http.HandlerFunc
		method  string
		target  string
		body    string
		params  map[string]string
	}{
		{"whois remote", srv.handleSynapseWhois, http.MethodGet, "/", "", map[string]string{"userId": "@a:remote"}},
		{"media remote", srv.handleSynapseUserMedia, http.MethodGet, "/", "", map[string]string{"userId": "@a:remote"}},
		{"pushers remote", srv.handleSynapseUserPushers, http.MethodGet, "/", "", map[string]string{"userId": "@a:remote"}},
		{"reports bad from", srv.handleSynapseEventReports, http.MethodGet, "/?from=-1", "", nil},
		{"reports bad limit", srv.handleSynapseEventReports, http.MethodGet, "/?limit=-1", "", nil},
		{"reports bad dir", srv.handleSynapseEventReports, http.MethodGet, "/?dir=sideways", "", nil},
		{"tokens bad valid", srv.handleSynapseRegistrationTokens, http.MethodGet, "/?valid=perhaps", "", nil},
		{"token past expiry", srv.handleSynapseCreateRegistrationToken, http.MethodPost, "/", `{"token":"valid","expiry_time":1}`, nil},
		{"token invalid chars", srv.handleSynapseCreateRegistrationToken, http.MethodPost, "/", `{"token":"bad token"}`, nil},
		{"token bad update expiry", srv.handleSynapseUpdateRegistrationToken, http.MethodPut, "/", `{"expiry_time":1}`, nil},
		{"report detail bad id", srv.handleSynapseEventReport, http.MethodGet, "/", "", map[string]string{"reportId": "bad"}},
		{"report delete bad id", srv.handleSynapseDeleteEventReport, http.MethodDelete, "/", "", map[string]string{"reportId": "bad"}},
		{"extremities bad room", srv.handleSynapseForwardExtremities, http.MethodGet, "/", "", map[string]string{"roomId": "bad"}},
		{"delete extremities bad room", srv.handleSynapseDeleteForwardExtremities, http.MethodDelete, "/", "", map[string]string{"roomId": "bad"}},
		{"notice remote", srv.handleSynapseSendServerNotice, http.MethodPost, "/", `{"user_id":"@a:remote","content":{"msgtype":"m.text","body":"x"}}`, nil},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			rec, req := request(tc.method, tc.target, tc.body, tc.params)
			tc.handler(rec, req)
			if rec.Code < 400 || rec.Code >= 500 {
				t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
			}
		})
	}
}

func TestAdminUIValidationUnit(t *testing.T) {
	srv := &Server{}

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{"uses_allowed":-1}`))
	srv.handleSynapseCreateRegistrationToken(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("negative uses_allowed = %d", rec.Code)
	}

	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPut, "/", strings.NewReader(`{"uses_allowed":"bad"}`))
	srv.handleSynapseUpdateRegistrationToken(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("invalid update = %d", rec.Code)
	}

	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{"user_id":"@a:test"}`))
	srv.handleSynapseSendServerNotice(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("missing notice content = %d", rec.Code)
	}

	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`not-json`))
	srv.handleClientReportEvent(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("invalid report = %d", rec.Code)
	}
}
