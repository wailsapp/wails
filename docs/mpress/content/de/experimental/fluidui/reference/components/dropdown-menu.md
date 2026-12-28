---
title: "Dropdown-Menü"
description: "Ein Dropdown-Menü ist eine Schaltfläche, die eine Liste von Aktionen öffnet. Einträge können Tastenkürzel, Trennlinien, Häkchen und Untermenüs enthalten. Das Menü lässt sich wie ein natives Menü per Tastatur bedienen."
slug: "experimental/fluidui/reference/components/dropdown-menu"
sourcePath: "experimental/fluidui/reference/components/dropdown-menu.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/dropdown-menu-dark.webp?theme=dark" alt="Ein geöffnetes Menü unter der Schaltfläche „Mein Konto“ mit „Profil“ samt Tastenkürzel, „Abrechnung“, einer Trennlinie, der aktivierten Option „Kompakte Ansicht“ und „Hilfe“ mit einem Untermenüpfeil" width="281" height="316">
<img src="/assets/fluidui/reference/dropdown-menu-light.webp?theme=light" alt="Ein geöffnetes Menü unter der Schaltfläche „Mein Konto“ mit „Profil“ samt Tastenkürzel, „Abrechnung“, einer Trennlinie, der aktivierten Option „Kompakte Ansicht“ und „Hilfe“ mit einem Untermenüpfeil" width="281" height="316">
</figure>

## Beispiel

Dies ist der Code, mit dem die obige Abbildung erstellt wurde. Er gibt ein `Element` zurück, das überall verwendet werden kann, wo der Baum eines Fensters ein solches Element akzeptiert.

```go
func dropdownMenuExample() fluidui.Element {
	status := fluidui.NewText("Choose an action", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, AlignItems: fluidui.AlignStart},
		fluidui.NewDropdownMenu("My account", fluidui.DropdownMenuProps{
			Variant: fluidui.Outline,
			Options: []fluidui.SelectOption{
				{Value: "profile", Label: "Profile", Shortcut: "Ctrl+P"},
				{Value: "billing", Label: "Billing"},
				{Value: "sep", Kind: fluidui.MenuSeparator},
				{Value: "compact", Label: "Compact view", Kind: fluidui.MenuCheckbox, Checked: true},
				{Value: "help", Label: "Help", Children: []fluidui.SelectOption{
					{Value: "docs", Label: "Documentation"}, {Value: "support", Label: "Contact support"}}},
			},
			OnAction: func(value string) { status.Widget.Text = "Chose " + value },
		}).ID("account"),
		status)
}
```

## API

### NewDropdownMenu

```go
func NewDropdownMenu(text string, props DropdownMenuProps) Element
```

### DropdownMenuProps

```go
type DropdownMenuProps struct {
	Options  []SelectOption
	Variant  Variant
	Disabled bool
	// PopupAnimation overrides the entrance of this menu.
	PopupAnimation PopupAnimation
	OnAction       func(string)
	OnChange       func(MenuChange)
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

### MenuItemKind

```go
type MenuItemKind string
```

```go
const (
	MenuItem MenuItemKind = ""
	// MenuCheckbox toggles without dismissing the menu. Call UI.CloseSelect in
	// an event callback to dismiss it explicitly.
	MenuCheckbox  MenuItemKind = "checkbox"
	MenuRadio     MenuItemKind = "radio"
	MenuSeparator MenuItemKind = "separator"
	MenuLabel     MenuItemKind = "label"
)
```

### MenuChange

```go
type MenuChange struct {
	Value, Group string
	Checked      bool
}
```

MenuChange identifiziert einen auswählbaren Dropdown-Eintrag, dessen Status sich geändert hat.

### UI.OpenMenu

```go
func (ui *UI) OpenMenu(id string) error
```

OpenMenu öffnet ein Dropdown-Menü. Die Einträge verwenden dieselbe Tastatur-, Mausrad- und Kollisionsbehandlung wie Select. Aktionseinträge lösen Click mit ihrer Wertzeichenfolge aus.

Um diese API in einem Terminal aufzurufen, führen Sie `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewDropdownMenu` mit einem beliebigen der oben genannten Namen aus.
