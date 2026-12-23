---
title: "トランジションとシェーダー"
description: "あらゆる FluidUI コンポーネントで使えるフェード、ワイプ、アイリス、ディゾルブ、リップル、カスタム GPU シェーダー"
slug: "experimental/fluidui/motion/transitions"
sourcePath: "experimental/fluidui/motion/transitions.md"
---

コンポーネントのトランジションは、サブツリー全体のピクセルに作用します。`MotionSpec`とは異なり、非表示の間もレイアウト内の位置を維持するため、周囲の要素は移動せず、ウィジェット、その入力内容、取り消し履歴もすべて保持されます。非表示になるにつれて非アクティブになり、入力を受け付けなくなってアクセシビリティツリーから外れます。

## トランジションを追加する

要素にトランジションを指定し、その表示状態を制御する値をバインドします。

<!-- compile: transition -->
```go
func transition() fluidui.Element {
	shown := fluidui.NewProperty(true)
	return fluidui.FlexColumn(
		tile("details", "Details").WithComponentTransition(fluidui.ComponentTransitionSpec{
			Effect: fluidui.TransitionIris,
			Timing: fluidui.Transition{Duration: .6, Easing: fluidui.EaseInOut},
		}).BindVisible(shown),
		fluidui.Button("Toggle").OnClick(func() { shown.Set(!shown.Get()) }),
	).Gap(12)
}
```

@image{src="/assets/guides/motion/iris.gif" alt="タイル上で閉じるアイリス" expand}

## エフェクト

| エフェクト | 動作 | パラメーター |
| --- | --- | --- |
| `TransitionFade` | フェードする | |
| `TransitionSlide` | フェードしながらスライドする | ピクセル単位の`Distance`、度単位の`Angle` |
| `TransitionScale` | フェードしながら拡大縮小する | 開始時のサイズを表す`Scale` |
| `TransitionBlur` | フェードしながらぼかす | 64ピクセルを上限とする`Blur` |
| `TransitionWipe` | 直線の境界が横切る | `Angle`, `Softness` |
| `TransitionIris` | 円が中心に向かって閉じる | `Softness` |
| `TransitionDissolve` | ピクセル状に散らばる | `Distance`（強度。ゼロの場合は20）、`Softness` |
| `TransitionPixelate` | ブロックが拡大する | `Distance`（強度。ゼロの場合は20）、`Softness` |
| `TransitionRipple` | 外側へ波紋が広がる | `Distance`（強度。ゼロの場合は20）、`Softness` |
| `TransitionNone` | 即時に切り替わる | |
| `TransitionCustom` | 独自のシェーダー | 下記を参照 |

@image{src="/assets/guides/motion/effects.gif" alt="ディゾルブ、ピクセル化、リップル" expand}

パラメーターがゼロの場合は、適切なデフォルト値が使用されます。`Timing`にはトゥイーンまたは`Spring`を指定でき、途中で割り込まれると、その時点の進行位置から反転します。

`UI.ConfigureComponentTransition`は、動作中のコンポーネントのエフェクトを変更します。`BindVisible`が呼び出すのは`UI.SetComponentVisible`です。`UI.ReplayComponentTransition`は再び表示するアニメーションを再生し、`UI.ClearComponentTransition`は非表示にします。

## 独自のシェーダーを作成する

カスタムエフェクトは、Ebitengine のシェーディング言語である Kage で記述する関数です。プラットフォームに応じて Metal、HLSL、または GLSL にコンパイルされ、各ピクセルに対して GPU 上で実行されます。

<!-- compile: shader -->
```go
const wave = `func Transition(uv vec2, progress float, params vec4, color vec4) vec4 {
	edge := uv.x + sin(uv.y*12.0)*params.x
	return color * (1.0 - smoothstep(progress-0.08, progress+0.08, edge))
}`

func shader() fluidui.Element {
	shown := fluidui.NewProperty(true)
	return fluidui.FlexColumn(
		tile("waved", "Wave").WithComponentTransition(fluidui.ComponentTransitionSpec{
			Effect: fluidui.TransitionCustom,
			Timing: fluidui.Transition{Duration: .7, Easing: fluidui.EaseInOut},
			Shader: &fluidui.TransitionShader{Name: "Wave", Source: wave, Parameters: [4]float32{.06}},
		}).BindVisible(shown),
		fluidui.Button("Toggle").OnClick(func() { shown.Set(!shown.Get()) }),
	).Gap(12)
}
```

@image{src="/assets/guides/motion/shader.gif" alt="カスタムシェーダーでタイルをワイプする様子" expand}

コンポーネント全体にわたって、`uv`は0から1まで変化し、`progress`は非表示時の0から表示時の1まで変化します。`color`は、その位置におけるコンポーネントの乗算済みカラーです。戻り値も乗算済みでなければなりません。`params`には4つの`Parameters`が保持され、これらは何もコンパイルせずに変更できます。

シェーダーは初回使用時にコンパイルされます。コンパイルには少し時間がかかることがあるため、長いシェーダーの初回再生では数フレームがスキップされる場合があります。ウィンドウの描画開始後は、`ConfigureComponentTransition` がシェーダーを即座にコンパイルし、コンパイルエラーが発生しても現在適用中のエフェクトを変更せずにエラーを返します。早めにエラーを確認したい場合は、ボタンから呼び出してください。ウィンドウが開いている途中で設定されたシェーダーは最初のフレームで検証され、シェーダーに失敗したウィジェットはフェードにフォールバックします。ソースの上限は 64 KiB で、同時に保持されるコンパイル済みシェーダーは最大 32 個です。

シェーダーが移動するのはピクセルだけで、それ以外には影響しません。クリックはレイアウトで定められた位置に作用します。`wails3 shot` はモーションを抑えて描画するため、トランジション終了時のコンポーネントを表示します。

シェーダーは Go からのみ使用できます。ビューファイルでは組み込みエフェクトを名前で指定できますが、シェーダーを指定する構文はありません。[ビューでのモーション](/experimental/fluidui/motion/views/)を参照してください。

次へ：[状態間のモーフィング](/experimental/fluidui/motion/morphing/)
