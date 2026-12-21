---
title: "主题和皮肤"
description: "使用皮肤、自定义主题、浅色与深色模式以及动效来改变应用程序的外观。"
slug: "experimental/fluidui/themes"
sourcePath: "experimental/fluidui/themes.md"
---

所有界面使用同一组控件。皮肤只会改变控件的外观和动效，绝不会改变其功能；每种皮肤都包含浅色和深色主题。窗口会跟随系统外观，包括在窗口打开期间系统外观发生变化时；在 macOS 上，窗口标题栏也会与之匹配。在 Linux 上，这需要能够报告外观的桌面门户，而各桌面环境均提供这种门户。视图可在其`theme`中使用`"mode": "light"`或`"dark"`固定选择一种主题；新视图则指定`"system"`。

## 内置皮肤

内置了两种外观：默认的`borealis`以及`australis`。要试用另一种外观，请为`window.Content`添加一个选项，并导入`github.com/wailsapp/wails/v3/pkg/fluidui/skins`：

```go
Content: window.Content(notes, window.Skin(skins.Australis)),
```

## 创建自己的主题

要创建自己的主题，请描述需要进行的更改并使用`window.Theme`。将笔记应用中的`main`替换为以下内容：

<!-- compile: theme -->
```go
func main() {
	brand, err := skins.ParseTheme("brand", []byte(`{
		"extends": "australis",
		"tokens": { "primary": "#6d28d9", "ring": "{primary}", "radius": "14px" },
		"dark": { "primary": "#a78bfa" },
		"metrics": { "buttonHeight": 40 }
	}`))
	if err != nil {
		log.Fatal(err)
	}
	app := application.New(application.Options{
		Name: "Notes",
		Mac:  application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
	})
	app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
		Title: "Notes", Width: 900, Height: 600,
		Content: window.Content(notes, window.Theme(brand)),
	})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
```

@image{light="/assets/fluidui/themed-light.webp" dark="/assets/fluidui/themed-dark.webp" alt="采用自定义主题的笔记应用：紫色按钮、更圆的圆角和更高的控件" expand}

### 主题的应用方式

外观属于内容而非窗口，因此它是`window.Content`的一个选项，而且两个窗口可以使用两种不同的外观。所有控件都会采用该外观，因为主题会更改同一组控件，而不是替换它们。令牌拼写错误时，系统会报告可用的名称。其格式与[JSON 视图](/experimental/constructor/components-themes/#make-your-own-theme)中的主题文件相同，因此也可以将其放在嵌入的文件中。

## 文本字重

文本在所有平台上的绘制方式都相同，就像浏览器在 macOS 上使用`-webkit-font-smoothing: antialiased`进行绘制一样；VS Code 和许多 Web 应用也使用此设置。若要使用 macOS 自身字体平滑处理所产生的更粗笔画（这是原生 Mac 应用、Safari 和 Chrome 的默认效果），请添加`window.FontSmoothing`：

```go
Content: window.Content(notes, window.FontSmoothing(fluidui.FontSmoothingMacOS)),
```

与 macOS 一样，它对深色背景上的细体文本增粗最明显，对大号文本的增粗程度也略高于小号文本。它只会改变笔画粗细：字体、字号以及每个字形的位置均保持不变，因此布局不会移动。此效果已根据 macOS 使用随附的 Inter 字体绘制出的结果进行调校。窗口会在打开时读取一次该设置。

## 添加动效

每种皮肤中的每个元素都自带动画，无需任何设置。查看所有动画最快的方法是使用一个可供阅读和复制的导览，它就是一个`main.go`：

```sh
wails3 init -n tour -t fluid-motion
```

### 完整示例

它涵盖97预设、进入与退出、组件过渡与着色器、形变、文本、粒子和玻璃效果。这是一个完整程序。卡片使用预设进入，悬停时会抬起；按钮可通过退出动效将其隐藏，也可使其变形为另一种尺寸：

<!-- compile: motion -->
```go
package main

import (
	"image/color"
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/animations"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

func content() fluidui.Element {
	shown, look := fluidui.NewProperty(true), fluidui.NewProperty("small")
	spec := &fluidui.MotionSpec{
		Initial:    animations.NewProps().WithOpacity(0).WithY(24),
		Animate:    animations.NewProps().WithOpacity(1),
		Exit:       animations.NewProps().WithOpacity(0).WithScale(.8),
		WhileHover: animations.NewProps().WithScale(1.04),
		Transition: animations.TweenTransition(.3, animations.EaseOut),
	}
	fill := fluidui.Paint{Color: color.NRGBA{R: 82, G: 104, B: 232, A: 255}}
	return fluidui.FlexColumn(
		fluidui.Card(fluidui.Text("Hello").Weight(600)).ID("tile").
			WithSurface(fluidui.SurfaceStyle{Radius: 14, Fill: fill}).Width(fluidui.Px(200)).
			WithMotion(spec).BindVisible(shown).
			WithMorphStates(fluidui.MorphStates{
				Initial: "small",
				States: map[string]func(*fluidui.ComponentMorph){
					"small": nil,
					"large": func(m *fluidui.ComponentMorph) {
						m.Part("tile").Flex.Width = fluidui.Px(360)
						m.Part("tile").Surface.Radius = 40
					},
				},
			}).BindMorphState(look),
		fluidui.Button("Show or hide").OnClick(func() { shown.Set(!shown.Get()) }),
		fluidui.Button("Morph").Variant(fluidui.Outline).OnClick(func() {
			look.Set(map[string]string{"small": "large", "large": "small"}[look.Get()])
		}),
	).Padding(24).Gap(12)
}

func main() {
	app := application.New(application.Options{
		Name: "Motion",
		Mac:  application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
	})
	app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
		Title: "Motion", Width: 480, Height: 340,
		Content: window.Content(content),
	})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
```

@image{light="/assets/fluidui/motion-light.webp" dark="/assets/fluidui/motion-dark.webp" alt="动效示例：一个卡片，带有“显示或隐藏”和“形变”操作" expand}

### 动效会改变什么

动效改变的是绘制内容，因此在退出动效结束前，布局和点击区域会保持不变。形变会改变组件本身，组件移动时，其控件仍可正常使用。窗口会遵循系统的**减少动态效果**设置；启用该设置后，所有内容都会直接到达结束位置。

`wails3 shot`会显示动效的结束位置。JSON 视图通过[`motion`键](/experimental/constructor/more/#make-it-move-in-a-view)提供相同的动效。[动效指南](/experimental/fluidui/motion/)介绍了全部内容，而每个项目的`AGENTS.md`会告诉智能体如何使用它。

下一篇：[屏幕截图与 AI 智能体](/experimental/fluidui/agents/)。
