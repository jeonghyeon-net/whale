package read_image

import (
	"encoding/binary"
	"errors"
	"fmt"
	"image"
)

const webP = "image/webp"

func checkWebP(content []byte) (image.Point, error) {
	width, height := webPSize(content)
	if min(width, height) == 0 || int(binary.LittleEndian.Uint32(content[4:]))+8 > len(content) {
		return {}, errors.New("this WebP image is damaged or incomplete")
	}
	if max(width, height) > longestAcceptedSide {
		return {}, fmt.Errorf("this WebP image has %d x %d pixels; convert it to a PNG or JPEG of at most %d pixels a side", width, height, longestAcceptedSide)
	}
	return image.Pt(width, height), nil
}

func webPSize(content []byte) (width, height int) {
	if len(content) < 30 {
		return 0, 0
	}
	little := binary.LittleEndian
	switch string(content[12:16]) {
	case "VP8X":
		return int(little.Uint32(content[24:])&0xffffff) + 1, int(little.Uint32(content[26:])>>8) + 1
	case "VP8L":
		bits := little.Uint32(content[21:])
		return int(bits&0x3fff) + 1, int(bits>>14&0x3fff) + 1
	}
	return int(little.Uint16(content[26:]) & 0x3fff), int(little.Uint16(content[28:]) & 0x3fff)
}
