package fluidui

import (
	"fmt"
	"strings"

	"github.com/wailsapp/wails/v3/pkg/fluidui/lucide"
	"github.com/wailsapp/wails/v3/pkg/fluidui/syntax"
)

// ToolCallStatus is where an agent's tool call has got to.
type ToolCallStatus string

// The empty status is ToolCallRunning: a call is running until it reports.
const (
	ToolCallRunning   ToolCallStatus = "running"
	ToolCallSucceeded ToolCallStatus = "succeeded"
	ToolCallFailed    ToolCallStatus = "failed"
)

// ToolCallProps configures a ToolCall. Name is the tool, such as Bash or Edit,
// and is required. Summary is one line about this call, such as the command or
// the file, cut short to fit. Input and Output are shown when the row is open,
// each only when it has text, highlighted in InputLanguage and OutputLanguage:
// syntax.JSON for arguments, syntax.Diff for an edit. Open starts the row open.
// OnOpenChange is called when the user opens or closes it. Quiet drops the card from a
// closed row, leaving the line and its hover, for timelines with many calls;
// an open row is framed either way.
type ToolCallProps struct {
	Name, Summary                 string
	Status                        ToolCallStatus
	Input, Output                 string
	InputLanguage, OutputLanguage syntax.Language
	Open, Quiet                   bool
	OnOpenChange                  func(bool)
}

// ToolCall is one tool call in an agent's timeline: a compact row that opens
// to show what went in and what came out.
type ToolCall struct {
	ui                       *UI
	root, header             *Widget
	spinner, icon            *Widget
	summary                  *Widget
	output, outputLabel      *Widget
	input                    *Widget
	inputView, outputView    *TextView
	name, summaryText, label string
	status                   ToolCallStatus
}

// toolCallCodeHeight is the most an input or output block grows before it
// scrolls, in logical pixels.
const toolCallCodeHeight = 240

// AddToolCall is NewToolCall followed by AddTree.
func (ui *UI) AddToolCall(id string, props ToolCallProps) (*ToolCall, error) {
	return addMounted[*ToolCall](ui, idNewToolCall(id, props))
}

// NewToolCall is a row for one tool call of an agent. Closed, it is one line: a
// spinner while the call runs and a check or a cross once it has succeeded or
// failed, the tool's name in monospace, the summary, muted, and a chevron.
// Pointer, Enter and Space open it, to show Input and Output in read-only
// monospace blocks that scroll beyond a bounded height. A failed call's output
// is framed in the destructive colour. BindOpen opens and closes it, and
// BindEnabled disables its row. Use Into to reach its *ToolCall:
//
//	var call *fluidui.ToolCall
//	fluidui.NewToolCall(fluidui.ToolCallProps{Name: "Bash", Summary: "go test ./...",
//		Input: `{"command": "go test ./..."}`, InputLanguage: syntax.JSON}).Into(&call)
//	// when the result arrives
//	call.SetOutput(result)
//	call.SetStatus(fluidui.ToolCallSucceeded)
func NewToolCall(props ToolCallProps) Element {
	return idNewToolCall(placeholderID(), props)
}

// idNewToolCall is NewToolCall with the ID it is given.
func idNewToolCall(id string, props ToolCallProps) Element {
	status, err := validToolCallStatus(props.Status)
	switch {
	case id == "":
		err = fmt.Errorf("tool call requires an ID")
	case strings.TrimSpace(props.Name) == "":
		err = fmt.Errorf("tool call %q requires a name", id)
	case !props.InputLanguage.Valid():
		err = fmt.Errorf("unknown syntax language %q", props.InputLanguage)
	case !props.OutputLanguage.Valid():
		err = fmt.Errorf("unknown syntax language %q", props.OutputLanguage)
	}
	if err != nil {
		return failedElement(id, err)
	}
	c := &ToolCall{ui: unmounted, name: props.Name, summaryText: props.Summary, status: status}
	c.root = &Widget{ID: id, Kind: CollapsibleKind, Open: props.Open,
		Flex:    &FlexStyle{Direction: Column, Width: Percent(100), NoShrink: true},
		OnEvent: elementValue(OpenChange, props.OnOpenChange)}
	quiet := props.Quiet
	c.root.component = &componentHooks{name: "tool call", paint: func(r *Renderer, w *Widget, b Rect) {
		if quiet && !w.Open {
			return
		}
		radius := r.Theme.Corner(RadiusMD)
		r.Fill(b, radius, r.Theme.Card)
		r.Border(b, radius, 1, r.Theme.Border)
	}}

	// The header is the collapsible's trigger: the engine opens and closes the
	// body, restores focus and reports OpenChange. OnKey only makes it a stop.
	c.header = &Widget{ID: id + "::header", Kind: FlexKind, Trigger: id,
		Flex: &FlexStyle{Direction: Row, AlignItems: AlignCenter, Gap: 8, MinHeight: Px(32), Width: Percent(100),
			Padding: Edges{Top: 6, Right: 10, Bottom: 6, Left: 10}, NoShrink: true},
		OnKey:         func(Key, Modifiers) bool { return false },
		Accessibility: &AccessibilityOptions{Role: AccessibilityButton, Label: &c.label}}
	c.header.component = &componentHooks{paint: func(r *Renderer, w *Widget, b Rect) { c.paintHeader(r, w, b) }}
	c.spinner = &Widget{ID: id + "::spinner", Kind: SpinnerKind,
		Flex: &FlexStyle{Width: Px(14), Height: Px(14), NoShrink: true}, Accessibility: &AccessibilityOptions{Role: AccessibilityPresentation}}
	c.icon = &Widget{ID: id + "::status", Kind: CustomKind,
		Flex: &FlexStyle{Width: Px(14), Height: Px(14), NoShrink: true}, Accessibility: &AccessibilityOptions{Role: AccessibilityPresentation}}
	c.icon.Paint = func(r *Renderer, b Rect) { c.paintStatus(r, b) }
	name := &Widget{ID: id + "::name", Kind: TextKind, Text: props.Name, Size: 13, Weight: 500, FontFamily: MonospaceFont, Truncate: true,
		// The name keeps its width, up to a share of the row, and the summary gives way.
		Flex: &FlexStyle{NoShrink: true, MaxWidth: Percent(45)}, Accessibility: &AccessibilityOptions{Role: AccessibilityPresentation}}
	c.summary = &Widget{ID: id + "::summary", Kind: TextKind, Text: props.Summary, Size: 13, Tone: ToneMuted, Truncate: true,
		Flex: &FlexStyle{Grow: 1, Shrink: 1, Basis: Px(0), MinWidth: Px(0)}, Accessibility: &AccessibilityOptions{Role: AccessibilityPresentation}}
	chevron := &Widget{ID: id + "::chevron", Kind: CustomKind,
		Flex: &FlexStyle{Width: Px(14), Height: Px(14), NoShrink: true}, Accessibility: &AccessibilityOptions{Role: AccessibilityPresentation}}
	chevron.Paint = func(r *Renderer, b Rect) {
		glyph := lucide.ChevronRight
		if c.root.Open {
			glyph = lucide.ChevronDown
		}
		_ = r.DrawIcon(b, glyph, IconOptions{Color: r.Theme.MutedForeground})
	}

	var input, output Element
	input, c.input, _, c.inputView = toolCallBlock(id+"::input", "Input", props.Input, props.InputLanguage)
	output, c.output, c.outputLabel, c.outputView = toolCallBlock(id+"::output", "Output", props.Output, props.OutputLanguage)
	body := Element{Widget: &Widget{ID: id + "::body", Kind: CollapsibleContentKind,
		Flex: &FlexStyle{Direction: Column, Gap: 10, Padding: Edges{Top: 2, Right: 10, Bottom: 10, Left: 10}}}, Children: []Element{input, output}}
	c.refresh()
	tree := Element{Widget: c.root, Children: []Element{
		{Widget: c.header, Children: []Element{{Widget: c.spinner}, {Widget: c.icon}, {Widget: name}, {Widget: c.summary}, {Widget: chevron}}},
		body,
	}}
	return mounted(tree, c, func(ui *UI) { c.ui = ui }, nil)
}

// toolCallBlock is a labelled, framed, read-only code block: the block, its
// label and its text view. It is hidden while it has no text.
func toolCallBlock(id, label, text string, language syntax.Language) (Element, *Widget, *Widget, *TextView) {
	caption := &Widget{ID: id + "::label", Kind: TextKind, Text: label, Size: 11, Weight: 600, Tone: ToneMuted, Flex: &FlexStyle{NoShrink: true}}
	var view *TextView
	code := idNewTextView(id+"::text", TextViewOptions{Text: text, Language: language,
		Flex: &FlexStyle{Width: Percent(100), Height: Px(toolCallCodeLines(text)), NoShrink: true}}).Into(&view)
	frame := &Widget{ID: id + "::frame", Kind: FlexKind, Flex: &FlexStyle{Direction: Column, Width: Percent(100), NoShrink: true}}
	frame.component = &componentHooks{clip: true, paint: func(r *Renderer, _ *Widget, b Rect) {
		radius := r.Theme.Corner(RadiusSM)
		r.Fill(b, radius, alpha(r.Theme.Muted, .6))
		border := r.Theme.Border
		if caption.Tone == ToneDestructive {
			border = r.Theme.Destructive
		}
		r.Border(b, radius, 1, border)
	}}
	block := &Widget{ID: id, Kind: FlexKind, Hidden: text == "",
		Flex: &FlexStyle{Direction: Column, Gap: 4, Width: Percent(100), NoShrink: true}}
	return Element{Widget: block, Children: []Element{{Widget: caption}, {Widget: frame, Children: []Element{code}}}}, block, caption, view
}

// toolCallCodeLines is the height of a block of text, up to toolCallCodeHeight.
func toolCallCodeLines(text string) float64 {
	return min(float64(strings.Count(text, "\n")+1)*22+16, toolCallCodeHeight)
}

func validToolCallStatus(status ToolCallStatus) (ToolCallStatus, error) {
	switch status {
	case "":
		return ToolCallRunning, nil
	case ToolCallRunning, ToolCallSucceeded, ToolCallFailed:
		return status, nil
	}
	return ToolCallRunning, fmt.Errorf("invalid tool call status %q", status)
}

// Root returns the row's collapsible widget.
func (c *ToolCall) Root() *Widget { return c.root }

// Status returns where the call has got to.
func (c *ToolCall) Status() ToolCallStatus { return c.status }

// SetStatus changes the status icon and the accessible name. An unknown status
// is ignored.
func (c *ToolCall) SetStatus(status ToolCallStatus) {
	if status, err := validToolCallStatus(status); err == nil {
		c.status = status
		c.refresh()
	}
}

// Output returns the call's output.
func (c *ToolCall) Output() string { return c.outputView.Text() }

// SetOutput replaces the output, which appears once it has text, as a result
// streams in. It keeps the reader's scroll position.
func (c *ToolCall) SetOutput(output string) {
	c.setBlock(c.output, c.outputView, output)
}

// SetSummary replaces the one-line summary, such as "3 files changed" once a
// call is done.
func (c *ToolCall) SetSummary(summary string) {
	c.summaryText, c.summary.Text = summary, summary
	c.refresh()
}

// Open reports whether the row is open.
func (c *ToolCall) Open() bool { return c.root.Open }

// SetOpen opens or closes the row, as the user would, so OnOpenChange is called.
func (c *ToolCall) SetOpen(open bool) {
	if c.ui.byID[c.root.ID] != c.root {
		c.root.Open = open
		return
	}
	_ = c.ui.SetCollapsibleOpen(c.root.ID, open)
}

func (c *ToolCall) setBlock(block *Widget, view *TextView, text string) {
	view.setText(text)
	view.root.Flex.Height = Px(toolCallCodeLines(text))
	block.Hidden = text == ""
}

func (c *ToolCall) refresh() {
	running := c.status == ToolCallRunning
	c.spinner.Hidden, c.icon.Hidden = !running, running
	c.outputLabel.Tone = ToneMuted
	if c.status == ToolCallFailed {
		c.outputLabel.Tone = ToneDestructive
	}
	c.label = c.name + ", " + string(c.status)
	c.header.Accessibility.Description = c.summaryText
	c.root.Accessibility = &AccessibilityOptions{Role: AccessibilityGroup, Label: &c.label}
	c.header.Accessibility.Busy = running
}

func (c *ToolCall) paintStatus(r *Renderer, b Rect) {
	glyph, ink := lucide.Check, toneInk(ToneSuccess, r.Theme)
	if c.status == ToolCallFailed {
		glyph, ink = lucide.X, r.Theme.Destructive
	}
	_ = r.DrawIcon(b, glyph, IconOptions{Color: ink, StrokeWidth: 2.5})
}

// paintHeader shows the row's hover and keyboard focus, as a control shows its own.
func (c *ToolCall) paintHeader(r *Renderer, w *Widget, b Rect) {
	ui := c.ui
	enabled := ui.enabled(w)
	radius := r.Theme.Corner(RadiusMD)
	if enabled && ui.hover == w.ID {
		r.Fill(b, radius, alpha(r.Theme.Foreground, .05))
	}
	if enabled && ui.focused == w.ID && ui.focusVisible {
		r.Border(b.Inset(1), max(0, radius-1), 2, r.Theme.Ring)
	}
}
