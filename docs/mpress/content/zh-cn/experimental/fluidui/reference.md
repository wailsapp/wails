---
title: "命令参考"
description: "FluidUI 项目的所有 wails3 命令及更新方法。"
slug: "experimental/fluidui/reference"
sourcePath: "experimental/fluidui/reference.md"
---

## 命令

| 命令 | 作用 |
| --- | --- |
| `wails3 init -n <name> -t fluid-starter` | 使用 Go 创建项目，具体操作参见[创建应用程序](/experimental/fluidui/#create-an-application)。添加`--look australis`可使用另一种外观，添加`--no-git`则不创建代码仓库 |
| `wails3 init -n <name> -t fluid-sidebar` | 从布局创建项目：`fluid-sidebar`、`fluid-tray`、`fluid-navbar`、`fluid-list-detail`、`fluid-wizard`或`fluid-launcher`，具体操作参见[从布局开始](#heading-1) |
| `wails3 init -n <name> -t fluid-motion` | 创建动效导览：一个包含各种动画的`main.go` |
| `wails3 init -n <name> -t fluid-components` | 创建组件库：[一个实时组件展示库](/experimental/fluidui/components/)，其中包含可供复制的 Go 代码 |
| `wails3 init -n <name> -t demo-notes` | 创建示例：`demo-notes`、`demo-tasks`、`demo-dashboard`、`demo-chat`、`demo-gallery`或`demo-settings`。每个示例都附带样例数据和一份说明重点内容的 README |
| `wails3 init -l --json` | 以 JSON 格式列出模板 |
| `wails3 docs` | 在浏览器中打开 Wails 文档的首个应用程序指南 |
| `wails3 dev` | 像“运行”操作一样启用实时重载。每个项目只能运行一个实例。重新构建会保留应用状态；`--fresh`不会保留任何状态，而按`n`后再按 Enter 会重启一次且不保留任何状态：参见[在重新构建后保留状态](/experimental/fluidui/rebuild-state/) |
| `wails3 build` | 构建应用程序 |
| `wails3 package` | 创建`.app`、安装程序或 Linux 软件包 |
| `wails3 shot` | 在没有可见窗口的情况下，将第一个窗口绘制到`shot.png`：由屏幕外的真实窗口使用当前图形设备按显示缩放比例截图。`--out`、`--dark`、`--width`和`--height`均为可选项；`--view <file>`无需运行项目即可绘制视图 |
| `wails3 mcp` | 运行项目 MCP 服务器：提供34工具，包括视图工具以及功能与`wails3 edit data`相同的`wails_data_*`工具 |

视图和 Constructor 的命令参见[Constructor 命令](/experimental/constructor/commands/)。

## 从布局开始

这些模板也属于`main.go`，每个模板都已布置好一种常见的应用程序结构，可直接填充内容。可以用其中一个替代`fluid-starter`，例如
`wails3 init -n hello -t fluid-sidebar`：

| 模板 | 说明 |
| --- | --- |
| `fluid-sidebar` | 标准窗口：在系统的磨砂背景上显示页面侧边栏，旁边是纯色内容区域 |
| `fluid-tray` | 位于系统托盘（在 macOS 上则位于菜单栏）的应用程序，点击其图标可打开一个小面板 |
| `fluid-navbar` | 顶部横向导航栏，下方是页面侧边栏和所选页面 |
| `fluid-list-detail` | 列表与所选条目的详细信息并排显示，中间有一条可拖动的分隔线 |
| `fluid-wizard` | 设置向导：包含操作步骤、进度条、“上一步”和“下一步” |
| `fluid-launcher` | 类似 Spotlight 的无边框命令启动器，可通过全局快捷键再次调出 |

@carousel{label="由 wails3 init 创建的布局模板"}
@image{light="/assets/fluidui/templates/fluid-sidebar-light.webp" dark="/assets/fluidui/templates/fluid-sidebar-dark.webp" alt="新建的 fluid-sidebar 项目：侧边栏中显示项目名称以及“主页”“项目”和“设置”，旁边是主页"}

**`fluid-sidebar`.** 所选页面旁显示其他页面的侧边栏。
---
@image{light="/assets/fluidui/templates/fluid-tray-light.webp" dark="/assets/fluidui/templates/fluid-tray-dark.webp" alt="fluid-tray 面板：项目名称、已运行时长、“运行中”和“通知”开关，以及“退出”"}

**`fluid-tray`.** 点击托盘图标打开的小面板。
---
@image{light="/assets/fluidui/templates/fluid-navbar-light.webp" dark="/assets/fluidui/templates/fluid-navbar-dark.webp" alt="新建的 fluid-navbar 项目：顶部栏中包含搜索、“帮助”和头像，下方是页面侧边栏以及显示三个数字的“概览”页面"}

**`fluid-navbar`.** 顶部横向导航栏，下方是侧边栏和页面。
---
@image{light="/assets/fluidui/templates/fluid-list-detail-light.webp" dark="/assets/fluidui/templates/fluid-list-detail-dark.webp" alt="新建的 fluid-list-detail 项目：左侧是联系人列表，右侧是所选联系人的详细信息，中间有一条分隔线"}

**`fluid-list-detail`.** 所选条目旁显示列表，并可拖动分隔线。
---
@image{light="/assets/fluidui/templates/fluid-wizard-light.webp" dark="/assets/fluidui/templates/fluid-wizard-dark.webp" alt="新建的 fluid-wizard 项目的第一步：带进度条的第 1 步（共 4 步）、欢迎页面，以及“上一步”和“下一步”按钮"}

**`fluid-wizard`.** 带进度条、“上一步”和“下一步”的分步流程。
---
@image{light="/assets/fluidui/templates/fluid-launcher-light.webp" dark="/assets/fluidui/templates/fluid-launcher-dark.webp" alt="fluid-launcher 窗口：命令列表上方有搜索字段，并提示按 Ctrl+Shift+Space 可将其重新调出"}

**`fluid-launcher`.** 可通过全局快捷键重新调出的命令启动器。
@end

每个项目的 README 都会说明各部分的位置以及首先要修改的内容。

## 更新 FluidUI

要进行更新，请再次运行`go install github.com/wailsapp/wails/v3/cmd/wails3@latest`。渲染器与工具包的其余部分一样，随发行版本一同提供。

下一步：[重新构建后的状态](/experimental/fluidui/rebuild-state/)。
