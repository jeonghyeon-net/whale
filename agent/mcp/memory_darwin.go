package mcp

import (
	"encoding/binary"
	"syscall"
)

func totalMemory() int {
	value, _ := syscall.Sysctl("hw.memsize")
	var size [8]byte
	copy(size[:], value)
	return int(binary.LittleEndian.Uint64(size[:]))
}
