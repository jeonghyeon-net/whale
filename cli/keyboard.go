package main

import (
	"context"
	"io"
	"time"
)

const escapeWait = 50 * time.Millisecond

func readKeys(input io.Reader) <-chan key {
	return readKeysContext(context.Background(), input)
}

func readKeysContext(ctx context.Context, input io.Reader) <-chan key {
	chunks, keys := make(chan []byte), make(chan key)
	go readChunksContext(ctx, input, chunks)
	go decodeKeysContext(ctx, chunks, keys)
	return keys
}

func readChunks(input io.Reader, chunks chan<- []byte) {
	readChunksContext(context.Background(), input, chunks)
}

func readChunksContext(ctx context.Context, input io.Reader, chunks chan<- []byte) {
	defer close(chunks)
	for ctx.Err() == nil {
		buffer, count := make([]byte, 4096), 0
		var err error
		count, err = input.Read(buffer)
		if ctx.Err() != nil {
			return
		}
		select {
		case chunks <- buffer[:count]:
		case <-ctx.Done():
			return
		}
		if err != nil {
			return
		}
	}
}

func decodeKeys(chunks <-chan []byte, keys chan<- key) {
	decodeKeysContext(context.Background(), chunks, keys)
}

func decodeKeysContext(ctx context.Context, chunks <-chan []byte, keys chan<- key) {
	defer close(keys)
	var waiting []byte
	for isOpen := true; isOpen; {
		var open bool
		waiting, open = sendKeysContext(ctx, waiting, keys)
		if !open {
			return
		}
		waiting, isOpen = readMoreContext(ctx, waiting, chunks, keys)
	}
}

func sendKeys(waiting []byte, keys chan<- key) (rest []byte) {
	rest, _ = sendKeysContext(context.Background(), waiting, keys)
	return rest
}

func sendKeysContext(ctx context.Context, waiting []byte, keys chan<- key) (rest []byte, isOpen bool) {
	for pressed, size := decodeKey(waiting); size > 0; pressed, size = decodeKey(waiting) {
		waiting = waiting[size:]
		if !sendKeyContext(ctx, pressed, keys) {
			return nil, false
		}
	}
	return waiting, true
}

func send(pressed key, keys chan<- key) {
	if pressed.name != "" {
		keys <- pressed
	}
}

func sendKeyContext(ctx context.Context, pressed key, keys chan<- key) bool {
	if pressed.name == "" {
		return true
	}
	select {
	case keys <- pressed:
		return true
	case <-ctx.Done():
		return false
	}
}

func readMore(waiting []byte, chunks <-chan []byte, keys chan<- key) (rest []byte, isOpen bool) {
	return readMoreContext(context.Background(), waiting, chunks, keys)
}

func readMoreContext(ctx context.Context, waiting []byte, chunks <-chan []byte, keys chan<- key) (rest []byte, isOpen bool) {
	var escaped <-chan time.Time
	var timer *time.Timer
	if string(waiting) == "\x1b" {
		timer = time.NewTimer(escapeWait)
		defer timer.Stop()
		escaped = timer.C
	}
	select {
	case chunk, isOpen := <-chunks:
		if !isOpen {
			return nil, false
		}
		return append(waiting, chunk...), isOpen
	case <-escaped:
		if !sendKeyContext(ctx, {name: keyEscape}, keys) {
			return nil, false
		}
		return nil, true
	case <-ctx.Done():
		return nil, false
	}
}
