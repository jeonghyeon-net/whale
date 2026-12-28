package openai_responses

type FileContent struct {
	Type     inputFileType `json:"type"`
	Filename string        `json:"filename"`
	FileData DataURL       `json:"file_data"`
}
