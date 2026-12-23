---
title: "モーション"
description: "ネイティブ Go インターフェースをアニメーション化：プリセット、開始と終了、トランジションとシェーダー、モーフィング、テキスト、パーティクル、ガラス効果"
slug: "experimental/fluidui/motion"
sourcePath: "experimental/fluidui/motion/index.md"
---

FluidUI はすべてのウィジェットを GPU で描画するため、画面上のあらゆるものを動かせます。カードを名前付きプリセットで登場させたり、コントロールを動作可能なままパネルをより大きなパネルへモーフィングしたり、リップルや独自のシェーダーでコンポーネントを退出させたりできます。すべて同じウィジェット上で Go だけを使って実現でき、どのスキンでも動作します。ビュー用に別のアニメーションシステムを習得する必要はなく、CSS も不要です。

@image{src="/assets/guides/motion/glass.webp" alt="3D で回転しながら金色から青緑色へ変化するパーティクルの波に重なる、すりガラスのペイン。波が背後を通過すると、ペインによってぼかされる" expand}

@note{type="caution" title="試験的機能"}
FluidUI はオプトイン方式の試験的機能です。このページの手順に進む前に、[有効にしてください](/experimental/fluidui/#turn-it-on)。

@end

## まず動作を確認する

これらすべてを最も手早く確認するには、ツアーを利用します。ツアーは、内容を読んでコピーできる 1 つの `main.go` です。

```sh
wails3 init -n tour -t fluid-motion
cd tour
wails3 dev
```

@image{src="/assets/guides/motion/tour.png" alt="モーションのツアー" expand}

## 必要な機能を選ぶ

| 目的 | 使用する機能 | レイアウト |
| --- | --- | --- |
| 名前付きアニメーションを使う | [プリセット](/experimental/fluidui/motion/enter-and-exit/#presets) | 静止したまま |
| 登場、退出、ホバーや押下への応答を行う | [`MotionSpec`](/experimental/fluidui/motion/enter-and-exit/) | 終了するまで静止したまま |
| ワイプ、アイリス、ディゾルブ、リップル、または独自のシェーダーを使う | [コンポーネントのトランジション](/experimental/fluidui/motion/transitions/) | 位置を維持 |
| サイズ、色、半径を同時に変更する | [モーフ状態](/experimental/fluidui/motion/morphing/) | 一緒に移動 |
| コントロールを別の親へ移動する | [共有要素](/experimental/fluidui/motion/morphing/#shared-elements) | 一緒に移動 |
| 2 つのコントロールを 1 つに変える | [構造モーフ](/experimental/fluidui/motion/morphing/#structural-morphs) | 一緒に移動 |
| 対応する要素を飛ぶように移動させながら画面を切り替える | [シーントランジション](/experimental/fluidui/motion/scenes/) | 新しいページがその位置を占める |
| テキストを 1 文字ずつ動かす | [テキストモーション](/experimental/fluidui/motion/text-and-effects/#text) | 静止したまま |
| パーティクル、ガラス効果、ワイプ、フィルターを使う | [エフェクト](/experimental/fluidui/motion/text-and-effects/) | 静止したまま |
| Go を書かずにこれらの機能を使う | [ビュー内のモーション](/experimental/fluidui/motion/views/) | |

最後の列の違いは重要です。ほとんどのモーションで変わるのは描画内容であり、要素の位置ではありません。登場アニメーション中のウィジェットは、すでにレイアウト上の所定の位置にあり、そこでクリックを受け付けます。モーフではレイアウト自体が変化し、周囲のウィジェットもそれに追従します。

## ウィンドウの UI

宣言的なモーションに必要なのは要素だけです。ID を使ってウィジェットに作用する処理は、ウィンドウの `fluidui.UI` を経由します。ウィンドウが開くと、`window.WithView` からこれを取得できます。

<!-- compile: setup -->
```go
package main

import (
	"image/color"
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

// screen is the window's UI. Use it from OnClick, which runs on the UI thread.
var screen *fluidui.UI

// tile is a coloured box, which the examples in this guide animate.
func tile(id, label string) fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Width: fluidui.Px(180), Height: fluidui.Px(96), Padding: fluidui.AllEdges(14), NoShrink: true},
		fluidui.Text(label).ID(id+"-label").Weight(600),
	).ID(id).WithSurface(fluidui.SurfaceStyle{Radius: 14, Fill: fluidui.Paint{Color: color.NRGBA{R: 82, G: 104, B: 232, A: 255}}})
}

func content() fluidui.Element {
	return fluidui.FlexColumn(tile("first", "Hello").WithAnimationPreset("fadeInUp")).Padding(24)
}

func main() {
	app := application.New(application.Options{
		Name: "Motion",
		Mac:  application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
	})
	app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
		Title: "Motion", Width: 640, Height: 400,
		Content: window.Content(content, window.WithView(func(v *window.View) { screen = v.UI })),
	})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
```

`Do` からのアクションは UI スレッド外で実行されるため、`screen.Post(func() { ... })` を介してこれらの呼び出しに到達します。`fluidui.Property` の設定はどこからでも安全に行えます。そのため、アクションから何かを開始する場合は通常、`BindVisible` と `BindMorphState` を使う方が簡単です。

## 視差効果を減らす

システム設定で **視差効果を減らす**を有効にしているユーザーに、アプリケーションごとの設定を求めるべきではありません。ウィンドウは開くときにその設定を読み取り、設定が変更された場合も追従して、`UI.ReducedMotion` に反映します。独自の設定画面で選択肢を提供するには、このフィールドを直接設定してください。システム設定が次に変更されると、直接設定した値は置き換えられます。

視差効果を減らす設定が有効な場合、何も動きませんが、すべての要素は本来の終了位置に到達します。

| 機能 | 視差効果を減らす場合 |
| --- | --- |
| プリセットと `MotionSpec` 登場アニメーション | 即座に終了状態になる。ループアニメーションは静止する |
| `RemoveAnimated` | 即座に削除する |
| 退出を伴う `BindVisible` | 即座に非表示にする |
| コンポーネントのトランジション | 即座に表示または非表示にする |
| `MorphComponent`、モーフ状態、共有要素、構造モーフ | 即座に移動先の状態になる |
| シーントランジション | 即座に新しいページになる |
| テキストモーション | 通常のテキスト |
| コントロールのトランジション、タブインジケーター、ポップアップ | 即座に切り替わる |
| `OnFrame` | 呼び出されなくなるため、クロックが停止し、ウィンドウがスリープする |
| `MotionSpec.Drag` を使ったドラッグ | ユーザー自身が動かしているため、引き続き動作する |

クロックを読み取る描画関数では、視差効果を減らす設定を関数自身で確認する必要があります。`OnFrame` はこの処理を自動的に行います。`Widget.OnStep` を使用する場合は、カスタム要素が `CustomElementContext.ReducedMotion` で行うのと同様に、`UI.ReducedMotion` を確認してください。

## 動作を確認する

`wails3 shot` は視差効果を減らす設定を有効にして描画するため、動きそのものではなく、モーションの終了位置が表示されます。モーションを確認するには、アドレスを指定してアプリケーションを実行し、記録します。

```sh
WAILS_FLUIDUI_MCP=127.0.0.1:8765 wails3 dev
```

`start_video` ツールと `stop_video` ツールは、描画されたフレームをそのまま記録し、`input` はボタンを押します。最初に `show_input` を有効にすると、実行された操作も記録に表示されます。具体的には、`move` イベントの指示どおりに動くポインター（`duration_ms` を使うと滑らかに移動します）、その下にあるアプリケーション独自のホバー状態と押下状態、クリックごとのリング、入力されたキーです。このガイドの画像は、実際の GPU 上で `v3/internal/fluidui/scripts/motion-gifs.py` を使って、この方法で作成されました。

## 次のステップ

- [プリセット、登場、退出](/experimental/fluidui/motion/enter-and-exit/)
- [トランジションとシェーダー](/experimental/fluidui/motion/transitions/)
- [状態間のモーフィング](/experimental/fluidui/motion/morphing/)
- [画面間の移動](/experimental/fluidui/motion/scenes/)
- [テキストモーション、パーティクル、ガラス効果](/experimental/fluidui/motion/text-and-effects/)
- [ビュー内のモーション](/experimental/fluidui/motion/views/)
