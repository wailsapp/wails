package fluidui

import (
	"fmt"
	"unicode/utf8"
)

// Validate checks detached text offsets and geometry before native adapters
// publish it. Protected snapshots are redacted by Clone before exposure.
func (t *AccessibilityTextSnapshot) Validate() error {
	if t == nil || t.Protected {
		return nil
	}
	if t.Content != nil && (t.Value != t.Content.value || len(t.Runs) != 0) {
		return fmt.Errorf("accessibility text content does not match its snapshot")
	}
	if t.Content == nil && !utf8.ValidString(t.Value) {
		return fmt.Errorf("accessibility text is not valid UTF-8")
	}
	length := t.Length()
	if t.Anchor < 0 || t.Anchor > length || t.Caret < 0 || t.Caret > length {
		return fmt.Errorf("accessibility selection is outside text")
	}
	for _, b := range t.Boxes {
		if b.Start < 0 || b.End < b.Start || b.End > length || !finite(b.Bounds.X) || !finite(b.Bounds.Y) || !finite(b.Bounds.W) || !finite(b.Bounds.H) || b.Bounds.W < 0 || b.Bounds.H < 0 {
			return fmt.Errorf("invalid accessibility text box")
		}
	}
	for _, r := range t.Runs {
		if r.Start < 0 || r.End < r.Start || r.End > length {
			return fmt.Errorf("accessibility style range is outside text")
		}
	}
	return nil
}

// Validate checks scroll metrics before they cross a native thread boundary.
func (s *AccessibilityScroll) Validate() error {
	if s == nil {
		return nil
	}
	for _, v := range []float64{s.X, s.Y, s.MaxX, s.MaxY, s.ViewWidth, s.ViewHeight} {
		if !finite(v) || v < 0 {
			return fmt.Errorf("invalid accessibility scroll metrics")
		}
	}
	if s.X > s.MaxX || s.Y > s.MaxY {
		return fmt.Errorf("accessibility scroll offset exceeds its limit")
	}
	return nil
}
