---
title: "动效"
description: "为原生 Go 界面添加动画：预设、进入与退出、过渡与着色器、变形、文本、粒子和玻璃效果"
slug: "experimental/fluidui/motion"
sourcePath: "experimental/fluidui/motion/index.md"
---

FluidUI 使用 GPU 绘制每个部件，因此屏幕上的任何内容都能移动：卡片可以通过具名预设进入；面板可以变形成更大的面板，同时其中的控件仍可正常工作；组件可以通过涟漪或你自己的着色器离场。这些全都使用 Go，适用于相同的部件和每种皮肤。你无需为视图学习另一套动画系统，也无需使用 CSS。

@image{src="/assets/guides/motion/glass.webp" alt="粒子波浪上方的磨砂玻璃窗格；波浪以 3D 旋转并从金色渐变为青绿色，经过窗格后方时会被窗格模糊" expand}

@note{type="caution" title="实验性功能"}
FluidUI 是一项需要主动启用的实验性功能。继续阅读本页之前，请先[将其启用](/experimental/fluidui/#turn-it-on)。

@end

## 先看看效果

查看所有这些功能的最快方式是使用导览；它是一个可供你阅读和复制的`main.go`：

```sh
wails3 init -n tour -t fluid-motion
cd tour
wails3 dev
```

@image{src="/assets/guides/motion/tour.png" alt="动效导览" expand}

## 选择所需功能

| 你的需求 | 使用 | 布局 |
| --- | --- | --- |
| 具名动画 | [预设](/experimental/fluidui/motion/enter-and-exit/#presets) | 保持不动 |
| 进入、离场，或响应悬停和按下操作 | [`MotionSpec`](/experimental/fluidui/motion/enter-and-exit/) | 在结束前保持不动 |
| 划变、虹膜、溶解、涟漪或你自己的着色器 | [组件过渡](/experimental/fluidui/motion/transitions/) | 保持原位 |
| 同时更改大小、颜色和圆角半径 | [变形状态](/experimental/fluidui/motion/morphing/) | 随之移动 |
| 将控件移至另一个父级 | [共享元素](/experimental/fluidui/motion/morphing/#shared-elements) | 随之移动 |
| 将两个控件合并为一个 | [结构变形](/experimental/fluidui/motion/morphing/#structural-morphs) | 随之移动 |
| 在屏幕之间切换，并让匹配的内容飞越屏幕 | [场景过渡](/experimental/fluidui/motion/scenes/) | 新页面取而代之 |
| 逐字移动文本 | [文本动效](/experimental/fluidui/motion/text-and-effects/#text) | 保持不动 |
| 粒子、玻璃、划变和滤镜 | [效果](/experimental/fluidui/motion/text-and-effects/) | 保持不动 |
| 无需编写 Go 即可使用上述任意功能 | [视图中的动效](/experimental/fluidui/motion/views/) | |

最后一列中的差异很重要。大多数动效改变的是绘制内容，而不是元素所在的位置：正在播放进入动画的部件已经位于其布局位置，并可在那里接收点击。变形则会改变布局本身，周围的部件也会随之移动。

## 窗口的 UI

声明式动效只需要元素本身。按 ID 操作部件的功能通过窗口的`fluidui.UI`执行；窗口打开时，`window.WithView`会将其提供给你：

<!-- compile: setup -->
```go
package main

import (
	"image/color"
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

// screen is the window's UI. Use it from OnClick, which runs on the UI thread.
var screen *fluidui.UI

// tile is a coloured box, which the examples in this guide animate.
func tile(id, label string) fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Width: fluidui.Px(180), Height: fluidui.Px(96), Padding: fluidui.AllEdges(14), NoShrink: true},
		fluidui.Text(label).ID(id+"-label").Weight(600),
	).ID(id).WithSurface(fluidui.SurfaceStyle{Radius: 14, Fill: fluidui.Paint{Color: color.NRGBA{R: 82, G: 104, B: 232, A: 255}}})
}

func content() fluidui.Element {
	return fluidui.FlexColumn(tile("first", "Hello").WithAnimationPreset("fadeInUp")).Padding(24)
}

func main() {
	app := application.New(application.Options{
		Name: "Motion",
		Mac:  application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
	})
	app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
		Title: "Motion", Width: 640, Height: 400,
		Content: window.Content(content, window.WithView(func(v *window.View) { screen = v.UI })),
	})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
```

来自`Do`的操作在 UI 线程之外运行，因此它会通过`screen.Post(func() { ... })`调用这些方法。你可以安全地从任何位置设置`fluidui.Property`，因此从操作中启动某项功能时，`BindVisible`和`BindMorphState`通常更简单。

## 减少动态效果

在系统设置中启用**减少动态效果**的用户不应还需逐个向应用提出要求。窗口打开时会读取这项设置；如果设置发生变化，窗口也会将变化同步到`UI.ReducedMotion`。若要在自己的设置中提供此选项，请自行设置该字段。系统设置下次变化时会覆盖你设置的值。

启用减少动态效果后，任何内容都不会移动，但所有内容仍会立即到达原本的结束位置：

| 功能 | 启用减少动态效果时 |
| --- | --- |
| 预设和`MotionSpec`进入动画 | 立即显示结束状态。循环动画保持静止 |
| `RemoveAnimated` | 立即移除 |
| 带退出动画的`BindVisible` | 立即隐藏 |
| 组件过渡 | 立即显示或隐藏 |
| `MorphComponent`、变形状态、共享元素、结构变形 | 立即到达目标状态 |
| 场景过渡 | 立即显示新页面 |
| 文本动效 | 普通文本 |
| 控件过渡、标签页指示器、弹出项 | 立即完成 |
| `OnFrame` | 不再被调用，因此时钟停止，窗口进入休眠 |
| 使用`MotionSpec.Drag`拖动 | 仍可正常工作，因为移动操作由用户执行 |

读取时钟的绘制函数必须自行检查是否启用了减少动态效果。`OnFrame`会替你完成此检查。如果使用`Widget.OnStep`，请检查`UI.ReducedMotion`；自定义元素可以通过`CustomElementContext.ReducedMotion`进行检查。

## 检查成果

`wails3 shot`会在启用减少动态效果的情况下绘制，因此它显示的是动效的结束位置，而非移动过程。要观看动效，请使用地址运行应用并录制：

```sh
WAILS_FLUIDUI_MCP=127.0.0.1:8765 wails3 dev
```

`start_video`和`stop_video`工具会在每一帧绘制时录制它，而`input`会按下按钮。先启用`show_input`，录制内容就会展示所执行的操作：指针会按照`move`事件的指示移动（使用`duration_ms`时，它会平滑滑动）；其下方会显示应用自身的悬停和按下状态；每次点击都会显示一个圆环；还会显示键入的按键。本指南中的图片就是由`v3/internal/fluidui/scripts/motion-gifs.py`在真实 GPU 上以这种方式制作的。

## 后续步骤

- [预设、进入与退出](/experimental/fluidui/motion/enter-and-exit/)
- [过渡与着色器](/experimental/fluidui/motion/transitions/)
- [在状态之间变形](/experimental/fluidui/motion/morphing/)
- [在屏幕之间切换](/experimental/fluidui/motion/scenes/)
- [文本动效、粒子和玻璃效果](/experimental/fluidui/motion/text-and-effects/)
- [视图中的动效](/experimental/fluidui/motion/views/)
