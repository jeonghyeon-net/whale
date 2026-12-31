package mcp

import (
	"bufio"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"testing"
	"time"
)

func TestMain(m *testing.M) {
	if os.Getenv("FAKE_MCP_SERVER") == "" {
		os.Exit(m.Run())
	}
	fake := &fakeServer{mode: os.Getenv("FAKE_MCP_SERVER"), replies: make(chan string, 10), hanging: make(chan struct{}, 10)}
	fake.serve()
}

type fakeServer struct {
	mode      string
	writing   sync.Mutex
	cancelled atomic.Int64
	gathered  sync.WaitGroup
	replies   chan string
	hanging   chan struct{}
}

type fakeCall struct {
	ID     jsontext.Value `json:"id"`
	Method string         `json:"method"`
	Params struct {
		Name      string         `json:"name"`
		Cursor    string         `json:"cursor"`
		URI       string         `json:"uri"`
		Arguments fakeArguments  `json:"arguments"`
		Meta      jsontext.Value `json:"_meta"`
	} `json:"params"`
}

type fakeArguments struct {
	Text  string `json:"text"`
	Count int    `json:"count"`
}

func (f *fakeServer) serve() {
	if f.mode == "silent" {
		time.Sleep(time.Minute)
	}
	f.gathered.Add(50)
	lines := bufio.NewScanner(os.Stdin)
	lines.Buffer(nil, 1<<30)
	for lines.Scan() {
		var call fakeCall
		json.Unmarshal(lines.Bytes(), &call)
		f.receive(call, lines.Text())
	}
	if lines.Err() != nil {
		os.Exit(1)
	}
}

func (f *fakeServer) write(line string) {
	f.writing.Lock()
	defer f.writing.Unlock()
	fmt.Println(line)
}

func (f *fakeServer) answer(call fakeCall, result string) {
	f.write(fmt.Sprintf(`{"jsonrpc":"2.0","id":%s,"result":%s}`, call.ID, result))
}

func (f *fakeServer) answerText(call fakeCall, text string) {
	quoted, _ := json.Marshal(text)
	f.answer(call, fmt.Sprintf(`{"content":[{"type":"text","text":%s}]}`, quoted))
}

const fakeGreeting = `{"protocolVersion":"2025-06-18","capabilities":{"tools":{},"resources":{}},"instructions":"Echo things.\n"}`

func (f *fakeServer) receive(call fakeCall, line string) {
	switch {
	case call.Method == "" && len(call.ID) > 0:
		f.replies <- line
	case call.Method == "notifications/cancelled":
		f.cancelled.Add(1)
	case call.Method == "tools/call":
		go f.run(call)
	case call.Method == "initialize" && f.mode == "hard-error":
		f.write(fmt.Sprintf(`{"jsonrpc":"2.0","id":%s,"error":{"code":-32603,"message":"server broke"}}`, call.ID))
	case call.Method == "initialize" && f.mode == "stateless":
		f.write(fmt.Sprintf(`{"jsonrpc":"2.0","id":%s,"error":{"code":-32601,"message":"no initialize"}}`, call.ID))
	case call.Method == "initialize" || call.Method == "server/discover":
		f.answer(call, fakeGreeting)
	case call.Method == "tools/list" && call.Params.Cursor == "":
		f.answer(call, `{"tools":[{"name":"text.echo","description":"Echo.","inputSchema":{"type":"object"}},{"name":"gather","annotations":{"readOnlyHint":true}}],"nextCursor":"2"}`)
	case call.Method == "resources/list":
		f.answer(call, fmt.Sprintf(`{"resources":[{"uri":"note://1","name":"after %s"}],"nextCursor":"3"}`, call.Params.Cursor))
	case call.Method == "resources/templates/list":
		f.answer(call, `{"resourceTemplates":[{"uriTemplate":"note://{id}"}]}`)
	case call.Method == "resources/read":
		f.answer(call, fmt.Sprintf(`{"contents":[{"uri":%q,"text":"hello"},{"uri":"b","blob":"QUJD"}]}`, call.Params.URI))
	case call.Method == "tools/list":
		f.answer(call, `{"tools":[{"name":"die"},{"name":"die-after-hang"},{"name":"hang"},{"name":"cancelled"},{"name":"noise"},{"name":"progress"},{"name":"meta"},{"name":"orphan"}],"nextCursor":"2"}`)
	}
}

func (f *fakeServer) run(call fakeCall) {
	arguments := call.Params.Arguments
	switch call.Params.Name {
	case "text.echo":
		f.answerText(call, strings.Repeat(arguments.Text, max(arguments.Count, 1)))
	case "gather":
		f.gathered.Done()
		f.gathered.Wait()
		f.answerText(call, arguments.Text)
	case "hang":
		f.hanging <- struct{}{}
	case "die-after-hang":
		<-f.hanging
		fmt.Fprintln(os.Stderr, "out of cheese")
		os.Exit(3)
	case "die":
		os.Exit(3)
	case "cancelled":
		f.answerText(call, fmt.Sprint(f.cancelled.Load()))
	case "noise":
		f.write("Listening on port 3000\n{\"broken\":\n\n[1]")
		f.write(`{"jsonrpc":"2.0","id":"a","method":"ping"}`)
		f.write(`{"jsonrpc":"2.0","id":7,"method":"sampling/createMessage","params":{}}`)
		f.answerText(call, <-f.replies+<-f.replies)
	case "progress":
		f.showProgress(call)
	case "meta":
		f.answerText(call, string(call.Params.Meta))
	case "orphan":
		f.answerText(call, startStubbornChild())
	}
}

func (f *fakeServer) showProgress(call fakeCall) {
	for range 10 {
		time.Sleep(50 * time.Millisecond)
		f.write(fmt.Sprintf(`{"jsonrpc":"2.0","method":"notifications/progress","params":{"progressToken":%s,"progress":1}}`, call.ID))
	}
	f.answerText(call, "done")
}

func startStubbornChild() string {
	signal.Ignore(syscall.SIGTERM)
	child := exec.Command("sleep", "60")
	child.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	child.Start()
	return fmt.Sprint(child.Process.Pid)
}
