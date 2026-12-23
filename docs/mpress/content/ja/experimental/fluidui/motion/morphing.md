---
title: "状態間のモーフィング"
description: "FluidUI コンポーネントのサイズ、色、形状を変更し、コントロールを親間で移動し、別のコントロールへ変化させる"
slug: "experimental/fluidui/motion/morphing"
sourcePath: "experimental/fluidui/motion/morphing.md"
---

モーフはコンポーネント自体を変化させます。レイアウト、半径、色、境界線、影、不透明度がすべて連動して変化し、周囲の要素もそれに追従します。その間もコンポーネントは常に動作し続けます。フィールドではテキストとキャレットが保持され、ボタンは移動中も機能します。中断された場合は、その時点で画面に表示されている状態から開始します。

## モーフ状態

コンポーネントが取り得る外観に名前を付け、表示する外観をバインドします。状態には、構築したコンポーネントとの差分を指定します。そのため、`nil` がその外観になります。

<!-- compile: states -->
```go
func states() fluidui.Element {
	look := fluidui.NewProperty("small")
	return fluidui.FlexColumn(
		tile("morphing", "Morph me").WithMorphStates(fluidui.MorphStates{
			Initial: "small",
			Timing:  fluidui.Transition{Duration: .5, Easing: fluidui.EaseInOut},
			States: map[string]func(*fluidui.ComponentMorph){
				"small": nil,
				"large": func(m *fluidui.ComponentMorph) {
					part := m.Part("morphing")
					part.Flex.Width, part.Flex.Height = fluidui.Px(400), fluidui.Px(150)
					part.Surface.Radius = 48
					part.Surface.Shadows = fluidui.Elevation(3)
				},
			},
		}).BindMorphState(look),
		fluidui.Button("Large").ID("grow").OnClick(func() { look.Set("large") }),
		fluidui.Button("Small").ID("shrink").OnClick(func() { look.Set("small") }),
	).ID("states-page").Gap(12)
}
```

@image{src="/assets/guides/motion/morph.gif" alt="タイルがより大きなサイズ、半径、色へモーフィングする様子" expand}

`Part` は、ルートまたはその内部にある任意のウィジェットについて、キャプチャ内のエントリを返します。flex スタイルがないウィジェットでは `Flex` が nil になり、サーフェスがないウィジェットでは `Surface` が nil になります。そのため、状態によって色を変えるウィジェットには `WithSurface` を指定してください。`UI.MorphToState` を使うとコードから同じ操作ができ、`OnChange` は各変更を受け取ります。

## 1 回だけモーフする

その場で決定する変更では、コンポーネントをキャプチャし、そのコピーを編集して、そこへモーフします。キャプチャが保持するのはコピーなので、指示するまでは何も動きません。

<!-- compile: once -->
```go
func once() fluidui.Element {
	return fluidui.FlexColumn(
		tile("resize", "Wider"),
		fluidui.Button("Widen").ID("wider").OnClick(func() {
			target, err := screen.CaptureComponentMorph("resize")
			if err != nil {
				return
			}
			target.Part("resize").Flex.Width = fluidui.Px(360)
			screen.MorphComponent("resize", target, fluidui.Transition{Duration: .4, Easing: fluidui.EaseInOut})
		}),
	).ID("once-page").Gap(12)
}
```

`UI.ValidateComponentMorph` は、ファイルから読み込んだものなど、保存済みのキャプチャを何も変更せずに検査します。

## 共有要素

コントロールを別のコンテナへ移動するには、パーツの `Parent` を設定します。値、フォーカス、コールバック、履歴を保持した同じコントロールが、移動中は他のパネルの上を飛ぶように進みます。何もコピーされないため、フィールドの移動中にも入力できます。キャプチャするルートには、両方のコンテナを含める必要があります。

<!-- compile: shared -->
```go
func shared() fluidui.Element {
	panel := func(id string, children ...fluidui.Element) fluidui.Element {
		return fluidui.FlexColumn(children...).ID(id).Width(fluidui.Px(240)).Height(fluidui.Px(120)).Padding(12).Gap(8)
	}
	return fluidui.FlexColumn(
		fluidui.FlexRow(
			panel("left", fluidui.Input().ID("traveller").Placeholder("Type, then move me")),
			panel("right", fluidui.Text("Inspector").ID("right-title").Muted()),
		).ID("shared-root").Gap(12),
		fluidui.Button("Move across").ID("move").OnClick(func() {
			target, err := screen.CaptureComponentMorph("shared-root")
			if err != nil {
				return
			}
			target.Part("traveller").Parent = "right"
			screen.MorphComponent("shared-root", target, fluidui.Transition{Duration: .6, Easing: fluidui.EaseInOut})
		}),
	).ID("shared-page").Gap(12)
}
```

@image{src="/assets/guides/motion/shared.gif" alt="フィールドが一方のパネルから別のパネルへ飛ぶように移動する様子" expand}

## 構造モーフ

`MorphStructure` は、存在するコントロールの構成を変更します。最終的なツリーを渡し、どのコントロールがどのコントロールへ変化するかを指定します。2 つのスライダーの値を平均するのか、合計するのかは利用者にしか分からないため、値をどのように処理するかは `Transfer` で指定します。

<!-- compile: structural -->
```go
func structural() fluidui.Element {
	return fluidui.FlexColumn(
		fluidui.FlexColumn(
			fluidui.Slider().ID("channel-left").Position(20).Fluid(),
			fluidui.Slider().ID("channel-right").Position(80).Fluid(),
		).ID("channels").Gap(12).Width(fluidui.Px(360)),
		fluidui.Button("Combine").ID("combine").OnClick(func() {
			link := fluidui.MorphLink{
				From: []string{"channel-left", "channel-right"}, To: []string{"master"},
				Transfer: func(from, to []fluidui.MorphValue) error {
					to[0].Value = (from[0].Value + from[1].Value) / 2
					return nil
				},
			}
			screen.MorphStructure("channels", fluidui.StructuralMorph{
				Tree:  fluidui.FlexColumn(fluidui.Slider().ID("master").Fluid()).ID("channels").Width(fluidui.Px(360)),
				Links: []fluidui.MorphLink{link},
			}, fluidui.Transition{Duration: .5, Easing: fluidui.EaseInOut})
		}),
	).ID("structural-page").Gap(12)
}
```

@image{src="/assets/guides/motion/structural.gif" alt="2 つのスライダーが 1 つに統合される様子" expand}

何かが動き始める前に変更全体が検査され、失敗した場合は元の状態が維持されます。`Retain` は、変更中もコンポーネントを存続させます。新しいツリーには、その ID を持つプレースホルダーを配置してください。外観に対する `MorphStates` と同様に、`UI.RegisterStructuralStates` と `UI.MorphStructuralState` でもこれらに名前を付けます。

## どれを使うべきか

| 変更する対象 | 使用するもの |
| --- | --- |
| 既知の外観間でコンポーネントの外観を変更する | `WithMorphStates` |
| その場で決定した外観に変更する | `CaptureComponentMorph` と `MorphComponent` |
| コントロールの配置場所 | `Part(id).Parent` |
| 存在するコントロールの構成 | `MorphStructure` |

視差効果を減らす設定が有効な場合、これらはいずれも終了位置へ即座に移動します。

次へ：[画面間の移動](/experimental/fluidui/motion/scenes/)
