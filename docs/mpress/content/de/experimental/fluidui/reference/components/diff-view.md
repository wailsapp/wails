---
title: "Diff-Ansicht"
description: "Eine Diff-Ansicht zeigt zeilenweise die Unterschiede zwischen zwei Texten an – mit alten und neuen Zeilennummern, Plus- und Minusmarkierungen sowie farblich hinterlegten Zeilen. Hinzugefügte und entfernte Zeilen behalten ihre Syntaxfarben."
slug: "experimental/fluidui/reference/components/diff-view"
sourcePath: "experimental/fluidui/reference/components/diff-view.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/diff-view-dark.webp?theme=dark" alt="Ein vereinheitlichtes Diff einer Go-Funktion, in dem eine rot markierte Zeile entfernt und zwei grün markierte Zeilen hinzugefügt wurden; die Zeilennummern stehen links" width="828" height="319">
<img src="/assets/fluidui/reference/diff-view-light.webp?theme=light" alt="Ein vereinheitlichtes Diff einer Go-Funktion, in dem eine rot markierte Zeile entfernt und zwei grün markierte Zeilen hinzugefügt wurden; die Zeilennummern stehen links" width="828" height="319">
</figure>

## Beispiel

Dieser Code hat die obige Abbildung erzeugt. Er gibt ein `Element` zurück, das überall eingefügt werden kann, wo der Baum eines Fensters ein solches Element akzeptiert.

```go
func diffViewExample() fluidui.Element {
	before := "func parseConfig(path string) (Config, error) {\n\tif path == \"\" {\n\t\treturn Config{}, errNoPath\n\t}\n\tcfg, err := load(path)\n\treturn cfg, err\n}\n"
	after := "func parseConfig(path string) (Config, error) {\n\tif path == \"\" {\n\t\treturn Config{}, errNoPath\n\t}\n\tcfg := defaults()\n\terr := load(path, &cfg)\n\treturn cfg, err\n}\n"
	// CompareText can take a while on large files; call it off the UI goroutine there.
	changes, err := fluidui.CompareText(context.Background(), before, after)
	if err != nil {
		return fluidui.NewText(err.Error(), fluidui.TextProps{})
	}
	return fluidui.NewDiffView(fluidui.DiffViewOptions{
		Diff:     changes,
		Language: syntax.Go,
		Flex:     &fluidui.FlexStyle{Height: fluidui.Px(215)},
	}).ID("config")
}
```

## API

### NewDiffView

```go
func NewDiffView(options DiffViewOptions) Element
```

NewDiffView ist ein vereinheitlichtes Diff mit Zeilennummern und +/-Markierungen. Options.ID wird durch id ersetzt. Verwende Into, um auf die zugehörige \*DiffView zuzugreifen.

### DiffViewOptions

```go
type DiffViewOptions struct {
	ID, Parent string
	Bounds     Rect
	Flex       *FlexStyle
	Diff       TextDiff
	Language   syntax.Language
}
```

### CompareText

```go
func CompareText(ctx context.Context, before, after string) (TextDiff, error)
```

CompareText berechnet ein zeilenbasiertes Diff, ohne Zeilenenden zu normalisieren. Die Funktion kann in einer Worker-Goroutine ausgeführt werden. Das Abbrechen des Kontexts begrenzt die Zuordnungsphase; bei großen, nicht übereinstimmenden Eingaben erfolgt eine vollständige Ersetzung statt einer Berechnung mit quadratischem Aufwand.

### TextDiff

```go
type TextDiff struct {
	Lines                 []DiffLine
	Insertions, Deletions int
	// Coarse reports a large unmatched block shown as deletions then insertions.
	// All text remains represented; matching is bounded to four million cells.
	Coarse bool
}
```

### UI.AddDiffView

```go
func (ui *UI) AddDiffView(options DiffViewOptions) (*DiffView, error)
```

### DiffView

```go
type DiffView struct {
	// contains filtered or unexported fields
}
```

DiffView zeigt einen vereinheitlichten zeilenweisen Vergleich mit Zeilennummern für den vorherigen und nachfolgenden Stand, +/-Markierungen und einer an das Theme angepassten Zeilenhinterlegung an. Das Dokument verwendet den Bildlauf und die Viewport-Darstellung von TextView. Berechne die Unterschiede mit CompareText außerhalb des Hauptthreads.

#### Methoden

```go
func (d *DiffView) ChangeCount() int
```

ChangeCount zählt zusammenhängende Änderungsblöcke. ScrollToChange verwendet nullbasierte Indizes.

```go
func (d *DiffView) ChangeRows() []int
```

```go
func (d *DiffView) Root() *Widget
```

```go
func (d *DiffView) ScrollToChange(index int) error
```

```go
func (d *DiffView) SetDiff(diff TextDiff) error
```

SetDiff kopiert seine Daten und setzt die Bildlaufposition zurück. Bei einer ungültigen Zeilenart bleibt das vorherige Dokument unverändert. Der Text einer Diff-Zeile darf höchstens eine Quelltextzeile enthalten.

```go
func (d *DiffView) SetLanguage(language syntax.Language) error
```


Um diese API in einem Terminal anzuzeigen, führe `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewDiffView` mit einem beliebigen der oben genannten Namen aus.
