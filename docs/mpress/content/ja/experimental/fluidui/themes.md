---
title: "テーマとスキン"
description: "スキン、独自のテーマ、ライトとダーク、モーションを使って、アプリケーションの外観を変更します。"
slug: "experimental/fluidui/themes"
sourcePath: "experimental/fluidui/themes.md"
---

ウィジェットのセットは1つだけです。スキンはその外観と動きを変えますが、動作を変えることはありません。また、各スキンにはライトテーマとダークテーマがあります。ウィンドウはシステムの外観設定に従い、開いている間に設定が変わった場合も追従します。macOSではタイトルバーも一致します。Linuxでは、外観を通知するデスクトップポータルが必要ですが、各デスクトップ環境には用意されています。ビューの`theme`で`"mode": "light"`または`"dark"`を指定すると、どちらかに固定できます。新しいビューでは`"system"`を指定します。

## 組み込みスキン

組み込みの外観は2つあります。デフォルトの`borealis`と`australis`です。`window.Content`にオプションを追加し、`github.com/wailsapp/wails/v3/pkg/fluidui/skins`をインポートして、もう一方を試してみましょう。

```go
Content: window.Content(notes, window.Skin(skins.Australis)),
```

## 独自のテーマを作る

独自のテーマを作るには、変更内容を記述して`window.Theme`を使用します。メモアプリの`main`を次の内容に置き換えます。

<!-- compile: theme -->
```go
func main() {
	brand, err := skins.ParseTheme("brand", []byte(`{
		"extends": "australis",
		"tokens": { "primary": "#6d28d9", "ring": "{primary}", "radius": "14px" },
		"dark": { "primary": "#a78bfa" },
		"metrics": { "buttonHeight": 40 }
	}`))
	if err != nil {
		log.Fatal(err)
	}
	app := application.New(application.Options{
		Name: "Notes",
		Mac:  application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
	})
	app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
		Title: "Notes", Width: 900, Height: 600,
		Content: window.Content(notes, window.Theme(brand)),
	})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
```

@image{light="/assets/fluidui/themed-light.webp" dark="/assets/fluidui/themed-dark.webp" alt="独自のテーマを適用したメモアプリ：紫色のボタン、より丸みのある角、高さのあるコントロール" expand}

### テーマが適用される仕組み

外観はウィンドウではなくコンテンツに属するため、`window.Content`のオプションです。そのため、2つのウィンドウにそれぞれ異なる外観を設定できます。テーマはウィジェットを置き換えるのではなく、同じウィジェットを変更するため、すべてのコントロールに反映されます。トークンのスペルを間違えると、使用可能な名前とともにエラーが報告されます。これは[JSONビュー](/experimental/constructor/components-themes/#make-your-own-theme)のテーマファイルと同じ形式なので、埋め込むファイルに保存することもできます。

## テキストの太さ

テキストはすべてのプラットフォームで同じように描画されます。これは、macOS上のブラウザーで`-webkit-font-smoothing: antialiased`を指定した場合の描画であり、VS Codeや多くのWebアプリでも使われている設定です。macOS独自のフォントスムージングによる、より太いストロークを使用するには、`window.FontSmoothing`を追加します。これはネイティブMacアプリ、Safari、Chromeのデフォルトです。

```go
Content: window.Content(notes, window.FontSmoothing(fluidui.FontSmoothingMacOS)),
```

macOSと同様に、暗い背景上の細いテキストが最も太くなり、小さいテキストより大きいテキストのほうがわずかに太くなります。変わるのはストロークの太さだけです。フォント、サイズ、各グリフの位置は変わらないため、レイアウトは動きません。これは、同梱のInterフォントをmacOSで描画した結果に合わせて調整されています。ウィンドウは開くときに、この設定を一度だけ読み取ります。

## 動きを付ける

アニメーションは、すべてのスキンのあらゆる要素に組み込まれているため、設定は不要です。全体を確認する最も手早い方法は、説明を読みながらコピーもできるツアーです。これは1つの`main.go`です。

```sh
wails3 init -n tour -t fluid-motion
```

### 完全なサンプル

このサンプルでは、97プリセット、開始と終了、コンポーネントのトランジションとシェーダー、モーフィング、テキスト、パーティクル、ガラス効果を扱います。以下は完全なプログラムです。タイルはプリセットを使って現れ、ポインターを重ねると浮き上がります。ボタンを使うと、終了時の動きで非表示にしたり、別のサイズへモーフィングしたりできます。

<!-- compile: motion -->
```go
package main

import (
	"image/color"
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/animations"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

func content() fluidui.Element {
	shown, look := fluidui.NewProperty(true), fluidui.NewProperty("small")
	spec := &fluidui.MotionSpec{
		Initial:    animations.NewProps().WithOpacity(0).WithY(24),
		Animate:    animations.NewProps().WithOpacity(1),
		Exit:       animations.NewProps().WithOpacity(0).WithScale(.8),
		WhileHover: animations.NewProps().WithScale(1.04),
		Transition: animations.TweenTransition(.3, animations.EaseOut),
	}
	fill := fluidui.Paint{Color: color.NRGBA{R: 82, G: 104, B: 232, A: 255}}
	return fluidui.FlexColumn(
		fluidui.Card(fluidui.Text("Hello").Weight(600)).ID("tile").
			WithSurface(fluidui.SurfaceStyle{Radius: 14, Fill: fill}).Width(fluidui.Px(200)).
			WithMotion(spec).BindVisible(shown).
			WithMorphStates(fluidui.MorphStates{
				Initial: "small",
				States: map[string]func(*fluidui.ComponentMorph){
					"small": nil,
					"large": func(m *fluidui.ComponentMorph) {
						m.Part("tile").Flex.Width = fluidui.Px(360)
						m.Part("tile").Surface.Radius = 40
					},
				},
			}).BindMorphState(look),
		fluidui.Button("Show or hide").OnClick(func() { shown.Set(!shown.Get()) }),
		fluidui.Button("Morph").Variant(fluidui.Outline).OnClick(func() {
			look.Set(map[string]string{"small": "large", "large": "small"}[look.Get()])
		}),
	).Padding(24).Gap(12)
}

func main() {
	app := application.New(application.Options{
		Name: "Motion",
		Mac:  application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
	})
	app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
		Title: "Motion", Width: 480, Height: 340,
		Content: window.Content(content),
	})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
```

@image{light="/assets/fluidui/motion-light.webp" dark="/assets/fluidui/motion-dark.webp" alt="モーションのサンプル：タイルと、表示または非表示にするボタン、モーフィングするボタン" expand}

### モーションによって変わるもの

モーションが変えるのは描画内容なので、終了時の動きが完了するまで、レイアウトとクリック位置は変わりません。モーフィングではコンポーネント自体が変化し、移動中もそのコントロールは機能し続けます。ウィンドウはシステムの**視差効果を減らす**設定に従います。この設定が有効な場合、すべての要素は直ちに終了位置へ移動します。

`wails3 shot`は、モーションの終了位置を示します。JSONビューでは、[`motion`キー](/experimental/constructor/more/#make-it-move-in-a-view)で同じモーションを指定できます。すべての機能については[モーションガイド](/experimental/fluidui/motion/)で説明しています。また、各プロジェクトの`AGENTS.md`には、エージェント向けの使用方法が記載されています。

次へ：[スクリーンショットとAIエージェント](/experimental/fluidui/agents/)。
