package main

import (
	"context"
	"log"
	"os"
	"runtime/trace"
	"sync/atomic"
	"time"

	"github.com/wailsapp/wails/v3/internal/fluidui/borealis"
	"github.com/wailsapp/wails/v3/internal/fluidui/internal/fluiduidemo"
	"github.com/wailsapp/wails/v3/internal/fluidui/stage"
	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
	components "github.com/wailsapp/wails/v3/internal/templates/fluid-components/gallery"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

type nativeProbe struct {
	focusKnown, focusState            bool
	options                           probeOptions
	ready                             chan struct{}
	nativeSize                        func() (int, int)
	updates                           atomic.Uint64
	resizeDraws                       []time.Duration
	frameCount                        uint64
	lastFrame                         stage.FrameMetrics
	lastLayoutWidth, lastLayoutHeight int
	window                            *window.Window
	view                              *window.View
	jobs                              chan func()
	interactions                      *interactionProbe
	// These fields belong to the UI goroutine.
	external                  *externalResizeReport
	pending                   *resizeRequest
	deadline, deadlineStarted time.Time
	deadlineDone              chan time.Duration
}

func (p *nativeProbe) newView() (*window.View, error) {
	var view *fluidui.UI
	var workspace *fluidui.DockWorkspace
	var closeDemo func()
	if p.options.gallery {
		d, err := components.New(false)
		if err != nil {
			return nil, err
		}
		view, workspace, closeDemo = d.UI, d.Workspace, d.Close
	} else {
		d, err := fluiduidemo.NewWorkspace(false)
		if err != nil {
			return nil, err
		}
		view, workspace, closeDemo = d.UI, d.Workspace, d.Close
	}
	d := struct {
		UI    *fluidui.UI
		Close func()
	}{view, closeDemo}
	p.interactions = &interactionProbe{ui: view, workspace: workspace, jobs: p.jobs, gallery: p.options.gallery}
	if p.options.workloads && !p.options.gallery {
		if err := p.interactions.prepare(); err != nil {
			d.Close()
			return nil, err
		}
	}
	if p.options.dock {
		if err := p.interactions.prepareDock(p.options.dockGroups); err != nil {
			d.Close()
			return nil, err
		}
	}
	var next func() time.Duration
	if p.options.demand {
		next = p.nextUpdate
	}
	p.view = &window.View{NextUpdate: next, UI: d.UI, Close: d.Close, Theme: borealis.Light(), Layout: p.layout, Update: p.update}
	p.view.Host(uihost.Key{}).FrameObserver = p.frame
	p.view.Host(uihost.Key{}).Preferences = &stage.PreferenceBinding{}
	p.interactions.view = p.view
	p.interactions.nativeFocused = func() bool { return p.window != nil && p.window.Native.IsFocused() }
	return p.view, nil
}

func (p *nativeProbe) nextUpdate() time.Duration {
	if !p.deadline.IsZero() {
		return max(0, time.Until(p.deadline))
	}
	return -1
}

func (p *nativeProbe) layout(width, height int) error {
	if trace.IsEnabled() {
		trace.Logf(context.Background(), "fluidui.layout-size", `{"width":%d,"height":%d}`, width, height)
	}

	p.lastLayoutWidth, p.lastLayoutHeight = width, height
	if p.external != nil {
		p.external.Events = append(p.external.Events, externalResizeEvent{Kind: "layout", AtNS: time.Now().UnixNano(), Width: width, Height: height})
	}
	if os.Getenv("FLUIDUI_TRACE_PROBE") != "" {
		log.Printf("PROBE_LAYOUT width=%d height=%d pending=%t updates=%d frames=%d", width, height, p.pending != nil, p.updates.Load(), p.frameCount)
	}
	if request := p.pending; request != nil {
		nativeWidth, nativeHeight := p.nativeSize()
		request.observeLayout(width, height, nativeWidth, nativeHeight)
	}
	return nil
}

func (p *nativeProbe) update() bool {
	if os.Getenv("FLUIDUI_TRACE_PROBE") != "" && p.window != nil {
		focused := p.window.Native.IsFocused()
		if !p.focusKnown || focused != p.focusState {
			log.Printf("PROBE_FOCUS focused=%t updates=%d", focused, p.updates.Load())
			p.focusKnown = true
			p.focusState = focused
		}
	}

	if p.updates.Add(1) == 2 {
		close(p.ready)
	}
	changed := false
	select {
	case job := <-p.jobs:
		job()
		changed = true
	default:
	}
	if !p.deadline.IsZero() && !time.Now().Before(p.deadline) {
		p.deadline = time.Time{}
		p.deadlineDone <- time.Since(p.deadlineStarted)
		p.deadlineDone = nil
	}
	return changed
}

// A resize completes after the new-sized retained frame is submitted. The
// application layout callback runs earlier and is not a rendering boundary.
func (p *nativeProbe) frame(metrics stage.FrameMetrics) {
	if trace.IsEnabled() {
		trace.Logf(context.Background(), "fluidui.frame", `{"width":%d,"height":%d,"repainted":%t,"draw_ns":%d}`, metrics.Width, metrics.Height, metrics.Repainted, int64(metrics.CPUSubmissionTime))
	}

	p.frameCount++
	p.lastFrame = metrics
	if p.external != nil {
		p.external.Events = append(p.external.Events, externalResizeEvent{Kind: "frame", AtNS: time.Now().UnixNano(), Width: metrics.Width, Height: metrics.Height, Repainted: metrics.Repainted, DrawNS: int64(metrics.CPUSubmissionTime)})
	}
	if p.pending != nil && os.Getenv("FLUIDUI_TRACE_PROBE") != "" {
		log.Printf("PROBE_FRAME metrics=%+v layoutReceived=%t requestedLayout=%dx%d", metrics, p.pending.layoutReceived, p.pending.width, p.pending.height)
	}
	p.interactions.frame(metrics)
	request := p.pending
	if request == nil || !request.layoutReceived || !metrics.Repainted || metrics.Width != request.width || metrics.Height != request.height {
		return
	}
	nativeWidth, nativeHeight := p.nativeSize()
	if nativeWidth != request.target.nativeWidth || nativeHeight != request.target.nativeHeight {
		return
	}
	p.pending = nil
	request.done <- frameResult{elapsed: time.Since(request.start), draw: metrics.CPUSubmissionTime, repainted: true}
}

// An unrelated layout must not turn a queued native resize into a receipt.
func (r *resizeRequest) observeLayout(width, height, nativeWidth, nativeHeight int) {
	r.width, r.height = width, height
	r.layoutReceived = width == r.target.contentWidth && height == r.target.contentHeight &&
		nativeWidth == r.target.nativeWidth && nativeHeight == r.target.nativeHeight
}
