package loop

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"math"
	"strconv"
	"strings"
)

type parameter struct {
	Type jsontext.Value `json:"type"`
}

func fitArguments(arguments, schema jsontext.Value) jsontext.Value {
	var expected struct {
		Properties map[string]parameter `json:"properties"`
	}
	var given map[string]jsontext.Value
	if json.Unmarshal(schema, &expected) != nil || json.Unmarshal(arguments, &given) != nil {
		return arguments
	}
	hasChanged := false
	for name, value := range given {
		given[name] = expected.Properties[name].fit(value)
		hasChanged = hasChanged || string(given[name]) != string(value)
	}
	if !hasChanged {
		return arguments
	}
	fitted, err := json.Marshal(given)
	if err != nil {
		return arguments
	}
	return fitted
}

func (p parameter) fit(value jsontext.Value) jsontext.Value {
	text := strings.TrimSpace(string(value))
	if value.Kind() == '"' {
		json.Unmarshal(value, &text)
	}
	inside := jsontext.Value(strings.TrimSpace(text))
	switch string(p.Type) {
	case `"integer"`:
		return wholeNumber(value, string(inside))
	case `"number"`, `"array"`, `"object"`, `"boolean"`:
		return p.unquoted(value, inside)
	}
	return value
}

func wholeNumber(value jsontext.Value, text string) jsontext.Value {
	number, err := strconv.ParseFloat(text, 64)
	isPlain := value.Kind() == '0' && !strings.ContainsAny(text, ".eE")
	if err != nil || isPlain || number != math.Trunc(number) || math.Abs(number) > 1<<53 {
		return value
	}
	return strconv.AppendInt(nil, int64(number), 10)
}

func (p parameter) unquoted(value, inside jsontext.Value) jsontext.Value {
	kinds := map[string]string{`"number"`: "0", `"array"`: "[", `"object"`: "{", `"boolean"`: "tf"}
	if lower := jsontext.Value(strings.ToLower(string(inside))); string(p.Type) == `"boolean"` {
		inside = lower
	}
	if value.Kind() != '"' || !inside.IsValid() || !strings.ContainsRune(kinds[string(p.Type)], rune(inside.Kind())) {
		return value
	}
	return inside
}
