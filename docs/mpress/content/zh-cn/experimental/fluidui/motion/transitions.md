---
title: "过渡与着色器"
description: "在任何 FluidUI 组件上使用淡入淡出、擦除、光圈、溶解、波纹和自定义 GPU 着色器效果"
slug: "experimental/fluidui/motion/transitions"
sourcePath: "experimental/fluidui/motion/transitions.md"
---

组件过渡作用于整个子树的像素。与`MotionSpec`不同，组件隐藏时仍会保留其在布局中的位置，因此周围的内容不会移动，其中的小部件、输入的内容及撤销历史也都会保留。组件在隐藏过程中会变为非交互状态，因此不接收任何输入，并会从无障碍树中移除。

## 添加过渡

为元素设置过渡，并绑定控制其显示的值：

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

@image{src="/assets/guides/motion/iris.gif" alt="光圈在图块上闭合" expand}

## 效果

| 效果 | 作用 | 参数 |
| --- | --- | --- |
| `TransitionFade` | 淡入淡出 | |
| `TransitionSlide` | 淡入淡出并滑动 | `Distance`以像素为单位，`Angle`以度为单位 |
| `TransitionScale` | 淡入淡出并缩放 | `Scale`，即初始尺寸 |
| `TransitionBlur` | 淡入淡出并模糊 | `Blur`，最大为64像素 |
| `TransitionWipe` | 一条直边扫过组件 | `Angle`, `Softness` |
| `TransitionIris` | 一个圆向中心闭合 | `Softness` |
| `TransitionDissolve` | 散开成像素 | `Distance`（其强度；若为零，则使用20）、`Softness` |
| `TransitionPixelate` | 方块逐渐扩大 | `Distance`（其强度；若为零，则使用20）、`Softness` |
| `TransitionRipple` | 波纹向外扩散 | `Distance`（其强度；若为零，则使用20）、`Softness` |
| `TransitionNone` | 立即完成 | |
| `TransitionCustom` | 你的着色器 | 见下文 |

@image{src="/assets/guides/motion/effects.gif" alt="溶解、像素化和波纹效果" expand}

参数为零时会使用合理的默认值。`Timing`可以是补间动画或`Spring`；如果过渡被中断，则会从当前进度反向播放。

`UI.ConfigureComponentTransition`会更改活动组件的效果。`UI.SetComponentVisible`是`BindVisible`调用的方法，`UI.ReplayComponentTransition`会再次播放进入效果，`UI.ClearComponentTransition`则会移除该效果。

## 编写自己的着色器

自定义效果是用 Ebitengine 的着色语言 Kage 编写的函数，可针对相应平台编译为 Metal、HLSL 或 GLSL。它会在 GPU 上逐像素运行：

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

@image{src="/assets/guides/motion/shader.gif" alt="自定义着色器从图块上擦过" expand}

在组件范围内，`uv`从0变化到1；`progress`则从隐藏时的0变化到显示时的1。`color`是组件在该点的预乘颜色，返回值也必须经过预乘。`params`包含四个`Parameters`，无需编译任何内容即可更改它们。

着色器会在首次使用时编译，这可能需要一点时间，因此较长的着色器首次播放时可能会跳过几帧。窗口开始绘制后，`ConfigureComponentTransition` 会立即编译着色器，并在发生编译错误时返回错误而不更改当前生效的效果；如果希望尽早发现问题，可以通过按钮调用它。若在窗口仍处于打开过程中设置着色器，则会在第一帧检查它；着色器失败的微件会回退为淡入淡出效果。源代码大小不得超过 64 KiB，并且同时最多保留 32 个已编译的着色器。

着色器只会移动像素，不会改变其他任何内容。点击位置仍以布局为准。`wails3 shot` 会在启用减少动态效果时进行绘制，因此会显示组件过渡结束时的状态。

着色器只能通过 Go 使用。视图文件可以指定内置效果，但没有用于指定着色器的形式。请参阅[视图中的动画](/experimental/fluidui/motion/views/)。

下一篇：[在状态之间变形](/experimental/fluidui/motion/morphing/)。
