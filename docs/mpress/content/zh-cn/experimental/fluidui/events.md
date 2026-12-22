---
title: "事件与操作"
description: "响应点击、值变更和按键事件，在 UI 线程之外执行耗时任务，并报告错误。"
slug: "experimental/fluidui/events"
sourcePath: "experimental/fluidui/events.md"
---

响应用户操作有两种方式。`OnClick`等处理程序会立即在 UI 线程上运行。传给`Do`的操作则会等待轮到自己，并在 UI 线程之外运行。

| | 运行位置 | 适用场景 |
| --- | --- | --- |
| `OnClick`, `OnChange`, `OnCommit` | UI 线程 | 快速变更：设置属性、打开内容 |
| `Do`, `DoWith` | 窗口的操作队列 | 可能阻塞的任务：保存文件、调用服务 |

UI 线程负责绘制窗口和处理输入。如果处理程序发生阻塞，窗口就会冻结。

## 处理程序

```go
fluidui.Button("Add one").OnClick(func() { count.Set(count.Get() + 1) })

fluidui.Input().OnChange(func(text string) { log.Println("typing:", text) })
fluidui.Input().OnCommit(func(text string) { log.Println("Enter:", text) })
fluidui.Checkbox().OnChange(func(on bool) { log.Println("ticked:", on) })
```

- `OnClick`接受一个`func()`。
- 每次值发生变化时，`OnChange`都会运行。它接受与控件匹配的`func(string)`、`func(bool)`或`func(float64)`。选项卡接受`func(string)`，手风琴组件接受`func([]string)`。对于大多数控件，传入任何其他类型的函数都会导致 panic。
- 编辑结束时，`OnCommit`会运行，例如在单行字段中按 Enter，或松开滑块时。
- 有些元素拥有自己的处理程序，例如`OnScroll`、`OnOpenChange`和`OnFileDrop`。列表具有`OnRow`。`OnFileDrop`和`OnRow`在操作队列上运行。

处理程序会在**绑定写入新值**运行。在`OnChange`中，请使用传入的参数。绑定到同一控件的属性仍保存旧值。操作在写入后运行，因此读取的是新值。

## 操作

```go
fluidui.Button("Save").Do(func() error {
	return saveFile(document.Get())
})
```

使用控件时，`Do`会运行其函数，例如点击按钮、在单行字段中按 Enter、松开滑块，或者更改复选框、开关、选择框等控件。若元素没有可执行的操作（例如一行文本），则会报错。

- 每个窗口都有一个队列。操作按照发生顺序逐个运行。耗时操作不会冻结窗口，但排在它后面的操作必须等待。
- 操作运行超过10秒后，会显示标题为“仍在处理”的提示消息。该操作会继续运行。
- 有256个操作正在等待时，新的操作会被拒绝。

操作在运行时读取值，而此时用户可能已经输入了其他内容。`DoWith`获取的是按下按钮时的值：

```go
fluidui.Button("Save").DoWith(fluidui.With(title, func(text string) error {
	return saveFile(text)
}))
```

## 返回 UI 线程

要从操作或任何 goroutine 中更改屏幕内容，请设置属性。绑定会完成其余工作。

对于属性无法表达的操作（例如移动焦点），请使用`Post`。它会在 UI 线程上运行函数，并且可以从任何 goroutine 调用：

```go
ui.Post(func() { _ = ui.Focus(nameField) })
```

窗口关闭后，`Post`返回`false`。

### 从代码中访问窗口

`ui`是窗口的`*fluidui.UI`。`window.WithView`会在窗口显示之前将其传给你：

```go
var ui *fluidui.UI

content := window.Content(form, window.WithView(func(v *window.View) {
	ui = v.UI
}))
```

每个窗口都有自己的实例，因此请为每个窗口使用各自的变量。

## 错误

从操作返回错误后，用户会看到标题为“操作未成功”的提示消息，其中包含错误文本。后续操作仍会运行。操作发生 panic 时也会以相同方式报告。

要自行处理失败，请设置`OnActionError`，并返回`true`以表示你已通知用户。返回`false`则保留提示消息。请在窗口显示之前设置它：

```go
window.Content(form, window.WithView(func(v *window.View) {
	v.UI.OnActionError = func(failure *fluidui.ActionError) bool {
		log.Print(failure)
		status.Set("Could not save: " + failure.Err.Error())
		return true
	}
}))
```

它可以在任何 goroutine 上运行，因此只能在其中设置属性或调用`Post`。它也会收到10秒报告：`errors.Is(failure, fluidui.ErrActionStalled)`会告诉你具体是哪一种。

`OnClick`等处理程序没有返回值。请通过属性显示其失败信息。

非操作类工作（例如你自己启动的 goroutine）也可以用同样的方式通过`ReportError`报告错误；从任何 goroutine 调用它都是安全的。`ui`是窗口的 UI，可通过[从代码中访问窗口](#heading-2)：

```go
go func() {
	if err := syncNow(); err != nil {
		ui.ReportError("sync", err) // OnActionError hears it, or a toast shows it
	}
}()
```

## 键盘快捷键

若要添加运行自定义代码的快捷键，请将`KeyBindings`添加到窗口选项中：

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

按键绑定在自己的 goroutine 上运行，而不是在 UI 线程上运行。`Enqueue`会将任务放入与`Do`相同的队列，并且必须从 UI 线程调用，因此需要使用`Post`。`app.KeyBinding`和菜单快捷键也同样有效。正在输入到字段中的按键会交由该字段处理。

`UI.OnKey`会先于窗口的按键绑定在 UI 线程上接收按键。处理完按键后返回`true`。请在`window.WithView`中设置它：

```go
v.UI.OnKey = func(key fluidui.Key, mods fluidui.Modifiers) bool {
	if key == fluidui.KeyF5 {
		refresh.Set(true)
		return true
	}
	return false
}
```

打开的菜单或对话框会优先收到按键，能够处理该按键的聚焦部件也是如此。对于 Enter 或 Backspace 等按键，返回`true`会使聚焦字段无法再收到该按键。

## 耗时任务、进度与取消

`fluidui.Job`将耗时工作作为可取消的操作运行，并显示其进度。`job.Run`为`Do`创建该操作。你的工作会获得一个由`job.Cancel`终止的`context.Context`，以及一个用于设置`job.Progress`（范围为0到1）的函数。运行期间，`job.Running`为 true。请绑定这两者。

取消按钮必须使用`OnClick`。如果使用操作，它会在队列中排到其本应停止的工作之后。工作因取消而停止并返回上下文错误时，不视为失败，因此不会显示 toast 通知。

此程序会模拟导出文件。先勾选复选框即可查看失败效果。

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
- 运行期间，`job.Running`会启用**取消**，而`idle`会禁用**导出**。
- 工作使用`select`等待，因此能立即检测到取消，而不必等到下一步之后。
- 返回的错误会转为 toast 通知；取消则不会。

作业是一项操作，因此在其运行期间，窗口中后续的操作会等待；十秒后，还会显示一条“仍在工作”的提示消息来说明这一情况。因此，`idle`会禁用**导出**：再次按下会使操作进入队列等待，并在第一次导出完成后再次导出。关闭窗口不会取消该工作；如果关闭窗口时应停止工作，请调用`job.Cancel`。

不应阻塞其他操作的工作可以放入你自己创建的 goroutine 中，并从`OnClick`启动。请像上文一样使用`ReportError`报告其错误。

下一篇：[列表、表单与数据](/experimental/fluidui/notes-app/)
