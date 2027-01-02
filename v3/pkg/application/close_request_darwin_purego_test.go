//go:build darwin && purego && !ios && !server

package application

import (
	"testing"

	"github.com/ebitengine/purego/objc"
)

// closeProbe is a window as far as windowIgnoresCloseRequest reads one. It
// needs no display.
type closeProbe struct {
	obj                   id
	visible, miniaturized bool
}

var closeProbes = map[uintptr]*closeProbe{}

func newCloseProbe(t *testing.T) *closeProbe {
	t.Helper()
	loadFrameworks()
	cls := class("WailsTestCloseProbeWindow")
	if cls.isNil() {
		probe := func(self objc.ID) *closeProbe { return closeProbes[uintptr(self)] }
		cls = registerDelegateClass("WailsTestCloseProbeWindow", "NSObject", nil, []objc.MethodDef{
			{Cmd: sel_("isVisible"), Fn: func(self objc.ID, cmd objc.SEL) bool { return probe(self).visible }},
			{Cmd: sel_("isMiniaturized"), Fn: func(self objc.ID, cmd objc.SEL) bool { return probe(self).miniaturized }},
		})
	}
	p := &closeProbe{obj: cls.send("new")}
	closeProbes[p.obj.ptr()] = p
	t.Cleanup(func() {
		delete(closeProbes, p.obj.ptr())
		p.obj.send("release")
	})
	return p
}

// TestWindowIgnoresCloseRequestPurego is the purego counterpart of
// TestWindowIgnoresCloseRequest (testdata/close_request/main.m).
func TestWindowIgnoresCloseRequestPurego(t *testing.T) {
	for _, tc := range []struct {
		name                  string
		visible, miniaturized bool
		want                  bool
	}{
		// Shown with Show(), or created hidden and ordered in without it.
		{name: "on screen", visible: true, want: false},
		{name: "minimised", miniaturized: true, want: false},
		// As Hide() leaves it (#4389).
		{name: "ordered out", want: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			window := newCloseProbe(t)
			window.visible, window.miniaturized = tc.visible, tc.miniaturized
			if got := windowIgnoresCloseRequest(window.obj); got != tc.want {
				t.Errorf("windowIgnoresCloseRequest = %v, want %v", got, tc.want)
			}
		})
	}
}
