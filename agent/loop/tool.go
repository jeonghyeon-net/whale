package loop

import (
	"context"
	"encoding/json/jsontext"
	"iter"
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
	RunWithFiles(context.Context, jsontext.Value) (text string, files iter.Seq2[string, []byte], err error)
}
