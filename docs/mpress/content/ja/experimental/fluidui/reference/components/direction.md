---
title: "方向"
description: "方向コンテナは、その内部にあるすべての要素の読み方向を設定します。右から左に設定すると、行、パディング、配置、テキストが反転し、アラビア語やヘブライ語のインターフェースが右から流れるようになります。"
slug: "experimental/fluidui/reference/components/direction"
sourcePath: "experimental/fluidui/reference/components/direction.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/direction-dark.webp?theme=dark" alt="右から左に配置されたフォーム。右側にユーザー名を示すアラビア語のラベル、アラビア語のプレースホルダーテキストが入ったテキストフィールド、右端から始まるアラビア語の［保存］ボタンと［キャンセル］ボタンがあります" width="807" height="200">
<img src="/assets/fluidui/reference/direction-light.webp?theme=light" alt="右から左に配置されたフォーム。右側にユーザー名を示すアラビア語のラベル、アラビア語のプレースホルダーテキストが入ったテキストフィールド、右端から始まるアラビア語の［保存］ボタンと［キャンセル］ボタンがあります" width="807" height="200">
</figure>

## 例

上の画像を描画したコードを次に示します。このコードは`Element`を返します。ウィンドウのツリーがこれを受け取る任意の場所に配置できます。

```go
func directionExample() fluidui.Element {
	return fluidui.NewDirection(fluidui.RightToLeft,
		fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, Padding: fluidui.AllEdges(8)},
			fluidui.NewText("اسم المستخدم", fluidui.TextProps{}),
			fluidui.NewInput(fluidui.InputProps{Placeholder: "اكتب اسمك"}),
			// A row runs from the right, and "start" is the right edge.
			fluidui.NewFlex(fluidui.FlexStyle{Gap: 8},
				fluidui.NewButton("حفظ", fluidui.ButtonProps{}),
				fluidui.NewButton("إلغاء", fluidui.ButtonProps{Variant: fluidui.Outline}))))
}
```

## API

### NewDirection

```go
func NewDirection(direction Direction, children ...Element) Element
```

NewDirection は、継承される視覚的なフローと論理的な配置を設定します。呼び出し元が所有するウィジェットとスタイルは保持され、実効スタイルはレイアウト時に導出されます。入れ子になった方向コンテナは、親の方向を上書きします。

### Direction

```go
type Direction string
```

Direction は、対応するコンポーネントに継承される視覚的なフローを提供します。空の値の場合は継承され、上書きがないルートでは LeftToRight が使用されます。また、テキストの方向を設定し、論理的な Flex のインセット、パディング、マージン、行のフロー、配置を反転します。入れ子になった方向コンテナは、祖先の方向を上書きします。

```go
const (
	LeftToRight Direction = "ltr"
	RightToLeft Direction = "rtl"
)
```

ターミナルでこの API を読むには、上記のいずれかの名前を指定して`go doc github.com/wailsapp/wails/v3/pkg/fluidui NewDirection`を実行します。
