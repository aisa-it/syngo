package api

import (
	"context"
	"net/http"
	"sync"

	"github.com/aisa-it/syngo/internal/core"
	"github.com/aisa-it/syngo/internal/ratelimit"
)

// Свой лимит запросов пользователя (override_ratelimit Admin API Synapse).
// Действует на лимиты по пользователю (отправка событий, загрузка медиа,
// управление отложенными событиями); 0/0 снимает их. Инстанс один (ADR-0009),
// поэтому переопределения держатся в памяти: читаются из БД при старте и
// меняются вместе с ней.

// ratelimitOverrides - переопределения и их лимитеры.
type ratelimitOverrides struct {
	mu        sync.RWMutex
	overrides map[string]core.RatelimitOverride
	// limiters - лимитер пользователя по виду лимита.
	limiters map[string]*ratelimit.Limiter
}

// overriddenKinds - лимиты, которые переопределяются по пользователю.
var overriddenKinds = map[limitKind]bool{limitSend: true, limitMediaUpload: true, limitDelayedEventMgmt: true}

// loadRatelimitOverrides читает переопределения из БД при старте.
func (s *Server) loadRatelimitOverrides(ctx context.Context) {
	overrides, err := s.db.RatelimitOverrides(ctx)
	if err != nil {
		s.log.WarnContext(ctx, "api: ratelimit overrides load failed", "error", err)

		return
	}

	s.rlOverrides.mu.Lock()
	s.rlOverrides.overrides = overrides
	s.rlOverrides.limiters = map[string]*ratelimit.Limiter{}
	s.rlOverrides.mu.Unlock()
}

// ratelimitOverride - переопределение пользователя.
func (s *Server) ratelimitOverride(userID string) (core.RatelimitOverride, bool) {
	s.rlOverrides.mu.RLock()
	defer s.rlOverrides.mu.RUnlock()

	override, ok := s.rlOverrides.overrides[userID]

	return override, ok
}

// setRatelimitOverride меняет переопределение (nil - снять).
func (s *Server) setRatelimitOverride(userID string, override *core.RatelimitOverride) {
	s.rlOverrides.mu.Lock()
	defer s.rlOverrides.mu.Unlock()

	if s.rlOverrides.overrides == nil {
		s.rlOverrides.overrides = map[string]core.RatelimitOverride{}
		s.rlOverrides.limiters = map[string]*ratelimit.Limiter{}
	}

	for kind := range overriddenKinds {
		delete(s.rlOverrides.limiters, string(kind)+"|"+userID)
	}

	if override == nil {
		delete(s.rlOverrides.overrides, userID)

		return
	}

	s.rlOverrides.overrides[userID] = *override
}

// overrideDecision - решение по переопределенному лимиту пользователя; handled
// == false - переопределения нет, действует общий лимит.
func (s *Server) overrideDecision(kind limitKind, r *http.Request) (decision ratelimit.Decision, handled bool) {
	if !overriddenKinds[kind] {
		return ratelimit.Decision{}, false
	}

	session, ok := sessionFrom(r.Context())
	if !ok {
		return ratelimit.Decision{}, false
	}

	override, ok := s.ratelimitOverride(session.UserID)
	if !ok {
		return ratelimit.Decision{}, false
	}

	if override.Unlimited() {
		return ratelimit.Decision{Allowed: true}, true
	}

	key := string(kind) + "|" + session.UserID

	s.rlOverrides.mu.Lock()

	limiter := s.rlOverrides.limiters[key]
	if limiter == nil {
		limiter = ratelimit.New(ratelimit.Config{PerSecond: float64(override.MessagesPerSecond), Burst: int(override.BurstCount)})
		s.rlOverrides.limiters[key] = limiter
	}

	s.rlOverrides.mu.Unlock()

	// Нулевая скорость при ненулевом burst (или наоборот) - лимит выключен, как
	// у общих лимитов.
	if !(ratelimit.Config{PerSecond: float64(override.MessagesPerSecond), Burst: int(override.BurstCount)}).Enabled() {
		return ratelimit.Decision{Allowed: true}, true
	}

	return limiter.Allow("user:" + session.UserID), true
}
