package mcp

import (
	"errors"
	"testing"
)

func TestLineSplitterPassesCompleteLinesWithoutCopying(t *testing.T) {
	t.Parallel()
	data := []byte("hello\nnext")
	var got []byte
	s := lineSplitter{
		handle: func(line []byte) { got = line },
		fail:   func(err error) { t.Fatal(err) },
	}
	if n, err := s.Write(data); err != nil || n != len(data) {
		t.Fatalf("got %d, %v", n, err)
	}
	if &got[0] != &data[0] {
		t.Fatal("a complete line was copied")
	}
	if string(got) != "hello" || string(s.partial) != "next" {
		t.Fatalf("got %q and %q", got, s.partial)
	}
}

func TestLineSplitterJoinsPartialLinesAndLimitsThem(t *testing.T) {
	t.Parallel()
	var got []byte
	var failed error
	s := lineSplitter{
		handle: func(line []byte) { got = append([]byte(nil), line...) },
		fail:   func(err error) { failed = err },
		limit:  5,
	}
	if n, err := s.Write([]byte("hel")); err != nil || n != 3 {
		t.Fatalf("got %d, %v", n, err)
	}
	if n, err := s.Write([]byte("lo\n")); err != nil || n != 3 {
		t.Fatalf("got %d, %v", n, err)
	}
	if string(got) != "hello" {
		t.Fatalf("got %q", got)
	}
	if _, err := s.Write([]byte("123456\n")); !errors.Is(err, errTooLarge) {
		t.Fatalf("got %v, want %v", err, errTooLarge)
	}
	if !errors.Is(failed, errTooLarge) {
		t.Fatalf("failure was not reported: %v", failed)
	}
	failed = nil
	if _, err := s.Write([]byte("123456")); !errors.Is(err, errTooLarge) {
		t.Fatalf("got %v, want %v", err, errTooLarge)
	}
	if !errors.Is(failed, errTooLarge) {
		t.Fatalf("failure was not reported: %v", failed)
	}
}
