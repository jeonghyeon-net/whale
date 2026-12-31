package bash

import (
	"os"
	"runtime"
	"strings"
	"testing"
)

func TestBashSavesLongOutput(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir())
	got := mustRun(t, "/", `{"command": "seq 1 100000"}`)
	wantContains(t, got, "\n99999\n100000")
	_, rest, _ := strings.Cut(got, "Full output: ")
	path, _, _ := strings.Cut(rest, "]")
	saved, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(string(saved), "1\n2\n") || strings.Count(string(saved), "\n") != 100000 {
		t.Fatalf("saved file is incomplete: %d bytes", len(saved))
	}
}

func TestBashReadsHugeOutputWithLittleMemory(t *testing.T) {
	cache := t.TempDir()
	t.Setenv("XDG_CACHE_HOME", cache)
	t.Setenv("HOME", cache)
	tool, notices := newTool(t, "/")
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	id := tool.mustStart(t, "yes | head -c 100000000; echo end")
	wantContains(t, <-notices, ". Read its output with job_output.")
	got := tool.mustRead(t, id, 0)
	runtime.ReadMemStats(&after)
	if used := after.TotalAlloc - before.TotalAlloc; used > 20<<20 {
		t.Fatalf("used %d bytes of memory", used)
	}
	wantContains(t, got, "[99936006 bytes of output skipped; only the end is shown. ")
	wantContains(t, got, "y\ny\nend\n[status: completed, exit code: 0]")
	wantText(t, tool.mustRead(t, id, 0), "(no new output)\n[status: completed, exit code: 0]")
}

func TestBashDoesNotPromiseUnsavedOutput(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", "/dev/null")
	t.Setenv("HOME", "/dev/null")
	got := mustRun(t, "/", `{"command": "seq 1 100000"}`)
	wantContains(t, got, " bytes of output skipped; only the end is shown. The rest is not saved: ")
	wantContains(t, got, "\n100000")
}

func TestOutputReadsContinueWhereTheyStopped(t *testing.T) {
	t.Parallel()
	output := &output{maxShown: maxOutputBytes}
	output.Write([]byte("one\n\xea\xb0"))
	wantText(t, output.take(), "one")
	wantText(t, output.take(), "")
	output.Write([]byte("\x80\ntwo \xe9"))
	wantText(t, output.take(), "가\ntwo ")
	output.close()
	wantText(t, output.take(), "\xe9")
	wantText(t, output.take(), "")
}

func TestOutputCountsWhatAReadSkipped(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir())
	output := &output{maxShown: maxOutputBytes}
	defer output.closeLog()
	line := []byte("123456789\n")
	output.Write(line)
	output.take()
	for range 20_000 {
		output.Write(line)
	}
	got := output.take()
	notice, shown, _ := strings.Cut(got, "\n")
	wantContains(t, notice, "[136010 bytes of output skipped; only the end is shown. Full output: ")
	if len(shown)+1 != 200_000-136_010 {
		t.Fatalf("shows %d bytes", len(shown)+1)
	}
}

func TestOutputBeyondItsDiskShareKeepsTheEnd(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir())
	output := &output{maxShown: 100}
	output.Write([]byte(strings.Repeat("start\n", 20)))
	output.log.budget = 130
	output.Write([]byte(strings.Repeat("lost\n", 100)))
	output.Write([]byte(strings.Repeat("end\n", 25)))
	output.close()
	output.park()
	if output.recent != nil {
		t.Fatal("the end is still in memory")
	}
	got := output.take()
	path := output.log.file.Name()
	notice := "[624 bytes of output skipped; only the end is shown. The first 120 bytes: " + path + "]\n"
	wantText(t, got, notice+strings.TrimSpace(strings.Repeat("end\n", 24)))
	saved, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	wantContains(t, string(saved), "start\n\n[500 bytes are not saved: "+errDiskShare.Error()+"]\nend\n")
}

func TestUnreadOutputWaitsInItsFile(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir())
	wantText(t, parkedOutput().take(), "unread")
	output := parkedOutput()
	path := output.log.file.Name()
	os.Remove(path)
	wantText(t, output.take(), "[7 bytes of output are lost: open "+path+": no such file or directory]")
	wantText(t, output.take(), "")
}

func parkedOutput() *output {
	output := &output{maxShown: 100}
	output.Write([]byte("read\n"))
	output.take()
	output.Write([]byte("unread\n"))
	output.close()
	output.park()
	return output
}
