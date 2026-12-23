---
title: "将视图连接到 Go"
description: "将视图绑定到 Go 属性和操作，使用表单、列表和启动时加载的数据，混合使用 Go 与视图，并最终脱离 JSON。"
slug: "experimental/constructor/go"
sourcePath: "experimental/constructor/go.md"
---

视图绝不包含逻辑。视图只命名 Go 状态和操作，由 Wails 将它们连接起来。

@image{light="/assets/constructor/events-light.webp" dark="/assets/constructor/events-dark.webp" alt="Save 按钮的属性：标签、变体和绑定，以及调用 preferences.save 的 Click 事件" expand}

## 添加属性和操作

向`views/preferences.go`添加一个计数器。该结构体中将新增两个字段，并在其下方新增一个方法：

```go
type Preferences struct {
	Name       fluidui.Property[string]
	Updates    fluidui.Property[bool]
	Appearance fluidui.Property[string]
	Status     fluidui.Property[string]
	Count      fluidui.Property[string]
	taps       int
}

// Tap counts presses of the Tap button.
func (p *Preferences) Tap() error {
	p.taps++
	p.Count.Set(fmt.Sprintf("Tapped %d times", p.taps))
	return nil
}
```

视图可以绑定导出的字段，未导出的字段则由你自行使用。属性的`Get()`读取它，`Set()`更改它，视图也会随之更新。保存后，运行进程会重新生成绑定、重新构建并重启。

### 在视图中使用新名称

现在可以使用这些新名称了，Constructor 也会提供它们。在视图中，将以下两个节点添加到页面的`children`列表中，放在 Save 按钮之后：

```json
{
  "id": "tap",
  "type": "button",
  "props": { "label": "Tap" },
  "events": { "click": "preferences.tap" }
},
{
  "id": "count",
  "type": "text",
  "props": { "text": "" },
  "bindings": { "text": { "source": "preferences.count", "mode": "oneWay" } }
}
```

`preferences.tap`表示`Preferences`类型的`Tap`方法，`preferences.count`表示它的`Count`字段。需要编译的是 Go 更改，之后的视图更改则不需要。

## 表单、列表和数据

### 表单

表单需要一个操作。将字段和按钮放入`form`，并连接其`submit`事件：

```json
{
  "id": "note",
  "type": "form",
  "props": { "reset": true },
  "events": { "submit": "notes.save" },
  "children": [
    {
      "id": "title",
      "type": "input",
      "props": { "label": "Title", "required": true },
      "bindings": {
        "value": { "source": "notes.title", "mode": "twoWay" },
        "error": { "source": "notes.titleError", "mode": "oneWay" }
      }
    },
    { "id": "save", "type": "button", "props": { "label": "Save" } }
  ]
}
```

在单行字段中按 Enter，或使用表单最后一个主要按钮时，会触发`submit`。离开字段和提交时，会运行`required`、`pattern`、`minlength`和`inputType`等规则：未通过规则的字段会显示原因，并且操作不会运行。若要在字段上显示自定义消息，请在操作中设置绑定到`error`的属性。`reset`会在提交成功后清空表单。每个项目的`AGENTS.md`中都有完整列表。

### 列表

记录列表是[记录列表](/experimental/fluidui/notes-app/#lists-of-records)的`fluidui.List`，以视图形式编写。请在 Constructor 中使用通过**空白**模板或其他任意模板创建的项目来构建一个记录列表：

1. 从 Library 添加一个**列表**，右键单击它并选择**绑定行（记录）…**。
2. 输入`notes`之类的名称，然后按 Enter。`views/home.go`会获得一个存放各行的属性；如果还没有对应的结构体，也会创建一个：

   ```go
   type Home struct {
   	Message fluidui.Property[string]
   	Notes   fluidui.Property[[]Note]
   }

   // Note is one record. ID identifies it, so keep it unique and unchanging: a list
   // follows its rows, and finds the chosen one, by this and never by what they say.
   type Note struct {
   	ID    string
   	Title string
   }
   ```

   结构体名称来自属性名称。如果项目中已有结构体，弹出窗口还会为每个结构体提供**新建以下类型的行**。列表会在同一步中完成连接：`id`会成为其行键，而包含显示`{row.title}`的 Text 的 Row 会成为它重复渲染的行。一次 Undo 会撤销所有这些内容，包括 Go 代码；但如果你此时已经更改了结构体，则不会撤销该结构体。画布和 Preview 会显示三行示例数据，第一行是可编辑的行。
3. 右键单击列表并选择**绑定所选项（选中的记录）…**，然后按 Enter。这会添加`Selected fluidui.Property[Note]`，选中行的值会保存在其中。
4. 向`Note`添加字段后，凡是可以使用该字段的位置都会提供它。右键单击行中的控件，选择**显示行字段…**，无需输入即可选择`{row.title}`；也可以使用 Inspector 中的**行字段**。右键单击其他位置的 Input 并选择**绑定值…**，其中会提供`home.selected.title`，用于编辑所选记录的该字段。
5. 列表上的<strong>单击时…</strong>会创建一个接收该行的操作：`func (h *Home)
   Opened(row Note) error`。行内按钮也是如此，因此可以通过这种方式为行添加 Delete。

#### 选择行键

Inspector 中的**行键**可从结构体字段中选择。Constructor 会依次选择`id`；`uuid`或`guid`；结构体自身的标识字段，如`noteID`；以`ID`结尾的字段；最后是`key`或`slug`。如果这些字段都不存在，它不会选择任何字段并会明确提示，也不会使用标题：否则，两条标题相同的笔记就会变成同一行。

#### 视图文件中的列表

同一个列表在视图文件中的写法如下：

```json
{
  "id": "notes",
  "type": "list",
  "props": { "rowKey": "id" },
  "bindings": {
    "rows": { "source": "home.notes", "mode": "oneWay" },
    "selected": { "source": "home.selected", "mode": "twoWay" }
  },
  "events": { "click": "home.opened" },
  "children": [
    {
      "id": "row",
      "type": "row",
      "children": [{ "id": "title", "type": "text", "props": { "text": "{row.title}" } }]
    }
  ]
}
```

- 唯一的子节点就是行。若要在其中放置多个控件，请使用`row`或`card`。
- 其任何文本中的`{row.title}`都是该行的`Title`，`ID`则是`{row.id}`。行根据自身的值构建，因此具有这些内容，而没有`bindings`。应用程序在加载视图时，会报告结构体中不存在的字段。`wails3 edit check`无法查看结构体，因此只有在所有示例行都没有该字段时才会发出警告。
- 行也以相同方式选择其外观：可以在徽章上使用`"variant": "{row.tone}"`，也可以在其`style`中使用`"background": "{row.colour}"`。如果组件不接受某个值，它会显示默认值，并报告一次。若不在行内，请改为将`variant`或`style.background`绑定到字符串属性。
- `rows`是单向绑定，`selected`则需要`rowKey`。如果`selected`的字段是`string`、`bool`、`float64`或`[]string`，就可以按名称绑定，例如`home.selected.title`。
- 接收结构体的操作会获得该行；它可以由列表的`click`触发，也可以由行内控件触发。在其他任何位置，都要使用`"with": { "click": "home.selected" }`指定其值的来源。

#### 纯文本列表

只有文本的列表仍可使用`fluidui.Property[[]string]`，其中`items`用于各行，`value`用于保存选中项的`fluidui.Property[string]`，并开启**可选择**。绑定`value`时，Constructor 会开启 Selectable。`props`中的`items`是画布所用的示例行，应用程序则会改为显示该属性：

```json
{
  "id": "tags",
  "type": "list",
  "props": { "selectable": true, "items": ["Home", "Work"] },
  "bindings": {
    "items": { "source": "home.tags", "mode": "oneWay" },
    "value": { "source": "home.tag", "mode": "twoWay" }
  }
}
```

文本行只能通过其文本加以识别，没有其他标识。如果两行文本相同，它们就是同一个选项：`value`保存的是文本，因此无法判断按下的是哪一行，并且两行都会显示为选中。不要将这种形式用于用户可以保存或删除的任何内容。如果两行相同，`wails3 edit check`会对示例行发出警告；当各行来自 Go 时，开发模式运行还会在终端和 Console 中输出警告。

从 Go 设置`value`会移动选中标记，就像设置`selected`一样；将其清空则不会选中任何项。

### 在应用程序启动时加载数据

右键单击页面，然后选择**加载时…**。这会向视图的类型添加一个空方法：

```go
// Load is an action home.view.json can call.
func (h *Home) Load() error {
	return nil
}
```

在其中填入要加载的内容，例如
`h.Notes.Set([]Note{{ID: "1", Title: "First note"}})`。

视图首次打开时，它会在 UI 线程之外运行一次。保存操作导致视图重新加载时不会再次运行，窗口关闭后重新打开时也不会。你也可以在`LoadView`之前的`main.go`中执行此操作；Settings 正是以这种方式调用`preferences.Open()`。

将要保存的内容存放在`os.UserConfigDir()`中，不要放在应用程序旁边，因为应用程序所在位置可能不可写。Settings 中的`views/preferences.go`就是这样做的。

## 混合使用 Go 和视图

### 在视图中嵌入 Go

视图可以容纳 Go。向视图的类型添加一个返回`fluidui.Element`的方法：

```go
// Stamp is Go inside the view.
func (h *Home) Stamp() fluidui.Element {
	return fluidui.Button("Drawn by Go").Do(func() error {
		h.Message.Set("Pressed in Go")
		return nil
	})
}
```

从 Library 添加一个**Go 元素**，然后在 Inspector 的**插槽**中选择`home.stamp`。Constructor 不会运行你的 Go，因此画布和 Preview 会显示一个写有`Go element · home.stamp`的占位符，而运行中的应用程序会显示该按钮。在视图文件中，它是一个节点：

```json
{ "id": "stamp", "type": "go-element", "props": { "slot": "home.stamp" } }
```

`views.Register`会替你连接该方法。对于不属于视图类型的函数，请在`LoadView`之前调用`bindings.Slot("home.stamp", build)`。

### 在 Go 中嵌入视图

Go 也可以容纳视图。`Element`会将已加载的视图放入你构建的树中；它会采用周围内容的外观，其绑定和操作也会像在窗口中一样工作：

```go
home := &views.Home{}
bindings := view.NewBindings()
views.Register(bindings, home)
page, err := view.LoadView(views.Files, "home.view.json", bindings)
if err != nil {
	log.Fatal(err)
}
app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
	Title: "Notes", Width: 760, Height: 640,
	Content: window.Content(func() fluidui.Element {
		return fluidui.FlexRow(
			fluidui.Button("From Go").Do(func() error {
				home.Message.Set("Set by the Go around it")
				return nil
			}),
			page.Element("home"),
		).Gap(12).Padding(12)
	}),
})
```

## 将视图转换为 Go（弹出）

当屏幕的复杂度已经超出视图所适合承载的范围时，可将它一次性转换为 Go 代码：

```sh
wails3 edit eject --view home.view.json
```

这会生成包含 `func HomeView(home *Home) fluidui.Element` 的 `views/home_view.go`，其中使用的构造函数与您手动编写时相同。行列表会转换为 `fluidui.List`，并包含其 `Key`、`Select` 和 `OnRow`。该文件完全由您管理：它没有生成文件头，也不会被反向读取，因此转换是单向的，而且 eject 会拒绝覆盖该文件。请从 `main.go` 显示它：

```go
home := &views.Home{}
app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
	Title: "Notes", Width: 560, Height: 620,
	Content: window.Content(func() fluidui.Element { return views.HomeView(home) }),
})
```

### 不会保留的内容

Eject 会列出未能保留的内容，并在代码中将每一项标记为 `TODO`。绑定文本是常见的一种：视图在属性有值之前显示自身的文本，而 Go 代码会显示该属性，因此请在 Go 中为它赋值。Constructor 没有用于执行此操作的按钮，因此请在终端中运行它。

下一篇：[从数据文件构建笔记应用](/experimental/constructor/notes-app/)。
