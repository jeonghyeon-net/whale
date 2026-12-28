package openai_responses

type (
	userRole               struct{}
	functionType           struct{}
	functionCallOutputType struct{}
	inputTextType          struct{}
	inputImageType         struct{}
	inputFileType          struct{}
	inputAudioType         struct{}
	alwaysTrue             struct{}
	alwaysFalse            struct{}
)

func (userRole) MarshalText() ([]byte, error)     { return []byte("user"), nil }
func (functionType) MarshalText() ([]byte, error) { return []byte("function"), nil }
func (functionCallOutputType) MarshalText() ([]byte, error) {
	return []byte("function_call_output"), nil
}
func (inputTextType) MarshalText() ([]byte, error)  { return []byte("input_text"), nil }
func (inputImageType) MarshalText() ([]byte, error) { return []byte("input_image"), nil }
func (inputFileType) MarshalText() ([]byte, error)  { return []byte("input_file"), nil }
func (inputAudioType) MarshalText() ([]byte, error) { return []byte("input_audio"), nil }
func (alwaysTrue) MarshalJSON() ([]byte, error)     { return []byte("true"), nil }
func (alwaysFalse) MarshalJSON() ([]byte, error)    { return []byte("false"), nil }
