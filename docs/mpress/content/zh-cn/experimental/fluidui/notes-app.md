---
title: "列表、表单和数据"
description: "以单个 Go 文件中的笔记应用为例，展示记录列表、用于编辑单条记录的表单，以及在磁盘或数据库中存储数据的方法。"
slug: "experimental/fluidui/notes-app"
sourcePath: "experimental/fluidui/notes-app.md"
---

本指南展示大多数应用所需的部分：记录列表、用于编辑单条记录的表单，以及在磁盘或数据库中保存这些记录的位置。指南先给出一个完整的应用，即写在单个文件中的笔记应用，然后逐一说明各个部分。用它替换 `main.go` 中的所有内容，然后保存。

本文假定你已了解[状态与绑定](/experimental/fluidui/state/)和[事件与操作](/experimental/fluidui/events/)。如果你更愿意使用 SQLite 存储逐步构建类似的应用，请按照教程[使用 Go 和 FluidUI 构建笔记应用](/tutorials/05-notes-fluidui/)进行操作。
要在不编写 Go 代码的情况下创建笔记应用，请参阅[从数据文件创建笔记应用](/experimental/constructor/notes-app/)。

## 完整应用

<!-- compile: notes -->
```go
// Command notes is a notes application in one file: a list of structs, a form on a
// struct, and JSON kept under the user's config directory.
package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

// Note is the form, the row, the action's argument and the stored record.
type Note struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	Body  string `json:"body"`
}

func noteID(n Note) string { return n.ID }

// The IDs of what a test presses, types into and reads. Nothing else needs one: a
// window names the rest by their place.
const (
	newButton    = "new"
	noteList     = "notes"
	noteCount    = "count"
	hint         = "nothing"
	noteForm     = "note"
	titleField   = "title"
	titleInput   = "title-input"
	bodyInput    = "body-input"
	saveButton   = "save"
	deleteButton = "delete"
)

func load(file string) ([]Note, error) {
	data, err := os.ReadFile(file)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var notes []Note
	return notes, json.Unmarshal(data, &notes)
}

// store replaces the file in one step, so a failed write loses nothing.
func store(file string, notes []Note) error {
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(notes, "", "  ")
	if err != nil {
		return err
	}
	if err := os.WriteFile(file+".tmp", data, 0o644); err != nil {
		return err
	}
	return os.Rename(file+".tmp", file)
}

// notes is the window. It reads the notes first, so a file it cannot read stops here.
func notes() fluidui.Element {
	dir, err := os.UserConfigDir()
	if err != nil {
		log.Fatal(err)
	}
	file := filepath.Join(dir, "wails-notes", "notes.json")
	stored, err := load(file)
	if err != nil {
		log.Fatal(err)
	}
	rows := fluidui.NewProperty(stored)
	current := fluidui.NewProperty(Note{})
	fluidui.Keep(rows, func(all []Note) error { return store(file, all) })

	save := func(n Note) error {
		all := rows.Get()
		if i := slices.IndexFunc(all, func(o Note) bool { return o.ID == n.ID }); i >= 0 {
			all[i] = n
		} else {
			all = append(all, n)
		}
		rows.Set(all)
		return nil
	}
	remove := func(n Note) error {
		rows.Set(slices.DeleteFunc(rows.Get(), func(o Note) bool { return o.ID == n.ID }))
		return nil
	}
	row := func(n Note) fluidui.Element {
		return fluidui.FlexColumn(fluidui.Text(n.Title).Weight(600), fluidui.Text(n.Body).FontSize(12)).Gap(2)
	}
	editing := fluidui.Computed(current, func(n Note) bool { return n.ID != "" })
	idle := fluidui.Computed(current, func(n Note) bool { return n.ID == "" })
	count := fluidui.Computed(rows, func(all []Note) string {
		if len(all) == 1 {
			return "1 note"
		}
		return fmt.Sprint(len(all), " notes")
	})
	title := fluidui.FieldOf(current, func(n *Note) *string { return &n.Title })
	body := fluidui.FieldOf(current, func(n *Note) *string { return &n.Body })

	return fluidui.FlexRow(
		fluidui.FlexColumn(
			fluidui.Button("New note").ID(newButton).OnClick(func() {
				current.Set(Note{ID: strconv.FormatInt(time.Now().UnixNano(), 36)})
			}),
			fluidui.List(rows, row).ID(noteList).Key(noteID).Select(current).Grow(1),
			fluidui.Text("").ID(noteCount).BindText(count).FontSize(12),
		).Width(fluidui.Px(280)).NoShrink().Gap(8).Padding(12),
		fluidui.Text("Choose a note, or start a new one.").ID(hint).BindVisible(idle).Grow(1).Padding(24),
		fluidui.FormOf(current, save,
			fluidui.Field(fluidui.Input().ID(titleInput).BindValue(title)).ID(titleField).Label("Title").Required(),
			fluidui.Field(fluidui.Textarea().ID(bodyInput).BindValue(body).Height(fluidui.Px(320))).Label("Note"),
			fluidui.FlexRow(
				fluidui.Button("Save").ID(saveButton),
				fluidui.Button("Delete").ID(deleteButton).Variant(fluidui.Destructive).DoWith(fluidui.With(current, remove)),
			).Gap(8),
		).ID(noteForm).BindVisible(editing).Grow(1).Padding(24),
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

@image{light="/assets/fluidui/notes-light.webp" dark="/assets/fluidui/notes-dark.webp" alt="包含三条笔记的笔记应用：列表中选中了“Groceries”，其标题和笔记内容已打开以供编辑，并有“保存”和“删除”按钮" expand}

## 笔记应用的工作原理

### 一种类型贯穿所有环节

`Note` 承担四项职责：它既是列表中的一行，也是表单的值、保存操作的参数和写入磁盘的内容。无需在不同结构之间复制字段。

### 窗口和状态

`notes` 是窗口；`window.Content` 接收它，因为窗口只需要一个返回 `Element` 的函数。`rows` 保存所有笔记。`current` 保存正在编辑的那条笔记，也就是草稿。`save` 运行时，对草稿所做的更改会传到 `rows`。

### 列表

`fluidui.List` 显示 `rows`，每行一个 `Element`。只有视野内的行实际存在，因此一万条笔记的开销与一屏笔记相当。`Key` 指定如何标识一行。`Select` 将选中的行复制到 `current`，因此按下一行就会填充表单。键与所有行都不匹配的值表示不选择任何内容；**新建笔记**正是以这种方式开始创建一条尚未进入列表的笔记，而删除一行则会清空 `current`。

### ID

只有测试会按下、输入或读取的内容才有 ID，而且这些 ID 都是常量，因此拼写错误会导致编译失败。其他内容不需要 ID：窗口通过位置来确定其余内容，列表中的行则通过它们在行内的位置来确定。

### 字段和派生值

`fluidui.FieldOf` 将 `current` 的一个字段呈现为控件可以绑定的值，因此在**标题**中输入会更改 `Title`，而不会影响 `Body`。`fluidui.Computed` 会派生一个值，并让它始终保持最新；这里派生的是笔记数量，以及应显示表单还是提示。

### 表单及其操作

`fluidui.FormOf` 是基于 `current` 的表单。只需 `Required`：在标题为空时按下**保存**，字段就会说明原因并获得焦点。表单中最后一个默认变体的按钮会提交表单，在单行字段中按 Enter 也会如此；随后 `save` 会接收笔记在那一刻的状态并运行。操作会按顺序逐个运行，并且不在 UI 线程上运行，因此 `save` 和 `remove` 可以读取并设置 `rows`，无需加锁。`DoWith` 和 `fluidui.With` 让**删除**获得相同的处理。

### 保存到磁盘

每次更改后，`fluidui.Keep` 都会在 UI 线程之外调用 `store`，因此界面绝不会等待磁盘。如果保存过程中又有更改到达，只会写入最新的更改。`store` 会写入一个新文件并将其重命名，因此写入失败不会丢失任何内容。请将要保存的内容放在 `os.UserConfigDir()` 中，而不是应用旁边，因为应用所在的位置可能不可写。

### 错误

操作或返回错误的 `Keep` 会在消息提示中显示该错误，因此 `store` 只需说明出了什么问题。可以替换默认处理方式。`UI.OnActionError` 会接收每一次失败。

## 记录列表

记录列表由切片的 `fluidui.Property`、用于创建行的函数和 `Key` 组成。用以下内容替换 `main.go` 并运行。它包含两条标题相同的笔记：

<!-- compile: rows -->
```go
package main

import (
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

type Note struct {
	ID, Title, Body string
}

func main() {
	notes := fluidui.NewProperty([]Note{
		{"1", "Shopping list", "Milk and eggs"},
		{"2", "Shopping list", "Flour and butter"},
	})
	current, opened := fluidui.NewProperty(Note{}), fluidui.NewProperty("Nothing opened yet")
	body := fluidui.FieldOf(current, func(n *Note) *string { return &n.Body })
	records := func() fluidui.Element {
		return fluidui.FlexColumn(
			fluidui.List(notes, func(n Note) fluidui.Element { return fluidui.Text(n.Title) }).
				Key(func(n Note) string { return n.ID }).
				Select(current).
				OnRow(func(n Note) error {
					opened.Set("Opened note " + n.ID)
					return nil
				}).Height(fluidui.Px(120)),
			fluidui.Input().BindValue(body).Fluid(),
			fluidui.Text("").BindText(opened).Muted(),
		).Padding(24).Gap(12)
	}

	app := application.New(application.Options{
		Name: "Records",
		Mac:  application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
	})
	app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
		Title: "Records", Width: 420, Height: 300,
		Content: window.Content(records),
	})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
```

@image{light="/assets/fluidui/rows-light.webp" dark="/assets/fluidui/rows-dark.webp" alt="两条标题相同的记录，其中第二条已被选中，下方字段显示其正文以及打开的是哪条笔记" expand}

### 为什么行需要键

按下第二行后会出现**Flour and butter**，因为 `Key` 指定一行由其 `ID` 标识，而不是由它显示的内容标识。这样才能安全地保存或删除选中的行。键必须唯一、不能为空，并且在编辑记录时不得改变，因此应使用 ID，绝不要使用标题。`Select` 需要 `Key`，缺少它时会拒绝启动。

### 选择并打开行

`Select` 会在 `current` 中保存整行的副本，表单编辑的正是这个副本。`OnRow` 会在操作队列中运行，并接收选中的行，因此它可以耗时较长；传给它的是该行在选中那一刻的状态。

### 列表高度

除非为列表指定高度，否则它会填满父级。在可滚动的容器内没有可供填充的高度，因此列表的高度与其所有行相同，但最多不超过窗口高度，其余内容由列表自身滚动。

## 存储到数据库

### 定义表

`pkg/data` 使用纯 Go 将结构体保存在 SQLite 中，因此不会向构建中添加 C 库。结构体就是模式，而且无需 SQL，因此表单、行和记录使用同一个值：

```go
type Note struct {
	ID    string
	Title string
	Body  string
}

db, err := data.OpenApp("notes") // data.db in the user's config folder
if err != nil {
	log.Fatal(err)
}
store, err := data.Open[Note](db) // makes the table, or adds what is new
if err != nil {
	log.Fatal(err)
}
all, err := store.Rows(data.OrderBy("Title")) // a live list, loaded before the window opens
if err != nil {
	log.Fatal(err)
}
```

### 绑定到界面

`all` 的绑定方式与任何 `Ref` 相同，而 `store.Put` 和 `store.Delete` 正是表单和操作所接收的函数，中间无需任何转换。`fields` 代表表单的字段，与上面的完整应用相同：

```go
fluidui.List(all, row).ID(noteList).Key(noteID).Select(current)
fluidui.FormOf(current, store.Put, fields...).ID(noteForm)
fluidui.Button("Delete").ID(deleteButton).DoWith(fluidui.With(current, store.Delete))
fluidui.Button("New note").ID(newButton).OnClick(func() { current.Set(Note{ID: data.NewID()}) })
```

与任何操作一样，写入不在 UI 线程上运行，并且操作结束时列表已经同步更新。失败会成为该操作的错误。创建草稿时就为其分配 ID，这样保存两次会更新同一条记录。

### 依赖项和重命名

首次导入后运行 `go mod tidy`，它会将驱动程序添加到 `go.mod`。从未导入 `pkg/data` 的项目不会包含 SQLite。要重命名字段，请使用包含旧名称的标签保留其 ID，如 ``Heading string `data:"Title"` `` 所示，这样列及其中的值都会保留。其余内容请参阅 `go doc github.com/wailsapp/wails/v3/pkg/data`。

下一篇：[屏幕和导航](/experimental/fluidui/screens/)。
