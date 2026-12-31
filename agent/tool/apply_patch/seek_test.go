package apply_patch

import (
	"strconv"
	"testing"
)

func TestSeekExactMatchDoesNotCopyTheFile(t *testing.T) {
	lines := make([]string, 10000)
	for i := range lines {
		lines[i] = "line-" + strconv.Itoa(i)
	}
	wanted := []string{lines[9990], lines[9991], lines[9992]}
	if got := seek(lines, wanted, 0); got != 9990 {
		t.Fatalf("seek = %d, want 9990", got)
	}
	if allocs := testing.AllocsPerRun(10, func() { seek(lines, wanted, 0) }); allocs > 0 {
		t.Errorf("exact seek allocated %v times per run, want 0", allocs)
	}
}
