---
title: "事件与操作"
description: "响应点击、变更和按键，在 UI 线程之外执行耗时工作，并报告错误。"
slug: "experimental/fluidui/events"
sourcePath: "experimental/fluidui/events.md"
---

有两种响应用户的方式。像`OnClick`这样的处理程序会立即在 UI 线程上运行。传给`Do`的操作则会排队等候，并在 UI 线程之外运行。

| | 运行位置 | 用途 |
| --- | --- | --- |
| `OnClick`、`OnChange`、`OnCommit` | UI 线程 | 快速变更：设置属性、打开某项内容 |
| `Do`、`DoWith` | 窗口的操作队列 | 可能阻塞的工作：保存文件、调用服务 |

UI 线程负责绘制窗口和处理输入。如果处理程序发生阻塞，窗口就会冻结。

## 处理程序

```go
fluidui.Button("Add one").OnClick(func() { count.Set(count.Get() + 1) })

fluidui.Input().OnChange(func(text string) { log.Println("typing:", text) })
fluidui.Input().OnCommit(func(text string) { log.Println("Enter:", text) })
fluidui.Checkbox().OnChange(func(on bool) { log.Println("ticked:", on) })
```

- `OnClick`接受一个`func()`。
- 每当值发生变化时，`OnChange`都会运行。它接受`func(string)`、`func(bool)`或`func(float64)`，具体取决于控件。选项卡接受`func(string)`，手风琴组件接受`func([]string)`。对于大多数控件，传入任何其他类型的函数都会引发 panic。
- 编辑结束时，`OnCommit`会运行：例如在单行字段中按 Enter，或松开滑块时。
- 有些元素有自己的处理程序，例如`OnScroll`、`OnOpenChange`和`OnFileDrop`。列表有`OnRow`。`OnFileDrop`和`OnRow`在操作队列中运行。

处理程序在**绑定写入新值**运行。在`OnChange`中，请使用参数。绑定到同一控件的属性仍保留旧值。操作则在写入后运行，因此读取到的是新值。

## 操作

```go
fluidui.Button("Save").Do(func() error {
	return saveFile(document.Get())
})
```

使用控件时，`Do`会运行其函数：例如点击按钮、在单行字段中按 Enter、松开滑块，或更改复选框、开关、选择控件等。对于像一行文本这样没有可执行操作的元素，使用它会导致错误。

- 每个窗口都有一个队列。操作按照发生顺序逐个运行。耗时操作不会冻结窗口，但排在它后面的操作需要等待。
- 如果操作运行10秒后仍未结束，系统会显示一条“仍在处理”的通知消息。操作会继续运行。
- 当已有256个操作等待时，新的操作会被拒绝。

操作会在实际运行时读取值，而此时用户可能已经输入了其他内容。`DoWith`获取的是按下按钮时的值：

```go
fluidui.Button("Save").DoWith(fluidui.With(title, func(text string) error {
	return saveFile(text)
}))
```

## 返回 UI

要从操作或任何 goroutine 中更改屏幕上显示的内容，请设置属性。绑定会完成其余工作。

对于无法用属性表达的操作，例如移动焦点，请使用`Post`。它会在 UI 线程上运行函数，并且可以从任何 goroutine 调用：

```go
ui.Post(func() { _ = ui.Focus(nameField) })
```

窗口关闭后，`Post`返回`false`。

### 从代码中访问窗口

`ui`是窗口的`*fluidui.UI`。`window.WithView`会在窗口显示前将它交给你：

```go
var ui *fluidui.UI

content := window.Content(form, window.WithView(func(v *window.View) {
	ui = v.UI
}))
```

每个窗口都有自己的实例，因此请为每个窗口使用各自的变量。

## 错误

从操作返回错误后，用户会看到一条标题为“操作失败”的通知消息，其中包含错误文本。后续操作仍会运行。操作发生 panic 时也会以同样的方式报告。

要自行处理失败，请设置`OnActionError`；如果已经通知用户，则返回`true`。返回`false`则保留通知消息。请在窗口显示前设置它：

```go
window.Content(form, window.WithView(func(v *window.View) {
	v.UI.OnActionError = func(failure *fluidui.ActionError) bool {
		log.Print(failure)
		status.Set("Could not save: " + failure.Err.Error())
		return true
	}
}))
```

它可以在任何 goroutine 上运行，因此只能在其中设置属性或调用`Post`。它还会收到10秒报告：`errors.Is(failure, fluidui.ErrActionStalled)`会告诉你收到的是哪一种。

像`OnClick`这样的处理程序不返回任何内容。请通过属性显示其中的失败。

非操作类工作（例如你自己创建的 goroutine）可以使用`ReportError`以相同方式报告错误；从任何 goroutine 调用它都是安全的。`ui`是窗口的 UI，获取方式参见[从代码中访问窗口](#heading-2)：

```go
go func() {
	if err := syncNow(); err != nil {
		ui.ReportError("sync", err) // OnActionError hears it, or a toast shows it
	}
}()
```

## 键盘快捷键

要添加运行自定义代码的快捷键，请将`KeyBindings`添加到窗口选项中：

```go
app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
	Title: "form", Width: 420, Height: 220,
	Content: content,
	KeyBindings: map[string]func(application.Window){
		"CmdOrCtrl+S": func(application.Window) {
			ui.Post(func() {
				ui.Enqueue(fluidui.Action{Name: "save", Run: save})
			})
		},
	},
})
```

按键绑定在自己的 goroutine 上运行，而不是在 UI 线程上运行。`Enqueue`会将工作放入与`Do`相同的队列，并且必须从 UI 线程调用，因此需要使用`Post`。`app.KeyBinding`和菜单加速键也可以使用。如果正在字段中输入按键，则交由该字段处理。

`UI.OnKey`会在 UI 线程上、窗口的按键绑定之前接收按键。处理完按键后返回`true`。请在`window.WithView`中设置它：

```go
v.UI.OnKey = func(key fluidui.Key, mods fluidui.Modifiers) bool {
	if key == fluidui.KeyF5 {
		refresh.Set(true)
		return true
	}
	return false
}
```

打开的菜单或对话框会优先接收按键，能够处理该按键的聚焦组件也是如此。对于 Enter 或 Backspace 等按键，返回`true`会使聚焦字段无法接收到该按键。

## Wails 事件

FluidUI 窗口无需通过事件更改显示内容：属性即可完成此操作。对于窗口之外发生的事情，仍可像在任何 Wails 应用程序中一样使用 Wails 事件。`app.Event.On`接收来自服务、其他窗口或网页的自定义事件，`OnWindowEvent`则接收窗口自身的事件，例如获得焦点：

```go
status := fluidui.NewProperty("Waiting")

app.Event.On("sync-finished", func(e *application.CustomEvent) {
	status.Set("Synced")
})

w := app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
	Title:   "events",
	Content: window.Content(func() fluidui.Element { return fluidui.Text("").BindText(status) }),
})
w.OnWindowEvent(events.Common.WindowFocus, func(*application.WindowEvent) {
	status.Set("Focused")
})
```

回调在自己的 goroutine 上运行，而不是在 UI 线程上运行，因此请像这里一样在其中设置属性，或使用`Post`。要通知其他对象，请从操作或处理程序中调用`app.Event.Emit("name", data)`。同一应用程序中的 Web 窗口也能收到该事件：请参阅[Web 与 FluidUI 窗口协同使用](/experimental/fluidui/windows/#web-and-fluidui-windows-together)。

## 耗时工作、进度与取消

`fluidui.Job`将耗时工作作为可取消的操作运行，并显示其进度。`job.Run`为`Do`创建操作。你的工作会获得一个可由`job.Cancel`终止的`context.Context`，以及一个设置`job.Progress`的函数，其取值范围为0到1。运行期间，`job.Running`为 true。请绑定这两个值。

取消按钮必须使用`OnClick`。如果使用操作，它会在队列中排到本应由它停止的工作之后。工作因取消而停止并返回上下文错误时，不算失败，因此不会显示通知消息。

此程序会模拟导出文件。先勾选复选框，即可查看失败效果。

<!-- compile: events -->
```go
package main

import (
	"context"
	"errors"
	"log"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

const failBox = "fail"

func main() {
	job := fluidui.NewJob()
	fail := fluidui.NewProperty(false)
	status := fluidui.NewProperty("Ready")
	idle := fluidui.Computed(job.Running, func(b bool) bool { return !b })

	export := job.Run(func(ctx context.Context, progress func(float64)) error {
		status.Set("Exporting")
		const steps = 20
		for step := 1; step <= steps; step++ {
			select {
			case <-ctx.Done():
				status.Set("Cancelled")
				return ctx.Err()
			case <-time.After(200 * time.Millisecond): // the slow part
			}
			if step == steps/2 && fail.Get() {
				status.Set("Failed")
				return errors.New("the disk is full")
			}
			progress(float64(step) / steps)
		}
		status.Set("Exported")
		return nil
	})

	exporter := func() fluidui.Element {
		return fluidui.FlexColumn(
			fluidui.Text("").BindText(status).FontSize(24),
			fluidui.NewProgress(0).BindNumber(job.Progress).Fluid(),
			fluidui.FlexRow(
				fluidui.Button("Export").BindEnabled(idle).Do(export),
				fluidui.Button("Cancel").Variant(fluidui.Outline).BindEnabled(job.Running).
					OnClick(job.Cancel),
			).Gap(8),
			fluidui.FlexRow(
				fluidui.Checkbox().ID(failBox).BindChecked(fail),
				fluidui.NewLabel("Make it fail").For(failBox),
			).Gap(8),
		).Padding(24).Gap(12)
	}

	app := application.New(application.Options{
		Name: "export",
		Mac:  application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
	})
	app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
		Title: "export", Width: 420, Height: 260,
		Content: window.Content(exporter),
	})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
```

- 工作在 UI 线程之外运行，因此可以等待，而窗口仍能保持响应。
- 运行期间，`job.Running`会启用**取消**，`idle`则会禁用**导出**。
- 工作通过`select`等待，因此会立即检测到取消，而不必等到下一步之后。
- 返回的错误会变成通知消息。取消则不会。

作业是一项操作，因此它运行时，窗口的后续操作需要等待；十秒后，还会显示一条“仍在处理”的通知消息说明情况。这就是`idle`禁用**导出**的原因：再次按下按钮会使第二次操作进入队列等待，并在第一次完成后再次导出。关闭窗口不会取消工作：如果应在窗口关闭时停止工作，请调用`job.Cancel`。

不应阻塞其他操作的工作可以放入你自己的 goroutine 中，并从`OnClick`启动。如上所述，请使用`ReportError`报告其中的错误。

下一篇：[列表、表单与数据](/experimental/fluidui/notes-app/)
