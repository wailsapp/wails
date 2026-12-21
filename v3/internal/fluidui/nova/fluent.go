package nova

import "github.com/wailsapp/wails/v3/pkg/fluidui"

// Fluent constructors apply the nova skin, then take the same chainable
// modifiers as the ui package: Button("save", "Save").Variant(fluidui.Outline).OnClick(save).

func Button(id, text string) fluidui.Element { return NewButton(id, text, fluidui.ButtonProps{}) }
func Toggle(id, text string) fluidui.Element { return NewToggle(id, text, fluidui.ToggleProps{}) }
func Input(id string) fluidui.Element        { return NewInput(id, fluidui.InputProps{}) }
func Textarea(id string) fluidui.Element     { return NewTextarea(id, fluidui.TextareaProps{}) }
func Select(id string) fluidui.Element       { return NewSelect(id, fluidui.SelectProps{}) }
func Checkbox(id string) fluidui.Element     { return NewCheckbox(id, fluidui.CheckboxProps{}) }
func Switch(id string) fluidui.Element       { return NewSwitch(id, fluidui.SwitchProps{}) }
func Slider(id string) fluidui.Element       { return NewSlider(id, fluidui.SliderProps{}) }
func Text(id, text string) fluidui.Element   { return NewText(id, text) }

// Tabs is built when registered; add panels with .Tab(value, text, children...).
func Tabs(id string) fluidui.Element {
	return fluidui.Tabs().ID(id).Variant(fluidui.Default).Then(func(e fluidui.Element) fluidui.Element {
		return skinTabs(e, e.Widget.Tabs.Orientation)
	})
}
