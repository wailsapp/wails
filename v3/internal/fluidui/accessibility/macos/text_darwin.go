//go:build darwin && !ios

package macos

import (
	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"unicode/utf16"
	"unsafe"
)

type textRange struct{ Location, Length uintptr }

func enqueueCommand(e *element, command fluidui.AccessibilityRequest) bool {
	if !e.alive.Load() || e.owner.closed.Load() {
		return false
	}
	state := e.state.Load()
	if state == nil || state.actions&command.Action == 0 {
		return false
	}
	command.ID = e.id
	select {
	case e.owner.pending <- request{id: e.id, action: command.Action, command: &command, alive: &e.alive}:
		e.owner.wakePending()
		return true
	default:
		return false
	}
}
func nativeText(self objc.ID) *fluidui.AccessibilityTextSnapshot {
	e := lookupElement(self)
	if e == nil || e.owner.closed.Load() {
		return nil
	}
	state := e.state.Load()
	if state == nil || state.node.Text == nil || state.node.Text.Protected {
		return nil
	}
	return state.node.Text
}
func utf16Offset(text string, index int) uintptr {
	r := []rune(text)
	return uintptr(len(utf16.Encode(r[:min(max(index, 0), len(r))])))
}
func runeOffset(text string, index uintptr) (int, bool) {
	offset := uintptr(0)
	for i, r := range []rune(text) {
		if offset == index {
			return i, true
		}
		offset++
		if r > 0xffff {
			offset++
		}
		if offset > index {
			return 0, false
		}
	}
	return len([]rune(text)), offset == index
}
func nativeRange(t *fluidui.AccessibilityTextSnapshot) textRange {
	a, b := utf16Offset(t.Value, min(t.Anchor, t.Caret)), utf16Offset(t.Value, max(t.Anchor, t.Caret))
	return textRange{a, b - a}
}
func stringValue(value objc.ID) string {
	if value == 0 || !objc.Send[bool](value, sel("isKindOfClass:"), objc.GetClass("NSString")) {
		return ""
	}
	pointer := objc.Send[uintptr](value, sel("UTF8String"))
	if pointer == 0 {
		return ""
	}
	length := objc.Send[uintptr](value, sel("lengthOfBytesUsingEncoding:"), uintptr(4))
	return string(unsafe.Slice((*byte)(unsafe.Pointer(pointer)), length))
}
func textMethods() []objc.MethodDef {
	return []objc.MethodDef{
		{Cmd: sel("setAccessibilityValue:"), Fn: func(self objc.ID, _ objc.SEL, value objc.ID) {
			e := lookupElement(self)
			if e == nil {
				return
			}
			state := e.state.Load()
			if state == nil {
				return
			}
			if state.node.Text != nil {
				if value != 0 && objc.Send[bool](value, sel("isKindOfClass:"), objc.GetClass("NSString")) {
					enqueueCommand(e, fluidui.AccessibilityRequest{Action: fluidui.AccessibilitySetText, Text: stringValue(value)})
				}
			} else if state.node.Range != nil && value != 0 && objc.Send[bool](value, sel("respondsToSelector:"), sel("doubleValue")) {
				enqueueCommand(e, fluidui.AccessibilityRequest{Action: fluidui.AccessibilitySetValue, Value: objc.Send[float64](value, sel("doubleValue"))})
			}
		}},
		{Cmd: sel("setAccessibilityExpanded:"), Fn: func(self objc.ID, _ objc.SEL, expanded bool) {
			if e := lookupElement(self); e != nil {
				action := fluidui.AccessibilityCollapse
				if expanded {
					action = fluidui.AccessibilityExpand
				}
				enqueueCommand(e, fluidui.AccessibilityRequest{Action: action})
			}
		}},
		{Cmd: sel("setAccessibilitySelected:"), Fn: func(self objc.ID, _ objc.SEL, selected bool) {
			if e := lookupElement(self); e != nil && selected {
				enqueueCommand(e, fluidui.AccessibilityRequest{Action: fluidui.AccessibilitySelect})
			}
		}},
		{Cmd: sel("accessibilityNumberOfCharacters"), Fn: func(self objc.ID, _ objc.SEL) uintptr {
			if t := nativeText(self); t != nil {
				return utf16Offset(t.Value, len([]rune(t.Value)))
			}
			return 0
		}},
		{Cmd: sel("accessibilitySelectedTextRange"), Fn: func(self objc.ID, _ objc.SEL) textRange {
			if t := nativeText(self); t != nil {
				return nativeRange(t)
			}
			return textRange{}
		}},
		{Cmd: sel("accessibilityVisibleCharacterRange"), Fn: func(self objc.ID, _ objc.SEL) textRange {
			t := nativeText(self)
			e := lookupElement(self)
			if t == nil || e == nil {
				return textRange{}
			}
			visible := e.state.Load().node.VisibleBounds
			start, end := -1, 0
			for _, b := range t.Boxes {
				if b.Bounds.X+b.Bounds.W > visible.X && b.Bounds.X < visible.X+visible.W && b.Bounds.Y+b.Bounds.H > visible.Y && b.Bounds.Y < visible.Y+visible.H {
					if start < 0 {
						start = b.Start
					}
					end = b.End
				}
			}
			if start < 0 {
				return textRange{}
			}
			a, b := utf16Offset(t.Value, start), utf16Offset(t.Value, end)
			return textRange{a, b - a}
		}},
		{Cmd: sel("accessibilitySelectedText"), Fn: func(self objc.ID, _ objc.SEL) objc.ID {
			if t := nativeText(self); t != nil {
				r := []rune(t.Value)
				return nsString(string(r[min(t.Anchor, t.Caret):max(t.Anchor, t.Caret)]))
			}
			return nsString("")
		}},
		{Cmd: sel("setAccessibilitySelectedTextRange:"), Fn: func(self objc.ID, _ objc.SEL, r textRange) {
			t := nativeText(self)
			e := lookupElement(self)
			if t == nil || e == nil || r.Location+r.Length < r.Location {
				return
			}
			start, ok := runeOffset(t.Value, r.Location)
			end, ok2 := runeOffset(t.Value, r.Location+r.Length)
			if ok && ok2 {
				enqueueCommand(e, fluidui.AccessibilityRequest{Action: fluidui.AccessibilitySetSelection, Start: start, End: end})
			}
		}},
		{Cmd: sel("setAccessibilitySelectedText:"), Fn: func(self objc.ID, _ objc.SEL, value objc.ID) {
			t := nativeText(self)
			e := lookupElement(self)
			if t != nil && e != nil && value != 0 && objc.Send[bool](value, sel("isKindOfClass:"), objc.GetClass("NSString")) {
				enqueueCommand(e, fluidui.AccessibilityRequest{Action: fluidui.AccessibilityReplaceText, Start: min(t.Anchor, t.Caret), End: max(t.Anchor, t.Caret), Text: stringValue(value)})
			}
		}},
		{Cmd: sel("accessibilityStringForRange:"), Fn: func(self objc.ID, _ objc.SEL, r textRange) objc.ID {
			t := nativeText(self)
			if t == nil || r.Location+r.Length < r.Location {
				return 0
			}
			start, ok := runeOffset(t.Value, r.Location)
			end, ok2 := runeOffset(t.Value, r.Location+r.Length)
			if !ok || !ok2 {
				return 0
			}
			return nsString(string([]rune(t.Value)[start:end]))
		}},
		{Cmd: sel("accessibilityLineForIndex:"), Fn: func(self objc.ID, _ objc.SEL, index uintptr) uintptr {
			t := nativeText(self)
			if t == nil {
				return 0
			}
			offset, ok := runeOffset(t.Value, index)
			if !ok {
				return 0
			}
			line := uintptr(0)
			for _, r := range []rune(t.Value)[:offset] {
				if r == '\n' {
					line++
				}
			}
			return line
		}},
		{Cmd: sel("accessibilityRangeForLine:"), Fn: func(self objc.ID, _ objc.SEL, line uintptr) textRange {
			t := nativeText(self)
			if t == nil {
				return textRange{}
			}
			start, end := 0, 0
			current := uintptr(0)
			r := []rune(t.Value)
			for end < len(r) {
				end++
				if r[end-1] == '\n' {
					if current == line {
						break
					}
					current++
					start = end
				}
			}
			if current != line {
				return textRange{Location: ^uintptr(0)}
			}
			a, b := utf16Offset(t.Value, start), utf16Offset(t.Value, end)
			return textRange{a, b - a}
		}},
	}
}

func (a *Adapter) PublishAnnouncements(notices []fluidui.AccessibilityAnnouncement) error {
	if !mainThread() {
		return ErrMainThread
	}
	if a.closed.Load() {
		return ErrClosed
	}
	handle, err := purego.Dlopen("/System/Library/Frameworks/AppKit.framework/AppKit", purego.RTLD_LAZY|purego.RTLD_GLOBAL)
	if err != nil {
		return err
	}
	defer purego.Dlclose(handle)
	announcementSymbol, err := purego.Dlsym(handle, "NSAccessibilityAnnouncementKey")
	if err != nil {
		return err
	}
	prioritySymbol, err := purego.Dlsym(handle, "NSAccessibilityPriorityKey")
	if err != nil {
		return err
	}
	announcementKey := *(*objc.ID)(unsafe.Pointer(announcementSymbol))
	priorityKey := *(*objc.ID)(unsafe.Pointer(prioritySymbol))
	var post func(objc.ID, objc.ID, objc.ID)
	purego.RegisterLibFunc(&post, handle, "NSAccessibilityPostNotificationWithUserInfo")
	// AppKit requires announcement requests on the application element. A
	// content-view notification can be silently ignored by VoiceOver.
	application := objc.Send[objc.ID](objc.ID(objc.GetClass("NSApplication")), sel("sharedApplication"))
	for _, notice := range notices {
		if a.announced.Contains(notice) {
			continue
		}
		info := objc.Send[objc.ID](objc.ID(objc.GetClass("NSMutableDictionary")), sel("dictionary"))
		objc.Send[struct{}](info, sel("setObject:forKey:"), nsString(notice.Text), announcementKey)
		priority := 50.
		if notice.Assertive {
			priority = 90
		}
		objc.Send[struct{}](info, sel("setObject:forKey:"), number(priority), priorityKey)
		post(application, nsString("AXAnnouncementRequested"), info)
		a.announced.Acknowledge(notice)
	}
	return nil
}
