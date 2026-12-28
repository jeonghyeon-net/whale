package openai_chat_completions

import "encoding/json/jsontext"

type ImageContent struct {
	Type     imageURLType `json:"type"`
	ImageURL ImageURL     `json:"image_url"`
}

type ImageURL struct {
	URL Image `json:"url"`
}

type Image struct {
	Format ImageFormat
	Data   []byte
}

func (i Image) MarshalJSONTo(encoder *jsontext.Encoder) error {
	return writeDataURL(encoder, string(i.Format), i.Data)
}

type ImageFormat string

const (
	ImageFormatPNG  ImageFormat = "image/png"
	ImageFormatJPEG ImageFormat = "image/jpeg"
	ImageFormatGIF  ImageFormat = "image/gif"
	ImageFormatWebP ImageFormat = "image/webp"
)
