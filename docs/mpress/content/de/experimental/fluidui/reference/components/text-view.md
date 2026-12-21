---
title: "Textansicht"
description: "Eine Textansicht zeigt schreibgeschützten Text in einer nichtproportionalen Schrift an, optional mit Zeilennummern und Syntaxfarben. Benutzer können scrollen und Text auswählen; die Anwendung behält die Kopie."
slug: "experimental/fluidui/reference/components/text-view"
sourcePath: "experimental/fluidui/reference/components/text-view.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/text-view-dark.webp?theme=dark" alt="Eine Go-Quelldatei mit Zeilennummern und farblich hervorgehobenen Schlüsselwörtern, Zeichenketten und Funktionsaufrufen" width="814" height="425">
<img src="/assets/fluidui/reference/text-view-light.webp?theme=light" alt="Eine Go-Quelldatei mit Zeilennummern und farblich hervorgehobenen Schlüsselwörtern, Zeichenketten und Funktionsaufrufen" width="814" height="425">
</figure>

## Beispiel

Dies ist der Code, der die obige Abbildung erzeugt hat. Er gibt ein `Element` zurück, das Sie überall dort einsetzen können, wo der Baum eines Fensters ein solches Element akzeptiert.

```go
func textViewExample() fluidui.Element {
	return fluidui.NewTextView(fluidui.TextViewOptions{
		Text: `package main

import (
	"log"
	"net/http"
)

func main() {
	http.Handle("/", http.FileServer(http.Dir("public")))
	log.Fatal(http.ListenAndServe(":8080", nil))
}
`,
		Language:    syntax.Go,
		LineNumbers: true,
		Flex:        &fluidui.FlexStyle{Height: fluidui.Px(270)},
	}).ID("server")
}
```

## API

### NewTextView

```go
func NewTextView(options TextViewOptions) Element
```

NewTextView ist ein scrollbares, schreibgeschütztes Textdokument. id ersetzt Options.ID. Mit Into greifen Sie auf die zugehörige \*TextView zu.

### TextViewOptions

```go
type TextViewOptions struct {
	ID, Parent, Text string
	Bounds           Rect
	Flex             *FlexStyle
	LineNumbers      bool
	Language         syntax.Language
}
```

TextViewOptions konfiguriert ein schreibgeschütztes, nicht umbrochenes Dokument in nichtproportionaler Schrift. Für das Kopieren ist die Anwendung zuständig; Text gibt den exakten Originaltext einschließlich Zeilenumbrüchen zurück.

### UI.AddTextView

```go
func (ui *UI) AddTextView(options TextViewOptions) (*TextView, error)
```

### TextView

```go
type TextView struct {
	// contains filtered or unexported fields
}
```

TextView zeichnet nur sichtbare Zeilen und verwendet die üblichen nativen Bildlaufleisten. Es handelt sich um eine Dokumentvorschau, nicht um einen Editor; die Benutzeroberfläche bietet weder Auswahl- noch Änderungsfunktionen.

#### Methoden

```go
func (v *TextView) Root() *Widget
```

```go
func (v *TextView) SetLanguage(language syntax.Language) error
```

```go
func (v *TextView) SetText(text string) error
```

SetText ersetzt das Dokument und setzt die Scrollposition nach links oben zurück.

```go
func (v *TextView) Text() string
```


Um diese API in einem Terminal zu lesen, führen Sie `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewTextView` mit einem beliebigen der oben genannten Namen aus.
