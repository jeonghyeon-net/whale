package agent

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/jeonghyeon-net/whale/agent/loop"
)

func TestReloadMCPAndModelChangeAreSerialized(t *testing.T) {
	options, _ := testOptions(t, fakeModel{{"", say("ok")}})
	lead := mustStart(t, options)
	defer lead.Close()
	var group sync.WaitGroup
	group.Add(2)
	go func() {
		defer group.Done()
		for range 10 {
			if err := lead.ReloadMCPServers(); err != nil && !errors.Is(err, loop.ErrRunning) {
				t.Errorf("reload: %v", err)
			}
		}
	}()
	go func() {
		defer group.Done()
		for range 10 {
			if err := lead.ChangeModel(context.Background(), options.Route); err != nil && !errors.Is(err, loop.ErrRunning) {
				t.Errorf("change model: %v", err)
			}
		}
	}()
	group.Wait()
}

func TestReloadMCPRejectsActiveTurnWithoutRacing(t *testing.T) {
	started := make(chan struct{})
	options, _ := testOptions(t, fakeModel{{"slow", func(ctx context.Context, _ loop.Request) (loop.Reply, error) {
		close(started)
		<-ctx.Done()
		return loop.Reply{}, ctx.Err()
	}}})
	lead := mustStart(t, options)
	defer lead.Close()
	lead.Send(sessionContent("slow"))
	select {
	case <-started:
	case <-time.After(time.Second):
		t.Fatal("turn did not start")
	}
	if err := lead.ReloadMCPServers(); !errors.Is(err, loop.ErrRunning) {
		t.Fatalf("reload during turn = %v, want ErrRunning", err)
	}
	lead.Interrupt()
	if err := lead.Wait(context.Background()); err != nil && !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
}
