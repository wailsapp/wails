//go:build linux && (cgo || purego || fluidui) && !gtk3 && !android && !server

package wailsui

import (
	"github.com/wailsapp/wails/v3/internal/fluidui/gpu"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// dragPrepare returns the token of what a press at this point would drag, or "" for
// nothing.
func (s *surface) dragPrepare(x, y float64) string {
	defer s.schedule.wake()
	d := s.session.DragDrop
	if s.closing || d == nil || d.Prepare == nil {
		return ""
	}
	token := d.Prepare(x, y)
	if token == "" {
		return ""
	}
	// Native DnD consumes the pointer release. Cancel the retained gesture so
	// it cannot later deliver a second drop or remain captured indefinitely.
	if retained, ok := s.session.Accessibility.(*fluidui.UI); ok {
		retained.CancelPointer()
	}
	s.input = append(s.input, gpu.HostInput{Kind: "focus-lost"})
	return token
}

func (s *surface) dragOver(token string, x, y float64) bool {
	defer s.schedule.wake()
	d := s.session.DragDrop
	return !s.closing && d != nil && d.Over != nil && d.Over(token, x, y)
}

// dragBegin returns the label of a drag that is starting. The input method has just
// been reset, but its signals are ignored while a drag lasts, so what it had not
// committed is dropped here. Left as it was, Space and character keys would not
// reach the UI until another composition ended.
func (s *surface) dragBegin(token string) string {
	if s.composing {
		s.preedit("", 0)
	}
	label := "Move tab"
	if d := s.session.DragDrop; !s.closing && d != nil && d.Label != nil {
		label = d.Label(token)
	}
	return label
}

func (s *surface) dragLeave() {
	defer s.schedule.wake()
	if d := s.session.DragDrop; !s.closing && d != nil && d.Leave != nil {
		d.Leave()
	}
}

func (s *surface) dragDrop(token string, x, y float64) bool {
	defer s.schedule.wake()
	d := s.session.DragDrop
	return !s.closing && d != nil && d.Drop != nil && d.Drop(token, x, y)
}

func (s *surface) dragEnd(token string, dropped, cancelled bool) {
	defer s.schedule.wake()
	if d := s.session.DragDrop; !s.closing && d != nil && d.End != nil {
		d.End(token, dropped, cancelled)
	}
}

func (s *surface) filesDropped(paths []string, x, y float64) {
	defer s.schedule.wake()
	if s.closing || s.session.DropFiles == nil {
		return
	}
	s.session.DropFiles(paths, x, y)
}

func (s *surface) windowFrameless() bool {
	c := s.session.WindowChrome
	return !s.closing && c != nil && c.Frameless != nil && c.Frameless()
}

func (s *surface) windowDrag(x, y float64) bool {
	c := s.session.WindowChrome
	return !s.closing && c != nil && c.Drag != nil && c.Drag(x, y)
}

// windowGesture lets go of a press the window manager is about to take over.
func (s *surface) windowGesture() {
	if retained, ok := s.session.Accessibility.(*fluidui.UI); ok {
		retained.CancelPointer()
	}
	s.input = append(s.input, gpu.HostInput{Kind: "focus-lost"})
}
