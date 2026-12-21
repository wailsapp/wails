---
title: "Constructor 命令"
description: "用于 Constructor 及其所编辑 JSON 视图的 wails3 命令。"
slug: "experimental/constructor/commands"
sourcePath: "experimental/constructor/commands.md"
---

以下是用于 Constructor 及其所编辑视图的命令。每个 FluidUI 项目都会使用的命令（例如`wails3 dev`和`wails3 build`）位于[命令参考](/experimental/fluidui/reference/)中。

## 打开 Constructor

| 命令 | 作用 |
| --- | --- |
| `wails3 constructor [path] [--start]` | 在此处打开项目，或打开“开始”屏幕来创建项目。使用`--start`时，该路径是“新建项目”的起始位置 |
| `wails3 init -n <name> -t fluid-views` | 创建项目。添加`--look australis`可使用另一种外观，添加`--no-git`可不创建仓库 |
| `wails3 edit` | 打开 Constructor。添加`--view <file>`可选择视图 |

## 添加视图和属性

| 命令 | 作用 |
| --- | --- |
| `wails3 edit sync` | 更改 Go 代码后重新生成绑定；`wails3 dev`会代你完成此操作 |
| `wails3 edit new view\|component\|theme <name>` | 添加起始文件 |
| `wails3 edit add property <model>.<Name> <type>` | 向视图的 Go 代码添加属性并同步。`<type>`可以是`string`、`bool`、`float64`、`[]string`，也可以是以`Note`或`[]Note`形式指定的结构体；如果该结构体不存在，则会写入一个带有`ID`和`Title`的结构体 |
| `wails3 edit add action [--trigger <text>] [--takes <Struct>] <model>.<Name>` | 添加`func() error`方法并同步。`--trigger`用于补全其注释。`--takes Note`会将其设为`func(row Note) error`，列表中的每一行会使用该行作为参数调用它 |

## 读取和更改 Go 代码

| 命令 | 作用 |
| --- | --- |
| `wails3 edit code get <model>.<Name>` | 以 JSON 格式输出操作的 Go 代码，并包含`set`所需的哈希值 |
| `wails3 edit code set --hash <hash> <model>.<Name>` | 使用标准输入替换操作的 Go 代码。如果文件自执行`get`后发生过更改，则拒绝操作 |
| `wails3 edit code get-file <file.go\|model\|model.Name>` | 以 JSON 格式输出整个 Go 文件，即使该文件无法解析 |
| `wails3 edit code set-file --hash <hash> <file.go\|model\|model.Name>` | 使用标准输入替换整个 Go 文件。即使文本无法解析也会写入，结果会说明错误所在 |
| `wails3 edit code where <model>.<Name>` | 输出属性或操作的声明位置 |
| `wails3 edit code uses <name.view.json>` | 输出视图模型的每个成员能否移除；如不能，则说明原因 |
| `wails3 edit remove property [--type <type>] <model>.<Name>` | 移除项目中没有任何内容使用的属性并同步。如果某个视图或任何 Go 代码使用了该属性，或者该属性带有注释，则拒绝操作并说明原因 |
| `wails3 edit remove action <model>.<Name>` | 移除仍保持为`add action`所写存根的操作并同步。包含代码的操作会保留 |

## 处理数据对象

| 命令 | 作用 |
| --- | --- |
| `wails3 edit data new [--fields <fields>] <object>` | 创建数据对象及其生成的结构体。字段使用`title!,body:text,done:bool`格式，其中`!`会将字段设为必填；类型包括`string`、`text`、`bool`、`int`、`float64`、`time`和`[]string`。结果为 JSON |
| `wails3 edit data list\|show` | 列出对象，或输出一个数据文件 |
| `wails3 edit data add-field [--required] <object> <name[:type]>` | 添加字段，或恢复已移除的字段 |
| `wails3 edit data rename-field <object> <field> <name>` | 重命名字段，同时保留其 ID 和值，并更改使用该字段的视图 |
| `wails3 edit data remove-field [--force] <object> <field>` | 移除字段。如果某个视图使用了该字段，或记录中存有该字段的值，则拒绝操作。其列会保留 |
| `wails3 edit data scaffold [--view <name>] [--replace] <object>` | 写入一个包含列表、表单、“新建”、“保存”和“删除”的视图 |
| `wails3 edit data hook <object> <BeforeSave\|BeforeDelete>` | 在手写的 Go 代码中为钩子添加存根 |

## 检查和预览项目

| 命令 | 作用 |
| --- | --- |
| `wails3 edit toolkit` | 移动项目后，修复项目与 FluidUI 的链接 |
| `wails3 edit eject [--view <file>]` | 以一种方式将视图作为 Go 代码写入`views/<name>_view.go` |
| `wails3 edit check --json` | 验证视图、组件和主题 |
| `wails3 edit list --json` | 列出组件、属性和主题令牌 |
| `wails3 edit shot --out <file>` | 将视图绘制为 PNG。绑定文本会显示其属性名称。`--view`、`--dark`、`--width`和`--height`均为可选项 |

## 导入主题

| 命令 | 作用 |
| --- | --- |
| `wails3 edit import theme <css> <name>` | 转换 shadcn 样式表 |
| `wails3 edit import shadcn <directory>` | 生成转换工作清单 |
