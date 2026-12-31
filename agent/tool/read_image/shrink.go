package read_image

import (
	"encoding/binary"
	"image"
	"image/color"
)

func redraw(original image.Image, turn turn) *image.RGBA {
	size := turn.size(original.Bounds().Size())
	shown := fitted(size)
	drawn := image.NewRGBA(image.Rectangle{Max: shown})
	minimum := original.Bounds().Min
	sample := pixelSampler(original)
	for y := range shown.Y {
		row := y * drawn.Stride
		for x := range shown.X {
			area := image.Rect(x*size.X/shown.X, y*size.Y/shown.Y, (x+1)*size.X/shown.X, (y+1)*size.Y/shown.Y)
			average := averageArea(sample, turn.area(area, size).Add(minimum))
			index := row + x*4
			drawn.Pix[index] = average.R
			drawn.Pix[index+1] = average.G
			drawn.Pix[index+2] = average.B
			drawn.Pix[index+3] = average.A
		}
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
	return averageArea(pixelSampler(original), area)
}

type pixelFunc func(x, y int) (r, g, b, a uint32)

func averageArea(sample pixelFunc, area image.Rectangle) color.RGBA {
	var red, green, blue, alpha uint64
	for y := area.Min.Y; y < area.Max.Y; y++ {
		for x := area.Min.X; x < area.Max.X; x++ {
			r, g, b, a := sample(x, y)
			red, green, blue, alpha = red+uint64(r), green+uint64(g), blue+uint64(b), alpha+uint64(a)
		}
	}
	count := uint64(area.Dx()*area.Dy()) << 8
	return {R: uint8(red / count), G: uint8(green / count), B: uint8(blue / count), A: uint8(alpha / count)}
}

func pixelSampler(original image.Image) pixelFunc {
	switch image := original.(type) {
	case *image.RGBA:
		pix, stride, minimum := image.Pix, image.Stride, image.Rect.Min
		return func(x, y int) (r, g, b, a uint32) {
			index := (y-minimum.Y)*stride + (x-minimum.X)*4
			red, green, blue, alpha := uint32(pix[index]), uint32(pix[index+1]), uint32(pix[index+2]), uint32(pix[index+3])
			return red * 0x101, green * 0x101, blue * 0x101, alpha * 0x101
		}
	case *image.NRGBA:
		pix, stride, minimum := image.Pix, image.Stride, image.Rect.Min
		return func(x, y int) (r, g, b, a uint32) {
			index := (y-minimum.Y)*stride + (x-minimum.X)*4
			red, green, blue, alpha := uint32(pix[index]), uint32(pix[index+1]), uint32(pix[index+2]), uint32(pix[index+3])
			if alpha != 0xff {
				red = (red | red<<8) * alpha / 0xff
				green = (green | green<<8) * alpha / 0xff
				blue = (blue | blue<<8) * alpha / 0xff
			} else {
				red, green, blue = red*0x101, green*0x101, blue*0x101
			}
			return red, green, blue, alpha * 0x101
		}
	case *image.Gray:
		pix, stride, minimum := image.Pix, image.Stride, image.Rect.Min
		return func(x, y int) (r, g, b, a uint32) {
			value := uint32(pix[(y-minimum.Y)*stride+(x-minimum.X)]) * 0x101
			return value, value, value, 0xffff
		}
	case *image.Gray16:
		pix, stride, minimum := image.Pix, image.Stride, image.Rect.Min
		return func(x, y int) (r, g, b, a uint32) {
			index := (y-minimum.Y)*stride + (x-minimum.X)*2
			value := uint32(binary.BigEndian.Uint16(pix[index:]))
			return value, value, value, 0xffff
		}
	case *image.RGBA64:
		pix, stride, minimum := image.Pix, image.Stride, image.Rect.Min
		return func(x, y int) (r, g, b, a uint32) {
			index := (y-minimum.Y)*stride + (x-minimum.X)*8
			return uint32(binary.BigEndian.Uint16(pix[index:])),
				uint32(binary.BigEndian.Uint16(pix[index+2:])),
				uint32(binary.BigEndian.Uint16(pix[index+4:])),
				uint32(binary.BigEndian.Uint16(pix[index+6:]))
		}
	case *image.NRGBA64:
		pix, stride, minimum := image.Pix, image.Stride, image.Rect.Min
		return func(x, y int) (r, g, b, a uint32) {
			index := (y-minimum.Y)*stride + (x-minimum.X)*8
			alpha := uint32(binary.BigEndian.Uint16(pix[index+6:]))
			red := uint32(binary.BigEndian.Uint16(pix[index:])) * alpha / 0xffff
			green := uint32(binary.BigEndian.Uint16(pix[index+2:])) * alpha / 0xffff
			blue := uint32(binary.BigEndian.Uint16(pix[index+4:])) * alpha / 0xffff
			return red, green, blue, alpha
		}
	case *image.YCbCr:
		return func(x, y int) (r, g, b, a uint32) {
			return image.YCbCrAt(x, y).RGBA()
		}
	case *image.Paletted:
		pix, stride, minimum := image.Pix, image.Stride, image.Rect.Min
		palette := make([][4]uint32, len(image.Palette))
		for index, entry := range image.Palette {
			r, g, b, a := entry.RGBA()
			palette[index] = [4]uint32{r, g, b, a}
		}
		return func(x, y int) (r, g, b, a uint32) {
			entry := palette[pix[(y-minimum.Y)*stride+(x-minimum.X)]]
			return entry[0], entry[1], entry[2], entry[3]
		}
	default:
		return func(x, y int) (r, g, b, a uint32) {
			return original.At(x, y).RGBA()
		}
	}
}
