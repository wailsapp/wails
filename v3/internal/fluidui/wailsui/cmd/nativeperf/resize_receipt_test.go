package main

import (
	"testing"
	"time"

	"github.com/wailsapp/wails/v3/internal/fluidui/stage"
)

func TestResizeReceiptWaitsForNewSizeRepaintSubmission(t *testing.T) {
	done := make(chan frameResult, 2)
	p := &nativeProbe{interactions: &interactionProbe{}, nativeSize: func() (int, int) { return 980, 680 }, pending: &resizeRequest{start: time.Now(), done: done, target: resizeGeometry{nativeWidth: 980, nativeHeight: 680, contentWidth: 960, contentHeight: 640}}}
	frame := stage.FrameMetrics{Width: 960, Height: 640, Repainted: true, CPUSubmissionTime: 7 * time.Millisecond}
	p.frame(frame)
	if len(done) != 0 {
		t.Fatal("frame before layout acknowledged resize")
	}
	if err := p.layout(960, 640); err != nil {
		t.Fatal(err)
	}
	if len(done) != 0 {
		t.Fatal("application layout callback acknowledged before drawing")
	}
	wrongSize := frame
	wrongSize.Width = 1100
	p.frame(wrongSize)
	cached := frame
	cached.Repainted = false
	p.frame(cached)
	if len(done) != 0 {
		t.Fatal("old-sized or cached frame acknowledged resize")
	}
	p.frame(frame)
	if len(done) != 1 || p.pending != nil {
		t.Fatal("new-sized repaint did not finish resize exactly once")
	}
	result := <-done
	// elapsed can read 0 on Windows, whose clock ticks coarsely.
	if result.elapsed < 0 || result.draw != frame.CPUSubmissionTime || !result.repainted {
		t.Fatalf("invalid submission receipt: %+v", result)
	}
	p.frame(frame)
	if len(done) != 0 {
		t.Fatal("resize receipt repeated")
	}
}

func TestResizeReceiptRejectsUnrelatedLayoutAndNativeGeometry(t *testing.T) {
	for _, tc := range []struct {
		name                                     string
		width, height, nativeWidth, nativeHeight int
	}{
		{"old callback", 1100, 760, 1120, 800},
		{"old content after native resize", 1100, 760, 980, 680},
		{"target content before native resize", 960, 640, 1120, 800},
		{"intermediate animation", 1000, 700, 1020, 740},
	} {
		t.Run(tc.name, func(t *testing.T) {
			done := make(chan frameResult, 1)
			nativeWidth, nativeHeight := tc.nativeWidth, tc.nativeHeight
			p := &nativeProbe{interactions: &interactionProbe{}, nativeSize: func() (int, int) { return nativeWidth, nativeHeight }, pending: &resizeRequest{start: time.Now(), done: done, target: resizeGeometry{980, 680, 960, 640}}}
			if err := p.layout(tc.width, tc.height); err != nil {
				t.Fatal(err)
			}
			p.frame(stage.FrameMetrics{Width: tc.width, Height: tc.height, Repainted: true})
			if len(done) != 0 || p.pending == nil {
				t.Fatal("unrelated layout/repaint acknowledged intended resize")
			}
			nativeWidth, nativeHeight = 980, 680
			if err := p.layout(960, 640); err != nil {
				t.Fatal(err)
			}
			nativeWidth, nativeHeight = 1120, 800
			p.frame(stage.FrameMetrics{Width: 960, Height: 640, Repainted: true})
			if len(done) != 0 {
				t.Fatal("native size changed before submission but resize was acknowledged")
			}
			nativeWidth, nativeHeight = 980, 680
			p.frame(stage.FrameMetrics{Width: 960, Height: 640, Repainted: true})
			if len(done) != 1 {
				t.Fatal("intended native/content geometry did not acknowledge")
			}
		})
	}
}
