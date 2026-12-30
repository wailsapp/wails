package gpudraw

import (
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"testing"
)

type deferredScopeWrapper struct{ *Backend }

func (*deferredScopeWrapper) Clip(fluidui.Rect, float64, func()) {}

type noncomparableScopeWrapper struct {
	*Backend
	values []int
}

func (noncomparableScopeWrapper) Clip(fluidui.Rect, float64, func()) {}
func TestDrawingScopeCapabilityStaysWithExactBackend(t *testing.T) {
	backend := &Backend{}
	if !backend.SynchronousDrawingScopes(backend) {
		t.Fatal("stock backend declined itself")
	}
	wrapped := &deferredScopeWrapper{backend}
	if wrapped.SynchronousDrawingScopes(wrapped) {
		t.Fatal("promoted scope capability accepted a wrapper")
	}
	value := noncomparableScopeWrapper{Backend: backend, values: []int{1}}
	if value.SynchronousDrawingScopes(value) {
		t.Fatal("promoted capability accepted a noncomparable wrapper")
	}
}
