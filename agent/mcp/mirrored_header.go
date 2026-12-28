package mcp

import (
	"cmp"
	"encoding/base64"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"net/http"
	"strings"
)

func (r request) mirror(header http.Header) {
	header.Set("Mcp-Method", string(r.Method))
	if name := cmp.Or(r.Params.Name, r.Params.URI); name != "" {
		header.Set("Mcp-Name", headerValue(name))
	}
	mirrorArguments(header, r.schema, r.Params.Arguments)
}

func mirrorArguments(header http.Header, schema, value jsontext.Value) {
	var described struct {
		Header     string                    `json:"x-mcp-header"`
		Properties map[string]jsontext.Value `json:"properties"`
	}
	if json.Unmarshal(schema, &described, acceptSloppyJSON) != nil {
		return
	}
	if described.Header != "" && value.Kind() != 'n' {
		header.Set("Mcp-Param-"+described.Header, headerValue(plainText(value)))
	}
	var arguments map[string]jsontext.Value
	json.Unmarshal(value, &arguments, acceptSloppyJSON)
	for name, argument := range arguments {
		mirrorArguments(header, described.Properties[name], argument)
	}
}

func plainText(value jsontext.Value) string {
	if value.Kind() != '"' {
		return string(value)
	}
	text, _ := jsontext.AppendUnquote(nil, value)
	return string(text)
}

func headerValue(text string) string {
	isEncoded := strings.HasPrefix(text, "=?base64?") && strings.HasSuffix(text, "?=")
	if !isEncoded && strings.TrimSpace(text) == text && !strings.ContainsFunc(text, isUnsafeInHeader) {
		return text
	}
	return "=?base64?" + base64.StdEncoding.EncodeToString([]byte(text)) + "?="
}

func isUnsafeInHeader(character rune) bool {
	return character != '\t' && (character < ' ' || character > '~')
}
