package openai_responses

import "encoding/json/jsontext"

type FileContent struct {
	Type     inputFileType `json:"type"`
	Filename string        `json:"filename"`
	FileData File          `json:"file_data"`
}

type File struct {
	MediaType MediaType
	Data      []byte
}

func (f File) MarshalJSONTo(encoder *jsontext.Encoder) error {
	return writeDataURL(encoder, string(f.MediaType), f.Data)
}

type MediaType string
