//go:build windows && amd64

package windows

import (
	"fmt"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"runtime"
	"unsafe"
)

type notification struct {
	element         *element // owned COM reference until raise returns
	event, property uint32
	structure       bool
	before, after   fluidui.AccessibilityNode
}

func (n *nativeAdapter) changes(before, after *snapshot) []notification {
	var events []notification
	appendEvent := func(event notification) {
		event.element.addRef()
		events = append(events, event)
	}
	if !sameStructure(before, after) {
		appendEvent(notification{element: n.elements[0], structure: true})
	}
	layout := false
	for i := range after.order {
		now := after.order[i]
		id := now.ID
		old := before.node(id)
		if old.ID == 0 {
			continue
		}
		if old.Bounds != now.Bounds || old.VisibleBounds != now.VisibleBounds || old.Role != now.Role {
			layout = true
		}
		properties := []struct {
			id      uint32
			changed bool
		}{
			{30003, old.Role != now.Role},
			{30005, old.Name != now.Name},
			{30009, old.Disabled != now.Disabled || old.Actions != now.Actions},
			{30010, old.Disabled != now.Disabled},
			{30011, old.WidgetID != now.WidgetID},
			{30013, old.Description != now.Description},
			{30022, old.Offscreen != now.Offscreen},
			{30026, old.ValueText != now.ValueText || old.Busy != now.Busy},
			{30070, old.Expanded != now.Expanded},
			{30079, old.Selected != now.Selected},
			{30086, old.Checked != now.Checked || old.Pressed != now.Pressed},
			{30103, old.Invalid != now.Invalid},
			{30152, old.PositionInSet != now.PositionInSet},
			{30153, old.SetSize != now.SetSize},
			{30154, old.Level != now.Level},
			{30173, headingLevel(old) != headingLevel(now)},
		}
		for _, p := range properties {
			if p.changed {
				appendEvent(notification{element: n.elements[id], property: p.id, before: old, after: now})
			}
		}
		for _, pattern := range []struct{ pattern, property uint32 }{{10000, 30031}, {10015, 30041}, {10005, 30028}, {10003, 30033}, {10004, 30034}, {10017, 30035}} {
			if patternIndex(old, pattern.pattern) != patternIndex(now, pattern.pattern) {
				appendEvent(notification{element: n.elements[id], property: pattern.property, before: old, after: now})
			}
		}
		if old.Selected != now.Selected {
			event := uint32(20011)
			if now.Selected == fluidui.AccessibilityTrue {
				event = 20012
			}
			appendEvent(notification{element: n.elements[id], event: event})
		}
		if old.Text != nil && now.Text != nil {
			if old.Text.Value != now.Text.Value || !old.Text.SameFormatting(*now.Text) {
				appendEvent(notification{element: n.elements[id], event: 20015})
				if !now.Text.Multiline {
					appendEvent(notification{element: n.elements[id], property: 30045, before: old, after: now})
				}
			}
			if old.Text.Anchor != now.Text.Anchor || old.Text.Caret != now.Text.Caret {
				appendEvent(notification{element: n.elements[id], event: 20014})
			}
		}
		if old.Scroll != nil && now.Scroll != nil && *old.Scroll != *now.Scroll {
			for _, id := range []uint32{30053, 30054, 30055, 30056, 30057, 30058} {
				appendEvent(notification{element: n.elements[now.ID], property: id, before: old, after: now})
			}
		}
		if old.Range != nil && now.Range != nil {
			for _, p := range []struct {
				id       uint32
				old, now float64
			}{{30047, old.Range.Value, now.Range.Value}, {30049, old.Range.Min, now.Range.Min}, {30050, old.Range.Max, now.Range.Max}} {
				if p.old != p.now {
					appendEvent(notification{element: n.elements[id], property: p.id, before: old, after: now})
				}
			}
		}
	}
	if layout {
		appendEvent(notification{element: n.elements[0], event: 20008})
	}
	previousFocus, previousOK := before.focused()
	focus, focusOK := after.focused()
	if focusOK && (!previousOK || previousFocus != focus) && n.hasFocus() {
		appendEvent(notification{element: n.elements[focus], event: 20005})
	}
	return events
}

func (event notification) raise() {
	defer event.element.release()
	a := event.element.native.owner
	a.mu.Lock()
	active := !a.closed && event.element.active
	a.mu.Unlock()
	if !active {
		return
	}
	address := event.element.address(simpleInterface)
	switch {
	case event.structure:
		raiseStructure.Call(address, 2, 0, 0) // StructureChangeType_ChildrenInvalidated
	case event.event != 0:
		raiseEvent.Call(address, uintptr(event.event))
	case event.property != 0:
		old, oldHR := property(event.before, event.property)
		now, nowHR := property(event.after, event.property)
		if old.kind == 8 {
			defer freeString.Call(old.data[0])
		}
		if now.kind == 8 {
			defer freeString.Call(now.data[0])
		}
		if oldHR != sOK || nowHR != sOK {
			return
		}
		// Win64 passes these 24-byte values via 16-byte-aligned temporaries.
		oldMemory, oldPointer := alignedMemory(int(unsafe.Sizeof(old)))
		newMemory, newPointer := alignedMemory(int(unsafe.Sizeof(now)))
		*(*variant)(oldPointer), *(*variant)(newPointer) = old, now
		raiseProperty.Call(address, uintptr(event.property), uintptr(oldPointer), uintptr(newPointer))
		runtime.KeepAlive(oldMemory)
		runtime.KeepAlive(newMemory)
	}
}

// PublishAnnouncements raises UIA's native notification event independently of
// focus. Sequence cursors suppress repeats when the same frame is republished.
func (a *Adapter) PublishAnnouncements(notices []fluidui.AccessibilityAnnouncement) error {
	// Serialize check/raise/ack without holding the provider-query mutex across
	// a native call. COM clients can query providers while delivery is active.
	a.announcementPublication.Lock()
	defer a.announcementPublication.Unlock()
	if len(notices) == 0 {
		return nil
	}
	proc := uia.NewProc("UiaRaiseNotificationEvent")
	if err := proc.Find(); err != nil {
		// Windows versions before 1709 lack this optional API. Keep the semantic
		// tree usable; notifications require 1709 or later.
		return nil
	}
	for _, notice := range notices {
		a.mu.Lock()
		if a.closed {
			a.mu.Unlock()
			return ErrClosed
		}
		if notice.Text == "" || a.announced.Contains(notice) {
			a.mu.Unlock()
			continue
		}
		root := a.native.elements[0]
		root.addRef()
		a.mu.Unlock()
		text, hr := stringVariant(notice.Text)
		if hr != sOK {
			root.release()
			return fmt.Errorf("allocate UIA notification: %#x", hr)
		}
		activity, hr := stringVariant("fluidui.live")
		if hr != sOK {
			freeString.Call(text.data[0])
			root.release()
			return fmt.Errorf("allocate UIA activity: %#x", hr)
		}
		processing := uintptr(2) // All, preserving ordering for polite messages.
		if notice.Assertive {
			processing = 0
		} // ImportantAll
		result, _, _ := proc.Call(root.address(simpleInterface), 4, processing, text.data[0], activity.data[0])
		freeString.Call(text.data[0])
		freeString.Call(activity.data[0])
		root.release()
		if int32(result) < 0 {
			return fmt.Errorf("UIA notification: %#x", result)
		}
		a.mu.Lock()
		a.announced.Acknowledge(notice)
		a.mu.Unlock()
	}
	return nil
}
