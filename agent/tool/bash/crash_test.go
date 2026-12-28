package bash

import (
	"os"
	"os/exec"
	"testing"
	"time"
)

func TestBashChildrenDieWithWhale(t *testing.T) {
	t.Parallel()
	t.Run("foreground", func(t *testing.T) { testCrash(t, "") })
	t.Run("background", func(t *testing.T) { testCrash(t, `"run_in_background": true, `) })
	t.Run("moved to background", func(t *testing.T) { testCrash(t, `"timeout_ms": 100, `) })
}

func testCrash(t *testing.T, options string) {
	t.Parallel()
	directory := t.TempDir()
	whale := exec.Command(os.Args[0], "-test.run=^TestWhaleProcess$")
	whale.Env = append(os.Environ(), "WHALE_DIRECTORY="+directory, "WHALE_OPTIONS="+options)
	if err := whale.Start(); err != nil {
		t.Fatal(err)
	}
	waitForAlive(t, directory)
	time.Sleep(200 * time.Millisecond)
	whale.Process.Kill()
	whale.Wait()
	time.Sleep(300 * time.Millisecond)
	wantStopped(t, directory)
}

func TestWhaleProcess(t *testing.T) {
	directory := os.Getenv("WHALE_DIRECTORY")
	if directory == "" {
		t.Skip("only runs inside TestBashChildrenDieWithWhale")
	}
	tool, _ := newTool(t, directory)
	tool.mustRun(t, `{`+os.Getenv("WHALE_OPTIONS")+`"command": "setsid bash -c '`+writeAlive+`' & sleep 30"}`)
	time.Sleep(30 * time.Second)
}
