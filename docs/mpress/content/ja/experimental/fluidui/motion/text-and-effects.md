---
title: "テキストモーション、パーティクル、ガラス"
description: "FluidUI の文字単位のテキストモーション、ワイプ、フィルター、GPU パーティクルフィールド、リキッドガラス"
slug: "experimental/fluidui/motion/text-and-effects"
sourcePath: "experimental/fluidui/motion/text-and-effects.md"
---

これらは GPU 上で実行されます。`wails3 shot` では動きを抑えて描画するため、アニメーションテキストは通常のテキストとして表示されますが、ガラスは引き続き描画されます。`GlassOptions.ReducedTransparency` が設定されている場合、またはレンダラーが背景を描画できない環境では、ガラスは不透明なサーフェスになります。

## テキスト

`TextMotion`は、ウィジェット自体のテキストを文字、単語、または行ごとに順番に動かします。GPU がキャッシュ済みのグリフを動かすため、鮮明さが保たれ、結合された絵文字や結合文字も分離せず、通常のテキスト以上のコストはかかりません。

<!-- compile: text -->
```go
func text() fluidui.Element {
	return fluidui.Text("Motion, natively.").FontSize(40).Weight(700).WithMotion(&fluidui.MotionSpec{
		Animate: animations.NewProps(),
		Text: &fluidui.TextMotion{
			Split:      animations.SplitGraphemes,
			From:       animations.NewProps().WithOpacity(0).WithY(30).WithRotate(-8),
			To:         animations.NewProps(),
			Transition: animations.TweenTransition(.5, animations.EaseOut),
			Stagger:    .04,
		},
	})
}
```

@image{src="/assets/guides/motion/text.gif" alt="一文字ずつ現れるテキスト" expand}

`animations.SplitWords`と`animations.SplitLines`はより大きな単位を動かし、`Reverse`は末尾から開始し、`UI.ReplayMotion`はもう一度再生します。

## ワイプとフィルター

`MotionSpec`を使うと、ワイプで要素を表示し、ぼかし、明るさ、彩度、コントラスト、グレースケール、セピアをアニメーション化できます。これらはウィジェットとそのすべての子要素に適用されます。

<!-- compile: wipe -->
```go
func wipe() fluidui.Element {
	reveal := func(progress float64) animations.Props {
		return animations.NewProps().WithWipe(animations.Wipe{Shape: animations.WipeCircle, OriginX: .5, OriginY: .5, Progress: progress})
	}
	return fluidui.FlexRow(
		tile("wiped", "Wipe").WithMotion(&fluidui.MotionSpec{
			Initial: reveal(0), Animate: reveal(1),
			Transition: animations.TweenTransition(.7, animations.EaseInOut),
		}),
		tile("filtered", "Filter").WithMotion(&fluidui.MotionSpec{
			Initial:    animations.NewProps().WithBlur(10).WithSaturation(0),
			Animate:    animations.NewProps().WithBlur(0).WithSaturation(1),
			Transition: animations.TweenTransition(.9, animations.EaseOut),
		}),
	).Gap(12)
}
```

@image{src="/assets/guides/motion/wipe.gif" alt="円形ワイプとフィルターのアニメーション" expand}

`WipeRect`は直線状の境界を`Angle`に沿って動かし、`WipeCircle`は原点から広がり、`WipeClock`は円を描くように回転します。

## パーティクル

`Renderer.MotionField`は、`helix`、`orbit`、`wave`、またはロゴを風にはためく旗として表現する`wails`のパーティクルフィールドを描画します。カスタム要素内に描画し、`OnFrame`でクロックを維持します。クロックは、視差効果を減らす設定が有効な場合や、要素が非表示の場合には停止します。

<!-- compile: particles -->
```go
func particles() fluidui.Element {
	var now float64
	return fluidui.NewCustom(func(r *fluidui.Renderer, b fluidui.Rect) {
		r.MotionField(b, fluidui.MotionField{Shape: "helix", Count: 1800, Time: now, Trails: true, Grid: true})
	}).WithHeight(fluidui.Px(320)).OnFrame(func(seconds float64) bool {
		now = seconds
		return true
	})
}
```

@image{src="/assets/guides/motion/particles.gif" alt="軌跡を残しながら回転する、らせん状のパーティクル" expand}

`Time`は20秒ごとにループします。`Spread`と`Twist`はフィールドの形状を調整し、`Rotation`と`Tilt`はカメラを動かします。`Count`は最大4,096で、`wails`の場合は16,384です。

## リキッドガラス

`WithGlass`は、任意のコンテナを、その背後に描画されたものを屈折させるガラス板に変えます。子要素はその上に鮮明に表示されます。

<!-- compile: glass -->
```go
func glass() fluidui.Element {
	var now float64
	return fluidui.FlexRow(
		fluidui.NewCustom(func(r *fluidui.Renderer, b fluidui.Rect) {
			r.MotionField(b, fluidui.MotionField{Shape: "wave", Count: 1200, Time: now, Grid: true})
		}).WithFlex(fluidui.FlexStyle{Position: fluidui.Absolute, Left: fluidui.Px(0), Top: fluidui.Px(0), Right: fluidui.Px(0), Bottom: fluidui.Px(0)}).
			OnFrame(func(seconds float64) bool {
				now = seconds
				return true
			}),
		fluidui.FlexColumn(fluidui.Text("Liquid glass").FontSize(20).Weight(700)).
			Width(fluidui.Px(260)).Height(fluidui.Px(120)).Padding(18).WithGlass(fluidui.GlassOptions{Radius: 22}),
	).Height(fluidui.Px(320)).Padding(32)
}
```

@image{src="/assets/guides/motion/glass.webp" alt="動くフィールドの上に重なるガラス板" expand}

`fluidui.GlassClear`はより透明度の高いバリアントです。`Thickness`、`BevelRadius`、`Saturation`、`Tint`でマテリアルを変更できます。`ReducedTransparency`は不透明なサーフェスを描画し、背景をサポートしないレンダラーも同様に動作します。

次へ：[ビュー内のモーション](/experimental/fluidui/motion/views/)
