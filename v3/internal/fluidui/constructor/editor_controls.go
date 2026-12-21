package constructor

import (
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"

	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

const (
	sliderField    = 68.
	mostSliderStop = 200. // past this many stops a slider is too coarse to aim
)

func bound(v float64) *float64 { return &v }

// styleField is the control the Style tab has for a style name.
func styleField(key string) viewdoc.PropertySpec {
	field := viewdoc.PropertySpec{Key: key, Label: key, Type: "css"}
	switch key {
	case "background", "color", "border-color":
		field.Type = "color"
	case "font-weight":
		field.Type, field.Options = "select", []string{"", "100", "200", "300", "400", "500", "600", "700", "800", "900"}
	case "align-items":
		field.Type, field.Options = "select", []string{"", "flex-start", "center", "flex-end", "stretch"}
	case "justify-content":
		field.Type, field.Options = "select", []string{"", "flex-start", "center", "flex-end", "space-between", "space-around", "space-evenly"}
	case "overflow":
		field.Type, field.Options = "select", []string{"", "visible", "hidden"}
	case "opacity":
		field.Type, field.Min, field.Max, field.Step = "number", bound(0), bound(1), bound(.05)
	case "flex-grow":
		field.Type, field.Min = "number", bound(0)
	}
	return field
}

// A unit is what the renderer reads: parseLength knows px, rem and %, and takes a rem as
// 16px. rem moves in tenths, and a pixel or a percent can be cut finer with Alt.
var (
	pixels  = fluidui.NumberUnit{Value: "px", Precision: 2, Factor: 1}
	rems    = fluidui.NumberUnit{Value: "rem", Step: .1, Precision: 3, Factor: 16}
	percent = fluidui.NumberUnit{Value: "%", Precision: 2}
)

// measureOptions gives the control for a size-like name, as validate.go's styleProblem
// reads that name: a length can be a percent or auto and cannot be negative, a size is
// px or rem, and only margin takes auto and goes below zero. Any other name has no
// control, and stays text.
func measureOptions(key string) (fluidui.NumberInputOptions, bool) {
	sizes := []fluidui.NumberUnit{pixels, rems}
	switch key {
	case "width", "height", "min-width", "min-height", "max-width", "max-height", "flex-basis":
		return fluidui.NumberInputOptions{Units: []fluidui.NumberUnit{pixels, percent, rems}, Keywords: []string{"auto"}, Min: bound(0)}, true
	case "padding", "padding-top", "padding-right", "padding-bottom", "padding-left", "gap", "row-gap", "column-gap", "font-size", "border-width", "border-radius":
		return fluidui.NumberInputOptions{Units: sizes, Min: bound(0)}, true
	case "margin":
		return fluidui.NumberInputOptions{Units: sizes, Keywords: []string{"auto"}}, true
	case "margin-top", "margin-right", "margin-bottom", "margin-left":
		return fluidui.NumberInputOptions{Units: sizes}, true
	}
	return fluidui.NumberInputOptions{}, false
}

// hasSlider is whether a slider can reach the range of a number at the step it moves by.
func hasSlider(spec viewdoc.PropertySpec) bool {
	if spec.Type != "number" || spec.Min == nil || spec.Max == nil || *spec.Max <= *spec.Min {
		return false
	}
	step := 1.
	if spec.Step != nil && *spec.Step > 0 {
		step = *spec.Step
	}
	return (*spec.Max-*spec.Min)/step <= mostSliderStop
}

// liveNumber has a number field's value go into the document as it moves, so that the
// canvas follows a drag, with all of one gesture as one step of history.
func (e *Editor) liveNumber(id string, options *fluidui.NumberInputOptions, write func(fluidui.NumberValue)) {
	options.OnChange = func(value fluidui.NumberValue) {
		e.numberLive = id
		e.Document.Gesture(id, func() { write(value) })
	}
	options.OnCommit = func(fluidui.NumberValue) {
		e.numberLive = ""
		e.Document.EndGesture()
	}
}

// mountNumbers adds the number fields of a rebuilt panel, into rows that are there now.
func (e *Editor) mountNumbers() error {
	fields := e.numberFields
	e.numberFields = nil
	return e.UI.AddTree(fields...)
}

// numberWidgets is a number or a size: a field that drags, with the unit beside it if it
// has one, and a slider too over a short range. What the field cannot show, such as
// calc(100% - 8px) or "8px 16px", stays text, exactly as the file has it.
func (e *Editor) numberWidgets(parent, id string, spec viewdoc.PropertySpec, text string, locked bool, y *float64, width float64, set func(string), typed func(fluidui.Event)) []*fluidui.Widget {
	row := id + ":row"
	label := &fluidui.Widget{ID: id + ":label", Parent: parent, Kind: fluidui.TextKind, Text: spec.Label, Size: 11, Weight: 500, Flex: absolute(0, *y, width, 18)}
	*y += 21
	container := &fluidui.Widget{ID: row, Parent: parent, Kind: fluidui.FlexKind, Flex: absolute(0, *y, width, 32)}
	container.Flex.Direction, container.Flex.Gap, container.Flex.AlignItems = fluidui.Row, 6, fluidui.AlignCenter
	*y += 46
	options, value, ok := numberOptions(spec, text)
	if !ok {
		field := &fluidui.Widget{ID: id, Parent: row, Kind: fluidui.InputKind, Text: text, Tooltip: spec.Help, Placeholder: propertyText(spec.Default), Disabled: locked,
			Flex: &fluidui.FlexStyle{Grow: 1, Height: fluidui.Px(32)}}
		// Once it says something the field can show, the field can have it back.
		field.OnEvent = func(ev fluidui.Event) {
			typed(ev)
			if ev.Type == fluidui.Commit || ev.Type == fluidui.Blur {
				if shown, found := e.UI.Lookup(id); found {
					if _, _, can := numberOptions(spec, shown.Text); can && shown.Text != text {
						e.inspectorDirty = true
					}
				}
			}
		}
		return []*fluidui.Widget{label, container, field}
	}
	options.Parent, options.Value, options.Label, options.Description = row, value, spec.Label, spec.Help
	options.Tooltip, options.Placeholder, options.Disabled = spec.Help, propertyText(spec.Default), locked
	options.Flex = &fluidui.FlexStyle{Grow: 1, Basis: fluidui.Px(0), MinWidth: fluidui.Px(0), Height: fluidui.Px(32)}
	sliderID := id + ":slider"
	e.liveNumber(id, &options, func(next fluidui.NumberValue) {
		if slider, found := e.UI.Lookup(sliderID); found && next.Keyword == "" && !next.Empty {
			slider.Value = next.Number
		}
		set(next.String())
	})
	if spec.Type == "css" {
		options.OnText = func(written string) bool {
			set(written)
			e.inspectorFocus, e.inspectorDirty = id, true
			return true
		}
	}
	var field *fluidui.NumberInput
	if !hasSlider(spec) {
		e.numberFields = append(e.numberFields, fluidui.NewNumberInput(options).ID(id))
		return []*fluidui.Widget{label, container}
	}
	options.Flex = &fluidui.FlexStyle{Width: fluidui.Px(sliderField), Height: fluidui.Px(32), NoShrink: true}
	e.numberFields = append(e.numberFields, fluidui.NewNumberInput(options).ID(id).Into(&field))
	pending := ""
	slider := &fluidui.Widget{ID: sliderID, Parent: row, Kind: fluidui.SliderKind, Value: value.Number, Min: *spec.Min, Max: *spec.Max, Step: options.Step, Tooltip: spec.Label, Disabled: locked,
		Flex: &fluidui.FlexStyle{Grow: 1, Height: fluidui.Px(24)}}
	if value.Empty {
		slider.Value = options.Default
	}
	slider.OnEvent = func(ev fluidui.Event) {
		switch ev.Type {
		case fluidui.Change:
			if v, ok := ev.Value.(float64); ok {
				rounded := math.Round(v*1e6) / 1e6
				pending = strconv.FormatFloat(rounded, 'f', -1, 64)
				if field != nil {
					_ = field.SetValue(fluidui.NumberValue{Number: rounded})
				}
			}
		case fluidui.Commit, fluidui.Blur:
			if pending != "" {
				next := pending
				pending = ""
				e.inspectorFocus = sliderID
				set(next)
			}
		}
	}
	return []*fluidui.Widget{label, container, slider}
}

// numberOptions is the control for a number or a size holding text, and false if that
// text is not something it can show.
func numberOptions(spec viewdoc.PropertySpec, text string) (fluidui.NumberInputOptions, fluidui.NumberValue, bool) {
	options := fluidui.NumberInputOptions{Step: 1, Precision: 3, Min: spec.Min, Max: spec.Max}
	if spec.Type == "css" {
		measured, ok := measureOptions(spec.Key)
		if !ok {
			return options, fluidui.NumberValue{}, false
		}
		options = measured
	}
	if spec.Step != nil && *spec.Step > 0 {
		options.Step = *spec.Step
	}
	value, ok := fluidui.ParseNumberValue(text, options.Units, options.Keywords)
	if !ok {
		return options, value, false
	}
	// A field left empty starts from what it falls back on, which also says the unit.
	if fallback, parsed := fluidui.ParseNumberValue(propertyText(spec.Default), options.Units, options.Keywords); parsed && !fallback.Empty && fallback.Keyword == "" {
		options.Default = fallback.Number
		if value.Empty {
			value.Unit = fallback.Unit
		}
	}
	options.AllowEmpty = true
	return options, value, true
}

// selectDefault is the choice that clears a style. A Select's values cannot be empty.
const selectDefault = "default"

// selectOptions names the choices, keeping a value the file has that is not among them:
// a Select must hold what it was given, and nothing else may rewrite it.
func selectOptions(options []string, current string) []fluidui.SelectOption {
	all := slices.Clone(options)
	if current != "" && !slices.Contains(all, current) {
		all = append(all, current)
	}
	choices := make([]fluidui.SelectOption, len(all))
	for i, option := range all {
		choices[i] = fluidui.SelectOption{Value: option, Label: option}
		if option == "" {
			choices[i] = fluidui.SelectOption{Value: selectDefault, Label: "Default"}
		}
	}
	return choices
}

// selectChoice is what a Select shows for a value.
func selectChoice(options []string, current string) string {
	if current == "" && slices.Contains(options, "") {
		return selectDefault
	}
	return current
}

// setProperty writes one value to a node as one edit.
func (e *Editor) setProperty(nodeID string, spec viewdoc.PropertySpec, style bool, value any) {
	if spec.Type == "select" && value == selectDefault && slices.Contains(spec.Options, "") {
		value = ""
	}
	parsed, err := parseProperty(spec, value)
	if style && value == "" {
		parsed, err = "", nil // nothing takes a style out, whatever its type
	}
	if err != nil {
		e.Status = spec.Label + ": " + err.Error()
		return
	}
	e.report(e.Document.Update(nodeID, "Set "+spec.Label, func(n *viewdoc.Node) {
		if style {
			if n.Style == nil {
				n.Style = map[string]string{}
			}
			text := fmt.Sprint(parsed)
			if text == "" {
				delete(n.Style, spec.Key)
			} else {
				n.Style[spec.Key] = text
			}
			return
		}
		switch spec.Key {
		case "$name":
			n.Name = fmt.Sprint(parsed)
		case "$tooltip":
			n.Tooltip = fmt.Sprint(parsed)
		case "$hidden":
			n.Hidden = parsed.(bool)
		case "$locked":
			n.Locked = parsed.(bool)
		default:
			if n.Props == nil {
				n.Props = map[string]any{}
			}
			n.Props[spec.Key] = parsed
		}
	}))
}

// typedColor keeps what was typed into a colour's field exactly as it was: a token or an
// oklch stays one, rather than turning into the hex of how it looks today.
func (e *Editor) typedColor(field *fluidui.Widget, nodeID string, spec viewdoc.PropertySpec, style bool, raw string) {
	field.Text = raw
	shown := raw
	field.Placeholder = "#hex, oklch(), var()"
	id := field.ID
	apply := func() {
		w, ok := e.UI.Lookup(id)
		if !ok || w.Text == shown {
			return
		}
		text := strings.TrimSpace(w.Text)
		if _, valid := viewdoc.ParseColor(text, e.designTheme()); text != "" && !valid {
			w.Invalid = true
			e.Status = spec.Label + ": not a colour this can draw"
			return
		}
		w.Invalid = false
		shown = w.Text
		e.inspectorFocus = e.UI.Focused()
		e.report(e.Document.Update(nodeID, "Set "+spec.Label, func(n *viewdoc.Node) { setColorProperty(n, spec.Key, text, style) }))
	}
	field.OnEvent = func(ev fluidui.Event) {
		if ev.Type == fluidui.Commit || ev.Type == fluidui.Blur {
			apply()
		}
	}
}
