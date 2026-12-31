package loop

import (
	"bytes"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"math"
	"strconv"
	"strings"
)

type parameter struct {
	Type jsontext.Value `json:"type"`
}

type fitSchema struct {
	properties map[string]parameter
}

func fitArguments(arguments, schema jsontext.Value) jsontext.Value {
	return fitArgumentsWithSchema(arguments, parseFitSchema(schema))
}

func parseFitSchema(schema jsontext.Value) fitSchema {
	var expected struct {
		Properties map[string]parameter `json:"properties"`
	}
	if json.Unmarshal(schema, &expected) != nil {
		return fitSchema{}
	}
	return fitSchema{properties: expected.Properties}
}

func fitArgumentsWithSchema(arguments jsontext.Value, schema fitSchema) jsontext.Value {
	if len(schema.properties) == 0 {
		return arguments
	}
	var given map[string]jsontext.Value
	if json.Unmarshal(arguments, &given) != nil {
		return arguments
	}
	hasChanged := false
	for name, value := range given {
		expected, known := schema.properties[name]
		if !known {
			continue
		}
		fitted := expected.fit(value)
		if bytes.Equal(fitted, value) {
			continue
		}
		given[name] = fitted
		hasChanged = true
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
	if string(p.Type) == `"integer"` && value.Kind() == '0' && !bytes.ContainsAny(value, ".eE") {
		return value
	}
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
	if value.Kind() != '"' {
		return value
	}
	if string(p.Type) == `"boolean"` {
		inside = jsontext.Value(strings.ToLower(string(inside)))
	}
	if !inside.IsValid() {
		return value
	}
	var allowed jsontext.Kind
	switch string(p.Type) {
	case `"number"`:
		allowed = '0'
	case `"array"`:
		allowed = '['
	case `"object"`:
		allowed = '{'
	case `"boolean"`:
		if inside.Kind() == 't' || inside.Kind() == 'f' {
			return inside
		}
		return value
	default:
		return value
	}
	if inside.Kind() != allowed {
		return value
	}
	return inside
}
