package fluidui

import (
	"math"
	"sort"
	"unicode/utf8"
)

func (ui *UI) accessibilityTextValue(w *Widget) *AccessibilityTextSnapshot {
	if a := w.Accessibility; a != nil && a.TextSource != nil {
		text := a.TextSource.AccessibilityText().Clone()
		return &text
	}
	if !isTextEditor(w) {
		return nil
	}
	text := AccessibilityTextSnapshot{Value: w.Text, Anchor: w.selectionAnchor, Caret: w.cursor,
		Protected: w.Password, ReadOnly: w.ReadOnly, Multiline: w.Kind == TextareaKind}
	if text.Protected {
		text = text.Clone()
		return &text
	}
	p := ui.textPresentationFor(w)
	copy := *w
	copy.Bounds = ui.worldBounds(w)
	length := utf8.RuneCountInString(w.Text)
	text.Anchor, text.Caret = min(max(text.Anchor, 0), length), min(max(text.Caret, 0), length)
	first, last := 0, len(p.rows)
	if w.Kind == TextareaKind && p.lineHeight > 0 {
		first = min(last-1, max(0, int(p.scrollY/p.lineHeight)-1))
		last = min(last, int(math.Ceil((p.scrollY+p.contentHeight(w))/p.lineHeight))+1)
	}
	for rowIndex := first; rowIndex < last; rowIndex++ {
		row := p.rows[rowIndex]
		start, end := row.start, row.end
		if isSingleLineEditor(w) {
			start += max(0, sort.SearchFloat64s(row.advances, p.scrollX)-1)
			end = min(end, row.start+sort.SearchFloat64s(row.advances, p.scrollX+p.contentWidth(w))+1)
		}
		for i := start; i <= end; i++ {
			copy.cursor = i
			box := textCaretBounds(&copy, p)
			if i < length {
				box.W = max(1, row.x(min(i+1, row.end))-row.x(i))
			}
			box = transformedBounds(box, ui.widgetMatrix(w, nil))
			text.Boxes = append(text.Boxes, AccessibilityTextBox{Start: i, End: min(i+1, length), Bounds: box})
		}
	}
	return &text
}

// PerformAccessibilityRequest revalidates a detached native request against the
// live widget before editing. It shares the normal editing history and events.
func (ui *UI) PerformAccessibilityRequest(r AccessibilityRequest) bool {
	if !utf8.ValidString(r.Text) || r.ID == 0 || r.Action == 0 || r.Action&(r.Action-1) != 0 {
		return false
	}
	switch r.Action {
	case AccessibilityFocus, AccessibilityActivate, AccessibilityIncrement, AccessibilityDecrement:
		return ui.PerformAccessibilityAction(r.ID, r.Action)
	}
	if handled, accepted := ui.performAccessibilityChildRequest(r); handled {
		return accepted
	}
	for _, w := range ui.widgets {
		if w.accessibilityID != r.ID {
			continue
		}
		if !ui.accessibilityVisible(w) || !ui.available(w) {
			return false
		}
		n, ok := ui.accessibilityNode(w)
		if !ok || n.Actions&r.Action == 0 {
			return false
		}
		if w.Kind == resizableHandleKind && (r.Action == AccessibilitySetValue || r.Action == AccessibilityExpand || r.Action == AccessibilityCollapse) {
			return ui.resizableAccessibilityRequest(w, r)
		}
		if r.Action == AccessibilitySetScroll || r.Action == AccessibilityScrollBy {
			if !finite(r.X) || !finite(r.Y) {
				return false
			}
			if w.Kind == TextareaKind && !w.Password {
				p := ui.textPresentationFor(w)
				if r.Action == AccessibilityScrollBy {
					r.Y += p.scrollY
				}
				p.scrollY = r.Y
				p.clampScroll(w)
				return true
			}
			if w.Kind != ScrollAreaKind {
				return false
			}
			if r.Action == AccessibilityScrollBy {
				r.X += w.ScrollX
				r.Y += w.ScrollY
			}
			return ui.ScrollTo(w.ID, r.X, r.Y) == nil
		}
		if a := w.Accessibility; a != nil && a.TextSource != nil {
			return a.TextSource.PerformAccessibilityTextRequest(r)
		}
		if w.custom != nil {
			return ui.customAccessibilityRequest(w, r)
		}
		switch r.Action {
		case AccessibilityCopyText, AccessibilityCutText, AccessibilityPasteText:
			return ui.accessibilityClipboard(w, r)
		case AccessibilitySetText:
			ui.replaceTextRange(w, 0, utf8.RuneCountInString(w.Text), normalizeInputText(w, r.Text))
			return true
		case AccessibilitySetSelection, AccessibilityReplaceText:
			length := utf8.RuneCountInString(w.Text)
			if r.Start < 0 || r.End < 0 || r.Start > length || r.End > length {
				return false
			}
			if r.Action == AccessibilitySetSelection {
				return ui.SetSelection(w.ID, r.Start, r.End) == nil
			}
			if r.Start > r.End {
				return false
			}
			ui.replaceTextRange(w, r.Start, r.End, normalizeInputText(w, r.Text))
			return true
		case AccessibilitySetValue:
			if w.number != nil {
				return w.number.accessibilitySetValue(r.Value)
			}
			if !finite(r.Value) || r.Value < w.Min || r.Value > w.Max {
				return false
			}
			ui.setSlider(w, r.Value)
			ui.emit(w, Commit, w.Value)
			return true
		case AccessibilityScrollIntoView:
			if isTextEditor(w) {
				length := utf8.RuneCountInString(w.Text)
				if r.Start < 0 || r.Start > length {
					return false
				}
				copy := *w
				copy.cursor = r.Start
				ui.textPresentationFor(w).revealCaret(&copy)
			}
			ui.scrollIntoView(w)
			return true
		case AccessibilitySelect:
			ui.activate(w)
			return true
		case AccessibilityExpand, AccessibilityCollapse:
			want := r.Action == AccessibilityExpand
			if (n.Expanded == AccessibilityTrue) != want {
				if !want && ui.selectMenu != nil && ui.selectMenu.owner == w.ID {
					ui.CloseSelect()
				} else {
					ui.activate(w)
				}
			}
			return true
		}
		return false
	}
	return false
}
