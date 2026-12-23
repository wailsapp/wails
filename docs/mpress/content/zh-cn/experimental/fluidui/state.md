---
title: "状态与绑定"
description: "属性、派生值与绑定：FluidUI 窗口如何保持最新状态。"
slug: "experimental/fluidui/state"
sourcePath: "experimental/fluidui/state.md"
---

你传给`window.Content`的函数会在第一帧之前为每个窗口运行一次。发生变化时，FluidUI 不会再次运行该函数。你应将组件绑定到某个值；当值发生变化时，绑定会就地更新该组件。

因此，在构建树时读取的值会保持当时的状态。`fluidui.Text(name.Get())`显示窗口打开时的名称，而`fluidui.Text("").BindText(name)`会随名称变化。

## 属性

`fluidui.Property`保存任意类型的一个值：

```go
count := fluidui.NewProperty(0)

count.Set(5)
n := count.Get() // 5
```

- `Set`存储该值并通知所有观察者。将值设为与当前值相等的值不会产生任何效果。
- 可以安全地从任何 goroutine 使用它。绑定会替你将更改转到 UI 线程。
- `NewProperty`、`Set`和`Get`会复制切片。之后修改原切片不会改变该属性。
- 这是浅拷贝。映射、指针以及切片元素所指向的任何内容都与该属性共享。

先执行`Get`再执行`Set`是两个步骤。如果两个 goroutine 都以这种方式将计数加一，其中一次加法可能会丢失。`Update`将读取和写入作为一个步骤执行，可安全地从任何 goroutine 调用：

```go
count.Update(func(n int) int { return n + 1 })
```

该函数会在属性锁定期间运行，因此应尽快完成，并且不要在其中使用同一属性。

### 观察属性

每次发生更改后，`Watch`都会调用你的函数。它会返回一个用于停止观察的函数：

```go
cancel := count.Watch(func(n int) {
	log.Println("count is now", n)
})
defer cancel()
```

- 开始观察时，不会针对属性当时已有的值调用该函数。
- 该函数在调用`Set`的 goroutine 上运行。如果值由控件写入，该 goroutine 就是 UI 线程。请让该函数快速完成，并且不要在其中操作组件。
- 如果多个 goroutine 设置该属性，调用的到达顺序可能与发生顺序不同。需要最新值时，请调用`Get`。

要在屏幕上显示值，无需使用`Watch`。直接绑定该值即可。

## Ref

`fluidui.Ref[T]`可以是任何可绑定的对象：

```go
type Ref[T any] interface {
	Get() T
	Set(T)
	Watch(func(T)) (cancel func())
}
```

通常使用`*fluidui.Property`。`Computed`、`Mapped`、`FieldOf`和`Lens`的返回值也是`Ref`，`fluidui.Nav`同样如此。你可以自行实现，例如存储在数据库中的值。其`Set`不应将相等的值通知给观察者。

## 派生值

`fluidui.Computed`根据另一个值计算出一个值。`Computed2`以同样的方式根据两个值进行计算：

```go
summary := fluidui.Computed(count, func(n int) string {
	return fmt.Sprintf("%d items", n)
})
greeting := fluidui.Computed2(first, last, func(a, b string) string {
	return "Hello, " + a + " " + b
})
```

- 结果是一个只能读取、不能写入的`Ref`。其`Set`不会产生任何效果。
- 当有对象绑定或观察该值时，每当源发生变化，它都会重新计算该值，并且仅在结果不同时传递结果。没有对象观察时，它会在你调用`Get`时计算该值。
- 该函数在设置源或请求值的 goroutine 上运行。它应当只执行计算。不要在其中设置属性或操作组件。

## 将值显示为另一种类型

`fluidui.Mapped`以另一种类型双向呈现`Ref`，且不保留副本。你可以通过这种方式将自定义类型传给控件：

```go
type Mode string

mode := fluidui.NewProperty(Mode("light"))
choice := fluidui.Mapped(mode,
	func(m Mode) string { return string(m) },
	func(s string) Mode { return Mode(s) })
```

将`choice`绑定到`Select`，选择一个条目就会设置`mode`。对于只读值，请将`nil`作为最后一个参数传入。

要编辑结构体的一个字段，请使用`fluidui.FieldOf`。如果无法取得字段的地址，请使用作用相同的`fluidui.Lens`：向它提供一个读取该部分的函数，以及一个返回修改该部分后的完整值的函数。

## 绑定到元素

以下各项都是元素的方法。它接受所示类型的`Ref`。

| 方法 | 值 | 元素 | 方向 |
| --- | --- | --- | --- |
| `BindText` | `string` | 文本和排版、标签、徽章、按钮、切换按钮、键盘按键、警告、下拉按钮、文本区域、文本视图、Markdown 视图 | 显示 |
| `BindValue` | `string` | 输入框、文本区域、提示输入框、选择框、单选组、切换组、标签页、组合框、命令、OTP 输入框、分页、面包屑、树视图、侧边栏、日期选择器、日历、时间选择器、手风琴 | 双向 |
| `BindValue` | `string` | 下拉菜单、上下文菜单 | 写入每次选择 |
| `BindChecked` | `bool` | 复选框、开关、切换按钮 | 双向 |
| `BindNumber` | `float64` | 滑块、轮播 | 双向 |
| `BindNumber` | 从0到1的`float64` | 进度条 | 显示 |
| `BindItems` | `[]string` | 选择框、下拉菜单、上下文菜单、组合框、命令 | 显示 |
| `BindItems` | `[]string` | 标签输入框 | 双向 |
| `BindOptions` | `[]fluidui.SelectOption` | 选择框、下拉菜单、上下文菜单 | 显示 |
| `BindEnabled` | `bool` | 任意元素 | 显示 |
| `BindVisible` | `bool` | 任意元素；打开和关闭对话框或其他叠加层 | 显示 |
| `BindOpen` | `bool` | 对话框、警告对话框、面板、抽屉、弹出框、悬停卡片、可折叠区域、手风琴 | 双向 |
| `BindTitle` | `string` | 对话框、警告对话框、工作表、弹出框、悬停卡片（抽屉的标题取自`DrawerOptions`） | 显示 |
| `BindDescription` | `string` | 对话框、警告对话框、工作表、弹出框、悬停卡片 | 显示 |
| `BindError` | `string` | 表单中的输入框、文本区域、日期选择器或时间选择器；空值会将其清除 | 显示 |
| `BindImage` | `string`，即图像源 | 图像、头像 | 显示 |
| `BindMorphState` | `string` | 具有变形状态的元素 | 显示 |
| `BindMotionVariant` | `string` | 具有`WithMotion`的元素；在`WithMotion`之后调用它 | 显示 |

- 日期是`YYYY-MM-DD`，时间是`HH:MM:SS`。多个日期、切换项或手风琴分区表示为一个以逗号分隔的字符串。
- 获得焦点的文本字段会保留用户正在输入的内容。它会在失去焦点或用户下次编辑时采用新值。
- 绑定元素无法显示的内容会导致错误，并且窗口不会打开。
- 颜色选择器不是元素。它有自己的`BindValue`方法。

## 窗口打开后进行绑定

`fluidui.Bind`连接已位于窗口中的组件。它需要窗口的`*fluidui.UI`、组件 ID、`Ref`，以及一个用于指明要更改内容的`Target`。请在 UI 线程上调用它：

```go
_, err := fluidui.Bind(ui, "status", status, fluidui.Target[string]{Name: "text"})
```

它返回一个用于解除绑定的函数；如果 ID 未知或控件无法显示该目标，则返回错误。[事件和操作](/experimental/fluidui/events/#reach-the-window-from-your-code)介绍了如何获取`ui`。

## 表单

要编辑结构体，请将每个控件绑定到某个属性的`fluidui.FieldOf`，并将它们放入`fluidui.FormOf`中，由后者校验并提交整个值。请参阅[列表、表单和数据](/experimental/fluidui/notes-app/)。

## 名称和机密信息

`Named`可在`wails3 dev`下的重新构建过程中保留属性值，而`MarkSecret`可使其不出现在开发录制中。请参阅[在重新构建过程中保留状态](/experimental/fluidui/rebuild-state/)。

## 完整程序

按下按钮进行计数。取消勾选复选框可隐藏计数。

<!-- compile: state -->
```go
package main

import (
	"fmt"
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

const showBox = "show"

func main() {
	count, show := fluidui.NewProperty(0), fluidui.NewProperty(true)
	label := fluidui.Computed(count, func(n int) string {
		return fmt.Sprintf("Pressed %d times", n)
	})
	counter := func() fluidui.Element {
		return fluidui.FlexColumn(
			fluidui.Text("").BindText(label).BindVisible(show).FontSize(24),
			fluidui.Button("Add one").OnClick(func() {
				count.Set(count.Get() + 1)
			}),
			fluidui.FlexRow(
				fluidui.Checkbox().ID(showBox).BindChecked(show),
				fluidui.NewLabel("Show the count").For(showBox),
			).Gap(8),
		).Padding(24).Gap(12)
	}

	app := application.New(application.Options{
		Name: "counter",
		Mac:  application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
	})
	app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
		Title: "counter", Width: 420, Height: 220,
		Content: window.Content(counter),
	})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
```

- `count`和`show`是状态。`label`派生自`count`，因此无需另行让两者保持同步。
- 按钮只更改`count`。文本会随之更新。
- 按下复选框时，它会写入`show`；`BindVisible`则隐藏或显示文本。
- 将`NewLabel`与`For`一起使用，会使这些文字成为复选框的一部分：按下文字即可勾选复选框。

## 常见错误

- **在构建树时读取值。**`.Disabled(busy.Get())`只会确定一次。请将`BindEnabled`与`Ref`配合使用。
- <strong>更改`Get`返回的内容后就此停止。</strong>属性尚未收到通知。请调用`Set`。
- <strong>就地更改映射或指针指向的结构体，然后以它为参数调用`Set`。</strong>该属性已经持有此映射或指针，因此两者相等，不会通知任何一方。指针切片也是如此。请改为创建新值：

  ```go
  next := maps.Clone(scores.Get())
  next["Ada"] = 10
  scores.Set(next)
  ```

- <strong>在`Watch`或`Computed`函数中执行耗时操作。</strong>它们会在调用`Set`的 goroutine 上运行；该 goroutine 可能是 UI 线程，这会导致窗口冻结。

下一篇：[事件和操作](/experimental/fluidui/events/)
