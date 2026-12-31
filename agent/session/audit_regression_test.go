package session

import (
	"bytes"
	"context"
	"encoding/json/jsontext"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestCloseWaitsForCanceledSummaryWork(t *testing.T) {
	started := make(chan struct{})
	release := make(chan struct{})
	blocking := func(ctx context.Context, _ SummaryRequest) (string, error) {
		close(started)
		<-release
		return "", ctx.Err()
	}
	created := mustCreate(t, testOptions(blocking))
	mustAppend(t, created,
		userText(strings.Repeat("a", 6000)),
		assistantCalls("answer"),
		userText(strings.Repeat("b", 12000)),
		assistantCalls("answer"),
	)
	mustContext(t, created)
	select {
	case <-started:
	case <-time.After(time.Second):
		t.Fatal("the summary did not start")
	}
	changed := make(chan error, 1)
	go func() { changed <- created.ChangeModel(testOptions(blocking), testSetup) }()
	select {
	case err := <-changed:
		mustNot(t, err)
	case <-time.After(time.Second):
		t.Fatal("ChangeModel waited for the canceled summary")
	}

	done := make(chan error, 1)
	go func() { done <- created.Close() }()
	select {
	case err := <-done:
		t.Fatalf("Close returned while a summary was still running: %v", err)
	case <-time.After(50 * time.Millisecond):
	}
	close(release)
	select {
	case err := <-done:
		mustNot(t, err)
	case <-time.After(time.Second):
		t.Fatal("Close did not finish after the summary stopped")
	}
}

func TestConfigureWithInvalidUTF8SetupDoesNotRewrite(t *testing.T) {
	created := mustCreate(t, testOptions(instantSummary))
	broken := Setup{
		System: "system\xffinvalid",
		Tools: []ToolDefinition{{
			Name:        "bash",
			Description: "run\xffinvalid",
			Parameters:  []byte(`{"type":"object"}`),
		}},
	}
	mustNot(t, created.Configure(broken))
	before := created.log.size
	mustNot(t, created.Configure(broken))
	if created.log.size != before {
		t.Fatalf("identical invalid setup was written again: %d -> %d", before, created.log.size)
	}
}

func TestConfigureWithInvalidUTF8AndNilParametersDoesNotRewrite(t *testing.T) {
	created := mustCreate(t, testOptions(instantSummary))
	mustAppend(t, created, userText("question"))
	broken := Setup{
		System: "system\xffinvalid",
		Tools: []ToolDefinition{{
			Name:        "bash",
			Description: "run\xffinvalid",
		}},
	}
	mustNot(t, created.Configure(broken))
	before := created.log.size
	mustNot(t, created.Configure(broken))
	if created.log.size != before {
		t.Fatalf("identical invalid setup was written again: %d -> %d", before, created.log.size)
	}
}

func TestConfigureCanonicalizesEmptyParametersAndStaysIdempotent(t *testing.T) {
	root := t.TempDir()
	created, err := Create(root, "/work", testSetup, testOptions(instantSummary))
	mustNot(t, err)
	mustAppend(t, created, userText("question"))
	setup := Setup{System: testSetup.System, Tools: []ToolDefinition{{Name: "bash", Description: "run"}}}
	callerTools := setup.Tools
	mustNot(t, created.Configure(setup))
	if callerTools[0].Parameters != nil {
		t.Fatalf("caller parameters were mutated: %q", callerTools[0].Parameters)
	}
	afterFirst := created.log.size
	for _, parameters := range []jsontext.Value{nil, jsontext.Value{}, jsontext.Value(" null ")} {
		setup.Tools[0].Parameters = parameters
		mustNot(t, created.Configure(setup))
		if created.log.size != afterFirst {
			t.Fatalf("equivalent empty parameters were written again: %d -> %d", afterFirst, created.log.size)
		}
	}
	mustNot(t, created.Close())
	before, err := os.Stat(created.Path())
	mustNot(t, err)
	for range 3 {
		opened, err := Open(created.Path(), testOptions(instantSummary))
		mustNot(t, err)
		setup.Tools[0].Parameters = nil
		mustNot(t, opened.Configure(setup))
		mustNot(t, opened.Close())
	}
	after, err := os.Stat(created.Path())
	mustNot(t, err)
	if after.Size() != before.Size() {
		t.Fatalf("reopen and Configure grew the log: %d -> %d", before.Size(), after.Size())
	}
}

func TestSameParametersCanonicalizesAndRejectsInvalidJSON(t *testing.T) {
	for _, test := range []struct {
		name        string
		mine, other jsontext.Value
		same        bool
	}{
		{"nil and null", nil, jsontext.Value("null"), true},
		{"empty and null", jsontext.Value{}, jsontext.Value("null"), true},
		{"pretty and compact", jsontext.Value("{\n\t\"type\": \"object\"\n}"), jsontext.Value(`{"type":"object"}`), true},
		{"invalid identical", jsontext.Value("not json"), jsontext.Value("not json"), false},
		{"invalid and null", jsontext.Value("{"), jsontext.Value("null"), false},
		{"whitespace is not empty", jsontext.Value("   "), jsontext.Value("null"), false},
	} {
		t.Run(test.name, func(t *testing.T) {
			if got := sameParameters(test.mine, test.other); got != test.same {
				t.Fatalf("sameParameters(%q, %q) = %v, want %v", test.mine, test.other, got, test.same)
			}
		})
	}
}

func TestConfigureRejectsInvalidParametersWithoutWriting(t *testing.T) {
	created := mustCreate(t, testOptions(instantSummary))
	before := created.log.size
	for _, parameters := range []jsontext.Value{
		jsontext.Value("not json"),
		jsontext.Value("   "),
		jsontext.Value("{"),
	} {
		setup := Setup{System: testSetup.System, Tools: []ToolDefinition{{
			Name: "bash", Description: "run", Parameters: parameters,
		}}}
		if err := created.Configure(setup); err == nil {
			t.Fatalf("Configure accepted invalid parameters %q", parameters)
		}
		if created.log.size != before {
			t.Fatalf("invalid parameters were written: %d -> %d", before, created.log.size)
		}
	}
}

func TestOpeningKeepsPrettyParametersEquivalent(t *testing.T) {
	used := createUsed(t, t.TempDir(), "/a", 1)
	before, err := os.Stat(used.Path())
	mustNot(t, err)
	opened, err := Open(used.Path(), testOptions(instantSummary))
	mustNot(t, err)
	defer opened.Close()
	pretty := Setup{System: testSetup.System, Tools: []ToolDefinition{{
		Name: "bash", Description: "run", Parameters: jsontext.Value("{\n\t\"type\": \"object\"\n}"),
	}}}
	mustNot(t, opened.Configure(pretty))
	after, err := os.Stat(used.Path())
	mustNot(t, err)
	if after.Size() != before.Size() || !after.ModTime().Equal(before.ModTime()) {
		t.Fatalf("equivalent formatting changed the log: %d -> %d", before.Size(), after.Size())
	}
}

func writeLines(t *testing.T, path string, records ...record) {
	t.Helper()
	var data []byte
	for _, one := range records {
		line, err := one.encode()
		mustNot(t, err)
		data = append(data, line...)
	}
	mustNot(t, os.WriteFile(path, data, 0o600))
}

func TestOpenRejectsInvalidLineage(t *testing.T) {
	for _, test := range []struct {
		name  string
		start start
	}{
		{"negative inherited until", start{Directory: "/work", Parent: "parent.jsonl", InheritedUntil: -1}},
		{"inherited until without parent", start{Directory: "/work", InheritedUntil: 10}},
	} {
		t.Run(test.name, func(t *testing.T) {
			directory := t.TempDir()
			path := filepath.Join(directory, "main.jsonl")
			writeLines(t, path, record{Start: &test.start})
			if opened, err := Open(path, testOptions(instantSummary)); err == nil {
				opened.Close()
				t.Fatal("Open accepted an invalid inherited position")
			}
		})
	}
}

func TestOpenRejectsInheritedHistoryPastParent(t *testing.T) {
	directory := t.TempDir()
	parent := filepath.Join(directory, "parent.jsonl")
	writeLines(t, parent, record{Start: &start{Directory: "/work"}})
	parentInfo, err := os.Stat(parent)
	mustNot(t, err)

	child := filepath.Join(directory, "main.jsonl")
	writeLines(t, child, record{Start: &start{
		Directory:      "/work",
		Parent:         "parent.jsonl",
		InheritedUntil: parentInfo.Size() + 1,
	}})
	if opened, err := Open(child, testOptions(instantSummary)); err == nil {
		opened.Close()
		t.Fatal("Open accepted an inherited position past the parent file")
	}
}

func TestOpenRejectsInheritedHistoryEndingMidLine(t *testing.T) {
	directory := t.TempDir()
	parent := filepath.Join(directory, "parent.jsonl")
	writeLines(t, parent, record{Start: &start{Directory: "/work"}})
	parentData, err := os.ReadFile(parent)
	mustNot(t, err)
	firstNewline := bytes.IndexByte(parentData, '\n')
	if firstNewline < 2 {
		t.Fatalf("unexpected parent line: %q", parentData)
	}
	child := filepath.Join(directory, "main.jsonl")
	writeLines(t, child, record{Start: &start{
		Directory:      "/work",
		Parent:         "parent.jsonl",
		InheritedUntil: int64(firstNewline / 2),
	}})
	if opened, err := Open(child, testOptions(instantSummary)); err == nil {
		opened.Close()
		t.Fatal("Open accepted an inherited history ending in the middle of a record")
	}
}

func TestOpenDropsSummaryWithMidLineCoveredUntil(t *testing.T) {
	created := mustCreate(t, testOptions(instantSummary))
	mustAppend(t, created, userText("kept"), assistantCalls("answer"))
	mustNot(t, created.Close())
	path := created.Path()
	data, err := os.ReadFile(path)
	mustNot(t, err)
	firstNewline := bytes.IndexByte(data, '\n')
	if firstNewline < 2 {
		t.Fatalf("unexpected first line: %q", data)
	}
	base := fileName(filepath.Base(path))
	setupOffset := int64(firstNewline + 1)
	midLine := int64(firstNewline / 2)
	line, err := (record{Summary: &summary{
		Text:         "mid-line coverage",
		Setup:        position{File: base, Offset: setupOffset},
		CoveredUntil: position{File: base, Offset: midLine},
	}}).encode()
	mustNot(t, err)
	file, err := os.OpenFile(path, os.O_APPEND|os.O_WRONLY, 0o600)
	mustNot(t, err)
	_, err = file.Write(line)
	mustNot(t, err)
	mustNot(t, file.Close())

	opened, err := Open(path, testOptions(instantSummary))
	mustNot(t, err)
	defer opened.Close()
	if len(opened.conversation.summaries) != 0 {
		t.Fatalf("kept a summary with mid-line coverage: %d", len(opened.conversation.summaries))
	}
	if got := allText(opened.Messages()); !strings.Contains(got, "kept") {
		t.Fatalf("lost messages after dropping summaries: %s", got)
	}
	mustAppend(t, opened, userText("after"))
	wantSame(t, reloaded(t, opened), mustContext(t, opened))
}

func TestLineagePositionsRequireRecordBoundaries(t *testing.T) {
	created := mustCreate(t, testOptions(instantSummary))
	mustAppend(t, created, userText("kept"), assistantCalls("answer"))
	mustNot(t, created.Close())
	path := created.Path()
	files, err := openLineage(filepath.Dir(path), fileName(filepath.Base(path)), unboundedEnd)
	mustNot(t, err)
	defer files.close()
	data, err := os.ReadFile(path)
	mustNot(t, err)
	firstNewline := bytes.IndexByte(data, '\n')
	if firstNewline < 2 {
		t.Fatalf("unexpected first line: %q", data)
	}
	base := fileName(filepath.Base(path))
	midLine := position{File: base, Offset: int64(firstNewline / 2)}
	if files.validPosition(midLine) {
		t.Fatalf("accepted mid-line position %+v", midLine)
	}
	if _, err := files.readAt(midLine); err == nil {
		t.Fatalf("read a record at mid-line position %+v", midLine)
	}
	boundary := position{File: base, Offset: int64(firstNewline + 1)}
	if !files.validPosition(boundary) {
		t.Fatalf("rejected record boundary %+v", boundary)
	}
	if _, err := files.readAt(boundary); err != nil {
		t.Fatalf("could not read record at boundary %+v: %v", boundary, err)
	}
}

func TestOpenToleratesInvalidSummaryPositions(t *testing.T) {
	for _, summary := range []*summary{
		{Text: "bad covered", CoveredUntil: position{File: "main.jsonl", Offset: 1 << 40}},
		{Text: "bad setup", Setup: position{File: "main.jsonl", Offset: 1 << 40}},
		{Text: "missing setup", Setup: position{File: "missing.jsonl", Offset: 1}},
	} {
		t.Run(summary.Text, func(t *testing.T) {
			created := mustCreate(t, testOptions(instantSummary))
			mustAppend(t, created, userText("kept"), assistantCalls("answer"))
			mustNot(t, created.Close())
			file, err := os.OpenFile(created.Path(), os.O_APPEND|os.O_WRONLY, 0o600)
			mustNot(t, err)
			line, err := (record{Summary: summary}).encode()
			mustNot(t, err)
			_, err = file.Write(line)
			mustNot(t, err)
			mustNot(t, file.Close())

			opened, err := Open(created.Path(), testOptions(instantSummary))
			mustNot(t, err)
			defer opened.Close()
			if len(opened.conversation.summaries) != 0 {
				t.Fatalf("kept invalid summaries: %d", len(opened.conversation.summaries))
			}
			if got := allText(opened.Messages()); !strings.Contains(got, "kept") {
				t.Fatalf("lost messages after dropping summaries: %s", got)
			}
			mustAppend(t, opened, userText("after"))
			wantSame(t, reloaded(t, opened), mustContext(t, opened))
		})
	}
}

func TestOpenRejectsSetupAtInheritedBoundary(t *testing.T) {
	parent := mustCreate(t, testOptions(instantSummary))
	mustAppend(t, parent, userText("parent"), assistantCalls("answer"))
	mustNot(t, parent.Close())
	parentData, err := os.ReadFile(parent.Path())
	mustNot(t, err)
	setupOffset := int64(bytes.IndexByte(parentData, '\n') + 1)
	if !bytes.HasPrefix(parentData[setupOffset:], []byte(`{"setup":`)) {
		t.Fatalf("unexpected second record: %.60s", parentData[setupOffset:])
	}

	childPath := filepath.Join(parent.folder, "child.jsonl")
	childStart := record{Start: &start{
		Directory:      "/work",
		Parent:         fileName(filepath.Base(parent.Path())),
		InheritedUntil: setupOffset,
	}}
	childData, err := childStart.encode()
	mustNot(t, err)
	setupAtEnd := position{File: fileName(filepath.Base(parent.Path())), Offset: setupOffset}
	covered := position{File: fileName(filepath.Base(childPath)), Offset: int64(len(childData))}
	summaryLine, err := (record{Summary: &summary{
		Text:         "uses post-fork setup",
		Setup:        setupAtEnd,
		CoveredUntil: covered,
	}}).encode()
	mustNot(t, err)
	childData = append(childData, summaryLine...)
	mustNot(t, os.WriteFile(childPath, childData, 0o600))

	opened, err := Open(childPath, testOptions(instantSummary))
	mustNot(t, err)
	defer opened.Close()
	if len(opened.conversation.summaries) != 0 {
		t.Fatalf("kept a summary whose setup lies past the inherited history: %d", len(opened.conversation.summaries))
	}
}

func TestOpenDropsSummaryWithMissingSetupOrCoveredPosition(t *testing.T) {
	for _, test := range []struct {
		name    string
		summary func(setup position, end position) *summary
	}{
		{
			name: "missing setup",
			summary: func(_ position, end position) *summary {
				return &summary{Text: "missing setup", CoveredUntil: end}
			},
		},
		{
			name: "missing covered",
			summary: func(setup position, _ position) *summary {
				return &summary{Text: "missing covered", Setup: setup}
			},
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			created := mustCreate(t, testOptions(instantSummary))
			mustAppend(t, created, userText("kept"), assistantCalls("answer"))
			mustNot(t, created.Close())
			path := created.Path()
			data, err := os.ReadFile(path)
			mustNot(t, err)
			setupOffset := int64(bytes.IndexByte(data, '\n') + 1)
			covered := position{File: fileName(filepath.Base(path)), Offset: int64(len(data))}
			setup := position{File: fileName(filepath.Base(path)), Offset: setupOffset}
			file, err := os.OpenFile(path, os.O_APPEND|os.O_WRONLY, 0o600)
			mustNot(t, err)
			line, err := (record{Summary: test.summary(setup, covered)}).encode()
			mustNot(t, err)
			_, err = file.Write(line)
			mustNot(t, err)
			mustNot(t, file.Close())

			opened, err := Open(path, testOptions(instantSummary))
			mustNot(t, err)
			defer opened.Close()
			if len(opened.conversation.summaries) != 0 {
				t.Fatalf("kept invalid summaries: %d", len(opened.conversation.summaries))
			}
			if !opened.conversation.setup.isSame(testSetup) {
				t.Fatalf("lost setup after dropping summary: %#v", opened.conversation.setup)
			}
			if got := allText(opened.Messages()); !strings.Contains(got, "kept") {
				t.Fatalf("lost messages after dropping summaries: %s", got)
			}
		})
	}
}

func TestOpenHandlesSummaryCycle(t *testing.T) {
	created := mustCreate(t, testOptions(instantSummary))
	mustAppend(t, created, userText("first"), assistantCalls("answer"))
	mustNot(t, created.Close())
	path := created.Path()
	data, err := os.ReadFile(path)
	mustNot(t, err)
	firstOffset := int64(len(data))
	setup := position{File: fileName(filepath.Base(path)), Offset: int64(bytes.IndexByte(data, '\n') + 1)}
	covered := position{File: fileName(filepath.Base(path)), Offset: firstOffset}

	// Iterate to find the offset of the second summary line because the
	// PreviousSummary position is encoded into the first line.
	nextOffset := firstOffset
	var first []byte
	for {
		line, err := (record{Summary: &summary{
			Text:            "first summary",
			PreviousSummary: position{File: fileName(filepath.Base(path)), Offset: nextOffset},
			Setup:           setup,
			CoveredUntil:    covered,
		}}).encode()
		mustNot(t, err)
		offset := firstOffset + int64(len(line))
		if offset == nextOffset {
			first = line
			break
		}
		first = line
		nextOffset = offset
	}
	second, err := (record{Summary: &summary{
		Text:            "second summary",
		PreviousSummary: position{File: fileName(filepath.Base(path)), Offset: firstOffset},
		Setup:           setup,
		CoveredUntil:    covered,
	}}).encode()
	mustNot(t, err)
	file, err := os.OpenFile(path, os.O_APPEND|os.O_WRONLY, 0o600)
	mustNot(t, err)
	_, err = file.Write(append(first, second...))
	mustNot(t, err)
	mustNot(t, file.Close())

	opened, err := Open(path, testOptions(instantSummary))
	mustNot(t, err)
	defer opened.Close()
	if len(opened.conversation.summaries) == 0 {
		t.Fatal("the valid summary chain was dropped")
	}
	mustNot(t, opened.Append(userText("after")))
}

func TestOpenRejectsTooManyDamagedSummaryLines(t *testing.T) {
	directory := t.TempDir()
	path := filepath.Join(directory, "main.jsonl")
	startLine, err := (record{Start: &start{Directory: "/work"}}).encode()
	mustNot(t, err)
	var data []byte
	data = append(data, startLine...)
	for range maxSummaryScan + 1 {
		data = append(data, []byte("{\"summary\":null}\n")...)
	}
	mustNot(t, os.WriteFile(path, data, 0o600))
	opened, err := Open(path, testOptions(instantSummary))
	if err == nil {
		opened.Close()
		t.Fatal("Open accepted an unbounded damaged summary scan")
	}
	if !strings.Contains(err.Error(), "too many damaged summary records") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestOpenLimitsSummaryChainLength(t *testing.T) {
	created := mustCreate(t, testOptions(instantSummary))
	mustAppend(t, created, userText("kept"))
	mustNot(t, created.Close())
	path := created.Path()
	data, err := os.ReadFile(path)
	mustNot(t, err)
	setup := position{File: fileName(filepath.Base(path)), Offset: int64(bytes.IndexByte(data, '\n') + 1)}
	covered := position{File: fileName(filepath.Base(path)), Offset: int64(len(data))}
	var previous position
	lastText := ""
	for index := range maxSummaryChain + 5 {
		offset := position{File: fileName(filepath.Base(path)), Offset: int64(len(data))}
		lastText = fmt.Sprintf("summary %d", index)
		one := &summary{Text: lastText, Setup: setup, CoveredUntil: covered, PreviousSummary: previous}
		line, err := (record{Summary: one}).encode()
		mustNot(t, err)
		data = append(data, line...)
		previous = offset
	}
	mustNot(t, os.WriteFile(path, data, 0o600))
	opened, err := Open(path, testOptions(instantSummary))
	mustNot(t, err)
	defer opened.Close()
	if got := len(opened.conversation.summaries); got != maxSummaryChain {
		t.Fatalf("kept %d summaries, want %d", got, maxSummaryChain)
	}
	if latest := opened.conversation.summaries[len(opened.conversation.summaries)-1]; latest.summary.Text != lastText {
		t.Fatalf("latest summary is %q, want %q", latest.summary.Text, lastText)
	}
}
