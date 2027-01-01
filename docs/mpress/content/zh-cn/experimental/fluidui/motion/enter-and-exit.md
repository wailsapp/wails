---
title: "预设、进入与退出"
description: "FluidUI 中的命名动画、进入、退出、悬停和按下效果"
slug: "experimental/fluidui/motion/enter-and-exit"
sourcePath: "experimental/fluidui/motion/enter-and-exit.md"
---

这些功能都使用`MotionSpec`，它描述单个元素如何移动。它会改变绘制结果，但布局、命中测试和无障碍功能仍位于布局放置该部件的位置。这里的每个示例都是一个返回元素的函数，你可以将它放入[设置](/experimental/fluidui/motion/#the-windows-ui)中的`content`。

## 预设

共有97个命名动画，即完整的 Animate.css 4.1.1集合。为元素指定一个动画，即可在它进入时播放：

<!-- compile: preset -->
```go
func preset() fluidui.Element {
	return tile("welcome", "Welcome").WithAnimationPreset("fadeInUp")
}
```

要更改时序，请传入选项：

<!-- compile: presettiming -->
```go
func presettiming() fluidui.Element {
	return tile("slow", "Slow").WithAnimationPreset("bounceIn", fluidui.AnimationPresetOptions{Duration: 1.5, Delay: .2})
}
```

要在已显示于屏幕上的对象上播放动画，请使用`UI.Animate`：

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

@image{src="/assets/guides/motion/preset.gif" alt="屏幕上的部件正在播放预设动画" expand}

`fluidui.AnimationPresetNames()`会列出所有预设，可用于选择器；如果名称不是预设，`AddTree`会返回错误。使对象淡出的预设会让它保持淡出状态，这与预期一致。

## 进入

要自定义进入效果，请指定元素的起始状态。它会通过动画移动到布局放置它的位置；未指定的属性保持静止状态：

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

`animations.SpringTransition(animations.SpringGentle())`使用弹簧动画代替补间动画。`UI.ReplayMotion`会重新播放进入动画。

为每一行设置逐渐增加的延迟，即可让列表逐行进入：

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

## 退出

只有在某个机制等待元素完成退出时，元素才能通过退出动画离开。有两种实现方式。

`UI.RemoveAnimated`会播放退出动画，然后移除元素。元素会立即停止接受输入。在父元素上使用`WithLayoutGroup`后，其余内容会滑入空出的位置：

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

@image{src="/assets/guides/motion/exit.gif" alt="一个标签块退出，其他标签块随即收拢" expand}

`BindVisible`通过属性实现相同效果，并保留元素，以便它通过进入动画返回。如果中途改变状态，动画会从当前位置反向播放。这通常正是你需要的效果，因为操作可以从任何位置设置属性：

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

@image{src="/assets/guides/motion/visible.gif" alt="一个图块通过预设动画退出，并通过弹簧动画返回" expand}

`Exit`是一组要通过动画达到的属性，`ExitPreset`则指定用于退出的预设。除非设置`ExitTransition`，否则退出动画会使用`Transition`，但不使用其中的延迟或重复设置。没有运动效果的元素会立即隐藏。

元素离开后不再占用空间，因此布局会在退出动画结束时发生变化。如果这种跳变会显现出来，请在父元素上使用`WithLayoutGroup`，或使用会保留其位置的[组件过渡](/experimental/fluidui/motion/transitions/)。

## 悬停和按下

当`WhileHover`、`WhileTap`、`WhileFocus`和`WhileDrag`生效时，它们会叠加在`Animate`之上；如果动画被中断，新动画会从屏幕上的当前状态开始。它们适用于任何对象，包括普通容器；将鼠标悬停在卡片内的控件上，也视为悬停在该卡片上：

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

当部件滚动进入视野时，`WhileInView`会生效；`InViewThreshold`用于指定部件有多大比例进入视野才算生效。

## 命名变体

变体是命名的属性集合。将变体绑定到属性后，无论元素当前处于什么状态，都会通过动画过渡到该变体：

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

`UI.StaggerMotionVariants`会依次更改多个变体。

## 拖动

`Drag`会跟随指针，释放时`SnapBack`会使其返回。偏移量会保持在`Constraints`范围内，而`Elastic`允许它拉伸并超出这些边界：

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

## 时间轴

要自行编排多个对象，请使用`animations.Timeline`按时间点和标签放置补间动画，并进行播放、暂停、跳转和反向播放。它既能处理值，也能调用回调，因此可以驱动任何对象。通过`OnFrame`推进时间轴：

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

## 控件和布局

控件本身已有动画。窗口启用的皮肤`MotionTheme`涵盖悬停与按下效果、选项卡和开关中的选中状态、弹出层以及布局。`UI.Motion`可替换它，而`fluidui.DefaultMotion()`可作为起点。`WithLayoutGroup`为整个子树中的布局变化添加动画，`WithPresence`则控制单个叠加层打开和关闭的时序。

皮肤只会改变这些控件的外观和动画速度，不会改变其使用方式。

下一篇：[过渡和着色器](/experimental/fluidui/motion/transitions/)。
