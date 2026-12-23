---
title: "文字區域"
description: "文字區域是多行文字欄位。當文字超出欄位範圍時，欄位會捲動，並可允許使用者拖曳角落來調整大小。"
slug: "experimental/fluidui/reference/components/textarea"
sourcePath: "experimental/fluidui/reference/components/textarea.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/textarea-dark.webp?theme=dark" alt="一個標示為「訊息」的文字區域，內含預留位置文字及可調整大小的角落，下方有一行顯示 0 個字元" width="588" height="274">
<img src="/assets/fluidui/reference/textarea-light.webp?theme=light" alt="一個標示為「訊息」的文字區域，內含預留位置文字及可調整大小的角落，下方有一行顯示 0 個字元" width="588" height="274">
</figure>

## 範例

以下是繪製上圖的程式碼。它會傳回一個`Element`，你可以將其放在視窗樹中任何接受此型別的位置。

```go
func textareaExample() fluidui.Element {
	count := fluidui.NewText("0 characters", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 8, Width: fluidui.Px(380)},
		fluidui.NewLabel("Message").For("message"),
		fluidui.NewTextarea(fluidui.TextareaProps{
			Placeholder: "Tell us what you think",
			Resizable:   true,
			OnChange: func(text string) {
				count.Widget.Text = fmt.Sprintf("%d characters", len([]rune(text)))
			},
		}).ID("message").WithHeight(fluidui.Px(110)),
		count)
}
```

## API

### NewTextarea

```go
func NewTextarea(props TextareaProps) Element
```

### TextareaProps

```go
type TextareaProps = InputProps
```

若要在終端機中閱讀此 API，請使用上方任一名稱執行`go doc github.com/wailsapp/wails/v3/pkg/fluidui NewTextarea`。
