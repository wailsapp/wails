//go:build darwin && !ios

package media

import (
	"errors"
	"os"
	"testing"
	"time"
	"unsafe"

	"github.com/ebitengine/purego/objc"
)

func TestNativePlayerEmptyAndClose(t *testing.T) {
	player, err := NewPlayer()
	if err != nil {
		t.Fatal(err)
	}
	if got := player.State(); got.Status != Empty || got.Volume != 1 {
		t.Fatalf("initial state %+v", got)
	}
	if err := player.Play(); !errors.Is(err, ErrNoSource) {
		t.Fatalf("play without source: %v", err)
	}
	if err := player.SetVolume(.4); err != nil {
		t.Fatal(err)
	}
	if err := player.SetMuted(true); err != nil {
		t.Fatal(err)
	}
	if got := player.State(); got.Volume != .4 || !got.Muted {
		t.Fatalf("audio preferences %+v", got)
	}
	if err := player.Close(); err != nil {
		t.Fatal(err)
	}
	if err := player.Close(); err != nil {
		t.Fatal(err)
	}
	if got := player.State().Status; got != Closed {
		t.Fatal(got)
	}
	if err := player.Pause(); !errors.Is(err, ErrClosed) {
		t.Fatalf("pause after close: %v", err)
	}
	if _, _, err := player.Frame(); !errors.Is(err, ErrClosed) {
		t.Fatalf("frame after close: %v", err)
	}
	if err := player.SetVolume(.5); !errors.Is(err, ErrClosed) {
		t.Fatalf("volume after close: %v", err)
	}
}

func TestCMTimeLayoutAndSpecialValues(t *testing.T) {
	var tm cmTime
	if unsafe.Sizeof(tm) != 24 || unsafe.Offsetof(tm.Epoch) != 16 {
		t.Fatal("CMTime ABI mismatch")
	}
	if got := nativeTime(1234 * time.Millisecond).duration(); got != 1234*time.Millisecond {
		t.Fatal(got)
	}
	for _, tm := range []cmTime{{}, {Value: 1, Timescale: 1, Flags: 17}, {Value: -1, Timescale: 1, Flags: 1}, {Value: 1, Flags: 1}} {
		if got := tm.duration(); got != 0 {
			t.Fatalf("invalid native time produced %s", got)
		}
	}
}

// The fixture is encoded 320x180 with a 90-degree display matrix. Reopening it
// also verifies presentation configuration is recreated for a replaced source.
func TestNativePortraitPresentation(t *testing.T) {
	source := os.Getenv("FLUIDUI_VIDEO_PORTRAIT_SOURCE")
	if source == "" {
		t.Skip("set FLUIDUI_VIDEO_PORTRAIT_SOURCE to a rotated 320x180 fixture")
	}
	defer pool()()
	player, err := NewPlayer()
	if err != nil {
		t.Fatal(err)
	}
	defer player.Close()
	if err := player.SetMuted(true); err != nil {
		t.Fatal(err)
	}
	var previous uint64
	for range 2 {
		if err := player.Load(source); err != nil {
			t.Fatal(err)
		}
		if err := player.Play(); err != nil {
			t.Fatal(err)
		}
		frame := firstNativeFrame(t, player)
		if frame.Pixels.Rect.Dx() != 180 || frame.Pixels.Rect.Dy() != 320 || frame.Sequence <= previous {
			t.Fatalf("first displayed frame ignores portrait geometry or sequence: %v sequence=%d", frame.Pixels.Rect, frame.Sequence)
		}
		previous = frame.Sequence
	}
}

func firstNativeFrame(t *testing.T, player Player) Frame {
	t.Helper()
	for deadline := time.Now().Add(5 * time.Second); time.Now().Before(deadline); {
		frame, changed, err := player.Frame()
		if err != nil {
			t.Fatal(err)
		}
		if changed {
			return frame
		}
		// Service AVFoundation's main-run-loop work in a bounded headless test.
		date := class("NSDate").Send(selector("dateWithTimeIntervalSinceNow:"), .01)
		class("NSRunLoop").Send(selector("currentRunLoop")).Send(selector("runUntilDate:"), objc.ID(date))
	}
	t.Fatalf("native frame timeout: %+v", player.State())
	return Frame{}
}
