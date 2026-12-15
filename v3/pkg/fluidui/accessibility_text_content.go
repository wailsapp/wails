package fluidui

import (
	"iter"
	"maps"
	"reflect"
	"unicode/utf8"
)

// AccessibilityTextContent is an immutable committed document payload. Editors
// may cache it across selection/layout updates. Native snapshots share it safely
// without copying a large document's formatting on every frame.
type AccessibilityTextContent struct {
	value  string
	length int
	runs   []AccessibilityTextRun
}

func NewAccessibilityTextContent(value string, runs []AccessibilityTextRun) (*AccessibilityTextContent, error) {
	snapshot := AccessibilityTextSnapshot{Value: value, Runs: runs}
	if err := snapshot.Validate(); err != nil {
		return nil, err
	}
	copy := snapshot.Clone()
	return &AccessibilityTextContent{value: value, length: utf8.RuneCountInString(value), runs: copy.Runs}, nil
}
func (c *AccessibilityTextContent) Value() string {
	if c == nil {
		return ""
	}
	return c.value
}

// AccessibilityTextStyle exposes a formatting range without exposing mutable
// storage. Attributes returns a detached map only when a consumer requests it.
type AccessibilityTextStyle struct {
	Start, End int
	attributes map[string]string
}

func (s AccessibilityTextStyle) Attribute(name string) string  { return s.attributes[name] }
func (s AccessibilityTextStyle) Attributes() map[string]string { return maps.Clone(s.attributes) }
func (t AccessibilityTextSnapshot) Styles() iter.Seq[AccessibilityTextStyle] {
	return func(yield func(AccessibilityTextStyle) bool) {
		if t.Protected {
			return
		}
		runs := t.Runs
		if t.Content != nil {
			runs = t.Content.runs
		}
		for _, r := range runs {
			if !yield(AccessibilityTextStyle{Start: r.Start, End: r.End, attributes: r.Attributes}) {
				return
			}
		}
	}
}
func (t AccessibilityTextSnapshot) Length() int {
	if t.Protected {
		return 0
	}
	if t.Content != nil && t.Value == t.Content.value {
		return t.Content.length
	}
	return utf8.RuneCountInString(t.Value)
}

// SameFormatting compares style payloads without copying immutable documents.
func (t AccessibilityTextSnapshot) SameFormatting(other AccessibilityTextSnapshot) bool {
	if t.Content != nil || other.Content != nil {
		return t.Content == other.Content
	}
	return reflect.DeepEqual(t.Runs, other.Runs)
}
