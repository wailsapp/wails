package main

import (
	"errors"
	"fmt"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"reflect"
	"testing"
)

func TestFontHandoffReleaseWithoutFrame(t *testing.T) {
	retained, released := 0, 0
	h := fontHandoff{retain: func() func() {
		retained++
		return func() { released++ }
	}}
	want := &fluidui.Renderer{}
	got, err := h.create(func() (*fluidui.Renderer, error) {
		if retained != 1 || released != 0 {
			t.Fatal("factory ran without retaining the old tables")
		}
		return want, nil
	})
	if err != nil || got != want || released != 0 {
		t.Fatal("successful creation must keep its lease until paint or shutdown")
	}
	// Shutdown can happen before the replacement's first frame.
	h.release()
	h.release()
	if released != 1 {
		t.Fatalf("shutdown released %d times, want 1", released)
	}
}

func TestFontHandoffFailedCreationKeepsEarlierLease(t *testing.T) {
	var released [2]int
	next := 0
	h := fontHandoff{retain: func() func() {
		index := next
		next++
		return func() { released[index]++ }
	}}
	if _, err := h.create(func() (*fluidui.Renderer, error) { return &fluidui.Renderer{}, nil }); err != nil {
		t.Fatal(err)
	}
	failure := errors.New("renderer creation failed")
	got, err := h.create(func() (*fluidui.Renderer, error) { return nil, failure })
	if got != nil || !errors.Is(err, failure) || released != [2]int{0, 1} {
		t.Fatalf("failed replacement discarded prior lease: renderer=%p error=%v releases=%v", got, err, released)
	}
	h.release()
	if released != [2]int{1, 1} {
		t.Fatalf("remaining lease was not released: %v", released)
	}
}

func TestFontHandoffRepeatedReplacementsAcquireBeforeRelease(t *testing.T) {
	var events []string
	next := 0
	h := fontHandoff{retain: func() func() {
		next++
		index := next
		events = append(events, fmt.Sprintf("retain %d", index))
		return func() { events = append(events, fmt.Sprintf("release %d", index)) }
	}}
	for i := 1; i <= 3; i++ {
		_, err := h.create(func() (*fluidui.Renderer, error) {
			events = append(events, fmt.Sprintf("create %d", i))
			return &fluidui.Renderer{}, nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	want := []string{"retain 1", "create 1", "retain 2", "create 2", "release 1", "retain 3", "create 3", "release 2"}
	if !reflect.DeepEqual(events, want) {
		t.Fatalf("replacement events: %v, want %v", events, want)
	}
	h.release()
	if !reflect.DeepEqual(events, append(want, "release 3")) {
		t.Fatalf("final release events: %v", events)
	}
}

func TestFontHandoffInitialFailureDoesNotLeavePendingLease(t *testing.T) {
	released := 0
	h := fontHandoff{retain: func() func() { return func() { released++ } }}
	failure := errors.New("first renderer failed")
	_, err := h.create(func() (*fluidui.Renderer, error) { return nil, failure })
	h.release()
	if !errors.Is(err, failure) || released != 1 || h.pending != nil {
		t.Fatalf("initial failure retained a lease: error=%v releases=%d", err, released)
	}
}
