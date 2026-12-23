---
title: "Markdown 视图"
description: "Markdown 视图用于显示格式化文本，包括标题、列表、表格、代码块、链接和图像。内容会根据视图宽度自动换行并可滚动，用户可以选择文本；点击链接时，事件会交由你的代码处理，而不会打开链接。"
slug: "experimental/fluidui/reference/components/markdown-view"
sourcePath: "experimental/fluidui/reference/components/markdown-view.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/markdown-view-dark.webp?theme=dark" alt="一个 Markdown 文档，其中包含“入门”标题、一个链接、一个两列表格（列出命令）、一个 Go 代码块，以及下方用于显示最后点击链接的一行" width="723" height="469">
<img src="/assets/fluidui/reference/markdown-view-light.webp?theme=light" alt="一个 Markdown 文档，其中包含“入门”标题、一个链接、一个两列表格（列出命令）、一个 Go 代码块，以及下方用于显示最后点击链接的一行" width="723" height="469">
</figure>

## 示例

以下代码绘制了上图。它返回一个`Element`，可放在窗口树中任何接受该类型的位置。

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

NewMarkdownView 在普通滚动区域内创建 Markdown 文档；使用 Options.AutoHeight 时，则创建一个高度与文档相同的列。Options.ID 会被 id 替换。使用 Into 获取其\*MarkdownView。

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

MarkdownViewOptions 用于配置只读 Markdown 文档。查看器可垂直滚动，根据视口宽度自动换行，并使用与组件库其余部分相同的 GPU 绘制方式渲染文本和形状。

### UI.AddMarkdownView

```go
func (ui *UI) AddMarkdownView(options MarkdownViewOptions) (*MarkdownView, error)
```

AddMarkdownView 将原生 Markdown 文档挂载到普通滚动区域内。文本使用 UI 的测量器进行布局；如果无界面调用方未提供测量器，则使用确定性的回退实现。

### MarkdownView

```go
type MarkdownView struct {
	// contains filtered or unexported fields
}
```

MarkdownView 是一个保留式原生文档。与 TextView 类似，SetText 会重新解析源文本，并将视口返回顶部。

#### 方法

```go
func (v *MarkdownView) CopyMarkdownSelection() error
```

如果源映射可用，CopyMarkdownSelection 会将所涉及块的原始 Markdown 写入宿主剪贴板。

```go
func (v *MarkdownView) CopySelection() error
```

CopySelection 将选中的纯文本写入宿主剪贴板。选区为空时，剪贴板保持不变。查看器绝不会写入 HTML。

```go
func (v *MarkdownView) Images() []MarkdownImage
```

Images 返回当前布局中的图像。调用 WaitForImages 后再调用 Layout，即可获取已完成加载的图像及其最终边界。

```go
func (v *MarkdownView) Root() *Widget
```

```go
func (v *MarkdownView) SelectAll()
```

SelectAll 选中文档的全部纯文本。

```go
func (v *MarkdownView) SelectedMarkdown() (string, bool)
```

SelectedMarkdown 返回覆盖所选可视行的原始规范化 Markdown。部分选区会扩展到支撑每个所涉及行的完整源块，因此结果始终是有效的 Markdown。如果任一所涉及行没有源范围，布尔值为 false。

```go
func (v *MarkdownView) SelectedText() string
```

SelectedText 按文档顺序返回选中的文本。软换行形成的可视行会合并；硬换行和块边界仍保留为换行符。

```go
func (v *MarkdownView) Selection() (anchor, caret int)
```

Selection 返回锚点和活动插入光标在文档展平后的纯文本中的 rune 偏移量。

```go
func (v *MarkdownView) SetSelection(anchor, caret int)
```

SetSelection 设置锚点和活动插入光标。偏移量会被限制在当前纯文本的范围内。设置选区要求文档已经完成测量；请在布局后或事件回调中调用此方法。

```go
func (v *MarkdownView) SetText(text string) error
```

SetText 替换源文本，并将查看器返回顶部。AutoHeight 视图会在下一次布局时采用新文档的高度。

```go
func (v *MarkdownView) Text() string
```

```go
func (v *MarkdownView) WaitForImages(ctx context.Context) error
```

WaitForImages 会阻塞，直到所有待处理的图像加载完成或 ctx 结束。请从应用程序 goroutine 中调用此方法；图像解码绝不会在 UI goroutine 上运行，因此视图可在此期间继续绘制其占位符。

要在终端中查看此 API，请运行`go doc github.com/wailsapp/wails/v3/pkg/fluidui NewMarkdownView`，并使用上面的任意名称。
