package bash

import (
	"context"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

type restRecorder struct {
	notices chan string
	rests   chan struct{}
}

func (l *restRecorder) Hear(notice string) { l.notices <- notice }
func (l *restRecorder) Rest() {
	select {
	case l.rests <- struct{}{}:
	default:
	}
}

func TestReportCallsRestWhenNoticeIsEmpty(t *testing.T) {
	for _, one := range []struct {
		name   string
		script string
		run    func(t *testing.T, jobs *Jobs, script string) string
	}{
		{"completed", "echo hi", func(t *testing.T, jobs *Jobs, script string) string {
			started := jobs.newJob(script)
			if _, err := jobs.startInBackground(started, script, t.TempDir()); err != nil {
				t.Fatal(err)
			}
			if _, err := jobs.Output(context.Background(), started.id, time.Minute); err != nil {
				t.Fatal(err)
			}
			return started.id
		}},
		{"canceled", "sleep 5", func(t *testing.T, jobs *Jobs, script string) string {
			started := jobs.newJob(script)
			if _, err := jobs.startInBackground(started, script, t.TempDir()); err != nil {
				t.Fatal(err)
			}
			if _, err := jobs.Kill(started.id, "test"); err != nil {
				t.Fatal(err)
			}
			return started.id
		}},
	} {
		t.Run(one.name, func(t *testing.T) {
			listener := &restRecorder{notices: make(chan string, 4), rests: make(chan struct{}, 4)}
			jobs := NewJobs()
			jobs.Serve(listener, maxOutputBytes)
			defer jobs.Close()
			one.run(t, jobs, one.script)
			select {
			case <-listener.rests:
			case received := <-listener.notices:
				t.Fatalf("got notice %q, want Rest without a notice", received)
			case <-time.NewTimer(2 * time.Second).C:
				t.Fatal("Rest was not called when the notice was empty")
			}
		})
	}
}

type closeRaceListener struct {
	closed          atomic.Bool
	restsAfterClose atomic.Int32
}

func (l *closeRaceListener) Hear(string) {}
func (l *closeRaceListener) Rest() {
	time.Sleep(5 * time.Millisecond)
	if l.closed.Load() {
		l.restsAfterClose.Add(1)
	}
}

func TestCompletedJobOutputAndCloseDoNotRaceLifecycle(t *testing.T) {
	var listeners []*closeRaceListener
	for range 16 {
		listener := &closeRaceListener{}
		listeners = append(listeners, listener)
		jobs := NewJobs()
		jobs.Serve(listener, maxOutputBytes)
		finished := jobs.newJob("done")
		finished.outcome = outcome{status: completed, detail: "exit code: 0"}
		jobs.keep(finished)

		start := make(chan struct{})
		outputErr := make(chan error, 1)
		var both sync.WaitGroup
		both.Add(2)
		go func() {
			defer both.Done()
			<-start
			jobs.Close()
			listener.closed.Store(true)
		}()
		go func() {
			defer both.Done()
			<-start
			if _, err := jobs.Output(context.Background(), finished.id, 0); err != nil {
				outputErr <- err
			}
		}()
		close(start)
		both.Wait()
		select {
		case err := <-outputErr:
			t.Fatal(err)
		default:
		}

		// Reporting a completed job after Close must not schedule tasks or Rest.
		if _, err := jobs.Output(context.Background(), finished.id, 0); err != nil {
			t.Fatal(err)
		}
	}
	time.Sleep(50 * time.Millisecond)
	for i, listener := range listeners {
		if count := listener.restsAfterClose.Load(); count != 0 {
			t.Fatalf("iteration %d: Rest ran after Close returned %d times", i, count)
		}
	}
}

func TestCloseReaderEndsDrainAndIsIdempotent(t *testing.T) {
	reader, writer, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer writer.Close()
	closing := &sync.Once{}
	drained := make(chan struct{})
	go drain(reader, io.Discard, closing, drained)
	// Fill the pipe so the drain goroutine is blocked reading.
	if _, err := writer.Write([]byte("held open")); err != nil {
		t.Fatal(err)
	}
	started := &command{reader: reader, closing: closing, drained: drained}
	started.closeReader()
	started.closeReader()
	select {
	case <-drained:
	case <-time.After(time.Second):
		t.Fatal("closing the reader did not end the drain")
	}
}

func TestWaitingJobOutputClosesItsLog(t *testing.T) {
	t.Parallel()
	tool, _ := newTool(t, "/")
	id := tool.mustStart(t, "seq 1 20000; sleep 0.2")
	got := tool.mustRead(t, id, time.Minute)
	wantContains(t, got, "20000\n[status: completed, exit code: 0]")
	tool.Jobs.lock.Lock()
	job, err := tool.Jobs.find(id)
	tool.Jobs.lock.Unlock()
	if err != nil {
		t.Fatal(err)
	}
	job.output.lock.Lock()
	file, recent := job.output.log.file, len(job.output.recent)
	job.output.lock.Unlock()
	if recent != 0 {
		t.Fatalf("job_output retained %d bytes after waiting for completion", recent)
	}
	if file == nil {
		t.Fatal("the log file was never created")
	}
	if _, err := file.Stat(); err == nil {
		t.Fatal("the log file is still open after job_output waited for completion")
	}
}

func TestRemoveOldestFilesIgnoresNonLogFiles(t *testing.T) {
	directory := t.TempDir()
	temp, err := os.CreateTemp(directory, ".tmp-")
	if err != nil {
		t.Fatal(err)
	}
	name := temp.Name()
	temp.Close()
	removeOldestFiles(directory, 0)
	if _, err := os.Stat(name); err != nil {
		t.Fatalf("cleanup removed a temporary file: %v", err)
	}
}

func TestCreateLogFileKeepsItsLock(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir())
	file, _, err := createLogFile()
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	if !strings.HasSuffix(file.Name(), ".log") {
		t.Fatalf("log file name %q does not end with .log", file.Name())
	}
	removeOldestFiles(filepath.Dir(file.Name()), 0)
	if _, err := os.Stat(file.Name()); err != nil {
		t.Fatalf("cleanup removed a locked log file: %v", err)
	}
}

func TestOutputLogFinishFailureStaysInMemory(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir())
	file, err := os.CreateTemp(t.TempDir(), "*.log")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := file.WriteString("12345"); err != nil {
		t.Fatal(err)
	}
	file.Close()
	output := &output{
		maxShown: 100,
		recent:   []byte(strings.Repeat("z", 100)),
		total:    100,
		log:      outputLog{file: file, saved: 5},
	}
	output.close()
	output.park()
	if output.log.err == nil {
		t.Fatal("finish failure was not saved in the log")
	}
	if len(output.recent) == 0 {
		t.Fatal("the end was dropped after finish failed")
	}
	wantContains(t, output.log.describe(output.total), "The rest is not saved:")
}
