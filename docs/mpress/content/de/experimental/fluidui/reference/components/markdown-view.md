---
title: "Markdown-Ansicht"
description: "Eine Markdown-Ansicht zeigt formatierten Text an: Überschriften, Listen, Tabellen, Codeblöcke, Links und Bilder. Sie bricht den Inhalt entsprechend ihrer Breite um, ist scrollbar, ermöglicht dem Benutzer die Textauswahl und übergibt Linkklicks an Ihren Code, statt die Links zu öffnen."
slug: "experimental/fluidui/reference/components/markdown-view"
sourcePath: "experimental/fluidui/reference/components/markdown-view.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/markdown-view-dark.webp?theme=dark" alt="Ein Markdown-Dokument mit der Überschrift „Erste Schritte“, einem Link, einer zweispaltigen Befehlstabelle, einem Go-Codeblock und einer darunterliegenden Zeile für den zuletzt angeklickten Link" width="723" height="469">
<img src="/assets/fluidui/reference/markdown-view-light.webp?theme=light" alt="Ein Markdown-Dokument mit der Überschrift „Erste Schritte“, einem Link, einer zweispaltigen Befehlstabelle, einem Go-Codeblock und einer darunterliegenden Zeile für den zuletzt angeklickten Link" width="723" height="469">
</figure>

## Beispiel

Dieser Code hat die obige Abbildung erzeugt. Er gibt ein `Element` zurück, das Sie überall dort einsetzen können, wo der Baum eines Fensters ein solches Element akzeptiert.

```go
func markdownViewExample() fluidui.Element {
	status := fluidui.NewText("Links report where they point", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12},
		fluidui.NewMarkdownView(fluidui.MarkdownViewOptions{
			Text: "# Getting started\n\nInstall the CLI, then read the [guide](https://wails.io/docs).\n\n" +
				"| Command | What it does |\n| --- | --- |\n| `wails3 init` | Create a project |\n| `wails3 dev` | Run with live reload |\n\n" +
				"```go\napp := application.New(application.Options{Name: \"notes\"})\n```\n",
			Flex:   &fluidui.FlexStyle{Height: fluidui.Px(290)},
			OnLink: func(url string) { status.Widget.Text = "Link: " + url },
		}).ID("readme"),
		status)
}
```

## API

### NewMarkdownView

```go
func NewMarkdownView(options MarkdownViewOptions) Element
```

NewMarkdownView ist ein Markdown-Dokument in einem normalen Bildlaufbereich oder mit Options.AutoHeight eine Spalte, die so hoch wie das Dokument ist. Options.ID wird durch id ersetzt. Verwenden Sie Into, um auf die zugehörige \*MarkdownView zuzugreifen.

### MarkdownViewOptions

```go
type MarkdownViewOptions struct {
	ID, Parent string
	Text       string
	Bounds     Rect
	Flex       *FlexStyle
	// AutoHeight lays the document out at its natural height for the width it
	// is given, with no scroll area of its own, so that it sits in a
	// MessageScroller or a FlexColumn like a paragraph: a chat reply, say. It
	// measures again when its width or its text changes. Whatever holds it does
	// the scrolling, and a Height or MaxHeight in Flex is ignored. Selection,
	// links, tables and code blocks work as usual.
	AutoHeight bool
	// Images configures inline image sources and their display limits.
	Images MarkdownImageOptions
	// Padding is the space around the document. Nil keeps 16 on every side.
	// A transcript sets it smaller so a reply lines up with the rows around it.
	Padding *Edges
	// OnLink receives a sanitised destination after a click, Enter or Space.
	// The viewer never launches a browser itself. Links with active content
	// schemes (javascript:, data:, vbscript:, file:) are not activated.
	OnLink func(url string)
}
```

MarkdownViewOptions konfiguriert ein schreibgeschütztes Markdown-Dokument. Die Ansicht lässt sich vertikal scrollen, bricht Text entsprechend ihrem Darstellungsbereich um und zeichnet Text sowie Formen mit demselben GPU-Rendering wie der Rest der Komponentenbibliothek.

### UI.AddMarkdownView

```go
func (ui *UI) AddMarkdownView(options MarkdownViewOptions) (*MarkdownView, error)
```

AddMarkdownView bindet ein natives Markdown-Dokument in einen normalen Bildlaufbereich ein. Der Text wird mit der Messkomponente der Benutzeroberfläche angeordnet. Hat ein Headless-Aufrufer keine bereitgestellt, wird stattdessen eine deterministische Ausweichlösung verwendet.

### MarkdownView

```go
type MarkdownView struct {
	// contains filtered or unexported fields
}
```

MarkdownView ist ein persistentes natives Dokument. SetText analysiert den Quelltext erneut und setzt den Darstellungsbereich wie bei TextView an den Anfang zurück.

#### Methoden

```go
func (v *MarkdownView) CopyMarkdownSelection() error
```

CopyMarkdownSelection schreibt das ursprüngliche Markdown der berührten Blöcke in die Zwischenablage des Hostsystems, sofern eine Zuordnung zum Quelltext verfügbar ist.

```go
func (v *MarkdownView) CopySelection() error
```

CopySelection schreibt den ausgewählten Klartext in die Zwischenablage des Hostsystems. Bei einer leeren Auswahl bleibt die Zwischenablage unverändert. Die Ansicht schreibt niemals HTML.

```go
func (v *MarkdownView) Images() []MarkdownImage
```

Images gibt die Bilder im aktuellen Layout zurück. Rufen Sie nach WaitForImages die Methode Layout auf, um abgeschlossene Ladevorgänge und die endgültigen Begrenzungen der Bilder zu erfassen.

```go
func (v *MarkdownView) Root() *Widget
```

```go
func (v *MarkdownView) SelectAll()
```

SelectAll wählt den gesamten Klartext des Dokuments aus.

```go
func (v *MarkdownView) SelectedMarkdown() (string, bool)
```

SelectedMarkdown gibt das ursprüngliche normalisierte Markdown zurück, das die ausgewählten visuellen Zeilen umfasst. Teilweise Auswahlen werden auf den gesamten Quellblock erweitert, auf dem die jeweilige berührte Zeile basiert. Das Ergebnis ist daher immer gültiges Markdown. Der boolesche Wert ist false, wenn für eine der berührten Zeilen kein Quellbereich vorhanden ist.

```go
func (v *MarkdownView) SelectedText() string
```

SelectedText gibt den ausgewählten Text in Dokumentreihenfolge zurück. Durch weichen Umbruch entstandene visuelle Zeilen werden zusammengefügt; harte Zeilenumbrüche und Blockgrenzen bleiben als Zeilenumbrüche erhalten.

```go
func (v *MarkdownView) Selection() (anchor, caret int)
```

Selection gibt den Anker und die aktive Einfügemarke als Rune-Offsets im zusammengefassten Klartext des Dokuments zurück.

```go
func (v *MarkdownView) SetSelection(anchor, caret int)
```

SetSelection setzt den Anker und die aktive Einfügemarke. Offsets werden auf den Bereich des aktuellen Klartexts begrenzt. Für die Auswahl muss das Dokument bereits vermessen sein. Rufen Sie die Methode daher nach dem Layout oder aus einem Ereignis-Callback auf.

```go
func (v *MarkdownView) SetText(text string) error
```

SetText ersetzt den Quelltext und setzt die Ansicht an den Anfang zurück. Eine Ansicht mit AutoHeight übernimmt beim nächsten Layout die Höhe des neuen Dokuments.

```go
func (v *MarkdownView) Text() string
```

```go
func (v *MarkdownView) WaitForImages(ctx context.Context) error
```

WaitForImages blockiert, bis alle ausstehenden Bildladevorgänge abgeschlossen sind oder ctx endet. Rufen Sie die Methode aus einer Anwendungs-Goroutine auf. Die Bilddekodierung läuft niemals in der UI-Goroutine, sodass die Ansicht währenddessen ihre Platzhalter weiter zeichnen kann.

Um diese API in einem Terminal zu lesen, führen Sie `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewMarkdownView` mit einem beliebigen der oben genannten Namen aus.
