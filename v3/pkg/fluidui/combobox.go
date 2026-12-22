package fluidui

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

const ComboboxKind Kind = "combobox"

// ComboboxQueryChange carries the editable input string. Change and Commit
// carry ComboboxSelection; editing a nonempty query does not commit a value.
const ComboboxQueryChange EventType = "combobox-query-change"

// ComboboxOption is a single choice. Value must be nonempty and unique; Text
// defaults to Value. Disabled choices remain visible but cannot be selected.
type ComboboxOption struct {
	Value, Text string
	Icons       IconSlots
	Disabled    bool
	Keywords    []string
}

// ComboboxOptions configures an editable, single-selection combobox. Selected
// is a committed Value, whereas Query is the editable label. The generated
// ID+"::input" supports normal text selection, editing history and clipboard.
// Use the setters after Add instead of assigning Selected or Query directly.
//
// Filtering preserves option order and uses case-insensitive substring matches
// against labels and Keywords. Filter can provide locale-aware matching or a
// different policy; this default does not reproduce Intl.Collator locale rules.
// MaxHeight limits the scrollable list (348 logical pixels by default).
// AutoHighlight selects the first enabled result while typing; otherwise only
// arrow keys and pointer motion highlight results. Navigation loops by default.
type ComboboxOptions struct {
	Options                    []ComboboxOption
	Selected, Query, EmptyText string
	ShowClear, AutoHighlight   bool
	DisableLoop                bool
	MaxHeight                  float64
	Filter                     func(ComboboxOption, string) bool
	model                      *Widget
	pressed                    string
	queryEdited                bool
}

// ComboboxSelection is an immutable snapshot of the committed choice. Both
// fields are empty after clearing; highlighted results are not selections.
type ComboboxSelection struct{ Value, Text string }

// ComboboxState includes the draft query and current ordered search results.
type ComboboxState struct {
	ComboboxSelection
	Query, Highlighted string
	Open               bool
	VisibleValues      []string
}

func (ui *UI) validateCombobox(w *Widget) error {
	for _, suffix := range []string{"::group", "::input", "::addon", "::trigger", "::clear", "::popover"} {
		if ui.byID[w.ID+suffix] != nil {
			return fmt.Errorf("combobox child ID %q already exists", w.ID+suffix)
		}
	}
	if w.Combobox == nil {
		return nil
	}
	c := w.Combobox
	if !finite(c.MaxHeight) || c.MaxHeight < 0 {
		return fmt.Errorf("combobox maximum height must be finite and nonnegative")
	}
	seen := make(map[string]bool)
	for _, option := range c.Options {
		if option.Value == "" || seen[option.Value] {
			return fmt.Errorf("combobox value %q is empty or repeated", option.Value)
		}
		seen[option.Value] = true
	}
	if c.Selected != "" && !seen[c.Selected] {
		return fmt.Errorf("unknown combobox selection %q", c.Selected)
	}
	return nil
}

func comboboxOptionText(option ComboboxOption) string {
	if option.Text != "" {
		return option.Text
	}
	return option.Value
}

func (c *ComboboxOptions) option(value string) (ComboboxOption, bool) {
	for _, option := range c.Options {
		if option.Value == value {
			return option, true
		}
	}
	return ComboboxOption{}, false
}

func (c *ComboboxOptions) selection() ComboboxSelection {
	if option, ok := c.option(c.Selected); ok {
		return ComboboxSelection{Value: option.Value, Text: comboboxOptionText(option)}
	}
	return ComboboxSelection{}
}

func (ui *UI) initCombobox(w *Widget) error {
	if w.Combobox == nil {
		w.Combobox = &ComboboxOptions{}
	}
	c := w.Combobox
	if c.EmptyText == "" {
		c.EmptyText = "No results found."
	}
	if c.MaxHeight == 0 {
		c.MaxHeight = 348
	}
	if w.Placeholder == "" {
		w.Placeholder = "Select an option"
	}
	if c.Query == "" {
		c.Query = c.selection().Text
	}
	c.Query = normalizeInputText(&Widget{Kind: InputKind}, c.Query)
	c.model = &Widget{Kind: CommandKind, Command: &CommandOptions{DisableVimBindings: true}}
	c.model.Command.Filter = func(value, query string, _ []string) float64 {
		index, _ := strconv.Atoi(value)
		option := c.Options[index]
		match := false
		if c.Filter != nil {
			match = c.Filter(option, query)
		} else {
			query = strings.ToLower(query)
			match = strings.Contains(strings.ToLower(comboboxOptionText(option)), query)
			for _, keyword := range option.Keywords {
				match = match || strings.Contains(strings.ToLower(keyword), query)
			}
		}
		if match {
			return 1
		}
		return 0
	}
	initialOpen := w.Open
	w.Open = false
	group := &Widget{ID: w.ID + "::group", Kind: InputGroupKind, Parent: w.ID, Bounds: Rect{W: w.Bounds.W, H: w.Bounds.H}, PaintFrame: w.PaintFrame}
	input := &Widget{ID: w.ID + "::input", Kind: InputKind, Parent: group.ID, Bounds: Rect{H: 36}, Text: c.Query, Placeholder: w.Placeholder, Size: w.Size}
	input.OnEvent = func(e Event) {
		if e.Type == Change {
			ui.editComboboxQuery(w, input.Text)
		}
	}
	addon := &Widget{ID: w.ID + "::addon", Kind: InputGroupAddonKind, Parent: group.ID, InputGroupAddon: &InputGroupAddonOptions{Align: InputGroupInlineEnd}}
	trigger := &Widget{ID: w.ID + "::trigger", Kind: InputGroupButtonKind, Parent: addon.ID, Bounds: Rect{W: 24, H: 24}, Icon: "chevron-down", Variant: Ghost, InputGroupButton: &InputGroupButtonOptions{Size: InputGroupButtonIconXS}}
	clear := &Widget{ID: w.ID + "::clear", Kind: InputGroupButtonKind, Parent: addon.ID, Bounds: Rect{W: 24, H: 24}, Icon: "x", Variant: Ghost, InputGroupButton: &InputGroupButtonOptions{Size: InputGroupButtonIconXS}}
	trigger.OnEvent = func(e Event) {
		if e.Type == Click {
			if w.Open {
				_ = ui.CloseCombobox(w.ID)
			} else {
				_ = ui.OpenCombobox(w.ID)
			}
		}
	}
	clear.OnEvent = func(e Event) {
		if e.Type == Click {
			_ = ui.ClearCombobox(w.ID)
		}
	}
	popup := &Widget{ID: w.ID + "::popover", Kind: PopoverKind, Parent: w.ID}
	popup.OnEvent = func(e Event) {
		if e.Type != OpenChange {
			return
		}
		w.Open = e.Value.(bool)
		if !w.Open {
			c.queryEdited, c.pressed = false, ""
			ui.assignComboboxInput(w, c.selection().Text)
			ui.refreshCombobox(w, true)
		}
		ui.emit(w, OpenChange, w.Open)
	}
	for _, child := range []*Widget{group, input, addon, trigger, clear, popup} {
		if err := ui.Add(child); err != nil {
			return err
		}
	}
	ui.layoutCombobox(w)
	if initialOpen {
		return ui.OpenCombobox(w.ID)
	}
	return nil
}

func (ui *UI) combobox(id string) (*Widget, error) {
	w := ui.byID[id]
	if w == nil || w.Kind != ComboboxKind {
		return nil, fmt.Errorf("%q is not a combobox", id)
	}
	return w, nil
}

// ComboboxState returns a copy of the current value, input, and search results.
func (ui *UI) ComboboxState(id string) (ComboboxState, error) {
	w, err := ui.combobox(id)
	if err != nil {
		return ComboboxState{}, err
	}
	c := w.Combobox
	ui.refreshCombobox(w, false)
	state := ComboboxState{ComboboxSelection: c.selection(), Query: c.Query, Highlighted: c.model.Command.Selected, Open: w.Open, VisibleValues: make([]string, 0, len(c.model.Command.visible))}
	for _, index := range c.model.Command.visible {
		state.VisibleValues = append(state.VisibleValues, c.model.Command.Items[index].ID)
	}
	return state, nil
}

// SetComboboxOptions replaces the choice list while retaining the widget,
// focus and popup. It is the dynamic-suggestions seam for asynchronous
// autocomplete: callers replace options as results arrive instead of recreating
// the field. Values must be nonempty and unique. A selected value that is no
// longer present is cleared; the draft query is kept.
func (ui *UI) SetComboboxOptions(id string, options []ComboboxOption) error {
	w, err := ui.combobox(id)
	if err != nil {
		return err
	}
	if w.Combobox.model == nil {
		return fmt.Errorf("combobox %q is not mounted", id)
	}
	seen := make(map[string]bool, len(options))
	replaced := make([]ComboboxOption, len(options))
	for i, option := range options {
		if option.Value == "" {
			return fmt.Errorf("combobox option value must not be empty")
		}
		if seen[option.Value] {
			return fmt.Errorf("combobox option %q is repeated", option.Value)
		}
		seen[option.Value] = true
		replaced[i] = option
		replaced[i].Keywords = append([]string(nil), option.Keywords...)
	}
	c := w.Combobox
	c.Options = replaced
	if c.Selected != "" {
		if option, ok := c.option(c.Selected); !ok || option.Disabled {
			c.Selected = ""
		}
	}
	ui.refreshCombobox(w, true)
	ui.layoutCombobox(w)
	return nil
}

// SetComboboxSelection commits an enabled value, or clears it with "". It
// replaces the draft label and emits Change, while leaving popup state intact.
func (ui *UI) SetComboboxSelection(id, value string) error {
	w, err := ui.combobox(id)
	if err != nil {
		return err
	}
	if value != "" {
		option, ok := w.Combobox.option(value)
		if !ok || option.Disabled {
			return fmt.Errorf("combobox option %q is not enabled", value)
		}
	}
	ui.setComboboxSelection(w, value, false)
	return nil
}

// ClearCombobox clears the value and query without closing an open list.
func (ui *UI) ClearCombobox(id string) error { return ui.SetComboboxSelection(id, "") }

// SetComboboxQuery changes the draft input and results without selecting an
// option or changing popup state. Empty input clears the committed value.
func (ui *UI) SetComboboxQuery(id, query string) error {
	w, err := ui.combobox(id)
	if err != nil {
		return err
	}
	query = normalizeInputText(&Widget{Kind: InputKind}, query)
	if w.Combobox.Query == query {
		return nil
	}
	ui.assignComboboxInput(w, query)
	ui.changeComboboxQuery(w, false)
	return nil
}

func (ui *UI) assignComboboxInput(w *Widget, text string) {
	c := w.Combobox
	c.Query = text
	input := ui.byID[w.ID+"::input"]
	if input == nil || input.Text == text {
		return
	}
	input.Text = text
	input.cursor, input.selectionAnchor = len([]rune(text)), len([]rune(text))
	input.editHistory = nil
	ui.textEditReveal(input)
}

func (ui *UI) editComboboxQuery(w *Widget, query string) {
	w.Combobox.Query = query
	ui.changeComboboxQuery(w, true)
}

func (ui *UI) changeComboboxQuery(w *Widget, open bool) {
	c := w.Combobox
	c.queryEdited = true
	cleared := c.Query == "" && c.Selected != ""
	if cleared {
		c.Selected = ""
	}
	ui.refreshCombobox(w, true)
	ui.layoutCombobox(w)
	if open && strings.TrimSpace(c.Query) != "" && !w.Open {
		_ = ui.OpenCombobox(w.ID)
	}
	ui.emit(w, ComboboxQueryChange, c.Query)
	if cleared && c.Selected == "" {
		ui.emit(w, Change, c.selection())
	}
}

func (ui *UI) setComboboxSelection(w *Widget, value string, commit bool) {
	c := w.Combobox
	if value != "" {
		option, exists := c.option(value)
		if !exists || option.Disabled {
			return
		}
	}
	changed := c.Selected != value
	c.Selected, c.queryEdited = value, false
	ui.assignComboboxInput(w, c.selection().Text)
	ui.refreshCombobox(w, true)
	ui.layoutCombobox(w)
	if commit {
		_ = ui.CloseCombobox(w.ID)
	}
	if changed && c.Selected == value {
		ui.emit(w, Change, c.selection())
	}
	if commit && c.Selected == value {
		ui.emit(w, Commit, c.selection())
	}
}

// OpenCombobox opens the anchored list while keyboard focus stays in its input.
func (ui *UI) OpenCombobox(id string) error {
	w, err := ui.combobox(id)
	if err != nil {
		return err
	}
	if !ui.available(w) {
		return fmt.Errorf("combobox %q is unavailable", id)
	}
	popup, input := ui.byID[id+"::popover"], ui.byID[id+"::input"]
	if popup.Open {
		return nil
	}
	ui.layoutCombobox(w)
	ui.setFocus(input, ui.focusVisible)
	if !ui.available(w) {
		return ui.CloseCombobox(id)
	}
	// Focus callbacks may redirect to another control or open this popup
	// themselves. Their newer interaction owns the resulting focus and state.
	if ui.focused != input.ID || popup.Open {
		return nil
	}
	if err := ui.OpenOverlay(popup.ID); err != nil {
		return err
	}
	if !ui.available(w) {
		return ui.CloseCombobox(id)
	}
	if popup.Open && ui.topOverlay() == popup {
		ui.setFocus(input, ui.focusVisible)
		if !ui.available(w) {
			return ui.CloseCombobox(id)
		}
		if !popup.Open || ui.topOverlay() != popup || ui.focused != input.ID {
			return nil
		}
		ui.refreshCombobox(w, true)
		if !w.Combobox.queryEdited {
			ui.highlightCombobox(w, w.Combobox.Selected)
		}
	}
	return nil
}

// CloseCombobox dismisses the list and restores the committed label. Escape,
// outside clicks, and moving focus elsewhere use the same cancellation path.
func (ui *UI) CloseCombobox(id string) error {
	w, err := ui.combobox(id)
	if err != nil {
		return err
	}
	err = ui.CloseOverlay(w.ID + "::popover")
	if focus := ui.byID[ui.focused]; ui.descendant(focus, w.ID) && !ui.available(focus) {
		ui.setFocus(nil, false)
	}
	return err
}

func (ui *UI) comboboxOwner(w *Widget) *Widget {
	for depth := 0; w != nil && depth <= len(ui.widgets); depth++ {
		if w.Kind == ComboboxKind {
			return w
		}
		w = ui.parentOf(w)
	}
	return nil
}

func (ui *UI) comboboxAuxiliary(w *Widget) bool {
	owner := ui.comboboxOwner(w)
	return owner != nil && (w.ID == owner.ID+"::trigger" || w.ID == owner.ID+"::clear")
}

func (ui *UI) comboboxFocusChanged() {
	for _, w := range ui.widgets {
		if w.Kind == ComboboxKind && w.Open && !ui.descendant(ui.byID[ui.focused], w.ID) {
			_ = ui.CloseCombobox(w.ID)
		}
	}
}

func (ui *UI) refreshCombobox(w *Widget, reset bool) {
	c, model := w.Combobox, w.Combobox.model.Command
	previous := model.Selected
	model.Items = model.Items[:0]
	for index, option := range c.Options {
		model.Items = append(model.Items, CommandItem{ID: option.Value, Value: strconv.Itoa(index), Text: comboboxOptionText(option), Icons: option.Icons, Disabled: option.Disabled})
	}
	model.Query = strings.TrimSpace(c.Query)
	if !c.queryEdited && c.Query == c.selection().Text {
		model.Query = ""
	}
	ui.refreshCommand(c.model, reset)
	// Command supplies stable filtering and result rows. Combobox has virtual
	// focus in the external input, and does not highlight the first row by default.
	if !c.AutoHighlight && (reset || previous == "" || previous != model.Selected) {
		model.Selected = ""
	}
	for index := range model.rows {
		model.rows[index].y += 4
	}
	if len(model.visible) == 0 {
		model.contentHeight = 36 * ui.TextScale()
	} else {
		model.contentHeight += 8
	}
}

func (ui *UI) layoutComboboxes() {
	for _, w := range ui.widgets {
		if w.Kind != ComboboxKind {
			continue
		}
		if w.Open && !ui.available(w) {
			_ = ui.CloseCombobox(w.ID)
		}
		ui.layoutCombobox(w)
	}
}

func (ui *UI) layoutCombobox(w *Widget) {
	c := w.Combobox
	if c == nil || c.model == nil {
		return
	}
	group := ui.byID[w.ID+"::group"]
	group.Bounds = Rect{W: w.Bounds.W, H: w.Bounds.H}
	group.preferred = group.Bounds
	group.Invalid = w.Invalid
	ui.byID[w.ID+"::input"].Placeholder = w.Placeholder
	ui.byID[w.ID+"::input"].preferred.H = group.Bounds.H
	ui.byID[w.ID+"::clear"].Hidden = !c.ShowClear || c.Selected == ""
	ui.byID[w.ID+"::trigger"].Hidden = c.ShowClear && c.Selected != ""
	ui.prepareInputGroups()
	ui.layoutFlex(group)
	ui.refreshCombobox(w, false)
	ownerBounds := ui.worldBounds(w)
	anchor, view := ui.screenBounds(ui.byID[w.ID+"::input"]), ui.Viewport
	b := Rect{X: anchor.X, Y: anchor.Y + anchor.H + 6, W: math.Round(anchor.W) + 28, H: math.Min(c.MaxHeight, c.model.Command.contentHeight)}
	if view.W > 0 && view.H > 0 {
		margin := min(8., view.W/2, view.H/2)
		b.W = min(b.W, max(0, view.W-2*margin))
		below := max(0, view.Y+view.H-margin-b.Y)
		above := max(0, anchor.Y-6-view.Y-margin)
		if b.H > below && above > below {
			b.H = min(b.H, above)
			b.Y = anchor.Y - 6 - b.H
		} else {
			b.H = min(b.H, below)
		}
		b.X = clamp(b.X, view.X+margin, view.X+view.W-margin-b.W)
		b.Y = clamp(b.Y, view.Y+margin, view.Y+view.H-margin-b.H)
	}
	ui.byID[w.ID+"::popover"].Bounds = Rect{b.X - ownerBounds.X, b.Y - ownerBounds.Y, b.W, b.H}
	c.model.Bounds = Rect{W: b.W, H: b.H + commandInputHeight}
	c.model.Command.scrollY = clamp(c.model.Command.scrollY, 0, max(0, c.model.Command.contentHeight-b.H))
}

func (ui *UI) highlightCombobox(w *Widget, value string) {
	c := w.Combobox.model.Command
	c.Selected = ""
	for _, index := range c.visible {
		if c.Items[index].ID != value || c.Items[index].Disabled {
			continue
		}
		c.Selected = value
		for _, row := range c.rows {
			if row.item == index {
				height := ui.byID[w.ID+"::popover"].Bounds.H
				c.scrollY += revealDelta(row.y-4, row.height+8, c.scrollY, height)
				c.scrollY = clamp(c.scrollY, 0, max(0, c.contentHeight-height))
				return
			}
		}
	}
}

func (ui *UI) comboboxKey(focused *Widget, key Key, mods Modifiers) bool {
	w := ui.comboboxOwner(focused)
	if w == nil || !ui.available(w) {
		return false
	}
	if key == KeyTab {
		if w.Open {
			_ = ui.CloseCombobox(w.ID)
		}
		return false
	}
	if key == KeyEscape && w.Open {
		_ = ui.CloseCombobox(w.ID)
		return true
	}
	if key == KeyEscape && (w.Combobox.Selected != "" || w.Combobox.Query != "") {
		_ = ui.ClearCombobox(w.ID)
		return true
	}
	if mods.Control || mods.Meta || mods.Shift || mods.Alt {
		return false
	}
	if key == KeyEnter {
		if !w.Open {
			return false
		}
		if value := w.Combobox.model.Command.Selected; value != "" {
			ui.setComboboxSelection(w, value, true)
		}
		return true
	}
	if key != KeyUp && key != KeyDown && key != KeyPageUp && key != KeyPageDown {
		return false // Home/End retain normal caret navigation in the editable input.
	}
	wasOpen := w.Open
	if !wasOpen {
		_ = ui.OpenCombobox(w.ID)
	}
	if !w.Open || !ui.available(w) || ui.topOverlay() != ui.byID[w.ID+"::popover"] {
		return true
	}
	ui.refreshCombobox(w, false)
	c := w.Combobox.model.Command
	if !wasOpen && c.Selected != "" {
		return true
	}
	enabled, current := []string{}, -1
	for _, index := range c.visible {
		item := c.Items[index]
		if !item.Disabled {
			if item.ID == c.Selected {
				current = len(enabled)
			}
			enabled = append(enabled, item.ID)
		}
	}
	if len(enabled) == 0 {
		return true
	}
	direction := 1
	if key == KeyUp || key == KeyPageUp {
		direction = -1
	}
	step := 1
	if key == KeyPageUp || key == KeyPageDown {
		step = max(1, int(ui.byID[w.ID+"::popover"].Bounds.H/(32*ui.TextScale())))
	}
	next := current + direction*step
	if current < 0 {
		next = 0
		if direction < 0 {
			next = len(enabled) - 1
		}
	} else if !w.Combobox.DisableLoop && step == 1 {
		next = (next + len(enabled)) % len(enabled)
	}
	ui.highlightCombobox(w, enabled[max(0, min(len(enabled)-1, next))])
	return true
}

func (ui *UI) comboboxAnchorContains(popup *Widget, x, y float64) bool {
	w := ui.comboboxOwner(popup)
	return w != nil && popup.ID == w.ID+"::popover" && ui.containsPoint(w, x, y) && ui.pointVisible(w, x, y)
}

func (ui *UI) comboboxItemAt(w *Widget, x, y float64) string {
	popup := ui.byID[w.ID+"::popover"]
	x, y = ui.inputPoint(popup, x, y)
	b := ui.worldBounds(popup)
	if !b.Contains(x, y) {
		return ""
	}
	c := w.Combobox.model.Command
	local := y - b.Y + c.scrollY
	for _, row := range c.rows {
		if row.item >= 0 && local >= row.y && local < row.y+row.height && !c.Items[row.item].Disabled {
			return c.Items[row.item].ID
		}
	}
	return ""
}

func (ui *UI) comboboxPointerDown(x, y float64) bool {
	hit := ui.hit(x, y)
	w := ui.comboboxOwner(hit)
	if w == nil || !ui.available(w) {
		return false
	}
	if overlay := ui.topOverlay(); overlay != nil && ui.comboboxOwner(overlay) != w && !ui.containsPoint(overlay, x, y) {
		return false
	}
	if hit.ID == w.ID+"::popover" {
		ui.setFocus(ui.byID[w.ID+"::input"], false)
		ui.captured, w.Combobox.pressed = hit.ID, ui.comboboxItemAt(w, x, y)
		if w.Combobox.pressed != "" {
			ui.highlightCombobox(w, w.Combobox.pressed)
		}
		return true
	}
	if ui.comboboxAuxiliary(hit) {
		ui.setFocus(ui.byID[w.ID+"::input"], false)
		ui.captured = hit.ID
		return true
	}
	if hit.ID == w.ID+"::input" && !w.Open {
		_ = ui.OpenCombobox(w.ID)
	}
	return false
}

func (ui *UI) comboboxPointerMove(x, y float64, moved bool) {
	if !moved || ui.captured != "" {
		return
	}
	w := ui.comboboxOwner(ui.hit(x, y))
	if w != nil && w.Open && ui.available(w) {
		if value := ui.comboboxItemAt(w, x, y); value != "" {
			ui.highlightCombobox(w, value)
		}
	}
}

func (ui *UI) comboboxPointerUp(x, y float64) bool {
	captured := ui.byID[ui.captured]
	w := ui.comboboxOwner(captured)
	if w == nil || captured.ID != w.ID+"::popover" && !ui.comboboxAuxiliary(captured) {
		return false
	}
	ui.captured = ""
	if !ui.available(w) || ui.hit(x, y) != captured {
		w.Combobox.pressed = ""
		return true
	}
	if ui.comboboxAuxiliary(captured) {
		ui.activate(captured)
		return true
	}
	pressed := w.Combobox.pressed
	w.Combobox.pressed = ""
	if pressed != "" && ui.comboboxItemAt(w, x, y) == pressed {
		ui.setComboboxSelection(w, pressed, true)
		// A finger has chosen: the platform's keyboard goes, as it does after a
		// phone's own pickers, rather than staying up over what was chosen.
		if ui.fingerLifting && ui.hostTextEditing && w.Combobox.Selected == pressed {
			ui.Blur()
		}
	}
	return true
}

func (ui *UI) comboboxWheel(w, popup *Widget, dx, dy float64) bool {
	_, dy = ui.inputVector(popup, dx, dy)
	c := w.Combobox.model.Command
	old := c.scrollY
	c.scrollY = clamp(old+dy, 0, max(0, c.contentHeight-popup.Bounds.H))
	if old != c.scrollY {
		ui.emit(w, Scroll, ScrollOffset{Y: c.scrollY})
	}
	return true // The open list owns wheel input even at its scroll boundary.
}

func (ui *UI) drawComboboxPopup(r *Renderer, popup *Widget) bool {
	w := ui.comboboxOwner(popup)
	if w == nil || popup.ID != w.ID+"::popover" {
		return false
	}
	b := ui.worldBounds(popup)
	paint := func() {
		if !ui.skinSurface(r, &SurfacePaint{Kind: SurfacePopover, Bounds: b}) {
			r.mediumShadow(b, r.Theme.Corner(RadiusMD))
			r.Fill(b, r.Theme.Corner(RadiusMD), r.Theme.Popover)
			r.Border(b.Inset(-1), r.Theme.Corner(RadiusMD)+1, 1, alpha(r.Theme.Foreground, .1))
		}
		r.clip(b, r.Theme.Corner(RadiusMD), func() { ui.drawComboboxResults(r, w, b) })
	}
	// Base UI's integer-translated popup paints into its parent on macOS;
	// Radix portals retain the separate compositor layer used by r.portal.
	r.portal(paint)
	return true
}

func (ui *UI) drawComboboxResults(r *Renderer, w *Widget, b Rect) {
	c := w.Combobox.model.Command
	fontSize := ui.menuFontSize(w)
	if len(c.visible) == 0 {
		r.Text(Rect{b.X, b.Y + 8, b.W, 20 * ui.TextScale()}, w.Combobox.EmptyText, fontSize, 400, r.Theme.MutedForeground, true)
		return
	}
	for _, row := range c.rows {
		item := c.Items[row.item]
		box := Rect{b.X + 4, b.Y + row.y - c.scrollY, max(0, b.W-8), row.height}
		if box.Y+box.H <= b.Y || box.Y >= b.Y+b.H {
			continue
		}
		draw := func() {
			fg := r.Theme.PopoverForeground
			selected := item.ID == c.Selected && !item.Disabled
			part := PartPaint{Kind: PartCommandItem, Bounds: box, Label: item.Text, Selected: selected, State: State{Disabled: item.Disabled, Focused: selected}}
			if ui.skinPart(r, &part) {
				if part.Ink.A != 0 {
					fg = part.Ink
				} else if selected {
					fg = r.Theme.AccentForeground
				}
			} else if selected {
				r.Fill(box, r.Theme.Corner(RadiusSM), r.Theme.Accent)
				fg = r.Theme.AccentForeground
			}
			label := Rect{box.X + 8, box.Y + 6, max(0, box.W-40), 20}
			r.DrawIconLabel(label, item.Text, item.Icons, TextProps{Size: fontSize, Weight: 400}, fg)
			if item.ID == w.Combobox.Selected {
				r.svgLine(box.X+box.W-24, box.Y+8, 16, [][2]float64{{20, 6}, {9, 17}, {4, 12}}, fg)
			}
		}
		if item.Disabled {
			r.WithOpacity(.5, draw)
		} else {
			draw()
		}
	}
}
