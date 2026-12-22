---
title: "Native Auswahlliste"
description: "Ein natives Auswahlfeld ist ein Dropdown-Menü, das eine einfache Liste von Optionen übernimmt und sich wie ein plattformspezifisches Auswahlfeld verhält. Das Menü wird zusammen mit dem übrigen Fenster auf der GPU gezeichnet, nicht vom Betriebssystem."
slug: "experimental/fluidui/reference/components/native-select"
sourcePath: "experimental/fluidui/reference/components/native-select.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/native-select-dark.webp?theme=dark" alt="Ein Dropdown-Feld mit dem Platzhalter „Sprache auswählen“ und einem Chevron über der Zeile „Sprache auswählen“" width="420" height="147">
<img src="/assets/fluidui/reference/native-select-light.webp?theme=light" alt="Ein Dropdown-Feld mit dem Platzhalter „Sprache auswählen“ und einem Chevron über der Zeile „Sprache auswählen“" width="420" height="147">
</figure>

## Beispiel

Dies ist der Code, der die obige Abbildung erzeugt hat. Er gibt ein `Element` zurück, das Sie überall dort einfügen können, wo der Baum eines Fensters ein solches Element akzeptiert.

```go
func nativeSelectExample() fluidui.Element {
	status := fluidui.NewText("Pick a language", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, Width: fluidui.Px(260)},
		fluidui.NewNativeSelect(fluidui.NativeSelectProps{
			Placeholder: "Choose a language",
			Options: []fluidui.SelectOption{
				{Value: "go", Label: "Go"},
				{Value: "rust", Label: "Rust"},
				{Value: "ts", Label: "TypeScript"},
			},
			OnChange: func(language string) { status.Widget.Text = "Selected: " + language },
		}),
		status)
}
```

## API

### NewNativeSelect

```go
func NewNativeSelect(props NativeSelectProps) Element
```

### NativeSelectProps

```go
type NativeSelectProps struct {
	Options            []SelectOption
	Value, Placeholder string
	Disabled, Invalid  bool
	OnChange           func(string)
}
```

NativeSelectProps stellt die plattformtypische Semantik einer Auswahlliste über das native GPU-Menü bereit. Es handelt sich weder um ein betriebssystemeigenes Popup noch um ein HTML-Select.

### SelectOption

```go
type SelectOption struct {
	Value, Label string
	// Icons occupies the label row; selection marks, shortcuts and submenu arrows retain their own slots.
	Icons    IconSlots
	Disabled bool
	Kind     MenuItemKind
	Checked  bool
	Group    string
	Variant  Variant
	// Children turn an action into a submenu trigger. Values are unique across
	// the whole menu tree so Click and Change identify a single item.
	Children     []SelectOption
	SubmenuWidth float64
	Shortcut     string
	Inset        bool
}
```

SelectOption trennt den an Go übergebenen Wert von seiner angezeigten Beschriftung.

Um diese API im Terminal anzuzeigen, führen Sie `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewNativeSelect` mit einem beliebigen der oben genannten Namen aus.
