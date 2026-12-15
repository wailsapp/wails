---
title: "Rich text editor"
description: "A rich text editor edits formatted text with headings, bold, italic, lists and links. The document is a plain value you can save as Markdown or HTML, and you hear about every change."
slug: "experimental/fluidui/reference/components/rich-text-editor"
sourcePath: "experimental/fluidui/reference/components/rich-text-editor.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/rich-text-editor-dark.webp?theme=dark" alt="An editor holding release notes with a heading, a paragraph with bold and italic words, and a bulleted list, with a character count below" width="828" height="361">
<img src="/assets/fluidui/reference/rich-text-editor-light.webp?theme=light" alt="An editor holding release notes with a heading, a paragraph with bold and italic words, and a bulleted list, with a character count below" width="828" height="361">
</figure>

## Example

This is the code that drew the picture above. It returns an `Element`, which you can put
anywhere a window's tree takes one.

```go
func richTextEditorExample() fluidui.Element {
	status := fluidui.NewText("editor-status", "Edit the note, or select text to format it", fluidui.TextProps{})
	return fluidui.NewFlex("editor-example", fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12},
		fluidui.NewRichTextEditor("note", fluidui.RichTextEditorOptions{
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
func NewRichTextEditor(id string, options RichTextEditorOptions) Element
```

NewRichTextEditor is an editable document inside a native scroll area. Options.ID is replaced by id. Use Into to reach its \*RichTextEditor.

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

RichTextEditorOptions configures an editable rich-text document. Document is copied and normalized; OnChange receives a detached copy after every content or formatting change. Label supplies the accessible name.

### RichTextDocument

```go
type RichTextDocument struct {
	Blocks []RichTextBlock `json:"blocks"`
}
```

RichTextDocument is the serializable value edited by a RichTextEditor. Every text run belongs to exactly one block; blocks are separated by a logical newline. Adjacent spans with equal marks are merged by Normalized.

### ParseRichTextMarkdown

```go
func ParseRichTextMarkdown(source string) RichTextDocument
```

ParseRichTextMarkdown reuses the native Markdown parser. Tables become tabbed paragraphs; other supported blocks retain their document structure.

### UI.AddRichTextEditor

```go
func (ui *UI) AddRichTextEditor(options RichTextEditorOptions) (*RichTextEditor, error)
```

AddRichTextEditor mounts an editable document inside a native scroll area.

### RichTextEditor

```go
type RichTextEditor struct {
	// contains filtered or unexported fields
}
```

RichTextEditor is a native editable document with inline marks and paragraph or list blocks. Call Focus before sending text or keyboard input. Pointer, keyboard and toolbar methods share one undo history that records both text and formatting.

#### Methods

```go
func (e *RichTextEditor) ActiveMarks() RichTextMark
```

ActiveMarks returns the marks that newly typed text receives.

```go
func (e *RichTextEditor) Attributes() RichTextAttributes
```

Attributes returns the style new text receives at the current selection.

```go
func (e *RichTextEditor) CanRedo() bool
```

CanRedo reports whether a redo step is available.

```go
func (e *RichTextEditor) CanUndo() bool
```

CanUndo reports whether an undo step is available.

```go
func (e *RichTextEditor) Document() RichTextDocument
```

Document returns a detached copy of the current document.

```go
func (e *RichTextEditor) Focus() error
```

Focus moves keyboard focus to the editable document.

```go
func (e *RichTextEditor) Format(change func(*RichTextAttributes)) bool
```

Format applies a style change to the selection or to subsequent typing. The callback runs for selected characters. It must not mutate the editor.

```go
func (e *RichTextEditor) FormatParagraphs(change func(*RichTextBlock)) bool
```

FormatParagraphs changes every paragraph touched by the selection as one undo step.

```go
func (e *RichTextEditor) Indent(levels int) bool
```

```go
func (e *RichTextEditor) InsertAttachment(attachment RichTextAttachment) bool
```

InsertAttachment inserts one selectable object. ResolveAttachment supplies its pixels.

```go
func (e *RichTextEditor) PlainText() string
```

PlainText returns the document's text with newlines between blocks.

```go
func (e *RichTextEditor) ReadOnly() bool
```

```go
func (e *RichTextEditor) Redo() bool
```

Redo reapplies the next undone edit.

```go
func (e *RichTextEditor) ReplaceSelection(text string) bool
```

ReplaceSelection inserts plain text in the current typing style as one undo step.

```go
func (e *RichTextEditor) Root() *Widget
```

Root returns the editor's scroll-area widget.

```go
func (e *RichTextEditor) SelectedText() string
```

SelectedText returns the selected text in document order.

```go
func (e *RichTextEditor) Selection() (anchor, caret int)
```

Selection returns the anchor and active caret as rune offsets. Newlines between blocks count as one offset.

```go
func (e *RichTextEditor) SetAlignment(a RichTextAlignment) bool
```

```go
func (e *RichTextEditor) SetBlockKind(kind RichTextBlockKind) bool
```

SetBlockKind applies a structural block kind to every selected block, or to the caret's block when the selection is collapsed.

```go
func (e *RichTextEditor) SetDocument(document RichTextDocument) error
```

SetDocument replaces the document and resets the undo history. Selection is clamped to the new text.

```go
func (e *RichTextEditor) SetHeading(level int) bool
```

```go
func (e *RichTextEditor) SetLink(link string) bool
```

SetLink sets a web or mail link. Unsafe schemes are rejected even when a host supplies OnLink.

```go
func (e *RichTextEditor) SetList(ordered bool) bool
```

SetList converts the selected blocks to bulleted or ordered list items.

```go
func (e *RichTextEditor) SetParagraph() bool
```

SetParagraph converts the selected blocks to paragraphs.

```go
func (e *RichTextEditor) SetReadOnly(readOnly bool)
```

```go
func (e *RichTextEditor) SetSelection(anchor, caret int) error
```

SetSelection sets the anchor and caret without changing content.

```go
func (e *RichTextEditor) SetTaskList() bool
```

```go
func (e *RichTextEditor) ToggleBold() bool
```

ToggleBold applies or removes bold on the selection, or toggles the marks for the next typed character when the selection is collapsed.

```go
func (e *RichTextEditor) ToggleInlineCode() bool
```

ToggleInlineCode applies or removes inline code.

```go
func (e *RichTextEditor) ToggleItalic() bool
```

ToggleItalic applies or removes italic.

```go
func (e *RichTextEditor) ToggleMark(mark RichTextMark) bool
```

ToggleMark applies one mark to a non-empty selection. When every selected character already has it, the mark is removed instead. A collapsed selection only affects subsequently typed text.

```go
func (e *RichTextEditor) ToggleTask(index int) bool
```

```go
func (e *RichTextEditor) Undo() bool
```

Undo restores the previous content, formatting and selection.

To read this API in a terminal, run `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewRichTextEditor`, with any name above.
