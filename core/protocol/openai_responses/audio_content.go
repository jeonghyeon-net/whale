package openai_responses

import "encoding/json/jsontext"

type AudioContent struct {
	Type     inputAudioType `json:"type"`
	AudioURL Audio          `json:"audio_url"`
}

type Audio struct {
	Format AudioFormat
	Data   []byte
}

func (a Audio) MarshalJSONTo(encoder *jsontext.Encoder) error {
	return writeDataURL(encoder, string(a.Format), a.Data)
}

type AudioFormat string

const (
	AudioFormatWAV  AudioFormat = "audio/wav"
	AudioFormatMP3  AudioFormat = "audio/mpeg"
	AudioFormatM4A  AudioFormat = "audio/mp4"
	AudioFormatWebM AudioFormat = "audio/webm"
	AudioFormatOgg  AudioFormat = "audio/ogg"
)
