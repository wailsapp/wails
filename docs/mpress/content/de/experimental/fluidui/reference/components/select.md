---
title: "Auswahlfeld"
description: "Ein Auswahlfeld zeigt die ausgewählte Option auf einer Schaltfläche an und führt die Optionen in einem Pop-up auf. Es unterstützt Gruppen, Symbole und die Tastatursuche."
slug: "experimental/fluidui/reference/components/select"
sourcePath: "experimental/fluidui/reference/components/select.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/select-dark.webp?theme=dark" alt="Ein Auswahlfeld mit „Banane“ und dem darunter geöffneten Pop-up, das „Apfel“, „Banane“ (mit Häkchen), „Kirsche“ und „Weintraube“ auflistet" width="436" height="312">
<img src="/assets/fluidui/reference/select-light.webp?theme=light" alt="Ein Auswahlfeld mit „Banane“ und dem darunter geöffneten Pop-up, das „Apfel“, „Banane“ (mit Häkchen), „Kirsche“ und „Weintraube“ auflistet" width="436" height="312">
</figure>

## Beispiel

Dieser Code hat die obige Abbildung erzeugt. Er gibt ein `Element` zurück, das überall verwendet werden kann, wo der Baum eines Fensters ein solches Element akzeptiert.

```go
func selectExample() fluidui.Element {
	status := fluidui.NewText("Pick a fruit", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, Width: fluidui.Px(260)},
		fluidui.NewSelect(fluidui.SelectProps{
			Placeholder: "Select a fruit",
			Value:       "banana",
			Options: []fluidui.SelectOption{
				{Value: "apple", Label: "Apple"},
				{Value: "banana", Label: "Banana"},
				{Value: "cherry", Label: "Cherry"},
				{Value: "grape", Label: "Grape"},
			},
			OnChange: func(fruit string) { status.Widget.Text = "You picked " + fruit },
		}).ID("fruit"),
		status)
}
```

## API

### NewSelect

```go
func NewSelect(props SelectProps) Element
```

### SelectProps

```go
type SelectProps struct {
	Value, Placeholder string
	Options            []SelectOption
	Disabled, Invalid  bool
	// PopupAnimation overrides the entrance of this select's menu.
	PopupAnimation PopupAnimation
	OnChange       func(string)
}
```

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

### UI.OpenSelect

```go
func (ui *UI) OpenSelect(id string) error
```

OpenSelect öffnet die Liste eines aktivierten Auswahlfelds. PopupBounds kann die standardmäßige Platzierung unterhalb des auslösenden Elements überschreiben; die Optionen werden in Zeilen mit einer Höhe von 32 px angezeigt.

Um diese API in einem Terminal zu lesen, führe `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewSelect` mit einem beliebigen der oben genannten Namen aus.
