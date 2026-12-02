package outbox

import (
	"strings"
	"testing"
	"unicode/utf8"
)

// TestSnippetIsValidUTF8 — текст ошибки для last_error и dead-letter всегда
// валидный UTF-8 без NUL и не длиннее 400 символов, даже если тело ответа
// обрезано посреди многобайтного символа. Иначе PostgreSQL отвергал запись,
// попытка не засчитывалась, и пачка повторялась бесконечно.
func TestSnippetIsValidUTF8(t *testing.T) {
	t.Parallel()

	cut := []byte("отказ")[:3] // «о» и половина «т»

	cases := map[string][]byte{
		"обрезанный символ": append([]byte("403: "), cut...),
		"NUL":               []byte("bad\x00body"),
		"длинное":           []byte(strings.Repeat("я", 500)),
		"пустое":            nil,
	}

	for name, body := range cases {
		got := snippet(body)

		if !utf8.ValidString(got) {
			t.Errorf("%s: невалидный UTF-8: %q", name, got)
		}

		if strings.ContainsRune(got, 0) {
			t.Errorf("%s: NUL в тексте: %q", name, got)
		}

		if n := utf8.RuneCountInString(got); n > 401 {
			t.Errorf("%s: %d символов, ожидали не больше 400 и «…»", name, n)
		}
	}
}
