---
title: "Suchfeld"
description: "Ein Suchfeld ist eine Texteingabe mit Lupe und Schaltfläche zum Löschen, mit der Elemente in einem Dokument gesucht werden. Es meldet die Suchanfrage und bietet Aktionen zum Wechseln zum vorherigen und nächsten Treffer."
slug: "experimental/fluidui/reference/components/search-field"
sourcePath: "experimental/fluidui/reference/components/search-field.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/search-field-dark.webp?theme=dark" alt="Ein Suchfeld mit Lupensymbol, dem Platzhalter „Datei suchen“ und Pfeilsymbolen für „Zurück“ und „Weiter“ rechts daneben, über einer Statuszeile mit der Aufschrift 5 Dateien" width="511" height="137">
<img src="/assets/fluidui/reference/search-field-light.webp?theme=light" alt="Ein Suchfeld mit Lupensymbol, dem Platzhalter „Datei suchen“ und Pfeilsymbolen für „Zurück“ und „Weiter“ rechts daneben, über einer Statuszeile mit der Aufschrift 5 Dateien" width="511" height="137">
</figure>

## Beispiel

Dieser Code hat die obige Abbildung erzeugt. Er gibt ein `Element` zurück, das Sie überall dort einsetzen können, wo der Baum eines Fensters ein solches Element akzeptiert.

```go
func searchFieldExample() fluidui.Element {
	files := []string{"README.md", "main.go", "main_test.go", "go.mod", "ui.go"}
	status := fluidui.NewText("5 files", fluidui.TextProps{})
	var matches []string
	step := 0
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, Width: fluidui.Px(340)},
		fluidui.NewSearchField(fluidui.SearchFieldProps{
			Placeholder: "Find a file",
			OnChange: func(query string) {
				matches, step = nil, 0
				for _, f := range files {
					if query != "" && strings.Contains(f, strings.ToLower(query)) {
						matches = append(matches, f)
					}
				}
				status.Widget.Text = fmt.Sprintf("%d matches", len(matches))
			},
			OnNext: func() {
				if len(matches) > 0 {
					step = (step + 1) % len(matches)
					status.Widget.Text = "Showing " + matches[step]
				}
			},
			OnPrevious: func() {
				if len(matches) > 0 {
					step = (step + len(matches) - 1) % len(matches)
					status.Widget.Text = "Showing " + matches[step]
				}
			},
		}),
		status)
}
```

## API

### NewSearchField

```go
func NewSearchField(p SearchFieldProps) Element
```

NewSearchField gibt SearchField als Element zurück. Verwenden Sie Into, um auf das zugehörige \*SearchField zuzugreifen.

### SearchFieldProps

```go
type SearchFieldProps struct {
	Placeholder        string
	OnChange           func(query string)
	OnNext, OnPrevious func()
}
```

SearchFieldProps konfiguriert ein Suchfeld: eine Eingabe für die Suchanfrage mit einer Statusbeschriftung und Aktionen für den vorherigen und nächsten Treffer. Die Eingabetaste wechselt zum nächsten Treffer, Umschalt+Eingabetaste zum vorherigen und Escape löscht die Suchanfrage.

### SearchField

```go
type SearchField struct {
	// contains filtered or unexported fields
}
```

SearchField ist ein zusammengesetztes Element. Verwenden Sie Element, um es einzubinden, und anschließend die Methoden, um es auszulesen und zu aktualisieren.

#### Methoden

```go
func (s *SearchField) InputID() string
```

```go
func (s *SearchField) Query() string
```

```go
func (s *SearchField) SetQuery(q string)
```

```go
func (s *SearchField) SetStatus(text string)
```

SetStatus zeigt eine Trefferanzahl wie „3 von 12“ an.

Um diese API in einem Terminal anzuzeigen, führen Sie `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewSearchField` mit einem beliebigen der obigen Namen aus.
