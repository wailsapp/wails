---
title: "在状态之间变形"
description: "更改 FluidUI 组件的大小、颜色和形状，在父级之间移动控件，以及将控件转换为其他控件"
slug: "experimental/fluidui/motion/morphing"
sourcePath: "experimental/fluidui/motion/morphing.md"
---

变形会改变组件本身。布局、圆角、颜色、边框、阴影和不透明度会同步变化，周围的内容也会随之调整；在整个过程中，它始终是一个可交互的实时组件：字段会保留其文本和插入光标，按钮在变形途中仍然可用。如果变形中断，后续变化会从屏幕上的当前状态开始。

## 变形状态

为组件的各种外观命名，并绑定它要显示的外观。状态描述的是该外观与组件初始构建状态之间的差异，因此`nil`就是该外观：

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

@image{src="/assets/guides/motion/morph.gif" alt="一个图块变形为更大的尺寸、圆角和不同的颜色" expand}

`Part`返回捕获内容中某个微件的条目，可用于根微件或其中的任何微件。对于没有 Flex 样式的微件，`Flex`为 nil；对于没有表面的微件，`Surface`为 nil。因此，如果某个状态会更改微件的颜色，请为该微件提供`WithSurface`。`UI.MorphToState`可通过代码完成同样的操作，`OnChange`则会监听每次变化。

## 单次变形

对于需要在当时动态确定的变化，先捕获组件，编辑其副本，然后将组件变形为该副本。捕获内容保存的是副本，因此在你发出请求之前不会发生任何移动：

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

`UI.ValidateComponentMorph`用于检查已保存的捕获内容且不会更改任何内容，适合检查从文件加载的捕获内容。

## 共享元素

设置某个部分的`Parent`，即可将控件移动到另一个容器。移动的仍是同一个控件，其值、焦点、回调和历史记录都会保留；移动途中，它会从其他面板上方飞过。不会复制任何内容，因此字段在移动时仍可输入。你捕获的根必须同时包含这两个容器：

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

@image{src="/assets/guides/motion/shared.gif" alt="一个字段从一个面板飞往另一个面板" expand}

## 结构变形

`MorphStructure`会更改存在哪些控件。向它提供最终要得到的树，并指定哪些控件要变成哪些控件。`Transfer`用于指定如何处理它们的值，因为只有你知道两个滑块的值应该取平均值还是相加：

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

@image{src="/assets/guides/motion/structural.gif" alt="两个滑块合并为一个" expand}

在任何内容开始移动前，系统会检查整个变化；如果失败，则保留原始状态。`Retain`会让组件在整个变化过程中保持存活。请在新树中放置一个带有其 ID 的占位项。`UI.RegisterStructuralStates`和`UI.MorphStructuralState`也会为这些项目命名，就像`MorphStates`为外观命名一样。

## 该选用哪一种？

| 要更改的内容 | 使用 |
| --- | --- |
| 组件在已知外观之间的外观变化 | `WithMorphStates` |
| 动态确定的外观变化 | `CaptureComponentMorph`和`MorphComponent` |
| 控件所在的位置 | `Part(id).Parent` |
| 存在哪些控件 | `MorphStructure` |

启用减少动态效果后，以上每种变化都会直接跳转到其最终状态。

下一篇：[在屏幕之间移动](/experimental/fluidui/motion/scenes/)。
