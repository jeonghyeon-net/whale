package web_fetch

import (
	"context"
	"encoding/json/jsontext"
)

func (t Tool) Run(ctx context.Context, data jsontext.Value) (string, error) {
	arguments, err := parseArguments(data)
	if err != nil {
		return "", err
	}
	patience := newPatience(ctx, arguments.idleTimeout())
	defer patience.end()
	page, err := patience.open(arguments.URL)
	if err != nil {
		return "", err
	}
	defer page.close()
	output := &output{maxShownBytes: t.MaxOutputBytes}
	defer output.close()
	notice := page.writeTo(output)
	if ctx.Err() != nil {
		return "", ctx.Err()
	}
	return output.text() + notice, nil
}
