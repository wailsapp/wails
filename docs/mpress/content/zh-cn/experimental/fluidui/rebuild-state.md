---
title: "在重新构建后保留状态"
description: "了解 wails3 dev 会将正在运行的构建中的哪些内容传递给替代它的新构建、会忽略哪些内容，以及如何在不保留任何内容的情况下启动。"
slug: "experimental/fluidui/rebuild-state"
sourcePath: "experimental/fluidui/rebuild-state.md"
---

保存 Go 文件时，`wails3 dev`会重新构建应用程序并启动新构建。
旧构建停止前，会将其状态传递给新构建。新窗口打开时，会保留你输入的值、之前所在的标签页、滚动位置以及文本光标的位置。

这种情况只会出现在`wails3 dev`以及使用它的 Constructor **Run**中。保存视图文件根本不会触发重新构建，因此也不会丢失任何内容：请参阅[视图文件](/experimental/constructor/views/)。构建完成的应用程序不会保留任何内容。

## 试一试

使用`wails3 dev`启动初始应用程序，在字段中输入你的名字，然后按**问候**。接着，在`main.go`中将`"Greet"`改为`"Say hello"`并保存。应用程序重新启动后，字段中仍有你的名字，问候语也仍然显示，同时终端会显示：

```text
[backend] Kept 2 values and 2 widget states across the rebuild
```

这两个值分别是字段中的文本和问候语。两个小部件状态分别是字段中的文本光标位置和焦点；焦点仍在按钮上。

## 按名称恢复属性

属性有名称时才会恢复。属性可通过以下两种方式之一获得名称。

- **将属性绑定到控件时，会根据控件 ID 和绑定所设置的内容为属性命名**。`fluidui.Input().ID("name").BindValue(name)`会将属性命名为`name.value`。初始应用程序的控件没有 ID，因此会按其位置命名：字段的属性名为`@flex1/input1.value`，标题的属性名为`@flex1/text1.text`。控件位置发生变化时，按位置生成的名称也会改变，例如在它上方添加另一个字段时。因此，如果属性值必须在这种情况下继续保留，请为控件指定 ID。绑定到多个控件的属性会保留第一个名称。
- **`Named`可为未绑定到任何控件的属性命名**，例如由代码维护的计数：

```go
count := fluidui.NewProperty(0).Named("count")
```

没有名称的属性会从`main`为其指定的值重新开始。

`fluidui.Nav`用于保存用户当前所在的页面以及后退和前进历史记录；将它绑定到控件后，也会以同样的方式恢复。

### 更改代码

每个属性的初始值都是代码为其指定的值，例如`fluidui.NewProperty(0)`中的`0`。只有当属性的初始值在两个构建中相同时，该属性才会恢复。

| 你的更改 | 重新构建后 |
| --- | --- |
| 未更改该属性的任何内容 | 它保留原来的值 |
| 更改其初始值，例如从`fluidui.NewProperty(0)`改为`fluidui.NewProperty(5)` | 它从5开始，因此会体现你的修改 |
| 在它保存的结构体中添加或删除字段 | 它通常从新的初始值开始，因为初始值也发生了变化 |
| 更改其类型，例如从`int`改为`string` | 它从初始值开始，终端会显示`count: its type changed from int to string, so it started fresh` |
| 添加属性 | 它从初始值开始 |

## 按 ID 恢复你对窗口所做的操作

每个小部件都有 ID：可以是你通过`.ID(...)`指定的 ID，否则就是根据它在窗口中的位置生成的 ID，例如`@flex1/input2`。在每个窗口中，你对小部件所做的操作会恢复到具有相同 ID 的小部件上：

- 滚动区域滚动到的位置
- 获得焦点的小部件
- 文本字段中的文本光标和选区
- 未绑定到任何属性的控件的值，前提是其初始值在两个构建中相同

| 控件 | 其值 |
| --- | --- |
| Input、Textarea | 文本 |
| Checkbox、Switch、Toggle | 是否选中 |
| Slider | 数值 |
| Select | 选项 |
| Radio group、Pagination | 选项 |
| Tabs | 当前显示的标签页 |
| Collapsible、Accordion | 哪些处于展开状态 |

### 控件的恢复方式

恢复控件时，会像用户亲自设置它一样对其进行设置，因此你的代码能收到相应事件：`OnChange`或`OnOpenChange`处理程序会运行，搜索框也会再次执行筛选。由绑定填充值的控件则会改为从其属性获取值，而该属性会按名称恢复。

### 延后添加的小部件和窗口名称

窗口打开后才添加的小部件，例如列表在数据到达时添加的行，会在新构建添加它时恢复状态。

首先按名称、然后按标题区分窗口。名称相同的两个已打开窗口会按打开顺序保留为`Notes`和`Notes (2)`。

## 永远不会保留的内容

- 没有名称的属性。使用`Named`为其命名。
- 机密值：绑定到密码字段的属性，或标有`MarkSecret`的属性。密码字段也不会保留文本光标或选区。
- 使用`fluidui.Computed`创建的计算值。它会根据其依赖项重新计算。
- 写成 JSON 后无法原样恢复的值，例如包含指针或函数的值。状态以 JSON 格式在内存中传递于两个构建之间，绝不会写入磁盘。
- 名称相同的两个属性，例如两个窗口各自创建一个属性，并将其绑定到具有相同 ID 的控件。两者都不会保留，终端会显示`count: two properties have this name, so neither was kept; give one its own with Named`。
- 任何不是值的内容：打开的文件、网络连接、goroutine。
- 网页的状态。前端开发服务器自身的重新加载会处理它。

对于无法保留的内容，终端在每个会话中只提示一次，而不会在每次保存时都提示。

## 值未恢复时

首先查看终端：任何无法保留的内容都会在第一次出现时报告。然后检查：

1. <strong>属性是否有名称？</strong>将它绑定到控件，或调用`Named`。
2. <strong>其初始值是否发生了变化？</strong>如果是，就应显示新的初始值。
3. <strong>小部件在两个构建中是否具有相同的 ID？</strong>根据计数器或随机值生成的 ID 在每次构建时都会不同。
4. <strong>它是否为机密值？</strong>机密值永远不会恢复。

### 旧构建响应缓慢时

如果正在运行的构建未在1.5秒内响应，新构建会在不保留任何内容的情况下启动，终端会显示
`the build that was running did not answer in time (paused in a debugger?), so this one started fresh`。
当应用程序停在断点处，或因过于繁忙而无法响应时，就会出现这种情况。Constructor 会先让停在断点处的应用程序继续运行，再进行重新构建，因此可以保留其状态。

### Windows 和移动设备

在 Windows 上，正在运行的构建会在新构建启动前停止，因此其状态会在停止前一刻被获取，并以相同方式恢复。

手机和平板电脑不会保留任何状态：应用程序在设备上运行，`wails3 dev`无法访问它。

## 启动时不保留任何状态

| 目的 | 操作 |
| --- | --- |
| 重启一次且不保留任何状态 | 在`wails3 dev`终端中输入`n`并按 Enter |
| 整个会话期间均不保留任何状态 | 运行`wails3 dev --fresh` |
| 在 Constructor 中重启且不保留任何状态 | 按下 Stop 旁边的**全新重启** |

## 运行时查看和更改值

使用相同的名称，无需重新构建即可查看和更改正在运行的应用程序的属性。Constructor 的**状态**面板会列出这些属性：请参阅[“状态”面板](/experimental/constructor/visual-editor/#the-state-panel)。AI 代理可以通过应用程序的工具执行相同操作：请参阅[屏幕截图和 AI 代理](/experimental/fluidui/agents/)。

下一步：[已知限制](/experimental/fluidui/what-to-expect/)。
