package openai_chat_completions

type AudioContent struct {
	Type       inputAudioType `json:"type"`
	InputAudio InputAudio     `json:"input_audio"`
}

type InputAudio struct {
	Data   []byte      `json:"data"`
	Format AudioFormat `json:"format"`
}

type AudioFormat string

const (
	AudioFormatWAV AudioFormat = "wav"
	AudioFormatMP3 AudioFormat = "mp3"
)
