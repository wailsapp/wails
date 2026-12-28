//go:build !ios && !android

package application

import (
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/wailsapp/wails/v3/pkg/events"
)

// mgrWait returns the next value from ch, failing the test if none arrives.
func mgrWait[T any](t *testing.T, ch <-chan T, what string) T {
	t.Helper()
	select {
	case v := <-ch:
		return v
	case <-time.After(10 * time.Second):
		t.Fatalf("timed out waiting for %s", what)
		panic("unreachable")
	}
}

// mgrEventually polls until ok reports true.
func mgrEventually(t *testing.T, what string, ok func() bool) {
	t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	for !ok() {
		if time.Now().After(deadline) {
			t.Fatalf("timed out waiting for %s", what)
		}
		time.Sleep(time.Millisecond)
	}
}

// mgrLog is a concurrency-safe ordered log.
type mgrLog struct {
	mu      sync.Mutex
	entries []string
}

func (l *mgrLog) add(entry string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.entries = append(l.entries, entry)
}

func (l *mgrLog) all() []string {
	l.mu.Lock()
	defer l.mu.Unlock()
	return slices.Clone(l.entries)
}

// mgrCaptureReports routes the application's errors and warnings into a log.
func mgrCaptureReports(h *harness) *mgrLog {
	log := &mgrLog{}
	h.app.options.ErrorHandler = func(err error) { log.add("error: " + err.Error()) }
	h.app.options.WarningHandler = func(msg string) { log.add("warning: " + msg) }
	return log
}

// mgrCallsWith returns the recorded calls that start with prefix.
func mgrCallsWith(calls []string, prefix string) []string {
	result := []string{}
	for _, call := range calls {
		if strings.HasPrefix(call, prefix) {
			result = append(result, call)
		}
	}
	return result
}

// mgrDrainWindowEvents empties the process-global window event queue, which
// nothing reads unless an application has been Run.
func mgrDrainWindowEvents() []uint {
	ids := []uint{}
	for {
		select {
		case event := <-windowEvents:
			ids = append(ids, event.EventID)
		default:
			return ids
		}
	}
}

// mgrPanics reports whether fn panicked.
func mgrPanics(fn func()) (panicked bool) {
	defer func() { panicked = recover() != nil }()
	fn()
	return false
}

func mgrEventName(id uint) string {
	if id == uint(events.Common.WindowClosing) {
		return "WindowClosing"
	}
	return "other"
}
