---
title: "圖表"
description: "圖表會將數值繪製成折線圖、面積圖、長條圖、圓餅圖、環圈圖、徑向圖或矩形式樹狀結構圖。圖表包含座標軸、圖例和工具提示，使用者可用指標或鍵盤選取數值。"
slug: "experimental/fluidui/reference/components/chart"
sourcePath: "experimental/fluidui/reference/components/chart.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/chart-dark.webp?theme=dark" alt="顯示六個月每月造訪次數的長條圖；每個月都有一個藍色的 Web 長條和另一個 Mobile 長條，並包含圖例及其下方的一條線" width="800" height="459">
<img src="/assets/fluidui/reference/chart-light.webp?theme=light" alt="顯示六個月每月造訪次數的長條圖；每個月都有一個藍色的 Web 長條和另一個 Mobile 長條，並包含圖例及其下方的一條線" width="800" height="459">
</figure>

## 範例

這是繪製上圖的程式碼。它會傳回一個`Element`，可放在視窗樹中任何接受此類型的位置。

```go
func chartExample() fluidui.Element {
	status := fluidui.NewText("Choose a point or bar", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12},
		fluidui.NewChart(fluidui.ChartProps{
			Options: fluidui.ChartOptions{
				Type:   fluidui.ChartBar,
				Title:  "Visits per month",
				Labels: []string{"Jan", "Feb", "Mar", "Apr", "May", "Jun"},
				Series: []fluidui.ChartSeries{
					{Key: "web", Label: "Web", Values: []float64{186, 305, 237, 173, 209, 314}},
					{Key: "mobile", Label: "Mobile", Values: []float64{80, 200, 120, 190, 130, 140}},
				},
			},
			OnChange: func(s fluidui.ChartSelection) {
				status.Widget.Text = fmt.Sprintf("%s, %s: %.0f", s.Label, s.SeriesKey, s.Value)
			},
		}).WithFlex(fluidui.FlexStyle{Height: fluidui.Px(280), NoShrink: true}),
		status)
}
```

## API

### NewChart

```go
func NewChart(props ChartProps) Element
```

NewChart 會保有資料集的副本，並以原生 GPU 圖表幾何圖形進行算繪。

### ChartProps

```go
type ChartProps struct {
	Options  ChartOptions
	OnChange func(ChartSelection)
	OnClear  func()
}
```

### ChartOptions

```go
type ChartOptions struct {
	Type   ChartType
	Labels []string
	Series []ChartSeries
	// Nodes is the hierarchy rendered by ChartTreemap. A branch is sized by the
	// sum of its positive children, or by its own Value when that is larger.
	// Nonpositive leaves are omitted; negative values are rejected. Colors
	// optionally supplies the top-level palette.
	Nodes                             []ChartNode
	Title, Description                string
	HideAxes, HideLegend, HideTooltip bool
	Min, Max                          *float64
	Colors                            []color.NRGBA
	ValueFormat                       func(float64) string
	Selection                         *ChartSelection

}
```

ChartOptions 描述類別資料。折線圖、面積圖和群組長條圖可接受多個數列。圓餅圖、環圈圖和徑向圖可接受一個非負數列；Colors 可選擇性地為每個類別提供一種顏色。徑向圖會相對於 Max（或最大值），將每個值顯示為同心進度弧。矩形式樹狀結構圖使用 Nodes 而非 Labels 和 Series，將階層式數值鋪排成巢狀矩形。

除非 Min/Max 覆寫邊界，否則笛卡兒座標值域會包含零。座標軸、圖例和工具提示預設為可見。按一下或使用鍵盤導覽時會更新選取項目；游標暫留狀態則是暫時的。Change 會攜帶 ChartSelection；按 Escape 清除選取項目時則為 nil。Draw 期間不得變更選項和資料。

### ChartSeries

```go
type ChartSeries struct {
	Key, Label       string
	Values           []float64
	Color, DarkColor color.NRGBA
}
```

ChartSeries 會將一個值對應至每個 ChartOptions.Labels 項目。省略顏色時會使用佈景主題色盤；DarkColor 可選擇性地在深色模式中覆寫 Color。

### ChartType

```go
type ChartType string
```

ChartType 用於選取原生圖表幾何圖形。零值代表折線圖。

```go
const (
	ChartLine    ChartType = "line"
	ChartArea    ChartType = "area"
	ChartBar     ChartType = "bar"
	ChartPie     ChartType = "pie"
	ChartDonut   ChartType = "donut"
	ChartRadial  ChartType = "radial"
	ChartTreemap ChartType = "treemap"
)
```

### ChartNode

```go
type ChartNode struct {
	Key, Label       string
	Value            float64
	Color, DarkColor color.NRGBA
	Children         []ChartNode
}
```

ChartNode 是 ChartTreemap 階層中的一個矩形。Key 不得為空，且在整棵樹中必須唯一；Label 預設為 Key。若葉節點的 Value 不為正數，則會省略該值及其矩形。分支的大小由其子節點的總和決定；若自身的 Value 較大，則改由該值決定，差額會保留為未標示的空間。Color 和 DarkColor 會為節點及其後代套用色調，除非後代自行提供顏色。

### ChartSelection

```go
type ChartSelection struct {
	Index, Series    int
	Label, SeriesKey string
	Value            float64
	Key, Path        string
}
```

ChartSelection 識別的是實際值，而非螢幕座標。索引具有權威性；標籤和 Value 會從資料集重新整理。矩形式樹狀結構圖的選取項目還會攜帶節點 Key，以及從根節點到該節點的 Path。

若要在終端機中閱讀此 API，請以以上任一名稱執行`go doc github.com/wailsapp/wails/v3/pkg/fluidui NewChart`。
