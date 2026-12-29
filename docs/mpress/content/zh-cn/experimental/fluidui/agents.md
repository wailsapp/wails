---
title: "截图与 AI 智能体"
description: "AI 智能体可以检查正在运行的应用程序、为其截图并操控它，还能在屏幕上不显示窗口的情况下绘制窗口。"
slug: "experimental/fluidui/agents"
sourcePath: "experimental/fluidui/agents.md"
---

到目前为止，所有内容都在一个 Go 文件中，因此智能体也能完成这些操作。每个项目都包含一个
`AGENTS.md`，说明具体方法：如何运行项目、如何查找小部件，以及元素和绑定如何工作。试着要求它进行一项更改，例如“在笔记下方添加字数统计”。
[教程：使用 AI 智能体构建](/experimental/fluidui/agent-tutorial/)将指导你连接智能体，涵盖从创建应用程序到添加组件，再到操作其构建成果的完整过程。

@image{light="/assets/fluidui/agent-light.webp" dark="/assets/fluidui/agent-dark.webp" alt="智能体正在工作，并启用了 show_input：其指针位于名称字段中，输入的字母显示在窗口下方" expand}

## 截图

智能体可以像你一样查看自己的工作成果：

```sh
wails3 shot                  # draw the first window to shot.png
wails3 shot --dark           # the same in dark mode
wails3 shot --width 800 --height 900 --out tall.png
```

@image{light="/assets/fluidui/wails3-shot-light.webp" dark="/assets/fluidui/wails3-shot-dark.webp" alt="wails3 shot 绘制的入门应用程序，屏幕上没有显示窗口" expand}

`wails3 shot`会在不显示窗口的情况下构建并运行项目，绘制第一个窗口后停止，因此可在终端和虚拟机中运行。位于屏幕外的真实窗口会按显示缩放比例截图，并使用现有的任意图形设备，包括软件图形设备。构建错误会以文本形式返回。它显示的是第一帧：各属性保留`main`赋予的值，并且尚未按下任何按钮。请在
`app.Run`之前设置属性，以查看相应状态。

## 连接智能体

`wails3 mcp`是由智能体自行启动、用于处理项目的 MCP 服务器。它可以根据模板创建项目、绘制项目，并编辑视图和数据文件。请在智能体将要工作的文件夹中添加它，因为它只能在该文件夹内工作：

```sh
claude mcp add wails -- wails3 mcp      # Claude Code
codex mcp add wails -- wails3 mcp       # Codex
```

其他智能体使用`{ "mcpServers": { "wails": { "command": "wails3", "args": ["mcp"] } } }`。
服务器会自行向智能体提供其令牌。服务器为 Go 项目提供的工具包括：列出模板的
`wails_project_templates`、根据模板创建项目的`wails_project_init`，以及返回图片的`wails3 shot`——即`wails_project_shot`。
其余工具请参阅[使用 AI 智能体工作](/experimental/constructor/agents/)。

## 使用正在运行的应用程序

若还要使用正在运行的应用程序，智能体需要通过一个环回地址访问它。
此地址仅适用于桌面应用程序；iOS 应用程序不提供该地址。

@tabs{sync-key="platform"}
[macOS]
```sh
WAILS_FLUIDUI_MCP=127.0.0.1:8765 wails3 dev
```

[Windows]
在 PowerShell 中：

```powershell
$env:WAILS_FLUIDUI_MCP = "127.0.0.1:8765"; wails3 dev
```

[Linux]
```sh
WAILS_FLUIDUI_MCP=127.0.0.1:8765 wails3 dev
```

@end

### 添加应用程序服务器

窗口打开后，它会在`http://127.0.0.1:8765/mcp`上提供[MCP](https://modelcontextprotocol.io)服务，日志中也会显示相应信息。将它添加到智能体：

```sh
claude mcp add --transport http app http://127.0.0.1:8765/mcp   # Claude Code
codex mcp add app --url http://127.0.0.1:8765/mcp               # Codex
```

### 用于正在运行的应用程序的工具

服务器向智能体提供以下工具：

| 工具 | 作用 |
| --- | --- |
| `inspect` | 所有小部件：你为其指定的 ID、类型、文本、屏幕位置，以及其是否获得焦点、隐藏或禁用。滚动区域还会提供`scroll_x`、`scroll_y`和`scrolling`；`settled`则表示是否仍有平滑滚动正在进行 |
| `input` | 像用户操作一样，依次执行点击、滚动、按键和文本输入。回复内容很精简；详见下文 |
| `screenshot` | 由 GPU 绘制的窗口显示内容 |
| `view_trace` | 由此产生的结果：事件、操作以及每个发生更改的属性 |
| `show_input` | 在窗口中绘制智能体的指针、点击和输入的按键，使截图和录制内容能够显示这些操作，如上图所示 |
| `logs` | 应用程序记录的日志，显示方式与浏览器控制台相同。详见下文 |
| `frame_timing` | 窗口绘制的流畅程度。详见下文 |
| `start_video`, `stop_video` | 窗口录制内容 |
| `list_properties`, `get_property`, `set_property` | 读取和更改指定的属性。详见下文 |
| `windows`, `select_window`, `raise_window` | 打开的窗口、其他工具所操作的窗口，以及请求将该窗口置于前台。详见下文 |
| `close_window` | 请求关闭窗口，效果与点击窗口的关闭按钮相同 |
| `add_components`, `replace_components` | 仅在内存中更改小部件以进行实验，因此重新启动后这些更改会丢失 |

### 输入操作的回复

`input`返回`ok`、`focused`（获得焦点的小部件 ID）、`viewport`和`settled`，
而非整个树；对于每次点击，整个树约为58 KB。设置`"inspect": "changed"`后，还可获取状态或边界与上一次`inspect`或`changed`/`full`
回复不同的小部件；已消失的 ID 作为`removed`返回，也可通过`"inspect": "full"`获取所有小部件。
`add_components`和`replace_components`接受相同的选项，默认值为`changed`。
平滑滚动会跨多个帧播放动画。包含滚动操作的`input`批次会等待滚动停止后再回复，最长等待
3秒，因此`bounds`会反映小部件的实际位置，而`settled`则表示滚动是否已停止。

### 隐藏的窗口

被遮挡或最小化的窗口可能会停止绘制，因为包括 GNOME 在内的 Wayland 合成器不会向隐藏窗口发送帧，而窗口只有在绘制时才会更新。
如果约2秒内没有收到帧，`inspect`、`list_properties`、`get_property`和
`frame_timing`会根据最后绘制的帧作出响应，并包含`"stale": true`和
`last_frame_age_ms`。需要帧的工具（例如`input`和`screenshot`）会立即失败并报告“the window isn't drawing”，而不会等待30秒。取消窗口遮挡后，这些工具便可恢复工作。`raise_window`只会请求窗口系统提升窗口并使其获得焦点，
合成器可能会拒绝该请求。Wayland 上的 GNOME 会忽略程序的焦点请求，但工具仍会回复已发出请求。如果窗口未出现在前台，请自行将其置于前台。

在 Linux 上，被设为隐藏的窗口（例如由托盘图标显示的窗口）在首次显示前没有内容，因此在此之前，`windows`不会列出该窗口。

### 地址已被占用

如果另一个运行实例仍占用该地址，日志会立即予以说明，窗口将等待它退出，最长等待
30秒；`wails3 dev`在旧构建停止前启动新构建时需要这种行为。

### 剪贴板

在`WAILS_FLUIDUI_MCP`下，每个窗口的剪贴板仅供智能体会话使用，因此测试不会改动你的任何内容。应用程序内的复制和粘贴可以正常工作，但粘贴从其他程序复制的文本不会产生任何效果。设置
`WAILS_FLUIDUI_MCP_CLIPBOARD=system`可改用系统剪贴板。

### 重新构建

在`wails3 dev`下每次保存都会在同一地址重新启动应用程序，并恢复其属性和已输入的内容。

### 属性

`list_properties`会列出应用程序的命名属性及其 Go 类型和值，`get_property`则读取其中一个属性。这些名称对应重新构建时保留的属性，例如与字段`name`绑定的属性所使用的
`name.value`。请参阅[在重新构建后保留状态](/experimental/fluidui/rebuild-state/)。应用程序运行期间，`set_property`会像控件一样更改其中一个属性，因此与该属性绑定的内容也会随之变化。值是符合属性类型的 JSON，例如`"Ada"`或`5`；类型错误的值会被拒绝。
`fluidui.Nav`接受一个位置（例如`"settings"`）或完整历史记录
`{"entries": ["home", "settings"], "at": 1}`。机密属性会列出但不显示值，并且无法读取或更改。`view_trace`会将每次更改显示为`set from outside`。

### 日志

`logs`会返回自应用程序第一个窗口打开以来，通过 Go 的`log`包写入的内容，其中包括 slog 的默认日志记录器和工具包自身的消息，显示方式与浏览器控制台相同。将上一次回复中的`next`作为`since`传入，即可只读取新增内容。它无法获取直接写入 stderr 的内容，也无法获取使用自有处理程序的日志记录器所写入的内容，例如 Wails 应用程序日志记录器。若要同时读取这些内容，请通过
`slog.Default()`记录日志。系统会保留最后2000行。

### 帧计时

`frame_timing`用于衡量窗口绘制的流畅程度。先使用`"reset": true`调用它，执行要测量的操作（滚动长列表、打开页面），然后再次调用。对于每个改变了画面的帧，它会报告该帧与前一帧之间的间隔及其占用的 CPU 时间，包括 p50、p95、p99 和最慢值（单位为毫秒），以及在60、120和144 Hz 刷新率下，耗时超过一个刷新周期的帧所占比例。代理连接期间，窗口还会以不超过显示器刷新率的稳定速率绘制画面未发生变化的帧。这些帧计入每秒帧数，但不计入耗时统计。代理自身的输入会在随后到来的此类帧中处理，因此点击后的首次变化需要等待一帧：应测量会连续绘制多帧的滚动和动画，而不是单次点击。此功能不会测量 GPU 自身的耗时。

### 访问

直接使用`wails3 dev`时，此功能处于关闭状态，因为计算机上的任何程序都可能访问该地址，而且构建后的应用程序完全无法提供此服务。

下一篇：[教程：使用 AI 代理进行构建](/experimental/fluidui/agent-tutorial/)。
