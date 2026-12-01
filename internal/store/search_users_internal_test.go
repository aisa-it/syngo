package store

import "testing"

// TestEscapeLike — метасимволы LIKE в search_term ищутся буквально: раньше
// search_term "%" выдавал всех пользователей.
func TestEscapeLike(t *testing.T) {
	t.Parallel()

	cases := map[string]string{
		"alice":    "alice",
		"%":        `\%`,
		"a_b":      `a\_b`,
		`back\`:    `back\\`,
		`%_\mixed`: `\%\_\\mixed`,
	}

	for term, want := range cases {
		if got := escapeLike(term); got != want {
			t.Errorf("escapeLike(%q) = %q, want %q", term, got, want)
		}
	}
}
