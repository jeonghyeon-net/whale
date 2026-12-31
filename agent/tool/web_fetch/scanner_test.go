package web_fetch

import (
	"strings"
	"testing"
	"testing/iotest"
)

func TestScannerReadsAcrossBuffers(t *testing.T) {
	input := "hello <b>world</b>"
	s := scanner{source: iotest.OneByteReader(strings.NewReader(input))}
	if got := s.takeUntil("world"); got != "hello <b>" {
		t.Fatalf("takeUntil returned %q, want %q", got, "hello <b>")
	}
	if got := s.take(len("</b>")); got != "</b>" {
		t.Fatalf("take returned %q, want %q", got, "</b>")
	}
}
