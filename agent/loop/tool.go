package loop

import (
	"context"
	"encoding/json/jsontext"
)

type Tool interface {
	Name() string
	Description() string
	Parameters() jsontext.Value
	Parallel() bool
	Run(context.Context, jsontext.Value) (string, error)
}

type FileTool interface {
	Tool
	ReadFile(context.Context, jsontext.Value) (mediaType string, data []byte, err error)
}
