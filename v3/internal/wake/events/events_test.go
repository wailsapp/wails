package events

import (
	"bytes"
	"context"
	"fmt"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestStreamDeliversInOrderAndNumbersWhatItDelivers(t *testing.T) {
	var got []Event
	stream := NewStream(func(event Event) { got = append(got, event) })
	for _, kind := range []Kind{PlanReady, StepStarted, StepOutput, StepFinished, BuildFinished} {
		stream.Emit(Event{Kind: kind})
	}
	stream.Close()
	if len(got) != 5 {
		t.Fatalf("delivered %d events, want 5", len(got))
	}
	for i, event := range got {
		if event.Seq != uint64(i+1) || event.Time.IsZero() {
			t.Fatalf("event %d is %+v", i, event)
		}
	}
	if got[0].Kind != PlanReady || got[4].Kind != BuildFinished {
		t.Fatalf("order was %v then %v", got[0].Kind, got[4].Kind)
	}
}

// A hook that never returns is the worst a tool can do to a build.
func TestAStuckHookCannotStallTheBuild(t *testing.T) {
	release := make(chan struct{})
	var mu sync.Mutex
	var got []Event
	stream := NewStream(func(event Event) {
		<-release
		mu.Lock()
		got = append(got, event)
		mu.Unlock()
	})
	stream.wait = 20 * time.Millisecond

	finished := make(chan struct{})
	go func() {
		defer close(finished)
		stream.Emit(Event{Kind: StepStarted, Step: "a"})
		for i := 0; i < maxPendingOutput*2; i++ {
			stream.Emit(Event{Kind: StepOutput, Step: "a", Message: "line"})
		}
		stream.Emit(Event{Kind: StepFinished, Step: "a"})
		stream.Close()
	}()
	select {
	case <-finished:
	case <-time.After(10 * time.Second):
		t.Fatal("a stuck hook held up the build")
	}

	close(release)
	<-stream.done
	mu.Lock()
	defer mu.Unlock()
	lines, dropped := 0, 0
	for _, event := range got {
		switch event.Kind {
		case StepOutput:
			lines++
		case OutputDropped:
			dropped += event.Dropped
		}
	}
	if got[0].Kind != StepStarted || got[len(got)-1].Kind != StepFinished {
		t.Fatalf("a step's life was lost: first %v, last %v", got[0].Kind, got[len(got)-1].Kind)
	}
	if lines+dropped != maxPendingOutput*2 {
		t.Fatalf("%d lines and %d dropped do not account for what was written", lines, dropped)
	}
	if dropped == 0 {
		t.Fatal("nothing was dropped, so this did not test the limit")
	}
}

func TestANilStreamDoesNothing(t *testing.T) {
	stream := NewStream(nil)
	stream.Emit(Event{Kind: PlanReady})
	stream.Close()
}

func TestStreamIgnoresWhatComesAfterClose(t *testing.T) {
	count := 0
	stream := NewStream(func(Event) { count++ })
	stream.Close()
	stream.Close()
	stream.Emit(Event{Kind: PlanReady})
	if count != 0 {
		t.Fatalf("delivered %d events after Close", count)
	}
}

func TestLineWriterSplitsWhatArrivesInPieces(t *testing.T) {
	var lines []string
	writer := NewLineWriter(func(line string) { lines = append(lines, line) })
	for _, piece := range []string{"./main.go:1:1: ", "undefined\r\nsecond\n\nno ending"} {
		if _, err := writer.Write([]byte(piece)); err != nil {
			t.Fatal(err)
		}
	}
	writer.Close()
	want := []string{"./main.go:1:1: undefined", "second", "", "no ending"}
	if fmt.Sprint(lines) != fmt.Sprint(want) {
		t.Fatalf("lines are %q", lines)
	}
}

func TestLineWriterBoundsALineWithNoEnding(t *testing.T) {
	var lines []string
	writer := NewLineWriter(func(line string) { lines = append(lines, line) })
	writer.Write(bytes.Repeat([]byte("x"), maxLine+1))
	if len(lines) != 1 || len(lines[0]) != maxLine+1 {
		t.Fatalf("got %d lines", len(lines))
	}
}

func TestAnEventCrossesTheWireIntact(t *testing.T) {
	sent := Event{Seq: 3, Kind: PlanReady, Verb: "package", Steps: []Step{{ID: "package:darwin/arm64:dmg", Kind: "PackageArtifact", Label: "Package dmg", Format: "dmg", DependsOn: []string{"assemble"}}}}
	var wire bytes.Buffer
	Emitter(&wire)(sent)
	if !strings.HasSuffix(wire.String(), "\n") || strings.Count(wire.String(), "\n") != 1 {
		t.Fatalf("an event must be one line: %q", wire.String())
	}
	got, before, ok := Decode(strings.TrimSuffix(wire.String(), "\n"))
	if !ok || before != "" {
		t.Fatalf("decoded ok=%v before=%q", ok, before)
	}
	if got.Verb != "package" || got.Seq != 3 || got.Steps[0].Format != "dmg" || got.Steps[0].DependsOn[0] != "assemble" {
		t.Fatalf("got %+v", got)
	}
}

func TestDecodeLeavesOrdinaryOutputAlone(t *testing.T) {
	for _, line := range []string{"", "./main.go:1:1: undefined", "\x1fwake-event\x1fnot json"} {
		if _, _, ok := Decode(line); ok {
			t.Fatalf("%q decoded as an event", line)
		}
	}
}

// An application in wails3 dev can print without an ending, and an event then follows
// on the same line.
func TestDecodeFindsAnEventBehindUnfinishedOutput(t *testing.T) {
	line, err := Encode(Event{Kind: StepStarted, Step: "compile"})
	if err != nil {
		t.Fatal(err)
	}
	got, before, ok := Decode("half a line" + line)
	if !ok || before != "half a line" || got.Step != "compile" {
		t.Fatalf("ok=%v before=%q got=%+v", ok, before, got)
	}
}

func TestOutputTravelsWithTheContext(t *testing.T) {
	if OutputFrom(context.Background()) != nil {
		t.Fatal("a plain context has somewhere to send output")
	}
	var got string
	ctx := WithOutput(context.Background(), func(line string) { got = line })
	OutputFrom(ctx)("hello")
	if got != "hello" {
		t.Fatalf("got %q", got)
	}
}
