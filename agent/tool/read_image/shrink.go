package read_image

import (
	"image"
	"image/color"
)

func redraw(original image.Image, turn turn) *image.RGBA {
	size := turn.size(original.Bounds().Size())
	shown := fitted(size)
	drawn := image.NewRGBA(image.Rectangle{Max: shown})
	for index := range shown.X * shown.Y {
		x, y := index%shown.X, index/shown.X
		area := image.Rect(x*size.X/shown.X, y*size.Y/shown.Y, (x+1)*size.X/shown.X, (y+1)*size.Y/shown.Y)
		drawn.SetRGBA(x, y, average(original, turn.area(area, size)))
	}
	return drawn
}

func fitted(size image.Point) image.Point {
	longest := max(size.X, size.Y)
	if longest <= longestAcceptedSide {
		return size
	}
	return image.Pt(max(size.X*longestAcceptedSide/longest, 1), max(size.Y*longestAcceptedSide/longest, 1))
}

func average(original image.Image, area image.Rectangle) color.RGBA {
	area = area.Add(original.Bounds().Min)
	var red, green, blue, alpha uint64
	for index := range area.Dx() * area.Dy() {
		r, g, b, a := original.At(area.Min.X+index%area.Dx(), area.Min.Y+index/area.Dx()).RGBA()
		red, green, blue, alpha = red+uint64(r), green+uint64(g), blue+uint64(b), alpha+uint64(a)
	}
	count := uint64(area.Dx()*area.Dy()) << 8
	return {R: uint8(red / count), G: uint8(green / count), B: uint8(blue / count), A: uint8(alpha / count)}
}
