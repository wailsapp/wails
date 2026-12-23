---
title: "Kombinationsfeld"
description: "Ein Kombinationsfeld ist ein Texteingabefeld mit einer Vorschlagsliste, die beim Tippen eingegrenzt wird. Es eignet sich für lange Listen und ermöglicht das Löschen der Auswahl."
slug: "experimental/fluidui/reference/components/combobox"
sourcePath: "experimental/fluidui/reference/components/combobox.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/combobox-dark.webp?theme=dark" alt="Ein Kombinationsfeld mit dem Platzhalter „Framework suchen“ und der darunter geöffneten Liste mit Wails, Gio, Ebitengine und Fyne" width="487" height="315">
<img src="/assets/fluidui/reference/combobox-light.webp?theme=light" alt="Ein Kombinationsfeld mit dem Platzhalter „Framework suchen“ und der darunter geöffneten Liste mit Wails, Gio, Ebitengine und Fyne" width="487" height="315">
</figure>

## Beispiel

Dieser Code hat die obige Abbildung erzeugt. Er gibt ein `Element` zurück, das Sie überall dort einsetzen können, wo die Baumstruktur eines Fensters ein solches Element akzeptiert.

```go
func comboboxExample() fluidui.Element {
	status := fluidui.NewText("Search a framework", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, Width: fluidui.Px(300)},
		fluidui.NewCombobox(fluidui.ComboboxProps{
			Placeholder: "Search a framework",
			Options: fluidui.ComboboxOptions{
				ShowClear:     true,
				AutoHighlight: true,
				Options: []fluidui.ComboboxOption{
					{Value: "wails", Text: "Wails"},
					{Value: "gio", Text: "Gio"},
					{Value: "ebiten", Text: "Ebitengine"},
					{Value: "fyne", Text: "Fyne"},
				},
			},
			OnChange: func(choice fluidui.ComboboxSelection) { status.Widget.Text = "Selected: " + choice.Text },
		}).ID("framework"),
		status)
}
```

## API

### NewCombobox

```go
func NewCombobox(props ComboboxProps) Element
```

### ComboboxProps

```go
type ComboboxProps struct {
	Options            ComboboxOptions
	Placeholder        string
	Disabled, Invalid  bool
	OnChange, OnCommit func(ComboboxSelection)
	OnQueryChange      func(string)
	OnOpenChange       func(bool)
}
```

### ComboboxOptions

```go
type ComboboxOptions struct {
	Options                    []ComboboxOption
	Selected, Query, EmptyText string
	ShowClear, AutoHighlight   bool
	DisableLoop                bool
	MaxHeight                  float64
	Filter                     func(ComboboxOption, string) bool
	// contains filtered or unexported fields
}
```

ComboboxOptions konfiguriert ein bearbeitbares Kombinationsfeld mit Einfachauswahl. Selected ist ein bestätigter Value, während Query die bearbeitbare Beschriftung ist. Die generierte ID+"::input" unterstützt die normale Textauswahl, den Bearbeitungsverlauf und die Zwischenablage. Verwenden Sie nach Add die Setter, statt Selected oder Query direkt Werte zuzuweisen.

Beim Filtern bleibt die Reihenfolge der Optionen erhalten. Dabei werden Beschriftungen und Keywords ohne Beachtung der Groß- und Kleinschreibung auf übereinstimmende Teilzeichenfolgen geprüft. Filter kann eine gebietsschemaspezifische Suche oder eine andere Strategie bereitstellen; die Standardeinstellung bildet die Gebietsschemaregeln von Intl.Collator nicht nach. MaxHeight begrenzt die scrollbare Liste (standardmäßig 348 logische Pixel). AutoHighlight markiert während der Eingabe das erste aktivierte Ergebnis; andernfalls werden Ergebnisse nur durch die Pfeiltasten oder Zeigerbewegungen markiert. Die Navigation springt standardmäßig am Ende wieder zum Anfang.

### ComboboxOption

```go
type ComboboxOption struct {
	Value, Text string
	Icons       IconSlots
	Disabled    bool
	Keywords    []string
}
```

ComboboxOption stellt eine einzelne Auswahlmöglichkeit dar. Value darf nicht leer sein und muss eindeutig sein; Text verwendet standardmäßig Value. Deaktivierte Auswahlmöglichkeiten bleiben sichtbar, können jedoch nicht ausgewählt werden.

### ComboboxSelection

```go
type ComboboxSelection struct{ Value, Text string }
```

ComboboxSelection ist eine unveränderliche Momentaufnahme der bestätigten Auswahl. Nach dem Löschen sind beide Felder leer; markierte Ergebnisse gelten nicht als Auswahl.

### UI.OpenCombobox

```go
func (ui *UI) OpenCombobox(id string) error
```

OpenCombobox öffnet die verankerte Liste, während der Tastaturfokus im zugehörigen Eingabefeld bleibt.

Um diese API in einem Terminal anzuzeigen, führen Sie `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewCombobox` mit einem beliebigen der oben genannten Namen aus.
