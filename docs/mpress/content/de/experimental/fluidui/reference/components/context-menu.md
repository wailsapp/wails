---
title: "Kontextmenü"
description: "Ein Kontextmenü wird an der Stelle geöffnet, an der der Benutzer mit der rechten Maustaste klickt, oder über die Tastatur mit Umschalt+F10. Es enthält Aktionen für das Element unter dem Zeiger und akzeptiert dieselben Optionen wie ein Dropdown-Menü."
slug: "experimental/fluidui/reference/components/context-menu"
sourcePath: "experimental/fluidui/reference/components/context-menu.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/context-menu-dark.webp?theme=dark" alt="Eine Dateizeile namens Quarterly report.pdf mit einem daneben geöffneten Menü, das Öffnen, Umbenennen, eine Trennlinie und In Papierkorb verschieben in Rot auflistet" width="639" height="260">
<img src="/assets/fluidui/reference/context-menu-light.webp?theme=light" alt="Eine Dateizeile namens Quarterly report.pdf mit einem daneben geöffneten Menü, das Öffnen, Umbenennen, eine Trennlinie und In Papierkorb verschieben in Rot auflistet" width="639" height="260">
</figure>

## Beispiel

Mit diesem Code wurde die obige Abbildung erzeugt. Er gibt ein `Element` zurück, das überall verwendet werden kann, wo der Baum eines Fensters ein solches Element akzeptiert.

```go
func contextMenuExample() fluidui.Element {
	status := fluidui.NewText("Right-click the file", fluidui.TextProps{})
	file := fluidui.NewContextMenu(fluidui.ContextMenuProps{
		Options: []fluidui.SelectOption{
			{Value: "open", Label: "Open", Shortcut: "Enter"},
			{Value: "rename", Label: "Rename", Shortcut: "F2"},
			{Value: "sep", Kind: fluidui.MenuSeparator},
			{Value: "delete", Label: "Move to trash", Variant: fluidui.Destructive},
		},
		OnAction: func(value string) { status.Widget.Text = "Chose " + value },
	}, fluidui.NewItem("Quarterly report.pdf", fluidui.ItemProps{Description: "2.4 MB, edited yesterday", Variant: fluidui.Outline})).ID("file").
		WithWidth(fluidui.Px(320))
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, AlignItems: fluidui.AlignStart}, file, status)
}
```

## API

### NewContextMenu

```go
func NewContextMenu(props ContextMenuProps, children ...Element) Element
```

### ContextMenuProps

```go
type ContextMenuProps = DropdownMenuProps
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

### UI.OpenContextMenu

```go
func (ui *UI) OpenContextMenu(id string, x, y float64) error
```

OpenContextMenu öffnet das Menü an einem Viewport-Punkt, angegeben in logischen Pixeln. Das Menü wird bevorzugt rechts von diesem Punkt angezeigt und bei Bedarf auf die andere Seite verschoben oder versetzt, damit es innerhalb des Viewports bleibt.

Um diese API in einem Terminal anzuzeigen, führen Sie `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewContextMenu` mit einem beliebigen der oben genannten Namen aus.
