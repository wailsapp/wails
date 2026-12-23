---
title: "文本视图"
description: "文本视图以等宽字体显示只读文本，并可选择显示行号和语法着色。用户可以滚动和选择文本，而文本副本由你的代码持有。"
slug: "experimental/fluidui/reference/components/text-view"
sourcePath: "experimental/fluidui/reference/components/text-view.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/text-view-dark.webp?theme=dark" alt="一个带有行号，并对关键字、字符串和函数调用进行语法着色的 Go 源文件" width="814" height="425">
<img src="/assets/fluidui/reference/text-view-light.webp?theme=light" alt="一个带有行号，并对关键字、字符串和函数调用进行语法着色的 Go 源文件" width="814" height="425">
</figure>

## 示例

以下代码绘制了上图。它返回一个`Element`，你可以将其放在窗口树中任何接受该类型的位置。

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

NewTextView 是一个可滚动的只读文本文档。Options.ID 会被 id 替换。使用 Into 访问其\*TextView。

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

TextViewOptions 用于配置一个不自动换行、采用等宽字体的只读文档。文本副本由应用程序持有；Text 返回完全不变的原始文本，包括换行符。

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

TextView 仅绘制可见行，并使用常规的原生滚动条。它是文档预览器，而不是编辑器；不提供用于选择或修改内容的 UI。

#### 方法

```go
func (v *TextView) Root() *Widget
```

```go
func (v *TextView) SetLanguage(language syntax.Language) error
```

```go
func (v *TextView) SetText(text string) error
```

SetText 会替换文档，并将滚动位置恢复到左上角。

```go
func (v *TextView) Text() string
```


要在终端中阅读此 API，请运行`go doc github.com/wailsapp/wails/v3/pkg/fluidui NewTextView`，并使用上述任意名称。
