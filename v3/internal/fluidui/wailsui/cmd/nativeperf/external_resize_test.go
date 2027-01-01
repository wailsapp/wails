package main

import (
	"testing"
	"time"

	"github.com/wailsapp/wails/v3/internal/fluidui/stage"
)

func TestExternalResizeTracePreservesCachedFramesAndGeometry(t *testing.T) {
	report := &externalResizeReport{}
	p := &nativeProbe{external: report, interactions: &interactionProbe{}}
	if err := p.layout(960, 640); err != nil {
		t.Fatal(err)
	}
	p.frame(stage.FrameMetrics{Width: 960, Height: 640, Repainted: true, CPUSubmissionTime: 7 * time.Millisecond})
	p.frame(stage.FrameMetrics{Width: 960, Height: 640, Repainted: false})
	if len(report.Events) != 3 {
		t.Fatalf("events: %+v", report.Events)
	}
	layout, repaint, cached := report.Events[0], report.Events[1], report.Events[2]
	if layout.Kind != "layout" || layout.Width != 960 || layout.Height != 640 || repaint.Kind != "frame" || !repaint.Repainted || repaint.DrawNS != int64(7*time.Millisecond) || cached.Repainted {
		t.Fatalf("trace changed frame meaning: %+v", report.Events)
	}
	if layout.AtNS <= 0 || repaint.AtNS < layout.AtNS || cached.AtNS < repaint.AtNS {
		t.Fatal("trace timestamps are not ordered")
	}
	p.external = nil
	p.frame(stage.FrameMetrics{Width: 1000, Height: 700, Repainted: true})
	if len(report.Events) != 3 {
		t.Fatal("completed trace changed after observation stopped")
	}
}
