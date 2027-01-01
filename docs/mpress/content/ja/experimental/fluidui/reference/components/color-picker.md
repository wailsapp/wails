---
title: "カラーピッカー"
description: "カラーピッカーでは、彩度と明度の正方形領域および色相スライダーから色を選択でき、16進数入力欄とオプションのアルファ値にも対応しています。NewColorPicker は、要素に変換できるコントローラーを返します。"
slug: "experimental/fluidui/reference/components/color-picker"
sourcePath: "experimental/fluidui/reference/components/color-picker.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/color-picker-dark.webp?theme=dark" alt="紫色の彩度正方形領域、色相スライダー、7C3AED と表示された16進数入力欄を備え、その下に「Accent #7C3AED」という行があるカラーピッカー" width="403" height="408">
<img src="/assets/fluidui/reference/color-picker-light.webp?theme=light" alt="紫色の彩度正方形領域、色相スライダー、7C3AED と表示された16進数入力欄を備え、その下に「Accent #7C3AED」という行があるカラーピッカー" width="403" height="408">
</figure>

## 例

上の画像を描画したコードを次に示します。このコードは `Element` を返すため、ウィンドウのツリーが要素を受け取る任意の場所に配置できます。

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

NewColorPicker は、options.Color を初期値とする、16進数入力欄付きの色相・彩度・明度ピッカーです。Element を使用してツリーに配置するか、AddTree では Widgets を使用し、Color と SetColor で色を取得または設定します。

### ColorPickerOptions

```go
type ColorPickerOptions struct {
	Color              color.NRGBA
	Alpha, Compact     bool
	OnChange, OnCommit func(color.NRGBA)
}
```

ColorPickerOptions は、GPU で描画される HSV ピッカーを設定します。Alpha を有効にすると、不透明度のグラデーションと8桁の16進数値が使用可能になります。Compact を有効にすると、スウォッチと16進数入力欄が表示され、そこからポップオーバーでピッカーを開けます。OnChange は編集中の変更をリアルタイムで通知し、OnCommit はポインタージェスチャー、キーボードによる段階的な変更、または有効な16進数値の編集が完了したことを通知します。ポインター操作をキャンセルすると、コミットせずにジェスチャー開始時の色へ戻ります。

### ColorPicker

```go
type ColorPicker struct {
	// contains filtered or unexported fields
}
```

ColorPicker は、マウントされた1つのピッカーについて、レンダラーに依存しない状態を保持します。Widgets は、この状態を1つの UI ツリーにバインドします。すべてのメソッドとコールバックは、その UI の goroutine を使用します。

#### メソッド

```go
func (p *ColorPicker) BindValue(r Ref[string]) (unbind func(), err error)
```

BindValue は、Element.BindValue がコントロールに対して行うのと同様に、ピッカーと r を16進数の色として双方向に接続します。ピッカーは Element ではなく、Widgets を介してツリーに接続されるため、Widgets の登録後に UI スレッド上で呼び出してください。値が空の場合、色は変更されません。

```go
func (p *ColorPicker) Color() color.NRGBA
```

```go
func (p *ColorPicker) Element(id string) Element
```

Element は、ほかの要素と同様にツリーへ配置できる要素としてピッカーを返し、id をその ID として使用します。ピッカーは、ツリーが追加された UI にバインドされます。Widgets と同様に、一度に1つのマウント済みツリーでのみ使用できます。

```go
func (p *ColorPicker) Open()
```

Open は、Compact ピッカーのポップオーバーをスウォッチの下に表示します（すでに表示されている場合は閉じます）。

```go
func (p *ColorPicker) SetColor(value color.NRGBA)
```

SetColor は、コールバックを呼び出さずにピッカーを更新します。無彩色では直前の色相が保持されるため、白または黒を通過するようにドラッグしても色相はリセットされません。

```go
func (p *ColorPicker) Widgets(app *UI, id, parent string) []*Widget
```

Widgets は、AddTree または Replace で使用する、親から子の順に並んだ定義を返します。最初のウィジェットは flex コンテナーで、その位置と幅は呼び出し側で変更できます。各 ColorPicker インスタンスは、一度に1つのマウント済みツリーにのみバインドしてください。

ターミナルでこの API を読むには、上記のいずれかの名前を指定して `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewColorPicker` を実行します。
