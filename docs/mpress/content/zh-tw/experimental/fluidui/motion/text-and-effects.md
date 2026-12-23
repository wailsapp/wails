---
title: "文字動態、粒子與玻璃效果"
description: "FluidUI 中的逐字文字動態、擦拭、濾鏡、GPU 粒子場與液態玻璃"
slug: "experimental/fluidui/motion/text-and-effects"
sourcePath: "experimental/fluidui/motion/text-and-effects.md"
---

這些效果會在 GPU 上執行。`wails3 shot` 會以減少動態效果的方式繪製，因此動畫文字會顯示為一般文字，而玻璃效果仍會繪製。設定 `GlassOptions.ReducedTransparency` 時，或在算繪器無法繪製背景的情況下，玻璃會呈現為不透明表面。

## 文字

`TextMotion`會逐一移動小工具本身文字中的字元，也可以逐字詞或逐行移動。GPU 會移動快取的字符，因此文字能保持清晰，相連的表情符號與組合標記也不會分開，且效能成本不高於一般文字：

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

@image{src="/assets/guides/motion/text.gif" alt="文字逐字元進場" expand}

`animations.SplitWords`和`animations.SplitLines`會移動較大的文字單位，`Reverse`會從末尾開始，而`UI.ReplayMotion`會再次播放動畫。

## 擦拭與濾鏡

`MotionSpec`可以透過擦拭效果顯示元素，並為模糊、亮度、飽和度、對比、灰階和復古褐色效果製作動畫。這些效果會套用至小工具及其所有子元素：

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

@image{src="/assets/guides/motion/wipe.gif" alt="圓形擦拭與濾鏡動畫" expand}

`WipeRect`會沿著`Angle`移動直線邊緣，`WipeCircle`會從原點向外擴展，而`WipeClock`則會環繞掃過。

## 粒子

`Renderer.MotionField`會繪製粒子場：`helix`、`orbit`、`wave`，或是`wails`（如同在風中飄揚的旗幟般呈現標誌）。請在自訂元素中繪製，並使用`OnFrame`維持時鐘運作；啟用減少動態效果或隱藏元素時，時鐘會停止：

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

@image{src="/assets/guides/motion/particles.gif" alt="帶有軌跡的粒子螺旋旋轉" expand}

`Time`每隔20秒循環一次。`Spread`和`Twist`會塑造粒子場，`Rotation`和`Tilt`會移動攝影機，而`Count`最高可設為4,096，或針對`wails`設為16,384。

## 液態玻璃

`WithGlass`會將任何容器轉換為可折射其後方繪製內容的玻璃面板。子元素會在上層保持清晰：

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

@image{src="/assets/guides/motion/glass.webp" alt="移動場上方的玻璃面板" expand}

`fluidui.GlassClear`是較清澈的變體，而`Thickness`、`BevelRadius`、`Saturation`和`Tint`會改變材質。`ReducedTransparency`會繪製不透明表面，不支援背景內容的算繪器也會如此。

下一篇：[檢視中的動態效果](/experimental/fluidui/motion/views/)。
