package openai_chat_completions

import "encoding/json/jsontext"

type PDFContent struct {
	Type fileType `json:"type"`
	File PDFFile  `json:"file"`
}

type PDFFile struct {
	Filename string `json:"filename"`
	Data     PDF    `json:"file_data"`
}

type PDF []byte

func (p PDF) MarshalJSONTo(encoder *jsontext.Encoder) error {
	return writeDataURL(encoder, "application/pdf", p)
}
