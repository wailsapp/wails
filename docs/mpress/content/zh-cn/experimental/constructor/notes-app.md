---
title: "从数据文件构建笔记应用"
description: "使用视图和数据文件构建笔记应用，无需自行编写 Go 代码。"
slug: "experimental/constructor/notes-app"
sourcePath: "experimental/constructor/notes-app.md"
---

到目前为止，一切都从 Go 开始。这一次不是。只需四条命令，就能创建一个保存所写内容的笔记应用：

@image{light="/assets/constructor/notes-design-light.webp" dark="/assets/constructor/notes-design-dark.webp" alt="Constructor 中的 Notes 示例：画布上的列表、编辑器和状态栏，分别连接到相应的属性或操作" expand}

```sh
wails3 init -n notes -t views-blank
cd notes
wails3 edit data new note --fields 'title!,body:text,done:bool'
wails3 edit data scaffold note --view home --replace
wails3 dev
```

## 你将获得什么

你会获得一个笔记列表和旁边的表单，其中包含“新建”“保存”和“删除”操作。笔记存放在应用文件夹下`os.UserConfigDir()`中的`data.db`里，并会在应用下次启动时保留。
第一个对象会运行`go mod tidy`，因为正是它将数据库引入项目。没有数据文件的项目不包含 SQLite。

## 创建数据对象

`wails3 edit data new`写入了`views/data/note.data.json`，它是笔记的事实来源。这是纯 JSON：一个文件中包含一个对象，顺序始终相同：

```json
{
  "version": 1,
  "name": "Note",
  "table": "note",
  "fields": [
    { "id": "id", "name": "ID", "type": "string", "key": true },
    { "id": "title", "name": "Title", "type": "string", "required": true },
    { "id": "body", "name": "Body", "type": "text" },
    { "id": "done", "name": "Done", "type": "bool" }
  ]
}
```

## 生成 Go 结构体

`wails3 edit sync`据此写入`views/note_gen.go`，生成一个与你自己编写的结构体类似的结构体，而发布的正是这个结构体：

```go
type Note struct {
	ID    string `data:"id,key"`
	Title string `data:"title"`
	Body  string `data:"body"`
	Done  bool   `data:"done"`
}
```

## 搭建视图框架

`wails3 edit data scaffold`写入了一个普通视图，因此你可以像修改其他任何视图一样修改它。负责连接视图的是`data-source`节点，类似于 Delphi 的`TDataSource`。它本身不绘制任何内容：

```json
{ "id": "data", "type": "data-source", "props": { "object": "note", "name": "notes" } }
```

### 数据源提供的名称

列表和表单使用你自己编写的模型也会具有的名称，绑定数据源提供的内容：

| 名称 | 含义 |
| --- | --- |
| `notes.rows` | 列表的`rows` |
| `notes.current` | 列表的`selected`，也是表单编辑的笔记 |
| `notes.current.title` | 它的一个字段 |
| `notes.new` | 新建一条笔记 |
| `notes.save` | 保存`notes.current`。将它提供给表单的`submit`或按钮的`click` |
| `notes.delete` | 删除`notes.current` |
| `notes.remove` | 删除它所在的行 |

添加`"order": "-title"`即可排序，字段之间用逗号分隔；添加`"limit": 50`即可取前五十条。使用同一节点的两个视图共享这些行。

## 在运行时修改对象

在应用运行时修改对象：

```sh
wails3 edit data add-field note mood
wails3 edit data scaffold note --view home --replace
```

不到一秒，该字段就会出现在正在运行的窗口中，无需编译任何内容；`wails3 dev`会在后台重新构建。在构建完成之前，窗口使用根据文件生成的类型运行，日志中也会说明这一点。每条命令都会通过`rebuild`和`why`输出正在运行的应用是否可以显示该更改以及原因。第一个对象会说明它需要构建，因为应用中尚无数据库。

### 重命名字段

重命名字段：

```sh
wails3 edit data rename-field note title heading
```

ID 保持不变，因此列及其中的值也会保留，数据文件还会记住旧名称。使用该字段的视图会随之更改，但仅更改引用字段名称的位置。控件的标签（例如输入框上方的**Title**）是文本，你可以按需修改。如果一个视图除了笔记列表外还包含其他内容的列表，则需要由你自行处理，因为`{row.title}`没有说明它指的是哪个列表，命令也会对此作出说明。

`wails3 edit sync`会读取你的 Go 代码，检查`data.Where`、`data.OrderBy`、`data.Condition`和`data.Query`中的字段名称；如果仍使用旧名称，构建会停止并告知该字段现在的名称。它只能确定能够关联到某个存储的查询；对于在其他位置创建的查询，只有当不存在该名称的任何结构体时才会报告。

### 移除字段

如果某字段正被视图使用，或记录中仍保存着该字段的值，`wails3 edit data remove-field`会拒绝移除它。使用`--force`后，该字段会从结构体中移除，但它的列和值仍保留在数据库中。使用相同的名称和类型执行`add-field`，即可将该字段及其所有值恢复。

## 添加钩子

对于无代码方式无法完成的操作，请添加钩子。它是生成的结构体上的一个方法，放在旁边由你自己创建的文件中：

```sh
wails3 edit data hook note BeforeSave
```

```go
func (n *Note) BeforeSave() error {
	n.Mood = "checked by a hook"
	return nil
}
```

钩子是 Go 代码，因此这里确实需要构建。`BeforeSave`可以修改笔记，或返回错误以阻止保存；`BeforeDelete`则是删除操作对应的钩子。根据文件生成的类型没有方法，因此当文件版本领先于构建版本时，钩子不会运行，日志和命令都会说明这一点。

## 脱离无代码方式

要完全脱离无代码方式，请编写一个使用相同名称的模型。在`note_gen.go`旁定义`Notes`类型，并提供`Rows`和`Current`属性以及`New`、`Save`、`Delete`和`Remove`，它就会接管数据源，而视图无需更改。在 Go 中实现某一个操作，只会替换该操作。`pkg/fluidui/view/datasource`中的`datasource.New`和`datasource.Bind`可让你用纯 Go 获得一个`data-source`，而`fluidui.List`和`fluidui.FormOf`会按原样接收它的各个部分。

## 当构建与文件不匹配时

如果`production`构建没有为数据文件生成`note_gen.go`，编译就会失败，因为视图使用的内容没有任何定义。如果构建中的`note_gen.go`比数据文件旧，应用会拒绝启动并说明原因。`wails3 build`会先生成这些内容，因此只有直接运行未执行该步骤的`go build`时才会遇到这种情况。
同步会拒绝以下情况：两个对象同名、两个字段使用同一 ID、存在你也手动编写的结构体，以及字段未使用`remove-field`就从数据文件中移除。

同一个用 Go 编写的应用可参见[编写笔记应用](/experimental/fluidui/notes-app/)（单文件版本），以及[使用 FluidUI 在 Go 中实现 Notes](/tutorials/05-notes-fluidui/)（分步教程）。

下一步：[组件和主题](/experimental/constructor/components-themes/)。
