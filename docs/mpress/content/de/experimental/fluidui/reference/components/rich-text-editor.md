---
title: "Rich-Text-Editor"
description: "Ein Rich-Text-Editor bearbeitet formatierten Text mit Überschriften, Fett- und Kursivschrift, Listen und Links. Das Dokument ist ein einfacher Wert, den Sie als Markdown oder HTML speichern können, und meldet jede Änderung."
slug: "experimental/fluidui/reference/components/rich-text-editor"
sourcePath: "experimental/fluidui/reference/components/rich-text-editor.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/rich-text-editor-dark.webp?theme=dark" alt="Ein Editor mit Versionshinweisen, die eine Überschrift, einen Absatz mit fett und kursiv gesetzten Wörtern sowie eine Aufzählung enthalten; darunter wird die Zeichenanzahl angezeigt" width="828" height="361">
<img src="/assets/fluidui/reference/rich-text-editor-light.webp?theme=light" alt="Ein Editor mit Versionshinweisen, die eine Überschrift, einen Absatz mit fett und kursiv gesetzten Wörtern sowie eine Aufzählung enthalten; darunter wird die Zeichenanzahl angezeigt" width="828" height="361">
</figure>

## Beispiel

Dieser Code hat die obige Abbildung erzeugt. Er gibt ein `Element` zurück, das Sie überall einsetzen können, wo der Baum eines Fensters ein solches Element akzeptiert.

```go
func richTextEditorExample() fluidui.Element {
	status := fluidui.NewText("Edit the note, or select text to format it", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12},
		fluidui.NewRichTextEditor(fluidui.RichTextEditorOptions{
			Document: fluidui.ParseRichTextMarkdown("# Release notes\n\nVersion **2.4** is out. It adds *offline mode* and fixes the sync bug.\n\n- Faster start-up\n- Dark theme for the editor\n- Fewer crashes on resume\n"),
			Label:    "Release notes",
			Flex:     &fluidui.FlexStyle{Height: fluidui.Px(190)},
			OnChange: func(d fluidui.RichTextDocument) {
				status.Widget.Text = fmt.Sprintf("%d characters", d.TextLength())
			},
		}),
		status)
}
```

## API

### NewRichTextEditor

```go
func NewRichTextEditor(options RichTextEditorOptions) Element
```

NewRichTextEditor ist ein bearbeitbares Dokument innerhalb eines nativen Bildlaufbereichs. id ersetzt Options.ID. Verwenden Sie Into, um auf den zugehörigen \*RichTextEditor zuzugreifen.

### RichTextEditorOptions

```go
type RichTextEditorOptions struct {
	ID, Parent        string
	Document          RichTextDocument
	Bounds            Rect
	Flex              *FlexStyle
	Placeholder       string
	Label             string
	Description       string
	OnChange          func(RichTextDocument)
	ReadOnly          bool
	OnLink            func(string)
	ResolveAttachment func(RichTextAttachment) *Bitmap
}
```

RichTextEditorOptions konfiguriert ein bearbeitbares Rich-Text-Dokument. Document wird kopiert und normalisiert; OnChange erhält nach jeder Inhalts- oder Formatierungsänderung eine unabhängige Kopie. Label legt den barrierefreien Namen fest.

### RichTextDocument

```go
type RichTextDocument struct {
	Blocks []RichTextBlock `json:"blocks"`
}
```

RichTextDocument ist der serialisierbare Wert, den ein RichTextEditor bearbeitet. Jeder Textabschnitt gehört zu genau einem Block; Blöcke sind durch einen logischen Zeilenumbruch getrennt. Normalized führt benachbarte Spans mit identischen Auszeichnungen zusammen.

### ParseRichTextMarkdown

```go
func ParseRichTextMarkdown(source string) RichTextDocument
```

ParseRichTextMarkdown verwendet den nativen Markdown-Parser erneut. Tabellen werden zu Absätzen mit Tabulatoren; andere unterstützte Blöcke behalten ihre Dokumentstruktur bei.

### UI.AddRichTextEditor

```go
func (ui *UI) AddRichTextEditor(options RichTextEditorOptions) (*RichTextEditor, error)
```

AddRichTextEditor bindet ein bearbeitbares Dokument in einen nativen Bildlaufbereich ein.

### RichTextEditor

```go
type RichTextEditor struct {
	// contains filtered or unexported fields
}
```

RichTextEditor ist ein natives bearbeitbares Dokument mit Inline-Auszeichnungen und Absatz- oder Listenblöcken. Rufen Sie Focus auf, bevor Sie Text- oder Tastatureingaben senden. Zeiger-, Tastatur- und Symbolleistenmethoden verwenden denselben Rückgängig-Verlauf, der sowohl Text als auch Formatierung erfasst.

#### Methoden

```go
func (e *RichTextEditor) ActiveMarks() RichTextMark
```

ActiveMarks gibt die Auszeichnungen zurück, die neu eingegebener Text erhält.

```go
func (e *RichTextEditor) Attributes() RichTextAttributes
```

Attributes gibt den Stil zurück, den neuer Text an der aktuellen Auswahl erhält.

```go
func (e *RichTextEditor) CanRedo() bool
```

CanRedo meldet, ob ein Wiederholen-Schritt verfügbar ist.

```go
func (e *RichTextEditor) CanUndo() bool
```

CanUndo meldet, ob ein Rückgängig-Schritt verfügbar ist.

```go
func (e *RichTextEditor) Document() RichTextDocument
```

Document gibt eine unabhängige Kopie des aktuellen Dokuments zurück.

```go
func (e *RichTextEditor) Focus() error
```

Focus verschiebt den Tastaturfokus auf das bearbeitbare Dokument.

```go
func (e *RichTextEditor) Format(change func(*RichTextAttributes)) bool
```

Format wendet eine Stiländerung auf die Auswahl oder auf nachfolgende Eingaben an. Der Callback wird für die ausgewählten Zeichen ausgeführt. Er darf den Editor nicht verändern.

```go
func (e *RichTextEditor) FormatParagraphs(change func(*RichTextBlock)) bool
```

FormatParagraphs ändert jeden von der Auswahl berührten Absatz in einem einzigen Rückgängig-Schritt.

```go
func (e *RichTextEditor) Indent(levels int) bool
```

```go
func (e *RichTextEditor) InsertAttachment(attachment RichTextAttachment) bool
```

InsertAttachment fügt ein auswählbares Objekt ein. ResolveAttachment stellt dessen Pixeldaten bereit.

```go
func (e *RichTextEditor) PlainText() string
```

PlainText gibt den Text des Dokuments mit Zeilenumbrüchen zwischen den Blöcken zurück.

```go
func (e *RichTextEditor) ReadOnly() bool
```

```go
func (e *RichTextEditor) Redo() bool
```

Redo wendet die nächste rückgängig gemachte Bearbeitung erneut an.

```go
func (e *RichTextEditor) ReplaceSelection(text string) bool
```

ReplaceSelection fügt einfachen Text im aktuellen Eingabestil in einem einzigen Rückgängig-Schritt ein.

```go
func (e *RichTextEditor) Root() *Widget
```

Root gibt das Bildlaufbereich-Widget des Editors zurück.

```go
func (e *RichTextEditor) SelectedText() string
```

SelectedText gibt den ausgewählten Text in Dokumentreihenfolge zurück.

```go
func (e *RichTextEditor) Selection() (anchor, caret int)
```

Selection gibt den Anker und die aktive Einfügemarke als Rune-Offsets zurück. Zeilenumbrüche zwischen Blöcken zählen als ein Offset.

```go
func (e *RichTextEditor) SetAlignment(a RichTextAlignment) bool
```

```go
func (e *RichTextEditor) SetBlockKind(kind RichTextBlockKind) bool
```

SetBlockKind weist jedem ausgewählten Block einen strukturellen Blocktyp zu. Bei einer eingeklappten Auswahl wird er dem Block der Einfügemarke zugewiesen.

```go
func (e *RichTextEditor) SetDocument(document RichTextDocument) error
```

SetDocument ersetzt das Dokument und setzt den Rückgängig-Verlauf zurück. Die Auswahl wird auf den neuen Textbereich begrenzt.

```go
func (e *RichTextEditor) SetHeading(level int) bool
```

```go
func (e *RichTextEditor) SetLink(link string) bool
```

SetLink setzt einen Web- oder E-Mail-Link. Unsichere Schemas werden selbst dann abgelehnt, wenn ein Host OnLink bereitstellt.

```go
func (e *RichTextEditor) SetList(ordered bool) bool
```

SetList wandelt die ausgewählten Blöcke in Aufzählungs- oder nummerierte Listeneinträge um.

```go
func (e *RichTextEditor) SetParagraph() bool
```

SetParagraph wandelt die ausgewählten Blöcke in Absätze um.

```go
func (e *RichTextEditor) SetReadOnly(readOnly bool)
```

```go
func (e *RichTextEditor) SetSelection(anchor, caret int) error
```

SetSelection setzt Anker und Einfügemarke, ohne den Inhalt zu ändern.

```go
func (e *RichTextEditor) SetTaskList() bool
```

```go
func (e *RichTextEditor) ToggleBold() bool
```

ToggleBold wendet Fettschrift auf die Auswahl an oder entfernt sie. Bei einer eingeklappten Auswahl schaltet die Methode die Auszeichnung für das nächste eingegebene Zeichen um.

```go
func (e *RichTextEditor) ToggleInlineCode() bool
```

ToggleInlineCode wendet Inline-Code an oder entfernt ihn.

```go
func (e *RichTextEditor) ToggleItalic() bool
```

ToggleItalic wendet Kursivschrift an oder entfernt sie.

```go
func (e *RichTextEditor) ToggleMark(mark RichTextMark) bool
```

ToggleMark wendet eine Auszeichnung auf eine nicht leere Auswahl an. Besitzt bereits jedes ausgewählte Zeichen diese Auszeichnung, wird sie stattdessen entfernt. Eine eingeklappte Auswahl wirkt sich nur auf anschließend eingegebenen Text aus.

```go
func (e *RichTextEditor) ToggleTask(index int) bool
```

```go
func (e *RichTextEditor) Undo() bool
```

Undo stellt den vorherigen Inhalt, die vorherige Formatierung und Auswahl wieder her.

Um diese API in einem Terminal zu lesen, führen Sie `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewRichTextEditor` mit einem beliebigen der obigen Namen aus.
