package openai_responses

import "encoding/json/jsontext"

// Item은 대화의 한 칸이다. 받은 Item을 다음 Input에 그대로 넣는다.
type Item struct {
	Type string `json:"type"` // message, reasoning, function_call, function_call_output
	ID   string `json:"id,omitzero"`

	// message
	Role    string    `json:"role,omitzero"`
	Content []Content `json:"content,omitzero"`

	// reasoning
	Summary          []Content `json:"summary,omitzero"`
	EncryptedContent string    `json:"encrypted_content,omitzero"`

	// function_call, function_call_output
	CallID    string `json:"call_id,omitzero"`
	Name      string `json:"name,omitzero"`
	Arguments string `json:"arguments,omitzero"` // JSON 문자열
	Output    any    `json:"output,omitzero"`    // string 또는 []Content

	Extra map[string]jsontext.Value `json:",embed"`
}

type Content struct {
	Type     string `json:"type"` // input_text, input_image, output_text, summary_text
	Text     string `json:"text,omitzero"`
	ImageURL string `json:"image_url,omitzero"`

	Extra map[string]jsontext.Value `json:",embed"`
}
