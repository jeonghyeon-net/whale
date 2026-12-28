package read_image

import (
	"image"
	"image/color"
)

type shrunkImage struct {
	image.Image
	factor int
}

func shrink(original image.Image) image.Image {
	longest := max(original.Bounds().Dx(), original.Bounds().Dy())
	if longest <= longestAcceptedSide {
		return original
	}
	return shrunkImage{Image: original, factor: (longest + longestAcceptedSide - 1) / longestAcceptedSide}
}

func (s shrunkImage) ColorModel() color.Model { return color.RGBA64Model }

func (s shrunkImage) Bounds() image.Rectangle {
	size := s.Image.Bounds().Size().Div(s.factor)
	return image.Rect(0, 0, max(size.X, 1), max(size.Y, 1))
}

func (s shrunkImage) At(x, y int) color.Color {
	corner := s.Image.Bounds().Min.Add(image.Pt(x, y).Mul(s.factor))
	area := image.Rectangle{Min: corner, Max: corner.Add(image.Pt(s.factor, s.factor))}.Intersect(s.Image.Bounds())
	var red, green, blue, alpha uint64
	for index := range area.Dx() * area.Dy() {
		r, g, b, a := s.Image.At(area.Min.X+index%area.Dx(), area.Min.Y+index/area.Dx()).RGBA()
		red, green, blue, alpha = red+uint64(r), green+uint64(g), blue+uint64(b), alpha+uint64(a)
	}
	count := uint64(area.Dx() * area.Dy())
	return color.RGBA64{uint16(red / count), uint16(green / count), uint16(blue / count), uint16(alpha / count)}
}
