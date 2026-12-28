package openai

import (
	"io"
	"net"
	"net/http"
	"strconv"
)

const (
	callbackPath     = "/auth/callback"
	preferredAddress = "127.0.0.1:1455"
	anyFreeAddress   = "127.0.0.1:0"
)

type callbackServer struct {
	http.Server
	listener    net.Listener
	redirectURL string
	state       string
	callbacks   chan callback
}

func startCallbackServer(state string) (*callbackServer, error) {
	listener, err := net.Listen("tcp4", preferredAddress)
	if err != nil {
		listener, err = net.Listen("tcp4", anyFreeAddress)
	}
	if err != nil {
		return nil, err
	}
	server := &callbackServer{
		listener:    listener,
		redirectURL: "http://" + listener.Addr().String() + callbackPath,
		state:       state,
		callbacks:   make(chan callback, 1),
	}
	routes := http.NewServeMux()
	routes.HandleFunc("GET "+callbackPath, server.receive)
	server.Handler = routes
	go server.Serve(listener)
	return server, nil
}

func (s *callbackServer) stop() {
	s.Close()
	s.listener.Close()
}

func (s *callbackServer) receive(writer http.ResponseWriter, request *http.Request) {
	answer, err := readCallback(request.URL.Query(), s.state)
	if err != nil {
		writePage(writer, http.StatusBadRequest, err.Error())
		return
	}
	if answer.err != nil {
		writePage(writer, http.StatusOK, answer.err.Error())
	} else {
		writePage(writer, http.StatusOK, "whale received the sign-in. Close this page and return to whale.")
	}
	select {
	case s.callbacks <- answer:
	default:
	}
}

func writePage(writer http.ResponseWriter, status int, text string) {
	writer.Header().Set("Content-Type", "text/plain; charset=utf-8")
	writer.Header().Set("Content-Length", strconv.Itoa(len(text)))
	writer.WriteHeader(status)
	io.WriteString(writer, text)
	http.NewResponseController(writer).Flush()
}
