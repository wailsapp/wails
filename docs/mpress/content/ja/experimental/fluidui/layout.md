---
title: "レイアウト"
description: "行と列、間隔、サイズ調整、折り返し、グリッド、スクロール、狭い画面を使って FluidUI ウィンドウを配置します。"
slug: "experimental/fluidui/layout"
sourcePath: "experimental/fluidui/layout.md"
---

FluidUI のレイアウトは CSS と同様に flexbox ですが、スタイルシートは使用しません。要素を行や列に配置し、それらのメソッドを呼び出して間隔とサイズを設定します。まだウィンドウを作成していない場合は、[クイックスタート](/experimental/fluidui/first-app/)から始めてください。

## 行と列

`fluidui.FlexRow` は子要素を左から右へ、`fluidui.FlexColumn` は上から下へ配置します。どちらにも、別の行や列を含む任意の数の要素を渡せます。

```go
fluidui.FlexColumn(
	fluidui.Text("Delete this file?"),
	fluidui.FlexRow(
		fluidui.Button("Cancel").Variant(fluidui.Outline),
		fluidui.Button("Delete").Variant(fluidui.Destructive),
	).Gap(8),
).Gap(12).Padding(24)
```

最も外側の要素は、独自の幅または高さを指定しない限り、ウィンドウ全体を埋めます。

@image{light="/assets/fluidui/guides/layout-rows-columns-light.webp" dark="/assets/fluidui/guides/layout-rows-columns-dark.webp" alt="左側には、ボックス 1、2、3 を横に並べた FlexRow。右側には、同じボックスを縦に並べた FlexColumn"}

## ギャップとパディング

`Gap` は子要素間の空間です。`Padding` は要素の境界の内側の空間、`Margin` はその外側の空間です。サイズには論理ピクセルを使用するため、高密度画面でも同じように表示されます。

`Padding` と `Margin` には、全辺に適用する1つの値、上下と左右の順に適用する2つの値、または上、右、下、左の順に適用する4つの値を渡せます。それ以外の数の値は無視されます。`GapXY(row, column)` では、行方向と列方向に異なるギャップを指定できます。

@image{light="/assets/fluidui/guides/layout-gap-padding-light.webp" dark="/assets/fluidui/guides/layout-gap-padding-dark.webp" alt="網掛けされたコンテナ内に3つのボックスを並べた行。周囲の 24 ピクセルの領域には Padding(24)、ボックス間の 12 ピクセルの間隔には Gap(12) と表示されている"}

## メソッドチェーンと FlexStyle

ガイドではメソッドチェーンを使用します。[コンポーネントのページ](/experimental/fluidui/reference/components/)では、代わりに `fluidui.FlexStyle` を指定した `fluidui.NewFlex` をよく使用します。どちらも同じ結果になります。

```go
fluidui.FlexColumn(title).Gap(12).Padding(24).Align(fluidui.AlignCenter)

fluidui.NewFlex(fluidui.FlexStyle{
	Direction:  fluidui.Column,
	Gap:        12,
	Padding:    fluidui.AllEdges(24),
	AlignItems: fluidui.AlignCenter,
}, title)
```

| メソッド | `FlexStyle` フィールド |
| --- | --- |
| `FlexRow`, `FlexColumn` | `Direction: fluidui.Row` または `fluidui.Column` |
| `Gap(12)` | `Gap: 12` |
| `Padding(24)` | `Padding: fluidui.AllEdges(24)` |
| `Align(a)` | `AlignItems: a` |
| `AlignSelf(a)` | `AlignSelf: a` |
| `Justify(j)` | `Justify: j` |
| `Wrap()` | `Wrap: fluidui.Wrap` |
| `Grow(1)` | `Grow: 1` |
| `NoShrink()` | `NoShrink: true` |
| `Basis(l)`, `Width(l)`, `Height(l)` | `Basis: l`, `Width: l`, `Height: l` |

空のままにした `FlexStyle` は行になります。`WithFlex(style)` は要素のレイアウトスタイル全体を置き換えるため、省略したフィールドはリセットされます。1つだけ変更する場合は、代わりに対応するメソッドを使用してください。

## サイズ調整

特に指定しない限り、要素の大きさはコンテンツに必要なサイズになります。サイズは `fluidui.Length` です。

- `fluidui.Px(280)` は、固定された論理ピクセル数です。
- `fluidui.Percent(50)` は親要素の半分です。`0.5` ではなく、`50` と記述してください。
- `fluidui.TextPx(32)` は `Px` に似ていますが、システムのテキストサイズに応じて拡大します。テキストを含むコントロールの高さに使用してください。

`Width`、`Height`、`MinWidth`、`MaxWidth`、`MinHeight`、`MaxHeight` のいずれかに1つ渡します。次の短縮メソッドもあります。

| メソッド | 動作 |
| --- | --- |
| `Size(48, 48)` | 幅と高さをピクセル単位で設定する |
| `Fluid()` | 幅を 100% にする |
| `Fill()` | 幅と高さを 100% にする |

@image{light="/assets/fluidui/guides/layout-sizing-light.webp" dark="/assets/fluidui/guides/layout-sizing-dark.webp" alt="同じコンテナ内の4本のバー。幅はそれぞれ、ラベルと同じ幅、280 ピクセル、コンテナの半分、Fluid() でコンテナ全体を埋める幅になっている"}

## 拡大と縮小

行または列では、`Grow` が残りの空間を分配します。`Grow(2)` を指定した要素には、`Grow(1)` を指定した要素の2倍の空間が割り当てられます。`Basis` は、空間を分配する前の、行または列に沿った要素の初期サイズです。

内容にかかわらず列を同じ幅にするには、各列の初期サイズをゼロにします。

```go
fluidui.FlexRow(
	fluidui.Card(fluidui.Text("One")).Grow(1).Basis(fluidui.Px(0)),
	fluidui.Card(fluidui.Text("A much longer second card")).Grow(1).Basis(fluidui.Px(0)),
).Gap(12)
```

空間が足りない場合、要素は縮小します。ゼロまで縮小できるため、それが問題になる箇所では `MinWidth` または `MinHeight` を設定するか、`NoShrink` を呼び出して要素のサイズを維持してください。

```go
fluidui.FlexRow(
	fluidui.Card(fluidui.Text("Fixed")).Width(fluidui.Px(120)).NoShrink(),
	fluidui.Card(fluidui.Text("The rest")).Grow(1),
).Gap(12)
```

@image{light="/assets/fluidui/guides/layout-grow-light.webp" dark="/assets/fluidui/guides/layout-grow-dark.webp" alt="3つの行。1行目は基準サイズがゼロで均等に拡大する2つのボックス、2行目は隣のボックスの2倍の速さで拡大して最終的に幅が広くなるボックス、3行目は残りの領域まで拡大するボックスの隣にある、縮小しない固定幅 120 ピクセルのボックス"}

## 配置

`Justify` は、行または列に沿って子要素を配置します。`Align` は、それと交差する方向に子要素を配置します。どちらも親要素に設定します。

- `Justify`：`JustifyStart`、`JustifyCenter`、`JustifyEnd`、`SpaceBetween`、`SpaceAround`、`SpaceEvenly`。
- `Align`：`AlignStretch`、`AlignStart`、`AlignCenter`、`AlignEnd`、`AlignBaseline`。何も設定しない場合、子要素は交差方向いっぱいに引き伸ばされます。

各名前は、`fluidui.SpaceBetween` のように `fluidui` パッケージにあります。`AlignSelf` を使うと1つの子要素だけをほかと異なる配置にでき、`Center()` を使うと子要素を両方向の中央に配置できます。

@image{light="/assets/fluidui/guides/layout-justify-light.webp" dark="/assets/fluidui/guides/layout-justify-dark.webp" alt="3つのボックスを、それぞれ JustifyStart、JustifyCenter、JustifyEnd、SpaceBetween、SpaceAround、SpaceEvenly で行方向に配置した6つの行"}

@image{light="/assets/fluidui/guides/layout-align-light.webp" dark="/assets/fluidui/guides/layout-align-dark.webp" alt="高さの異なる3つのボックスを行の交差方向に配置した4つの行。AlignStretch ではボックスが行の高さいっぱいに広がり、ほかは AlignStart、AlignCenter、AlignEnd で配置されている"}

## 折り返し

`Wrap()` を使うと、子要素が収まらない場合に行を次の行へ折り返せます。各子要素に希望する幅として `Basis` を指定し、行を埋めるために `Grow(1)` を指定します。

@image{light="/assets/fluidui/guides/layout-wrap-light.webp" dark="/assets/fluidui/guides/layout-wrap-dark.webp" alt="Wrap() を指定して7つのボックスを並べた行。最初の行に4つが収まり、残りの3つは2行目に折り返され、各行のボックスは行全体を埋めるように拡大する"}

## グリッド

互いに位置をそろえる行と列には、`fluidui.NewGrid` を使用します。各列の幅を指定すると、子要素が順番にセルを埋めます。

```go
fluidui.NewGrid(fluidui.GridStyle{
	Columns: []fluidui.GridTrack{fluidui.FixedTrack(120), fluidui.FractionTrack(1)},
},
	fluidui.Text("Name"),
	fluidui.Input().Fluid(),
	fluidui.Text("Email"),
	fluidui.Input().Fluid(),
	fluidui.Button("Save").InGrid(fluidui.GridCell{Column: 1, ColumnSpan: -1}),
).Gap(12)
```

@image{light="/assets/fluidui/guides/layout-grid-light.webp" dark="/assets/fluidui/guides/layout-grid-dark.webp" alt="グリッドの例で描画されたフォーム。Name と Email のラベルは 120 ピクセル幅の列にあり、その隣には残りの領域を埋める入力欄が配置され、下には両方の列にまたがる Save ボタンがある"}

`FixedTrack` はピクセル単位の幅、`FractionTrack` は残りの空間に対する配分、`ContentTrack` はコンテンツと同じ幅です。`InGrid` は1つの子要素を配置します。列は1から数え、`ColumnSpan` に `-1` を指定すると最後の列まで広がります。

## スクロール

ウィンドウは自動ではスクロールしません。収まらない可能性があるものは `fluidui.ScrollArea` に入れてください。

```go
fluidui.ScrollArea(
	fluidui.FlexColumn(rows...).Gap(8).Fluid(),
).Fill()
```

- スクロール領域の初期サイズは 300 × 200 です。`Fill`、`Size`、`Height` のいずれかでサイズを指定してください。
- その中に行または列を1つ置き、ほかのすべての要素をそこに追加します。
- コンテンツの幅は要求した分だけになるため、領域を埋めるには `Fluid()` を追加します。

レコードの長いリストには `fluidui.List` を使用してください。これは自動的にスクロールし、表示範囲内の行だけを構築します。[ノートアプリ](/experimental/fluidui/notes-app/)を参照してください。

## 狭いウィンドウとスマートフォン

同じレイアウトがデスクトップとスマートフォンの両方で動作するため、折り返せるようにします。このプログラムでは、いくつかのカードの横にサイドバーを配置します。広いウィンドウでは両者が横に並びます。両方を配置する空間がない場合、コンテンツはサイドバーの下へ移動します。

<!-- compile: layout -->
```go
package main

import (
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

// bookCard is one book in the list.
func bookCard(title, author string) fluidui.Element {
	return fluidui.Card(
		fluidui.Text(title).Weight(600),
		fluidui.Text(author).FontSize(12).Muted(),
	).Gap(4).Padding(16).Basis(fluidui.Px(180)).Grow(1)
}

func library() fluidui.Element {
	sidebar := fluidui.FlexColumn(
		fluidui.Text("Library").FontSize(20).Weight(700),
		fluidui.Button("All books").Variant(fluidui.Secondary),
		fluidui.Button("Reading now").Variant(fluidui.Ghost),
		fluidui.Button("Finished").Variant(fluidui.Ghost),
	).Gap(8).Padding(16).Basis(fluidui.Px(200)).Grow(1).
		Background(fluidui.Solid(fluidui.ColorMuted))

	content := fluidui.FlexColumn(
		fluidui.FlexRow(
			fluidui.Text("All books").FontSize(24).Weight(600),
			fluidui.Button("Add book"),
		).Justify(fluidui.SpaceBetween).Align(fluidui.AlignCenter).Gap(12),
		fluidui.FlexRow(
			bookCard("Middlemarch", "George Eliot"),
			bookCard("Kindred", "Octavia E. Butler"),
			bookCard("Stoner", "John Williams"),
			bookCard("Beloved", "Toni Morrison"),
			bookCard("Orlando", "Virginia Woolf"),
		).Wrap().Gap(12),
	).Gap(16).Padding(24).Basis(fluidui.Px(400)).Grow(4)

	return fluidui.ScrollArea(
		fluidui.FlexRow(sidebar, content).Wrap().Fluid().MinHeight(fluidui.Percent(100)),
	).Fill()
}

func main() {
	app := application.New(application.Options{
		Name: "Library",
		Mac:  application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
	})
	app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
		Title: "Library", Width: 900, Height: 560,
		Content: window.Content(library),
	})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
```

- サイドバーは 200 ピクセル、コンテンツは 400 を要求します。ウィンドウが 600 未満になると、`Wrap` によって両者が2行に分かれます。続いて `Grow` によって、それぞれがウィンドウの幅いっぱいに引き伸ばされます。
- 広いウィンドウでは、コンテンツはサイドバーの4倍の割合で拡大します。
- カードも同じように折り返され、1行に3枚、2枚、または1枚並びます。
- `MinHeight(fluidui.Percent(100))` により、ページの高さは少なくともウィンドウの高さになります。

ウィンドウのサイズを変更せずに狭幅レイアウトを確認するには、その画像を撮影します。

```sh
wails3 shot --width 390 --height 800
```

デバイスで実行する方法については、[スマートフォンとタブレット](/experimental/fluidui/mobile/)を参照してください。

次へ：[状態とバインディング](/experimental/fluidui/state/)。
