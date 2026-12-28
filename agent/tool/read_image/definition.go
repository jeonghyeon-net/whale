package read_image

import (
	"encoding/json/jsontext"
)

type Tool struct {
	Directory string
}

func (Tool) Name() string               { return "read_image" }
func (Tool) Description() string        { return description }
func (Tool) Parameters() jsontext.Value { return jsontext.Value(parameters) }
func (Tool) Parallel() bool             { return true }

const description = "Read a PNG/JPEG/WebP/GIF file and return the image itself. Large images are downscaled automatically; do not install image libraries or create thumbnails to inspect an image."

const parameters = `{
	"type": "object",
	"properties": {
		"file_path": {"type": "string", "description": "Path to the image file, resolved by the filesystem backend."}
	},
	"required": ["file_path"]
}`
