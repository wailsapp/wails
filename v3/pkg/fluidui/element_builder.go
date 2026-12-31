package fluidui

import (
	"fmt"
	"image/color"
)

// Fluent constructors for the common controls. Each returns the same Element
// as its New* counterpart with defaults applied; refine it with the chainable
// modifiers, for example
//
//	Button("Save").Variant(Outline).OnClick(save)
//	Input().Placeholder("Your name").OnChange(setName).Fluid()
//
// Modifiers that do not apply to an element's kind are harmless but pointless;
// like the flex modifiers they must run before the element is registered.

func Button(text string) Element {
	return idButton(placeholderID(), text)
}

// idButton is Button with the ID it is given.
func idButton(id, text string) Element { return idNewButton(id, text, ButtonProps{}) }
func Text(text string) Element {
	return idText(placeholderID(), text)
}

// idText is Text with the ID it is given.
func idText(id, text string) Element { return idNewText(id, text, TextProps{}) }
func Input() Element {
	return idInput(placeholderID())
}

// idInput is Input with the ID it is given.
func idInput(id string) Element { return idNewInput(id, InputProps{}) }
func Textarea() Element {
	return idTextarea(placeholderID())
}

// idTextarea is Textarea with the ID it is given.
func idTextarea(id string) Element { return idNewTextarea(id, TextareaProps{}) }
func Checkbox() Element {
	return idCheckbox(placeholderID())
}

// idCheckbox is Checkbox with the ID it is given.
func idCheckbox(id string) Element { return idNewCheckbox(id, CheckboxProps{}) }

// Switch is the on/off switch for a setting, such as "Prevent sleep". It holds
// checked or not, and BindChecked connects it to a Ref[bool]. For a button that
// stays pressed, use Toggle.
func Switch() Element {
	return idSwitch(placeholderID())
}

// idSwitch is Switch with the ID it is given.
func idSwitch(id string) Element { return idNewSwitch(id, SwitchProps{}) }

// Toggle is a pressable toggle button with text: it looks like a button and stays
// pressed until pressed again, as a bold or italic button in a toolbar does. For an
// on/off setting, use Switch. BindChecked connects it to a Ref[bool].
func Toggle(text string) Element {
	return idToggle(placeholderID(), text)
}

// idToggle is Toggle with the ID it is given.
func idToggle(id, text string) Element { return idNewToggle(id, text, ToggleProps{}) }

// Select is a drop-down for choosing one entry from a list. Give it the entries
// with Options or SelectProps, and BindValue connects the choice to a Ref[string].
func Select() Element {
	return idSelect(placeholderID())
}

// idSelect is Select with the ID it is given.
func idSelect(id string) Element { return idNewSelect(id, SelectProps{}) }

// Slider uses the 0..100 range with step 1 until Range or Step change it.
func Slider() Element {
	return idSlider(placeholderID())
}

// idSlider is Slider with the ID it is given.
func idSlider(id string) Element { return idNewSlider(id, SliderProps{}) }

func flag(v []bool) bool { return len(v) == 0 || v[0] }

func (e Element) mutate(f func(*Widget)) Element {
	if e.Widget != nil {
		f(e.Widget)
	}
	return e
}

// handle adds a handler after any already installed, so Change and Commit
// callbacks can be set independently.
func (e Element) handle(h func(Event)) Element {
	if h == nil {
		return e
	}
	return e.mutate(func(w *Widget) {
		prev := w.OnEvent
		w.OnEvent = func(ev Event) {
			if prev != nil {
				prev(ev)
			}
			h(ev)
		}
	})
}

// Disabled, Invalid, Checked and Pressed take an optional condition:
// Disabled() disables, Disabled(busy) disables when busy is true.
func (e Element) Disabled(v ...bool) Element {
	return e.mutate(func(w *Widget) { w.Disabled = flag(v) })
}
func (e Element) Invalid(v ...bool) Element { return e.mutate(func(w *Widget) { w.Invalid = flag(v) }) }
func (e Element) Checked(v ...bool) Element { return e.mutate(func(w *Widget) { w.Checked = flag(v) }) }

// Pressed sets a Toggle's state.
func (e Element) Pressed(v ...bool) Element { return e.Checked(v...) }

func (e Element) Variant(v Variant) Element { return e.mutate(func(w *Widget) { w.Variant = v }) }
func (e Element) Placeholder(s string) Element {
	return e.mutate(func(w *Widget) { w.Placeholder = s })
}

// Trigger names the overlay or collapsible a Button opens or toggles;
// CloseTarget names the overlay it dismisses.
func (e Element) Trigger(id string) Element { return e.mutate(func(w *Widget) { w.Trigger = id }) }
func (e Element) CloseTarget(id string) Element {
	return e.mutate(func(w *Widget) { w.CloseTarget = id })
}

// Text styling.
func (e Element) FontSize(size float64) Element { return e.mutate(func(w *Widget) { w.Size = size }) }
func (e Element) Weight(weight int) Element     { return e.mutate(func(w *Widget) { w.Weight = weight }) }

// Value sets an Input or Textarea's text or a Select's chosen value.
func (e Element) Value(v string) Element {
	return e.mutate(func(w *Widget) {
		if w.Kind == SelectKind {
			w.Choice = v
		} else {
			w.Text = v
		}
	})
}

// Position sets a Slider's value.
func (e Element) Position(v float64) Element { return e.mutate(func(w *Widget) { w.Value = v }) }

// Range and Step configure a Slider.
func (e Element) Range(min, max float64) Element {
	return e.mutate(func(w *Widget) { w.Min, w.Max = min, max })
}
func (e Element) Step(step float64) Element { return e.mutate(func(w *Widget) { w.Step = step }) }

// Options sets a Select's choices.
func (e Element) Options(options []SelectOption) Element {
	return e.mutate(func(w *Widget) { w.Options = cloneSelectOptions(options) })
}

// A Card, Row, Column or other flex container given OnClick is pressed as a button
// is: by pointer, Space or Enter, and by a screen reader. Controls inside it keep
// their own clicks.
func (e Element) OnClick(fn func()) Element {
	if fn == nil {
		return e
	}
	return e.handle(elementAction(Click, fn)).mutate(func(w *Widget) { w.hasClick = true })
}

// OnChange accepts func(bool), func(string) or func(float64), whichever the
// control produces; Tabs take func(string) and an Accordion func([]string). Other
// signatures panic at construction.
func (e Element) OnChange(fn any) Element {
	switch spec := e.spec.(type) {
	case *tabsSpec:
		f, ok := fn.(func(string))
		if !ok && fn != nil {
			panic(fmt.Sprintf("fluidui: Tabs.OnChange takes func(string), not %T", fn))
		}
		spec.onChange = f
		return e
	case *accordionSpec:
		f, ok := fn.(func([]string))
		if !ok && fn != nil {
			panic(fmt.Sprintf("fluidui: Accordion.OnChange takes func([]string), not %T", fn))
		}
		spec.onChange = f
		return e
	}
	return e.handle(valueHandler(Change, fn))
}

// OnCommit fires when an Input or Slider finishes editing.
func (e Element) OnCommit(fn any) Element { return e.handle(valueHandler(Commit, fn)) }

func valueHandler(t EventType, fn any) func(Event) {
	switch f := fn.(type) {
	case nil:
		return nil
	case func(bool):
		return elementValue(t, f)
	case func(string):
		return elementValue(t, f)
	case func(float64):
		return elementValue(t, f)
	}
	panic(fmt.Sprintf("fluidui: OnChange and OnCommit take func(bool), func(string) or func(float64), not %T", fn))
}

// Card is an outlined vertical stack with 24px padding and a 16px gap; adjust
// it with the flex modifiers, for example Card(a, b).Gap(8).Padding(12).
func Card(children ...Element) Element {
	return idCard(placeholderID(), children...)
}

// idCard is Card with the ID it is given.
func idCard(id string, children ...Element) Element { return idNewCard(id, CardProps{}, children...) }

// ScrollArea starts with a 300x200 viewport; size it with Size or Fill.
func ScrollArea(children ...Element) Element {
	return idScrollArea(placeholderID(), children...)
}

// idScrollArea is ScrollArea with the ID it is given.
func idScrollArea(id string, children ...Element) Element {
	return idNewScrollArea(id, ScrollAreaProps{}, children...)
}

func Image(bitmap *Bitmap) Element {
	return idImage(placeholderID(), bitmap)
}

// idImage is Image with the ID it is given.
func idImage(id string, bitmap *Bitmap) Element { return idNewImage(id, ImageProps{Image: bitmap}) }
func Avatar() Element {
	return idAvatar(placeholderID())
}

// idAvatar is Avatar with the ID it is given.
func idAvatar(id string) Element { return idNewAvatar(id, AvatarProps{}) }
func Alert(title string) Element {
	return idAlert(placeholderID(), title)
}

// idAlert is Alert with the ID it is given.
func idAlert(id, title string) Element { return idNewAlert(id, title, AlertProps{}) }
func Empty(title string) Element {
	return idEmpty(placeholderID(), title)
}

// idEmpty is Empty with the ID it is given.
func idEmpty(id, title string) Element { return idNewEmpty(id, title, EmptyProps{}) }
func Item(title string) Element {
	return idItem(placeholderID(), title)
}

// idItem is Item with the ID it is given.
func idItem(id, title string) Element { return idNewItem(id, title, ItemProps{}) }

// Description, Icon: Alert, Empty, Item (and the description of overlays).
func (e Element) Description(s string) Element {
	if p, ok := e.spec.(*FieldProps); ok {
		p.Description = s
		return e
	}
	return e.mutate(func(w *Widget) { w.Content = s })
}

// Icon shows the Lucide icon called name, for a name known only as a string, such
// as one read from data. Where the icon is known when the code is written, prefer
// IconSlots on the component's props, or NewIcon for an icon of its own: they take
// a typed lucide.Icon, so a wrong name does not compile.
func (e Element) Icon(name string) Element { return e.mutate(func(w *Widget) { w.Icon = name }) }

// Fallback is an Avatar's initials, shown when it has no image.
func (e Element) Fallback(s string) Element { return e.mutate(func(w *Widget) { w.Text = s }) }

// Image sets an Avatar's picture; Fit shapes an Image or Avatar.
func (e Element) Image(b *Bitmap) Element  { return e.mutate(func(w *Widget) { w.Image = b }) }
func (e Element) Fit(fit ImageFit) Element { return e.mutate(func(w *Widget) { w.ImageFit = fit }) }

// Radius rounds an Image, and the corners of what Background, Border and Shadow
// paint, set before them or after. On a widget that paints a panel, such as a Card or
// Dialog, it replaces the skin's rounding.
func (e Element) Radius(r float64) Element {
	return e.mutate(func(w *Widget) { w.ImageRadius = r }).restyle(SurfaceRadius, func(style *SurfaceStyle) { style.Radius = r })
}

// Background paints any element's box: fluidui.Solid(colour), fluidui.LinearFill(angle,
// colours...), fluidui.RadialFill(colours...), fluidui.BitmapFill(bitmap) or fluidui.TileFill(bitmap).
// On a widget that paints a panel, such as a Card, Dialog, Sheet, Popover or HoverCard,
// it replaces the fill alone: the skin's border, shadow and rounding stay, in any skin
// and either mode, unless Border, Shadow or Radius replace them too. It changes neither
// layout nor clipping: children paint over it, and past its rounded corners if they
// reach them, unless ClipContent is set. Fill, by contrast, is layout.
func (e Element) Background(p Paint) Element {
	return e.restyle(SurfaceFill, func(style *SurfaceStyle) { style.Fill = p })
}

// Border strokes the element's box inside its edge, without changing layout. On a
// widget that paints a panel it replaces the skin's border.
func (e Element) Border(width float64, p Paint) Element {
	return e.restyle(SurfaceBorder, func(style *SurfaceStyle) { style.BorderWidth, style.Border = width, p })
}

// Shadow sets the shadows of the element's box; fluidui.Elevation(level) makes some. On a
// widget that paints a panel it replaces the skin's shadow.
func (e Element) Shadow(shadows ...BoxShadow) Element {
	return e.restyle(SurfaceShadow, func(style *SurfaceStyle) { style.Shadows = shadows })
}

// Opacity sets the opacity of the element and its rendered descendants as a
// group. Content drawn in a separate overlay pass, such as an open popover, is
// not part of that group. It is 1 when unset; 0 is invisible but keeps its
// layout, focus and pointer interaction, except for native system web views:
// they publish no visible region unless fully opaque, so their native browser
// is not shown.
func (e Element) Opacity(opacity float64) Element {
	return e.mutate(func(w *Widget) { w.Opacity = &opacity })
}

// ClipContent clips the element's children to the inside of its rounded box, so that an
// image or a full-bleed child stops at the corners and a border stays on top. The
// corners are the element's Radius, or those of the panel its skin paints. A click on
// what is clipped off does not reach the child. The element's own shadow is outside the
// clip, and layout does not change. A child that opens an overlay still opens it over
// everything.
func (e Element) ClipContent(on ...bool) Element {
	return e.mutate(func(w *Widget) { w.ClipContent = flag(on) })
}

// restyle changes one part of the element's surface and keeps the rest, so that
// the surface's modifiers compose in any order. WithSurface replaces a whole style;
// this is that, for one part of it, and what a skin paints stays in the other parts.
func (e Element) restyle(part SurfaceParts, change func(*SurfaceStyle)) Element {
	if e.Widget == nil {
		return e
	}
	style, parts := SurfaceStyle{Radius: e.Widget.ImageRadius}, e.Widget.SurfaceParts|part
	if e.Widget.Surface != nil {
		style = *e.Widget.Surface
		if e.Widget.SurfaceParts == 0 {
			parts = 0 // a whole style stays one
		}
	}
	change(&style)
	e.Widget.Surface, e.Widget.SurfaceParts = &style, parts
	return e
}

// ContentSize and Offset configure a ScrollArea; OnScroll takes func(ScrollOffset).
func (e Element) ContentSize(width, height float64) Element {
	return e.mutate(func(w *Widget) { w.ContentWidth, w.ContentHeight = width, height })
}
func (e Element) Offset(o ScrollOffset) Element {
	return e.mutate(func(w *Widget) { w.ScrollX, w.ScrollY = o.X, o.Y })
}
func (e Element) OnScroll(fn func(ScrollOffset)) Element { return e.handle(elementValue(Scroll, fn)) }

// Resizable lets users drag a Textarea's grip to change its height. Textareas
// are fixed-size unless this (or TextareaProps.Resizable) is set.
func (e Element) Resizable(on ...bool) Element {
	return e.mutate(func(w *Widget) { w.AllowResize = flag(on) })
}

// For makes a Label act as the caption of the control with the given ID:
// pressing the label focuses the control and, for a Checkbox, Switch, Radio
// or Toggle, activates it like a click on the control itself.
func (e Element) For(controlID string) Element {
	return e.mutate(func(w *Widget) {
		w.labelFor = controlID
		w.component = &componentHooks{pointer: func(ui *UI, label *Widget, phase pointerPhase, x, y float64) bool {
			if !ui.worldBounds(label).Contains(x, y) || !ui.pointVisible(label, x, y) {
				return false
			}
			// A label is not hit itself, so what is hit there is either around it or
			// on top of it, such as a popover over a dialog's rows: then it takes the press.
			if hit := ui.hit(x, y); hit != nil && !ui.descendant(label, hit.ID) {
				return false
			}
			target := ui.byID[label.labelFor] // a row of a List gives the control another ID
			if phase != pointerDown || target == nil || !ui.enabled(target) {
				return true
			}
			ui.chooseRowOf(label)
			if ui.tabStop(target) {
				ui.setFocus(target, false)
			}
			switch target.Kind {
			case CheckboxKind, RadioKind, SwitchKind, ToggleKind:
				ui.activate(target)
			}
			return true
		}}
	})
}

// Tone recolours an element with a named accent: Badge, Button, Toggle,
// ToggleGroup, Alert, Checkbox, Switch, Radio, Slider, Progress, Text and Typography
// honour it.
func (e Element) Tone(t Tone) Element { return e.mutate(func(w *Widget) { w.Tone = t }) }

// Muted is Tone(ToneMuted): the theme's quieter colour, for secondary text.
func (e Element) Muted() Element { return e.Tone(ToneMuted) }

// Color recolours an element with your own accent; it overrides Tone.
func (e Element) Color(c color.NRGBA) Element {
	return e.mutate(func(w *Widget) { w.AccentColor = c })
}
