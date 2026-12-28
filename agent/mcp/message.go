package mcp

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"fmt"
	"strconv"
)

var acceptSloppyJSON = json.JoinOptions(jsontext.AllowInvalidUTF8(true), jsontext.AllowDuplicateNames(true))

type message struct {
	ID     jsontext.Value `json:"id"`
	Method method         `json:"method"`
	Params struct {
		ProgressToken jsontext.Value `json:"progressToken"`
	} `json:"params"`
	Result jsontext.Value `json:"result"`
	Error  *remoteError   `json:"error"`
}

type remoteError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

func (e *remoteError) Error() string { return fmt.Sprintf("JSON-RPC error %d: %s", e.Code, e.Message) }

func decodeMessage(data []byte) (decoded message, err error) {
	return decoded, json.Unmarshal(data, &decoded, acceptSloppyJSON)
}

func (m message) isRequest() bool {
	return m.Method != "" && len(m.ID) > 0
}

func (m message) answers(asked requestID) bool {
	return m.Method == "" && toRequestID(m.ID) == asked
}

func toRequestID(value jsontext.Value) requestID {
	id, _ := strconv.ParseInt(string(value), 10, 64)
	return requestID(id)
}

type reply struct {
	JSONRPC jsonrpcVersion `json:"jsonrpc"`
	ID      jsontext.Value `json:"id"`
	Result  *struct{}      `json:"result,omitzero"`
	Error   *remoteError   `json:"error,omitzero"`
}

func (m message) reply() reply {
	if m.Method == methodPing {
		return {ID: m.ID, Result: &struct{}{}}
	}
	return {ID: m.ID, Error: &remoteError{Code: -32601, Message: "Method not found"}}
}
