---
title: "Befehl"
description: "Eine Befehlspalette ist ein Suchfeld für eine Liste von Aktionen. Eingaben filtern die Liste, mit den Pfeiltasten navigieren Sie darin und mit der Eingabetaste führen Sie die ausgewählte Aktion aus."
slug: "experimental/fluidui/reference/components/command"
sourcePath: "experimental/fluidui/reference/components/command.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/command-dark.webp?theme=dark" alt="Eine Befehlspalette mit einem Suchfeld mit dem Text „Befehl eingeben oder suchen“ und zwei Aktionsgruppen, „Datei“ und „Ansicht“, wobei jede Aktion ihr Tastenkürzel anzeigt" width="644" height="567">
<img src="/assets/fluidui/reference/command-light.webp?theme=light" alt="Eine Befehlspalette mit einem Suchfeld mit dem Text „Befehl eingeben oder suchen“ und zwei Aktionsgruppen, „Datei“ und „Ansicht“, wobei jede Aktion ihr Tastenkürzel anzeigt" width="644" height="567">
</figure>

## Beispiel

Mit diesem Code wurde die obige Abbildung erstellt. Er gibt ein `Element` zurück, das Sie überall dort einfügen können, wo der Baum eines Fensters ein solches Element akzeptiert.

```go
func commandExample() fluidui.Element {
	status := fluidui.NewText("Type to search, Enter to run", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12},
		fluidui.NewCommand(fluidui.CommandProps{
			Options: fluidui.CommandOptions{
				Placeholder: "Type a command or search...",
				EmptyText:   "No results found.",
				Groups: []fluidui.CommandGroup{
					{ID: "file", Heading: "File"},
					{ID: "view", Heading: "View", SeparatorBefore: true},
				},
				Items: []fluidui.CommandItem{
					{ID: "new", Text: "New file", Group: "file", Shortcut: "Ctrl+N"},
					{ID: "open", Text: "Open folder", Group: "file", Shortcut: "Ctrl+O"},
					{ID: "save", Text: "Save all", Group: "file", Shortcut: "Ctrl+Shift+S"},
					{ID: "sidebar", Text: "Toggle sidebar", Group: "view", Shortcut: "Ctrl+B"},
					{ID: "zoom", Text: "Zoom in", Group: "view", Keywords: []string{"bigger"}},
				},
			},
			OnSelect: func(selection fluidui.CommandSelection) { status.Widget.Text = "Ran " + selection.Text },
		}).WithWidth(fluidui.Px(420)),
		status)
}
```

## API

### NewCommand

```go
func NewCommand(props CommandProps) Element
```

### CommandProps

```go
type CommandProps struct {
	Options  CommandOptions
	Disabled bool
	OnChange func(CommandState)
	OnSelect func(CommandSelection)
}
```

### CommandOptions

```go
type CommandOptions struct {
	Items                                       []CommandItem
	Groups                                      []CommandGroup
	Query, Selected, Placeholder, EmptyText     string
	Loop, DisableFiltering                      bool
	DisablePointerSelection, DisableVimBindings bool
	Filter                                      func(value, search string, keywords []string) float64
	// contains filtered or unexported fields
}
```

CommandOptions konfiguriert eine durchsuchbare Aktionsliste. Das generierte untergeordnete Element vom Typ InputKind mit der ID ID+"::input" erhält den Tastaturfokus und unterstützt die üblichen APIs zur Textbearbeitung und Zwischenablage. Selected ist die ID eines Eintrags. Query und Selected können mit SetCommandQuery und SetCommandSelected geändert werden. Filter gibt bei einer Übereinstimmung eine positive Bewertung zurück; höhere Bewertungen werden zuerst sortiert. nil verwendet die standardmäßige unscharfe Bewertungsfunktion von cmdk. DisableFiltering zeigt alle Einträge in der Reihenfolge ihrer Deklaration an.

### CommandItem

```go
type CommandItem struct {
	ID, Text, Value, Group, Icon, Shortcut string
	Icons                                  IconSlots
	Keywords                               []string
	Disabled                               bool
	// PaintIcon draws custom content in the 16px icon slot. When present it
	// takes precedence over Icons.Leading and Icon and inherits clipping and opacity.
	PaintIcon func(*Renderer, Rect)
}
```

CommandItem ist eine Aktion in einem Befehlsmenü. ID muss innerhalb des Menüs eindeutig sein. Value verwendet standardmäßig Text; Keywords sind zusätzliche Suchaliase. Group bezeichnet die ID einer CommandGroup oder ist bei einer nicht gruppierten Aktion leer. Shortcut ist ein visueller Hinweis und kein automatisch registriertes globales Tastenkürzel.

### CommandGroup

```go
type CommandGroup struct {
	ID, Heading     string
	SeparatorBefore bool
}
```

CommandGroup stellt eine Überschrift und optional ein Trennzeichen vor einer Gruppe bereit. Ohne Suchanfrage behalten Gruppen die Reihenfolge ihrer Deklaration bei; während der Filterung werden sie nach ihrem am besten passenden Eintrag sortiert. Trennzeichen werden während der Filterung ausgeblendet.

### CommandSelection

```go
type CommandSelection struct {
	ID, Value, Text, Query string
}
```

CommandSelection wird bei Commit ausgelöst, wenn die Eingabetaste gedrückt oder ein Klick auf einen Eintrag abgeschlossen wird. Das bloße Verschieben des aktiven Ergebnisses oder Bearbeiten der Suchanfrage führt keine Aktionen aus.

### CommandState

```go
type CommandState struct {
	Query, Selected string
	VisibleIDs      []string
}
```

CommandState wird bei Change ausgelöst, wenn sich die Suchanfrage oder das aktive Ergebnis ändert. VisibleIDs ist eine Kopie in Anzeigereihenfolge; deaktivierte Ergebnisse bleiben sichtbar.

Um diese API in einem Terminal anzuzeigen, führen Sie `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewCommand` mit einem beliebigen der oben genannten Namen aus.
