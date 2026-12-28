package opencode

import (
	"encoding/json/jsontext"

	"github.com/jeonghyeon-net/whale/agent/session"
)

func validArguments(arguments session.EncodedJSON) session.EncodedJSON {
	value := jsontext.Value(arguments)
	if value.Kind() != '{' || !value.IsValid(jsontext.AllowInvalidUTF8(true), jsontext.AllowDuplicateNames(true)) {
		return "{}"
	}
	return arguments
}
