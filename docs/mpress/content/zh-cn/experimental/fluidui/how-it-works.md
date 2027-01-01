---
title: "FluidUI 的工作原理"
description: "理解 FluidUI 的思维模型：元素、内容函数、状态与绑定、ID、线程，以及重新构建时保留的内容。"
slug: "experimental/fluidui/how-it-works"
sourcePath: "experimental/fluidui/how-it-works.md"
---

本页介绍 FluidUI 应用背后的理念，而不是一套操作步骤。完成[快速入门](/experimental/fluidui/first-app/)后，如果想了解代码为何采用这样的写法，请阅读本页。

## 窗口是一棵元素树

你以树的形式描述窗口。每个节点都是一个`fluidui.Element`，通过调用函数来创建：

```go
fluidui.FlexColumn(
	fluidui.Text("Settings").FontSize(24),
	fluidui.FlexRow(
		fluidui.Button("Cancel").Variant(fluidui.Outline),
		fluidui.Button("Save"),
	).Gap(8),
).Padding(24).Gap(12)
```

元素上的方法（例如`Padding`或`Variant`）会设置元素的某项属性并返回该元素，因此可以链式调用。布局采用 flexbox；请参阅[布局](/experimental/fluidui/layout/)。

你自己的组件是一个返回元素的函数。请参阅[自定义组件](/experimental/fluidui/components-in-go/)。

## 创建元素的两种方式

许多小部件既有一个短名称，也有一个`New`名称。

```go
fluidui.Button("Save").Variant(fluidui.Outline).OnClick(save)
fluidui.NewButton("Save", fluidui.ButtonProps{Variant: fluidui.Outline, OnClick: save})
```

- **短名称**接收小部件所显示的内容，其余设置则通过链式方法添加。指南采用这种风格。
- **`New`名称**接收 props 或 options 结构体。[组件页面](/experimental/fluidui/reference/components/)采用这种风格；一些较大的小部件（例如`NewDataTable`）只有这种形式。

两者都返回`Element`，都接受相同的方法，并且可以在同一棵树中混合使用。

## 内容函数只运行一次

`window.Content`接收一个返回元素树的函数。窗口打开时，FluidUI 会为**每个窗口调用它一次**。它不是渲染函数：更改值不会再次调用它，也不会比较新旧元素树。

该函数返回的内容会成为实际的小部件，并一直保留。每个小部件都维护自己的状态，例如字段中的文本或列表的滚动位置。要更改窗口显示的内容，请更改小部件所绑定的值。元素上的方法用于构建元素，因此应在窗口接管元素之前调用它们。

列表是代码会再次运行的场景之一。每当一行进入视野或发生变化时，`fluidui.List`都会调用该行对应的函数。请参阅[列表、表单与数据](/experimental/fluidui/notes-app/)。

## 状态存储在属性中

`fluidui.Property`保存一个值。**绑定**将属性连接到小部件的某一项内容：属性发生变化时，该小部件会就地更新。

```go
name := fluidui.NewProperty("")

fluidui.Input().BindValue(name) // both ways: typing sets name, and setting name fills the field
fluidui.Text("").BindText(name) // one way: the text follows name
```

请在内容函数外创建属性；如果只有该窗口使用它们，也可以在内容函数内创建。两个窗口绑定到同一个属性时，使用的是同一个值，因此两者都会随之变化。

如果新值与旧值相等，`Set`不会执行任何操作。因此，不要修改指针或 map 所指向的内容后再次对其调用`Set`：系统不会收到任何通知。请创建一份包含更改的副本，然后对该副本调用`Set`。`Get`返回的切片是切片的副本，因此可以向其中追加内容，再对结果调用`Set`。

[状态与绑定](/experimental/fluidui/state/)介绍了其他绑定，以及根据其他值计算出的值。

## ID

大多数元素不需要 ID。FluidUI 根据小部件在树中的位置为其命名。当某些对象需要再次找到某个元素时，请使用`.ID(...)`为该元素指定 ID；这些对象可能是你的代码、另一个元素（例如用于打开对话框的按钮）、测试或 AI 智能体。

```go
const nameField = "name"

fluidui.Input().ID(nameField).Placeholder("Your name")
```

ID 在窗口内唯一。

## 操作与线程

窗口有一个负责绘制和处理输入的**UI 线程**。响应小部件有两种方式，它们在不同的位置运行。

| 编写的内容 | 运行位置 | 适用场景 |
| --- | --- | --- |
| `OnClick`, `OnChange` | 在 UI 线程上 | 快速完成的工作，例如设置属性或移动焦点 |
| `Do`, `DoWith` | 在 UI 线程之外，每个窗口一次执行一个操作，并按顺序执行 | 任何可能耗时或失败的工作：文件、网络、数据库 |

缓慢的`OnClick`会使窗口无响应。缓慢的操作不会使窗口无响应，但排在它后面的操作必须等待。操作返回的错误会显示给用户。

```go
fluidui.Button("Clear").OnClick(func() { name.Set("") })
fluidui.Button("Save").DoWith(fluidui.With(name, save))
```

`DoWith`会将按钮按下时的值传给你的函数。此处的`save`是一个`func(string) error`。

从任何 goroutine 设置属性都是安全的，因此操作或你自己的 goroutine 可以直接调用`Set`。对窗口本身的调用（例如`Focus`）应在 UI 线程上进行。从其他任何位置调用时，请将它们传给`Post`，如下节所示。请参阅[事件与操作](/experimental/fluidui/events/)。

## Element、Widget 与 UI

API 中会出现三个名称。大多数情况下只需使用第一个。

- <strong>`Element`</strong>描述要创建的内容。你使用它们构建元素树。
- <strong>`Widget`</strong>是元素背后的实时控件。它是公开的，但并不稳定，因此应优先使用绑定。
- <strong>`UI`</strong>是一个窗口的一组实时小部件。使用它可以通过 ID 操作小部件，或将工作调度到 UI 线程。

窗口打开时，`window.WithView`会向你提供该窗口的`UI`：

```go
var ui *fluidui.UI

content := window.Content(build, window.WithView(func(v *window.View) { ui = v.UI }))
```

之后，从操作中调用：

```go
ui.Post(func() { _ = ui.Focus(nameField) })
```

## 重新构建时

在`wails3 dev`下，保存 Go 文件会构建一个新程序并重新启动它。内容函数会在新程序中再次运行。旧程序停止前会移交其状态：具名属性，以及已输入、已选择和已滚动的内容。绑定属性会为该属性命名。有关能够恢复和无法恢复的内容，请参阅[在重新构建时保留状态](/experimental/fluidui/rebuild-state/)。

## 如果你熟悉 React、Flutter 或 SwiftUI

代码看起来很熟悉：由函数构建一棵树，但其行为有所不同。

| 你可能预期 | 在 FluidUI 中 |
| --- | --- |
| 状态更改时会再次运行的渲染函数、`build`函数或`body`函数 | 内容函数为每个窗口运行一次 |
| 框架比较元素树并更新不同之处 | 绑定直接更新其小部件 |
| 在组件内部声明的状态 | `Property`是普通的 Go 值：可将它保存在任意位置并作为参数传入 |
| 在渲染过程中重新计算派生值 | `fluidui.Computed`会跟随它所读取的值 |
| 使用元素树中的`if`显示某些内容 | 先构建它，再使用`BindVisible`显示或隐藏它 |

内容函数中的`if`或循环仍然有效。它决定窗口的初始内容，之后不会再次运行。

下一步：[布局](/experimental/fluidui/layout/)。
