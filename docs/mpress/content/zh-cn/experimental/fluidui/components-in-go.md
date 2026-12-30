---
title: "自定义组件"
description: "编写返回元素的 Go 函数，以复用 FluidUI 界面的各个部分。"
slug: "experimental/fluidui/components-in-go"
sourcePath: "experimental/fluidui/components-in-go.md"
---

自定义组件就是一个返回`fluidui.Element`的 Go 函数。无需注册，也无需生成任何内容。

## 返回元素的函数

```go
// statTile is a caption over a large number.
func statTile(caption string, value fluidui.Ref[string]) fluidui.Element {
	return fluidui.Card(
		fluidui.Text(caption).FontSize(12).Muted(),
		fluidui.Text("").BindText(value).FontSize(28).Weight(700),
	).Gap(4).Padding(16).Grow(1).Basis(fluidui.Px(0))
}
```

每次使用时不同的是参数。`caption`是固定文本。`value`是`fluidui.Ref`，`fluidui.Property`也是如此，因此数字变化时，显示的数字也会随之变化。`Grow(1).Basis(fluidui.Px(0))`让一行中的图块[等宽](/experimental/fluidui/layout/#growing-and-shrinking)。

该函数返回普通元素，因此调用方可以继续进行链式调用，例如`statTile("Visits", visits).Width(fluidui.Px(200))`。参数较多时，改为接收一个结构体。

每需要一个组件，就调用一次该函数。一个`Element`在一个窗口中只能出现一次，因此不要将它保存在变量中并使用两次。

## 状态

属性的创建位置决定了谁会共享它。

- **从外部传入**，如上面的`value`：它归调用方所有，调用方可以读取和更改它。当组件外部的任何部分需要关注该值时，请采用这种方式。
- 在函数**内部创建**：每次调用都会获得各自的属性，其他部分无法访问它。对于只与组件自身相关的状态，请采用这种方式。

```go
// tally counts presses. Each tally has a count of its own.
func tally(label string) fluidui.Element {
	count := fluidui.NewProperty(0)
	shown := fluidui.Computed(count, func(n int) string {
		return fmt.Sprintf("%s: %d", label, n)
	})
	return fluidui.Button("").BindText(shown).Variant(fluidui.Outline).OnClick(func() {
		count.Set(count.Get() + 1)
	})
}
```

窗口的内容函数只运行一次，因此计数发生变化时不会再次调用`tally`，计数也不会重置。

## 完整程序

一个图块使用三次，并配有两个计数器：

<!-- compile: components -->
```go
package main

import (
	"fmt"
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

// statTile is a caption over a large number.
func statTile(caption string, value fluidui.Ref[string]) fluidui.Element {
	return fluidui.Card(
		fluidui.Text(caption).FontSize(12).Muted(),
		fluidui.Text("").BindText(value).FontSize(28).Weight(700),
	).Gap(4).Padding(16).Grow(1).Basis(fluidui.Px(0))
}

// tally counts presses. Each tally has a count of its own.
func tally(label string) fluidui.Element {
	count := fluidui.NewProperty(0)
	shown := fluidui.Computed(count, func(n int) string {
		return fmt.Sprintf("%s: %d", label, n)
	})
	return fluidui.Button("").BindText(shown).Variant(fluidui.Outline).OnClick(func() {
		count.Set(count.Get() + 1)
	})
}

func main() {
	visits := fluidui.NewProperty("1,204")
	signups := fluidui.NewProperty("87")
	revenue := fluidui.NewProperty("£3,420")

	dashboard := func() fluidui.Element {
		return fluidui.FlexColumn(
			fluidui.FlexRow(
				statTile("Visits", visits),
				statTile("Sign-ups", signups),
				statTile("Revenue", revenue),
			).Gap(12),
			fluidui.FlexRow(tally("Coffee"), tally("Tea")).Gap(8),
			fluidui.Button("Refresh").OnClick(func() {
				visits.Set("1,311")
				signups.Set("92")
				revenue.Set("£3,610")
			}),
		).Padding(24).Gap(16)
	}

	app := application.New(application.Options{
		Name: "Dashboard",
		Mac:  application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
	})
	app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
		Title: "Dashboard", Width: 600, Height: 280,
		Content: window.Content(dashboard),
	})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
```

## 组件中的 ID

组件本身不需要 ID，因此可以任意多次使用。窗口根据每个控件所在的位置为其命名。

只有在某些对象必须查找控件时，才为其提供 ID：例如你的代码、AI 代理或测试，或者通过`Trigger`、`CloseTarget`或`For`查找它的另一个元素。ID 在窗口中必须唯一，因此绝不要在会调用两次的函数中写入固定 ID。请将 ID 作为参数传入：

```go
// setting is a switch with a caption. Pressing the caption flips the switch.
func setting(id, label string, on fluidui.Ref[bool]) fluidui.Element {
	return fluidui.FlexRow(
		fluidui.Switch().ID(id).BindChecked(on),
		fluidui.NewLabel(label).For(id),
	).Gap(8).Align(fluidui.AlignCenter)
}
```

要为整个组件命名，请对函数返回的内容调用`ID`。

## 稍后控制控件

某些保存数据的控件（例如表格或消息提示器）带有控制器。`Into`将控制器存入变量，你可以返回使用该控制器的内容：

```go
// notices returns a place for toasts, and a function that shows one.
func notices() (fluidui.Element, func()) {
	var toasts *fluidui.Toaster
	element := fluidui.NewToaster(fluidui.ToasterOptions{}).Into(&toasts)
	return element, func() { toasts.Add(fluidui.ToastOptions{Title: "Saved"}) }
}
```

将元素放入树中，并从`OnClick`等处理程序调用该函数；此类处理程序在 UI 线程上运行。对没有控制器的控件调用`Into`会引发 panic。

## 自行绘制内容

大多数组件由其他控件构成。当你需要绘制这些控件都无法绘制的形状时，`fluidui.NewCustom`接收一个用于绘制该形状的函数：

```go
// meter is a bar filled to share, from 0 to 1.
func meter(share float64) fluidui.Element {
	return fluidui.NewCustom(func(r *fluidui.Renderer, b fluidui.Rect) {
		r.Fill(b, 4, r.Theme.Muted)
		r.Fill(fluidui.Rect{X: b.X, Y: b.Y, W: b.W * share, H: b.H}, 4, r.Theme.Primary)
	}).Height(fluidui.Px(8))
}
```

`b`是布局分配给该元素的空间，因此应从`b.X`和`b.Y`开始绘制。自定义元素本身没有尺寸，因此需要为它指定尺寸。从`r.Theme`获取颜色，它便会跟随浅色和深色模式。`Renderer`是公开 API，但[尚不稳定](/experimental/fluidui/what-to-expect/)，因此绘制代码预计需要调整。

## 高级扩展点

以下三个公开扩展点适用于上述方式无法涵盖的情况。其中涉及绘制的扩展点使用`Renderer`，而它可能会发生变化。

**自定义元素。**`fluidui.NewCustomElement`接收你定义的类型，该类型需带有`Measure`、`Layout`和`Paint`方法，以便自行请求所需尺寸。它还可以实现可选接口，以接收指针和键盘输入、随时间更新，以及在被移除时收到通知。每个元素都应创建一个该类型的值。可获得焦点的元素还应通过`CustomElementOptions`向屏幕阅读器描述自身。请参阅`go doc github.com/wailsapp/wails/v3/pkg/fluidui CustomElement`。

**嵌入式表面。**`fluidui.NewEmbeddedSurface`在 FluidUI 布局中托管另一个渲染器。你需要提供用于绘制以及接收指针、滚轮、键盘和文本输入的回调，FluidUI 会处理其位置、裁剪和焦点。这些回调在 UI 线程上运行。

**系统 Web 视图。**`fluidui.NewSystemWebView`将操作系统的浏览器放入布局中，显示`URL`或一些`HTML`，但不能同时显示两者。除非你主动启用，否则 JavaScript 处于关闭状态；页面也无法访问你的任何服务或文件。它与其他控件分开绘制，因此玻璃和滤镜效果对它不起作用；旋转、半透明或应用滤镜时，它会被隐藏。目前它还无法在手机上显示。

下一篇：[窗口](/experimental/fluidui/windows/)。
