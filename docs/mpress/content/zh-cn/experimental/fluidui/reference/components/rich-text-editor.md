---
title: "富文本编辑器"
description: "富文本编辑器可编辑带有标题、粗体、斜体、列表和链接等格式的文本。文档是一个普通值，可保存为 Markdown 或 HTML，并会报告每次更改。"
slug: "experimental/fluidui/reference/components/rich-text-editor"
sourcePath: "experimental/fluidui/reference/components/rich-text-editor.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/rich-text-editor-dark.webp?theme=dark" alt="编辑器中显示发布说明，其中包含一个标题、一段带有粗体和斜体文字的正文以及一个项目符号列表，下方显示字符数" width="828" height="361">
<img src="/assets/fluidui/reference/rich-text-editor-light.webp?theme=light" alt="编辑器中显示发布说明，其中包含一个标题、一段带有粗体和斜体文字的正文以及一个项目符号列表，下方显示字符数" width="828" height="361">
</figure>

## 示例

以下是绘制上图的代码。它返回一个`Element`，可放在窗口树中任何接受该值的位置。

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

NewRichTextEditor 是原生滚动区域内的可编辑文档。Options.ID 会替换为 id。使用 Into 可访问其\*RichTextEditor。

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

RichTextEditorOptions 用于配置可编辑的富文本文档。Document 会被复制并规范化；每次内容或格式发生更改后，OnChange 都会收到一份独立副本。Label 提供无障碍名称。

### RichTextDocument

```go
type RichTextDocument struct {
	Blocks []RichTextBlock `json:"blocks"`
}
```

RichTextDocument 是 RichTextEditor 所编辑的可序列化值。每个文本片段恰好属于一个块；各块由逻辑换行符分隔。Normalized 会合并具有相同标记的相邻 span。

### ParseRichTextMarkdown

```go
func ParseRichTextMarkdown(source string) RichTextDocument
```

ParseRichTextMarkdown 复用原生 Markdown 解析器。表格会转换为以制表符分隔的段落；其他受支持的块会保留其文档结构。

### UI.AddRichTextEditor

```go
func (ui *UI) AddRichTextEditor(options RichTextEditorOptions) (*RichTextEditor, error)
```

AddRichTextEditor 将可编辑文档挂载到原生滚动区域中。

### RichTextEditor

```go
type RichTextEditor struct {
	// contains filtered or unexported fields
}
```

RichTextEditor 是一个原生可编辑文档，支持行内标记以及段落块或列表块。发送文本或键盘输入前，请调用 Focus。指针、键盘和工具栏方法共用同一份撤销历史记录，其中同时记录文本和格式更改。

#### 方法

```go
func (e *RichTextEditor) ActiveMarks() RichTextMark
```

ActiveMarks 返回新输入文本将采用的标记。

```go
func (e *RichTextEditor) Attributes() RichTextAttributes
```

Attributes 返回当前选区中新文本将采用的样式。

```go
func (e *RichTextEditor) CanRedo() bool
```

CanRedo 报告当前是否有可用的重做步骤。

```go
func (e *RichTextEditor) CanUndo() bool
```

CanUndo 报告当前是否有可用的撤销步骤。

```go
func (e *RichTextEditor) Document() RichTextDocument
```

Document 返回当前文档的一份独立副本。

```go
func (e *RichTextEditor) Focus() error
```

Focus 将键盘焦点移至可编辑文档。

```go
func (e *RichTextEditor) Format(change func(*RichTextAttributes)) bool
```

Format 将样式更改应用于选区或后续输入的文本。回调会针对选中的字符运行。回调不得修改编辑器。

```go
func (e *RichTextEditor) FormatParagraphs(change func(*RichTextBlock)) bool
```

FormatParagraphs 将选区涉及的每个段落作为一个撤销步骤进行更改。

```go
func (e *RichTextEditor) Indent(levels int) bool
```

```go
func (e *RichTextEditor) InsertAttachment(attachment RichTextAttachment) bool
```

InsertAttachment 插入一个可选择的对象。ResolveAttachment 提供该对象的像素数据。

```go
func (e *RichTextEditor) PlainText() string
```

PlainText 返回文档文本，并用换行符分隔各块。

```go
func (e *RichTextEditor) ReadOnly() bool
```

```go
func (e *RichTextEditor) Redo() bool
```

Redo 重新应用下一个已撤销的编辑。

```go
func (e *RichTextEditor) ReplaceSelection(text string) bool
```

ReplaceSelection 使用当前输入样式插入纯文本，并将其作为一个撤销步骤。

```go
func (e *RichTextEditor) Root() *Widget
```

Root 返回编辑器的滚动区域微件。

```go
func (e *RichTextEditor) SelectedText() string
```

SelectedText 按文档顺序返回选中的文本。

```go
func (e *RichTextEditor) Selection() (anchor, caret int)
```

Selection 以 rune 偏移量返回锚点和活动插入符。块之间的换行符计为一个偏移量。

```go
func (e *RichTextEditor) SetAlignment(a RichTextAlignment) bool
```

```go
func (e *RichTextEditor) SetBlockKind(kind RichTextBlockKind) bool
```

SetBlockKind 将一种结构化块类型应用于每个选中的块；如果选区已折叠，则应用于插入符所在的块。

```go
func (e *RichTextEditor) SetDocument(document RichTextDocument) error
```

SetDocument 替换文档并重置撤销历史记录。选区会限制在新文本的范围内。

```go
func (e *RichTextEditor) SetHeading(level int) bool
```

```go
func (e *RichTextEditor) SetLink(link string) bool
```

SetLink 设置网页链接或电子邮件链接。即使宿主提供了 OnLink，也会拒绝不安全的方案。

```go
func (e *RichTextEditor) SetList(ordered bool) bool
```

SetList 将选中的块转换为项目符号列表项或有序列表项。

```go
func (e *RichTextEditor) SetParagraph() bool
```

SetParagraph 将选中的块转换为段落。

```go
func (e *RichTextEditor) SetReadOnly(readOnly bool)
```

```go
func (e *RichTextEditor) SetSelection(anchor, caret int) error
```

SetSelection 设置锚点和插入符，但不更改内容。

```go
func (e *RichTextEditor) SetTaskList() bool
```

```go
func (e *RichTextEditor) ToggleBold() bool
```

ToggleBold 对选区应用或移除粗体；如果选区已折叠，则切换下一个输入字符的标记。

```go
func (e *RichTextEditor) ToggleInlineCode() bool
```

ToggleInlineCode 应用或移除行内代码格式。

```go
func (e *RichTextEditor) ToggleItalic() bool
```

ToggleItalic 应用或移除斜体。

```go
func (e *RichTextEditor) ToggleMark(mark RichTextMark) bool
```

ToggleMark 对非空选区应用一种标记。如果选中的每个字符都已具有该标记，则改为移除该标记。折叠的选区只影响后续输入的文本。

```go
func (e *RichTextEditor) ToggleTask(index int) bool
```

```go
func (e *RichTextEditor) Undo() bool
```

Undo 恢复之前的内容、格式和选区。

要在终端中阅读此 API，请运行`go doc github.com/wailsapp/wails/v3/pkg/fluidui NewRichTextEditor`，并使用上述任意名称。
