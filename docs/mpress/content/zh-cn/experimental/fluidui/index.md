---
title: "FluidUI"
description: "一个适用于桌面和手机的 Go 原生用户界面工具包，使用 GPU 绘制，无需 HTML 或 JavaScript。"
slug: "experimental/fluidui"
sourcePath: "experimental/fluidui/index.md"
---

@image{light="/assets/fluidui/dashboard-light.webp" dark="/assets/fluidui/dashboard-dark.webp" alt="FluidUI 绘制的销售仪表板，采用深色主题，包含统计信息卡片、折线图、环形图、条形图和近期订单表格" expand}

*使用 GPU 绘制的`demo-dashboard`示例。*

@note{type="caution" title="实验性功能"}
FluidUI 是一项需要主动启用的实验性功能。在你[将其启用](#-fluidui)之前，它会保持关闭，而且其 API 和文件格式可能会随版本而变化。

@end

FluidUI 是一个用于在 Go 中构建用户界面的工具包。你使用 Go 函数描述窗口，FluidUI 则使用 GPU 绘制窗口。它不使用 HTML、JavaScript 或 WebView。

它是 Wails v3的一部分。FluidUI 窗口就是 Wails 窗口，因此菜单、对话框、系统托盘、事件和服务的工作方式与任何 Wails 应用程序中相同。如果你想完全使用 Go 编写应用程序，请使用它。

## 一个小程序

这是一个完整的应用程序：窗口中包含一行文本和一个按钮。

```go
package main

import (
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

func main() {
	greeting := fluidui.NewProperty("Hello")
	content := func() fluidui.Element {
		return fluidui.FlexColumn(
			fluidui.Text("").BindText(greeting).FontSize(24),
			fluidui.Button("Greet").Do(func() error {
				greeting.Set("Hello from Go")
				return nil
			}),
		).Padding(24).Gap(12)
	}

	app := application.New(application.Options{
		Name: "hello",
		Mac:  application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
	})
	app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
		Title: "hello", Width: 420, Height: 220,
		Content: window.Content(content),
	})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
```

`greeting`是一个`Property`：窗口会跟随它的值变化。按下按钮后，该属性发生变化，文本也随之变化。

## 你将获得什么

- <strong>组件：</strong>按钮、字段、表格、列表、图表、对话框等。请参阅[组件库](/experimental/fluidui/components/)。
- <strong>主题：</strong>两种外观，每种均提供浅色和深色模式，还可使用自定义颜色。
- <strong>动效：</strong>可为任何元素添加进入、退出、过渡和形变动效。
- <strong>Constructor：</strong>一个可选的[可视化编辑器](/experimental/constructor/)，用于编辑以视图文件编写的界面。
- <strong>智能体：</strong>AI 智能体可以为你的应用程序截图，并在你开发应用程序时使用它。

FluidUI 可在 macOS、Windows 和 Linux 上运行，也可在 iOS 和 Android 上运行；其移动端支持[比桌面端支持更新](/experimental/fluidui/mobile/)。

## 启用 FluidUI

[安装](/experimental/fluidui/install/) Go 和`wails3`。使用 FluidUI 模板创建项目时会为该项目启用 FluidUI，因此无须进行其他设置。有关环境变量，请参阅[启用 FluidUI](/experimental/fluidui/install/#turn-fluidui-on)。

## 创建应用程序

```sh
wails3 init -n hello -t fluid-starter
cd hello
wails3 dev
```

首次运行时，这会解析 Go 模块并编译工具包，因此需要一两分钟。随后会打开一个窗口并询问你是谁。输入姓名，然后按**问候**。

@image{light="/assets/fluidui/starter-light.webp" dark="/assets/fluidui/starter-dark.webp" alt="入门应用程序：一个询问你是谁的标题、一个姓名字段和一个“问候”按钮" expand}

项目包含以下文件：

| 文件 | 用途 |
| --- | --- |
| `main.go` | 整个应用程序 |
| `AGENTS.md` | 供参与该项目的 AI 智能体使用的说明 |
| `wails.yaml`、`build/` | 构建和打包方式，以及所使用的图片 |

项目还包含一个 Git 仓库和首次提交。添加`--no-git`可不创建它们，添加`--look australis`则可从另一种外观开始。

### 从布局开始

此外还有包含侧边栏、托盘面板、向导和其他常见布局的模板。请参阅[从布局开始](/experimental/fluidui/reference/#start-from-a-layout)。

## 从哪里开始

请按顺序阅读以下内容。

**入门**

1. [安装](/experimental/fluidui/install/)
2. [快速入门](/experimental/fluidui/first-app/)
3. [教程：笔记应用](/tutorials/05-notes-fluidui/)
4. [FluidUI 的工作原理](/experimental/fluidui/how-it-works/)

**构建界面**

- [布局](/experimental/fluidui/layout/)
- [状态和绑定](/experimental/fluidui/state/)
- [事件和操作](/experimental/fluidui/events/)
- [列表、表单和数据](/experimental/fluidui/notes-app/)
- [界面和导航](/experimental/fluidui/screens/)
- [自定义组件](/experimental/fluidui/components-in-go/)
- [窗口](/experimental/fluidui/windows/)

**外观和体验**

- [主题和皮肤](/experimental/fluidui/themes/)
- [背景](/experimental/fluidui/backgrounds/)
- [动效](/experimental/fluidui/motion/)

**测试和发布**

- [截图和 AI 智能体](/experimental/fluidui/agents/)
- [教程：使用 AI 智能体构建应用](/experimental/fluidui/agent-tutorial/)
- [构建和打包](/experimental/fluidui/build/)
- [手机和平板电脑](/experimental/fluidui/mobile/)

**参考**

- [组件库](/experimental/fluidui/components/)
- [组件](/experimental/fluidui/reference/components/)
- [命令](/experimental/fluidui/reference/)
- [重新构建时保留状态](/experimental/fluidui/rebuild-state/)
- [已知限制](/experimental/fluidui/what-to-expect/)

## 告诉我们你的发现

FluidUI 是一项实验，因此我们希望了解你的使用情况。请在[GitHub Discussions 的 Experiments 分类](https://github.com/wailsapp/wails/discussions/categories/experiments)中发帖。说明你尝试了什么、发生了什么，以及你使用的平台。截图会很有帮助。我们尤其想知道这些页面在哪些地方不再有效，以及你尝试构建但未能实现什么。

下一步：[安装](/experimental/fluidui/install/)。
