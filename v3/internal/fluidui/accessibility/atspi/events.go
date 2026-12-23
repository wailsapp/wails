package atspi

import (
	"errors"
	"strconv"
	"unicode/utf8"

	"github.com/godbus/dbus/v5"
)

func (a *Adapter) event(path dbus.ObjectPath, member, detail string, detail1 int32, value any) error {
	return a.conn.Emit(path, "org.a11y.atspi.Event.Object."+member, detail, detail1, int32(0), dbus.MakeVariant(value), map[string]dbus.Variant{})
}

func (a *Adapter) emitChanges(old, next map[dbus.ObjectPath]entry, order []dbus.ObjectPath) error {
	var result error
	var initialFocus []dbus.ObjectPath
	emit := func(err error) { result = errors.Join(result, err) }
	for path, previous := range old {
		current, exists := next[path]
		if path != rootPath && (!exists || previous.parent != current.parent || previous.index != current.index) {
			emit(a.event(previous.parent, "ChildrenChanged", "remove", previous.index, a.ref(path)))
		}
		if !exists {
			emit(a.event(path, "StateChanged", "defunct", 1, int32(0)))
			emit(a.conn.Emit(cachePath, cacheInterface+".RemoveAccessible", a.ref(path)))
		}
	}
	for _, path := range order {
		current := next[path]
		previous, existed := old[path]
		if !existed || capabilities(path, previous) != capabilities(path, current) {
			emit(a.conn.Emit(cachePath, cacheInterface+".AddAccessible", a.cacheItem(path, current)))
		}
		if path != rootPath && (!existed || previous.parent != current.parent || previous.index != current.index) {
			emit(a.event(current.parent, "ChildrenChanged", "add", current.index, a.ref(path)))
		}
		if !existed {
			if current.node.Focused && !current.node.Disabled {
				initialFocus = append(initialFocus, path)
			}
			continue
		}
		if previous.parent != current.parent {
			emit(a.event(path, "PropertyChange", "accessible-parent", 0, a.ref(current.parent)))
		}
		if previous.node.Name != current.node.Name {
			emit(a.event(path, "PropertyChange", "accessible-name", 0, current.node.Name))
		}
		if previous.node.Description != current.node.Description {
			emit(a.event(path, "PropertyChange", "accessible-description", 0, current.node.Description))
		}
		if previous.role != current.role {
			emit(a.event(path, "PropertyChange", "accessible-role", 0, current.role))
		}
		for _, attribute := range []struct {
			name          string
			before, after int
		}{
			{"setsize", previous.node.SetSize, current.node.SetSize},
			{"posinset", previous.node.PositionInSet, current.node.PositionInSet},
			{"level", previous.node.Level, current.node.Level},
		} {
			if attribute.before == attribute.after {
				continue
			}
			value := ""
			if attribute.after > 0 {
				value = strconv.Itoa(attribute.after)
			}
			emit(a.event(path, "AttributesChanged", attribute.name, 0, value))
		}
		if current.node.Range != nil && (previous.node.Range == nil || *previous.node.Range != *current.node.Range || previous.node.ValueText != current.node.ValueText) {
			emit(a.event(path, "PropertyChange", "accessible-value", 0, current.node.Range.Value))
		}

		if previous.node.Text != nil && current.node.Text != nil {
			aText, bText := previous.node.Text, current.node.Text
			if !aText.SameFormatting(*bText) {
				emit(a.event(path, "TextAttributesChanged", "", 0, int32(0)))
			}
			if aText.Value != bText.Value {
				if aText.Value != "" {
					emit(a.conn.Emit(path, "org.a11y.atspi.Event.Object.TextChanged", "delete", int32(0), int32(utf8.RuneCountInString(aText.Value)), dbus.MakeVariant(aText.Value), map[string]dbus.Variant{}))
				}
				if bText.Value != "" {
					emit(a.conn.Emit(path, "org.a11y.atspi.Event.Object.TextChanged", "insert", int32(0), int32(utf8.RuneCountInString(bText.Value)), dbus.MakeVariant(bText.Value), map[string]dbus.Variant{}))
				}
			}
			if aText.Caret != bText.Caret {
				emit(a.event(path, "TextCaretMoved", "", int32(bText.Caret), int32(0)))
			}
			if aText.Anchor != bText.Anchor || aText.Caret != bText.Caret {
				emit(a.event(path, "TextSelectionChanged", "", 0, int32(0)))
			}
		}
		emit(a.emitStateChanges(path, previous, current))
		if previous.node.Bounds != current.node.Bounds {
			bounds, err := (&component{a, path}).GetExtents(0)
			if err == nil {
				emit(a.event(path, "BoundsChanged", "", 0, bounds))
			}
		}
	}
	// A newly exposed subtree may already contain keyboard focus. Send the cue
	// after publishing its whole ancestry so readers can describe modal context.
	for _, path := range initialFocus {
		emit(a.event(path, "StateChanged", "focused", 1, int32(0)))
	}
	return result
}

func (a *Adapter) emitStateChanges(path dbus.ObjectPath, previous, current entry) error {
	before, after := entryStateBits(previous), entryStateBits(current)
	if before == after {
		return nil
	}
	var result error
	for bit, name := range stateNames {
		mask := uint32(1) << (bit % 32)
		if before[bit/32]&mask == after[bit/32]&mask {
			continue
		}
		var enabled int32
		if after[bit/32]&mask != 0 {
			enabled = 1
		}
		result = errors.Join(result, a.event(path, "StateChanged", name, enabled, int32(0)))
	}
	return result
}
