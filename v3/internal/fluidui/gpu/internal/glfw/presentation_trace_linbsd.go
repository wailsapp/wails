//go:build (freebsd || linux || netbsd) && !android

package glfw

import (
	"encoding/json"
	"fmt"
	"os"
	"os/signal"
	"strconv"
	"sync"
	"sync/atomic"
	"syscall"
	"time"
)

// This opt-in trace records CPU wall time around native calls. It never changes
// swap ordering, sync counters, vsync, or framebuffer contents, and never reads
// pixels. The sample bound prevents unattended diagnostics growing indefinitely.
const presentationTraceLimit = 64000

type presentationSample struct {
	Stage         string  `json:"stage"`
	StartNS       int64   `json:"start_ns"`
	DurationNS    int64   `json:"duration_ns"`
	SyncSupported bool    `json:"sync_supported"`
	SyncPending   bool    `json:"sync_pending"`
	SyncValue     uint64  `json:"sync_value"`
	Width         int     `json:"width,omitempty"`
	Height        int     `json:"height,omitempty"`
	LayoutWidth   int     `json:"layout_width,omitempty"`
	LayoutHeight  int     `json:"layout_height,omitempty"`
	LogicalWidth  float64 `json:"logical_width,omitempty"`
	LogicalHeight float64 `json:"logical_height,omitempty"`
}

type presentationRecorder struct {
	mu       sync.Mutex
	enabled  atomic.Bool
	started  time.Time
	duration time.Duration
	path     string
	timer    *time.Timer
	samples  []presentationSample
	dropped  int
	done     chan struct{}
}

var presentationTrace = presentationTraceFromEnvironment()

func presentationTraceFromEnvironment() *presentationRecorder {
	path := os.Getenv("FLUIDUI_PRESENT_PROFILE")
	if path == "" {
		return nil
	}
	seconds := 60.0
	if value := os.Getenv("FLUIDUI_PRESENT_SECONDS"); value != "" {
		parsed, err := strconv.ParseFloat(value, 64)
		if err != nil || !(parsed >= 1 && parsed <= 600) {
			fmt.Fprintln(os.Stderr, "fluidui: FLUIDUI_PRESENT_SECONDS must be between 1 and 600")
			return nil
		}
		seconds = parsed
	}
	r := newPresentationRecorder(path, time.Duration(seconds*float64(time.Second)))
	// Finish an opt-in capture without closing the window or reading pixels.
	ch := make(chan os.Signal, 1)
	signal.Notify(ch, syscall.SIGUSR1)
	go func() {
		defer signal.Stop(ch)
		select {
		case <-ch:
			r.flush()
		case <-r.done:
		}
	}()
	return r
}

func newPresentationRecorder(path string, duration time.Duration) *presentationRecorder {
	r := &presentationRecorder{started: time.Now(), path: path, duration: duration, done: make(chan struct{})}
	r.enabled.Store(true)
	r.mu.Lock()
	r.timer = time.AfterFunc(duration, func() { r.flush() })
	r.mu.Unlock()
	return r
}

func (r *presentationRecorder) add(sample presentationSample) {
	if !r.enabled.Load() {
		return
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if !r.enabled.Load() {
		return
	}
	if len(r.samples) == presentationTraceLimit {
		r.samples[r.dropped%presentationTraceLimit] = sample
		r.dropped++
		return
	}
	r.samples = append(r.samples, sample)
}

func (r *presentationRecorder) flush() {
	if !r.enabled.Swap(false) {
		return
	}
	defer close(r.done)
	r.mu.Lock()
	if r.timer != nil {
		r.timer.Stop()
	}
	// Keep recent interaction even when the app was idle for several minutes.
	if r.dropped > 0 {
		next := r.dropped % presentationTraceLimit
		ordered := make([]presentationSample, 0, len(r.samples))
		ordered = append(ordered, r.samples[next:]...)
		ordered = append(ordered, r.samples[:next]...)
		r.samples = ordered
	}
	report := struct {
		StartedUTC       string               `json:"started_utc"`
		RequestedSeconds float64              `json:"requested_seconds"`
		ElapsedSeconds   float64              `json:"elapsed_seconds"`
		Dropped          int                  `json:"dropped"`
		Samples          []presentationSample `json:"samples"`
	}{r.started.UTC().Format(time.RFC3339Nano), r.duration.Seconds(), time.Since(r.started).Seconds(), r.dropped, r.samples}
	r.samples = nil
	r.mu.Unlock()
	data, err := json.Marshal(report)
	if err == nil {
		err = os.WriteFile(r.path, append(data, '\n'), 0600)
	}
	if err != nil {
		fmt.Fprintf(os.Stderr, "fluidui: writing presentation profile: %v\n", err)
	}
}

func tracePresentation(stage string, window *Window) func() {
	r := presentationTrace
	if r == nil || !r.enabled.Load() {
		return func() {}
	}
	started := time.Now()
	sample := presentationSample{Stage: stage, StartNS: started.Sub(r.started).Nanoseconds()}
	if window != nil {
		sample.SyncSupported = window.platform.syncCounter != 0
		sample.SyncPending = window.platform.syncRequested.Load()
		sample.SyncValue = window.platform.syncValue.Load()
	}
	return func() {
		sample.DurationNS = time.Since(started).Nanoseconds()
		r.add(sample)
	}
}

func flushPresentationTrace() {
	if presentationTrace != nil {
		presentationTrace.flush()
	}
}

func TraceLayoutSize(logicalWidth, logicalHeight float64, pixelWidth, pixelHeight int) {
	r := presentationTrace
	if r == nil || !r.enabled.Load() {
		return
	}
	r.add(presentationSample{Stage: "layout-size", StartNS: time.Since(r.started).Nanoseconds(), Width: pixelWidth, Height: pixelHeight, LogicalWidth: logicalWidth, LogicalHeight: logicalHeight})
}

func TraceNativeFrameSync() func() {
	return tracePresentation("native-frame-sync", nil)
}

func tracePresentationSize(stage string, width, height, layoutHeight int) {
	r := presentationTrace
	if r == nil || !r.enabled.Load() {
		return
	}
	r.add(presentationSample{Stage: stage, StartNS: time.Since(r.started).Nanoseconds(), Width: width, Height: height, LayoutHeight: layoutHeight})
}

func traceEGLSurfaceSize(stage string, window *Window) {
	r := presentationTrace
	if r == nil || !r.enabled.Load() {
		return
	}
	egl := &_glfw.platformContext.egl
	var width, height int32
	if egl.QuerySurface != nil && egl.QuerySurface(egl.display, window.context.platform.egl.surface, 0x3057, &width) &&
		egl.QuerySurface(egl.display, window.context.platform.egl.surface, 0x3056, &height) {
		tracePresentationSize(stage, int(width), int(height), 0)
	}
}

func TraceDrawableSize(layoutWidth, layoutHeight, width, height int) {
	traceFrameExtent("drawable-size", layoutWidth, layoutHeight, width, height)
}

func TraceSkippedPresent(width, height, actualWidth, actualHeight int) {
	traceFrameExtent("skipped-present", width, height, actualWidth, actualHeight)
}

func traceFrameExtent(stage string, layoutWidth, layoutHeight, width, height int) {
	r := presentationTrace
	if r == nil || !r.enabled.Load() {
		return
	}
	r.add(presentationSample{Stage: stage, StartNS: time.Since(r.started).Nanoseconds(), Width: width, Height: height, LayoutWidth: layoutWidth, LayoutHeight: layoutHeight})
}
