package read_image

import (
	"bytes"
	"encoding/binary"
	"image"
)

type turn int

const upright turn = 1

func (t turn) isSideways() bool { return t >= 5 }

func (t turn) size(stored image.Point) image.Point {
	if t.isSideways() {
		return image.Pt(stored.Y, stored.X)
	}
	return stored
}

func (t turn) area(shown image.Rectangle, size image.Point) image.Rectangle {
	left, right := shown.Min.X, shown.Max.X
	top, bottom := shown.Min.Y, shown.Max.Y
	if t == 2 || t == 3 || t == 6 || t == 7 {
		left, right = size.X-right, size.X-left
	}
	if t == 3 || t == 4 || t == 7 || t == 8 {
		top, bottom = size.Y-bottom, size.Y-top
	}
	if t.isSideways() {
		return image.Rect(top, left, bottom, right)
	}
	return image.Rect(left, top, right, bottom)
}

const orientationTag = 0x0112

func readTurn(content []byte) turn {
	start := bytes.Index(content[:min(len(content), 1<<17)], []byte("Exif\x00\x00"))
	if !bytes.HasPrefix(content, []byte{0xff, 0xd8}) || start < 0 {
		return upright
	}
	data := content[start+len("Exif\x00\x00"):]
	if len(data) < 8 {
		return upright
	}
	var order binary.ByteOrder = binary.BigEndian
	if data[0] == 'I' {
		order = binary.LittleEndian
	}
	return findTurn(data, order)
}

func findTurn(data []byte, order binary.ByteOrder) turn {
	at := int(order.Uint32(data[4:])) + 2
	for at+12 <= len(data) && order.Uint16(data[at:]) != orientationTag {
		at += 12
	}
	if at+12 > len(data) {
		return upright
	}
	found := turn(order.Uint16(data[at+8:]))
	if found < 1 || found > 8 {
		return upright
	}
	return found
}
