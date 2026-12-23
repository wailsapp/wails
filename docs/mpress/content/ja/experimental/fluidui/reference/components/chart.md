---
title: "チャート"
description: "チャートは、数値を折れ線、面、棒、円、ドーナツ、放射状チャート、またはツリーマップとして描画します。軸、凡例、ツールチップを備え、ユーザーはポインターまたはキーボードで値を選択できます。"
slug: "experimental/fluidui/reference/components/chart"
sourcePath: "experimental/fluidui/reference/components/chart.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/chart-dark.webp?theme=dark" alt="6か月間の月別訪問数を示す棒グラフ。各月に青色の Web の棒ともう1本の Mobile の棒があり、凡例とその下の線が表示されています" width="800" height="459">
<img src="/assets/fluidui/reference/chart-light.webp?theme=light" alt="6か月間の月別訪問数を示す棒グラフ。各月に青色の Web の棒ともう1本の Mobile の棒があり、凡例とその下の線が表示されています" width="800" height="459">
</figure>

## 例

上の図を描画したコードです。`Element` を返すため、ウィンドウのツリーでこれを受け取る任意の場所に配置できます。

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

NewChart はデータセットのコピーを保持し、ネイティブ GPU チャートジオメトリをレンダリングします。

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

ChartOptions はカテゴリデータを記述します。折れ線、面、およびグループ化棒グラフでは、複数の系列を指定できます。円、ドーナツ、および放射状チャートでは、負でない系列を1つ指定できます。Colors には、カテゴリごとの色を任意で指定できます。放射状チャートは、各値を Max（または最大値）に対する同心円状の進捗弧として表示します。ツリーマップチャートでは Labels と Series の代わりに Nodes を使用し、階層化された値を入れ子の長方形として敷き詰めます。

直交座標の定義域には、Min/Max で境界を上書きしない限りゼロが含まれます。軸、凡例、ツールチップはデフォルトで表示されます。選択状態はクリックまたはキーボード操作で更新され、ホバー状態は一時的です。Change には ChartSelection が渡されます。Escape で選択を解除した場合は nil が渡されます。Draw の実行中にオプションやデータを変更してはなりません。

### ChartSeries

```go
type ChartSeries struct {
	Key, Label       string
	Values           []float64
	Color, DarkColor color.NRGBA
}
```

ChartSeries は、ChartOptions.Labels の各エントリに1つの値を対応付けます。色を省略するとテーマパレットが使用されます。DarkColor を指定すると、ダークモードで Color を上書きできます。

### ChartType

```go
type ChartType string
```

ChartType はネイティブチャートのジオメトリを選択します。ゼロ値は折れ線グラフです。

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

ChartNode は、ChartTreemap 階層内の1つの長方形です。Key は空であってはならず、ツリー全体で一意である必要があります。Label のデフォルト値は Key です。リーフの Value が正でない場合、そのリーフと長方形は省略されます。ブランチのサイズには子の合計値が使用されますが、ブランチ自身の Value のほうが大きい場合はその値が使用され、差分はラベルのない領域として残ります。Color と DarkColor はノードとその子孫の色を設定しますが、子孫が独自の色を指定している場合は適用されません。

### ChartSelection

```go
type ChartSelection struct {
	Index, Series    int
	Label, SeriesKey string
	Value            float64
	Key, Path        string
}
```

ChartSelection は画面座標ではなく、実際の値を識別します。インデックスが正とされ、ラベルと Value はデータセットから更新されます。ツリーマップの選択には、ノードの Key とルートからノードまでの Path も含まれます。

ターミナルでこの API を参照するには、上記のいずれかの名前を指定して `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewChart` を実行します。
