package openai_chat_completions

type ResponseFormat struct {
	Type       jsonSchemaType  `json:"type"`
	JSONSchema NamedJSONSchema `json:"json_schema"`
}

type NamedJSONSchema struct {
	Name   string     `json:"name"`
	Schema JSONSchema `json:"schema"`
	Strict alwaysTrue `json:"strict"`
}
