---
title: "独自コンポーネント"
description: "要素を返す Go 関数を記述して、FluidUI インターフェースの一部を再利用します。"
slug: "experimental/fluidui/components-in-go"
sourcePath: "experimental/fluidui/components-in-go.md"
---

独自コンポーネントは、`fluidui.Element`を返す Go 関数です。登録するものも、生成するものもありません。

## 要素を返す関数

```go
// statTile is a caption over a large number.
func statTile(caption string, value fluidui.Ref[string]) fluidui.Element {
	return fluidui.Card(
		fluidui.Text(caption).FontSize(12).Muted(),
		fluidui.Text("").BindText(value).FontSize(28).Weight(700),
	).Gap(4).Padding(16).Grow(1).Basis(fluidui.Px(0))
}
```

使用するたびに異なるのはパラメーターです。`caption`は固定テキストです。`value`は`fluidui.Ref`であり、`fluidui.Property`もそうなので、値が変わると数値にも反映されます。`Grow(1).Basis(fluidui.Px(0))`により、行内のタイルが[同じ幅](/experimental/fluidui/layout/#growing-and-shrinking)になります。

この関数は通常の要素を返すため、呼び出し側は`statTile("Visits", visits).Width(fluidui.Px(200))`のようにメソッドチェーンを続けられます。パラメーターが多い場合は、代わりに構造体を受け取ります。

必要になるたびに関数を呼び出してください。1 つの`Element`はウィンドウ内に一度しか配置できないため、変数に保持して二度使用しないでください。

## 状態

プロパティを作成する場所によって、それを共有する範囲が決まります。

- 上記の`value`のように**外部から渡す**場合、その所有者は呼び出し側であり、呼び出し側が値を読み取ったり変更したりできます。コンポーネントの外部で値を扱う必要がある場合に使用します。
- 関数の**内部で作成する**場合、呼び出しごとに独自のプロパティが作成され、ほかからはアクセスできません。コンポーネントだけが扱う状態に使用します。

```go
// tally counts presses. Each tally has a count of its own.
func tally(label string) fluidui.Element {
	count := fluidui.NewProperty(0)
	shown := fluidui.Computed(count, func(n int) string {
		return fmt.Sprintf("%s: %d", label, n)
	})
	return fluidui.Button("").BindText(shown).Variant(fluidui.Outline).OnClick(func() {
		count.Set(count.Get() + 1)
	})
}
```

ウィンドウのコンテンツ関数は一度だけ実行されるため、カウントが変化しても`tally`が再度呼び出されることはなく、カウントもリセットされません。

## プログラム全体

1 つのタイルを 3 回使用し、2 つのカウンターを配置した例です。

<!-- compile: components -->
```go
package main

import (
	"fmt"
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

// statTile is a caption over a large number.
func statTile(caption string, value fluidui.Ref[string]) fluidui.Element {
	return fluidui.Card(
		fluidui.Text(caption).FontSize(12).Muted(),
		fluidui.Text("").BindText(value).FontSize(28).Weight(700),
	).Gap(4).Padding(16).Grow(1).Basis(fluidui.Px(0))
}

// tally counts presses. Each tally has a count of its own.
func tally(label string) fluidui.Element {
	count := fluidui.NewProperty(0)
	shown := fluidui.Computed(count, func(n int) string {
		return fmt.Sprintf("%s: %d", label, n)
	})
	return fluidui.Button("").BindText(shown).Variant(fluidui.Outline).OnClick(func() {
		count.Set(count.Get() + 1)
	})
}

func main() {
	visits := fluidui.NewProperty("1,204")
	signups := fluidui.NewProperty("87")
	revenue := fluidui.NewProperty("£3,420")

	dashboard := func() fluidui.Element {
		return fluidui.FlexColumn(
			fluidui.FlexRow(
				statTile("Visits", visits),
				statTile("Sign-ups", signups),
				statTile("Revenue", revenue),
			).Gap(12),
			fluidui.FlexRow(tally("Coffee"), tally("Tea")).Gap(8),
			fluidui.Button("Refresh").OnClick(func() {
				visits.Set("1,311")
				signups.Set("92")
				revenue.Set("£3,610")
			}),
		).Padding(24).Gap(16)
	}

	app := application.New(application.Options{
		Name: "Dashboard",
		Mac:  application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
	})
	app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
		Title: "Dashboard", Width: 600, Height: 280,
		Content: window.Content(dashboard),
	})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
```

## コンポーネント内の ID

コンポーネント自体に ID は必要ないため、何度でも使用できます。ウィンドウは各ウィジェットを配置場所によって識別します。

ウィジェットに ID を付けるのは、コード、AI エージェント、テスト、または`Trigger`、`CloseTarget`、`For`を介した別の要素から、そのウィジェットを見つける必要がある場合だけです。ID はウィンドウ内で一意であるため、二度呼び出す関数の内部に固定 ID を記述しないでください。ID はパラメーターとして受け取ります。

```go
// setting is a switch with a caption. Pressing the caption flips the switch.
func setting(id, label string, on fluidui.Ref[bool]) fluidui.Element {
	return fluidui.FlexRow(
		fluidui.Switch().ID(id).BindChecked(on),
		fluidui.NewLabel(label).For(id),
	).Gap(8).Align(fluidui.AlignCenter)
}
```

コンポーネント全体に名前を付けるには、関数が返す要素に対して`ID`を呼び出します。

## 後からウィジェットを制御する

テーブルやトースターなど、データを保持する一部のウィジェットにはコントローラーがあります。`Into`はコントローラーを変数に格納し、それを使用するものを返せるようにします。

```go
// notices returns a place for toasts, and a function that shows one.
func notices() (fluidui.Element, func()) {
	var toasts *fluidui.Toaster
	element := fluidui.NewToaster(fluidui.ToasterOptions{}).Into(&toasts)
	return element, func() { toasts.Add(fluidui.ToastOptions{Title: "Saved"}) }
}
```

要素をツリーに配置し、UI スレッド上で実行される`OnClick`などのハンドラーから関数を呼び出します。コントローラーを持たないウィジェットで`Into`を呼び出すと panic が発生します。

## 独自に描画する

ほとんどのコンポーネントは、ほかのウィジェットを組み合わせて構築します。どのウィジェットも描画しない形状が必要な場合、`fluidui.NewCustom`にその形状を描画する関数を渡します。

```go
// meter is a bar filled to share, from 0 to 1.
func meter(share float64) fluidui.Element {
	return fluidui.NewCustom(func(r *fluidui.Renderer, b fluidui.Rect) {
		r.Fill(b, 4, r.Theme.Muted)
		r.Fill(fluidui.Rect{X: b.X, Y: b.Y, W: b.W * share, H: b.H}, 4, r.Theme.Primary)
	}).Height(fluidui.Px(8))
}
```

`b`はレイアウトによって要素に割り当てられた領域なので、`b.X`と`b.Y`を基準に描画します。カスタム要素は固有のサイズを持たないため、サイズを指定してください。色を`r.Theme`から取得すると、ライトモードとダークモードに追従します。`Renderer`は公開されていますが、[まだ安定していません](/experimental/fluidui/what-to-expect/)。そのため、描画コードの変更が必要になることを想定してください。

## 高度な拡張ポイント

以下の 3 つは、上記では対応できない場合のために公開されています。描画を行うものは、変更される可能性がある`Renderer`を使用します。

**カスタム要素。** `fluidui.NewCustomElement`は、`Measure`、`Layout`、`Paint`の各メソッドを持つ独自の型を受け取るため、要素自身が必要なサイズを要求できます。また、オプションのインターフェースを実装して、ポインター入力やキーボード入力の受け取り、時間経過に伴う更新、削除時の通知に対応することもできます。要素ごとに、その型の値を 1 つ作成してください。フォーカスを受け取る要素は、`CustomElementOptions`を介してスクリーンリーダー向けの説明も提供する必要があります。`go doc github.com/wailsapp/wails/v3/pkg/fluidui CustomElement`を参照してください。

**埋め込みサーフェス。** `fluidui.NewEmbeddedSurface`は、FluidUI レイアウト内で別のレンダラーをホストします。描画、およびポインター、ホイール、キーボード、テキストの各入力を受け取るためのコールバックを指定すると、FluidUI が配置、クリッピング、フォーカスを処理します。コールバックは UI スレッド上で実行されます。

**システム Web ビュー。** `fluidui.NewSystemWebView`は、オペレーティングシステムのブラウザーをレイアウト内に配置し、`URL`または`HTML`のいずれか一方を表示します。両方を表示することはできません。JavaScript は明示的に有効にしない限り無効であり、ページからサービスやファイルには一切アクセスできません。ほかのウィジェットとは別に描画されるため、ガラス効果やフィルター効果は適用されません。また、回転、半透明化、フィルター処理の間は非表示になります。現時点ではスマートフォンに表示されません。

次へ：[ウィンドウ](/experimental/fluidui/windows/)。
