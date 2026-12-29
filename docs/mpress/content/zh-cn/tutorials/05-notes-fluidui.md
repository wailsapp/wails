---
title: "使用 FluidUI 和 Go 构建笔记应用"
description: "仅用一个 Go 文件手写一款由 GPU 绘制、使用 SQLite 存储且没有 Web 前端的笔记应用"
slug: "tutorials/05-notes-fluidui"
sourcePath: "tutorials/05-notes-fluidui.md"
---

在本教程中，你将仅用一个 Go 文件编写一款笔记应用。它没有 HTML、JavaScript，也没有 Web 视图：每个控件都由 GPU 绘制，而你的 Go 代码就是完整的界面。

![完成后的笔记应用](/assets/tutorials/notes-fluidui/finished.png)

@note{type="caution" title="实验性功能"}
FluidUI 是一项需要主动启用的实验性功能。请先[将其启用](/experimental/fluidui/#turn-it-on)，再继续本教程。

@end

@note{type="tip"}
如需查看一步完成、将数据保存到 JSON 文件的类似应用，请参阅[列表、表单和数据](/experimental/fluidui/notes-app/)。如需在不编写 Go 代码的情况下创建此类应用，请参阅[从数据文件创建笔记应用](/experimental/constructor/notes-app/)。

@end

## 你将构建什么

- 左侧是笔记列表，右侧是用于编辑笔记的表单
- 新建、保存和删除功能
- 使用 SQLite 存储，但无需编写 SQL
- 可交付给他人的打包应用
- iOS 和 Android 上的同一个应用

## 你将学到什么

- 为什么一个结构体就足以表示行、表单和存储的记录
- 属性如何将状态连接到控件
- 动作如何让耗时工作远离界面
- Wails 应用的组成方式：`application.New`、来自`app.Window`的窗口，以及`app.Run`
- 如何让同一种布局同时适配窗口和手机
- 如何像智能体一样从终端查看应用

## 安装 FluidUI

你需要安装 [Go 1.26](https://go.dev/dl/) 或更高版本、Git，以及系统所需的其他组件。安装`wails3`。下一步使用 FluidUI 模板创建项目时，FluidUI 就会为该项目启用，具体如[启用方法](/experimental/fluidui/#turn-it-on)所述：

@tabs{sync-key="platform"}
[macOS]
你还需要通过`xcode-select --install`安装 Xcode 命令行工具。

```bash
export PATH="$(go env GOPATH)/bin:$PATH"
go install github.com/wailsapp/wails/v3/cmd/wails3@latest
wails3 version
```

[Windows]
在 PowerShell 中：

```powershell
$env:Path = "$(go env GOPATH)\bin;$env:Path"
go install github.com/wailsapp/wails/v3/cmd/wails3@latest
wails3 version
```

[Linux]
你还需要 C 编译器，以及 GTK 4和 WebKitGTK 6.0开发包。在 Ubuntu 或 Debian 上运行：`sudo apt install build-essential pkg-config libgtk-4-dev libwebkitgtk-6.0-dev`。

```bash
export PATH="$(go env GOPATH)/bin:$PATH"
go install github.com/wailsapp/wails/v3/cmd/wails3@latest
wails3 version
```

@end

如果`wails3`输出了任何意外内容，可能是旧版`wails3`在`PATH`中的位置排在新版之前；`which -a wails3`（PowerShell 中为`where.exe wails3`）会按尝试顺序显示所有副本。

@note{type="tip" title="在没有 GPU 的虚拟机中"}
在 Windows 或 Linux 上，请在你使用的每个终端中运行`export WAILS_FLUIDUI_SOFTWARE=1`，否则应用程序会停止运行并说明原因。在 PowerShell 中，对应的命令是`$env:WAILS_FLUIDUI_SOFTWARE = "1"`。

@end

## 构建应用

@steps
### 创建项目

按名称指定 Go 模板。如果没有`-t`，`wails3 init`会创建 Web 前端。

```bash
wails3 init -n notes -t fluid-starter
cd notes
wails3 dev
```

首次运行时，它会准备渲染器并编译工具包，因此需要一两分钟。随后会打开一个窗口并询问你的姓名。输入一个名字，然后按**问候**。

![初始应用](/assets/tutorials/notes-fluidui/hello.png)

让`wails3 dev`继续运行。每次保存`.go`文件时，它都会重新构建并重启应用。如果代码无法编译，错误会显示在终端中，而应用会保持打开，直到你修复错误。

打开`main.go`。这一个文件就是整个应用。

### 显示笔记列表

将`main.go`中的所有内容替换为以下代码，然后保存：

<!-- compile: list -->
```go
package main

import (
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

// Note is the only shape in this application.
type Note struct {
	ID    string
	Title string
	Body  string
}

func noteID(n Note) string { return n.ID }

func noteRow(n Note) fluidui.Element {
	return fluidui.FlexColumn(
		fluidui.Text(n.Title).Weight(600),
		fluidui.Text(n.Body).FontSize(12),
	).Gap(2)
}

func notes() fluidui.Element {
	rows := fluidui.NewProperty([]Note{
		{ID: "1", Title: "Shopping", Body: "Milk and eggs"},
		{ID: "2", Title: "Shopping", Body: "Bread"},
		{ID: "3", Title: "Ideas", Body: "Write a notes app"},
	})

	return fluidui.FlexRow(
		fluidui.FlexColumn(
			fluidui.List(rows, noteRow).Key(noteID).Grow(1),
		).Width(fluidui.Px(280)).NoShrink().Gap(8).Padding(12),
	)
}

func main() {
	app := application.New(application.Options{
		Name: "Notes",
		Mac:  application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
	})
	app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
		Title: "Notes", Width: 900, Height: 600,
		Content: window.Content(notes),
	})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
```

![列表中的三条笔记](/assets/tutorials/notes-fluidui/list.png)

从`main`开始，因为每个 Wails 应用都采用相同的方式。`application.New`用于创建应用；应用拥有窗口内容以外的一切，包括名称、菜单、对话框、服务和事件。窗口由`app.Window`创建，而`NewFluidUIWindow`会请求创建一个具有指定标题和尺寸的窗口。`app.Run`启动应用，并持续运行直至应用退出；在 macOS 上，它不会返回。在 macOS 上，除非应用明确要求不这样做，否则关闭最后一个窗口后应用仍会继续运行，而`Mac`所在的代码行就是提出该要求。Windows 和 Linux 上的应用会自行退出。

窗口显示的内容由`window.Content`定义。它接收你的函数；该函数会在第一帧之前运行，并返回窗口中的所有内容。

`fluidui.Property`表示状态，可安全地在任意 goroutine 中使用。每个控件都是一个`Element`：先调用构造函数，再链式调用修饰方法。布局采用 flexbox，因此`FlexRow`会将其子项并排放置，而`Grow(1)`会将剩余高度分配给列表。

`fluidui.List`为每条笔记绘制一个`Element`，且只有视图中的行才会存在，因此一万条笔记的开销与一屏笔记相同。`Key`指定如何标识一行。因此，即使两条笔记的标题都叫“购物”，它们也仍是两条不同的笔记。

### 在表单中编辑笔记

再次替换`main.go`。以下代码添加了`current`（当前正在编辑的笔记）以及用于编辑它的表单：

<!-- compile: form -->
```go
package main

import (
	"log"
	"slices"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

// Note is the only shape in this application.
type Note struct {
	ID    string
	Title string
	Body  string
}

func noteID(n Note) string { return n.ID }

func noteRow(n Note) fluidui.Element {
	return fluidui.FlexColumn(
		fluidui.Text(n.Title).Weight(600),
		fluidui.Text(n.Body).FontSize(12),
	).Gap(2)
}

func notes() fluidui.Element {
	rows := fluidui.NewProperty([]Note{
		{ID: "1", Title: "Shopping", Body: "Milk and eggs"},
		{ID: "2", Title: "Shopping", Body: "Bread"},
		{ID: "3", Title: "Ideas", Body: "Write a notes app"},
	})
	current := fluidui.NewProperty(Note{})
	title := fluidui.FieldOf(current, func(n *Note) *string { return &n.Title })
	body := fluidui.FieldOf(current, func(n *Note) *string { return &n.Body })

	save := func(n Note) error {
		all := slices.Clone(rows.Get())
		i := slices.IndexFunc(all, func(o Note) bool { return o.ID == n.ID })
		if i < 0 {
			all = append(all, n)
		} else {
			all[i] = n
		}
		rows.Set(all)
		return nil
	}

	return fluidui.FlexRow(
		fluidui.FlexColumn(
			fluidui.List(rows, noteRow).Key(noteID).Select(current).Grow(1),
		).Width(fluidui.Px(280)).NoShrink().Gap(8).Padding(12),
		fluidui.FormOf(current, save,
			fluidui.Field(fluidui.Input().BindValue(title)).Label("Title").Required(),
			fluidui.Field(fluidui.Textarea().BindValue(body).Height(fluidui.Px(320))).Label("Note"),
			fluidui.FlexRow(fluidui.Button("Save")),
		).Grow(1).Padding(24),
	)
}

func main() {
	app := application.New(application.Options{
		Name: "Notes",
		Mac:  application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
	})
	app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
		Title: "Notes", Width: 900, Height: 600,
		Content: window.Content(notes),
	})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
```

按第二个“购物”行。表单会显示“面包”。修改内容并按**保存**，对应行也会随之更新。清空标题并按**保存**，字段就会说明为什么无法保存。

![表单中打开的一条笔记](/assets/tutorials/notes-fluidui/form.png)

`Select`将选中的行复制到`current`中。`current`是一份草稿：输入内容会更改它，而列表在`save`运行之前不会发生变化。

`fluidui.FieldOf`将结构体的一个字段表示为控件可以绑定的内容，因此在**标题**中输入内容会更改`Title`，但不会影响`Body`。`BindValue`在两个方向上连接控件。

`fluidui.FormOf`是基于`current`的表单。验证只需`Required`。表单最后一个默认按钮会提交表单，在单行字段中按 Enter 也有相同效果；`save`会接收提交那一刻的笔记内容。

### 新建和删除

再次替换`main.go`：

<!-- compile: actions -->
```go
package main

import (
	"log"
	"slices"
	"strconv"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

// Note is the only shape in this application.
type Note struct {
	ID    string
	Title string
	Body  string
}

func noteID(n Note) string { return n.ID }

func noteRow(n Note) fluidui.Element {
	return fluidui.FlexColumn(
		fluidui.Text(n.Title).Weight(600),
		fluidui.Text(n.Body).FontSize(12),
	).Gap(2)
}

func notes() fluidui.Element {
	rows := fluidui.NewProperty([]Note{
		{ID: "1", Title: "Shopping", Body: "Milk and eggs"},
		{ID: "2", Title: "Shopping", Body: "Bread"},
		{ID: "3", Title: "Ideas", Body: "Write a notes app"},
	})
	current := fluidui.NewProperty(Note{})
	title := fluidui.FieldOf(current, func(n *Note) *string { return &n.Title })
	body := fluidui.FieldOf(current, func(n *Note) *string { return &n.Body })
	editing := fluidui.Computed(current, func(n Note) bool { return n.ID != "" })
	idle := fluidui.Computed(current, func(n Note) bool { return n.ID == "" })

	save := func(n Note) error {
		all := slices.Clone(rows.Get())
		i := slices.IndexFunc(all, func(o Note) bool { return o.ID == n.ID })
		if i < 0 {
			all = append(all, n)
		} else {
			all[i] = n
		}
		rows.Set(all)
		return nil
	}
	remove := func(n Note) error {
		rows.Set(slices.DeleteFunc(slices.Clone(rows.Get()), func(o Note) bool { return o.ID == n.ID }))
		return nil
	}

	return fluidui.FlexRow(
		fluidui.FlexColumn(
			fluidui.Button("New note").OnClick(func() {
				current.Set(Note{ID: strconv.FormatInt(time.Now().UnixNano(), 36)})
			}),
			fluidui.List(rows, noteRow).Key(noteID).Select(current).Grow(1),
		).Width(fluidui.Px(280)).NoShrink().Gap(8).Padding(12),
		fluidui.Text("Choose a note, or start a new one.").BindVisible(idle).Grow(1).Padding(24),
		fluidui.FormOf(current, save,
			fluidui.Field(fluidui.Input().BindValue(title)).Label("Title").Required(),
			fluidui.Field(fluidui.Textarea().BindValue(body).Height(fluidui.Px(320))).Label("Note"),
			fluidui.FlexRow(
				fluidui.Button("Save"),
				fluidui.Button("Delete").Variant(fluidui.Destructive).DoWith(fluidui.With(current, remove)),
			).Gap(8),
		).BindVisible(editing).Grow(1).Padding(24),
	)
}

func main() {
	app := application.New(application.Options{
		Name: "Notes",
		Mac:  application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
	})
	app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
		Title: "Notes", Width: 900, Height: 600,
		Content: window.Content(notes),
	})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
```

按**新建笔记**，填写内容并保存。然后选中它并按**删除**。

![未选择任何内容时的应用](/assets/tutorials/notes-fluidui/actions.png)

`fluidui.Computed`会派生一个值并使其保持最新。这里，它决定显示表单还是提示。新笔记会立即获得 ID，但尚未加入列表，因为键与任何行都不匹配的值不会选中任何内容。删除选中的行会清空`current`，从而重新显示提示。

动作会按顺序逐个运行，并且不在 UI 线程上运行。因此，`save`和`remove`无需加锁即可读取并设置`rows`，而且无论它们耗时多久都可以。`DoWith`和`fluidui.With`会将在你按下按钮时的笔记内容传给**删除**。

如果动作返回错误，应用会通过浮层通知显示该错误。

### 将笔记存入数据库

关闭应用后，笔记就会消失。将`main.go`替换为以下代码来解决这个问题：

<!-- compile: data -->
```go
package main

import (
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/data"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

// Note is the form, the row, the action's argument and the stored record.
type Note struct {
	ID    string
	Title string
	Body  string
}

func noteID(n Note) string { return n.ID }

func noteRow(n Note) fluidui.Element {
	return fluidui.FlexColumn(
		fluidui.Text(n.Title).Weight(600),
		fluidui.Text(n.Body).FontSize(12),
	).Gap(2)
}

func notes() fluidui.Element {
	db, err := data.OpenApp("notes")
	if err != nil {
		log.Fatal(err)
	}
	store, err := data.Open[Note](db)
	if err != nil {
		log.Fatal(err)
	}
	rows, err := store.Rows(data.OrderBy("Title"))
	if err != nil {
		log.Fatal(err)
	}

	current := fluidui.NewProperty(Note{})
	title := fluidui.FieldOf(current, func(n *Note) *string { return &n.Title })
	body := fluidui.FieldOf(current, func(n *Note) *string { return &n.Body })
	editing := fluidui.Computed(current, func(n Note) bool { return n.ID != "" })
	idle := fluidui.Computed(current, func(n Note) bool { return n.ID == "" })

	return fluidui.FlexRow(
		fluidui.FlexColumn(
			fluidui.Button("New note").OnClick(func() {
				current.Set(Note{ID: data.NewID()})
			}),
			fluidui.List(rows, noteRow).Key(noteID).Select(current).Grow(1),
		).Width(fluidui.Px(280)).NoShrink().Gap(8).Padding(12),
		fluidui.Text("Choose a note, or start a new one.").BindVisible(idle).Grow(1).Padding(24),
		fluidui.FormOf(current, store.Put,
			fluidui.Field(fluidui.Input().BindValue(title)).Label("Title").Required(),
			fluidui.Field(fluidui.Textarea().BindValue(body).Height(fluidui.Px(320))).Label("Note"),
			fluidui.FlexRow(
				fluidui.Button("Save"),
				fluidui.Button("Delete").Variant(fluidui.Destructive).DoWith(fluidui.With(current, store.Delete)),
			).Gap(8),
		).BindVisible(editing).Grow(1).Padding(24),
	)
}

func main() {
	app := application.New(application.Options{
		Name: "Notes",
		Mac:  application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
	})
	app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
		Title: "Notes", Width: 900, Height: 600,
		Content: window.Content(notes),
	})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
```

`pkg/data`是新增的导入项，因此`go.mod`需要相应的驱动程序。在第二个终端中进入同一文件夹，然后运行一次以下命令：

```bash
go mod tidy
```

`wails3 dev`会检测到`go.mod`的变化并重新构建。在使用旧版`wails3`创建的项目中，它只监视 Go 文件，因此请再次保存`main.go`。应用启动时会显示空列表。添加一条笔记，关闭窗口后再次运行应用，这条笔记仍会保留。

将此步骤与上一步比较。`save`和`remove`已不复存在，示例数据也一样。结构体就是架构：`data.Open`会创建表或添加新增内容，无需编写 SQL。`store.Rows`是一个实时列表，像其他任何属性一样进行绑定，因此每次写入后列表都会随之更新。`store.Put`和`store.Delete`的形式与`FormOf`和`With`所接受的形式一致，因此可以直接接入。

`data.OpenApp("notes")`会将`data.db`保存在用户配置文件夹中，而不是应用程序旁边，因为应用程序所在的位置可能不可写。它是用纯 Go 实现的 SQLite，因此不会向构建中添加 C 库；从未导入`pkg/data`的项目也不会包含它。

### 更改外观

只有一套部件。皮肤会改变它们的外观和动态效果，但绝不会改变其行为。外观属于内容而非窗口，因此它是`window.Content`的一个选项。将`"github.com/wailsapp/wails/v3/pkg/fluidui/skins"`添加到导入中，然后将`main`替换为以下内容：

<!-- compile: theme -->
```go
func main() {
	brand, err := skins.ParseTheme("brand", []byte(`{
		"extends": "australis",
		"tokens": { "primary": "#6d28d9", "ring": "{primary}", "radius": "14px" },
		"dark": { "primary": "#a78bfa" }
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

所有控件都会随之变化，因为主题改变的是同一组部件，而不是替换它们。如果令牌拼写错误，系统会报告可用的名称。窗口会跟随系统的浅色或深色外观设置。

### 打开第二个窗口

要创建第二个窗口，只需再调用一次。这个窗口通过同一个实时列表显示笔记数量，因此每次保存后都会随之更新。数据库移入`main`，以便两个窗口共享；`OnShutdown`负责将其关闭。在 macOS 上，应用程序退出时`app.Run`不会返回，因此`main`中的`defer`可能永远不会运行。`OnShutdown`运行时，正在进行的保存操作均已完成。将`main.go`替换为以下内容：

<!-- compile: windows -->
```go
package main

import (
	"fmt"
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/data"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

// Note is the form, the row, the action's argument and the stored record.
type Note struct {
	ID    string
	Title string
	Body  string
}

func noteID(n Note) string { return n.ID }

func noteRow(n Note) fluidui.Element {
	return fluidui.FlexColumn(
		fluidui.Text(n.Title).Weight(600),
		fluidui.Text(n.Body).FontSize(12),
	).Gap(2)
}

func notes(store *data.Store[Note], rows fluidui.Ref[[]Note]) fluidui.Element {
	current := fluidui.NewProperty(Note{})
	title := fluidui.FieldOf(current, func(n *Note) *string { return &n.Title })
	body := fluidui.FieldOf(current, func(n *Note) *string { return &n.Body })
	editing := fluidui.Computed(current, func(n Note) bool { return n.ID != "" })
	idle := fluidui.Computed(current, func(n Note) bool { return n.ID == "" })

	return fluidui.FlexRow(
		fluidui.FlexColumn(
			fluidui.Button("New note").OnClick(func() {
				current.Set(Note{ID: data.NewID()})
			}),
			fluidui.List(rows, noteRow).Key(noteID).Select(current).Grow(1),
		).Width(fluidui.Px(280)).NoShrink().Gap(8).Padding(12),
		fluidui.Text("Choose a note, or start a new one.").BindVisible(idle).Grow(1).Padding(24),
		fluidui.FormOf(current, store.Put,
			fluidui.Field(fluidui.Input().BindValue(title)).Label("Title").Required(),
			fluidui.Field(fluidui.Textarea().BindValue(body).Height(fluidui.Px(320))).Label("Note"),
			fluidui.FlexRow(
				fluidui.Button("Save"),
				fluidui.Button("Delete").Variant(fluidui.Destructive).DoWith(fluidui.With(current, store.Delete)),
			).Gap(8),
		).BindVisible(editing).Grow(1).Padding(24),
	)
}

func stats(rows fluidui.Ref[[]Note]) fluidui.Element {
	count := fluidui.Computed(rows, func(all []Note) string {
		if len(all) == 1 {
			return "1 note"
		}
		return fmt.Sprint(len(all), " notes")
	})
	return fluidui.Text("").BindText(count).FontSize(24).Weight(600).Padding(24)
}

func main() {
	db, err := data.OpenApp("notes")
	if err != nil {
		log.Fatal(err)
	}
	store, err := data.Open[Note](db)
	if err != nil {
		log.Fatal(err)
	}
	rows, err := store.Rows(data.OrderBy("Title"))
	if err != nil {
		log.Fatal(err)
	}

	app := application.New(application.Options{
		Name:       "Notes",
		Mac:        application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
		OnShutdown: func() { db.Close() },
	})
	app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
		Title: "Notes", Width: 900, Height: 600,
		Content: window.Content(func() fluidui.Element { return notes(store, rows) }),
	})
	app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
		Name: "stats", Title: "Stats", Width: 260, Height: 120,
		Content: window.Content(func() fluidui.Element { return stats(rows) }),
	})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
```

两个窗口都会在屏幕中央打开，后创建的窗口位于最上层，因此请将 Stats 移到一旁。在一个窗口中保存笔记，另一个窗口中的计数会随之变化。每个窗口都有自己的部件，而同时绑定在两个窗口中的值仍是同一个值。

`NewFluidUIWindow`可随时使用，因此按钮的`Do`也能打开窗口。像这样的窗口比较小，可以设置`SizeToContent: true`，而不必使用`Width`和`Height`；窗口会按其显示内容的大小打开。你提供的`Width`会保持固定，高度则自动计算，因此来自`fluidui.Text`或`fluidui.NewTypography`的文本会在该宽度处换行，除非`.Truncate()`将其限制为单行。它返回的是 Wails 窗口，因此可以使用`SetTitle`、`Close`以及窗口 API 的其余部分，`app.Window.GetByName("stats")`也能找到它。这些选项与 Web 窗口使用相同的名称，例如`MinWidth`、`X`、`Frameless`和`Mac`；通过`app.Window.NewWithOptions`，Web 窗口也可以与这些窗口并存于同一个应用程序中。

这是一个普通的 Wails 应用程序，因此 Wails 的其余功能也同样可用。菜单放在`app.Menu.Set`中，并在需要于 Windows 和 Linux 上显示菜单的窗口中使用`UseApplicationMenu: true`。服务放在`application.Options`中，事件通过`app.Event`传递，方式与这些教程的其余部分相同。

### 从终端查看

按 Ctrl+C 停止`wails3 dev`。智能体会用这种方式检查自己的工作，你也可以这样做：

```bash
wails3 shot --out notes.png
wails3 shot --dark --width 800 --height 600 --out dark.png
```

`wails3 shot`会构建并运行项目，在屏幕外的窗口中绘制第一个窗口，然后停止。构建错误会以文本形式返回。`go doc`是参考文档，其中涵盖了每一种部件：

```bash
go doc github.com/wailsapp/wails/v3/pkg/fluidui
go doc github.com/wailsapp/wails/v3/pkg/fluidui Element
go doc github.com/wailsapp/wails/v3/pkg/data Store
```

项目中的`AGENTS.md`会向智能体说明同样的内容，因此你可以要求它进行更改，例如“在笔记下方添加字数统计”。若还要让它操作正在运行的应用程序，请在启动时指定地址：

@tabs{sync-key="platform"}
[macOS]
```bash
WAILS_FLUIDUI_MCP=127.0.0.1:8765 wails3 dev
```

[Windows]
在 PowerShell 中：

```powershell
$env:WAILS_FLUIDUI_MCP = "127.0.0.1:8765"; wails3 dev
```

[Linux]
```bash
WAILS_FLUIDUI_MCP=127.0.0.1:8765 wails3 dev
```

@end

这会在`http://127.0.0.1:8765/mcp`上提供[MCP](https://modelcontextprotocol.io)服务，其中包含列出所有部件、单击、输入、截取屏幕截图以及读取所发生事件的工具。除非设置该地址，否则它处于关闭状态；构建后的应用程序根本无法提供此服务。

### 在手机上运行

同一个文件可在 iOS 和 Android 上运行。手机上有两点不同：屏幕较窄，而且手机只显示应用的第一个窗口，因此不会显示 Stats。

列表宽 280 像素，表单占据其余空间，因此在手机上几乎没有空间留给表单。改为允许这一行换行。`Basis` 是某一部分期望的宽度，`Grow` 是它在剩余空间中所占的份额，而 `Wrap` 会将放不下的部分移到单独一行。在较宽的窗口中，列表和表单仍像以前一样并排显示；在手机上，列表则会移到表单上方。将 `notes` 函数替换为以下内容：

<!-- compile: phone -->
```go
func notes(store *data.Store[Note], rows fluidui.Ref[[]Note]) fluidui.Element {
	current := fluidui.NewProperty(Note{})
	title := fluidui.FieldOf(current, func(n *Note) *string { return &n.Title })
	body := fluidui.FieldOf(current, func(n *Note) *string { return &n.Body })
	editing := fluidui.Computed(current, func(n Note) bool { return n.ID != "" })
	idle := fluidui.Computed(current, func(n Note) bool { return n.ID == "" })

	return fluidui.FlexRow(
		fluidui.FlexColumn(
			fluidui.Button("New note").OnClick(func() {
				current.Set(Note{ID: data.NewID()})
			}),
			fluidui.List(rows, noteRow).Key(noteID).Select(current).Grow(1),
		).Basis(fluidui.Px(280)).Grow(1).Gap(8).Padding(12),
		fluidui.Text("Choose a note, or start a new one.").BindVisible(idle).Basis(fluidui.Px(320)).Grow(2).Padding(24),
		fluidui.FormOf(current, store.Put,
			fluidui.Field(fluidui.Input().BindValue(title)).Label("Title").Required(),
			fluidui.Field(fluidui.Textarea().BindValue(body).Height(fluidui.Px(320))).Label("Note"),
			fluidui.FlexRow(
				fluidui.Button("Save"),
				fluidui.Button("Delete").Variant(fluidui.Destructive).DoWith(fluidui.With(current, store.Delete)),
			).Gap(8),
		).BindVisible(editing).Basis(fluidui.Px(320)).Grow(2).Padding(24),
	).Wrap()
}
```

这里有四处改动：列表上的 `.Width(fluidui.Px(280)).NoShrink()` 现在改为 `.Basis(fluidui.Px(280)).Grow(1)`，文本和表单中的 `.Grow(1)` 改为 `.Basis(fluidui.Px(320)).Grow(2)`，并在行末添加 `.Wrap()`。运行 `wails3 dev` 并将窗口缩窄，表单就会移到列表下方。

要将应用安装到手机上，请安装 [手机和平板电脑](/experimental/fluidui/mobile/#what-you-need) 中列出的工具：若要安装到 iPhone，请在 Mac 上安装 Xcode；若要安装到 Android 设备，请安装 Android SDK 及其 NDK。然后在项目目录中运行：

```bash
# The iOS Simulator
wails3 run --target ios/arm64
# The Android Emulator on a Mac with Apple silicon, or an Android phone (not yet tried)
wails3 run --target android/arm64
# The Android Emulator on a Linux or Windows PC, or an Intel Mac
wails3 run --target android/amd64
```

每条命令都会构建并安装应用，然后启动它。笔记保存在手机上应用自己的存储空间中。

PC 上的 Android Emulator 运行 x86_64 Android。对于某些系统调用，x86_64 保留了旧调用，之后才引入了新调用；如果应用程序使用了这些旧调用，Android 就会终止该应用程序，而 `data` 使用的 SQLite 正会发出这些调用。在上游修复此问题之前，请先将项目指向已打补丁的副本，再运行 `android/amd64`：

```bash
go mod edit -replace modernc.org/libc=github.com/wailsapp/libc@v1.67.6-wails.1
go mod tidy
```

实体手机以及搭载 Apple 芯片的 Mac 上的模拟器运行 arm64 Android，无需进行上述任何操作。

@video{src="/assets/videos/notes-phones-av1.mp4, /assets/videos/notes-phones-h264.mp4" poster="/assets/videos/notes-phones-poster.webp" title="iOS 模拟器和 Android 模拟器中的笔记应用：添加并打开了两条笔记，随后删除了其中一条" width="1248" height="1320"}

@image{light="/assets/tutorials/notes-fluidui/phones-light.webp" dark="/assets/tutorials/notes-fluidui/phones-dark.webp" alt="iOS 模拟器和 Android 模拟器中的笔记应用：表单上方的列表中有两条笔记，表单显示其中第一条"}

在 iPhone 上，轻点屏幕空白处即可收起键盘；Android 键盘上有用于收起键盘的按键。`wails3 shot` 和 MCP 地址仅适用于桌面端，手机版构建中两者都没有。

### 构建并交付

```bash
wails3 build
wails3 package
```

`wails3 build`会将应用程序放入`bin/`中，且无需任何其他文件。`wails3 package`会添加用于交付给他人的内容：macOS 上的`.dmg`、Windows 上无需安装任何其他软件即可使用的安装程序，以及 Linux 上的`.deb`、`.rpm`、Arch 和 AppImage 软件包；它们全都位于`bin/`中。该命令会生成`wails.yaml`在`formats`下列出的内容；对于这台计算机无法生成的内容，则会跳过并说明原因。

从文件管理器中打开打包后的应用程序，添加一条笔记，关闭应用程序，然后再次打开。

@end

## 如果出现问题

| 你看到的情况 | 其含义 |
| --- | --- |
| 来自`wails3 init`的`invalid remote git URL` | 你的`wails3`无法识别`fluid-starter`，因此它是较旧的副本。请检查`wails3 version` |
| `wails3`打印帮助信息，但不执行任何操作 | 仍是同一个较旧的副本，它无法识别该命令 |
| `pkg/data`的`no required module provides package`或`missing go.sum entry` | 在项目中运行`go mod tidy`。Go 建议的`go get`命令在这里并不是你所需要的 |
| 应用在 Android 模拟器上打开后立即关闭，日志中显示 `hardware GPU required` | 模拟器正在使用软件渲染。启动时改用计算机的 GPU：`emulator -avd <name> -gpu host` |
| `wails3 run` 中的 `requires an Android NDK` | 按照 [手机和平板电脑](/experimental/fluidui/mobile/#android-tools) 中的说明安装 NDK，并设置 `ANDROID_HOME` |
| 应用程序拒绝启动，并提到渲染问题 | 这台计算机没有工具包可用的 GPU。在 Windows 或 Linux 上，设置`WAILS_FLUIDUI_SOFTWARE=1`即可运行一次；macOS 需要 GPU |

## 后续步骤

- [FluidUI 的工作原理](/experimental/fluidui/how-it-works/)介绍了本教程所用的理念，后续指南将逐一深入讲解。
- 运行`wails3 docs`，在浏览器中打开文档网站
- [Windows 指南](/experimental/fluidui/windows/)介绍了菜单、对话框和托盘；它们与任何 Wails 应用程序中的相同
- 可视化编辑器 Constructor 通过拖放构建同样的部件：运行`wails3 constructor`
- [告诉我们你的发现](https://github.com/wailsapp/wails/discussions/categories/experiments)，包括本教程中任何让你不得不猜测的地方
