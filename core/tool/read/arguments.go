package read

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
)

type arguments struct {
	FilePath string `json:"file_path"`
	Offset   int    `json:"offset"`
	Limit    int    `json:"limit"`
}

func parseArguments(data jsontext.Value) (arguments, error) {
	var parsed arguments
	if err := json.Unmarshal(data, &parsed); err != nil {
		return parsed, fmt.Errorf("invalid arguments: %w", err)
	}
	return parsed, parsed.validate()
}

func (a arguments) validate() error {
	if a.FilePath == "" {
		return errors.New("file_path is required")
	}
	return nil
}
