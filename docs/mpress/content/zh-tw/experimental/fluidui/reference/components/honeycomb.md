---
title: "蜂巢圖"
description: "蜂巢圖以六邊形網格呈現資料，每個圖塊顯示一個值，並依數值由低至高著色；它還包含圖例，以及游標停留時顯示圖塊名稱的工具提示。使用者可用指標或方向鍵選取圖塊，並用 Enter 或 Space 啟用。請提供 Colors 或 ColorMap，否則會使用佈景主題的圖表色彩。"
slug: "experimental/fluidui/reference/components/honeycomb"
sourcePath: "experimental/fluidui/reference/components/honeycomb.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/honeycomb-dark.webp?theme=dark" alt="帶有標題的六邊形圖塊網格，每個城市各有一個圖塊，顯示其訂單數，並依該數值以淺紫色至深紫色著色；下方附有從 18 到 95 的圖例" width="737" height="471">
<img src="/assets/fluidui/reference/honeycomb-light.webp?theme=light" alt="帶有標題的六邊形圖塊網格，每個城市各有一個圖塊，顯示其訂單數，並依該數值以淺紫色至深紫色著色；下方附有從 18 到 95 的圖例" width="737" height="471">
</figure>

## 範例

以下是繪製上圖的程式碼。它會傳回 `Element`，您可以將其放在視窗樹中任何接受該型別的位置。

```go
func honeycombExample() fluidui.Element {
	orders := []fluidui.HoneycombTile{
		{Key: "lis", Label: "Lisbon", Value: 42}, {Key: "mad", Label: "Madrid", Value: 77},
		{Key: "par", Label: "Paris", Value: 95}, {Key: "ams", Label: "Amsterdam", Value: 61},
		{Key: "ber", Label: "Berlin", Value: 88}, {Key: "cph", Label: "Copenhagen", Value: 23},
		{Key: "rom", Label: "Rome", Value: 54}, {Key: "vie", Label: "Vienna", Value: 36},
		{Key: "prg", Label: "Prague", Value: 18}, {Key: "war", Label: "Warsaw", Value: 47},
		{Key: "sto", Label: "Stockholm", Value: 29}, {Key: "dub", Label: "Dublin", Value: 66},
	}
	return fluidui.NewHoneycomb(fluidui.HoneycombProps{
		Options: fluidui.HoneycombOptions{
			Title: "Orders by city",
			Tiles: orders,
			// Low to high: a sequential scale reads as more or less, where the
			// theme's chart colours, made for telling series apart, do not.
			Colors: []color.NRGBA{{R: 0x9d, G: 0x93, B: 0xe8, A: 0xff}, {R: 0x3b, G: 0x2a, B: 0xa8, A: 0xff}},
		},
	}).WithWidth(fluidui.Px(520)).WithHeight(fluidui.Px(340))
}
```

## API

### NewHoneycomb

```go
func NewHoneycomb(props HoneycombProps) Element
```

NewHoneycomb 將數值繪製為六邊形圖塊圖表，依數值由低至高著色，並包含圖例、游標停留時顯示的工具提示，以及可用鍵盤移動的選取項目。它會保有圖塊的副本。

### HoneycombProps

```go
type HoneycombProps struct {
	Options     HoneycombOptions
	Label       string
	Description string
	OnChange    func(HoneycombSelection)
	OnClear     func()
	OnActivate  func(HoneycombSelection)
}
```

HoneycombProps 用於設定 NewHoneycomb。Label 和 Description 為輔助技術標示圖表；Label 預設為標題。OnChange 會接收新的選取項目，OnClear 會接收選取清除事件，而 OnActivate 會接收在所選圖塊上按下 Enter 或 Space 的事件。

### HoneycombOptions

```go
type HoneycombOptions struct {
	Tiles                               []HoneycombTile
	Title, Description                  string
	HideLegend, HideTooltip, HideValues bool
	Min, Max                            *float64
	Colors                              []color.NRGBA
	ColorMap                            func(value, min, max float64) color.NRGBA
	ValueFormat                         func(float64) string
	Selection                           *HoneycombSelection
	Hover                               *HoneycombSelection
}
```

HoneycombOptions 描述資料驅動的六邊形圖塊圖表。若有設定 ColorMap，會使用 ColorMap 將數值對應至色彩；否則使用 Colors；若兩者皆未設定，則使用佈景主題的圖表調色盤。Colors 會視為由低至高的漸層，並採用線性插值。Min/Max 可選擇性地覆寫該數值範圍。預設佈景主題的調色盤在深色模式下會反轉，使較大的數值保持明亮。

游標停留時會顯示暫時性的詳細資訊；按一下或使用鍵盤導覽會更新 Selection，並發出 Change 事件。按下 Enter/Space 會發出 Commit。Tiles 為空時會呈現明確的空白狀態。Draw 期間不得修改選項與資料。

### HoneycombTile

```go
type HoneycombTile struct {
	Key, Label       string
	Value            float64
	Color, DarkColor color.NRGBA
}
```

HoneycombTile 是六邊形圖塊配置中的一個值。Key 必須唯一且不得為空；Label 預設為 Key。Color 和 DarkColor 可選擇性地覆寫此圖塊的數值色彩對應。Alpha 值為零表示「使用色彩對應」。

### HoneycombSelection

```go
type HoneycombSelection struct {
	Index      int
	Key, Label string
	Value      float64
}
```

HoneycombSelection 透過資料集索引識別一個圖塊。Key、Label 和 Value 會從資料集重新整理，因此絕不會保留過期的應用程式值。

### UI.HoneycombSelection

```go
func (ui *UI) HoneycombSelection(id string) (HoneycombSelection, bool)
```

HoneycombSelection 會傳回指定蜂巢圖 id 中選取的圖塊，而非指標下方的圖塊；未選取任何圖塊時則傳回 false。

### UI.SetHoneycombSelection

```go
func (ui *UI) SetHoneycombSelection(id string, index int) error
```

SetHoneycombSelection 會選取指定蜂巢圖 id 中位於 index 的圖塊；若選取項目有所不同，則發出 Change。傳入 -1 可清除選取項目。

若要在終端機中閱讀此 API，請執行 `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewHoneycomb`，並使用上述任一名稱。
