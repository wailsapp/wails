package nanoui

import (
	"image/color"
	"math"
	"unicode"
	"unicode/utf8"

	"github.com/wailsapp/wails/v3/internal/fluidui/syntax"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

const (
	// RichTextSize is NanoUI's default body size in logical pixels.
	RichTextSize = 14.0
	// RichTextLineHeight is the default line box for RichTextSize. It matches
	// FluidUI's small prose line height, so wrapped rich text measures like the
	// platform text it accompanies.
	RichTextLineHeight = 20.0
	// RichTextMonoScale reproduces NanoUI's inline code: the monospaced face
	// looks larger than proportional text at an equal size, so rich spans draw
	// it a little smaller.
	RichTextMonoScale = 0.9
)

// RichTextSpan describes a byte range of RichText that has a colour, a font
// style, or both. Start and End are UTF-8 byte offsets and follow FluidUI's
// existing span model: ranges are half-open, ordered and may overlap. A colour
// with zero alpha inherits the text colour. Style fields are independent, so a
// syntax colour span and a bold span can overlap.
type RichTextSpan struct {
	Start, End int
	Color      color.NRGBA

	// Weight overrides the paragraph weight when nonzero (400, 500, 600, 700).
	Weight int
	Italic bool
	// Mono selects the bundled monospaced face and scales it by
	// RichTextMonoScale. Without Background, inline code uses the theme's muted
	// fill, matching NanoUI.
	Mono       bool
	Background color.NRGBA
	Underline  bool
	Strike     bool
}

// TextSpan returns the colour portion of the span in FluidUI's shared text-span
// form. Style-only spans return the zero colour and are not useful as text
// spans; callers usually pass both forms side by side.
func (s RichTextSpan) TextSpan() fluidui.TextSpan {
	return fluidui.TextSpan{Start: s.Start, End: s.End, Color: s.Color}
}

// RichTextRange is an anchor and active caret as rune offsets into the
// paragraph. Newlines between explicit lines count as one offset.
type RichTextRange struct {
	Anchor, Caret int
}

// RichTextProps configures a read-only rich paragraph. Zero Size, Weight and
// Leading select NanoUI's 14 px regular body with a 20 px line box. Text wraps
// at the allocated width unless NoWrap is set. The Typography leaf measures at
// the default 14/20 scale, so a non-default Size or Leading needs an explicit
// flex height from the caller.
type RichTextProps struct {
	Size   float64
	Weight int
	// Leading multiplies the default line box (20 px at 14 px).
	Leading float64
	NoWrap  bool
	// Color inks unmarked text. Zero alpha uses the active theme's foreground.
	Color color.NRGBA
	// Syntax applies FluidUI's lexical colour model to uncoloured bytes. Explicit
	// RichTextSpan colours take precedence over syntax colours.
	Syntax syntax.Language
	// Selection is an optional initial selection. Offsets clamp to the text.
	Selection *RichTextRange
	// Label and Description supply accessibility semantics. Visible text is the
	// default accessible label.
	Label, Description string
	// OnSelectionChange receives the clamped selection after pointer or keyboard
	// editing. Offsets are rune offsets into Text.
	OnSelectionChange func(anchor, caret int)
	// OnCopy receives Ctrl+C or Cmd+C with the selected plain text. The
	// component is presentation-only, so the host owns clipboard access.
	OnCopy func(text string)
}

// NewRichText creates a read-only NanoUI rich paragraph. Colors and syntax
// highlighting use the existing FluidUI TextSpan and syntax models; the
// additional span fields only change the font of their range. Pointer drags
// and Shift+arrows select text, and Ctrl/Cmd+C reports the selection through
// OnCopy. Layout, wrapping, accessibility and input remain owned by FluidUI.
func NewRichText(id, text string, props RichTextProps, spans ...RichTextSpan) fluidui.Element {
	if props.Size <= 0 || !finiteNumber(props.Size) {
		props.Size = RichTextSize
	}
	if props.Weight == 0 {
		props.Weight = 400
	}
	if props.Leading <= 0 || !finiteNumber(props.Leading) {
		props.Leading = 1
	}
	runes := []rune(text)
	offsets := make([]int, len(runes)+1)
	for i, r := range runes {
		offsets[i+1] = offsets[i] + utf8.RuneLen(r)
	}
	rt := &richText{
		text:        text,
		props:       props,
		spans:       append([]RichTextSpan(nil), spans...),
		syntax:      append([]syntax.Span(nil), syntax.Highlight(text, props.Syntax)...),
		runes:       runes,
		byteOffsets: offsets,
		lineH:       math.Ceil(props.Size * (RichTextLineHeight / RichTextSize) * props.Leading),
	}
	if props.Selection != nil {
		rt.anchor, rt.caret = props.Selection.Anchor, props.Selection.Caret
	}
	rt.clamp()

	// Typography owns the intrinsic, wrapped height and the accessible text
	// leaf. PaintControl replaces only the glyph painting with the styled runs.
	e := fluidui.NewTypography(text, fluidui.TypographyProps{Style: fluidui.MutedText}).ID(id)
	e.Widget.PaintControl = rt.paintControl
	e.Widget.OnPointer = rt.pointer
	e.Widget.OnKey = rt.key
	options := &fluidui.AccessibilityOptions{Role: fluidui.AccessibilityText, Description: props.Description}
	if props.Label != "" {
		label := props.Label
		options.Label = &label
	}
	e.Widget.Accessibility = options
	return e
}

func finiteNumber(value float64) bool { return !math.IsNaN(value) && !math.IsInf(value, 0) }

// richText is the retained presentation state for one paragraph. It is only
// touched from the UI goroutine.
type richText struct {
	text        string
	props       RichTextProps
	spans       []RichTextSpan
	syntax      []syntax.Span
	runes       []rune
	byteOffsets []int

	lineH      float64
	layout     *richTextLayout
	layoutW    float64
	layoutOK   bool
	layoutDark bool

	anchor, caret int
	pressed       bool
}

type richTextStyle struct {
	weight    int
	italic    bool
	mono      bool
	color     color.NRGBA // resolved, including the theme foreground
	highlight color.NRGBA // background, zero alpha for none
	underline bool
	strike    bool
}

type richTextRun struct {
	text     string
	start    int // rune offset into the paragraph
	style    richTextStyle
	x, width float64
	advances []float64
}

type richTextLine struct {
	start, end int // rune offsets into the paragraph
	runs       []richTextRun
}

type richTextLayout struct {
	width, height, lineH float64
	lines                []richTextLine
	runes                []rune
}

func (t *richText) runSize(s richTextStyle) float64 {
	if s.mono {
		return t.props.Size * RichTextMonoScale
	}
	return t.props.Size
}

func (t *richText) fontFamily(s richTextStyle) fluidui.FontFamily {
	if s.mono {
		return fluidui.MonospaceFont
	}
	return fluidui.SansFont
}

// styleAt resolves the cumulative NanoUI style at one rune. Later font spans
// win, while the first visible colour wins so syntax colouring and an explicit
// colour span can coexist predictably.
func (t *richText) styleAt(r *fluidui.Renderer, index int) richTextStyle {
	style := richTextStyle{weight: t.props.Weight, color: t.defaultColor(r)}
	byteAt := t.byteOffsets[min(index, len(t.byteOffsets)-1)]
	explicitColor := false
	for _, span := range t.spans {
		if byteAt < span.Start || byteAt >= span.End {
			continue
		}
		if span.Weight != 0 {
			style.weight = span.Weight
		}
		if span.Italic {
			style.italic = true
		}
		if span.Mono {
			style.mono = true
		}
		if span.Color.A != 0 {
			style.color = span.Color
			explicitColor = true
		}
		if span.Background.A != 0 {
			style.highlight = span.Background
		}
		if span.Underline {
			style.underline = true
		}
		if span.Strike {
			style.strike = true
		}
	}
	if !explicitColor {
		for _, span := range t.syntax {
			if byteAt >= span.Start && byteAt < span.End {
				style.color = syntaxColorFor(span.Kind, r.Theme.Dark)
				break
			}
		}
	}
	if style.color.A == 0 {
		style.color = t.defaultColor(r)
	}
	if style.highlight.A == 0 && style.mono {
		style.highlight = r.Theme.Muted
	}
	return style
}

func (t *richText) defaultColor(r *fluidui.Renderer) color.NRGBA {
	if t.props.Color.A != 0 {
		return t.props.Color
	}
	return r.Theme.Foreground
}

// syntaxColorFor mirrors FluidUI's shared syntax palette so syntax-colored rich
// text matches code rendered by the root text primitives.
func syntaxColorFor(kind syntax.Kind, dark bool) color.NRGBA {
	// Diff lines: inserted, deleted, file heading and hunk heading.
	light := [...]uint32{0, 0x7c3aed, 0x166534, 0x9a3412, 0x64748b, 0x475569, 0x1d4ed8, 0x075985, 0x9d174d, 0x15803d, 0xe7000b, 0x2563eb, 0x7c3aed}
	darkColors := [...]uint32{0, 0xc4b5fd, 0x86efac, 0xfdba74, 0x94a3b8, 0xcbd5e1, 0x93c5fd, 0x67e8f9, 0xf9a8d4, 0x4ade80, 0xff6467, 0x3b82f6, 0xa78bfa}
	if kind <= 0 || int(kind) >= len(light) {
		return color.NRGBA{}
	}
	if dark {
		return fluidui.RGB(darkColors[kind])
	}
	return fluidui.RGB(light[kind])
}

func (t *richText) paintControl(r *fluidui.Renderer, w *fluidui.Widget, state fluidui.ControlState) bool {
	if r == nil || w == nil || w.Bounds.W <= 0 || w.Bounds.H <= 0 {
		return true
	}
	t.ensureLayout(r, w.Bounds.W, r.Theme.Dark)
	layout := t.layout
	if layout == nil {
		return true
	}
	bounds := w.Bounds
	// Inline backgrounds sit behind the selection wash, and both sit behind
	// glyphs so selected code stays readable.
	for lineIndex, line := range layout.lines {
		y := bounds.Y + float64(lineIndex)*layout.lineH
		for _, run := range line.runs {
			if run.style.highlight.A != 0 {
				r.Fill(fluidui.Rect{X: bounds.X + run.x, Y: y + 2, W: run.width, H: layout.lineH - 4}, 4, run.style.highlight)
			}
		}
	}
	t.paintSelection(r, bounds, layout)
	for lineIndex, line := range layout.lines {
		y := bounds.Y + float64(lineIndex)*layout.lineH
		for _, run := range line.runs {
			x := bounds.X + run.x
			size := t.runSize(run.style)
			draw := func() {
				r.Text(fluidui.Rect{X: x, Y: y, W: run.width, H: layout.lineH}, run.text, size, run.style.weight, run.style.color, false)
			}
			italic := func() {
				if run.style.mono {
					r.WithFontFamily(fluidui.MonospaceFont, draw)
				} else {
					draw()
				}
			}
			r.WithItalic(run.style.italic, italic)
			if run.style.underline {
				r.Fill(fluidui.Rect{X: x, Y: y + layout.lineH - 4, W: run.width, H: 1}, 0, alphaColor(run.style.color, .6))
			}
			if run.style.strike {
				r.Fill(fluidui.Rect{X: x, Y: y + layout.lineH/2, W: run.width, H: 1}, 0, run.style.color)
			}
		}
	}
	return true
}

func (t *richText) paintSelection(r *fluidui.Renderer, bounds fluidui.Rect, layout *richTextLayout) {
	start, end := t.selectionBounds()
	if start == end {
		return
	}
	ink := r.Theme.Primary
	ink.A = uint8(float64(ink.A)*.22 + .5)
	for lineIndex, line := range layout.lines {
		y := bounds.Y + float64(lineIndex)*layout.lineH
		for _, run := range line.runs {
			runEnd := run.start + utf8.RuneCountInString(run.text)
			from, to := max(start, run.start), min(end, runEnd)
			if from >= to || len(run.advances) == 0 {
				continue
			}
			x1 := run.x + run.advances[from-run.start]
			x2 := run.x + run.advances[to-run.start]
			if x2 <= x1 {
				continue
			}
			r.Fill(fluidui.Rect{X: bounds.X + x1, Y: y + 2, W: x2 - x1, H: layout.lineH - 4}, 2, ink)
		}
	}
}

// ensureLayout builds the wrapped run list for the width currently allocated
// to the widget. Layout is cached between paints and keyed by width and theme.
func (t *richText) ensureLayout(r *fluidui.Renderer, width float64, dark bool) {
	if t.layoutOK && math.Abs(t.layoutW-width) <= .5 && t.layoutDark == dark {
		return
	}
	layout := &richTextLayout{
		width: width, lineH: t.lineH, runes: t.runes,
	}
	layout.lines = append(layout.lines, richTextLine{})
	x := 0.0
	maxX := max(0.0, width)
	flush := func(start int) {
		layout.lines = append(layout.lines, richTextLine{start: start, end: start})
		x = 0
	}
	addRun := func(text string, start int, style richTextStyle) {
		if text == "" {
			return
		}
		width := t.measure(r, text, style)
		if !t.props.NoWrap && x > 0 && x+width > maxX {
			flush(start)
		}
		if !t.props.NoWrap && width > maxX && x == 0 {
			// A single long token: break it at rune boundaries so it never
			// paints outside the allocated column.
			offset := start
			for _, runeValue := range text {
				piece := string(runeValue)
				pieceWidth := t.measure(r, piece, style)
				if x > 0 && x+pieceWidth > maxX {
					flush(offset)
				}
				t.addMeasure(r, layout, piece, offset, style, x, pieceWidth)
				x += pieceWidth
				offset++
			}
			return
		}
		t.addMeasure(r, layout, text, start, style, x, width)
		x += width
	}
	index := 0
	lineText := ""
	lineStart := 0
	var lineStyle richTextStyle
	flushText := func() {
		if lineText != "" {
			addRun(lineText, lineStart, lineStyle)
			lineText = ""
		}
	}
	for _, runeValue := range layout.runes {
		if runeValue == '\n' {
			flushText()
			flush(index + 1)
			index++
			continue
		}
		style := t.styleAt(r, index)
		space := unicode.IsSpace(runeValue)
		if lineText != "" {
			prevSpace := unicode.IsSpace([]rune(lineText)[len([]rune(lineText))-1])
			if style != lineStyle || space != prevSpace {
				flushText()
			}
		}
		if lineText == "" {
			lineStart, lineStyle = index, style
			if space && x == 0 {
				index++
				continue // never start a visual line with whitespace
			}
		}
		lineText += string(runeValue)
		index++
	}
	flushText()
	layout.height = float64(len(layout.lines)) * t.lineH
	t.layout, t.layoutW, t.layoutOK, t.layoutDark = layout, width, true, dark
}

func (t *richText) addMeasure(r *fluidui.Renderer, layout *richTextLayout, text string, start int, style richTextStyle, x, width float64) {
	runes := []rune(text)
	advances := make([]float64, len(runes)+1)
	// Prefix measurements keep selection boundaries aligned with shaped text.
	for i := 1; i <= len(runes); i++ {
		advances[i] = t.measure(r, string(runes[:i]), style)
	}
	run := richTextRun{text: text, start: start, style: style, x: x, width: width, advances: advances}
	line := &layout.lines[len(layout.lines)-1]
	if len(line.runs) == 0 {
		line.start = start
	}
	line.end = start + len(runes)
	line.runs = append(line.runs, run)
}

func (t *richText) measure(r *fluidui.Renderer, text string, style richTextStyle) (width float64) {
	size := t.runSize(style)
	r.WithItalic(style.italic, func() {
		r.WithFontFamily(t.fontFamily(style), func() {
			width, _ = r.Measure(text, size, style.weight)
		})
	})
	return width
}

// ---- selection ----

func (t *richText) clamp() {
	length := utf8.RuneCountInString(t.text)
	t.anchor = min(max(0, t.anchor), length)
	t.caret = min(max(0, t.caret), length)
}

func (t *richText) selectionBounds() (start, end int) {
	t.clamp()
	if t.anchor <= t.caret {
		return t.anchor, t.caret
	}
	return t.caret, t.anchor
}

func (t *richText) selectedText() string {
	start, end := t.selectionBounds()
	if start == end {
		return ""
	}
	return string([]rune(t.text)[start:end])
}

func (t *richText) setSelection(anchor, caret int) {
	t.anchor, t.caret = anchor, caret
	t.clamp()
	if t.props.OnSelectionChange != nil {
		t.props.OnSelectionChange(t.anchor, t.caret)
	}
}

func (t *richText) pointer(event fluidui.PointerEvent) bool {
	switch event.Phase {
	case fluidui.PointerPress:
		offset := t.offsetAt(event.X, event.Y)
		if event.Modifiers.Shift {
			t.setSelection(t.anchor, offset)
		} else {
			t.setSelection(offset, offset)
		}
		t.pressed = true
		return true
	case fluidui.PointerMove:
		if !t.pressed {
			return false
		}
		t.setSelection(t.anchor, t.offsetAt(event.X, event.Y))
		return true
	case fluidui.PointerRelease, fluidui.PointerCancel:
		t.pressed = false
	}
	return false
}

func (t *richText) key(key fluidui.Key, modifiers fluidui.Modifiers) bool {
	start, end := t.selectionBounds()
	length := utf8.RuneCountInString(t.text)
	extend := modifiers.Shift
	switch key {
	case fluidui.KeyA:
		if modifiers.Control || modifiers.Meta {
			t.setSelection(0, length)
			return true
		}
	case fluidui.KeyC:
		if modifiers.Control || modifiers.Meta {
			if text := t.selectedText(); text != "" && t.props.OnCopy != nil {
				t.props.OnCopy(text)
			}
			return true
		}
	case fluidui.KeyEscape:
		if start != end {
			t.setSelection(start, start)
			return true
		}
	case fluidui.KeyLeft, fluidui.KeyRight:
		target := t.caret
		if !extend && start != end {
			if key == fluidui.KeyLeft {
				target = start
			} else {
				target = end
			}
		} else if key == fluidui.KeyLeft {
			target = max(0, t.caret-1)
		} else {
			target = min(length, t.caret+1)
		}
		if !extend {
			t.setSelection(target, target)
		} else {
			t.setSelection(t.anchor, target)
		}
		return true
	case fluidui.KeyHome, fluidui.KeyEnd:
		target := 0
		if key == fluidui.KeyEnd {
			target = length
		}
		if !extend {
			t.setSelection(target, target)
		} else {
			t.setSelection(t.anchor, target)
		}
		return true
	}
	return false
}

func (t *richText) offsetAt(x, y float64) int {
	if t.layout == nil || len(t.layout.lines) == 0 {
		return 0
	}
	layout := t.layout
	index := int(math.Floor(y / layout.lineH))
	if index < 0 {
		return 0
	}
	if index >= len(layout.lines) {
		return len(layout.runes)
	}
	line := layout.lines[index]
	if len(line.runs) == 0 {
		return max(0, min(line.start, len(layout.runes)))
	}
	for _, run := range line.runs {
		if x <= run.x+run.width {
			if x <= run.x {
				return run.start
			}
			return run.start + richTextNearest(run.advances, x-run.x)
		}
	}
	last := line.runs[len(line.runs)-1]
	return last.start + utf8.RuneCountInString(last.text)
}

func richTextNearest(advances []float64, x float64) int {
	if len(advances) == 0 {
		return 0
	}
	if x <= advances[0] {
		return 0
	}
	for i := 1; i < len(advances); i++ {
		if x < (advances[i-1]+advances[i])/2 {
			return i - 1
		}
	}
	return len(advances) - 1
}

func alphaColor(c color.NRGBA, factor float64) color.NRGBA {
	c.A = uint8(float64(c.A)*factor + .5)
	return c
}
