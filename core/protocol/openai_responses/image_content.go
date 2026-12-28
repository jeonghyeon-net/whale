package openai_responses

import "encoding/json/jsontext"

type ImageContent struct {
	Type     inputImageType `json:"type"`
	ImageURL Image          `json:"image_url"`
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
