package openai_responses

type AudioContent struct {
	Type     inputAudioType `json:"type"`
	AudioURL DataURL        `json:"audio_url"`
}
