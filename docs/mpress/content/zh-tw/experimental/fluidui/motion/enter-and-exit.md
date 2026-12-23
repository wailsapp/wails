---
title: "預設、進場與退場"
description: "FluidUI 中的具名動畫、進場、退場、懸停與按下效果"
slug: "experimental/fluidui/motion/enter-and-exit"
sourcePath: "experimental/fluidui/motion/enter-and-exit.md"
---

這些功能都使用`MotionSpec`，用來描述單一元素如何移動。它會改變繪製的內容；版面配置、命中測試和無障礙功能仍維持在版面配置放置小工具的位置。此處的每個範例都是會傳回元素的函式，你可以將它放入[設定](/experimental/fluidui/motion/#the-windows-ui)中的`content`。

## 預設

共有97個具名動畫，也就是完整的 Animate.css 4.1.1集合。將其中一個套用至元素，即可在元素進場時播放：

<!-- compile: preset -->
```go
func preset() fluidui.Element {
	return tile("welcome", "Welcome").WithAnimationPreset("fadeInUp")
}
```

若要變更時序，請傳入選項：

<!-- compile: presettiming -->
```go
func presettiming() fluidui.Element {
	return tile("slow", "Slow").WithAnimationPreset("bounceIn", fluidui.AnimationPresetOptions{Duration: 1.5, Delay: .2})
}
```

若要在已顯示於畫面上的項目播放動畫，請使用`UI.Animate`：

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

@image{src="/assets/guides/motion/preset.gif" alt="在畫面上小工具中播放的預設動畫" expand}

`fluidui.AnimationPresetNames()`會列出所有預設，可供選擇器使用；若名稱不是預設，`AddTree`會傳回錯誤。讓項目淡出的預設會讓它維持淡出狀態，結果如預期。

## 進場

若要自訂進場效果，請指定元素的起始狀態。它會以動畫移至版面配置所指定的位置；未指定的屬性會維持靜止狀態：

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

`animations.SpringTransition(animations.SpringGentle())`會以彈簧動畫取代補間動畫。`UI.ReplayMotion`會再次播放進場動畫。

若要讓清單逐列進場，請為每一列設定稍長一些的延遲：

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

## 退場

只有在某個項目等待元素完成退場時，元素才能透過退場動畫離開。有兩種做法。

`UI.RemoveAnimated`會播放退場動畫，然後移除元素。元素會立即停止接受輸入。若父元素設有`WithLayoutGroup`，其餘項目會滑入並填補空隙：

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

@image{src="/assets/guides/motion/exit.gif" alt="一個標籤退場，其他標籤隨即收攏" expand}

`BindVisible`會根據屬性執行相同操作，並保留元素，讓它能透過進場動畫返回。若中途改變決定，動畫會從元素當下的位置反向播放。這通常正是你需要的行為，因為動作可以從任何位置設定屬性：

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

@image{src="/assets/guides/motion/visible.gif" alt="一個圖塊以預設動畫退場，再以彈簧動畫返回" expand}

`Exit`是一組要以動畫呈現至目標值的屬性，而`ExitPreset`則指定退場使用的預設。除非設定`ExitTransition`，否則退場會使用`Transition`，但不採用其中的延遲或重複設定。未設定動態效果的元素會立即隱藏。

元素離開後便不再占用空間，因此版面配置會在退場結束時改變。若這種跳動會顯現出來，請在父元素上設定`WithLayoutGroup`，或使用會保留其位置的[元件轉場](/experimental/fluidui/motion/transitions/)。

## 懸停與按下

套用`WhileHover`、`WhileTap`、`WhileFocus`和`WhileDrag`時，它們會疊加在`Animate`上；若動畫中斷，則會從畫面上當下顯示的狀態開始。它們適用於任何項目，包括一般容器；將游標懸停在卡片內的控制項上，也視為懸停在該卡片上：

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

當小工具捲動至可見範圍內時，會套用`WhileInView`；`InViewThreshold`則指定小工具有多少部分可見才算符合條件。

## 具名變體

變體是具名的屬性集合。將變體繫結至屬性後，元素便會從當下所在位置以動畫移至該變體所指定的狀態：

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

`UI.StaggerMotionVariants`會依序變更多個項目。

## 拖曳

`Drag`會跟隨指標，而`SnapBack`會在放開時返回。位移會維持在`Constraints`範圍內，而`Elastic`允許它拉伸超出這些限制：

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

## 時間軸

若要自行編排多個項目，`animations.Timeline`可依時間點和標籤放置補間動畫，並支援播放、暫停、跳轉和反向播放。它可處理數值並呼叫回呼，因此能驅動任何項目。請從`OnFrame`推進時間軸：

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

## 控制項與版面配置

控制項本身已有動態效果。視窗啟用的面板外觀`MotionTheme`涵蓋懸停與按下效果、分頁與開關中的選取狀態、彈出式項目及版面配置。`UI.Motion`可取代它，而`fluidui.DefaultMotion()`則是可供起步的基礎。`WithLayoutGroup`會在整個子樹中以動畫呈現版面配置變更，而`WithPresence`則控制單一覆疊層開啟與關閉的時序。

面板外觀會變更這些效果的外觀和執行速度，但不會改變其使用方式。

下一篇：[轉場與著色器](/experimental/fluidui/motion/transitions/)。
