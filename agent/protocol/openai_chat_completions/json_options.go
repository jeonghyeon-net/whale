package openai_chat_completions

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
)

var replaceBrokenText = jsontext.AllowInvalidUTF8(true)

var acceptSloppyJSON = json.JoinOptions(replaceBrokenText, jsontext.AllowDuplicateNames(true))
