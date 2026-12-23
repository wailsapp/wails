package fluidui

import (
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/wailsapp/wails/v3/pkg/fluidui/lucide"
)

// PromptInputProps configures a PromptInput, the composer of a chat with an
// agent. Value is the starting draft and Placeholder shows while it is empty.
// SubmitLabel and StopLabel name the buttons, "Send" and "Stop" by default.
// MinRows and MaxRows bound the field's height, 2 and 10 lines by default:
// it grows with what is typed, then scrolls.
//
// Enter submits and Shift+Enter starts a new line. Submitting needs text other
// than white space, a composer that is not Busy or disabled, and no input method
// composition in progress, so Enter that confirms a composition only confirms
// it. On submit the field clears and OnSubmit gets the text without its
// surrounding white space. While Busy the Send button gives way to Stop, which
// calls OnStop; the draft can still be edited. OnChange is called for every change to
// the text, the clearing on submit included. Footer is a row of elements left of
// the buttons, for hints or a model picker.
type PromptInputProps struct {
	Placeholder      string
	Value            string
	SubmitLabel      string
	StopLabel        string
	Busy             bool
	Disabled         bool
	MinRows, MaxRows int
	OnSubmit         func(text string)
	OnStop           func()
	OnChange         func(string)
	Footer           []Element
}

// PromptInput is a multi-line composer with Send and Stop buttons. It edits with
// the toolkit's textarea, so selection, clipboard, undo and input methods work
// as in any text field.
type PromptInput struct {
	ui                  *UI
	root, field         *Widget
	submit, stop        *Widget
	busy                bool
	minRows, maxRows    int
	onSubmit            func(string)
	onStop              func()
	label               string
	wrapWidth, wrapSize float64
	wrapText            string
	wrapRows            int
}

// promptInputInsets is the space around the text inside the composer's field.
var promptInputInsets = Edges{Top: 4, Right: 6, Bottom: 4, Left: 6}

// AddPromptInput is NewPromptInput followed by AddTree.
func (ui *UI) AddPromptInput(id string, props PromptInputProps) (*PromptInput, error) {
	return addMounted[*PromptInput](ui, idNewPromptInput(id, props))
}

// NewPromptInput is a chat composer: a framed field that grows with its text,
// over a row of Footer elements and a Send button, or Stop while Busy.
// BindValue binds the field's text as it does a Textarea's, and BindEnabled
// enables the whole composer. Use Into to reach its *PromptInput:
//
//	var prompt *fluidui.PromptInput
//	fluidui.NewPromptInput(fluidui.PromptInputProps{
//		Placeholder: "Ask Claude to change something…",
//		OnSubmit:    func(text string) { prompt.SetBusy(true); go run(text) },
//		OnStop:      cancel,
//	}).Into(&prompt)
func NewPromptInput(props PromptInputProps) Element {
	return idNewPromptInput(placeholderID(), props)
}

// idNewPromptInput is NewPromptInput with the ID it is given.
func idNewPromptInput(id string, props PromptInputProps) Element {
	minRows, maxRows := props.MinRows, props.MaxRows
	if minRows == 0 {
		minRows = 2
	}
	if maxRows == 0 {
		maxRows = max(10, minRows)
	}
	switch {
	case id == "":
		return failedElement(id, fmt.Errorf("prompt input requires an ID"))
	case minRows < 1 || maxRows < minRows:
		return failedElement(id, fmt.Errorf("prompt input rows must satisfy 1 <= MinRows <= MaxRows, not %d and %d", props.MinRows, props.MaxRows))
	}
	submitLabel, stopLabel := strings.TrimSpace(props.SubmitLabel), strings.TrimSpace(props.StopLabel)
	if submitLabel == "" {
		submitLabel = "Send"
	}
	if stopLabel == "" {
		stopLabel = "Stop"
	}
	p := &PromptInput{ui: unmounted, busy: props.Busy, minRows: minRows, maxRows: maxRows, onSubmit: props.OnSubmit, onStop: props.OnStop}
	p.label = strings.TrimSpace(props.Placeholder)
	if p.label == "" {
		p.label = "Prompt"
	}
	p.root = &Widget{ID: id, Kind: FlexKind, Disabled: props.Disabled,
		Flex: &FlexStyle{Direction: Column, Gap: 6, Width: Percent(100), Padding: AllEdges(8), NoShrink: true},
		// The field follows the keyboard: its growth must not trail the caret.
		LayoutGroup:   &Transition{},
		Accessibility: &AccessibilityOptions{Role: AccessibilityGroup, Label: &p.label}}
	p.root.component = &componentHooks{name: "prompt input", paint: func(r *Renderer, _ *Widget, b Rect) { p.paint(r, b) },
		// A bound Ref can change the text without an edit; Send follows it here. The
		// line count is measured afresh each layout, as a measurer, skin, font or
		// text scale can change between them.
		beforeLayout: func(*UI, *Widget) {
			p.refresh()
			p.wrapRows = 0
		}}

	p.field = &Widget{ID: id + "::input", Kind: TextareaKind, Text: props.Value, Placeholder: props.Placeholder,
		Flex: &FlexStyle{Width: Percent(100), Padding: promptInputInsets, NoShrink: true},
		// The composer's frame is the field's.
		PaintFrame:    func(*Renderer, *Widget, ControlState) bool { return true },
		Accessibility: &AccessibilityOptions{Label: &p.label}}
	p.field.cursor = utf8.RuneCountInString(props.Value)
	p.field.selectionAnchor = p.field.cursor
	p.field.component = &componentHooks{measure: p.measure}
	p.field.OnKey = p.key
	p.field.OnEvent = func(e Event) {
		if e.Type == Change {
			p.refresh()
			if props.OnChange != nil {
				text, _ := e.Value.(string)
				props.OnChange(text)
			}
		}
	}

	p.submit = &Widget{ID: id + "::submit", Kind: ButtonKind, Text: submitLabel, Variant: Default,
		Icons: IconSlots{Leading: lucide.Send}, Flex: &FlexStyle{NoShrink: true}}
	p.submit.OnEvent = func(e Event) {
		if e.Type == Click {
			p.Submit()
		}
	}
	p.stop = &Widget{ID: id + "::stop", Kind: ButtonKind, Text: stopLabel, Variant: Secondary,
		Icons: IconSlots{Leading: lucide.Square}, Flex: &FlexStyle{NoShrink: true}}
	p.stop.OnEvent = func(e Event) {
		if e.Type == Click && p.busy && p.onStop != nil {
			p.onStop()
		}
	}
	footer := Element{Widget: &Widget{ID: id + "::footer", Kind: FlexKind,
		Flex: &FlexStyle{Direction: Row, AlignItems: AlignCenter, Gap: 8, Width: Percent(100), NoShrink: true}}}
	footer.Children = append(footer.Children, props.Footer...)
	footer.Children = append(footer.Children,
		Element{Widget: &Widget{ID: id + "::spacer", Kind: FlexKind, Flex: &FlexStyle{Grow: 1, MinWidth: Px(0)}}},
		Element{Widget: p.stop}, Element{Widget: p.submit})
	p.refresh()
	tree := Element{Widget: p.root, Children: []Element{{Widget: p.field}, footer}}
	return mounted(tree, p, func(ui *UI) { p.ui = ui }, nil)
}

func (p *PromptInput) valueField() *Widget { return p.field }

// Root returns the composer's frame.
func (p *PromptInput) Root() *Widget { return p.root }

// Value returns the draft as typed, surrounding white space included.
func (p *PromptInput) Value() string { return p.field.Text }

// SetValue replaces the draft and puts the caret at its end. OnChange is called and a
// bound Ref is updated.
func (p *PromptInput) SetValue(value string) {
	if p.field.Text == value {
		return
	}
	p.replace(value)
}

// Busy reports whether the agent is working, so Stop shows instead of Send.
func (p *PromptInput) Busy() bool { return p.busy }

// SetBusy shows Stop instead of Send while the agent works, and back. Keyboard
// focus on the button that goes moves to Stop, or back to the field.
func (p *PromptInput) SetBusy(busy bool) {
	if p.busy == busy {
		return
	}
	p.busy = busy
	p.refresh()
	if p.ui.byID[p.root.ID] != p.root {
		return
	}
	switch {
	case busy && p.ui.focused == p.submit.ID:
		p.ui.setFocus(p.stop, p.ui.focusVisible)
	case !busy && p.ui.focused == p.stop.ID:
		p.ui.setFocus(p.field, p.ui.focusVisible)
	}
}

// Focus puts the keyboard in the field, with the caret after the draft unless
// the field already had the keyboard.
func (p *PromptInput) Focus() error {
	if p.ui.byID[p.field.ID] != p.field {
		return fmt.Errorf("prompt input %q is not registered", p.root.ID)
	}
	if p.ui.focused == p.field.ID {
		return nil
	}
	if err := p.ui.Focus(p.field.ID); err != nil {
		return err
	}
	p.field.cursor = utf8.RuneCountInString(p.field.Text)
	p.field.selectionAnchor = p.field.cursor
	p.ui.textEditReveal(p.field)
	return nil
}

// Submit does what Enter does: unless the composer is Busy, disabled or empty,
// it clears the field and calls OnSubmit with the trimmed text. It reports
// whether it did.
func (p *PromptInput) Submit() bool {
	text := strings.TrimSpace(p.field.Text)
	if p.busy || text == "" || p.ui.byID[p.field.ID] != p.field || !p.ui.enabled(p.field) {
		return false
	}
	p.replace("")
	// A click on Send leaves the keyboard on a button that is now disabled.
	if p.ui.focused == p.submit.ID || p.ui.focused == p.stop.ID {
		p.ui.setFocus(p.field, p.ui.focusVisible)
	}
	if p.onSubmit != nil {
		p.onSubmit(text)
	}
	return true
}

// replace sets the field's text as an edit would, so its bindings and OnChange
// hear it, without leaving an input method composition behind.
func (p *PromptInput) replace(value string) {
	p.ui.cancelWidgetTextInput(p.field)
	p.field.Text = value
	p.field.cursor = utf8.RuneCountInString(value)
	p.field.selectionAnchor = p.field.cursor
	if p.ui.byID[p.field.ID] == p.field {
		p.ui.textEditReveal(p.field)
		p.ui.emit(p.field, Change, value)
		return
	}
	p.refresh()
}

// key submits on Enter. Shift+Enter is the textarea's new line. Enter during an
// input method composition belongs to the input method, which commits the text.
func (p *PromptInput) key(key Key, mods Modifiers) bool {
	if key != KeyEnter && key != KeyNumpadEnter || mods.Shift || mods.Alt {
		return false
	}
	if _, _, composing := p.ui.compositionRange(p.field); composing {
		return true // the input method commits the text; Enter adds nothing of its own
	}
	p.Submit()
	return true // a busy or empty composer does not take Enter as a new line either
}

func (p *PromptInput) refresh() {
	p.stop.Hidden, p.submit.Hidden = !p.busy, p.busy
	p.submit.Disabled = strings.TrimSpace(p.field.Text) == ""
	p.root.Accessibility.Busy = p.busy
}

// measure makes the field as tall as its wrapped text at the width it is given,
// between MinRows and MaxRows lines, in the type the textarea will draw.
func (p *PromptInput) measure(ui *UI, w *Widget, width, _ float64) (float64, float64) {
	if !finite(width) || width <= 0 {
		width = 320
	}
	size, lineHeight := ui.editorTypography(w, ui.Viewport.W)
	lineHeight *= ui.TextScale()
	across := promptInputInsets.Left + promptInputInsets.Right
	rows := p.rows(ui, w, max(1, width-across), size)
	rows = min(max(rows, p.minRows), p.maxRows)
	return width, float64(rows)*lineHeight + promptInputInsets.Top + promptInputInsets.Bottom
}

// rows counts the field's lines as the textarea breaks them, remembering the
// last answer: layout asks more than once a frame.
func (p *PromptInput) rows(ui *UI, w *Widget, width, size float64) int {
	if p.wrapText == w.Text && p.wrapWidth == width && p.wrapSize == size && p.wrapRows > 0 {
		return p.wrapRows
	}
	lines := wrapMeasuredText(w.Text, width, componentTextMeasurer(ui, w, size, 400))
	p.wrapText, p.wrapWidth, p.wrapSize, p.wrapRows = w.Text, width, size, max(1, len(lines))
	return p.wrapRows
}

// paint draws the composer's frame, ringed while the field has the keyboard.
func (p *PromptInput) paint(r *Renderer, b Rect) {
	radius := r.Theme.Corner(RadiusLG)
	r.Fill(b, radius, r.Theme.Card)
	border := r.Theme.Input
	if p.ui.focused == p.field.ID && p.ui.enabled(p.field) {
		border = r.Theme.Ring
	}
	r.Border(b, radius, 1, border)
}
