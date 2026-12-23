---
title: "標籤"
description: "標籤是控制項的可見名稱。使用 For 將標籤與控制項連結後，按一下標籤會使控制項取得焦點，並將該標籤設為控制項的無障礙名稱。"
slug: "experimental/fluidui/reference/components/label"
sourcePath: "experimental/fluidui/reference/components/label.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/label-dark.webp?theme=dark" alt="空白文字輸入框上方的「電子郵件地址」標籤，輸入框的預留位置文字為 name@example.com" width="475" height="134">
<img src="/assets/fluidui/reference/label-light.webp?theme=light" alt="空白文字輸入框上方的「電子郵件地址」標籤，輸入框的預留位置文字為 name@example.com" width="475" height="134">
</figure>

## 範例

以下程式碼繪製了上圖。它會傳回 `Element`，您可以將其放在視窗樹中任何接受此類元素的位置。

```go
func labelExample() fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 8, Width: fluidui.Px(300)},
		// For links the label to its control: clicking the label focuses it.
		fluidui.NewLabel("Email address").For("email"),
		fluidui.NewInput(fluidui.InputProps{Placeholder: "name@example.com"}).ID("email"))
}
```

## API

### NewLabel

```go
func NewLabel(text string) Element
```

### Element.For

```go
func (e Element) For(controlID string) Element
```

For 會讓 Label 成為指定 ID 控制項的標題：按下標籤會使控制項取得焦點；若控制項是 Checkbox、Switch、Radio 或 Toggle，還會將其啟用，效果如同按一下控制項本身。

若要在終端機中閱讀此 API，請執行 `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewLabel`，並使用上述任一名稱。
