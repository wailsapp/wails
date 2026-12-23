---
title: "旋鈕"
description: "旋鈕可透過拖曳或方向鍵選取範圍內的數值，適合用於筆刷大小等精簡控制項。"
slug: "experimental/fluidui/reference/components/dial"
sourcePath: "experimental/fluidui/reference/components/dial.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/dial-dark.webp?theme=dark" alt="一個設為中間值的圓形旋鈕，旁邊顯示「筆刷大小：50」" width="268" height="114">
<img src="/assets/fluidui/reference/dial-light.webp?theme=light" alt="一個設為中間值的圓形旋鈕，旁邊顯示「筆刷大小：50」" width="268" height="114">
</figure>

## 範例

以下是繪製上圖的程式碼。它會傳回`Element`，可放在視窗樹中任何接受該項目的位置。

```go
func dialExample() fluidui.Element {
	size := fluidui.NewText("Brush size: 50", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Gap: 16, AlignItems: fluidui.AlignCenter},
		fluidui.NewDial(fluidui.SliderProps{
			Value: 50,
			Max:   100,
			OnChange: func(v float64) {
				size.Widget.Text = fmt.Sprintf("Brush size: %.0f", v)
			},
		}),
		size)
}
```

## API

### NewDial

```go
func NewDial(p SliderProps) Element
```

NewDial 是繪製成圓形旋鈕的滑桿：可在旋鈕上拖曳，或使用滑桿的方向鍵、Home 鍵和 End 鍵。其值、範圍、步進值和回呼函式皆與 Slider 相同。

### SliderProps

```go
type SliderProps struct {
	Value, Min, Max, Step float64
	Disabled, Invalid     bool
	OnChange, OnCommit    func(float64)
}
```

當上下限皆為零時，SliderProps 使用0..100範圍。Step 的預設值為1。

若要在終端機中閱讀此 API，請執行`go doc github.com/wailsapp/wails/v3/pkg/fluidui NewDial`，並使用上方任一名稱。
