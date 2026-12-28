//go:build (windows && !server) || (darwin && !ios)

package wailsui

import (
	"github.com/wailsapp/wails/v3/internal/fluidui/gpu"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"math"
)

// desktopDrag uses native pointer capture/tracking while the private token stays
// inside this application. The same retained transport powers every panel type.
type desktopDrag struct {
	pressed          bool
	startX, startY   float64
	token            string
	target           *surface
	targetX, targetY float64
	accepted         bool
}

func (s *surface) dragPress(x, y float64) { s.drag = desktopDrag{pressed: true, startX: x, startY: y} }
func (s *surface) dragMotion(x, y, screenX, screenY float64) bool {
	d := &s.drag
	if !d.pressed {
		return false
	}
	callbacks := s.session.DragDrop
	if d.token == "" {
		if callbacks == nil || callbacks.Prepare == nil || math.Hypot(x-d.startX, y-d.startY) < 6 {
			return false
		}
		// Inside its window the drag is the workspace's own, with its card and its
		// live layout. The native drag takes over where the pointer leaves.
		if inside, _, _ := desktopDragTarget(screenX, screenY); inside == s {
			return false
		}
		if callbacks.CanLeave != nil && !callbacks.CanLeave(d.startX, d.startY) {
			return false
		}
		d.token = callbacks.Prepare(d.startX, d.startY)
		if d.token == "" {
			d.pressed = false
			return false
		}
		if retained, ok := s.session.Accessibility.(*fluidui.UI); ok {
			retained.CancelPointer()
		}
		s.enqueue(gpu.HostInput{Kind: "focus-lost"})
	}
	target, tx, ty := desktopDragTarget(screenX, screenY)
	if target != d.target {
		if d.target != nil {
			d.target.dragLeave()
		}
		d.target = target
	}
	d.targetX, d.targetY = tx, ty
	if target != nil {
		target.schedule.wake()
	}
	d.accepted = target != nil && !target.closed && target.session.DragDrop != nil && target.session.DragDrop.Over != nil && target.session.DragDrop.Over(d.token, tx, ty)
	// An outside drop detaches a panel; it is a valid move, not a forbidden drag.
	if d.accepted || target == nil {
		s.SetCursorShape(int(gpu.CursorShapeMove))
	} else {
		s.SetCursorShape(int(gpu.CursorShapeNotAllowed))
	}
	return true
}
func (s *surface) dragLeave() {
	defer s.schedule.wake()
	if s.closed {
		return
	}
	if d := s.session.DragDrop; d != nil && d.Leave != nil {
		d.Leave()
	}
}
func (s *surface) dragRelease(cancelled bool) bool {
	d := s.drag
	s.drag = desktopDrag{}
	if d.token == "" {
		return false
	}
	accepted := false
	if !cancelled && d.accepted && d.target != nil && !d.target.closed {
		if drop := d.target.session.DragDrop.Drop; drop != nil {
			accepted = drop(d.token, d.targetX, d.targetY)
		}
	}
	if d.target != nil {
		d.target.dragLeave()
	}
	if callbacks := s.session.DragDrop; callbacks != nil && callbacks.End != nil {
		callbacks.End(d.token, accepted, cancelled)
	}
	s.SetCursorShape(int(gpu.CursorShapeDefault))
	s.enqueue(gpu.HostInput{Kind: "focus-lost"})
	return true
}
