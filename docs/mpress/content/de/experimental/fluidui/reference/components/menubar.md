---
title: "Menüleiste"
description: "Eine Menüleiste ist die Reihe von Menüs am oberen Rand einer Anwendung: Datei, Bearbeiten, Ansicht. Jedes davon öffnet ein Menü mit Aktionen. Sobald eines geöffnet ist, öffnen sich die anderen, wenn der Mauszeiger darüber bewegt wird oder sie mit den Pfeiltasten ausgewählt werden."
slug: "experimental/fluidui/reference/components/menubar"
sourcePath: "experimental/fluidui/reference/components/menubar.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/menubar-dark.webp?theme=dark" alt="Eine Zeile mit „Letzte Aktion: keine“ über einer Menüleiste mit „Datei“, „Bearbeiten“ und „Ansicht“. Darunter ist das Menü „Datei“ geöffnet und enthält „Neues Fenster“, „Öffnen“, eine Trennlinie und „Beenden“, jeweils mit einem Tastenkürzel" width="645" height="320">
<img src="/assets/fluidui/reference/menubar-light.webp?theme=light" alt="Eine Zeile mit „Letzte Aktion: keine“ über einer Menüleiste mit „Datei“, „Bearbeiten“ und „Ansicht“. Darunter ist das Menü „Datei“ geöffnet und enthält „Neues Fenster“, „Öffnen“, eine Trennlinie und „Beenden“, jeweils mit einem Tastenkürzel" width="645" height="320">
</figure>

## Beispiel

Dies ist der Code, mit dem die obige Abbildung erstellt wurde. Er gibt ein `Element` zurück, das überall dort eingesetzt werden kann, wo der Baum eines Fensters ein solches Element akzeptiert.

```go
func menubarExample() fluidui.Element {
	status := fluidui.NewText("Last action: none", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, Width: fluidui.Px(420)},
		status,
		fluidui.NewMenubar(fluidui.MenubarOptions{
			Menus: []fluidui.MenubarMenu{
				{ID: "file", Label: "File", Items: []fluidui.SelectOption{
					{Value: "new", Label: "New window", Shortcut: "Ctrl+N"},
					{Value: "open", Label: "Open...", Shortcut: "Ctrl+O"},
					{Value: "sep", Kind: fluidui.MenuSeparator},
					{Value: "quit", Label: "Quit", Shortcut: "Ctrl+Q"}}},
				{ID: "edit", Label: "Edit", Items: []fluidui.SelectOption{
					{Value: "undo", Label: "Undo", Shortcut: "Ctrl+Z"}, {Value: "redo", Label: "Redo", Shortcut: "Ctrl+Shift+Z"}}},
				{ID: "view", Label: "View", Items: []fluidui.SelectOption{
					{Value: "sidebar", Label: "Sidebar", Kind: fluidui.MenuCheckbox, Checked: true}, {Value: "zoom", Label: "Zoom in"}}},
			},
			OnAction: func(value string) { status.Widget.Text = "Last action: " + value },
		}).ID("bar"))
}
```

## API

### NewMenubar

```go
func NewMenubar(options MenubarOptions) Element
```

NewMenubar ist eine Anwendungsmenüleiste. Options.ID wird durch id ersetzt. Über Into kann auf die zugehörige \*Menubar zugegriffen werden.

### MenubarOptions

```go
type MenubarOptions struct {
	ID, Parent string
	Bounds     Rect
	Flex       *FlexStyle
	Menus      []MenubarMenu
	OnAction   func(string)
	OnChange   func(MenuChange)
}
```

### MenubarMenu

```go
type MenubarMenu struct {
	ID, Label string
	Disabled  bool
	Items     []SelectOption
}
```

### Menubar

```go
type Menubar struct {
	// contains filtered or unexported fields
}
```

#### Methoden

```go
func (m *Menubar) Root() *Widget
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

### UI.AddMenubar

```go
func (ui *UI) AddMenubar(options MenubarOptions) (*Menubar, error)
```

### UI.OpenMenu

```go
func (ui *UI) OpenMenu(id string) error
```

OpenMenu öffnet ein Dropdown-Menü. Die Einträge verwenden dieselbe Tastatur-, Mausrad- und Kollisionsbehandlung wie Select. Aktionseinträge lösen Click mit ihrer Wertzeichenfolge aus.

Um diese API in einem Terminal zu lesen, führe `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewMenubar` mit einem beliebigen der obigen Namen aus.
