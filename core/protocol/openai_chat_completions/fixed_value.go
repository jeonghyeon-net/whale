package openai_chat_completions

import "encoding/json/jsontext"

type (
	systemRole     struct{}
	userRole       struct{}
	assistantRole  struct{}
	toolRole       struct{}
	functionType   struct{}
	textType       struct{}
	imageURLType   struct{}
	fileType       struct{}
	inputAudioType struct{}
	jsonSchemaType struct{}
	alwaysTrue     struct{}
)

func (systemRole) MarshalJSONTo(e *jsontext.Encoder) error     { return writeString(e, "system") }
func (userRole) MarshalJSONTo(e *jsontext.Encoder) error       { return writeString(e, "user") }
func (assistantRole) MarshalJSONTo(e *jsontext.Encoder) error  { return writeString(e, "assistant") }
func (toolRole) MarshalJSONTo(e *jsontext.Encoder) error       { return writeString(e, "tool") }
func (functionType) MarshalJSONTo(e *jsontext.Encoder) error   { return writeString(e, "function") }
func (textType) MarshalJSONTo(e *jsontext.Encoder) error       { return writeString(e, "text") }
func (imageURLType) MarshalJSONTo(e *jsontext.Encoder) error   { return writeString(e, "image_url") }
func (fileType) MarshalJSONTo(e *jsontext.Encoder) error       { return writeString(e, "file") }
func (inputAudioType) MarshalJSONTo(e *jsontext.Encoder) error { return writeString(e, "input_audio") }
func (jsonSchemaType) MarshalJSONTo(e *jsontext.Encoder) error { return writeString(e, "json_schema") }
func (alwaysTrue) MarshalJSONTo(e *jsontext.Encoder) error     { return e.WriteToken(jsontext.True) }

func writeString(encoder *jsontext.Encoder, value string) error {
	return encoder.WriteToken(jsontext.String(value))
}
