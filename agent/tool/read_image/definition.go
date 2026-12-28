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

const description = "Read a PNG/JPEG/WebP/GIF file, show the original image to the user, and return the image itself. Large images are downscaled automatically; use this when the user asks to see an image. Do not draw ASCII art or install image libraries."

const parameters = `{
	"type": "object",
	"properties": {
		"file_path": {"type": "string", "description": "Path to the image file, resolved by the filesystem backend."}
	},
	"required": ["file_path"]
}`
