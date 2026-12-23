---
title: "文本动效、粒子与玻璃效果"
description: "FluidUI 中的逐字文本动效、擦除、滤镜、GPU 粒子场和液态玻璃效果"
slug: "experimental/fluidui/motion/text-and-effects"
sourcePath: "experimental/fluidui/motion/text-and-effects.md"
---

这些效果在 GPU 上运行。`wails3 shot` 会以减少动态效果的方式绘制，因此动画文本将显示为普通文本，而玻璃效果仍会绘制。设置 `GlassOptions.ReducedTransparency` 时，或渲染器无法绘制背景时，玻璃效果将呈现为不透明表面。

## 文本

`TextMotion`逐个移动组件自身文本中的字母，也可以逐词或逐行移动。GPU 会移动缓存的字形，因此文本始终清晰，组合表情符号和组合标记不会分开，而且开销不高于普通文本：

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

@image{src="/assets/guides/motion/text.gif" alt="文本逐字进入" expand}

`animations.SplitWords`和`animations.SplitLines`移动更大的文本单元，`Reverse`从末尾开始，`UI.ReplayMotion`则重新播放动效。

## 擦除与滤镜

`MotionSpec`可以通过擦除效果显示元素，并为模糊、亮度、饱和度、对比度、灰度和棕褐色效果添加动画。这些效果会应用于组件及其所有子元素：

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

@image{src="/assets/guides/motion/wipe.gif" alt="圆形擦除和滤镜动画" expand}

`WipeRect`沿`Angle`移动一条直边，`WipeCircle`从一个原点向外扩展，`WipeClock`则环绕扫过。

## 粒子

`Renderer.MotionField`绘制粒子场：`helix`、`orbit`、`wave`或`wails`（如同在风中飘动的旗帜一样显示徽标）。在自定义元素中绘制它，并使用`OnFrame`维持时钟；启用减少动态效果时或元素隐藏期间，时钟会停止：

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

@image{src="/assets/guides/motion/particles.gif" alt="带有拖尾的粒子螺旋正在旋转" expand}

`Time`每20秒循环一次。`Spread`和`Twist`塑造粒子场，`Rotation`和`Tilt`移动相机，`Count`最高可设为4,096；对于`wails`，则使用16,384。

## 液态玻璃

`WithGlass`可将任意容器变为玻璃面板，折射其后方绘制的内容。子元素会在上层保持清晰：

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

@image{src="/assets/guides/motion/glass.webp" alt="移动场上方的一块玻璃面板" expand}

`fluidui.GlassClear`是更清透的变体，`Thickness`、`BevelRadius`、`Saturation`和`Tint`用于改变材质。`ReducedTransparency`会绘制不透明表面，不支持背景的渲染器也会如此。

下一篇：[视图中的动效](/experimental/fluidui/motion/views/)。
