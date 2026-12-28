---
title: "Markdown 檢視"
description: "Markdown 檢視會顯示格式化文字，包括標題、清單、表格、程式碼區塊、連結和圖片。它會依自身寬度換行、支援捲動及讓使用者選取文字，並將連結點擊交由您的程式碼處理，而不會直接開啟連結。"
slug: "experimental/fluidui/reference/components/markdown-view"
sourcePath: "experimental/fluidui/reference/components/markdown-view.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/markdown-view-dark.webp?theme=dark" alt="一份 Markdown 文件，包含「開始使用」標題、一個連結、一個雙欄命令表格、一個 Go 程式碼區塊，以及下方顯示最後一個連結的一行文字" width="723" height="469">
<img src="/assets/fluidui/reference/markdown-view-light.webp?theme=light" alt="一份 Markdown 文件，包含「開始使用」標題、一個連結、一個雙欄命令表格、一個 Go 程式碼區塊，以及下方顯示最後一個連結的一行文字" width="723" height="469">
</figure>

## 範例

以下是繪製上圖的程式碼。它會傳回`Element`，您可以將其放在視窗樹中任何接受此項目的位置。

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

NewMarkdownView 是位於一般捲動區域內的 Markdown 文件；使用 Options.AutoHeight 時，則是高度與文件相同的欄。Options.ID 會由 id 取代。使用 Into 存取其\*MarkdownView。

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

MarkdownViewOptions 用於設定唯讀的 Markdown 文件。檢視器可垂直捲動、依其檢視區換行，並使用與元件庫其他部分相同的 GPU 繪圖方式繪製文字與形狀。

### UI.AddMarkdownView

```go
func (ui *UI) AddMarkdownView(options MarkdownViewOptions) (*MarkdownView, error)
```

AddMarkdownView 會在一般捲動區域內掛載原生 Markdown 文件。文字會使用 UI 的測量器進行版面配置；若無頭呼叫端未提供測量器，則使用可重現相同結果的備援實作。

### MarkdownView

```go
type MarkdownView struct {
	// contains filtered or unexported fields
}
```

MarkdownView 是保留狀態的原生文件。SetText 會重新剖析原始內容，並像 TextView 一樣將檢視區移回頂端。

#### 方法

```go
func (v *MarkdownView) CopyMarkdownSelection() error
```

當來源對應可用時，CopyMarkdownSelection 會將涉及區塊的原始 Markdown 寫入主機剪貼簿。

```go
func (v *MarkdownView) CopySelection() error
```

CopySelection 會將選取的純文字寫入主機剪貼簿。空白選取範圍不會變更剪貼簿。檢視器絕不寫入 HTML。

```go
func (v *MarkdownView) Images() []MarkdownImage
```

Images 會傳回目前版面配置中的圖片。請在 WaitForImages 之後呼叫 Layout，以取得已完成載入的圖片及其最終邊界。

```go
func (v *MarkdownView) Root() *Widget
```

```go
func (v *MarkdownView) SelectAll()
```

SelectAll 會選取文件的完整純文字。

```go
func (v *MarkdownView) SelectedMarkdown() (string, bool)
```

SelectedMarkdown 會傳回涵蓋所選視覺行的原始正規化 Markdown。部分選取範圍會擴展至支援每個涉及行的完整來源區塊，因此結果一律是有效的 Markdown。只要任何涉及行缺少來源範圍，布林值便為 false。

```go
func (v *MarkdownView) SelectedText() string
```

SelectedText 會依文件順序傳回選取的文字。因自動換行而產生的視覺行會合併；強制換行與區塊邊界仍保留為換行字元。

```go
func (v *MarkdownView) Selection() (anchor, caret int)
```

Selection 會傳回錨點和作用中插入點，兩者皆為文件攤平後純文字中的 rune 位移。

```go
func (v *MarkdownView) SetSelection(anchor, caret int)
```

SetSelection 會設定錨點和作用中插入點。位移會限制在目前純文字的範圍內。選取操作要求文件已完成測量；請在版面配置後或事件回呼中呼叫此方法。

```go
func (v *MarkdownView) SetText(text string) error
```

SetText 會取代原始內容，並將檢視器移回頂端。AutoHeight 檢視會在下一次版面配置時採用新文件的高度。

```go
func (v *MarkdownView) Text() string
```

```go
func (v *MarkdownView) WaitForImages(ctx context.Context) error
```

WaitForImages 會阻塞，直到所有待處理的圖片載入完成或 ctx 結束。請從應用程式 goroutine 呼叫此方法；圖片解碼絕不會在 UI goroutine 上執行，因此檢視仍可在此期間持續繪製其預留位置。

若要在終端機中閱讀此 API，請使用上述任一名稱執行`go doc github.com/wailsapp/wails/v3/pkg/fluidui NewMarkdownView`。
