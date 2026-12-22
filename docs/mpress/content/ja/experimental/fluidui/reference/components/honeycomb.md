---
title: "ハニカム"
description: "ハニカムは、六角形のグリッドとしてタイルごとに1つの値を表示し、値の低いものから高いものへ色分けします。凡例を備え、ポインターを合わせるとタイル名を示すツールチップが表示されます。ユーザーはポインターまたは矢印キーでタイルを選択でき、EnterまたはSpaceでそのタイルをアクティブ化できます。ColorsまたはColorMapを指定します。どちらも指定しない場合は、テーマのチャート色が使用されます。"
slug: "experimental/fluidui/reference/components/honeycomb"
sourcePath: "experimental/fluidui/reference/components/honeycomb.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/honeycomb-dark.webp?theme=dark" alt="都市ごとに1つの六角形タイルを配置した、タイトル付きのグリッド。各タイルには注文数が表示され、その数に応じて薄紫から濃紫までの濃淡が付けられ、下部には18から95までの凡例が表示されます" width="737" height="471">
<img src="/assets/fluidui/reference/honeycomb-light.webp?theme=light" alt="都市ごとに1つの六角形タイルを配置した、タイトル付きのグリッド。各タイルには注文数が表示され、その数に応じて薄紫から濃紫までの濃淡が付けられ、下部には18から95までの凡例が表示されます" width="737" height="471">
</figure>

## 使用例

上の図を描画したコードを次に示します。このコードは`Element`を返すため、ウィンドウツリーでそれを受け取れる任意の場所に配置できます。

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

NewHoneycombは、値を六角形のタイルチャートとして描画し、値の低いものから高いものへ色分けします。凡例、ポインターを合わせたときのツールチップ、およびキーボードで移動できる選択項目を備えています。タイルのコピーはNewHoneycombが所有します。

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

HoneycombPropsはNewHoneycombを設定します。LabelとDescriptionは支援技術向けのチャート名を指定し、Labelのデフォルト値はタイトルです。OnChangeは新しい選択を、OnClearは選択の解除を、OnActivateは選択中のタイルでのEnterまたはSpaceの入力を受け取ります。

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

HoneycombOptionsは、データ駆動型の六角形タイルチャートを定義します。値から色へのマッピングには、ColorMapが設定されていればColorMapを使用し、それ以外ではColorsを使用します。どちらも設定されていない場合は、テーマのチャートパレットを使用します。Colorsは、線形補間による低い値から高い値へのグラデーションとして扱われます。Min/Maxを指定すると、値域を上書きできます。デフォルトのテーマパレットはダークモードで反転するため、大きい値は明るく表示されます。

ポインターを合わせると一時的な詳細が表示されます。クリックまたはキーボード操作によってSelectionが更新され、Changeイベントが発生します。Enter/Spaceを押すとCommitが発生します。Tilesが空の場合は、明示的な空状態が表示されます。Drawの実行中にOptionsやデータを変更してはなりません。

### HoneycombTile

```go
type HoneycombTile struct {
	Key, Label       string
	Value            float64
	Color, DarkColor color.NRGBA
}
```

HoneycombTileは、六角形タイルレイアウト内の1つの値を表します。Keyは一意かつ空でない必要があり、Labelのデフォルト値はKeyです。ColorとDarkColorを指定すると、このタイルの値から色へのマッピングを上書きできます。アルファ値がゼロの場合は「マッピングを使用する」ことを意味します。

### HoneycombSelection

```go
type HoneycombSelection struct {
	Index      int
	Key, Label string
	Value      float64
}
```

HoneycombSelectionは、データセットのインデックスによって1つのタイルを識別します。Key、Label、Valueはデータセットから更新されるため、古いアプリケーション値を保持することはありません。

### UI.HoneycombSelection

```go
func (ui *UI) HoneycombSelection(id string) (HoneycombSelection, bool)
```

HoneycombSelectionは、ポインターの下にあるタイルではなく、idで指定したハニカムで選択中のタイルを返します。何も選択されていない場合はfalseを返します。

### UI.SetHoneycombSelection

```go
func (ui *UI) SetHoneycombSelection(id string, index int) error
```

SetHoneycombSelectionは、idで指定したハニカム内のindexの位置にあるタイルを選択し、選択内容が異なる場合はChangeを発生させます。選択を解除するには-1を渡します。

ターミナルでこのAPIを参照するには、上記のいずれかの名前を指定して`go doc github.com/wailsapp/wails/v3/pkg/fluidui NewHoneycomb`を実行します。
