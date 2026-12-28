package mcp

import (
	"encoding/base64"
	"fmt"
	"iter"
	"slices"

	"github.com/jeonghyeon-net/whale/agent/tool/read_image"
)

func (r callResult) prepareImages() {
	for index := range r.Content {
		r.Content[index].prepareImage()
	}
}

func (p *contentPart) prepareImage() {
	if p.Type != "image" {
		return
	}
	data, err := base64.StdEncoding.DecodeString(p.Data)
	if err != nil {
		p.pictureProblem = err
		return
	}
	p.picture, p.pictureProblem = read_image.Prepare(data)
}

func (r callResult) images() iter.Seq2[string, []byte] {
	images := slices.DeleteFunc(slices.Clone(r.Content), func(part contentPart) bool { return part.picture.Content == nil })
	return func(yield func(string, []byte) bool) {
		for index := 0; index < len(images) && yield(images[index].picture.MediaType, images[index].picture.Content); index++ {
		}
	}
}

func (p contentPart) describeImage() string {
	if p.pictureProblem != nil {
		return "[image unavailable: " + p.pictureProblem.Error() + "]"
	}
	return fmt.Sprintf("[image: %s, %d x %d pixels]", p.picture.MediaType, p.picture.ShownSize.X, p.picture.ShownSize.Y)
}
