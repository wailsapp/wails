package fluidui

import (
	"fmt"
	"math"
	"reflect"
	"strings"
	"unicode/utf8"
)

type TypographyStyle string

const (
	Paragraph  TypographyStyle = ""
	Heading1   TypographyStyle = "h1"
	Heading2   TypographyStyle = "h2"
	Heading3   TypographyStyle = "h3"
	Heading4   TypographyStyle = "h4"
	Lead       TypographyStyle = "lead"
	SmallText  TypographyStyle = "small"
	MutedText  TypographyStyle = "muted"
	Blockquote TypographyStyle = "blockquote"
	InlineCode TypographyStyle = "code"
	CodeBlock  TypographyStyle = "pre"
)

// TypographyProps chooses the semantic text treatment. Text wraps at the
// allocated width and contributes its measured height to flex layout.
type TypographyProps struct{ Style TypographyStyle }

func typographyMetrics(style TypographyStyle) (size, line float64, weight int) {
	switch style {
	case Heading1:
		return 36, 40, 700
	case Heading2:
		return 30, 36, 600
	case Heading3:
		return 24, 32, 600
	case Heading4:
		return 20, 28, 600
	case Lead:
		return 20, 28, 400
	case SmallText:
		return 14, 20, 500
	case MutedText:
		return 14, 20, 400
	case InlineCode, CodeBlock:
		return 14, 22, 500
	default:
		return 16, 28, 400
	}
}

// typographyHeadingLevel is 1 to 4 for the heading styles, and 0 for prose.
func typographyHeadingLevel(style TypographyStyle) int {
	switch style {
	case Heading1:
		return 1
	case Heading2:
		return 2
	case Heading3:
		return 3
	case Heading4:
		return 4
	}
	return 0
}

func typographyInset(style TypographyStyle) float64 {
	switch style {
	case Blockquote:
		return 16
	case InlineCode:
		return 6
	case CodeBlock:
		return 16
	default:
		return 0
	}
}

// typographyName marks a widget as typography, which paints as a custom widget.
const typographyName = "typography"

// NewTypography creates wrapped prose as a retained layout leaf. BindText shows a Ref,
// and Tone recolours it. Use an Input or Textarea when users need editing and selection.
func NewTypography(text string, props TypographyProps) Element {
	return idNewTypography(placeholderID(), text, props)
}

// idNewTypography is NewTypography with the ID it is given.
func idNewTypography(id, text string, props TypographyProps) Element {
	size, line, weight := typographyMetrics(props.Style)
	return newTypography(id, text, props, size, line, weight)
}

// newTypography is NewTypography at a size other than its style's own.
func newTypography(id, text string, props TypographyProps, size, line float64, weight int) Element {
	pad := typographyInset(props.Style)
	w := &Widget{ID: id, Kind: CustomKind, Text: text, Flex: &FlexStyle{NoShrink: true}, Baseline: &TextBaseline{Size: size, Weight: weight, LineHeight: line, Top: pad}}
	cache := &typographyWrapCache{headingLevel: typographyHeadingLevel(props.Style)}
	if props.Style == InlineCode || props.Style == CodeBlock {
		w.FontFamily = MonospaceFont
	}
	w.component = &componentHooks{name: typographyName, state: cache, beforeLayout: func(ui *UI, _ *Widget) { cache.beforeLayout(ui) }, measure: func(ui *UI, current *Widget, width, _ float64) (float64, float64) {
		// Prose wraps to what it is given and asks for no more than it needs: its
		// max-content width, because answering with the whole allocation made anything
		// shrink-to-fit around it, such as a form in a row, as wide as the row.
		if width <= 0 && !math.IsInf(width, 1) || math.IsNaN(width) {
			width = 480
		}
		widest := cache.widest(ui.textWrapKey(typographyWrapKey{text: current.Text, family: widgetFontFamily(current), direction: widgetDirection(current), ui: ui}), func() float64 {
			measure := componentTextMeasurer(ui, current, size, weight)
			text := segmentText(current.Text)
			widest := 0.
			for start, end := range text.paragraphs() {
				widest = max(widest, measure(string(text.runes[start:end]))+pad*2)
			}
			return math.Ceil(widest)
		})
		width = min(width, widest)
		key := ui.textWrapKey(typographyWrapKey{text: current.Text, width: max(1, width-pad*2), family: widgetFontFamily(current), direction: widgetDirection(current), ui: ui})
		lines := cache.lines(key, func() []string {
			return componentTextLinesForWidget(ui, current, current.Text, key.width, size, weight)
		})
		return width, float64(len(lines))*line*ui.TextScale() + pad*2
	}}
	w.component.paint = func(r *Renderer, current *Widget, b Rect) {
		fg := r.Theme.Foreground
		if props.Style == MutedText || props.Style == Lead {
			fg = r.Theme.MutedForeground
		}
		fg = current.textColor(r, fg)
		if props.Style == InlineCode || props.Style == CodeBlock {
			r.Fill(b, r.Theme.Corner(RadiusSM), r.Theme.Muted)
		}
		if props.Style == Blockquote {
			r.Fill(Rect{b.X, b.Y, 2, b.H}, 0, r.Theme.Border)
		}
		r.clip(b, 0, func() {
			key := typographyWrapKey{text: current.Text, width: max(1, b.W-pad*2), family: r.textFamily, direction: r.textDirection, renderer: r, font: r.Font, scale: r.scale * r.TextScale()}
			lines := cache.lines(key, func() []string {
				return r.WrapText(current.Text, key.width, size, weight)
			})
			offset := 0
			for i, lineText := range lines {
				if at := strings.Index(current.Text[offset:], lineText); at >= 0 {
					offset += at
				}
				r.widgetSyntaxText(current, Rect{b.X + pad, b.Y + pad + float64(i)*line*r.TextScale(), b.W - pad*2, line * r.TextScale()}, lineText, offset, size, weight, fg)
				offset = min(len(current.Text), offset+len(lineText))
			}
		})
		if props.Style == Heading2 {
			r.Separator(Rect{b.X, b.Y + b.H - 1, b.W, 1})
		}
	}
	element := Element{Widget: w}
	switch props.Style {
	case Paragraph, Heading1, Heading2, Heading3, Heading4, Lead, SmallText, MutedText, Blockquote, InlineCode, CodeBlock:
	default:
		element.err = fmt.Errorf("unknown typography style %q", props.Style)
	}
	return element
}

// MeasureWrappedText gives a custom text widget the size of its Text wrapped at
// whatever width layout offers, hugging the text when it fits on one line. Paint
// with the same size and weight, and insets around the text. Blank text keeps one
// line, so a field that is filled in later does not move what is below it.
func (w *Widget) MeasureWrappedText(size float64, weight int, lineHeight float64, insets Edges) {
	cache := &typographyWrapCache{}
	w.component = &componentHooks{name: typographyName, state: cache, beforeLayout: func(ui *UI, _ *Widget) { cache.beforeLayout(ui) },
		measure: func(ui *UI, current *Widget, width, _ float64) (float64, float64) {
			across, down := insets.Left+insets.Right, insets.Top+insets.Bottom
			widest := cache.widest(ui.textWrapKey(typographyWrapKey{text: current.Text, family: widgetFontFamily(current), direction: widgetDirection(current), ui: ui}), func() float64 {
				measure := componentTextMeasurer(ui, current, size, weight)
				text := segmentText(current.Text)
				widest := 0.
				for start, end := range text.paragraphs() {
					widest = max(widest, measure(string(text.runes[start:end])))
				}
				return widest
			})
			natural := math.Ceil(widest) + across
			if !finite(width) || width <= 0 || width > natural {
				width = natural
			}
			key := ui.textWrapKey(typographyWrapKey{text: current.Text, width: max(1, width-across), family: widgetFontFamily(current), direction: widgetDirection(current), ui: ui})
			lines := cache.lines(key, func() []string {
				return componentTextLinesForWidget(ui, current, current.Text, key.width, size, weight)
			})
			return width, float64(max(1, len(lines)))*lineHeight + down
		}}
}

// The same measuring function used by layout measures complete runs, retaining
// shaping and kerning across each line rather than adding individual advances.
func componentTextLines(ui *UI, text string, width, size float64, weight int) []string {
	return componentTextLinesForWidget(ui, nil, text, width, size, weight)
}

func componentTextLinesForWidget(ui *UI, owner *Widget, text string, width, size float64, weight int) []string {
	return wrapMeasuredText(text, width, componentTextMeasurer(ui, owner, size, weight))
}

func componentTextMeasurer(ui *UI, owner *Widget, size float64, weight int) func(string) float64 {
	// One scratch widget carries inherited text context for all complete-run
	// measurements. Prefixes below are string slices, not rune-to-string copies.
	scratch := &Widget{Kind: TextKind, Size: size, Weight: weight, parent: owner}
	return func(s string) float64 {
		if ui.MeasureWidget != nil {
			scratch.Text = s
			w, _ := ui.MeasureWidget(scratch)
			return w
		}
		return float64(utf8.RuneCountInString(s)) * size * ui.TextScale() * .52
	}
}

type typographyWrapKey struct {
	text, font         string
	width, scale, size float64
	weight             int
	family             FontFamily
	direction          Direction
	ui                 *UI
	renderer           *Renderer
}

type typographyWrapEntry struct {
	key   typographyWrapKey
	lines []string
}

// A handful of intrinsic/final widths are revisited during flex layout. Keep
// this bounded per component; streaming text cannot grow a global string cache.
type typographyWrapCache struct {
	entries     [4]typographyWrapEntry
	count, next int
	widestKey   typographyWrapKey
	widestWidth float64
	// headingLevel is what the text is to a screen reader, not part of the
	// cache: clear keeps it.
	headingLevel int
}

// widest is the text's max-content width, for one text at a time. Its key has no
// width, so the zero key, which no measured text has, means nothing is held.
func (c *typographyWrapCache) widest(key typographyWrapKey, measure func() float64) float64 {
	if c.widestKey != key {
		c.widestKey, c.widestWidth = key, measure()
	}
	return c.widestWidth
}

func (c *typographyWrapCache) clear() { *c = typographyWrapCache{headingLevel: c.headingLevel} }

// beforeLayout lets go of what the next layout cannot trust. The renderer's own
// measurer answers the same for the same text until its font or scale changes, and
// textWrapKey puts those in the key, so its wraps are kept from one layout to the
// next: a long text is not wrapped again each frame because something else moved.
// Any other measurer may change what it answers without changing itself, so with
// one a wrap lasts a single layout.
func (c *typographyWrapCache) beforeLayout(ui *UI) {
	if ui.rendererText() == nil {
		c.clear()
	}
}

// rendererText is the renderer measuring the interface's text, when the measurer is
// the one SetRendererMeasurer installed, or nil.
func (ui *UI) rendererText() *Renderer {
	if binding := ui.rendererMeasurer.Value(); binding != nil && reflect.ValueOf(ui.MeasureWidget) == binding.callback {
		return binding.renderer
	}
	return nil
}

// textWrapKey adds what the renderer's measurements depend on to a layout's key.
func (ui *UI) textWrapKey(key typographyWrapKey) typographyWrapKey {
	if r := ui.rendererText(); r != nil {
		// The device scale goes in size, which a layout's key does not otherwise use:
		// a product of the two scales could hide a change in either.
		key.renderer, key.font, key.scale, key.size = r, r.Font+"\x00"+r.fontFile, r.TextScale(), r.scale
	}
	return key
}

func (c *typographyWrapCache) lines(key typographyWrapKey, measure func() []string) []string {
	for i := 0; i < c.count; i++ {
		if c.entries[i].key == key {
			return c.entries[i].lines
		}
	}
	lines := measure()
	c.entries[c.next] = typographyWrapEntry{key: key, lines: lines}
	c.next = (c.next + 1) % len(c.entries)
	c.count = min(c.count+1, len(c.entries))
	return lines
}

// Direction controls visual flow of a component subtree. Strings remain
// Unicode; this does not claim a platform accessibility or IME implementation.

type directionContext struct{ direction Direction }

// NewDirection sets inherited visual flow and logical alignment. It preserves
// caller-owned widgets/styles; effective styles are derived during layout.
// Nested direction containers override their parent's direction.
func NewDirection(direction Direction, children ...Element) Element {
	return idNewDirection(placeholderID(), direction, children...)
}

// idNewDirection is NewDirection with the ID it is given.
func idNewDirection(id string, direction Direction, children ...Element) Element {
	root := Element{Widget: &Widget{ID: id, Kind: FlexKind, Flex: &FlexStyle{Direction: Column, Gap: 12}}, Children: children}
	if direction == "" {
		direction = LeftToRight
	}
	if direction != LeftToRight && direction != RightToLeft {
		root.err = fmt.Errorf("unknown text direction %q", direction)
	}
	root.Widget.component = &componentHooks{state: directionContext{direction}}
	return root
}

func widgetDirection(w *Widget) Direction {
	for current := w; current != nil; current = current.parent {
		if current.Direction != "" {
			return current.Direction
		}
		if current.component != nil {
			if context, ok := current.component.state.(directionContext); ok {
				return context.direction
			}
		}
	}
	return LeftToRight
}

func directionFlexStyle(w *Widget, style *FlexStyle) {
	if widgetDirection(w) != RightToLeft {
		return
	}
	if style.Direction == Row {
		style.Direction = RowReverse
	} else if style.Direction == RowReverse {
		style.Direction = Row
	}
	style.Padding.Left, style.Padding.Right = style.Padding.Right, style.Padding.Left
	style.Margin.Left, style.Margin.Right = style.Margin.Right, style.Margin.Left
	style.Left, style.Right = style.Right, style.Left
	left, right := style.AutoMargin&AutoLeft != 0, style.AutoMargin&AutoRight != 0
	style.AutoMargin &^= AutoLeft | AutoRight
	if left {
		style.AutoMargin |= AutoRight
	}
	if right {
		style.AutoMargin |= AutoLeft
	}
	if !horizontal(style.Direction) {
		style.AlignItems, style.AlignContent = mirrorDirectionAlign(style.AlignItems), mirrorDirectionAlign(style.AlignContent)
	}
	if w.parent != nil && !horizontal(flexStyle(w.parent).Direction) {
		style.AlignSelf = mirrorDirectionAlign(style.AlignSelf)
	}
}

func mirrorDirectionAlign(align FlexAlign) FlexAlign {
	if align == AlignStart {
		return AlignEnd
	}
	if align == AlignEnd {
		return AlignStart
	}
	return align
}

func componentLength(value, fallback float64) float64 {
	if value <= 0 || math.IsNaN(value) || math.IsInf(value, 0) {
		return fallback
	}
	return value
}
