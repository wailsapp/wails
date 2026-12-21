---
title: "命令参考"
description: "FluidUI 项目的所有 wails3 命令及更新方法。"
slug: "experimental/fluidui/reference"
sourcePath: "experimental/fluidui/reference.md"
---

## 命令

| 命令 | 作用 |
| --- | --- |
| `wails3 init -n <name> -t fluid-starter` | 使用 Go 创建项目，具体参见[创建应用程序](/experimental/fluidui/#create-an-application)。添加`--look australis`可使用另一种外观；添加`--no-git`可不创建仓库 |
| `wails3 init -n <name> -t fluid-sidebar` | 从布局创建项目：`fluid-sidebar`、`fluid-tray`、`fluid-navbar`、`fluid-list-detail`、`fluid-wizard`或`fluid-launcher`，具体参见[从布局开始](/experimental/fluidui/#start-from-a-layout) |
| `wails3 init -n <name> -t fluid-motion` | 创建动效导览，即一个包含各种动画的`main.go` |
| `wails3 init -n <name> -t fluid-components` | 创建组件库：使用 Go 实时呈现可供复制的[所有组件](/experimental/fluidui/components/) |
| `wails3 init -n <name> -t demo-notes` | 创建示例：`demo-notes`、`demo-tasks`、`demo-dashboard`、`demo-chat`、`demo-gallery`或`demo-settings`。每个示例都包含样例数据以及说明查看要点的 README |
| `wails3 init -l --json` | 以 JSON 格式列出模板 |
| `wails3 docs` | 在浏览器中打开 Wails 文档的首个应用程序指南 |
| `wails3 dev` | 像“运行”一样启用实时重新加载。每个项目只能运行一个实例。重新构建会保留应用程序状态；`--fresh`不保留任何状态，而输入`n`后按 Enter 会重启一次且不保留任何状态：参见[在重新构建后保留状态](/experimental/fluidui/rebuild-state/) |
| `wails3 build` | 构建应用程序 |
| `wails3 package` | 生成`.app`、安装程序或 Linux 软件包 |
| `wails3 shot` | 在不显示窗口的情况下，将第一个窗口绘制到`shot.png`：由屏幕外的真实窗口使用当前可用的图形设备，按显示缩放比例截图。`--out`、`--dark`、`--width`和`--height`为可选项；`--view <file>`无需运行项目即可绘制视图 |
| `wails3 mcp` | 运行项目 MCP 服务器：提供34工具，包括视图工具和`wails_data_*`工具；后者的作用与`wails3 edit data`相同 |

视图和 Constructor 的命令位于[Constructor 命令](/experimental/constructor/commands/)中。

## 更新 FluidUI

要更新，请再次运行`go install github.com/wailsapp/wails/v3/cmd/wails3@latest`。与工具包的其余部分一样，渲染器也随该版本提供。

下一步：[已知限制](/experimental/fluidui/what-to-expect/)。
