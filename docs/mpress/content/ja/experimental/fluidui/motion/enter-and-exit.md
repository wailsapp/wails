---
title: "プリセット、エントランス、エグジット"
description: "FluidUI の名前付きアニメーション、エントランス、エグジット、ホバー、プレス"
slug: "experimental/fluidui/motion/enter-and-exit"
sourcePath: "experimental/fluidui/motion/enter-and-exit.md"
---

これらはすべて、1 つの要素をどのように動かすかを指定する `MotionSpec` を使用します。変化するのは描画内容です。レイアウト、ヒットテスト、アクセシビリティ上の位置は、レイアウトによってウィジェットが配置された場所のままです。ここに示す各例は要素を返す関数であり、[セットアップ](/experimental/fluidui/motion/#the-windows-ui)の `content` に配置できます。

## プリセット

名前付きアニメーションは 97 個あり、Animate.css の 4.1.1 セットをすべて収録しています。要素に 1 つ指定すると、その要素が現れるときに再生されます。

<!-- compile: preset -->
```go
func preset() fluidui.Element {
	return tile("welcome", "Welcome").WithAnimationPreset("fadeInUp")
}
```

タイミングを変更するには、オプションを渡します。

<!-- compile: presettiming -->
```go
func presettiming() fluidui.Element {
	return tile("slow", "Slow").WithAnimationPreset("bounceIn", fluidui.AnimationPresetOptions{Duration: 1.5, Delay: .2})
}
```

すでに画面上にあるものにアニメーションを再生するには、`UI.Animate` を使用します。

<!-- compile: animate -->
```go
func animate() fluidui.Element {
	return fluidui.FlexColumn(
		tile("target", "Press the button"),
		fluidui.Button("Shake").OnClick(func() {
			if spec, ok := fluidui.AnimationPreset("rubberBand"); ok {
				screen.Animate("target", spec)
			}
		}),
	).Gap(12)
}
```

@image{src="/assets/guides/motion/preset.gif" alt="画面上のウィジェットで再生されるプリセット" expand}

`fluidui.AnimationPresetNames()` はピッカー用にすべてのプリセットを列挙します。プリセットではない名前を指定すると、`AddTree` からエラーが返されます。フェードアウトするプリセットを使用すると、想定どおり、その要素はフェードアウトした状態のままになります。

## エントランス

独自のエントランスを作成するには、要素の開始状態を指定します。要素はレイアウトによって配置された位置までアニメーションし、省略したプロパティは静止状態のままです。

<!-- compile: enter -->
```go
func enter() fluidui.Element {
	return tile("card", "Hello").WithMotion(&fluidui.MotionSpec{
		Initial:    animations.NewProps().WithOpacity(0).WithY(24),
		Animate:    animations.NewProps().WithOpacity(1),
		Transition: animations.TweenTransition(.35, animations.EaseOut),
	})
}
```

`animations.SpringTransition(animations.SpringGentle())` は、トゥイーンの代わりにスプリングを使用します。`UI.ReplayMotion` はエントランスを再度再生します。

各行の遅延を少しずつ増やすと、リストを 1 行ずつ表示できます。

<!-- compile: stagger -->
```go
func stagger() fluidui.Element {
	rows := fluidui.FlexColumn().Gap(8)
	for i, name := range []string{"One", "Two", "Three"} {
		rows = rows.WithChildren(fluidui.Text(name).ID("row-"+name).WithMotion(&fluidui.MotionSpec{
			Initial:    animations.NewProps().WithOpacity(0).WithX(-16),
			Animate:    animations.NewProps().WithOpacity(1),
			Transition: animations.TweenTransition(.3, animations.EaseOut),
			Delay:      float64(i) * .06,
		}))
	}
	return rows
}
```

## エグジット

エグジットによって要素を退出させるには、何かがその完了を待つ必要があります。その方法は 2 つあります。

`UI.RemoveAnimated` はエグジットを再生してから要素を削除します。要素は直ちに入力を受け付けなくなります。親に `WithLayoutGroup` を指定すると、残った要素がスライドして隙間を埋めます。

<!-- compile: remove -->
```go
func remove() fluidui.Element {
	chip := func(id string) fluidui.Element {
		return tile(id, id).WithMotion(&fluidui.MotionSpec{
			Initial:    animations.NewProps().WithOpacity(0).WithY(24),
			Animate:    animations.NewProps().WithOpacity(1),
			Exit:       animations.NewProps().WithOpacity(0).WithScale(.6),
			Transition: animations.TweenTransition(.35, animations.EaseOut),
		})
	}
	return fluidui.FlexColumn(
		fluidui.FlexRow(chip("a"), chip("b")).ID("chips").Gap(8).
			WithLayoutGroup(fluidui.Transition{Duration: .25, Easing: fluidui.EaseInOut}),
		fluidui.Button("Remove").OnClick(func() { screen.RemoveAnimated("b") }),
		fluidui.Button("Add").OnClick(func() { screen.AddChildTree("chips", chip("c")) }),
	).Gap(12)
}
```

@image{src="/assets/guides/motion/exit.gif" alt="チップが退出し、ほかのチップが隙間を詰める様子" expand}

`BindVisible` はプロパティを介して同じ処理を行い、要素を保持するため、エントランスによって再表示できます。途中で状態を戻すと、要素は現在位置から反対方向へ動きます。通常はこちらが適しています。アクションはどこからでもプロパティを設定できるためです。

<!-- compile: visible -->
```go
func visible() fluidui.Element {
	shown := fluidui.NewProperty(true)
	spec := (&fluidui.MotionSpec{
		Initial:    animations.NewProps().WithOpacity(0).WithX(-60),
		Animate:    animations.NewProps().WithOpacity(1),
		Transition: animations.SpringTransition(animations.SpringGentle()),
	}).ExitPreset("fadeOutDown", fluidui.AnimationPresetOptions{Duration: .4})
	return fluidui.FlexColumn(
		tile("panel", "Now you see me").WithMotion(spec).BindVisible(shown),
		fluidui.Button("Toggle").OnClick(func() { shown.Set(!shown.Get()) }),
	).Gap(12)
}
```

@image{src="/assets/guides/motion/visible.gif" alt="プリセットで退出し、スプリングで戻るタイル" expand}

`Exit` はアニメーション先となるプロパティのセットで、`ExitPreset` は退出に使用するプリセットの名前です。`ExitTransition` を設定しない限り、エグジットでは `Transition` が使用されますが、その遅延と繰り返しは使用されません。モーションがない要素は直ちに非表示になります。

退出後の要素は領域を占有しないため、エグジットの終了時にレイアウトが変化します。その変化が目立つ場合は、親に `WithLayoutGroup` を指定するか、位置を保持する [コンポーネントトランジション](/experimental/fluidui/motion/transitions/)を使用します。

## ホバーとプレス

`WhileHover`、`WhileTap`、`WhileFocus`、`WhileDrag` は、適用中は `Animate` に重ねて適用され、中断後のアニメーションは画面に表示されている状態から始まります。これらは通常のコンテナを含むあらゆる要素で機能します。また、カード内のコントロールにホバーした場合も、カードへのホバーとして扱われます。

<!-- compile: hover -->
```go
func hover() fluidui.Element {
	return tile("press", "Hover or press").WithMotion(&fluidui.MotionSpec{
		Animate:    animations.NewProps().WithScale(1),
		WhileHover: animations.NewProps().WithScale(1.08),
		WhileTap:   animations.NewProps().WithScale(.94),
		Transition: animations.TweenTransition(.14, animations.EaseOut),
	})
}
```

`WhileInView` はウィジェットがスクロールによって表示領域に入っている間に適用され、`InViewThreshold` は表示されたと見なす割合を指定します。

## 名前付きバリアント

バリアントは、名前付きのプロパティセットです。バリアントをプロパティにバインドすると、要素は現在の位置や状態からそのバリアントへアニメーションします。

<!-- compile: variants -->
```go
func variants() fluidui.Element {
	mood := fluidui.NewProperty("")
	return fluidui.FlexColumn(
		tile("mood", "Mood").WithMotion(&fluidui.MotionSpec{
			Animate: animations.NewProps(),
			Variants: animations.Variants{
				"lifted": animations.NewProps().WithY(-8).WithScale(1.04),
				"faded":  animations.NewProps().WithOpacity(.4),
			},
			Transition: animations.TweenTransition(.25, animations.EaseOut),
		}).BindMotionVariant(mood),
		fluidui.Button("Lift").OnClick(func() { mood.Set("lifted") }),
		fluidui.Button("Fade").OnClick(func() { mood.Set("faded") }),
		fluidui.Button("Reset").OnClick(func() { mood.Set("") }),
	).Gap(8)
}
```

`UI.StaggerMotionVariants` は複数の値を一度に、順番に変更します。

## ドラッグ

`Drag` はポインターに追従し、`SnapBack` はリリース時に元へ戻します。オフセットは `Constraints` の範囲内に収まり、`Elastic` を使用するとその範囲を超えて引き伸ばせます。

<!-- compile: drag -->
```go
func drag() fluidui.Element {
	return tile("handle", "Drag me").WithMotion(&fluidui.MotionSpec{
		Animate:   animations.NewProps(),
		WhileDrag: animations.NewProps().WithScale(1.04),
		Drag: &fluidui.DragMotion{
			SnapBack: true, Elastic: .3,
			Constraints: &fluidui.DragConstraints{Left: -80, Right: 80, Top: -30, Bottom: 30},
			Transition:  animations.SpringTransition(animations.SpringGentle()),
		},
	})
}
```

## タイムライン

複数の動きを独自に組み合わせるには、`animations.Timeline` を使用します。これはトゥイーンを時刻とラベルに配置し、再生、一時停止、シーク、逆再生を行えます。値を扱い、コールバックも呼び出すため、あらゆるものを駆動できます。`OnFrame` から進行させます。

<!-- compile: timeline -->
```go
func timeline() fluidui.Element {
	var x float64
	line := animations.NewTimeline()
	line.FromTo(0, func(p animations.Props) { x = p.Resolved().X },
		animations.NewProps().WithX(0), animations.NewProps().WithX(200),
		animations.TweenVars{Duration: 1.5, Ease: animations.CubicOut})
	line.Play()
	last := 0.0
	return fluidui.NewCustom(func(r *fluidui.Renderer, b fluidui.Rect) {
		r.Fill(fluidui.Rect{X: b.X + x, Y: b.Y, W: 40, H: 40}, 8, r.Theme.Primary)
	}).WithHeight(fluidui.Px(40)).OnFrame(func(seconds float64) bool {
		step := min(seconds-last, .05) // (it does not run while hidden, so this can be a long time)
		last = seconds
		return line.Advance(step)
	})
}
```

## コントロールとレイアウト

コントロールには、あらかじめ動きが設定されています。ウィンドウによって有効になるスキンの `MotionTheme` は、ホバーとプレス、タブとスイッチの選択、ポップアップ、レイアウトを対象とします。`UI.Motion` はこれを置き換え、`fluidui.DefaultMotion()` はその出発点として使用できます。`WithLayoutGroup` はサブツリー全体のレイアウト変更をアニメーションし、`WithPresence` は 1 つのオーバーレイが開閉するタイミングを制御します。

スキンによって変わるのは、これらの外観と動作速度であり、使い方ではありません。

次へ：[トランジションとシェーダー](/experimental/fluidui/motion/transitions/)。
