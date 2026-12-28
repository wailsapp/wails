---
title: "数値入力"
description: "数値入力では、キーボードや矢印キーを使用するか、フィールドをドラッグして数値を編集できます。単位、auto などのキーワード、ステップ値、制限を指定できます。"
slug: "experimental/fluidui/reference/components/number-input"
sourcePath: "experimental/fluidui/reference/components/number-input.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/number-input-dark.webp?theme=dark" alt="「Width: 240px」という行の上に二つの数値入力が並び、一つ目は 240 と px の単位ドロップダウン、二つ目は 0.3 と接尾辞 s を表示しています" width="392" height="214">
<img src="/assets/fluidui/reference/number-input-light.webp?theme=light" alt="「Width: 240px」という行の上に二つの数値入力が並び、一つ目は 240 と px の単位ドロップダウン、二つ目は 0.3 と接尾辞 s を表示しています" width="392" height="214">
</figure>

## 例

上の画像を描画したコードを次に示します。このコードは `Element` を返します。これは、ウィンドウのツリーが同じ型の値を受け取る任意の場所に配置できます。

```go
func numberInputExample() fluidui.Element {
	status := fluidui.NewText("Width: 240px", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, Width: fluidui.Px(240)},
		fluidui.NewNumberInput(fluidui.NumberInputOptions{
			Label: "Width",
			Value: fluidui.NumberValue{Number: 240, Unit: "px"},
			Units: []fluidui.NumberUnit{
				{Value: "px", Precision: 0, Factor: 1},
				{Value: "%", Precision: 1},
				{Value: "rem", Step: 0.1, Precision: 2, Factor: 16},
			},
			Keywords: []string{"auto"},
			Min:      fluidui.NumberLimit(0),
			OnCommit: func(v fluidui.NumberValue) { status.Widget.Text = "Width: " + v.String() },
		}),
		fluidui.NewNumberInput(fluidui.NumberInputOptions{
			Label:  "Duration",
			Value:  fluidui.NumberValue{Number: 0.3},
			Suffix: "s",
			Step:   0.05,
			Min:    fluidui.NumberLimit(0),
		}),
		status)
}
```

## API

### NewNumberInput

```go
func NewNumberInput(options NumberInputOptions) Element
```

NewNumberInput は、通常は単位とともに数値を編集します。Options.ID は id で置き換えられます。その \*NumberInput にアクセスするには Into を使います。

### NumberInputOptions

```go
type NumberInputOptions struct {
	ID, Parent  string
	Value       NumberValue
	Units       []NumberUnit
	Suffix      string
	Keywords    []string
	Min, Max    *float64
	Step        float64
	Precision   int
	AllowEmpty  bool
	Default     float64
	Placeholder string
	Label       string
	Description string
	Tooltip     string
	Disabled    bool
	Invalid     bool
	OnChange    func(NumberValue)
	OnCommit    func(NumberValue)
	OnText      func(string) bool
	Flex        *FlexStyle
}
```

NumberInputOptions は、隣に任意の単位を置き、一つのコントロールにまとめた数値フィールドを設定します。Units はドロップダウンを提供し、固定の単位が一つだけの場合は代わりに Suffix を使います。Keywords は auto のような数値を持たない値で、ドロップダウンに加わります。いずれかを選ぶと、単位を選び直すまで数値は無効になります。

Step の既定値は 1 で、Precision は値が保持する小数桁数の最大値です。ただし、Step に必要な桁数を下回ることはありません。Min または Max が nil の場合、その側は制限されません。Value は、与えられたときではなく、入力またはドラッグされたときに範囲内へ丸められます。そのため、ファイル内にある範囲外の値もそのまま表示されます。

OnChange はジェスチャーが通過する値ごとに呼び出され、OnCommit はジェスチャーの終了時に一度だけ呼び出されます。したがって、一回の OnCommit が元に戻す操作の一ステップに相当します。ドラッグ、入力による編集、矢印キーの押下、ホイールの一目盛りは、それぞれ一つのジェスチャーです。ドラッグ中に Escape を押すと値が元に戻り、他の場合と同様に OnChange で通知され、OnCommit で閉じられます。入力しているだけでは、Enter を押すかフィールドから離れるまで何も呼び出されません。

AllowEmpty を指定すると、ユーザーはフィールドを空にでき、その場合は Empty の値になります。Default は、空のときにステップ操作を開始する値です。OnText は、calc(100% - 8px) のように値ではない入力テキストを受け取ります。true を返すと受け入れられ、そうでない場合はテキストをそのまま残して、修正できるようにフィールドを無効としてマークします。

### NumberValue

```go
type NumberValue struct {
	Number  float64
	Unit    string
	Keyword string
	Empty   bool
}
```

NumberValue は NumberInput が保持する値です。数値とその単位、auto のような数値を持たないキーワード、または AllowEmpty を指定した場合は何も持たない状態のいずれかです。Keyword が設定されているか Empty が true の場合、Number と Unit に意味はありません。

### NumberUnit

```go
type NumberUnit struct {
	Value, Label string
	Step         float64
	Precision    int
	Factor       float64
}
```

NumberUnit は、NumberInput の単位ドロップダウンの選択肢の一つです。Value は NumberValue が持つ値であり、ユーザーが数値の後ろに入力する値でもあります。Label の既定値は Value です。Step と Precision は、この単位ではフィールドの設定を置き換えます。rem はピクセルよりも小さな単位で動きます。Factor は、リスト全体で共通の任意の基準に対する単位の大きさで、たとえば px は 1、rem は 16 です。Factor を持つ二つの単位は、単位を選んだときや、1rem+4px のように入力された計算式の中で、相互に変換されます。Factor を持たない単位は、数値をそのまま保ちます。

### NumberLimit

```go
func NumberLimit(value float64) *float64
```

NumberLimit は、NumberInputOptions の Min または Max を作ります。

### UI.AddNumberInput

```go
func (ui *UI) AddNumberInput(options NumberInputOptions) (*NumberInput, error)
```

AddNumberInput は数値入力をマウントし、そのコントローラーを返します。

この API をターミナルで参照するには、上記のいずれかの名前を指定して `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewNumberInput` を実行します。
