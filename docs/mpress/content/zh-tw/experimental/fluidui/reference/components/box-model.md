---
title: "盒模型"
description: "盒模型圖會像瀏覽器的開發人員工具一樣，以巢狀方框顯示元素的邊界、邊框、內距及內容大小。"
slug: "experimental/fluidui/reference/components/box-model"
sourcePath: "experimental/fluidui/reference/components/box-model.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/box-model-dark.webp?theme=dark" alt="在 320 × 96 的內容方框周圍，依序巢狀排列標示為邊界、邊框和內距的方框" width="817" height="352">
<img src="/assets/fluidui/reference/box-model-light.webp?theme=light" alt="在 320 × 96 的內容方框周圍，依序巢狀排列標示為邊界、邊框和內距的方框" width="817" height="352">
</figure>

## 範例

以下是繪製上圖的程式碼。它會傳回一個`Element`，您可以將其放在視窗樹中任何接受此類物件的位置。

```go
func boxModelExample() fluidui.Element {
	return fluidui.NewBoxModel(&fluidui.BoxModelValues{
		Present: true,
		Margin:  [4]float64{16, 24, 16, 24},
		Border:  [4]float64{1, 1, 1, 1},
		Padding: [4]float64{12, 16, 12, 16},
		Width:   320,
		Height:  96,
	}).WithFlex(fluidui.FlexStyle{Height: fluidui.Px(220), NoShrink: true})
}
```

## API

### NewBoxModel

```go
func NewBoxModel(values *BoxModelValues) Element
```

NewBoxModel 會繪製\*值的巢狀邊界、邊框、內距與內容方框；應用程式會就地更新這些值，然後使主體失效。設定 Hover 後，將游標停留在任一環帶上時，會透過 OnHover 回報該環帶（"margin"、"border"、"padding"、"content" 或 ""）。

### BoxModelValues

```go
type BoxModelValues struct {
	Margin, Border, Padding [4]float64
	Width, Height           float64
	Present                 bool
	// Position names the element's position when it is not static, for the
	// diagram's caption.
	Position string
}
```

BoxModelValues 表示盒模型圖所顯示的內容：實際使用的上、右、下、左各邊值，以及內容大小。對於沒有盒子的元素，Present 為 false。

若要在終端機中閱讀此 API，請執行`go doc github.com/wailsapp/wails/v3/pkg/fluidui NewBoxModel`，並使用上方任一名稱。
