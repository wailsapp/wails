---
title: "快速入门"
description: "逐步构建 fluid-starter 应用：Wails 应用、FluidUI 窗口、布局、状态和操作。"
slug: "experimental/fluidui/first-app"
sourcePath: "experimental/fluidui/first-app.md"
---

如果你编写过 Wails 应用，那么其中大部分内容你已经熟悉了。FluidUI 改变的是窗口中的内容，而不是窗口外围的应用。本页将逐步构建 `fluid-starter` 应用，并说明每行代码的作用。

`wails3 init -n hello -t fluid-starter` 提供完成后的 `main.go`。若要跟随本文操作，请清空 `main`，并在阅读过程中逐一添加各部分。

## 应用

```go
app := application.New(application.Options{
	Name: "hello",
	Mac:  application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
})
if err := app.Run(); err != nil {
	log.Fatal(err)
}
```

- `application.New` 和 `app.Run` 与任何 Wails 应用中的相同。菜单、对话框、服务和事件都照常工作。
- 未设置 `Assets`。FluidUI 窗口会自行绘制其微件，因此没有需要提供的 Web 前端。
- `Mac` 这一行要求 macOS 在最后一个窗口关闭时退出。Windows 和 Linux 本来就会这样做。

## 窗口

在 `app.Run` 之前，请求创建一个窗口：

```go
app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
	Title: "hello", Width: 420, Height: 220,
	Content: window.Content(func() fluidui.Element {
		return fluidui.Text("Who are you?")
	}),
})
```

- `NewFluidUIWindow` 取代 `NewWithOptions`。它的选项就是你在 `WebviewWindowOptions` 中熟悉的那些，但去掉了仅对网页有意义的选项。
- `Content` 替代 `URL`。它是一个返回窗口所显示内容的函数。`window.Content` 会在第一帧之前为每个窗口运行一次该函数。
- `fluidui.Text` 是一个元素：即一个微件，此处是一行文本。

运行 `wails3 dev`，窗口便会打开并显示该问题。

## 布局

将 `Text` 替换为由三个微件组成的一列：

```go
return fluidui.FlexColumn(
	fluidui.Text("Who are you?").FontSize(24).Weight(600),
	fluidui.Input().Placeholder("Your name").Fluid(),
	fluidui.Button("Greet"),
).Padding(24).Gap(12)
```

- 每个构造函数接收微件要显示的内容，并返回一个 `Element`。
- 元素的方法用于设置其外观和行为，并返回该元素，因此可以链式调用。`FontSize` 和 `Weight` 设置文本样式，`Placeholder` 是空字段的提示文本，而 `Fluid` 使该字段与列一样宽。
- 布局采用 flexbox。`FlexColumn` 纵向堆叠其子元素，`Padding` 使它们与边缘保持距离，`Gap` 则设置它们之间的间距。

保存后，`wails3 dev` 会重新构建应用，其中包含该字段和按钮。

## 状态

该字段目前还不起作用。在 `main` 顶部创建两个属性：

```go
name, greeting := fluidui.NewProperty(""), fluidui.NewProperty("Who are you?")
```

然后将标题和字段绑定到它们：

```go
fluidui.Text("").BindText(greeting).FontSize(24).Weight(600),
fluidui.Input().Placeholder("Your name").BindValue(name).Fluid(),
```

- `fluidui.Property` 保存一个值，任何绑定到它的内容都会随之变化。可以从任何 goroutine 安全地使用它。状态始终保留在 Go 中：没有生成的绑定，也不需要让 JavaScript 与其保持同步。
- `BindText` 是单向绑定：`greeting` 变化时，标题也会变化。标题自身的文本现在为空，因为该属性会为它提供文本。
- `BindValue` 是双向绑定：输入内容会更改 `name`，而设置 `name` 会更改该字段。

## 操作

为按钮添加要执行的操作：

```go
fluidui.Button("Greet").Do(func() error {
	greeting.Set("Hello, " + name.Get())
	return nil
}),
```

- 按下按钮时，`Do` 会运行其函数。该函数在 UI 线程之外运行，并按操作发生的顺序一次执行一个，因此即使运行缓慢也不会使窗口冻结。
- 无论是从操作中还是从其他任何位置设置属性，都会更新绑定到它的内容。
- 你返回的错误会显示给用户。

输入一个姓名，然后按 **问候**。

## 完整文件

这是由 `wails3 init` 生成的 `main.go`。构建内容的函数名为 `hello`，并会传递给 `window.Content`：

<!-- compile: hello -->
```go
package main

import (
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

func main() {
	name, greeting := fluidui.NewProperty(""), fluidui.NewProperty("Who are you?")
	hello := func() fluidui.Element {
		return fluidui.FlexColumn(
			fluidui.Text("").BindText(greeting).FontSize(24).Weight(600),
			fluidui.Input().Placeholder("Your name").BindValue(name).Fluid(),
			fluidui.Button("Greet").Do(func() error {
				greeting.Set("Hello, " + name.Get())
				return nil
			}),
		).Padding(24).Gap(12)
	}

	app := application.New(application.Options{
		Name: "hello",
		Mac:  application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
	})
	app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
		Title: "hello", Width: 420, Height: 220,
		Content: window.Content(hello),
	})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
```

@image{light="/assets/fluidui/greeted-light.webp" dark="/assets/fluidui/greeted-dark.webp" alt="输入 Ada Lovelace 并按下“问候”后的入门应用：标题显示“Hello, Ada Lovelace”" expand}

## 修改并重新构建

输入你的姓名，然后将 `"Greet"` 改为 `"Say hello"` 并保存。`wails3 dev` 会重新构建并重启应用，而你的姓名仍在字段中：先前运行的构建会将其状态交给替代它的新构建。如果代码无法编译，错误会显示在终端中，而应用会保持打开，直到你修复问题。

你的姓名会恢复，是因为绑定该字段时为其属性赋予了名称，而有名称的属性会被保留。对于没有任何绑定的属性，可使用 `Named` 为其命名，如 `fluidui.NewProperty(0).Named("count")` 所示，它也会恢复。在代码中更改属性的初始值（例如 `fluidui.NewProperty("")` 中的 `""`），则会改为显示新值。若要在不保留任何内容的状态下启动，请在 `wails3 dev` 终端中输入 `n` 并按 Enter。其余内容请参阅[跨重新构建保留状态](/experimental/fluidui/rebuild-state/)。

## 为元素指定 ID

此应用中没有任何内容具有 ID，也不需要 ID。窗口会按位置为每个微件命名，例如第一列中的第一个字段为 `@flex1/input1`。当某些内容需要再次找到某个元素时，请使用 `ID` 为该元素指定 ID：

- 你的代码可通过 `Focus`、`Lookup`、`ScrollTo` 以及其他 `UI` 方法查找它；
- 另一个元素：`Trigger`、`CloseTarget` 和 `For` 通过名称指定它们要打开、关闭或标注的对象；
- 通过 ID 操作微件的 AI 智能体或测试；
- 移动元素后进行的重新构建。如果在某个字段上方添加另一个字段，该字段的位置就会变化；只有它具有 ID 时，其文本才会恢复。

将 ID 声明为常量，这样输入错误会导致编译失败，而不是找不到任何内容：

```go
const nameField = "name"

fluidui.Input().ID(nameField).Placeholder("Your name").BindValue(name).Fluid()
```

ID 在其窗口内必须唯一，不能为空，也不能以 `@` 开头。

## 了解其他可用内容

询问 Go：

```sh
go doc github.com/wailsapp/wails/v3/pkg/fluidui
go doc github.com/wailsapp/wails/v3/pkg/fluidui Element
go doc github.com/wailsapp/wails/v3/pkg/fluidui Element.BindValue
go doc github.com/wailsapp/wails/v3/pkg/fluidui/window
```

下一步：阅读[教程：笔记应用](/tutorials/05-notes-fluidui/)；或者，如果想先了解相关理念，请阅读[FluidUI 的工作原理](/experimental/fluidui/how-it-works/)。
