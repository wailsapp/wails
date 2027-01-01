---
title: "与 AI 智能体协作"
description: "让 AI 智能体编辑、检查和查看视图，并操作它构建的内容。"
slug: "experimental/constructor/agents"
sourcePath: "experimental/constructor/agents.md"
---

视图、组件、主题和数据都是普通文件，因此智能体也能完成本指南中的所有操作；每个项目都包含一个 `AGENTS.md`，说明具体方法。保持应用程序运行，以便观察变化，并尝试要求它进行修改，例如“使用新组件添加通知区段”。
[教程：使用 AI 智能体进行构建](/experimental/fluidui/agent-tutorial/)将逐步介绍整个过程，包括在你观察时用 Constructor 构建组件。

@image{light="/assets/constructor/agent-wizard-light.webp" dark="/assets/constructor/agent-wizard-dark.webp" alt="智能体构建新组件时的最后一步：将 Constructor 添加到 Claude Code 的命令、供其他智能体使用的 MCP 服务器，以及要向智能体提出的要求" expand}

## 智能体可使用的工具

智能体使用与你相同的工具：

```sh
wails3 edit list --json       # every component, property and theme token
wails3 edit check --json      # problems, naming the node and property at fault
wails3 edit shot --out a.png  # a picture of the view; add --height 900 for a long one
```

支持 MCP 的智能体可以使用 `wails3 mcp` 直接完成此操作。智能体会启动它；它只能在启动目录内工作，因此请在该目录中添加它：

```sh
claude mcp add wails -- wails3 mcp      # Claude Code
codex mcp add wails -- wails3 mcp       # Codex
```

其他智能体使用 `{ "mcpServers": { "wails": { "command": "wails3", "args": ["mcp"] } } }`。
如果在终端中手动运行，`wails3 mcp`会改为在一个空闲端口上提供 Streamable HTTP，并输出地址和令牌。`--stdio`和`--http`用于选择，`--port`用于设置端口，`--root`用于设置其可在其中工作的文件夹。

它有 34 个工具。其中十四个用于视图：`wails_view_catalog`、`wails_view_files`、`wails_view_read`、`wails_view_write`、`wails_view_check`、`wails_view_shot`、`wails_view_add_property`、`wails_view_add_action`、`wails_view_method_read`、`wails_view_method_write`、`wails_view_file_read`、`wails_view_file_write`、`wails_view_remove_property`和`wails_view_remove_action`。八个用于数据对象，且不会编译任何内容：`wails_data_list`、`wails_data_read`、`wails_data_new`、`wails_data_add_field`、`wails_data_rename_field`、`wails_data_remove_field`、`wails_data_scaffold`和`wails_data_add_hook`。十二个用于创建和运行项目：`wails_project_templates`、`wails_project_init`、`wails_project_inspect`、`wails_project_shot`、`wails_project_doctor`、`wails_project_task_list`、`wails_project_task_run`、`wails_project_build`、`wails_project_dev_start`、`wails_project_generate_bindings`、`wails_job_status`和`wails_job_stop`。`wails_project_shot`使用实际值绘制整个应用程序，而`wails_view_shot`绘制单个视图并显示绑定属性的名称。

每次写入都会落到 `views/` 中，因此正在运行的应用程序会重新绘制，并且工作成果已经保存。`wails_view_write`可以写入未通过验证的文件，因为智能体经常需要经过这种中间状态；它会返回`ok`和`problems`，与`wails_view_check`相同。写入操作需要会话令牌，`wails3 mcp`会在给智能体的说明中提供该令牌。设置`WAILS_MCP_TOKEN`可指定你自己的令牌。

## 让智能体使用正在运行的应用程序

若还要让智能体查看和使用正在运行的应用程序，请使用环回地址启动它：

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

随后，智能体可以连接到 `http://127.0.0.1:8765/mcp`，以使用`inspect`、`screenshot`和`input`；它可以操作刚刚构建的内容，并观察组件事件到达。这也适用于由 Go 创建的窗口，如[屏幕截图和 AI 智能体](/experimental/fluidui/agents/)所示。

### 何时启用端口

普通的 `wails3 dev` 默认会关闭此功能，除非你设置该地址，因为计算机上的任何程序都可能访问它。在 Constructor 中运行会为该次运行启用此功能，因为 Preview 和检查需要使用它：它仅在 `127.0.0.1` 的空闲端口上侦听，Console 会输出地址。构建后的应用程序绝不会包含此功能。

## 在你观察时构建组件

智能体可以像写入视图一样，使用 `wails_view_write` 写入组件文件。若要观察它构建组件，并撤销你不满意的更改，请在 Library 中依次选择<strong>新建组件…</strong>和<strong>让智能体构建</strong>。最后一步会提供将 Constructor 添加到 Claude Code 的命令、以 JSON 形式供其他智能体使用的同一服务器，以及要向智能体提出的要求。在 Component Editor 中打开组件后，选择<strong>询问智能体…</strong>可重新显示该步骤。

### 智能体获得的工具

随后，只要向导或组件处于打开状态，Constructor 就会仅在这台计算机上的 `http://127.0.0.1:8766/mcp` 侦听；如果该端口已被占用，则使用空闲端口。它需要命令携带的令牌；该令牌会被保留，因此只需运行一次命令。智能体会获得以下工具，但无法使用你的鼠标、键盘或关闭按钮：

| 工具 | 作用 |
| --- | --- |
| `component_get` | 获取打开的组件：其名称、文件、是否已保存、属性、事件、树、`ok`和`problems` |
| `component_create`, `component_open` | 新建组件，可通过 `clone` 从某个类型开始；或者打开项目中的某个组件 |
| `component_catalog` | 获取可用于构建组件的内容；使用 `type` 时，还可获取该内容的属性、选项和事件 |
| `component_set_tree`, `component_set_node` | 替换整棵树，或更改单个节点的`props`、`style`或`children` |
| `component_set_props` | 获取其标签、说明、Library 区段、属性和事件 |
| `component_expose` | 允许每处使用以自定义名称设置节点的属性，或将节点的事件转换为组件的事件之一 |
| `component_preview` | 获取画布和每种状态在浅色与深色模式下的图像 |
| `component_save` | 写入 `views/components/<name>.component.json`，并拒绝会导致无法加载的内容 |
| `component_delete` | 删除组件；只要仍有内容使用它，就会拒绝删除，除非 `inline_uses` 为 true |

每项更改都是一次可撤销的操作；在 `component_save` 之前，任何更改都不会写入项目。

下一步：[背景、shadcn 导入、动效、窗口和构建](/experimental/constructor/more/)。
