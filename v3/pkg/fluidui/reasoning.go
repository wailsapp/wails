package fluidui

import (
	"fmt"
	"math"
	"strings"
	"unicode/utf8"

	"github.com/wailsapp/wails/v3/pkg/fluidui/lucide"
)

// ReasoningProps configures a Reasoning row. Text is the model's reasoning, in
// Markdown. Active means the model is still thinking: the row says "Thinking"
// and shimmers, and says "Thought" once it is not. Open starts it open.
// OnOpenChange is called when the user opens or closes it.
type ReasoningProps struct {
	Text         string
	Active, Open bool
	OnOpenChange func(bool)
}

// Reasoning is a model's thinking in an agent's timeline: one quiet line that
// opens to show the whole of it.
type Reasoning struct {
	ui                     *UI
	root, header, label    *Widget
	preview, body, scroll  *Widget
	view                   *MarkdownView
	text, accessible       string
	active                 bool
	stale                  bool    // the text changed before the view was mounted
	follow                 bool    // the reader is at the newest text
	lastY                  float64 // where the reader was, to tell up from down
	inLayout, programmatic bool
}

// The header lines up with a ToolCall's: its padding, its icon and the gap
// after it. The body is indented by the same amount, so the reasoning starts
// under the word "Thinking".
const (
	reasoningPadX   = 10
	reasoningIcon   = 14
	reasoningGap    = 8
	reasoningIndent = reasoningPadX + reasoningIcon + reasoningGap
	// reasoningHeight is the most the open reasoning grows before it scrolls.
	reasoningHeight = 384
	// reasoningFollow is how near the end, in logical pixels, the reader must be
	// for the reasoning to keep the newest text in view as it streams.
	reasoningFollow = 4
	// reasoningPreviewSource and reasoningPreviewRunes bound the work of the
	// one-line preview, which is made again on every streamed delta.
	reasoningPreviewSource = 8192
	reasoningPreviewRunes  = 400
)

// AddReasoning is NewReasoning followed by AddTree.
func (ui *UI) AddReasoning(id string, props ReasoningProps) (*Reasoning, error) {
	return addMounted[*Reasoning](ui, idNewReasoning(id, props))
}

// NewReasoning is a row for a model's reasoning in an agent's timeline. Closed,
// it is one line: a brain icon, "Thinking" while Active, with a shimmer, or
// "Thought" once done, then the start of the reasoning as plain muted text, cut
// short to fit, and a chevron. Pointer, Enter and Space open it, to show the
// reasoning as Markdown in the muted colour, under the label. Long reasoning
// scrolls beyond a bounded height, and while it is Active and open it keeps the
// newest text in view, unless the reader has scrolled up to read. BindOpen
// opens and closes it. Use Into to reach its *Reasoning:
//
//	var thought *fluidui.Reasoning
//	fluidui.NewReasoning(fluidui.ReasoningProps{Active: true}).Into(&thought)
//	// as deltas stream in
//	thought.AppendText(delta)
//	// when the model stops thinking
//	thought.SetActive(false)
func NewReasoning(props ReasoningProps) Element {
	return idNewReasoning(placeholderID(), props)
}

// idNewReasoning is NewReasoning with the ID it is given.
func idNewReasoning(id string, props ReasoningProps) Element {
	if id == "" {
		return failedElement(id, fmt.Errorf("reasoning requires an ID"))
	}
	c := &Reasoning{ui: unmounted, text: props.Text, active: props.Active, follow: true}
	c.root = &Widget{ID: id, Kind: CollapsibleKind, Open: props.Open,
		Flex: &FlexStyle{Direction: Column, Width: Percent(100), NoShrink: true},
		OnEvent: func(e Event) {
			open, ok := e.Value.(bool)
			if e.Type != OpenChange || !ok {
				return
			}
			if open {
				// Opening shows the newest text of reasoning still under way.
				c.follow = true
			}
			if props.OnOpenChange != nil {
				props.OnOpenChange(open)
			}
		}}

	// The header is the collapsible's trigger: the engine opens and closes the
	// body, restores focus and reports OpenChange. OnKey only makes it a stop.
	c.header = &Widget{ID: id + "::header", Kind: FlexKind, Trigger: id,
		Flex: &FlexStyle{Direction: Row, AlignItems: AlignCenter, Gap: reasoningGap, MinHeight: Px(32), Width: Percent(100),
			Padding: Edges{Top: 6, Right: reasoningPadX, Bottom: 6, Left: reasoningPadX}, NoShrink: true},
		OnKey:         func(Key, Modifiers) bool { return false },
		Accessibility: &AccessibilityOptions{Role: AccessibilityButton, Label: &c.accessible}}
	c.header.component = &componentHooks{paint: func(r *Renderer, w *Widget, b Rect) { paintAgentRowHeader(c.ui, r, w, b) }}
	icon := &Widget{ID: id + "::icon", Kind: CustomKind,
		Flex: &FlexStyle{Width: Px(reasoningIcon), Height: Px(reasoningIcon), NoShrink: true}, Accessibility: &AccessibilityOptions{Role: AccessibilityPresentation}}
	icon.Paint = func(r *Renderer, b Rect) {
		_ = r.DrawIcon(b, lucide.Brain, IconOptions{Color: r.Theme.MutedForeground})
	}
	c.label = &Widget{ID: id + "::label", Kind: TextKind, Size: 13, Weight: 500,
		Flex: &FlexStyle{NoShrink: true}, Accessibility: &AccessibilityOptions{Role: AccessibilityPresentation}}
	c.preview = &Widget{ID: id + "::preview", Kind: TextKind, Size: 13, Tone: ToneMuted, Truncate: true,
		Flex: &FlexStyle{Grow: 1, Shrink: 1, Basis: Px(0), MinWidth: Px(0)}, Accessibility: &AccessibilityOptions{Role: AccessibilityPresentation}}
	chevron := &Widget{ID: id + "::chevron", Kind: CustomKind,
		Flex: &FlexStyle{Width: Px(reasoningIcon), Height: Px(reasoningIcon), NoShrink: true}, Accessibility: &AccessibilityOptions{Role: AccessibilityPresentation}}
	chevron.Paint = func(r *Renderer, b Rect) {
		if c.scroll.Hidden {
			// With no reasoning yet there is nothing to open.
			return
		}
		glyph := lucide.ChevronRight
		if c.root.Open {
			glyph = lucide.ChevronDown
		}
		_ = r.DrawIcon(b, glyph, IconOptions{Color: r.Theme.MutedForeground})
	}

	markdown := idNewMarkdownView(id+"::text", MarkdownViewOptions{Text: props.Text, AutoHeight: true,
		Padding: &Edges{Left: reasoningIndent, Right: reasoningPadX}}).Into(&c.view)
	// The reasoning is quieter than an answer: the view paints in the muted
	// colour, and its headings are bold lines of body text.
	quietMarkdownHeadings(c.view.document.blocks)
	paint := c.view.content.component.paint
	c.view.content.component.paint = func(r *Renderer, w *Widget, b Rect) {
		theme := r.Theme
		r.Theme.Foreground = r.Theme.MutedForeground
		defer func() { r.Theme = theme }()
		paint(r, w, b)
	}
	// The scroll area is as tall as the reasoning, up to reasoningHeight.
	c.scroll = &Widget{ID: id + "::scroll", Kind: ScrollAreaKind, Bounds: Rect{W: 300, H: 200},
		Flex: &FlexStyle{Width: Percent(100), NoShrink: true},
		OnEvent: func(e Event) {
			if e.Type == Scroll {
				c.scrolled()
			}
		}}
	c.scroll.component = &componentHooks{
		measure: func(ui *UI, _ *Widget, width, _ float64) (float64, float64) {
			_, height := ui.intrinsic(c.view.root, width, math.Inf(1))
			return width, min(height, reasoningHeight)
		},
		beforeLayout: func(*UI, *Widget) { c.inLayout = true },
		afterLayout:  func(*UI, *Widget) { c.afterLayout() },
	}
	c.body = &Widget{ID: id + "::body", Kind: CollapsibleContentKind,
		Flex: &FlexStyle{Direction: Column, Width: Percent(100), Padding: Edges{Top: 2, Bottom: 6}}}
	c.refresh()
	tree := Element{Widget: c.root, Children: []Element{
		{Widget: c.header, Children: []Element{{Widget: icon}, {Widget: c.label}, {Widget: c.preview}, {Widget: chevron}}},
		{Widget: c.body, Children: []Element{{Widget: c.scroll, Children: []Element{markdown}}}},
	}}
	return mounted(tree, c, func(ui *UI) { c.ui = ui }, func(*UI) error { return c.sync() })
}

// Root returns the row's collapsible widget.
func (c *Reasoning) Root() *Widget { return c.root }

// Text returns the reasoning, in Markdown.
func (c *Reasoning) Text() string { return c.text }

// SetText replaces the reasoning.
func (c *Reasoning) SetText(text string) {
	c.text = text
	c.changed()
}

// AppendText adds a delta to the end of the reasoning, as a model streams it.
func (c *Reasoning) AppendText(delta string) {
	if delta == "" {
		return
	}
	c.text += delta
	c.changed()
}

// Active reports whether the model is still thinking.
func (c *Reasoning) Active() bool { return c.active }

// SetActive says whether the model is still thinking: "Thinking", with a
// shimmer, or "Thought". A row that is not active asks for no frames.
func (c *Reasoning) SetActive(active bool) {
	c.active = active
	c.refresh()
}

// Open reports whether the row shows the whole reasoning.
func (c *Reasoning) Open() bool { return c.root.Open }

// SetOpen opens or closes the row, as the user would, so OnOpenChange is called.
func (c *Reasoning) SetOpen(open bool) {
	if !c.mounted() {
		c.root.Open = open
		return
	}
	_ = c.ui.SetCollapsibleOpen(c.root.ID, open)
}

func (c *Reasoning) mounted() bool {
	return c.ui != unmounted && c.ui.byID[c.root.ID] == c.root
}

func (c *Reasoning) changed() {
	c.stale = true
	if c.mounted() {
		_ = c.sync()
	}
	c.refresh()
}

// sync gives the Markdown view the reasoning, which it can take only once it
// is mounted.
func (c *Reasoning) sync() error {
	if !c.stale {
		return nil
	}
	c.stale = false
	if err := c.view.SetText(c.text); err != nil {
		return err
	}
	quietMarkdownHeadings(c.view.document.blocks)
	return nil
}

// quietMarkdownHeadings turns headings into bold paragraphs, so that a heading
// in a model's reasoning reads as a line of it rather than a title.
func quietMarkdownHeadings(blocks []markdownBlock) {
	for i := range blocks {
		block := &blocks[i]
		if block.kind == markdownHeading {
			block.kind = markdownParagraph
			for j := range block.spans {
				block.spans[j].bold = true
			}
		}
		quietMarkdownHeadings(block.children)
		for _, item := range block.items {
			quietMarkdownHeadings(item.blocks)
		}
	}
}

func (c *Reasoning) refresh() {
	word := "Thought"
	if c.active {
		word = "Thinking"
	}
	c.label.Text = word
	c.label.setShimmer(c.active)
	c.preview.Text = reasoningPreview(c.text)
	c.scroll.Hidden = strings.TrimSpace(c.text) == ""
	c.accessible = word
	c.header.Accessibility.Description = c.preview.Text
	c.header.Accessibility.Busy = c.active
	c.root.Accessibility = &AccessibilityOptions{Role: AccessibilityGroup, Label: &c.accessible}
}

// maximum is how far the reasoning scrolls.
func (c *Reasoning) maximum() float64 { return c.ui.scrollLimits(c.scroll).Y }

// scrolled hears the reader move the reasoning. Any move up stops it
// following the newest text, however small, so that a slow swipe can leave the
// end; a move that comes back to the end starts it again.
func (c *Reasoning) scrolled() {
	if c.inLayout || c.programmatic {
		return
	}
	y := c.scroll.ScrollY
	switch {
	case y < c.lastY-.01:
		c.follow = false
	case c.maximum()-y <= reasoningFollow:
		c.follow = true
	}
	c.lastY = y
}

// afterLayout keeps the newest text in view while the model is thinking and
// the reader has not scrolled up.
func (c *Reasoning) afterLayout() {
	defer func() { c.inLayout, c.lastY = false, c.scroll.ScrollY }()
	if !c.active || !c.follow || !c.root.Open {
		return
	}
	end := c.maximum()
	if math.Abs(end-c.scroll.ScrollY) < .5 {
		return
	}
	c.programmatic = true
	defer func() { c.programmatic = false }()
	_ = c.ui.ScrollTo(c.scroll.ID, 0, end)
}

// reasoningPreview flattens the start of Markdown into one line of plain text:
// the words of each block, without emphasis, headings, code fences or link
// destinations, with whitespace collapsed.
func reasoningPreview(source string) string {
	if len(source) > reasoningPreviewSource {
		cut := reasoningPreviewSource
		for cut > 0 && !utf8.RuneStart(source[cut]) {
			cut--
		}
		source = source[:cut]
	}
	var b strings.Builder
	spans := func(spans []markdownInline) {
		for _, span := range spans {
			if !span.html {
				b.WriteString(span.text)
			}
		}
		b.WriteByte(' ')
	}
	var blocks func([]markdownBlock)
	blocks = func(list []markdownBlock) {
		for _, block := range list {
			switch block.kind {
			case markdownParagraph, markdownHeading:
				spans(block.spans)
			case markdownCode:
				b.WriteString(strings.Join(block.code, " "))
				b.WriteByte(' ')
			case markdownQuote:
				blocks(block.children)
			case markdownList:
				for _, item := range block.items {
					blocks(item.blocks)
				}
			case markdownTable:
				if block.table != nil {
					for _, cell := range block.table.header {
						spans(cell.spans)
					}
					for _, row := range block.table.rows {
						for _, cell := range row {
							spans(cell.spans)
						}
					}
				}
			}
		}
	}
	blocks(parseMarkdown(source).blocks)
	preview := strings.Join(strings.Fields(b.String()), " ")
	if utf8.RuneCountInString(preview) > reasoningPreviewRunes {
		preview = string([]rune(preview)[:reasoningPreviewRunes])
	}
	return preview
}

// paintAgentRowHeader shows a timeline row's hover and keyboard focus, as a
// control shows its own.
func paintAgentRowHeader(ui *UI, r *Renderer, w *Widget, b Rect) {
	enabled := ui.enabled(w)
	radius := r.Theme.Corner(RadiusMD)
	if enabled && ui.hover == w.ID {
		r.Fill(b, radius, alpha(r.Theme.Foreground, .05))
	}
	if enabled && ui.focused == w.ID && ui.focusVisible {
		r.Border(b.Inset(1), max(0, radius-1), 2, r.Theme.Ring)
	}
}
