---
title: "Редактор форматированного текста"
description: "Редактор форматированного текста позволяет редактировать текст с заголовками, полужирным и курсивным начертанием, списками и ссылками. Документ представляет собой обычное значение, которое можно сохранить в формате Markdown или HTML; редактор сообщает о каждом изменении."
slug: "experimental/fluidui/reference/components/rich-text-editor"
sourcePath: "experimental/fluidui/reference/components/rich-text-editor.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/rich-text-editor-dark.webp?theme=dark" alt="Редактор с примечаниями к выпуску: заголовком, абзацем с полужирными и курсивными словами и маркированным списком; ниже указано количество символов" width="828" height="361">
<img src="/assets/fluidui/reference/rich-text-editor-light.webp?theme=light" alt="Редактор с примечаниями к выпуску: заголовком, абзацем с полужирными и курсивными словами и маркированным списком; ниже указано количество символов" width="828" height="361">
</figure>

## Пример

Это код, с помощью которого создано изображение выше. Он возвращает `Element`, который можно поместить в любое место дерева окна, принимающее такое значение.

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

NewRichTextEditor создаёт редактируемый документ в нативной области прокрутки. Значение Options.ID заменяется на id. Используйте Into, чтобы получить доступ к его \*RichTextEditor.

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

RichTextEditorOptions настраивает редактируемый документ с форматированным текстом. Document копируется и нормализуется; после каждого изменения содержимого или форматирования OnChange получает независимую копию. Label задаёт доступное имя.

### RichTextDocument

```go
type RichTextDocument struct {
	Blocks []RichTextBlock `json:"blocks"`
}
```

RichTextDocument — сериализуемое значение, редактируемое с помощью RichTextEditor. Каждый фрагмент текста принадлежит ровно одному блоку; блоки разделяются логическим переводом строки. Метод Normalized объединяет соседние диапазоны с одинаковыми атрибутами форматирования.

### ParseRichTextMarkdown

```go
func ParseRichTextMarkdown(source string) RichTextDocument
```

ParseRichTextMarkdown повторно использует нативный синтаксический анализатор Markdown. Таблицы преобразуются в абзацы с табуляцией; остальные поддерживаемые блоки сохраняют структуру документа.

### UI.AddRichTextEditor

```go
func (ui *UI) AddRichTextEditor(options RichTextEditorOptions) (*RichTextEditor, error)
```

AddRichTextEditor монтирует редактируемый документ в нативной области прокрутки.

### RichTextEditor

```go
type RichTextEditor struct {
	// contains filtered or unexported fields
}
```

RichTextEditor — нативный редактируемый документ с атрибутами внутри строк и блоками абзацев или списков. Перед отправкой текста или клавиатурного ввода вызовите Focus. Методы для указателя, клавиатуры и панели инструментов используют общую историю отмены, в которой записываются изменения как текста, так и форматирования.

#### Методы

```go
func (e *RichTextEditor) ActiveMarks() RichTextMark
```

ActiveMarks возвращает атрибуты форматирования, которые получит вновь вводимый текст.

```go
func (e *RichTextEditor) Attributes() RichTextAttributes
```

Attributes возвращает стиль, который получит новый текст в текущем выделении.

```go
func (e *RichTextEditor) CanRedo() bool
```

CanRedo сообщает, доступен ли шаг повтора.

```go
func (e *RichTextEditor) CanUndo() bool
```

CanUndo сообщает, доступен ли шаг отмены.

```go
func (e *RichTextEditor) Document() RichTextDocument
```

Document возвращает независимую копию текущего документа.

```go
func (e *RichTextEditor) Focus() error
```

Focus перемещает фокус клавиатуры в редактируемый документ.

```go
func (e *RichTextEditor) Format(change func(*RichTextAttributes)) bool
```

Format применяет изменение стиля к выделению или к последующему вводимому тексту. Функция обратного вызова выполняется для выделенных символов. Она не должна изменять редактор.

```go
func (e *RichTextEditor) FormatParagraphs(change func(*RichTextBlock)) bool
```

FormatParagraphs изменяет каждый затронутый выделением абзац за один шаг отмены.

```go
func (e *RichTextEditor) Indent(levels int) bool
```

```go
func (e *RichTextEditor) InsertAttachment(attachment RichTextAttachment) bool
```

InsertAttachment вставляет один выбираемый объект. ResolveAttachment предоставляет его пиксельные данные.

```go
func (e *RichTextEditor) PlainText() string
```

PlainText возвращает текст документа с переводами строк между блоками.

```go
func (e *RichTextEditor) ReadOnly() bool
```

```go
func (e *RichTextEditor) Redo() bool
```

Redo повторно применяет следующее отменённое изменение.

```go
func (e *RichTextEditor) ReplaceSelection(text string) bool
```

ReplaceSelection вставляет обычный текст в текущем стиле ввода за один шаг отмены.

```go
func (e *RichTextEditor) Root() *Widget
```

Root возвращает виджет области прокрутки редактора.

```go
func (e *RichTextEditor) SelectedText() string
```

SelectedText возвращает выделенный текст в порядке документа.

```go
func (e *RichTextEditor) Selection() (anchor, caret int)
```

Selection возвращает якорь и активную каретку в виде смещений в рунах. Перевод строки между блоками считается одним смещением.

```go
func (e *RichTextEditor) SetAlignment(a RichTextAlignment) bool
```

```go
func (e *RichTextEditor) SetBlockKind(kind RichTextBlockKind) bool
```

SetBlockKind назначает структурный тип блока каждому выделенному блоку, а при свёрнутом выделении — блоку с кареткой.

```go
func (e *RichTextEditor) SetDocument(document RichTextDocument) error
```

SetDocument заменяет документ и сбрасывает историю отмены. Выделение ограничивается границами нового текста.

```go
func (e *RichTextEditor) SetHeading(level int) bool
```

```go
func (e *RichTextEditor) SetLink(link string) bool
```

SetLink задаёт веб-ссылку или ссылку электронной почты. Небезопасные схемы отклоняются, даже если хост предоставляет OnLink.

```go
func (e *RichTextEditor) SetList(ordered bool) bool
```

SetList преобразует выделенные блоки в элементы маркированного или нумерованного списка.

```go
func (e *RichTextEditor) SetParagraph() bool
```

SetParagraph преобразует выделенные блоки в абзацы.

```go
func (e *RichTextEditor) SetReadOnly(readOnly bool)
```

```go
func (e *RichTextEditor) SetSelection(anchor, caret int) error
```

SetSelection задаёт якорь и каретку, не изменяя содержимое.

```go
func (e *RichTextEditor) SetTaskList() bool
```

```go
func (e *RichTextEditor) ToggleBold() bool
```

ToggleBold применяет полужирное начертание к выделению или удаляет его, а при свёрнутом выделении переключает соответствующий атрибут для следующего вводимого символа.

```go
func (e *RichTextEditor) ToggleInlineCode() bool
```

ToggleInlineCode применяет или удаляет форматирование встроенного кода.

```go
func (e *RichTextEditor) ToggleItalic() bool
```

ToggleItalic применяет или удаляет курсивное начертание.

```go
func (e *RichTextEditor) ToggleMark(mark RichTextMark) bool
```

ToggleMark применяет один атрибут форматирования к непустому выделению. Если он уже есть у каждого выделенного символа, атрибут вместо этого удаляется. При свёрнутом выделении изменение влияет только на последующий вводимый текст.

```go
func (e *RichTextEditor) ToggleTask(index int) bool
```

```go
func (e *RichTextEditor) Undo() bool
```

Undo восстанавливает предыдущее содержимое, форматирование и выделение.

Чтобы просмотреть этот API в терминале, выполните `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewRichTextEditor`, указав любое из приведённых выше имён.
