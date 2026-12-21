package transitioneditor

import (
	"encoding/json"
	"fmt"
	"image/color"
	"math"
	"strconv"
	"strings"

	"github.com/wailsapp/wails/v3/internal/fluidui/borealis"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// ElementProperties contains editable presentation only, never input values or callbacks.
type ElementProperties struct {
	Flex    *fluidui.FlexStyle
	Bounds  fluidui.Rect
	Surface *fluidui.SurfaceStyle
	Theme   *fluidui.Theme
}

func readProperties(w *fluidui.Widget) ElementProperties {
	part := fluidui.ComponentMorph{Parts: []fluidui.ComponentMorphPart{{Flex: w.Flex, Surface: w.Surface}}}.Clone().Parts[0]
	p := ElementProperties{Flex: part.Flex, Surface: part.Surface, Bounds: w.Bounds}
	if w.Theme != nil {
		theme := *w.Theme
		p.Theme = &theme
	}
	return p
}

func (e *Editor) Properties(id string) (ElementProperties, error) {
	w, err := e.attachedWidget(id)
	if err != nil {
		return ElementProperties{}, err
	}
	return readProperties(w), nil
}

// SetPropertiesVisible switches inspector pages without changing the selected element.
func (e *Editor) SetPropertiesVisible(visible bool) {
	if visible {
		e.SetView("properties")
	} else {
		e.SetView("transitions")
	}
}

func (e *Editor) propertyPanel() fluidui.Element {
	fields := []fluidui.Element{fluidui.Text("Enter or leave a field to apply.").ID(e.id + "-property-hint").FontSize(12).Muted().Truncate().WithFlex(fluidui.FlexStyle{Height: fluidui.TextPx(18), NoShrink: true}), fluidui.Text("Sizes: px / % / auto · Colours: hex").ID(e.id + "-property-units").FontSize(12).Muted().Truncate().WithFlex(fluidui.FlexStyle{Height: fluidui.TextPx(18), NoShrink: true})}
	for _, item := range []struct{ key, label string }{
		{"width", "Width"}, {"height", "Height"}, {"grow", "Grow"}, {"gap", "Gap"},
		{"padding-top", "Padding top"}, {"padding-right", "Padding right"}, {"padding-bottom", "Padding bottom"}, {"padding-left", "Padding left"},
		{"margin-top", "Margin top"}, {"margin-right", "Margin right"}, {"margin-bottom", "Margin bottom"}, {"margin-left", "Margin left"},
		{"background", "Background"}, {"foreground", "Text colour"}, {"border", "Border colour"}, {"radius", "Radius"},
	} {
		key := item.key
		input := fluidui.NewInput(fluidui.InputProps{}).ID(e.id + "-property-" + key).WithFlex(fluidui.FlexStyle{Grow: 1, MinWidth: fluidui.Px(0), Height: fluidui.Px(30)})
		input.Widget.Accessibility = &fluidui.AccessibilityOptions{Label: stringPtr(item.label)}
		input.Widget.OnEvent = func(event fluidui.Event) {
			if event.Type != fluidui.Commit && event.Type != fluidui.Blur {
				return
			}
			if err := e.SetProperty(key, input.Widget.Text); err != nil {
				input.Widget.Invalid = true
				e.fail(err)
			} else {
				input.Widget.Invalid = false
			}
		}
		e.fields["property-"+key] = input.Widget
		label := fluidui.Text(item.label).ID(e.id + "-property-" + key + "-label").FontSize(12).Muted().Truncate().WithFlex(fluidui.FlexStyle{Height: fluidui.TextPx(18), NoShrink: true}).For(input.Widget.ID).WithFlex(fluidui.FlexStyle{Width: fluidui.Px(104), NoShrink: true})
		fields = append(fields, fluidui.NewFlex(fluidui.FlexStyle{Gap: 8, AlignItems: fluidui.AlignCenter, NoShrink: true}, label, input).ID(e.id+"-property-"+key+"-row"))
	}
	reset := fluidui.NewButton("Reset properties", fluidui.ButtonProps{Variant: fluidui.Outline, OnClick: e.resetProperties}).ID(e.id + "-properties-reset")
	copy := fluidui.NewButton("Copy JSON", fluidui.ButtonProps{Variant: fluidui.Outline, OnClick: func() {
		p, err := e.Properties(e.selected)
		if err == nil {
			var data []byte
			data, err = json.MarshalIndent(p, "", "  ")
			if err == nil {
				err = e.copyText(string(data))
			}
		}
		if err != nil {
			e.fail(err)
		} else {
			e.controls["status"].Text = "Properties copied."
		}
	}}).ID(e.id + "-properties-copy")
	e.controls["properties-reset"], e.controls["properties-copy"] = reset.Widget, copy.Widget
	fields = append(fields, fluidui.NewFlex(fluidui.FlexStyle{Gap: 8, Wrap: fluidui.Wrap, NoShrink: true}, reset, copy).ID(e.id+"-property-actions"))
	panel := fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 6, NoShrink: true}, fields...).ID(e.id + "-properties")
	e.sections["properties"] = panel.Widget
	return panel
}

func (e *Editor) effectiveTheme(w *fluidui.Widget) fluidui.Theme {
	for node := w; node != nil; node, _ = e.attached.app.Lookup(node.Parent) {
		if node.Theme != nil {
			return *node.Theme
		}
	}
	if e.options.Theme != nil {
		return e.options.Theme()
	}
	return borealis.Light()
}

func nativePropertySurface(w *fluidui.Widget) bool {
	if (w.Kind == fluidui.ButtonKind || w.Kind == fluidui.DropdownKind) && (w.Variant == fluidui.Ghost || w.Variant == fluidui.Link) {
		return false
	}
	switch w.Kind {
	case fluidui.ButtonKind, fluidui.ToggleKind, fluidui.DropdownKind, fluidui.InputKind, fluidui.TextareaKind, fluidui.SelectKind, fluidui.ComboboxKind, fluidui.InputGroupKind, fluidui.TimePickerKind, fluidui.DatePickerKind:
		return true
	}
	return false
}

func propertyLength(l fluidui.Length) string {
	if l.Unit == fluidui.AutoLength {
		return "auto"
	}
	unit := "px"
	if l.Unit == fluidui.PercentLength {
		unit = "%"
	} else if l.Unit == fluidui.TextPixelLength {
		unit = "textpx"
	}
	return strconv.FormatFloat(l.Value, 'f', -1, 64) + unit
}
func propertyColour(c color.NRGBA) string {
	return fmt.Sprintf("#%02X%02X%02X%02X", c.R, c.G, c.B, c.A)
}
func propertyNumber(v float64) string { return strconv.FormatFloat(v, 'f', -1, 64) }

func propertyFlexContainer(kind fluidui.Kind) bool {
	switch kind {
	case fluidui.FlexKind, fluidui.CollapsibleKind, fluidui.CollapsibleContentKind, fluidui.TabsKind, fluidui.TabsListKind, fluidui.TabsContentKind, fluidui.ButtonGroupKind, fluidui.InputGroupKind, fluidui.InputGroupAddonKind:
		return true
	}
	return false
}

func propertySpacingSupported(w *fluidui.Widget, key string) bool {
	if w.Flex == nil {
		return false
	}
	if strings.HasPrefix(key, "margin-") || key == "grow" {
		return true
	}
	if propertyFlexContainer(w.Kind) {
		return true
	}
	switch w.Kind {
	case fluidui.ButtonKind, fluidui.DropdownKind, fluidui.ToggleKind, fluidui.InputKind, fluidui.TextareaKind:
		return strings.HasPrefix(key, "padding-")
	}
	return false
}

func (e *Editor) propertyValues(w *fluidui.Widget) map[string]string {
	f := fluidui.FlexStyle{}
	if w.Flex != nil {
		f = *w.Flex
	} else {
		f.Width = fluidui.Px(w.Bounds.W)
		f.Height = fluidui.Px(w.Bounds.H)
	}
	values := map[string]string{"width": propertyLength(f.Width), "height": propertyLength(f.Height), "gap": propertyNumber(f.Gap), "padding-top": propertyNumber(f.Padding.Top), "padding-right": propertyNumber(f.Padding.Right), "padding-bottom": propertyNumber(f.Padding.Bottom), "padding-left": propertyNumber(f.Padding.Left), "margin-top": propertyNumber(f.Margin.Top), "margin-right": propertyNumber(f.Margin.Right), "margin-bottom": propertyNumber(f.Margin.Bottom), "margin-left": propertyNumber(f.Margin.Left)}
	values["grow"] = propertyNumber(f.Grow)
	theme := e.effectiveTheme(w)
	values["foreground"] = propertyColour(theme.Foreground)
	values["background"], values["border"], values["radius"] = "default", "default", "default"
	if w.Surface != nil {
		values["background"] = propertyColour(w.Surface.Fill.Color)
		if w.Surface.Fill.Gradient != nil {
			values["background"] = "gradient"
		}
		values["border"] = propertyColour(w.Surface.Border.Color)
		if w.Surface.Border.Gradient != nil {
			values["border"] = "gradient"
		}
		values["radius"] = propertyNumber(w.Surface.Radius)
	}
	if nativePropertySurface(w) {
		fill, ink, border := theme.Card, theme.Foreground, theme.Input
		if w.Kind == fluidui.ButtonKind || w.Kind == fluidui.DropdownKind || w.Kind == fluidui.ToggleKind {
			fill, ink, border = theme.Primary, theme.PrimaryForeground, theme.Border
			switch w.Variant {
			case fluidui.Outline:
				fill, ink = theme.Card, theme.Foreground
			case fluidui.Secondary:
				fill, ink = theme.Secondary, theme.SecondaryForeground
			case fluidui.Ghost, fluidui.Link:
				fill, ink = color.NRGBA{}, theme.Foreground
			case fluidui.Destructive:
				fill, ink = theme.Destructive, theme.DestructiveForeground
			}
		}
		values["background"], values["foreground"], values["border"] = propertyColour(fill), propertyColour(ink), propertyColour(border)
		values["radius"] = propertyNumber(theme.Corner(fluidui.RadiusMD))
	}
	return values
}

func (e *Editor) refreshProperties() {
	e.sections["view"].Hidden = e.attached == nil
	e.controls["view"].Choice = "transitions"
	if e.propertiesVisible {
		e.controls["view"].Choice = "properties"
	}
	e.sections["properties"].Hidden = !e.propertiesVisible || e.attached == nil
	e.sections["motion-panel"].Hidden = e.propertiesVisible && e.attached != nil
	w, err := e.attachedWidget(e.selected)
	values := map[string]string{}
	if err == nil {
		values = e.propertyValues(w)
	}
	for key, input := range e.fields {
		if !strings.HasPrefix(key, "property-") {
			continue
		}
		property := strings.TrimPrefix(key, "property-")
		input.Text, input.Invalid = values[property], false
		spacing := property == "gap" || property == "grow" || strings.HasPrefix(property, "padding-") || strings.HasPrefix(property, "margin-")
		input.Disabled = err != nil || spacing && !propertySpacingSupported(w, property)
	}
	e.controls["properties-reset"].Disabled = err != nil
	e.controls["properties-copy"].Disabled = err != nil || !e.canCopy()
}

func parsePropertyNumber(raw string, negative bool) (float64, error) {
	value, err := strconv.ParseFloat(strings.TrimSuffix(strings.TrimSpace(raw), "px"), 64)
	if err != nil || math.IsNaN(value) || math.IsInf(value, 0) || !negative && value < 0 {
		if negative {
			return 0, fmt.Errorf("enter a finite number")
		}
		return 0, fmt.Errorf("enter a finite nonnegative number")
	}
	return value, nil
}
func parsePropertyLength(raw string) (fluidui.Length, error) {
	raw = strings.TrimSpace(raw)
	if raw == "auto" {
		return fluidui.Length{}, nil
	}
	if strings.HasSuffix(raw, "textpx") {
		value, err := parsePropertyNumber(strings.TrimSuffix(raw, "textpx"), false)
		return fluidui.TextPx(value), err
	}
	percent := strings.HasSuffix(raw, "%")
	value, err := parsePropertyNumber(strings.TrimSuffix(raw, "%"), false)
	if percent {
		return fluidui.Percent(value), err
	}
	return fluidui.Px(value), err
}
func parsePropertyColour(raw string) (color.NRGBA, error) {
	raw = strings.TrimPrefix(strings.TrimSpace(raw), "#")
	if len(raw) != 6 && len(raw) != 8 {
		return color.NRGBA{}, fmt.Errorf("use #RRGGBB or #RRGGBBAA")
	}
	value, err := strconv.ParseUint(raw, 16, 32)
	if err != nil {
		return color.NRGBA{}, fmt.Errorf("use #RRGGBB or #RRGGBBAA")
	}
	if len(raw) == 6 {
		value = value<<8 | 255
	}
	return color.NRGBA{R: uint8(value >> 24), G: uint8(value >> 16), B: uint8(value >> 8), A: uint8(value)}, nil
}

// SetProperty edits the selected retained element. Invalid input changes nothing.
func (e *Editor) SetProperty(key, raw string) error {
	w, err := e.attachedWidget(e.selected)
	if err != nil {
		return err
	}
	// Unchanged inherited/gradient values are descriptive, not replacement styles.
	if value, exists := e.propertyValues(w)[key]; exists && value == strings.TrimSpace(raw) {
		return nil
	}
	before := readProperties(w)
	next := readProperties(w)
	switch key {
	case "width", "height":
		l, err := parsePropertyLength(raw)
		if err != nil {
			return err
		}
		parent, _ := e.attached.app.Lookup(w.Parent)
		if next.Flex == nil && (propertyFlexContainer(w.Kind) || parent != nil && propertyFlexContainer(parent.Kind)) {
			next.Flex = &fluidui.FlexStyle{}
		}
		if next.Flex == nil {
			if l.Unit != fluidui.PixelLength {
				return fmt.Errorf("unmanaged elements require pixel sizes")
			}
			if key == "width" {
				next.Bounds.W = l.Value
			} else {
				next.Bounds.H = l.Value
			}
		} else if key == "width" {
			next.Flex.Width = l
		} else {
			next.Flex.Height = l
		}
	case "grow", "gap", "padding-top", "padding-right", "padding-bottom", "padding-left", "margin-top", "margin-right", "margin-bottom", "margin-left":
		if !propertySpacingSupported(w, key) {
			return fmt.Errorf("%s is not used by this element's layout", key)
		}
		n, err := parsePropertyNumber(raw, strings.HasPrefix(key, "margin-"))
		if err != nil {
			return err
		}
		f := next.Flex
		fields := map[string]*float64{"gap": &f.Gap, "padding-top": &f.Padding.Top, "padding-right": &f.Padding.Right, "padding-bottom": &f.Padding.Bottom, "padding-left": &f.Padding.Left, "margin-top": &f.Margin.Top, "margin-right": &f.Margin.Right, "margin-bottom": &f.Margin.Bottom, "margin-left": &f.Margin.Left}
		fields["grow"] = &f.Grow
		*fields[key] = n
	case "background", "foreground", "border", "radius":
		if key == "foreground" || nativePropertySurface(w) {
			theme := e.effectiveTheme(w)
			next.Theme = &theme
			if key == "radius" {
				n, err := parsePropertyNumber(raw, false)
				if err != nil {
					return err
				}
				theme.Radius = n / .8
			} else {
				c, err := parsePropertyColour(raw)
				if err != nil {
					return err
				}
				switch key {
				case "background":
					theme.Background, theme.Card, theme.Primary, theme.Secondary, theme.Muted, theme.Accent = c, c, c, c, c, c
					if w.Variant == fluidui.Destructive {
						theme.Destructive = c
					}
				case "border":
					theme.Border, theme.Input = c, c
				case "foreground":
					theme.Foreground, theme.CardForeground, theme.PopoverForeground, theme.PrimaryForeground, theme.SecondaryForeground, theme.MutedForeground, theme.AccentForeground, theme.DestructiveForeground = c, c, c, c, c, c, c, c
				}
			}
		} else {
			if next.Surface == nil {
				next.Surface = &fluidui.SurfaceStyle{}
			}
			if key == "radius" {
				n, err := parsePropertyNumber(raw, false)
				if err != nil {
					return err
				}
				next.Surface.Radius = n
			} else {
				c, err := parsePropertyColour(raw)
				if err != nil {
					return err
				}
				if key == "background" {
					next.Surface.Fill = fluidui.Paint{Color: c}
				} else {
					next.Surface.Border = fluidui.Paint{Color: c}
					if next.Surface.BorderWidth == 0 {
						next.Surface.BorderWidth = 1
					}
				}
			}
		}
	default:
		return fmt.Errorf("unknown property %q", key)
	}
	w.Flex, w.Bounds, w.Surface, w.Theme = next.Flex, next.Bounds, next.Surface, next.Theme
	if err := e.attached.app.Layout(e.attached.app.Viewport); err != nil {
		w.Flex, w.Bounds, w.Surface, w.Theme = before.Flex, before.Bounds, before.Surface, before.Theme
		_ = e.attached.app.Layout(e.attached.app.Viewport)
		return err
	}
	e.refreshProperties()
	e.controls["status"].Text = "Updated " + key + " · " + e.selected
	return nil
}

func (e *Editor) resetProperties() {
	w, err := e.attachedWidget(e.selected)
	if err != nil {
		e.fail(err)
		return
	}
	p := e.attached.original[e.selected].properties
	copy := readProperties(&fluidui.Widget{Flex: p.Flex, Bounds: p.Bounds, Surface: p.Surface, Theme: p.Theme})
	w.Flex, w.Surface, w.Theme = copy.Flex, copy.Surface, copy.Theme
	if w.Flex == nil {
		w.Bounds = copy.Bounds
	}
	if err := e.attached.app.Layout(e.attached.app.Viewport); err != nil {
		e.fail(err)
		return
	}
	e.refreshProperties()
	e.controls["status"].Text = "Properties restored; values and transitions kept."
}
