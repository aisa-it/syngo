// Package powerlevel разбирает значения уровней m.room.power_levels так же, как
// Synapse: int(value) в Python (event_auth.get_user_power_level, get_named_level,
// _check_power_levels).
//
// В комнатах до v10 уровень может быть строкой с целым числом ("50") и даже
// логическим значением (int(True) == 1); v10 разрешает только целые числа
// (enforce_int_power_levels), это проверяет авторизация события, а не разбор.
package powerlevel

import (
	"bytes"
	"encoding/json"
	"math"
	"strconv"
	"strings"
	"unicode"
)

// Parse - целое значение уровня из JSON: целое число, строка с целым числом
// (пробелы по краям, знак, "_" между цифрами - как int() в Python) или
// true/false. ok == false - значение уровнем быть не может (null, дробь,
// объект, нечисловая строка).
func Parse(raw json.RawMessage) (level int64, ok bool) {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 {
		return 0, false
	}

	switch trimmed[0] {
	case '"':
		var text string
		if json.Unmarshal(trimmed, &text) != nil {
			return 0, false
		}

		return ParseString(text)
	case 't', 'f':
		var flag bool
		if json.Unmarshal(trimmed, &flag) != nil {
			return 0, false
		}

		if flag {
			return 1, true
		}

		return 0, true
	}

	var number json.Number
	if json.Unmarshal(trimmed, &number) != nil {
		return 0, false
	}

	value, err := number.Int64()
	if err != nil {
		return 0, false
	}

	return value, true
}

// ParseAny - то же для значения, уже разобранного encoding/json в any
// (float64, json.Number, string, bool).
func ParseAny(value any) (level int64, ok bool) {
	switch v := value.(type) {
	case float64:
		if v != math.Trunc(v) || v > math.MaxInt64 || v < math.MinInt64 {
			return 0, false
		}

		return int64(v), true
	case int:
		return int64(v), true
	case int64:
		return v, true
	case json.Number:
		n, err := v.Int64()

		return n, err == nil
	case string:
		return ParseString(v)
	case bool:
		if v {
			return 1, true
		}

		return 0, true
	}

	return 0, false
}

// IsInteger - значение - JSON-целое (не строка, не bool): так уровни обязаны
// выглядеть в комнатах v10+ (enforce_int_power_levels).
func IsInteger(raw json.RawMessage) bool {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || (trimmed[0] != '-' && (trimmed[0] < '0' || trimmed[0] > '9')) {
		return false
	}

	var number json.Number
	if json.Unmarshal(trimmed, &number) != nil {
		return false
	}

	_, err := number.Int64()

	return err == nil
}

// ParseString - int(text) в Python для десятичной записи: пробелы по краям,
// необязательный знак, цифры с одиночными "_" между ними.
func ParseString(text string) (level int64, ok bool) {
	text = strings.TrimFunc(text, unicode.IsSpace)

	sign := ""
	if text != "" && (text[0] == '+' || text[0] == '-') {
		if text[0] == '-' {
			sign = "-"
		}

		text = text[1:]
	}

	if text == "" || text[0] == '_' || text[len(text)-1] == '_' || strings.Contains(text, "__") {
		return 0, false
	}

	digits := strings.ReplaceAll(text, "_", "")
	for _, r := range digits {
		if r < '0' || r > '9' {
			return 0, false
		}
	}

	value, err := strconv.ParseInt(sign+digits, 10, 64)
	if err != nil {
		return 0, false
	}

	return value, true
}
