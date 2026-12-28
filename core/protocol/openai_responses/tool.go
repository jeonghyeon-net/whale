package openai_responses

import "encoding/json/jsontext"

type Tool struct {
	Type        string         `json:"type"` // function
	Name        string         `json:"name"`
	Description string         `json:"description,omitzero"`
	Parameters  jsontext.Value `json:"parameters,omitzero"` // JSON 스키마
	Strict      bool           `json:"strict"`              // 생략하면 서버가 스키마를 바꿀 수 있어 항상 보낸다
}
