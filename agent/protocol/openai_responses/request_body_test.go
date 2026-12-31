package openai_responses

import (
	"bytes"
	"io"
	"net/http"
	"testing"
)

func TestMediaContentLength(t *testing.T) {
	for n := 0; n <= 7; n++ {
		data := make([]byte, n)
		request := Request{Input: []InputItem{UserMessage{Content: {
			TextContent{Text: "\"\n\xff"},
			ImageContent{ImageURL: {Format: ImageFormatPNG, Data: data}},
			ImageContent{ImageURL: {Format: ImageFormatJPEG}},
			FileContent{Filename: `a"b`, FileData: {MediaType: "application/pdf", Data: data}},
			AudioContent{AudioURL: {Format: AudioFormatMP3, Data: data}},
		}}, FunctionCallOutput{Output: {
			ImageContent{ImageURL: {Format: ImageFormatPNG, Data: data}},
		}}}}
		var req http.Request
		if err := setBody(&req, request); err != nil {
			t.Fatal(err)
		}
		got, err := io.Copy(io.Discard, req.Body)
		req.Body.Close()
		if err != nil || got != req.ContentLength {
			t.Fatalf("size %d: sent %d, declared %d: %v", n, got, req.ContentLength, err)
		}
	}
}

func TestGetBodyRepeatsTheSameRequest(t *testing.T) {
	var req http.Request
	request := Request{Input: []InputItem{UserMessage{Content: {TextContent{Text: "\"\n\xff"}}}}}
	if err := setBody(&req, request); err != nil {
		t.Fatal(err)
	}
	first, err := io.ReadAll(req.Body)
	if err != nil {
		t.Fatal(err)
	}
	req.Body.Close()
	second, err := req.GetBody()
	if err != nil {
		t.Fatal(err)
	}
	repeated, err := io.ReadAll(second)
	second.Close()
	if err != nil || !bytes.Equal(first, repeated) || int64(len(first)) != req.ContentLength {
		t.Fatalf("%v %q != %q (length %d)", err, first, repeated, req.ContentLength)
	}
}

func BenchmarkTextRequestLength(b *testing.B) {
	request := Request{}
	for range 100 {
		request.Input = append(request.Input, UserMessage{Content: {TextContent{Text: "hello"}}})
	}
	b.ReportAllocs()
	for b.Loop() {
		if _, err := encodeRequest(request); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkImageRequestBody(b *testing.B) {
	image := ImageContent{ImageURL: {Format: ImageFormatPNG, Data: make([]byte, 1<<20)}}
	request := Request{Input: []InputItem{UserMessage{Content: {image}}}}
	b.ReportAllocs()
	for b.Loop() {
		var req http.Request
		if err := setBody(&req, request); err != nil {
			b.Fatal(err)
		}
		if _, err := io.Copy(io.Discard, req.Body); err != nil {
			b.Fatal(err)
		}
		req.Body.Close()
	}
}
