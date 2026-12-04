package powerlevel_test

import (
	"encoding/json"
	"testing"

	"github.com/aisa-it/syngo/internal/powerlevel"
)

// TestParse — значения уровней как int() в Python: числа, строки с числом
// (пробелы, знак, "_" между цифрами), true/false; остальное - не уровень.
func TestParse(t *testing.T) {
	t.Parallel()

	cases := []struct {
		raw   string
		level int64
		ok    bool
	}{
		{`50`, 50, true},
		{`-1`, -1, true},
		{` 100 `, 100, true},
		{`"50"`, 50, true},
		{`" 50\n"`, 50, true},
		{`"+7"`, 7, true},
		{`"-20"`, -20, true},
		{`"007"`, 7, true},
		{`"1_000"`, 1000, true},
		{`true`, 1, true},
		{`false`, 0, true},
		{`50.5`, 0, false},
		{`1e2`, 0, false},
		{`"5.0"`, 0, false},
		{`"abc"`, 0, false},
		{`""`, 0, false},
		{`"_1"`, 0, false},
		{`"1_"`, 0, false},
		{`"1__0"`, 0, false},
		{`"- 5"`, 0, false},
		{`"0x10"`, 0, false},
		{`"99999999999999999999"`, 0, false},
		{`null`, 0, false},
		{`{}`, 0, false},
		{`[]`, 0, false},
		{``, 0, false},
	}

	for _, tc := range cases {
		level, ok := powerlevel.Parse(json.RawMessage(tc.raw))
		if level != tc.level || ok != tc.ok {
			t.Errorf("Parse(%s) = %d, %v; ожидали %d, %v", tc.raw, level, ok, tc.level, tc.ok)
		}
	}
}

// TestParseAny — то же для значений, разобранных encoding/json.
func TestParseAny(t *testing.T) {
	t.Parallel()

	cases := []struct {
		value any
		level int64
		ok    bool
	}{
		{float64(50), 50, true},
		{float64(50.5), 0, false},
		{json.Number("75"), 75, true},
		{json.Number("7.5"), 0, false},
		{"25", 25, true},
		{"x", 0, false},
		{true, 1, true},
		{3, 3, true},
		{int64(4), 4, true},
		{nil, 0, false},
		{map[string]any{}, 0, false},
	}

	for _, tc := range cases {
		level, ok := powerlevel.ParseAny(tc.value)
		if level != tc.level || ok != tc.ok {
			t.Errorf("ParseAny(%#v) = %d, %v; ожидали %d, %v", tc.value, level, ok, tc.level, tc.ok)
		}
	}
}

// TestIsInteger — только JSON-целые (v10+): строки, bool и дроби - нет.
func TestIsInteger(t *testing.T) {
	t.Parallel()

	cases := []struct {
		raw  string
		want bool
	}{
		{`50`, true},
		{`-3`, true},
		{"\t0\n", true},
		{`"50"`, false},
		{`true`, false},
		{`50.0`, false},
		{`1e2`, false},
		{`null`, false},
		{``, false},
	}

	for _, tc := range cases {
		if got := powerlevel.IsInteger(json.RawMessage(tc.raw)); got != tc.want {
			t.Errorf("IsInteger(%q) = %v, ожидали %v", tc.raw, got, tc.want)
		}
	}
}
