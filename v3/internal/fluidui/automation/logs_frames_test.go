package automation

import (
	"fmt"
	"log"
	"strings"
	"testing"
	"time"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func TestLogBookJoinsWritesIntoLinesAndReadsOn(t *testing.T) {
	var b logBook
	fmt.Fprint(&b, "first line\nsecond ")
	fmt.Fprint(&b, "line\r\nunfinished")
	page := b.since(0, 0)
	if len(page.Records) != 2 || page.Records[0].Text != "first line" || page.Records[1].Text != "second line" {
		t.Fatalf("records=%+v", page.Records)
	}
	if page.Next != 2 || page.Missed != 0 {
		t.Fatalf("next=%d missed=%d", page.Next, page.Missed)
	}
	fmt.Fprint(&b, " now\n")
	page = b.since(page.Next, 0)
	if len(page.Records) != 1 || page.Records[0].Text != "unfinished now" || page.Next != 3 {
		t.Fatalf("read on: %+v", page)
	}
	if page = b.since(3, 0); len(page.Records) != 0 || page.Next != 3 {
		t.Fatalf("nothing new: %+v", page)
	}
}

func TestLogBookKeepsTheLatestAndCountsWhatItDropped(t *testing.T) {
	var b logBook
	for i := range logCapacity + 10 {
		fmt.Fprintf(&b, "line %d\n", i+1)
	}
	page := b.since(0, 5)
	if page.Missed != 10 || len(page.Records) != 5 || page.Records[0].Text != "line 11" || page.Next != 15 {
		t.Fatalf("page=%+v", page)
	}
	last := b.since(logCapacity+9, 0)
	if len(last.Records) != 1 || last.Records[0].Text != fmt.Sprintf("line %d", logCapacity+10) {
		t.Fatalf("last=%+v", last)
	}
}

func TestLogBookCutsVeryLongLines(t *testing.T) {
	var b logBook
	fmt.Fprintln(&b, strings.Repeat("x", logLineLimit*3))
	if got := len(b.since(0, 0).Records[0].Text); got != logLineLimit {
		t.Fatalf("line length=%d, want %d", got, logLineLimit)
	}
}

func TestLogsToolReadsTheLogPackage(t *testing.T) {
	var windows Windows
	attach(t, &windows, "Logs", nil)
	client := windowsClient(t, &windows)
	if _, ok := listTools(t, client)[logsTool]; !ok {
		t.Fatal("logs is not offered")
	}
	var start LogPage
	callTool(t, client, logsTool, map[string]any{"since": runLogs.since(0, 1).Next}, &start)
	log.Printf("automation logs test %d", 42)
	var page LogPage
	callTool(t, client, logsTool, map[string]any{"since": start.Next}, &page)
	found := false
	for _, r := range page.Records {
		found = found || strings.HasSuffix(r.Text, "automation logs test 42")
	}
	if !found {
		t.Fatalf("page=%+v", page)
	}
}

func TestFrameLogSummarisesIntervalsAndRepaints(t *testing.T) {
	var l frameLog
	at := time.Unix(0, 0)
	l.add(at, frameSample{repainted: true, cpu: 2 * time.Millisecond})
	// 99 more frames 5ms apart: every other one changed the picture, and the last of
	// those came 20ms late. A 30ms gap before an unchanged frame is not a stall.
	for i := range 99 {
		step := 5 * time.Millisecond
		switch i {
		case 96:
			step = 20 * time.Millisecond
		case 97:
			step = 30 * time.Millisecond
		}
		at = at.Add(step)
		l.add(at, frameSample{repainted: i%2 == 0, partial: i%6 == 0, cpu: time.Millisecond})
	}
	got := l.timing()
	if got.Frames != 100 || got.Sampled != 100 || got.Full+got.Partial+got.Unchanged != 100 || got.Unchanged != 49 {
		t.Fatalf("counts %+v", got)
	}
	if got.IntervalMS.P50 != 5 || got.IntervalMS.Max != 20 {
		t.Fatalf("intervals of changed frames %+v", got.IntervalMS)
	}
	if got.SlowerThan["60hz"] != 0.02 || got.SlowerThan["144hz"] != 0.02 {
		t.Fatalf("slower than %+v, want 1 of 50 changed frames", got.SlowerThan)
	}
	if got.DrawCPUMS.Max != 2 {
		t.Fatalf("cpu %+v", got.DrawCPUMS)
	}
}

func TestFrameLogKeepsTheLatestFrames(t *testing.T) {
	var l frameLog
	at := time.Unix(0, 0)
	for range frameCapacity + 100 {
		at = at.Add(time.Millisecond)
		l.add(at, frameSample{})
	}
	if got := l.timing(); got.Frames != frameCapacity+100 || got.Sampled != frameCapacity {
		t.Fatalf("frames=%d sampled=%d", got.Frames, got.Sampled)
	}
}

func TestFrameTimingToolReportsAndResets(t *testing.T) {
	var windows Windows
	window, _ := attach(t, &windows, "Frames", nil)
	at := time.Now()
	for i := range 10 {
		window.FrameDrawn(at.Add(time.Duration(i)*8*time.Millisecond), true, false, time.Millisecond)
	}
	pump(t, window, fluidui.NewUI())
	client := windowsClient(t, &windows)
	var timing FrameTiming
	callTool(t, client, frameTimingTool, map[string]any{"reset": true}, &timing)
	if timing.Frames != 10 || timing.Full != 10 || timing.IntervalMS.P50 != 8 {
		t.Fatalf("timing=%+v", timing)
	}
	callTool(t, client, frameTimingTool, nil, &timing)
	if timing.Frames != 0 {
		t.Fatalf("after reset: %+v", timing)
	}
}
