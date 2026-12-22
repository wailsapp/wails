---
title: "教程：使用 AI 智能体进行构建"
description: "将编码智能体连接到 Wails，让它创建应用、添加组件，并操作它构建的界面。"
slug: "experimental/fluidui/agent-tutorial"
sourcePath: "experimental/fluidui/agent-tutorial.md"
---

在本教程中，编码智能体负责工作，你只需观看。它会创建应用、查看自己绘制的界面、添加一个组件并使用三次，然后点击运行中应用里的按钮。后半部分，它会向一个由视图组成的项目添加组件：先将其添加为文件，再在你观看时通过 Constructor 添加。

@image{light="/assets/fluidui/agent-tutorial-light.webp" dark="/assets/fluidui/agent-tutorial-dark.webp" alt="智能体在本教程中构建的应用：由一个组件生成的三个卡片，上方带有问候表单" expand}

大约需要 20 分钟。你需要：

- 按照[启用方法](/experimental/fluidui/#turn-it-on)的说明安装`wails3`并启用 FluidUI。`wails3 doctor` 应能通过。
- 一个支持[MCP](https://modelcontextprotocol.io)的智能体。此处的命令适用于[Claude Code](https://claude.com/claude-code)，同时也提供了适用于 Codex 以及任何读取常规 JSON 配置的智能体的等效命令。

## 三个服务器

智能体通过三个 MCP 服务器访问 Wails。你将接触到全部三个服务器：

| 服务器 | 启动方式 | 智能体用它做什么 |
| --- | --- | --- |
| `wails3 mcp` | 由智能体启动 | 创建项目、绘制项目、编辑视图、组件和数据文件，以及执行构建 |
| 运行中的应用 | `WAILS_FLUIDUI_MCP=127.0.0.1:8765 wails3 dev` | 查看控件、点击和输入、截取屏幕截图并读取操作结果 |
| Constructor | **新建组件**，然后选择**让智能体构建它** | 在你观看时，在组件编辑器中逐步构建组件，每一步均可单独撤销 |

智能体还会读取每个新项目都包含的`AGENTS.md`。它是这类项目的指南，介绍如何运行项目、控件、状态和组件的工作方式，以及每项工具的用途。旁边的`CLAUDE.md`会将 Claude Code 引导至该指南。

这些服务器并非[LLM Control (MCP)](/guides/mcp-service/)服务器；后者用于使用`mcp`标签构建的 Web 应用。

## 1. 连接`wails3 mcp`

### 添加服务器

为智能体创建一个工作文件夹，并在其中添加服务器：

```sh
mkdir agent-apps
cd agent-apps
claude mcp add wails -- wails3 mcp
```

### 其他智能体

对于 Codex，请使用`codex mcp add wails -- wails3 mcp`。其他任何智能体都使用以下配置：

```json
{ "mcpServers": { "wails": { "command": "wails3", "args": ["mcp"] } } }
```

### 检查连接

检查它能否连接：

```sh
claude mcp list
```

```text
wails: wails3 mcp - ✔ Connected
```

### 作用范围和令牌

智能体会在其工作文件夹中启动服务器，该服务器只能在此文件夹内工作。智能体连接时读取的服务器说明中带有一个令牌。对于每个会更改内容或启动进程的工具，智能体都会将该令牌作为`token`发送；仅执行读取或绘制的工具不需要令牌。你无需复制它。

`claude mcp add`会使服务器仅用于此文件夹。使用`--scope project`时，它会改为写入`.mcp.json`，供所有打开该文件夹的人使用；此后 Claude Code 会将其列为“等待批准”，直到你在该文件夹中启动`claude`并批准它。

## 2. 让它创建应用

### 让智能体创建应用

在`agent-apps`中启动智能体，然后提出以下要求：

```text
Use the wails MCP server to make a native Wails application called pulse. It has a
greeting form, and under it two tiles: Visits 1,204 and Sign-ups 87. Show me a picture.
```

### 智能体调用的内容

观察它调用的内容：

1. `wails_project_templates`会列出模板。标记为`native`的模板由 GPU 绘制，不使用 Web 前端。`fluid-starter`是空白模板，而六种布局（例如`fluid-sidebar`和`fluid-tray`）则以一种已完成布局的应用框架为起点。
2. 使用`name: pulse`和`template: fluid-starter`调用`wails_project_init`会创建`agent-apps/pulse`，并返回其中的内容。
3. 它会读取`pulse/AGENTS.md`和`main.go`，并使用自己的文件工具修改`main.go`。整个界面都在这一个文件中。
4. `wails_project_shot`会构建应用并绘制其第一个窗口，而不在屏幕上显示窗口，然后返回图像。如果构建失败，则会改为返回编译器消息，每条消息都包含文件和行号；智能体随后会修复代码并重试。

### 窗口大小和图像

初始项目的窗口大小为420×220，截图只显示窗口容纳得下的内容。智能体在第一张图中可能会看到卡片被截断或挤压，并按照`AGENTS.md`中的指示，增大`FluidUIWindowOptions`里的`Width`和`Height`。560×300足以容纳表单和一行卡片。图像按显示器的缩放比例绘制：在 Retina Mac 上为1120×600，在缩放比例为100% 的显示器上为560×300。

如果它创建的是 Web 应用，说明它选择了默认模板。请明确指定`fluid-starter`。

## 3. 添加组件

### 提出更改要求

要求进行一项需要多次使用同一界面片段的更改：

```text
Make the tile a component, and add a third one: Revenue £3,420.
```

### Go 中的组件

在 Go 中，组件是一个返回`Element`的函数。由于`AGENTS.md`展示了具体做法，智能体会编写类似下面的组件：

```go
// statTile is a caption over a large number.
func statTile(id, caption string, value fluidui.Ref[string]) fluidui.Element {
	return fluidui.Card(
		fluidui.Text(caption).ID(id+"-caption").FontSize(12).Muted(),
		fluidui.Text("").ID(id+"-value").BindText(value).FontSize(28).Weight(700),
	).ID(id).Gap(4).Padding(16).Grow(1).Basis(fluidui.Px(0))
}
```

```go
visits, signups, revenue := fluidui.NewProperty("1,204"), fluidui.NewProperty("87"), fluidui.NewProperty("£3,420")
fluidui.FlexRow(
	statTile("visits", "Visits", visits),
	statTile("signups", "Sign-ups", signups),
	statTile("revenue", "Revenue", revenue),
).ID("tiles").Gap(12)
```

### 可复用的原因

有两点使它可以复用。由于窗口中的 ID 必须唯一，其内部的每个 ID 都以传入的 ID 开头，因此第二个卡片的数字 ID 是`signups-value`。此外，它以`fluidui.Ref`的形式接收值，因此该值由属性驱动。通过操作设置`revenue`后，卡片会随之更新。`Grow(1).Basis(fluidui.Px(0))`让三个卡片在这一行中各占相同比例。

`wails_project_shot`会在宽度为560的窗口中显示结果，也就是本页顶部的图像。在较窄的窗口中，“£3,420”会换行，智能体随后会再次加宽窗口。

## 4. 让它操作运行中的应用

截图只是第一帧。要点击按钮，智能体需要应用处于运行状态，并有一个可供访问的环回地址。在你自己的终端中，进入`agent-apps/pulse`并执行：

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

### 连接到运行中的应用

窗口打开后，日志会显示`View automation: http://127.0.0.1:8765/mcp`。从`agent-apps`将该服务器添加到智能体：

```sh
claude mcp add --transport http app http://127.0.0.1:8765/mcp
```

对于 Codex，请使用`codex mcp add app --url http://127.0.0.1:8765/mcp`。重启智能体，使其发现新服务器，然后提出以下要求：

```text
In the running app, type Ada in the name field, press Greet, and show me the window.
```

### 智能体执行的操作

它会调用`inspect`获取每个控件的 ID 和位置，然后像真人一样调用`input`，点击输入框、输入内容并点击**问候**。`view_trace`会显示由此触发的事件：输入框发生更改、按钮执行操作，以及问候语从“你是谁？”变为“你好，Ada”。`screenshot`会返回窗口在屏幕上的当前画面。

### 保存时重新构建

每次保存`main.go`都会重新构建应用，并在同一地址上重启，同时恢复已输入的内容。如果工具在重启期间失败，智能体会重试。要查看智能体的操作，请让它先调用`show_input`：之后的屏幕截图会显示它的指针、点击位置和输入的内容。

除非设置`WAILS_FLUIDUI_MCP`，否则不会有任何服务监听；构建后的应用程序也无法提供该服务。

## 5. 视图项目中的组件

由视图组成的项目使用 JSON 文件描述其界面。Constructor 负责编辑这些文件，正在运行的应用程序会在文件发生变化时重新绘制界面。在这种项目中，组件是`views/components/`中的一个文件，并会列在 Constructor 的组件库中。请提出以下要求：

```text
Make a views project called stats with a component stat-tile, a caption over a number.
Use it twice on the home view, for Visits 1,204 and Sign-ups 87, and show me.
```

### 编写组件文件

代理使用`template: views-blank`调用`wails_project_init`，读取说明组件文件格式的新`AGENTS.md`，然后使用`wails_view_write`写入`views/components/stat-tile.component.json`：

```json
{
  "version": 1,
  "description": "A number with a caption",
  "category": "display",
  "props": [
    { "name": "caption", "default": "Total" },
    { "name": "value", "default": "0" }
  ],
  "root": {
    "id": "tile",
    "type": "card",
    "children": [
      { "id": "caption", "type": "text", "props": { "text": "{caption}", "muted": true } },
      { "id": "value", "type": "heading", "props": { "text": "{value}", "level": 2 } }
    ]
  }
}
```

### 在视图中使用组件

文件名就是新类型的名称，因此视图以`"type": "stat-tile"`使用它。代理在`views/home.view.json`中向页面的`children`添加一行两个组件；这些组件位于`windows[0].root.children`。`flex-grow`配合值为零的`flex-basis`，可让它们均分这一行：

```json
{
  "id": "tiles",
  "type": "row",
  "style": { "gap": "12px" },
  "children": [
    { "id": "visits", "type": "stat-tile", "props": { "caption": "Visits", "value": "1,204" },
      "style": { "flex-grow": "1", "flex-basis": "0px" } },
    { "id": "signups", "type": "stat-tile", "props": { "caption": "Sign-ups", "value": "87" },
      "style": { "flex-grow": "1", "flex-basis": "0px" } }
  ]
}
```

### 检查结果

`wails_view_catalog`会列出视图可使用的所有类型，其中包括新类型。每次写入都会返回`ok`和所有`problems`，并指出出错的文件、节点和属性；代理会按照这些信息修复问题。`wails_view_shot`绘制单个视图，并显示绑定属性的名称。`wails_project_shot`使用实际值绘制整个应用程序。无需重新构建。文件写入后，正在运行的应用程序会立即获得该组件。

## 6. 在你查看的同时用 Constructor 构建组件

如果想实时查看每项更改，并撤销不满意的更改，请让代理在 Constructor 中工作：

1. 打开项目：`wails3 constructor stats`。
2. 在组件库中依次选择**新建组件…**、**让代理构建组件**和**下一步**。
3. 为组件命名（例如`trend-badge`），并说明其用途：“用小徽章表示数字的增减变化”。选择**下一步**。

@image{light="/assets/constructor/agent-wizard-light.webp" dark="/assets/constructor/agent-wizard-dark.webp" alt="由代理构建新组件时的最后一步：将 Constructor 添加到 Claude Code 的命令、供其他代理使用的 MCP 服务器，以及要向代理提出的要求" expand}

### 连接代理

最后一步有三项内容可供复制：

- **命令**：在系统打开的 shell 中运行，用于将 Constructor 添加到 Claude Code。其形式如下：

  ```sh
  cd <project> && claude mcp add --transport http constructor http://127.0.0.1:8766/mcp --header "Authorization: Bearer <token>"
  ```

  令牌保存在这台计算机上，因此只需添加一次服务器。
- **MCP 服务器**：以 JSON 格式提供，供其他任何代理使用。
- **要提出的要求**：用提及这些工具的文字说明组件名称、项目及其用途。

运行该命令，在项目中启动代理，然后粘贴要提出的要求。代理连接后，下方的圆点会变成绿色，并显示**已连接**。此时可以选择**打开编辑器**，也可以让代理的首次更改将其打开。

### 代理使用的工具

代理使用以下工具进行构建。每项更改对你而言都是一个可撤销的步骤；在`component_save`之前，任何更改都不会写入项目：

| 工具 | 作用 |
| --- | --- |
| `component_get` | 当前打开的组件：其属性、事件、树结构和所有问题 |
| `component_create`, `component_open` | 新建组件，或打开项目中的现有组件 |
| `component_catalog` | 可用于构建组件的内容；使用`type`时，还包括该内容的属性 |
| `component_set_tree`, `component_set_node` | 替换整个树结构，或更改一个节点 |
| `component_set_props` | 组件的标签、说明、组件库分区、属性和事件 |
| `component_expose` | 允许每个实例设置内部节点的属性，或触发组件自身的事件 |
| `component_preview` | 画布及每种状态在浅色和深色模式下的图像 |
| `component_save`, `component_delete` | 写入`views/components/<name>.component.json`，或删除一个组件 |

对于该徽章，代理会将一个`badge`和一个弱化显示的`text`放在同一行，并将徽章的文本公开为`change`，将其变体公开为`tone`，再将文本公开为`period`。这样，每个实例都可以指定`{ "change": "-3%", "tone": "danger" }`。

### 访问限制

Constructor 仅监听这台计算机，并且只在向导或组件处于打开状态时监听。它只提供组件工具，不提供其他功能。代理无法控制你的鼠标、键盘或关闭按钮。

## 出现问题时

- <strong>服务器显示“等待批准”。</strong>添加服务器时使用了`--scope project`。请在该文件夹中启动`claude`并批准它，或不使用`--scope`重新添加。
- **“位于允许的 MCP 根目录之外”。**`wails3 mcp`只能在代理启动时所在的文件夹内工作。请在包含这些项目的文件夹中启动代理。
- <strong>应用程序的工具停止响应。</strong>每次保存都会重启应用程序。请等待日志中出现`View automation`，然后重试。
- **虚拟机中没有画面。** `wails3 shot`不需要 GPU。要在 Windows 或 Linux 上使用`wails3 dev`，请设置`WAILS_FLUIDUI_SOFTWARE=1`。
- <strong>Constructor 命令中的端口不是8766。</strong>其他程序已占用8766，因此 Constructor 选择了一个空闲端口。请运行它显示的命令，其中包含正确的端口。

前两个服务器的所有工具均列在[屏幕截图和 AI 代理](/experimental/fluidui/agents/)中；视图工具则列在[使用 AI 代理](/experimental/constructor/agents/)中。

下一篇：[构建和打包](/experimental/fluidui/build/)。
