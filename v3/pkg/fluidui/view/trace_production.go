//go:build production

package view

import (
	"io/fs"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// A production build records nothing. These empty types and methods take the place
// of trace_dev.go, so the hooks compile away and viewtrace is not linked.

type (
	tracer    struct{}
	viewTrace struct{}
)

func newTracer() tracer { return tracer{} }

func (tracer) recording() bool { return false }

func newViewTrace(*Bindings, string) viewTrace { return viewTrace{} }

func (*viewTrace) loaded(*View, fs.FS, string)                 {}
func (*viewTrace) index(*View)                                 {}
func (*viewTrace) component(*View, wiredEvent, ComponentEvent) {}
func (*viewTrace) reload(*View, *reload, error)                {}

func (*viewTrace) describe(*View, fluidui.Event) (fluidui.EventName, bool) {
	return fluidui.EventName{}, false
}
