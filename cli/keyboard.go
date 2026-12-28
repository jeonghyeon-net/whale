package main

import (
	"io"
	"time"
)

const escapeWait = 50 * time.Millisecond

func readKeys(input io.Reader) <-chan key {
	chunks, keys := make(chan []byte), make(chan key)
	go readChunks(input, chunks)
	go decodeKeys(chunks, keys)
	return keys
}

func readChunks(input io.Reader, chunks chan<- []byte) {
	defer close(chunks)
	var err error
	for err == nil {
		buffer, count := make([]byte, 4096), 0
		count, err = input.Read(buffer)
		chunks <- buffer[:count]
	}
}

func decodeKeys(chunks <-chan []byte, keys chan<- key) {
	defer close(keys)
	var waiting []byte
	pendingControlX := false
	for isOpen := true; isOpen; {
		waiting = sendKeys(waiting, keys, &pendingControlX)
		waiting, isOpen = readMore(waiting, chunks, keys)
	}
}

func sendKeys(waiting []byte, keys chan<- key, pendingControlX *bool) (rest []byte) {
	for pressed, size := decodeKey(waiting); size > 0; pressed, size = decodeKey(waiting) {
		waiting = waiting[size:]
		if *pendingControlX {
			*pendingControlX = false
			if pressed.name == keyControlS {
				keys <- key{name: keySendNow}
				continue
			}
		}
		if pressed.name == keyControlX {
			*pendingControlX = true
			continue
		}
		keys <- pressed
	}
	return waiting
}

func readMore(waiting []byte, chunks <-chan []byte, keys chan<- key) (rest []byte, isOpen bool) {
	var escaped <-chan time.Time
	if string(waiting) == "\x1b" {
		escaped = time.After(escapeWait)
	}
	select {
	case chunk, isOpen := <-chunks:
		return append(waiting, chunk...), isOpen
	case <-escaped:
		keys <- {name: keyEscape}
		return nil, true
	}
}
