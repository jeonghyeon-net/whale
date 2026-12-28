package openai_chat_completions

type PDFContent struct {
	Type fileType `json:"type"`
	File PDFFile  `json:"file"`
}

type PDFFile struct {
	Filename string `json:"filename"`
	Data     PDF    `json:"file_data"`
}

type PDF []byte

func (p PDF) MarshalText() ([]byte, error) {
	return DataURL{MediaType: "application/pdf", Data: p}.MarshalText()
}
