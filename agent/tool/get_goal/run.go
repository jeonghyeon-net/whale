package get_goal

import (
	"context"
	"encoding/json/jsontext"
)

func (t Tool) Run(context.Context, jsontext.Value) (string, error) {
	return t.Goals.Describe()
}
