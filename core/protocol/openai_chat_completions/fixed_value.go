package openai_chat_completions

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
	alwaysTrue     struct{}
)

func (systemRole) MarshalText() ([]byte, error)     { return []byte("system"), nil }
func (userRole) MarshalText() ([]byte, error)       { return []byte("user"), nil }
func (assistantRole) MarshalText() ([]byte, error)  { return []byte("assistant"), nil }
func (toolRole) MarshalText() ([]byte, error)       { return []byte("tool"), nil }
func (functionType) MarshalText() ([]byte, error)   { return []byte("function"), nil }
func (textType) MarshalText() ([]byte, error)       { return []byte("text"), nil }
func (imageURLType) MarshalText() ([]byte, error)   { return []byte("image_url"), nil }
func (fileType) MarshalText() ([]byte, error)       { return []byte("file"), nil }
func (inputAudioType) MarshalText() ([]byte, error) { return []byte("input_audio"), nil }
func (alwaysTrue) MarshalJSON() ([]byte, error)     { return []byte("true"), nil }
