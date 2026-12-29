package bash

import (
	"io"
	"testing"
	"testing/synctest"
)

func TestEarlyCancellationSendsGroupBeforeEOF(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		reader, writer := io.Pipe()
		w := &watcher{pipe: writer, ready: make(chan struct{})}
		go w.killAll()
		synctest.Wait()
		go w.watch(1234)
		got, err := io.ReadAll(reader)
		if err != nil {
			t.Fatal(err)
		}
		wantText(t, string(got), "1234\n")
	})
}
