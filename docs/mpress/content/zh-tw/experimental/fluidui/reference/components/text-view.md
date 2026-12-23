---
title: "文字檢視"
description: "文字檢視會以等寬字型顯示唯讀文字，並可選擇顯示行號與語法色彩。使用者可以捲動及選取文字，而副本則由您的程式碼持有。"
slug: "experimental/fluidui/reference/components/text-view"
sourcePath: "experimental/fluidui/reference/components/text-view.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/text-view-dark.webp?theme=dark" alt="一個顯示行號，且關鍵字、字串和函式呼叫具有語法色彩的 Go 原始碼檔案" width="814" height="425">
<img src="/assets/fluidui/reference/text-view-light.webp?theme=light" alt="一個顯示行號，且關鍵字、字串和函式呼叫具有語法色彩的 Go 原始碼檔案" width="814" height="425">
</figure>

## 範例

這是繪製上圖的程式碼。它會傳回一個`Element`，您可以將其放在視窗樹中任何接受此類物件的位置。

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

NewTextView 是一個可捲動的唯讀文字文件。Options.ID 會由 id 取代。使用 Into 可存取其\*TextView。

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

TextViewOptions 用於設定不自動換行、採用等寬字型的唯讀文件。複製功能由應用程式負責；Text 會傳回完全不變的原始文字，包括換行字元。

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

TextView 只繪製可見行，並使用一般的原生捲軸。它是文件預覽器，而不是編輯器；不提供選取或修改介面。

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

SetText 會取代文件，並將捲動位置重設至左上角。

```go
func (v *TextView) Text() string
```


若要在終端機中閱讀此 API，請執行`go doc github.com/wailsapp/wails/v3/pkg/fluidui NewTextView`，並使用上方任一名稱。
