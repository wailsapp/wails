package fluidui

import (
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"
)

const (
	// numberDragThreshold is how far, in logical pixels, a press has to move before it
	// is a drag and not a click. Blender's default for a mouse is 3.
	numberDragThreshold = 3.
	// numberDragRange is how far a drag takes to cross a field with a range, in logical
	// pixels, so that 0..1 by .05 does not go by in 20. A field with no range moves one
	// step per pixel, and a step never takes more than numberDragSlowest.
	numberDragRange   = 200.
	numberDragSlowest = 16.
	// numberCoarse and numberFine are what Shift and Alt multiply a step by.
	numberCoarse = 10.
	numberFine   = .1
	// numberWheelPixels is how far precise scrolling goes for one step.
	numberWheelPixels = 24.
	// numberUnitColumn is the fewest characters a dropdown has room for.
	numberUnitColumn = 4
	// numberPlainChoice names the number in a dropdown that has no unit to show.
	numberPlainChoice = "::number"
)

// NumberInputOptions configures a number field with an optional unit beside it, joined
// into one control. Units gives a dropdown, and Suffix is the alternative for a single
// fixed unit. Keywords are values with no number, such as auto: they join the dropdown,
// and choosing one disables the number until a unit is chosen again.
//
// Step defaults to 1 and Precision is the most decimals a value keeps, never fewer than
// its Step needs. Nil Min or Max leaves that end open. Value is clamped as it is typed
// or dragged, not as it is given, so an out-of-range value in a file still shows.
//
// OnChange fires for every value a gesture passes through, and OnCommit once at its
// end, so one OnCommit is one undo step. A drag, a typed edit, an arrow press and each
// wheel notch are one gesture each. Escape during a drag restores the value, reported
// by OnChange and closed by OnCommit like any other. Typing alone fires nothing until
// Enter or leaving the field.
//
// AllowEmpty lets a person clear the field, giving an Empty value, and Default is where
// stepping starts from when it is empty. OnText receives typed text that is not a value,
// such as calc(100% - 8px); returning true accepts it, and otherwise the field is marked
// invalid with the text left to correct.
type NumberInputOptions struct {
	ID, Parent  string
	Value       NumberValue
	Units       []NumberUnit
	Suffix      string
	Keywords    []string
	Min, Max    *float64
	Step        float64
	Precision   int
	AllowEmpty  bool
	Default     float64
	Placeholder string
	Label       string
	Description string
	Tooltip     string
	Disabled    bool
	Invalid     bool
	OnChange    func(NumberValue)
	OnCommit    func(NumberValue)
	OnText      func(string) bool
	Flex        *FlexStyle
}

// NumberLimit makes a Min or Max for NumberInputOptions.
func NumberLimit(value float64) *float64 { return &value }

// NumberInput is a retained number field. Drag it to scrub, click it to type, and use
// the arrow keys, Page Up and Down, or the wheel while it is focused. Typing takes
// arithmetic and a unit, such as 10+5 or 2rem. Its parts are ID+"::input", and
// ID+"::unit" or ID+"::suffix".
type NumberInput struct {
	ui             *UI
	id             string
	options        NumberInputOptions
	units          []NumberUnit
	root, input    *Widget
	unit           *Widget
	value          NumberValue
	number         float64 // what a keyword or empty value takes up again
	editing        bool
	drag           *numberDrag
	wheelRemainder float64
}

// numberDrag is one press on the field, a click until it moves far enough.
type numberDrag struct {
	x, y    float64
	active  bool
	origin  NumberValue
	travel  float64 // in steps, whatever the modifiers were as it built up
	changed bool
}

// AddNumberInput mounts a number input and returns its controller.
func (ui *UI) AddNumberInput(options NumberInputOptions) (*NumberInput, error) {
	return addMounted[*NumberInput](ui, idNewNumberInput(options.ID, options))
}

// NewNumberInput edits a number, usually with a unit. Options.ID is replaced by id. Use
// Into to reach its *NumberInput.
func NewNumberInput(options NumberInputOptions) Element {
	return idNewNumberInput(placeholderID(), options)
}

// idNewNumberInput is NewNumberInput with the ID it is given.
func idNewNumberInput(id string, options NumberInputOptions) Element {
	if id == "" {
		return failedElement(id, fmt.Errorf("number input requires an ID"))
	}
	options.ID = id
	if err := validNumberUnits(options); err != nil {
		return failedElement(id, err)
	}
	if options.Step == 0 {
		options.Step = 1
	}
	if strings.TrimSpace(options.Label) == "" {
		options.Label = "Value"
	}
	n := &NumberInput{ui: unmounted, id: id, options: options, units: slices.Clone(options.Units), value: options.Value, number: options.Default}
	// A keyword needs a dropdown to be chosen from, which then holds the fixed unit too.
	if len(n.units) == 0 && options.Suffix != "" && len(options.Keywords) > 0 {
		n.units = []NumberUnit{{Value: options.Suffix}}
	}
	if err := n.adopt(&n.value); err != nil {
		return failedElement(id, err)
	}
	if n.value.Keyword == "" && !n.value.Empty {
		n.number = n.value.Number
	}
	n.root = &Widget{ID: id, Parent: options.Parent, Kind: InputGroupKind, Disabled: options.Disabled,
		OnEvent: elementEvents(elementValue(Change, options.OnChange), elementValue(Commit, options.OnCommit))}
	if options.Flex != nil {
		style := *options.Flex
		n.root.Flex = &style
	}
	label := options.Label
	n.input = &Widget{ID: id + "::input", Parent: id, Kind: InputKind, Placeholder: options.Placeholder, Invalid: options.Invalid, Tooltip: options.Tooltip,
		Accessibility: &AccessibilityOptions{Role: AccessibilitySpinButton, Label: &label, Description: options.Description},
		Flex:          &FlexStyle{Grow: 1, MinWidth: Px(0), Height: Percent(100)}, number: n}
	n.input.component = &componentHooks{name: "number input", pointer: n.pointer, wheel: n.wheel, removed: func(ui *UI, _ *Widget) {
		if ui.numberDrag == n {
			ui.numberDrag = nil
		}
	}}
	n.input.OnPointer = func(event PointerEvent) bool {
		if event.Phase == PointerCancel {
			n.cancelDrag()
		}
		return false
	}
	n.input.OnKey = n.key
	n.input.OnEvent = n.inputEvent
	children := []Element{{Widget: n.input}}
	switch {
	case len(n.units) > 0 || len(options.Keywords) > 0:
		children = append(children, n.unitChoice())
	case options.Suffix != "":
		children = append(children, idNewInputGroupAddon(id+"::addon", InputGroupAddonOptions{Align: InputGroupInlineEnd}, idNewInputGroupText(id+"::suffix", options.Suffix)))
	}
	return mounted(Element{Widget: n.root, Children: children}, n, func(ui *UI) { n.ui = ui }, func(*UI) error {
		n.show()
		return nil
	})
}

// adopt checks a value against the control, and gives a number without a unit the
// unit in force, so that a plain 200 reads as 200px until someone changes it.
func (n *NumberInput) adopt(v *NumberValue) error {
	if v.Empty && !n.options.AllowEmpty {
		return fmt.Errorf("number input %q does not allow an empty value", n.id)
	}
	if v.Keyword != "" && !slices.Contains(n.options.Keywords, v.Keyword) {
		return fmt.Errorf("unknown number input keyword %q", v.Keyword)
	}
	if !finite(v.Number) {
		return fmt.Errorf("number input value must be finite")
	}
	if len(n.units) == 0 {
		if v.Unit != "" && v.Unit != n.options.Suffix {
			return fmt.Errorf("unknown number input unit %q", v.Unit)
		}
		v.Unit = n.options.Suffix
		return nil
	}
	if v.Unit == "" {
		v.Unit = n.value.Unit
	}
	if v.Unit == "" {
		v.Unit = n.units[0].Value
	}
	if n.unitNamed(v.Unit).Value == "" {
		return fmt.Errorf("unknown number input unit %q", v.Unit)
	}
	return nil
}

// Root returns the retained root widget.
func (n *NumberInput) Root() *Widget { return n.root }

// Value returns the current value, during a drag as well.
func (n *NumberInput) Value() NumberValue { return n.value }

// Editing reports whether the field is taking typed text.
func (n *NumberInput) Editing() bool { return n.editing }

// SetValue replaces the value, as a value from the application. It fires no event, and
// anything typed and not yet committed goes.
func (n *NumberInput) SetValue(value NumberValue) error {
	if err := n.adopt(&value); err != nil {
		return err
	}
	n.value, n.editing = value, false
	if value.Keyword == "" && !value.Empty {
		n.number = value.Number
	}
	n.input.Invalid = n.options.Invalid
	n.show()
	return nil
}

func (n *NumberInput) unitNamed(name string) NumberUnit {
	for _, unit := range n.units {
		if unit.Value == name {
			return unit
		}
	}
	return NumberUnit{}
}

// unitOf is the unit in force, which a keyword or an empty value leaves as it was.
func (n *NumberInput) unitOf() NumberUnit { return n.unitNamed(n.value.Unit) }

func (n *NumberInput) step() float64 {
	if step := n.unitOf().Step; step > 0 {
		return step
	}
	return n.options.Step
}

// decimalsIn is the most decimals a value in a unit keeps.
func (n *NumberInput) decimalsIn(unit NumberUnit) int {
	step, decimals := n.options.Step, n.options.Precision
	if unit.Step > 0 {
		step = unit.Step
	}
	if unit.Precision > 0 {
		decimals = unit.Precision
	}
	return max(decimals, stepDecimals(step))
}

func (n *NumberInput) clamp(value float64) float64 {
	if n.options.Min != nil {
		value = max(value, *n.options.Min)
	}
	if n.options.Max != nil {
		value = min(value, *n.options.Max)
	}
	return value
}

// text is what the field shows for the value at rest.
func (n *NumberInput) text() string {
	if n.value.Empty || n.value.Keyword != "" {
		return ""
	}
	return strconv.FormatFloat(n.value.Number, 'f', -1, 64)
}

// show puts the value into the parts of the control.
func (n *NumberInput) show() {
	keyword := n.value.Keyword != ""
	n.setText(n.text())
	n.input.Disabled = keyword || n.options.Disabled
	n.input.Placeholder = n.options.Placeholder
	if keyword {
		n.input.Placeholder = "–"
	}
	if n.editing && !keyword {
		n.input.CursorOverride = nil
	} else {
		cursor := CursorEWResize
		n.input.CursorOverride = &cursor
	}
	if n.unit != nil {
		n.unit.Choice = n.choice()
	}
}

func (n *NumberInput) setText(text string) {
	if n.input.Text == text {
		return
	}
	n.input.Text = text
	end := utf8.RuneCountInString(text)
	n.input.selectionAnchor, n.input.cursor = end, end
}

// selectAll leaves the whole number selected, so that typing replaces it.
func (n *NumberInput) selectAll() {
	if n.ui.focused == n.input.ID {
		_ = n.ui.SetSelection(n.input.ID, 0, utf8.RuneCountInString(n.input.Text))
	}
}

func (n *NumberInput) choice() string {
	switch {
	case n.value.Keyword != "":
		return n.value.Keyword
	case len(n.units) > 0:
		return n.value.Unit
	}
	return numberPlainChoice
}

// unitChoice is the dropdown: units, then keywords. It sits inside the group's frame,
// so it draws no frame of its own.
func (n *NumberInput) unitChoice() Element {
	var options []SelectOption
	longest := 0
	for _, unit := range n.units {
		label := unit.Label
		if label == "" {
			label = unit.Value
		}
		options = append(options, SelectOption{Value: unit.Value, Label: label})
		longest = max(longest, utf8.RuneCountInString(label))
	}
	if len(options) == 0 {
		options = append(options, SelectOption{Value: numberPlainChoice, Label: "123"})
		longest = 3
	}
	for _, keyword := range n.options.Keywords {
		options = append(options, SelectOption{Value: keyword, Label: keyword})
		longest = max(longest, min(utf8.RuneCountInString(keyword), 6))
	}
	longest = max(longest, numberUnitColumn) // so that fields in a column line up
	label := n.options.Label + " unit"
	n.unit = &Widget{ID: n.id + "::unit", Parent: n.id, Kind: SelectKind, Options: options, Choice: n.choice(),
		Accessibility: &AccessibilityOptions{Label: &label},
		Flex:          &FlexStyle{Width: Px(float64(longest)*7.5 + 30), Height: Percent(100), NoShrink: true},
		PaintControl:  n.paintUnit, OnEvent: n.unitEvent}
	return Element{Widget: n.unit}
}

func (n *NumberInput) paintUnit(r *Renderer, w *Widget, s ControlState) bool {
	b := w.Bounds
	r.WithOpacity(s.DisabledOpacity(.5), func() {
		if s.Hovered && !s.Disabled {
			r.Fill(b.Inset(2), r.Theme.Corner(RadiusSM), alpha(r.Theme.Accent, .8))
		}
		r.Fill(Rect{b.X, b.Y + 6, 1, b.H - 12}, 0, r.Theme.Input)
		r.clip(Rect{b.X + 8, b.Y, max(0, b.W-26), b.H}, 0, func() {
			r.iconLabel(Rect{b.X + 8, b.Y, max(0, b.W-26), b.H}, selectLabel(w), IconSlots{}, menuLabelStyle, r.Theme.MutedForeground)
		})
		r.opacity(.5, func() {
			r.svgLine(b.X+b.W-19, b.Y+(b.H-16)/2, 16, [][2]float64{{6, 9}, {12, 15}, {18, 9}}, r.Theme.MutedForeground)
		})
		if s.Focused && !s.Disabled {
			r.Border(b.Inset(2), r.Theme.Corner(RadiusSM), 2, alpha(r.Theme.Ring, .5))
		}
	})
	return true
}

func (n *NumberInput) unitEvent(event Event) {
	if event.Type != Change {
		return
	}
	choice, ok := event.Value.(string)
	if !ok || choice == n.choice() {
		return
	}
	next := NumberValue{Number: n.number, Unit: n.value.Unit}
	switch {
	case slices.Contains(n.options.Keywords, choice):
		next = NumberValue{Keyword: choice, Unit: n.value.Unit}
	case choice == numberPlainChoice:
	default:
		next.Unit = choice
		from, to := n.unitOf(), n.unitNamed(choice)
		if n.value.Keyword == "" && !n.value.Empty && from.Factor > 0 && to.Factor > 0 {
			next.Number = n.number * from.Factor / to.Factor
		}
		if n.value.Empty {
			next = NumberValue{Empty: true, Unit: choice}
		}
	}
	n.commit(next)
}

// commit makes next the value as one gesture of one change.
func (n *NumberInput) commit(next NumberValue) {
	n.editing = false
	n.input.Invalid = n.options.Invalid
	if !n.change(next) {
		n.show()
		return
	}
	n.show()
	n.ui.emit(n.root, Commit, n.value)
}

// change sets the value within a gesture, rounded and clamped, and reports whether it
// differs from what was there.
func (n *NumberInput) change(next NumberValue) bool {
	if next.Keyword == "" && !next.Empty {
		next.Number = n.clamp(roundDecimals(next.Number, n.decimalsIn(n.unitNamed(next.Unit))))
		n.number = next.Number
	}
	if next == n.value {
		return false
	}
	n.value = next
	n.show()
	n.ui.emit(n.root, Change, n.value)
	return true
}

// base is what stepping starts from.
func (n *NumberInput) base() NumberValue {
	if n.value.Empty {
		return NumberValue{Number: n.options.Default, Unit: n.value.Unit}
	}
	return n.value
}

func numberMultiplier(mods Modifiers) float64 {
	switch {
	case mods.Shift && !mods.Alt:
		return numberCoarse
	case mods.Alt && !mods.Shift:
		return numberFine
	}
	return 1
}

// finest is the smallest move the precision can hold.
func (n *NumberInput) finest(move float64) float64 {
	return max(move, math.Pow10(-n.decimalsIn(n.unitOf())))
}

// nudge moves the value by count steps, as one gesture.
func (n *NumberInput) nudge(count float64) {
	if n.value.Keyword != "" || !n.commitDraft() {
		return
	}
	move := math.Copysign(n.finest(math.Abs(count)*n.step()), count)
	next := n.base()
	next.Number += move
	n.commit(next)
	n.selectAll()
}

// draft reports text typed and not yet committed.
func (n *NumberInput) draft() bool { return strings.TrimSpace(n.input.Text) != n.text() }

// commitDraft takes what was typed. It reports false if that is not a value, which
// stays in the field, marked invalid, to be corrected.
// Commit applies what has been typed into the field, as Enter or leaving it does, and
// reports whether it was a value the field accepts. A field that is not being edited
// keeps its value and reports true. Call it from an action beside the field that uses
// its value, since an assistive technology can press that action without the field
// losing the focus.
func (n *NumberInput) Commit() bool {
	if !n.commitDraft() {
		return false
	}
	n.editing = false
	n.show()
	return true
}

func (n *NumberInput) commitDraft() bool {
	text := strings.TrimSpace(n.input.Text)
	if !n.draft() {
		n.setText(n.text())
		n.input.Invalid = n.options.Invalid
		return true
	}
	if text == "" {
		if n.options.AllowEmpty {
			n.commit(NumberValue{Empty: true, Unit: n.value.Unit})
		} else {
			n.commit(n.value)
		}
		return true
	}
	if slices.Contains(n.options.Keywords, text) {
		n.commit(NumberValue{Keyword: text, Unit: n.value.Unit})
		return true
	}
	units := n.units
	if n.options.Suffix != "" && len(units) == 0 {
		units = []NumberUnit{{Value: n.options.Suffix}}
	}
	if number, unit, ok := numberExpression(text, n.base().Number, units); ok {
		if unit == "" {
			unit = n.value.Unit
		}
		n.commit(NumberValue{Number: number, Unit: unit})
		return true
	}
	if n.options.OnText != nil && n.options.OnText(text) {
		n.editing = false
		return true
	}
	n.input.Invalid = true
	return false
}

func (n *NumberInput) inputEvent(event Event) {
	switch event.Type {
	case Change:
		if !n.editing {
			n.editing = true
			n.input.CursorOverride = nil
		}
		n.input.Invalid = n.options.Invalid
	case Focus:
		n.selectAll()
	case Blur:
		n.wheelRemainder = 0
		if n.commitDraft() {
			n.editing = false
			n.show()
		}
	}
}

func (n *NumberInput) key(key Key, mods Modifiers) bool {
	if mods.Control || mods.Meta {
		return false
	}
	multiplier := numberMultiplier(mods)
	switch key {
	case KeyUp:
		n.nudge(multiplier)
	case KeyDown:
		n.nudge(-multiplier)
	case KeyPageUp:
		n.nudge(numberCoarse)
	case KeyPageDown:
		n.nudge(-numberCoarse)
	case KeyHome, KeyEnd:
		limit := n.options.Min
		if key == KeyEnd {
			limit = n.options.Max
		}
		if n.editing || limit == nil {
			return false
		}
		next := n.base()
		next.Number = *limit
		n.commit(next)
		n.selectAll()
	case KeyEnter:
		if !n.commitDraft() {
			return true
		}
		n.editing = false
		n.show()
		n.selectAll()
		return false
	case KeyEscape:
		if !n.editing && !n.input.Invalid {
			return false
		}
		n.editing = false
		n.input.Invalid = n.options.Invalid
		n.show()
		n.selectAll()
	default:
		return false
	}
	return true
}

// pixelsPerStep is how far a drag goes for one step.
func (n *NumberInput) pixelsPerStep() float64 {
	if n.options.Min == nil || n.options.Max == nil || *n.options.Max <= *n.options.Min {
		return 1
	}
	stops := (*n.options.Max - *n.options.Min) / n.step()
	return max(1, min(numberDragRange/stops, numberDragSlowest))
}

// pointer takes a press before anything focuses the field, as a press is a drag or a
// click until it moves. A field being typed in keeps the pointer for its text, unless
// Alt asks to drag it anyway.
func (n *NumberInput) pointer(ui *UI, w *Widget, phase pointerPhase, x, y float64) bool {
	switch phase {
	case pointerDown:
		// An overlay open elsewhere closes on this press, which is its to take.
		if top := ui.topOverlay(); top != nil && !ui.descendant(w, top.ID) {
			return false
		}
		if ui.hit(x, y) != w || n.editing && !ui.pointerModifiers.Alt {
			return false
		}
		if n.editing && !n.commitDraft() {
			return false
		}
		ui.captured = w.ID
		n.drag = &numberDrag{x: x, y: y}
		return true
	case pointerMove:
		if n.drag == nil {
			return false
		}
		n.dragTo(ui, w, x, y)
		return true
	case pointerUp:
		d := n.drag
		if d == nil {
			return false
		}
		n.dragTo(ui, w, x, y)
		n.drag = nil
		ui.captured = ""
		if d.active {
			n.endDrag(ui, d)
			return true
		}
		ui.setFocus(w, false)
		if ui.focused == w.ID {
			n.editing = true
			n.show()
			n.selectAll()
		}
		return true
	}
	return false
}

// dragTo follows the pointer. Right and up both raise the value, as a person may push
// either way and a screen runs out sooner in one. What has been dragged builds up in
// steps, so that changing a modifier part way never makes the value jump.
func (n *NumberInput) dragTo(ui *UI, w *Widget, x, y float64) {
	d := n.drag
	if !d.active {
		distance := math.Hypot(x-d.x, y-d.y)
		if distance <= numberDragThreshold {
			return
		}
		d.active, d.origin = true, n.value
		// The drag counts from where it crossed the threshold, however far the first
		// move went: a pointer that reports little of its motion still moves the value
		// as far as it moved, not from wherever it was first heard of.
		d.x += (x - d.x) * numberDragThreshold / distance
		d.y += (y - d.y) * numberDragThreshold / distance
		n.editing = false
		n.show()
		w.noCaret = true
		ui.numberDrag = n
		ui.setFocus(w, false)
		w.selectionAnchor, w.cursor = 0, 0
	}
	multiplier := numberMultiplier(ui.pointerModifiers)
	d.travel += (x - d.x - (y - d.y)) / n.pixelsPerStep() * multiplier
	d.x, d.y = x, y
	base := d.origin
	if base.Empty {
		if math.Round(d.travel) == 0 {
			return // an empty field stays empty until the drag says what it is
		}
		base = NumberValue{Number: n.options.Default, Unit: base.Unit}
	}
	step := n.step()
	grid := n.finest(step * multiplier)
	next := base
	next.Number = n.clamp(math.Round((base.Number+d.travel*step)/grid) * grid)
	// Past a limit the drag stops counting, so that coming back answers at once.
	d.travel = (next.Number - base.Number) / step
	if n.change(next) {
		d.changed = true
	}
	w.selectionAnchor, w.cursor = 0, 0
}

func (n *NumberInput) endDrag(ui *UI, d *numberDrag) {
	n.input.noCaret = false
	ui.numberDrag = nil
	if d.changed {
		ui.emit(n.root, Commit, n.value)
	}
	n.selectAll()
}

// cancelDrag puts back the value a drag started from.
func (n *NumberInput) cancelDrag() {
	d := n.drag
	n.drag = nil
	if d == nil || !d.active {
		return
	}
	ui := n.ui
	ui.captured = ""
	if d.changed && n.value != d.origin {
		n.value = d.origin
		if d.origin.Keyword == "" && !d.origin.Empty {
			n.number = d.origin.Number
		}
		n.show()
		ui.emit(n.root, Change, n.value)
	}
	n.endDrag(ui, d)
}

// wheel steps the value only for a field the person has already picked, or with
// Control or Command held over one. Anything else goes to the panel, which keeps the
// wheel scrolling a form full of these.
func (n *NumberInput) wheel(ui *UI, w *Widget, _, _, dx, dy float64) bool {
	mods := ui.wheelModifiers
	if ui.focused != w.ID && !mods.Control && !mods.Meta {
		return false
	}
	delta := dy
	if delta == 0 {
		delta = dx // Shift turns a mouse wheel sideways on some systems
	}
	if delta == 0 {
		return false
	}
	steps := math.Copysign(1, delta)
	if ui.wheelPrecise {
		n.wheelRemainder += delta
		steps = math.Trunc(n.wheelRemainder / numberWheelPixels)
		n.wheelRemainder -= steps * numberWheelPixels
		if steps == 0 {
			return true
		}
	}
	n.nudge(-steps * numberMultiplier(mods))
	return true
}

// accessibilityValue says what a screen reader reads: a range with the value and its
// unit as text, or for a keyword or an empty field no number at all.
func (n *NumberInput) accessibilityValue() (*AccessibilityRange, string) {
	switch {
	case n.value.Keyword != "":
		return nil, n.value.Keyword
	case n.value.Empty:
		return nil, "empty"
	}
	value := &AccessibilityRange{Min: -math.MaxFloat64, Max: math.MaxFloat64, Value: n.value.Number}
	if n.options.Min != nil {
		value.Min = *n.options.Min
	}
	if n.options.Max != nil {
		value.Max = *n.options.Max
	}
	text := strconv.FormatFloat(n.value.Number, 'f', -1, 64)
	if unit := n.unitOf(); unit.Label != "" {
		text += " " + unit.Label
	} else if n.value.Unit != "" {
		text += " " + n.value.Unit
	}
	return value, text
}

// accessibilitySetValue is a value set by assistive technology, as one gesture.
func (n *NumberInput) accessibilitySetValue(value float64) bool {
	if !finite(value) || n.value.Keyword != "" || n.clamp(value) != value {
		return false
	}
	next := n.base()
	next.Number = value
	n.commit(next)
	return true
}
