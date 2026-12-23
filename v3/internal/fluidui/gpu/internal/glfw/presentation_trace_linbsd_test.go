//go:build (freebsd || linux || netbsd) && !android

package glfw

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestPresentationRecorderBoundsAndFlush(t *testing.T) {
	path := filepath.Join(t.TempDir(), "presentation.json")
	r := newPresentationRecorder(path, time.Hour)
	defer r.flush()
	for range presentationTraceLimit + 3 {
		r.add(presentationSample{Stage: "glx-swap", SyncPending: true, SyncValue: 42})
	}
	r.flush()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var report struct {
		Dropped int                  `json:"dropped"`
		Samples []presentationSample `json:"samples"`
	}
	if err := json.Unmarshal(data, &report); err != nil {
		t.Fatal(err)
	}
	if report.Dropped != 3 || len(report.Samples) != presentationTraceLimit || report.Samples[0].SyncValue != 42 {
		t.Fatalf("incorrect bounded report: dropped=%d samples=%d", report.Dropped, len(report.Samples))
	}
	r.add(presentationSample{Stage: "late"})
	r.flush()
	after, err := os.ReadFile(path)
	if err != nil || string(data) != string(after) {
		t.Fatalf("late data changed finalized report: %v", err)
	}
}

func TestPresentationTraceDoesNotAcknowledgeRequest(t *testing.T) {
	previous := presentationTrace
	r := newPresentationRecorder(filepath.Join(t.TempDir(), "trace.json"), time.Hour)
	presentationTrace = r
	defer func() { r.flush(); presentationTrace = previous }()
	var window Window
	window.platform.syncCounter = 7
	window.platform.syncRequested.Store(true)
	window.platform.syncValue.Store(53)
	tracePresentation("sync-request", &window)()
	if !window.platform.syncRequested.Load() || window.platform.syncValue.Load() != 53 {
		t.Fatal("trace changed request state")
	}
	if len(r.samples) != 1 || !r.samples[0].SyncPending || !r.samples[0].SyncSupported || r.samples[0].SyncValue != 53 {
		t.Fatalf("request metadata missing: %+v", r.samples)
	}
}

func TestPresentationGeometryAndCaptureCompletion(t *testing.T) {
	previousTrace, previousEGL := presentationTrace, _glfw.platformContext.egl
	r := newPresentationRecorder(filepath.Join(t.TempDir(), "geometry.json"), time.Hour)
	presentationTrace = r
	defer func() { r.flush(); presentationTrace = previousTrace; _glfw.platformContext.egl = previousEGL }()
	queries := 0
	_glfw.platformContext.egl.QuerySurface = func(display, surface uintptr, attribute int32, value *int32) bool {
		queries++
		if attribute == 0x3057 {
			*value = 640
		} else {
			*value = 480
		}
		return true
	}
	TraceDrawableSize(700, 500, 640, 480)
	TraceSkippedPresent(700, 500, 640, 480)
	traceEGLSurfaceSize("egl-before-swap", &Window{})
	if len(r.samples) != 3 || r.samples[0].LayoutWidth != 700 || r.samples[0].LayoutHeight != 500 || r.samples[0].Height != 480 || r.samples[1].Stage != "skipped-present" || r.samples[1].LayoutWidth != 700 || r.samples[1].Width != 640 || r.samples[2].Width != 640 || r.samples[2].Height != 480 {
		t.Fatalf("geometry lost: %+v", r.samples)
	}
	r.flush()
	select {
	case <-r.done:
	default:
		t.Fatal("capture completion was not signaled")
	}
	traceEGLSurfaceSize("late", &Window{})
	if queries != 2 {
		t.Fatalf("disabled trace queried EGL: %d", queries)
	}
}

func TestPresentationRecorderRetainsRecentInteraction(t *testing.T) {
	path := filepath.Join(t.TempDir(), "recent.json")
	r := newPresentationRecorder(path, time.Hour)
	defer r.flush()
	for i := range presentationTraceLimit + 17 {
		r.add(presentationSample{Stage: "frame", StartNS: int64(i)})
	}
	r.add(presentationSample{Stage: "configure", Width: 800, Height: 600})
	r.flush()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var report struct {
		Dropped int                  `json:"dropped"`
		Samples []presentationSample `json:"samples"`
	}
	if err := json.Unmarshal(data, &report); err != nil {
		t.Fatal(err)
	}
	if report.Dropped != 18 || len(report.Samples) != presentationTraceLimit || report.Samples[0].StartNS != 18 || report.Samples[len(report.Samples)-1].Stage != "configure" {
		t.Fatalf("recent resize lost after idle: overwritten=%d count=%d first=%+v last=%+v", report.Dropped, len(report.Samples), report.Samples[0], report.Samples[len(report.Samples)-1])
	}
}
