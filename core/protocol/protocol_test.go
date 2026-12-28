package protocol

import (
	"context"
	"encoding/json/jsontext"
	"errors"
	"iter"
	"reflect"
	"testing"
)

type fake struct {
	events []Event
	err    error
}

func (f fake) Stream(context.Context, Request) iter.Seq2[Event, error] {
	return func(yield func(Event, error) bool) {
		for _, e := range f.events {
			if !yield(e, nil) {
				return
			}
		}
		if f.err != nil {
			yield({}, f.err)
		}
	}
}

func TestCollect(t *testing.T) {
	cut := errors.New("연결 끊김")
	var p Provider = fake{err: cut, events: {
		{Kind: Thinking, Text: "음"},
		{Kind: Thinking, Opaque: jsontext.Value(`"서명"`)},
		{Kind: Text, Text: "안"},
		{Kind: Text, Text: "녕"},
		{Kind: Call, ID: "a", Name: "read", Text: `{"path":`},
		{Kind: Call, ID: "b", Name: "bash", Text: `{}`},
		{Kind: Call, ID: "a", Text: `"x"}`},
		{Kind: Text, Text: "끝"},
		{Usage: {Input: 10, Output: 5}, Stop: Done},
	}}

	shown := 0
	got, err := Collect(p.Stream(t.Context(), {}), func(Event) { shown++ })

	want := Reply{Role: Assistant, Usage: {Input: 10, Output: 5}, Stop: Done, Parts: {
		{Kind: Thinking, Text: "음", Opaque: jsontext.Value(`"서명"`)},
		{Kind: Text, Text: "안녕"},
		{Kind: Call, ID: "a", Name: "read", Text: `{"path":"x"}`},
		{Kind: Call, ID: "b", Name: "bash", Text: `{}`},
		{Kind: Text, Text: "끝"},
	}}
	if err != cut || shown != 9 || !reflect.DeepEqual(got, want) {
		t.Fatalf("err=%v shown=%d\ngot  %+v\nwant %+v", err, shown, got, want)
	}
}
