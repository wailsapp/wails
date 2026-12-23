---
title: "色彩選擇器"
description: "色彩選擇器可透過飽和度與亮度方形區域及色相滑桿選取色彩，並提供十六進位欄位及選用的 Alpha。NewColorPicker 會傳回可轉換為元素的控制器。"
slug: "experimental/fluidui/reference/components/color-picker"
sourcePath: "experimental/fluidui/reference/components/color-picker.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/color-picker-dark.webp?theme=dark" alt="一個色彩選擇器，包含紫色飽和度方形區域、色相滑桿，以及顯示 7C3AED 的十六進位欄位；其下方一行顯示「Accent #7C3AED」" width="403" height="408">
<img src="/assets/fluidui/reference/color-picker-light.webp?theme=light" alt="一個色彩選擇器，包含紫色飽和度方形區域、色相滑桿，以及顯示 7C3AED 的十六進位欄位；其下方一行顯示「Accent #7C3AED」" width="403" height="408">
</figure>

## 範例

以下是繪製上圖的程式碼。它會傳回 `Element`，您可以將其放在視窗樹中任何可接受該物件的位置。

```go
func colorPickerExample() fluidui.Element {
	status := fluidui.NewText("Accent #7C3AED", fluidui.TextProps{})
	picker := fluidui.NewColorPicker(fluidui.ColorPickerOptions{
		Color: color.NRGBA{R: 0x7c, G: 0x3a, B: 0xed, A: 0xff},
		OnCommit: func(c color.NRGBA) {
			status.Widget.Text = fmt.Sprintf("Accent #%02X%02X%02X", c.R, c.G, c.B)
		},
	})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, AlignItems: fluidui.AlignStart},
		picker.Element("accent"),
		status)
}
```

## API

### NewColorPicker

```go
func NewColorPicker(options ColorPickerOptions) *ColorPicker
```

NewColorPicker 是具有十六進位欄位的色相、飽和度和值選擇器，初始色彩為 options.Color。可使用 Element 將其放入樹中，或搭配 Widgets 供 AddTree 使用，並透過 Color 和 SetColor 讀取或設定其色彩。

### ColorPickerOptions

```go
type ColorPickerOptions struct {
	Color              color.NRGBA
	Alpha, Compact     bool
	OnChange, OnCommit func(color.NRGBA)
}
```

ColorPickerOptions 用於設定由 GPU 繪製的 HSV 選擇器。Alpha 會啟用不透明度漸層和八位數十六進位值。Compact 會顯示色票／十六進位欄位，點開後在彈出視窗中顯示選擇器。OnChange 會回報即時編輯；OnCommit 會回報已完成的指標手勢、鍵盤步進或有效的十六進位編輯。取消指標操作會將色彩還原為手勢開始時的色彩，且不會提交變更。

### ColorPicker

```go
type ColorPicker struct {
	// contains filtered or unexported fields
}
```

ColorPicker 是單一已掛載選擇器中與轉譯器無關的狀態。Widgets 會將其繫結至一個 UI 樹。所有方法和回呼都使用該 UI 的 goroutine。

#### 方法

```go
func (p *ColorPicker) BindValue(r Ref[string]) (unbind func(), err error)
```

BindValue 會將選擇器與 r 以十六進位色彩進行雙向連接，如同 Element.BindValue 對控制項所做的一樣。選擇器不是 Element：它透過 Widgets 連至樹，因此請在 UI 執行緒上，於這些 Widgets 註冊後呼叫此方法。空值會讓色彩維持不變。

```go
func (p *ColorPicker) Color() color.NRGBA
```

```go
func (p *ColorPicker) Element(id string) Element
```

Element 會將選擇器作為元素傳回，可像其他元素一樣放入樹中，並以 id 作為其 ID；選擇器會繫結至加入該樹的 UI。與 Widgets 一樣，它一次僅供一個已掛載的樹使用。

```go
func (p *ColorPicker) Open()
```

Open 會在 Compact 選擇器的色票下方顯示其彈出視窗（或將其關閉）。

```go
func (p *ColorPicker) SetColor(value color.NRGBA)
```

SetColor 會更新選擇器，但不會叫用回呼。無彩色會保留最後使用的色相，因此拖曳經過白色或黑色時不會重設色相。

```go
func (p *ColorPicker) Widgets(app *UI, id, parent string) []*Widget
```

Widgets 會依父項在子項之前的順序傳回定義，供 AddTree 或 Replace 使用。第一個小工具是彈性容器，呼叫端可變更其位置／寬度。每個 ColorPicker 執行個體一次只能繫結至一個已掛載的樹。

若要在終端機中閱讀此 API，請執行 `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewColorPicker`，並使用上方任一名稱。
