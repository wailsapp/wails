package atspi

import (
	"math"
	"unicode"
	"unicode/utf8"

	"github.com/godbus/dbus/v5"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// The D-Bus signatures follow at-spi2-core/xml/{Text,EditableText}.xml.
type textObject struct {
	a    *Adapter
	path dbus.ObjectPath
}
type editableTextObject struct {
	a    *Adapter
	path dbus.ObjectPath
}

func (o *textObject) snapshot() (entry, *dbus.Error) {
	o.a.mu.RLock()
	defer o.a.mu.RUnlock()
	e, err := o.a.lookup(o.path)
	if err != nil {
		return e, err
	}
	if e.node.Text == nil {
		return e, unsupported()
	}
	return e, nil
}

func (a *Adapter) enqueueRequest(path dbus.ObjectPath, command fluidui.AccessibilityRequest) (accepted bool, failure *dbus.Error) {
	defer func() {
		if accepted {
			a.wakePending()
		}
	}()
	a.mu.RLock()
	defer a.mu.RUnlock()
	e, err := a.lookup(path)
	if err != nil {
		return false, err
	}
	if e.node.Disabled || e.node.Actions&command.Action == 0 {
		return false, nil
	}
	command.ID = e.node.ID
	select {
	case a.pending <- request{id: e.node.ID, action: command.Action, presence: e.presence, command: &command}:
		return true, nil
	default:
		return false, nil
	}
}

func (o *textObject) GetText(start, end int32) (string, *dbus.Error) {
	e, err := o.snapshot()
	if err != nil {
		return "", err
	}
	runes := []rune(e.node.Text.Value)
	if end == -1 {
		end = int32(len(runes))
	}
	if start < 0 || end < start || int(end) > len(runes) {
		return "", invalidArgument()
	}
	return string(runes[start:end]), nil
}
func (o *textObject) GetCharacterAtOffset(offset int32) (int32, *dbus.Error) {
	s, err := o.GetText(offset, offset+1)
	if err != nil {
		return 0, err
	}
	return int32([]rune(s)[0]), nil
}
func (o *textObject) GetStringAtOffset(offset int32, granularity uint32) (string, int32, int32, *dbus.Error) {
	e, err := o.snapshot()
	if err != nil {
		return "", 0, 0, err
	}
	t := []rune(e.node.Text.Value)
	if offset < 0 || int(offset) > len(t) || granularity > 4 {
		return "", 0, 0, invalidArgument()
	}
	start, end := int(offset), int(offset)
	if start == len(t) {
		return "", offset, offset, nil
	}
	switch granularity {
	case 0:
		end++
	case 1:
		for start > 0 && !unicode.IsSpace(t[start-1]) {
			start--
		}
		for end < len(t) && !unicode.IsSpace(t[end]) {
			end++
		}
		for end < len(t) && unicode.IsSpace(t[end]) {
			end++
		}
	case 2:
		boundary := func(r rune) bool { return r == '.' || r == '!' || r == '?' || r == '\n' }
		for start > 0 && !boundary(t[start-1]) {
			start--
		}
		for end < len(t) {
			end++
			if boundary(t[end-1]) {
				break
			}
		}
	default:
		for start > 0 && t[start-1] != '\n' {
			start--
		}
		for end < len(t) {
			end++
			if t[end-1] == '\n' {
				break
			}
		}
		if granularity == 3 {
			for _, box := range e.node.Text.Boxes {
				if box.Start == int(offset) {
					start, end = box.Start, box.End
					for _, b := range e.node.Text.Boxes {
						if b.Bounds.Y == box.Bounds.Y {
							start = min(start, b.Start)
							end = max(end, b.End)
						}
					}
					break
				}
			}
		}
	}
	return string(t[start:end]), int32(start), int32(end), nil
}
func (o *textObject) GetNSelections() (int32, *dbus.Error) {
	e, err := o.snapshot()
	if err != nil {
		return 0, err
	}
	if e.node.Text.Anchor != e.node.Text.Caret {
		return 1, nil
	}
	return 0, nil
}
func (o *textObject) GetSelection(index int32) (int32, int32, *dbus.Error) {
	e, err := o.snapshot()
	if err != nil {
		return 0, 0, err
	}
	t := e.node.Text
	if index != 0 || t.Anchor == t.Caret {
		return 0, 0, invalidArgument()
	}
	return int32(min(t.Anchor, t.Caret)), int32(max(t.Anchor, t.Caret)), nil
}
func (o *textObject) SetCaretOffset(offset int32) (bool, *dbus.Error) {
	return o.SetSelection(0, offset, offset)
}
func (o *textObject) AddSelection(start, end int32) (bool, *dbus.Error) {
	return o.SetSelection(0, start, end)
}
func (o *textObject) SetSelection(index, start, end int32) (bool, *dbus.Error) {
	if index != 0 || start < 0 || end < 0 {
		return false, invalidArgument()
	}
	e, err := o.snapshot()
	if err != nil {
		return false, err
	}
	n := e.node.Text.Length()
	if int(start) > n || int(end) > n {
		return false, invalidArgument()
	}
	return o.a.enqueueRequest(o.path, fluidui.AccessibilityRequest{Action: fluidui.AccessibilitySetSelection, Start: int(start), End: int(end)})
}
func (o *textObject) RemoveSelection(index int32) (bool, *dbus.Error) {
	e, err := o.snapshot()
	if err != nil {
		return false, err
	}
	return o.SetSelection(index, int32(e.node.Text.Caret), int32(e.node.Text.Caret))
}
func (o *textObject) GetAttributeRun(offset int32, defaults bool) (map[string]string, int32, int32, *dbus.Error) {
	e, err := o.snapshot()
	if err != nil {
		return nil, 0, 0, err
	}
	t := e.node.Text
	n := t.Length()
	if offset < 0 || int(offset) > n {
		return nil, 0, 0, invalidArgument()
	}
	attrs := map[string]string{}
	start, end := 0, n
	for run := range t.Styles() {
		if run.Start <= int(offset) && int(offset) < run.End {
			start = max(start, run.Start)
			end = min(end, run.End)
			for k, v := range run.Attributes() {
				attrs[k] = v
			}
		} else if run.End <= int(offset) {
			start = max(start, run.End)
		} else {
			end = min(end, run.Start)
		}
	}
	return attrs, int32(start), int32(end), nil
}
func (o *textObject) GetAttributes(offset int32) (map[string]string, int32, int32, *dbus.Error) {
	return o.GetAttributeRun(offset, false)
}
func (o *textObject) GetAttributeValue(offset int32, name string) (string, *dbus.Error) {
	a, _, _, e := o.GetAttributeRun(offset, true)
	return a[name], e
}
func (o *textObject) GetDefaultAttributes() (map[string]string, *dbus.Error) {
	_, e := o.snapshot()
	return map[string]string{}, e
}
func (o *textObject) GetDefaultAttributeSet() (map[string]string, *dbus.Error) {
	return o.GetDefaultAttributes()
}
func (o *textObject) GetRangeExtents(start, end int32, coord uint32) (rectangle, *dbus.Error) {
	o.a.mu.RLock()
	defer o.a.mu.RUnlock()
	e, err := o.a.lookup(o.path)
	if err != nil {
		return rectangle{}, err
	}
	if e.node.Text == nil {
		return rectangle{}, unsupported()
	}
	t := e.node.Text
	if start < 0 || end < start || int(end) > t.Length() {
		return rectangle{}, invalidArgument()
	}
	var bounds fluidui.Rect
	found := false
	for _, b := range t.Boxes {
		if b.End > int(start) && b.Start < int(end) || start == end && b.Start == int(start) {
			if !found {
				bounds = b.Bounds
				found = true
			} else {
				x, y := min(bounds.X, b.Bounds.X), min(bounds.Y, b.Bounds.Y)
				bounds = fluidui.Rect{X: x, Y: y, W: max(bounds.X+bounds.W, b.Bounds.X+b.Bounds.W) - x, H: max(bounds.Y+bounds.H, b.Bounds.Y+b.Bounds.H) - y}
			}
		}
	}
	if !found {
		return rectangle{}, unsupported()
	}
	return (&component{o.a, o.path}).extents(e, bounds, coord)
}
func (o *textObject) GetCharacterExtents(offset int32, coord uint32) (int32, int32, int32, int32, *dbus.Error) {
	r, e := o.GetRangeExtents(offset, offset+1, coord)
	return r.X, r.Y, r.Width, r.Height, e
}
func (o *textObject) GetOffsetAtPoint(x, y int32, coord uint32) (int32, *dbus.Error) {
	o.a.mu.RLock()
	defer o.a.mu.RUnlock()
	e, err := o.a.lookup(o.path)
	if err != nil {
		return -1, err
	}
	if e.node.Text == nil {
		return -1, unsupported()
	}
	best := math.Inf(1)
	offset := int32(-1)
	for _, b := range e.node.Text.Boxes {
		r, err := (&component{o.a, o.path}).extents(e, b.Bounds, coord)
		if err != nil {
			return -1, err
		}
		dx, dy := math.Max(0, math.Max(float64(r.X-x), float64(x-r.X-r.Width))), math.Max(0, math.Max(float64(r.Y-y), float64(y-r.Y-r.Height)))
		d := dx*dx + dy*dy
		if d < best {
			best = d
			offset = int32(b.Start)
		}
	}
	return offset, nil
}
func (o *editableTextObject) SetTextContents(value string) (bool, *dbus.Error) {
	return o.a.enqueueRequest(o.path, fluidui.AccessibilityRequest{Action: fluidui.AccessibilitySetText, Text: value})
}
func (o *editableTextObject) InsertText(at int32, value string, length int32) (bool, *dbus.Error) {
	if at < 0 || length < 0 {
		return false, invalidArgument()
	}
	if int(length) < len(value) {
		value = value[:length]
		if !utf8.ValidString(value) {
			return false, invalidArgument()
		}
	}
	return o.a.enqueueRequest(o.path, fluidui.AccessibilityRequest{Action: fluidui.AccessibilityReplaceText, Start: int(at), End: int(at), Text: value})
}
func (o *editableTextObject) DeleteText(start, end int32) (bool, *dbus.Error) {
	if start < 0 || end < start {
		return false, invalidArgument()
	}
	return o.a.enqueueRequest(o.path, fluidui.AccessibilityRequest{Action: fluidui.AccessibilityReplaceText, Start: int(start), End: int(end)})
}

func (a *Adapter) PublishAnnouncements(items []fluidui.AccessibilityAnnouncement) error {
	a.publication.Lock()
	defer a.publication.Unlock()
	a.mu.RLock()
	closed := a.closed
	a.mu.RUnlock()
	if closed {
		return ErrClosed
	}
	for _, item := range items {
		if a.announced.Contains(item) {
			continue
		}
		polite := int32(1)
		if item.Assertive {
			polite = 2
		}
		if err := a.event(windowPath, "Announcement", "", polite, item.Text); err != nil {
			return err
		}
		a.announced.Acknowledge(item)
	}
	return nil
}
