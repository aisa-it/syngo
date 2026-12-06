package config_test

import (
	"strings"
	"testing"
	"time"

	"github.com/aisa-it/syngo/internal/config"
)

func TestEmailConfigValidationUnit(t *testing.T) {
	cfg := validProd()
	if cfg.Email.Enabled() {
		t.Fatal("email enabled by default")
	}
	if !cfg.RateLimit.RequestToken.Enabled || cfg.RateLimit.RequestToken.Burst != 3 {
		t.Fatalf("request token defaults = %+v", cfg.RateLimit.RequestToken)
	}
	if _, ok := cfg.RateLimit.Actions()["rate_limit.request_token"]; !ok {
		t.Fatal("request_token missing from rate limit actions")
	}

	cfg.Email.NotifFrom = "%(app)s <noreply@example.org>"
	if err := cfg.Validate(); err == nil || !strings.Contains(err.Error(), "public_baseurl") {
		t.Fatalf("missing public_baseurl: %v", err)
	}
	cfg.Server.PublicBaseurl = "https://matrix.example.org"
	if err := cfg.Validate(); err != nil {
		t.Fatalf("valid email config: %v", err)
	}

	cfg.Email.NotifFrom = "not an address"
	if err := cfg.Validate(); err == nil || !strings.Contains(err.Error(), "notif_from") {
		t.Fatalf("invalid sender: %v", err)
	}
	cfg.Email.NotifFrom = "noreply@example.org"
	cfg.Email.NotifDelayBeforeMail = config.Duration(-time.Second)
	if err := cfg.Validate(); err == nil || !strings.Contains(err.Error(), "notif_delay_before_mail") {
		t.Fatalf("negative notification delay: %v", err)
	}
	cfg.Email.NotifDelayBeforeMail = 0
	cfg.Email.ValidationTokenLifetime = 0
	if err := cfg.Validate(); err == nil || !strings.Contains(err.Error(), "validation_token_lifetime") {
		t.Fatalf("zero validation lifetime: %v", err)
	}
}
