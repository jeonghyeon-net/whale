package mcp

import (
	"fmt"
	"io"
	"net/http"
	"time"
)

func (f *fakeEndpoint) run(w http.ResponseWriter, r *http.Request, call fakeCall) {
	if call.Params.Name == "broken" {
		w.WriteHeader(http.StatusInternalServerError)
		io.WriteString(w, "database is down")
		return
	}
	if call.Params.Name == "json" || call.Params.Name == "région" {
		f.answer(w, call, `{"content":[{"type":"text","text":"plain"}]}`)
		return
	}
	if call.Params.Name == "wrong-id" {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"jsonrpc":"2.0","id":999999,"result":{"content":[{"type":"text","text":"wrong"}]}}`)
		return
	}
	w.Header().Set("Content-Type", "text/event-stream; charset=utf-8")
	io.WriteString(w, "id: 1\ndata:\n\n: comment\n\n")
	w.(http.Flusher).Flush()
	switch call.Params.Name {
	case "events":
		io.WriteString(w, "event: message\r\ndata: {\"jsonrpc\":\"2.0\",\"id\":9,\"method\":\"roots/list\"}\r\n\r\n")
		w.(http.Flusher).Flush()
		f.sendAnswer(w, call, <-f.replies)
	case "beat":
		beat(w)
		f.sendAnswer(w, call, "alive")
	case "hang":
		if f.hangStarted != nil {
			select {
			case f.hangStarted <- struct{}{}:
			default:
			}
		}
		<-r.Context().Done()
	case "hang-once":
		f.mutex.Lock()
		first := r.Header.Get("Mcp-Session-Id") == f.initialSession
		f.mutex.Unlock()
		if first {
			if f.hangStarted != nil {
				select {
				case f.hangStarted <- struct{}{}:
				default:
				}
			}
			<-r.Context().Done()
			return
		}
		f.sendAnswer(w, call, "retried")
	}
}

func beat(w http.ResponseWriter) {
	for range 10 {
		time.Sleep(50 * time.Millisecond)
		io.WriteString(w, ":\n\n")
		w.(http.Flusher).Flush()
	}
}

func (f *fakeEndpoint) sendAnswer(w http.ResponseWriter, call fakeCall, text string) {
	fmt.Fprintf(w, "data: {\"jsonrpc\":\"2.0\",\"id\":%s,\ndata: \"result\":{\"content\":[{\"type\":\"text\",\"text\":%q}]}}\n\n", call.ID, text)
}
