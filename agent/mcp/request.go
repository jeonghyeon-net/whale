package mcp

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
)

type (
	requestID       int64
	method          string
	protocolVersion string
)

const (
	methodInitialize    method = "initialize"
	methodInitialized   method = "notifications/initialized"
	methodDiscover      method = "server/discover"
	methodListTools     method = "tools/list"
	methodCallTool      method = "tools/call"
	methodListResources method = "resources/list"
	methodListTemplates method = "resources/templates/list"
	methodReadResource  method = "resources/read"
	methodCancelled     method = "notifications/cancelled"
	methodProgress      method = "notifications/progress"
	methodPing          method = "ping"
)

type request struct {
	JSONRPC    jsonrpcVersion `json:"jsonrpc"`
	ID         requestID      `json:"id,omitzero"`
	Method     method         `json:"method"`
	Params     parameters     `json:"params"`
	version    protocolVersion
	schema     jsontext.Value
	mirrorPlan *headerPlan
	alive      func()
}

type parameters struct {
	ProtocolVersion protocolVersion `json:"protocolVersion,omitzero"`
	Capabilities    *capabilities   `json:"capabilities,omitzero"`
	ClientInfo      *clientInfo     `json:"clientInfo,omitzero"`
	Cursor          *cursor         `json:"cursor,omitzero"`
	Name            string          `json:"name,omitzero"`
	URI             string          `json:"uri,omitzero"`
	Arguments       jsontext.Value  `json:"arguments,omitzero"`
	RequestID       requestID       `json:"requestId,omitzero"`
	Meta            metadata        `json:"_meta,omitzero"`
}

type metadata struct {
	ProgressToken   requestID       `json:"progressToken,omitzero"`
	ProtocolVersion protocolVersion `json:"io.modelcontextprotocol/protocolVersion,omitzero"`
	Capabilities    *capabilities   `json:"io.modelcontextprotocol/clientCapabilities,omitzero"`
	ClientInfo      *clientInfo     `json:"io.modelcontextprotocol/clientInfo,omitzero"`
}

type clientInfo struct {
	Name    string `json:"name"`
	Version string `json:"version"`
}

type (
	capabilities   struct{}
	cursor         string
	jsonrpcVersion struct{}
)

func (jsonrpcVersion) MarshalJSONTo(encoder *jsontext.Encoder) error {
	return encoder.WriteToken(jsontext.String("2.0"))
}

func encode[M request | reply | resourcePage](message M) []byte {
	data, _ := json.Marshal(message, acceptSloppyJSON)
	return data
}
