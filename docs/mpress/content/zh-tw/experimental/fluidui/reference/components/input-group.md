---
title: "輸入群組"
description: "輸入群組會將輸入欄位與其兩端的文字和按鈕結合，例如 URL 前綴或提交按鈕，使它們呈現為單一控制項。"
slug: "experimental/fluidui/reference/components/input-group"
sourcePath: "experimental/fluidui/reference/components/input-group.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/input-group-dark.webp?theme=dark" alt="一個組合控制項，左側是文字 https://，中間是預留位置文字為 example.com 的輸入欄位，右側是「前往」按鈕，下方顯示「輸入位址」" width="588" height="147">
<img src="/assets/fluidui/reference/input-group-light.webp?theme=light" alt="一個組合控制項，左側是文字 https://，中間是預留位置文字為 example.com 的輸入欄位，右側是「前往」按鈕，下方顯示「輸入位址」" width="588" height="147">
</figure>

## 範例

以下是繪製上圖的程式碼。它會傳回一個`Element`，您可以將其放在視窗樹中任何接受此項目的位置。

```go
func inputGroupExample() fluidui.Element {
	status := fluidui.NewText("Type an address", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, Width: fluidui.Px(380)},
		fluidui.NewInputGroup(
			fluidui.NewInputGroupAddon(fluidui.InputGroupAddonOptions{},
				fluidui.NewInputGroupText("https://")),
			fluidui.NewInput(fluidui.InputProps{Placeholder: "example.com"}),
			fluidui.NewInputGroupAddon(fluidui.InputGroupAddonOptions{Align: fluidui.InputGroupInlineEnd},
				fluidui.NewInputGroupButton("Go", fluidui.InputGroupButtonProps{ButtonProps: fluidui.ButtonProps{
					Variant: fluidui.Secondary,
					OnClick: func() { status.Widget.Text = "Address submitted" },
				}}))),
		status)
}
```

## API

### NewInputGroup

```go
func NewInputGroup(children ...Element) Element
```

### NewInputGroupAddon

```go
func NewInputGroupAddon(options InputGroupAddonOptions, children ...Element) Element
```

### InputGroupAddonOptions

```go
type InputGroupAddonOptions struct{ Align InputGroupAlign }
```

### NewInputGroupText

```go
func NewInputGroupText(text string) Element
```

### NewInputGroupButton

```go
func NewInputGroupButton(text string, props InputGroupButtonProps) Element
```

### InputGroupButtonProps

```go
type InputGroupButtonProps struct {
	ButtonProps
	Size InputGroupButtonSize
}
```

若要在終端機中閱讀此 API，請執行`go doc github.com/wailsapp/wails/v3/pkg/fluidui NewInputGroup`，並使用上述任一名稱。
