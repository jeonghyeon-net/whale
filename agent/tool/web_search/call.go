package web_search

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"maps"
)

type call struct {
	Version string     `json:"jsonrpc"`
	ID      int        `json:"id"`
	Method  string     `json:"method"`
	Params  callParams `json:"params"`
}

type callParams struct {
	Name      string                    `json:"name"`
	Arguments map[string]jsontext.Value `json:"arguments"`
}

func (s *Service) encodeCall(query query, maxResults int) ([]byte, error) {
	arguments := map[string]jsontext.Value{}
	for name, argument := range s.Arguments {
		arguments[name] = argument.encode(query, maxResults)
	}
	maps.DeleteFunc(arguments, func(_ string, value jsontext.Value) bool { return value == nil })
	params := callParams{Name: s.Tool, Arguments: arguments}
	return json.Marshal(call{Version: "2.0", ID: 1, Method: "tools/call", Params: params})
}

func (a Argument) encode(text query, maxResults int) (value jsontext.Value) {
	switch {
	case a == ArgumentQuery:
		value, _ = json.Marshal(text)
	case a == ArgumentQueryList:
		value, _ = json.Marshal([]query{text})
	case a == ArgumentSession:
		value, _ = json.Marshal(session)
	case a == ArgumentMaxResults && maxResults > 0:
		value, _ = json.Marshal(maxResults)
	}
	return value
}
