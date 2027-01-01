package fluidui

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/wailsapp/wails/v3/pkg/fluidui/syntax"
)

// TextViewOptions configures a read-only, unwrapped monospace document. Copying
// is application-owned; Text returns the exact original text including newlines.
type TextViewOptions struct {
	ID, Parent, Text string
	Bounds           Rect
	Flex             *FlexStyle
	LineNumbers      bool
	Language         syntax.Language
}

// TextView paints only visible lines and uses the normal native scrollbars.
// It is a document preview, not an editor; there is no selection or mutation UI.
type TextView struct {
	ui            *UI
	root, content *Widget
	text          string
	lines         []string
	numbers       bool
	dirty         bool
	gutter        float64
	paintLine     func(*Renderer, Rect, int)
	language      syntax.Language
	highlight     syntaxPaint
	lineStarts    []int
	// reading is the document as a screen reader gets it, shared by every
	// snapshot so that a long document is not copied each frame.
	reading *AccessibilityTextContent
}

func (ui *UI) AddTextView(options TextViewOptions) (*TextView, error) {
	return addMounted[*TextView](ui, idNewTextView(options.ID, options))
}

// NewTextView is a read-only, scrolling text document. Options.ID is replaced by
// id. Use Into to reach its *TextView.
func NewTextView(options TextViewOptions) Element {
	return idNewTextView(placeholderID(), options)
}

// idNewTextView is NewTextView with the ID it is given.
func idNewTextView(id string, options TextViewOptions) Element {
	if !options.Language.Valid() {
		return failedElement(id, fmt.Errorf("unknown syntax language %q", options.Language))
	}
	v := &TextView{ui: unmounted, numbers: options.LineNumbers, language: options.Language}
	content := idNewCustom(id+"::lines", v.paint)
	content.Widget.FontFamily = MonospaceFont
	v.content = content.Widget
	v.content.Accessibility = &AccessibilityOptions{Role: AccessibilityTextArea, TextSource: textViewReading{v}}
	root := idScrollArea(id, content)
	v.root = root.Widget
	v.root.Parent = options.Parent
	if options.Bounds != (Rect{}) {
		v.root.Bounds = options.Bounds
	}
	if options.Flex != nil {
		root = root.WithFlex(*options.Flex)
	}
	v.root.component = &componentHooks{beforeLayout: func(*UI, *Widget) { v.measure() }}
	v.setText(options.Text)
	return mounted(root, v, func(ui *UI) { v.ui = ui }, nil)
}

func (v *TextView) Root() *Widget { return v.root }
func (v *TextView) Text() string  { return v.text }

func (v *TextView) SetLanguage(language syntax.Language) error {
	if !language.Valid() {
		return fmt.Errorf("unknown syntax language %q", language)
	}
	if v.ui.byID[v.root.ID] != v.root {
		return fmt.Errorf("text view is no longer registered")
	}
	v.language = language
	v.highlight.document.SetText(strings.Join(v.lines, "\n"), language)
	return nil
}

// SetText replaces the document and returns scrolling to the top left.
func (v *TextView) SetText(text string) error {
	if v.ui.byID[v.root.ID] != v.root {
		return fmt.Errorf("text view is no longer registered")
	}
	v.setText(text)
	return v.ui.ScrollTo(v.root.ID, 0, 0)
}

func (v *TextView) setText(text string) {
	v.text = text
	v.lines = strings.Split(text, "\n")
	v.lineStarts = make([]int, len(v.lines))
	start := 0
	for i, line := range v.lines {
		v.lines[i] = textViewLine(line)
		v.lineStarts[i] = start
		start += len(v.lines[i]) + 1
	}
	joined := strings.Join(v.lines, "\n")
	v.highlight.document.SetText(joined, v.language)
	// Invalid bytes are replaced, which cannot fail to make a payload.
	v.reading, _ = NewAccessibilityTextContent(strings.ToValidUTF8(joined, "\ufffd"), nil)
	v.dirty = true
	v.content.Bounds.H = float64(len(v.lines))*22 + 16
	v.root.ContentHeight = v.content.Bounds.H
}

// textViewReading gives screen readers a TextView's document. It is separate so
// that the methods of AccessibilityTextSource stay out of TextView's API.
type textViewReading struct{ view *TextView }

// AccessibilityText is the document for a screen reader, as it is drawn: a
// DiffView's rows keep their line numbers and +/- markers.
func (s textViewReading) AccessibilityText() AccessibilityTextSnapshot {
	v := s.view
	return AccessibilityTextSnapshot{Value: v.reading.Value(), Content: v.reading, ReadOnly: true, Multiline: true}
}

// PerformAccessibilityTextRequest scrolls to the line holding the character a
// screen reader asks to see. The text cannot be selected or changed.
func (s textViewReading) PerformAccessibilityTextRequest(r AccessibilityRequest) bool {
	v := s.view
	if r.Action != AccessibilityScrollIntoView || r.Start < 0 || r.Start > v.reading.length {
		return false
	}
	before := v.reading.Value()
	for range r.Start {
		_, size := utf8.DecodeRuneInString(before)
		before = before[size:]
	}
	read := v.reading.Value()[:len(v.reading.Value())-len(before)]
	top := 8 + float64(strings.Count(read, "\n"))*22
	v.ui.scrollIntoView(v.root)
	if view := v.ui.scrollViewport(v.root); top < v.root.ScrollY || top+22 > v.root.ScrollY+view.H {
		return v.ui.ScrollTo(v.root.ID, v.root.ScrollX, top) == nil
	}
	return true
}

func (v *TextView) measure() {
	if !v.dirty {
		return
	}
	v.gutter = 8
	measure := func(text string) float64 {
		if v.ui.MeasureWidget == nil {
			return float64(len([]rune(text))) * 8
		}
		width, _ := v.ui.MeasureWidget(&Widget{Kind: TextKind, Text: text, Size: 13, FontFamily: MonospaceFont})
		return width
	}
	if v.numbers {
		v.gutter = measure(strconv.Itoa(len(v.lines))) + 28
	}
	width := 0.
	for _, line := range v.lines {
		width = max(width, measure(textViewLine(line)))
	}
	v.content.Bounds.W = width + v.gutter + 20
	v.root.ContentWidth = v.content.Bounds.W
	// A renderer can be attached after construction or headless layout.
	v.dirty = v.ui.MeasureWidget == nil
}

func textViewLine(line string) string {
	return strings.ReplaceAll(strings.TrimSuffix(line, "\r"), "\t", "    ")
}

func (v *TextView) paint(r *Renderer, b Rect) {
	start := max(0, int(math.Floor((v.root.ScrollY-8)/22)))
	end := min(len(v.lines), int(math.Ceil((v.root.ScrollY+v.root.Bounds.H)/22)))
	for i := start; i < end; i++ {
		row := Rect{b.X + v.gutter, b.Y + 8 + float64(i)*22, max(0, b.W-v.gutter), 22}
		if v.numbers {
			r.Text(Rect{b.X + 8, row.Y, v.gutter - 16, 22}, strconv.Itoa(i+1), 13, 400, r.Theme.MutedForeground, false)
		}
		if v.paintLine != nil {
			v.paintLine(r, row, i)
		} else {
			p := &v.highlight
			p.spans = p.document.AppendSpans(p.spans[:0], v.lineStarts[i], v.lineStarts[i]+len(v.lines[i]))
			p.draw(r, row, v.lines[i], 13, 400, r.Theme.Foreground, p.spans)
		}
	}
}
