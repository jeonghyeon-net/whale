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
	plan := r.mirrorPlan
	if plan == nil && len(r.schema) > 0 {
		plan = newHeaderPlan(r.schema)
	}
	mirrorArguments(header, plan, r.Params.Arguments)
}

type headerPlan struct {
	header     string
	properties map[string]*headerPlan
}

func newHeaderPlan(schema jsontext.Value) *headerPlan {
	var described struct {
		Header     string                    `json:"x-mcp-header"`
		Properties map[string]jsontext.Value `json:"properties"`
	}
	if json.Unmarshal(schema, &described, acceptSloppyJSON) != nil {
		return &headerPlan{}
	}
	plan := &headerPlan{header: described.Header}
	for name, property := range described.Properties {
		child := newHeaderPlan(property)
		if child.header != "" || len(child.properties) > 0 {
			if plan.properties == nil {
				plan.properties = map[string]*headerPlan{}
			}
			plan.properties[name] = child
		}
	}
	return plan
}

func mirrorArguments(header http.Header, plan *headerPlan, value jsontext.Value) {
	if plan == nil {
		return
	}
	if plan.header != "" && value.Kind() != 'n' {
		header.Set("Mcp-Param-"+plan.header, headerValue(plainText(value)))
	}
	if len(plan.properties) == 0 || value.Kind() != '{' {
		return
	}
	var arguments map[string]jsontext.Value
	if json.Unmarshal(value, &arguments, acceptSloppyJSON) != nil {
		return
	}
	for name, child := range plan.properties {
		if argument, found := arguments[name]; found {
			mirrorArguments(header, child, argument)
		}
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
