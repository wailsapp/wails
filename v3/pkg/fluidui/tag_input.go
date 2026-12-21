package fluidui

import (
	"fmt"
	"strings"

	"github.com/wailsapp/wails/v3/pkg/fluidui/lucide"
)

// TagInputError reports a draft value rejected by validation. Value is the
// trimmed text the user attempted to add.
type TagInputError struct {
	Value string
	Err   error
}

func (e TagInputError) Error() string {
	if e.Err == nil {
		return fmt.Sprintf("invalid tag %q", e.Value)
	}
	return e.Err.Error()
}

func (e TagInputError) Unwrap() error { return e.Err }

// TagInputState is a detached snapshot of the accepted tags and the most recent
// validation errors. Slices are cloned and safe for the application to retain.
type TagInputState struct {
	Tags   []string
	Errors []TagInputError
}

// TagInputOptions configures a tokenised text control. Tags are values rather
// than widget children, so the application owns their meaning. Enter and any
// configured separator commit the draft; leaving the field commits it too.
//
// Separators defaults to a comma when nil. A non-nil empty slice allows only
// Enter to commit. Validate runs after trimming, duplicate and MaxTags checks.
// Duplicate comparison ignores case unless AllowDuplicates is set. All methods
// and callbacks belong on the UI update goroutine.
type TagInputOptions struct {
	ID, Parent      string
	Tags            []string
	Separators      []rune
	Placeholder     string
	Label           string
	Description     string
	MaxTags         int
	AllowDuplicates bool
	Disabled        bool
	Invalid         bool
	Validate        func(string) error
	OnChange        func(TagInputState)
	Flex            *FlexStyle
}

// TagInput is a retained tag field. Its chip buttons remove tags with pointer
// or keyboard activation; the draft input keeps ordinary text editing.
type TagInput struct {
	ui               *UI
	id               string
	options          TagInputOptions
	root, field      *Widget
	input, errorText *Widget
	tags             []string
	chips            []*Widget
	errors           []TagInputError
	picked           int
}

// AddTagInput mounts a tag input and returns its controller. Parent and Flex
// place the root; the field itself grows as chips wrap onto additional rows.
func (ui *UI) AddTagInput(options TagInputOptions) (*TagInput, error) {
	return addMounted[*TagInput](ui, idNewTagInput(options.ID, options))
}

// NewTagInput edits a list of short values shown as chips. Options.ID is replaced
// by id. Use Into to reach its *TagInput.
func NewTagInput(options TagInputOptions) Element {
	return idNewTagInput(placeholderID(), options)
}

// idNewTagInput is NewTagInput with the ID it is given.
func idNewTagInput(id string, options TagInputOptions) Element {
	if id == "" {
		return failedElement(id, fmt.Errorf("tag input requires an ID"))
	}
	options.ID = id
	if options.MaxTags < 0 {
		return failedElement(id, fmt.Errorf("tag input MaxTags must be nonnegative"))
	}
	label := strings.TrimSpace(options.Label)
	if label == "" {
		label = "Tags"
	}
	description := strings.TrimSpace(options.Description)
	t := &TagInput{ui: unmounted, id: id, options: options, picked: -1}
	t.options.Label = label
	t.root = &Widget{ID: options.ID, Parent: options.Parent, Kind: FlexKind,
		Flex: &FlexStyle{Direction: Column, Gap: 4}, Accessibility: &AccessibilityOptions{Role: AccessibilityGroup, Label: &t.options.Label, Description: description}}
	if options.Flex != nil {
		style := *options.Flex
		if style.Direction == Row {
			style.Direction = Column
		}
		t.root.Flex = &style
	}
	t.field = &Widget{ID: options.ID + "::field", Parent: options.ID, Kind: FlexKind,
		Flex: &FlexStyle{Direction: Row, Wrap: Wrap, AlignItems: AlignCenter, Gap: 6,
			Padding: Edges{Top: 5, Right: 8, Bottom: 5, Left: 8}, MinHeight: Px(36)}}
	inputID := options.ID + "::input"
	inputLabel := label
	t.input = &Widget{ID: inputID, Parent: t.field.ID, Kind: InputKind, Placeholder: options.Placeholder,
		Disabled: options.Disabled, Invalid: options.Invalid,
		Accessibility: &AccessibilityOptions{Role: AccessibilityText, Label: &inputLabel, Description: description},
		Flex:          &FlexStyle{Grow: 1, Basis: Px(0), MinWidth: Px(80), Height: Px(22), Order: 1000},
		PaintFrame:    func(*Renderer, *Widget, ControlState) bool { return true }}
	t.errorText = &Widget{ID: options.ID + "::error", Parent: options.ID, Kind: TextKind, Hidden: true, Size: 12,
		Accessibility: &AccessibilityOptions{Role: AccessibilityText}}
	t.errorText.PaintControl = func(r *Renderer, w *Widget, _ ControlState) bool {
		r.Text(w.Bounds, w.Text, 12, 400, r.Theme.Destructive, false)
		return true
	}

	// Container paint runs before children, so the frame sits behind chips and text.
	t.field.Paint = func(r *Renderer, b Rect) { t.paintField(r, b) }
	t.field.OnPointer = func(event PointerEvent) bool {
		if event.Phase == PointerPress && t.ui.available(t.input) {
			t.ui.setFocus(t.input, false)
			return true
		}
		return false
	}
	t.input.OnKey = func(key Key, mods Modifiers) bool { return t.key(key, mods) }
	t.input.OnEvent = func(event Event) {
		if event.Type == Blur {
			t.commitDraft()
		}
	}
	// Separator characters commit through the editor's text hook.
	t.input.component = &componentHooks{text: func(ui *UI, w *Widget, text string, mods Modifiers) {
		t.insertText(w, text)
	}}

	tree := Element{Widget: t.root, Children: []Element{{Widget: t.field, Children: []Element{{Widget: t.input}}}, {Widget: t.errorText}}}
	return mounted(tree, t, func(ui *UI) { t.ui = ui }, func(*UI) error {
		if err := t.setTags(options.Tags, true); err != nil {
			return err
		}
		t.refresh()
		return nil
	})
}

// Root returns the retained root widget.
func (t *TagInput) Root() *Widget { return t.root }

// Tags returns a copy of the accepted tags in display order.
func (t *TagInput) Tags() []string { return append([]string(nil), t.tags...) }

// Errors returns a copy of the current validation errors.
func (t *TagInput) Errors() []TagInputError { return append([]TagInputError(nil), t.errors...) }

// Error returns the most recent validation error, or nil.
func (t *TagInput) Error() error {
	if len(t.errors) == 0 {
		return nil
	}
	return t.errors[len(t.errors)-1]
}

// SetTags replaces the accepted tags after validation. It emits OnChange only
// when the slice actually changes.
func (t *TagInput) SetTags(tags []string) error { return t.setTags(tags, true) }

func (t *TagInput) setTags(tags []string, notify bool) error {
	next := make([]string, 0, len(tags))
	seen := make(map[string]bool, len(tags))
	for _, raw := range tags {
		tag := strings.TrimSpace(raw)
		if tag == "" {
			return fmt.Errorf("tag input tags must be nonempty")
		}
		if t.options.MaxTags > 0 && len(next) >= t.options.MaxTags {
			return fmt.Errorf("tag input accepts at most %d tags", t.options.MaxTags)
		}
		if !t.options.AllowDuplicates {
			key := strings.ToLower(tag)
			if seen[key] {
				return fmt.Errorf("duplicate tag %q", tag)
			}
			seen[key] = true
		}
		if t.options.Validate != nil {
			if err := t.options.Validate(tag); err != nil {
				return err
			}
		}
		next = append(next, tag)
	}
	changed := !equalStrings(t.tags, next)
	t.tags = next
	t.errors = nil
	t.picked = -1
	if changed {
		t.syncChips()
		if notify {
			t.notify()
		}
	} else {
		t.refresh()
	}
	return nil
}

// AddTag validates and appends a tag. Invalid values are retained in Errors
// and reported through OnChange; they never replace the current tags.
func (t *TagInput) AddTag(value string) error {
	tag := strings.TrimSpace(value)
	if tag == "" {
		return t.reject(tag, fmt.Errorf("tag cannot be empty"))
	}
	if t.options.MaxTags > 0 && len(t.tags) >= t.options.MaxTags {
		return t.reject(tag, fmt.Errorf("tag input accepts at most %d tags", t.options.MaxTags))
	}
	if !t.options.AllowDuplicates {
		for _, existing := range t.tags {
			if strings.EqualFold(existing, tag) {
				return t.reject(tag, fmt.Errorf("duplicate tag %q", existing))
			}
		}
	}
	if t.options.Validate != nil {
		if err := t.options.Validate(tag); err != nil {
			return t.reject(tag, err)
		}
	}
	t.tags = append(t.tags, tag)
	t.errors = nil
	t.picked = -1
	t.syncChips()
	t.notify()
	return nil
}

// RemoveTag removes the first exact tag and reports whether it existed.
func (t *TagInput) RemoveTag(value string) bool {
	for i, tag := range t.tags {
		if tag == value {
			return t.removeAt(i)
		}
	}
	return false
}

func (t *TagInput) removeAt(index int) bool {
	if index < 0 || index >= len(t.tags) {
		return false
	}
	hadFocus := t.ui.focused == t.id || t.ui.descendant(t.ui.byID[t.ui.focused], t.id)
	t.tags = append(t.tags[:index], t.tags[index+1:]...)
	t.errors = nil
	if t.picked >= index {
		t.picked--
	}
	if t.picked >= len(t.tags) {
		t.picked = len(t.tags) - 1
	}
	t.syncChips()
	t.notify()
	if hadFocus && t.ui.available(t.input) && t.ui.focused != t.input.ID {
		t.ui.setFocus(t.input, t.ui.focusVisible)
	}
	return true
}

func (t *TagInput) reject(value string, err error) error {
	t.errors = []TagInputError{{Value: value, Err: err}}
	t.refresh()
	t.notify()
	return err
}

func (t *TagInput) commitDraft() {
	if t.input == nil {
		return
	}
	value := strings.TrimSpace(t.input.Text)
	if value == "" {
		return
	}
	if err := t.AddTag(value); err != nil {
		return
	}
	t.clearDraft()
	if t.ui.available(t.input) && t.ui.focused == t.input.ID {
		t.ui.setFocus(t.input, t.ui.focusVisible)
	}
}

func (t *TagInput) clearDraft() {
	if t.input == nil {
		return
	}
	t.ui.cancelWidgetTextInput(t.input)
	t.input.Text, t.input.cursor, t.input.selectionAnchor = "", 0, 0
	t.input.editHistory = nil
}

// insertText handles committed text. Characters matching a separator split the
// draft and commit each completed token; all other text follows the normal
// selection-replacement and undo path.
func (t *TagInput) insertText(w *Widget, text string) { t.insertTextParts(w, text, false) }

func (t *TagInput) insertTextParts(w *Widget, text string, commitTail bool) {
	t.picked = -1
	separator := t.separators()
	var segment strings.Builder
	flush := func() {
		if segment.Len() == 0 {
			return
		}
		t.ui.replaceSelection(w, segment.String())
		segment.Reset()
	}
	for _, r := range text {
		if r == '\n' || r == '\r' || separator[r] {
			flush()
			t.commitDraft()
			continue
		}
		segment.WriteRune(r)
	}
	flush()
	if commitTail {
		t.commitDraft()
	}
	t.syncChips()
}

func (t *TagInput) separators() map[rune]bool {
	runes := t.options.Separators
	if runes == nil {
		runes = []rune{','}
	}
	separator := make(map[rune]bool, len(runes))
	for _, r := range runes {
		if r != '\n' && r != '\r' {
			separator[r] = true
		}
	}
	return separator
}

func (t *TagInput) key(key Key, mods Modifiers) bool {
	if mods.Control || mods.Meta {
		if key == KeyV && !mods.Alt {
			err := t.ui.Paste(t.input.ID)
			if err == nil {
				t.consumedPaste()
			} else {
				t.ui.emit(t.input, ClipboardError, err)
			}
			return true
		}
		return false
	}
	if mods.Alt {
		return false
	}
	left, right := KeyLeft, KeyRight
	if widgetDirection(t.input) == RightToLeft {
		left, right = right, left
	}
	start := t.input.cursor == 0 && t.input.selectionAnchor == 0
	switch key {
	case KeyEnter:
		if strings.TrimSpace(t.input.Text) == "" {
			return false
		}
		t.commitDraft()
		return true
	case KeyBackspace:
		if t.input.selectionAnchor != t.input.cursor {
			return false
		}
		if t.picked >= 0 {
			t.removeAt(t.picked)
			return true
		}
		if start && len(t.tags) > 0 {
			t.picked = len(t.tags) - 1
			t.syncChips()
			return true
		}
	case KeyDelete:
		if t.input.selectionAnchor != t.input.cursor {
			return false
		}
		if t.picked >= 0 {
			t.removeAt(t.picked)
			return true
		}
		if start && t.input.Text == "" && len(t.tags) > 0 {
			t.picked = 0
			t.syncChips()
			return true
		}
	case left:
		if t.picked >= 0 {
			t.picked--
			if t.picked < 0 {
				t.picked = -1
			}
			t.syncChips()
			return true
		}
		if start && len(t.tags) > 0 {
			t.picked = len(t.tags) - 1
			t.syncChips()
			return true
		}
	case right:
		if t.picked >= 0 {
			if t.picked+1 < len(t.tags) {
				t.picked++
			} else {
				t.picked = -1
			}
			t.syncChips()
			return true
		}
	case KeyEscape:
		if t.picked >= 0 {
			t.picked = -1
			t.syncChips()
			return true
		}
	case KeyHome:
		if t.picked >= 0 {
			t.picked = 0
			t.syncChips()
			return true
		}
	case KeyEnd:
		if t.picked >= 0 {
			t.picked = len(t.tags) - 1
			t.syncChips()
			return true
		}
	}
	return false
}

func (t *TagInput) consumedPaste() {
	t.picked = -1
	text := t.input.Text
	t.clearDraft()
	// Paste is an explicit bulk entry: split every separator-delimited part,
	// including the final one.
	t.insertTextParts(t.input, text, true)
}

func (t *TagInput) syncChips() {
	// Remove surplus chip widgets from the tail. Remaining widgets keep their
	// identity, so focus and hover survive middle removals.
	for len(t.chips) > len(t.tags) {
		chip := t.chips[len(t.chips)-1]
		t.chips = t.chips[:len(t.chips)-1]
		if chip != nil {
			_ = t.ui.Remove(chip.ID)
		}
	}
	if len(t.chips) < len(t.tags) {
		var widgets []*Widget
		for i := len(t.chips); i < len(t.tags); i++ {
			widgets = append(widgets, t.chipWidget(i))
		}
		if err := t.ui.AddWidgets(widgets...); err != nil {
			// The tree rejected the addition; drop tags the UI cannot represent
			// rather than retaining a silently inconsistent model.
			t.tags = t.tags[:len(t.chips)]
			t.refresh()
			return
		}
		for i := len(t.chips); i < len(t.tags); i++ {
			t.chips = append(t.chips, t.ui.byID[t.chipID(i)])
		}
	}
	for i, tag := range t.tags {
		if i >= len(t.chips) || t.chips[i] == nil {
			continue
		}
		label := "Remove tag " + tag
		t.chips[i].Text = tag
		t.chips[i].Disabled = t.options.Disabled
		t.chips[i].Checked = i == t.picked
		t.chips[i].Accessibility.Label = &label
	}
	t.refresh()
	if t.ui.Viewport.W > 0 && t.ui.Viewport.H > 0 && !t.ui.inLayout {
		_ = t.ui.Layout(t.ui.Viewport)
	}
}

func (t *TagInput) chipID(index int) string { return fmt.Sprintf("%s::chip:%d", t.id, index) }

func (t *TagInput) chipWidget(index int) *Widget {
	tag := ""
	if index < len(t.tags) {
		tag = t.tags[index]
	}
	label := "Remove tag " + tag
	chip := &Widget{ID: t.chipID(index), Parent: t.field.ID, Kind: ButtonKind, Text: tag, Variant: Outline,
		Disabled: t.options.Disabled, Icons: IconSlots{Trailing: lucide.X}, Checked: index == t.picked,
		Accessibility: &AccessibilityOptions{Role: AccessibilityButton, Label: &label},
		Flex:          &FlexStyle{Height: Px(22), NoShrink: true, MaxWidth: Px(220)},
		PaintControl: func(r *Renderer, w *Widget, s ControlState) bool {
			t.paintChip(r, w, s)
			return true
		}}
	chip.OnEvent = func(event Event) {
		if event.Type == Click {
			t.removeAt(index)
		}
	}
	chip.OnKey = func(key Key, mods Modifiers) bool {
		switch key {
		case KeyBackspace, KeyDelete:
			t.removeAt(index)
			return true
		case KeyLeft:
			t.pickChip(index - 1)
			return true
		case KeyRight:
			t.pickChip(index + 1)
			return true
		case KeyEscape:
			t.picked = -1
			t.syncChips()
			t.ui.setFocus(t.input, true)
			return true
		}
		return false
	}
	return chip
}

// pickChip moves focus between chips and the draft field. index -1 and
// len(tags) both resolve to the draft field.
func (t *TagInput) pickChip(index int) {
	if index < 0 || index >= len(t.tags) {
		t.picked = -1
		t.syncChips()
		t.ui.setFocus(t.input, true)
		return
	}
	t.picked = index
	t.syncChips()
	if chip := t.ui.byID[t.chipID(index)]; chip != nil {
		t.ui.setFocus(chip, true)
	}
}

func (t *TagInput) notify() {
	state := TagInputState{Tags: t.Tags(), Errors: t.Errors()}
	if t.options.OnChange != nil {
		t.options.OnChange(state)
	}
	if t.ui.byID[t.root.ID] == t.root {
		t.ui.emit(t.root, Change, state)
	}
}

func (t *TagInput) refresh() {
	if t.input == nil || t.errorText == nil {
		return
	}
	messages := make([]string, 0, len(t.errors))
	for _, item := range t.errors {
		messages = append(messages, item.Error())
	}
	errorText := strings.Join(messages, "\n")
	t.errorText.Text = errorText
	t.errorText.Hidden = errorText == ""
	t.input.Invalid = t.options.Invalid || len(t.errors) > 0
	description := strings.TrimSpace(t.options.Description)
	if errorText != "" {
		description = strings.TrimSpace(description + ". " + errorText)
	}
	t.input.Accessibility.Description = description
	if t.root.Accessibility != nil {
		state := strings.Join(t.tags, ", ")
		if state == "" {
			state = "No tags"
		}
		if base := strings.TrimSpace(t.options.Description); base != "" {
			state = base + ". " + state
		}
		if errorText != "" {
			state += ". " + errorText
		}
		t.root.Accessibility.Description = state
	}
}

func (t *TagInput) paintField(r *Renderer, b Rect) {
	focused := false
	if t.ui.focused != "" {
		focused = t.ui.descendant(t.ui.byID[t.ui.focused], t.field.ID)
	}
	disabled := !t.ui.enabled(t.field)
	state := State{Focused: focused && !disabled, Disabled: disabled, Invalid: t.input.Invalid}
	frame := *t.field
	frame.Kind, frame.Bounds, frame.Disabled = InputGroupKind, b, disabled
	if !t.ui.skinFrame(r, &frame, ControlState{State: state}) {
		r.inputFrame(b, state, func() {})
	}
}

func (t *TagInput) paintChip(r *Renderer, w *Widget, s ControlState) {
	b := w.Bounds
	bg, fg := r.Theme.Secondary, r.Theme.SecondaryForeground
	if s.Checked {
		bg, fg = r.Theme.Accent, r.Theme.AccentForeground
	}
	if s.Hovered && !s.Disabled {
		bg = mixColor(bg, r.Theme.Accent, .45)
	}
	part := PartPaint{Kind: PartTagChip, Bounds: b, State: s.State, Pressed: s.Pressed, Label: w.Text, Selected: s.Checked, Ink: fg}
	if t.ui.skinPart(r, &part) {
		fg = part.Ink
	} else {
		r.Fill(b, b.H/2, bg)
		r.Border(b, b.H/2, 1, r.Theme.Border)
		if s.Focused {
			r.Border(b.Inset(-2), b.H/2+2, 2, alpha(r.Theme.Ring, .55))
		}
	}
	icon := 12.
	x := b.X + b.W - icon - 6
	text := Rect{X: b.X + 8, Y: b.Y, W: max(0, x-b.X-12), H: b.H}
	r.clip(text, 0, func() { r.Text(text, w.Text, 12, 500, fg, false) })
	r.icon(Rect{X: x, Y: b.Y + (b.H-icon)/2, W: icon, H: icon}, "x", fg)
}

func equalStrings(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
