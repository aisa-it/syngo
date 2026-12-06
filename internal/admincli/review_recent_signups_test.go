package admincli

import (
	"strings"
	"testing"
	"time"
)

func TestParseReviewDuration(t *testing.T) {
	for raw, want := range map[string]time.Duration{
		"7d":  7 * 24 * time.Hour,
		"1w":  7 * 24 * time.Hour,
		"2h":  2 * time.Hour,
		"30m": 30 * time.Minute,
	} {
		got, err := parseReviewDuration(raw)
		if err != nil || got != want {
			t.Errorf("parseReviewDuration(%q) = %v, %v; want %v", raw, got, err, want)
		}
	}
	for _, raw := range []string{"", "0s", "tomorrow", "-1d"} {
		if _, err := parseReviewDuration(raw); err == nil {
			t.Errorf("parseReviewDuration(%q) accepted", raw)
		}
	}
}

func TestPrintRecentUser(t *testing.T) {
	var out strings.Builder
	err := printRecentUser(&out, recentUser{
		userID: "@alice:test.local", createdAt: time.Date(2026, 11, 27, 12, 0, 0, 0, time.UTC),
		ips: []string{"192.0.2.1"}, emails: []string{"alice@example.org"}, publicRooms: []string{"#general:test.local"}, privateRooms: []string{"!private:test.local"},
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"@alice:test.local", "192.0.2.1", "public rooms: 1 (#general:test.local)", "private rooms: 1", "# Email: alice@example.org"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("output %q does not contain %q", out.String(), want)
		}
	}
}
