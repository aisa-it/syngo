package api

import (
	"context"
	"crypto/rand"
	"math/big"
	"net/http"
	"time"
)

// Shadow ban (Admin API Synapse, ShadowBanError): клиент пользователя получает
// обычные успешные ответы, но его события (кроме входа и выхода), приглашения,
// набор текста и рассылка профиля по комнатам до других не доходят. Как в
// Synapse, ответ приходит с задержкой 1-10 с.

// fakeEventID - event_id, которого нет (generate_fake_event_id Synapse).
func fakeEventID() string {
	const alphabet = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"

	out := make([]byte, 43)
	for i := range out {
		n, _ := rand.Int(rand.Reader, big.NewInt(int64(len(alphabet))))
		out[i] = alphabet[n.Int64()]
	}

	return "$" + string(out)
}

// shadowBanPause - задержка ответа shadow-ban (как random.randint(1, 10) с в Synapse).
func (s *Server) shadowBanPause(ctx context.Context) {
	delay := s.shadowBanDelay
	if delay == nil {
		n, _ := rand.Int(rand.Reader, big.NewInt(10))
		wait := time.Duration(n.Int64()+1) * time.Second
		delay = func() time.Duration { return wait }
	}

	timer := time.NewTimer(delay())
	defer timer.Stop()

	select {
	case <-ctx.Done():
	case <-timer.C:
	}
}

// isShadowBanned - запрос от пользователя в shadow ban.
func isShadowBanned(r *http.Request) bool {
	session, ok := sessionFrom(r.Context())

	return ok && session.ShadowBanned
}

// shadowBanned - мидлварь для запросов, которые у пользователя в shadow ban
// «выполняются» без действия: ответ response(), запрос не обрабатывается.
// Отложенные события (MSC4140) ставятся как обычно: их отправка для такого
// пользователя ничего не делает.
func (s *Server) shadowBanned(response func() any) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if !isShadowBanned(r) || r.URL.Query().Has(delayParam) {
				next.ServeHTTP(w, r)

				return
			}

			s.shadowBanPause(r.Context())
			writeJSON(w, http.StatusOK, response())
		})
	}
}

// fakeEventResponse - {"event_id": <несуществующий>}.
func fakeEventResponse() any { return map[string]string{"event_id": fakeEventID()} }

// emptyResponse - {}.
func emptyResponse() any { return map[string]any{} }
