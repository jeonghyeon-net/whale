package write

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
)

type arguments struct {
	FilePath string  `json:"file_path"`
	Content  *string `json:"content"`
}

func parseArguments(data jsontext.Value) (arguments, error) {
	var parsed arguments
	if err := json.Unmarshal(data, &parsed); err != nil {
		return parsed, fmt.Errorf("invalid arguments: %w", err)
	}
	return parsed, parsed.validate()
}

func (a arguments) validate() error {
	if a.FilePath == "" || a.Content == nil {
		return errors.New("file_path and content are required")
	}
	return nil
}
