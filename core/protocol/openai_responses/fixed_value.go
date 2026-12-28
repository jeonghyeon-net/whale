package openai_responses

import "encoding/json/jsontext"

type (
	userRole               struct{}
	functionType           struct{}
	functionCallOutputType struct{}
	inputTextType          struct{}
	inputImageType         struct{}
	inputFileType          struct{}
	inputAudioType         struct{}
	jsonSchemaType         struct{}
	alwaysTrue             struct{}
	alwaysFalse            struct{}
)

func (userRole) MarshalJSONTo(e *jsontext.Encoder) error       { return writeString(e, "user") }
func (functionType) MarshalJSONTo(e *jsontext.Encoder) error   { return writeString(e, "function") }
func (inputTextType) MarshalJSONTo(e *jsontext.Encoder) error  { return writeString(e, "input_text") }
func (inputImageType) MarshalJSONTo(e *jsontext.Encoder) error { return writeString(e, "input_image") }
func (inputFileType) MarshalJSONTo(e *jsontext.Encoder) error  { return writeString(e, "input_file") }
func (inputAudioType) MarshalJSONTo(e *jsontext.Encoder) error { return writeString(e, "input_audio") }
func (jsonSchemaType) MarshalJSONTo(e *jsontext.Encoder) error { return writeString(e, "json_schema") }
func (alwaysTrue) MarshalJSONTo(e *jsontext.Encoder) error     { return e.WriteToken(jsontext.True) }
func (alwaysFalse) MarshalJSONTo(e *jsontext.Encoder) error    { return e.WriteToken(jsontext.False) }

func (functionCallOutputType) MarshalJSONTo(e *jsontext.Encoder) error {
	return writeString(e, "function_call_output")
}

func writeString(encoder *jsontext.Encoder, value string) error {
	return encoder.WriteToken(jsontext.String(value))
}
