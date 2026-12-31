package web_fetch

import (
	"io"
	"net/http"
	"testing"
)

type countingCloser struct {
	closes int
}

func (c *countingCloser) Read([]byte) (int, error) { return 0, io.EOF }

func (c *countingCloser) Close() error {
	c.closes++
	return nil
}

func TestPageCloseClosesBodyOnce(t *testing.T) {
	body := &countingCloser{}
	p := page{response: &http.Response{Body: body}}
	p.close()
	if body.closes != 1 {
		t.Fatalf("body closed %d times, want 1", body.closes)
	}
	converted := &countingCloser{}
	p = page{response: &http.Response{Body: body}, converted: converted}
	p.close()
	if body.closes != 2 || converted.closes != 1 {
		t.Fatalf("body closed %d times, converted closed %d times; want 2 and 1", body.closes, converted.closes)
	}
}
