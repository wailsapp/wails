---
title: "Wails v3.2.0：FluidUI 与 Constructor"
description: "FluidUI 是一个使用 GPU 绘制、可完全用 Go 编写应用程序的 UI 工具包；Constructor 是使用它构建的可视化编辑器。此外，手机支持和 wails3 mcp 已脱离实验阶段，并包含 136 项修复。"
authors: ["leaanthony"]
tags: ["wails", "v3", "release", "fluidui", "constructor"]
date: "2026-12-23"
slug: "blog/wails-v3-2-released"
image: "/assets/blog-images/v3-2-share.jpg"
sourcePath: "blog/wails-v3-2-released.md"
---

@video{src="/assets/videos/fluidui-release-av1.mp4, /assets/videos/fluidui-release-h264.mp4" poster="/assets/videos/fluidui-release-poster.webp" title="FluidUI 简介：一项 Wails 实验" width="1280" height="720"}

如今的桌面应用领域正处于一个疯狂的时代。似乎每周都会出现一个新框架，或是一门自带 UI 框架的新语言。我在 2018 最初开发 Wails 时，HTML、JS 和 CSS 这套黄金组合是构建丰富桌面 UI 的最佳选择。如今，得益于 AI 的进步，无需 Web 技术也能构建快速、美观的 UI。

Wails 始终致力于为桌面应用开发提供最佳体验，本次发布延续了这一承诺。今天，我们发布 FluidUI，这是一个面向 Wails 应用、使用 GPU 渲染的 UI 框架。它自带 100 多个组件，其 API 也足够灵活，可以将现有 Wails 应用迁移至 FluidUI。我们已在 `wails3 setup` 上这样做过：我们让 Claude 将其迁移至 FluidUI，结果令人惊叹。与 FluidUI 同时发布的还有 Constructor，这是一款帮助使用 FluidUI 构建应用的 IDE。Constructor 是一次雄心勃勃的尝试，旨在带来更好的应用构建方式、更深入的运行洞察，以及开发者熟悉的工具。在实验阶段，它们难免会有许多不完善之处，但我们希望你能像我们一样乐在其中。

## FluidUI 简介

FluidUI 是一个使用 Go 构建用户界面的工具包。你通过 Go 函数描述窗口，FluidUI 则使用 GPU 绘制窗口。它不使用 HTML、JavaScript 或 Web 视图。

它是 Wails 的组成部分，而不是 Wails 的替代品。FluidUI 窗口就是 Wails 窗口，因此菜单、对话框、系统托盘、事件和服务都能像现在一样工作。如果你对 Web 前端很满意，则无需做任何改变。如果你曾希望整个应用都只用 Go 编写，现在可以实现了。

下面是一个完整的应用程序：一行文本和一个按钮。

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

@columns
@column
@image{light="/assets/blog-images/v3-2-hello-light.webp" dark="/assets/blog-images/v3-2-hello-dark.webp" alt="刚打开时的 hello 窗口：宽大的 Greet 按钮上方显示 Hello" caption="刚打开时。"}
@end
@column
@image{light="/assets/blog-images/v3-2-hello-greeted-light.webp" dark="/assets/blog-images/v3-2-hello-greeted-dark.webp" alt="按下 Greet 后的 hello 窗口：Greet 按钮上方显示 Hello from Go" caption="按下 Greet 后。"}
@end
@end

`greeting` 是一个 `Property`，即窗口会跟随的值。按下按钮后，属性发生变化，文本也随之改变。整个模型就是如此：状态保存在 Go 中，窗口会同步更新。

### 包含哪些功能

- <strong>组件。</strong>按钮、字段、表格、数据网格、树、图表、对话框、停靠面板、PDF 查看器、视频、地图等众多组件，并且[每个组件都有参考页面](/experimental/fluidui/reference/)。
- <strong>两种外观，均有浅色和深色模式。</strong>Borealis 和 Australis 各自提供浅色和深色主题，你也可以使用自定义颜色。
- <strong>动效。</strong>任何元素都可使用进入、退出、过渡和形变效果；其余效果还可使用以 Kage 编写的自定义着色器。
- <strong>状态和操作。</strong>提供属性、绑定、表单和列表；此外，`Job`用于执行带进度和取消功能的长时间任务，`ReportError`用于处理 UI 线程之外发生的错误。
- <strong>支持所有桌面平台及手机。</strong>同一应用可在 macOS、Windows、Linux、iOS 和 Android 上运行。
- **专为智能体打造。**`wails3 shot`无需屏幕即可将窗口绘制为 PNG；在开发过程中，AI 智能体还可以查看并操作正在运行的应用。

@image{light="/assets/fluidui/components-light.webp" dark="/assets/fluidui/components-dark.webp" alt="组件库：侧边栏包含各个分类，上方有搜索框；仪表板中有统计信息块、图表、日历和任务表格" expand}

*来自 `wails3 init -t fluid-components` 的组件库。每个分类都可实时交互，并提供可复制的 Go 代码。*

### GPU 带来的可能性

由于 FluidUI 自行绘制每个像素，窗口不必是静止不动的矩形。这是 Forma，一个小型渐变设计工具。它的检查器可以弹出成为独立窗口，也可以重新停靠，整个过渡由着色器绘制：

@video{src="/assets/videos/forma-shaders-av1.mp4, /assets/videos/forma-shaders-h264.mp4" poster="/assets/videos/forma-shaders-poster.webp" title="Forma：使用着色器绘制的检查器，可弹出成为独立窗口并重新停靠" width="1920" height="1202"}

下面这个示例纯粹是为了炫技。按下按钮，整个窗口就会变成一面迎风飘扬的旗帜。上面的控件仍然有效：更改颜色，布料也会随之变化。

@video{src="/assets/videos/flag-demo-av1.mp4, /assets/videos/flag-demo-h264.mp4" poster="/assets/videos/flag-demo-poster.webp" title="FluidUI 窗口变成一面飘扬的旗帜，移动时仍可点击" width="1920" height="1202"}

### 使用 FluidUI 构建

FluidUI 并非只能用于小型工具。Firebird 是一款将游戏从 Windows 或 Intel Mac 移植到 Apple silicon 的工具，它使用 FluidUI 构建：其游戏库、搜索、下载和转换进度全部由 GPU 绘制。

@video{src="/assets/videos/firebird-demo-av1.mp4, /assets/videos/firebird-demo-h264.mp4" poster="/assets/videos/firebird-demo-poster.webp" title="使用 FluidUI 构建的 Firebird 查找、下载游戏并将其移植到 Apple silicon" width="1920" height="1268"}

### 从布局开始

`wails3 init` 为桌面应用最常见的布局形式提供了模板：

@carousel{label="由 wails3 init 生成的布局模板"}
@image{light="/assets/blog-images/v3-2-fluid-sidebar-light.webp" dark="/assets/blog-images/v3-2-fluid-sidebar-dark.webp" alt="新的 fluid-sidebar 项目：侧边栏中显示项目名称以及 Home、Projects 和 Settings，旁边是 Home 页面"}

<strong>`fluid-sidebar`。</strong>所选页面旁边是包含各页面的侧边栏。
---
@image{light="/assets/blog-images/v3-2-fluid-tray-light.webp" dark="/assets/blog-images/v3-2-fluid-tray-dark.webp" alt="fluid-tray 面板：显示项目名称、运行时长、Running 和 Notifications 开关以及 Quit"}

<strong>`fluid-tray`。</strong>由托盘图标打开的小面板。
---
@image{light="/assets/blog-images/v3-2-fluid-navbar-light.webp" dark="/assets/blog-images/v3-2-fluid-navbar-dark.webp" alt="新的 fluid-navbar 项目：顶部栏包含搜索、Help 和头像，下面是页面侧边栏和显示三个数值的 Overview"}

<strong>`fluid-navbar`。</strong>顶部是导航栏，下方是侧边栏和页面。
---
@image{light="/assets/blog-images/v3-2-fluid-list-detail-light.webp" dark="/assets/blog-images/v3-2-fluid-list-detail-dark.webp" alt="新的 fluid-list-detail 项目：左侧是联系人列表，右侧是所选联系人的详细信息，中间有分隔条"}

<strong>`fluid-list-detail`。</strong>所选条目旁边是列表，中间的分隔条可拖动。
---
@image{light="/assets/blog-images/v3-2-fluid-wizard-light.webp" dark="/assets/blog-images/v3-2-fluid-wizard-dark.webp" alt="新的 fluid-wizard 项目的第一步：第 1 步，共 4 步；包含进度条、Welcome 页面以及 Back 和 Next 按钮"}

<strong>`fluid-wizard`。</strong>包含进度条、Back 和 Next 的分步流程。
---
@image{light="/assets/blog-images/v3-2-fluid-launcher-light.webp" dark="/assets/blog-images/v3-2-fluid-launcher-dark.webp" alt="fluid-launcher 窗口：搜索字段下方是命令列表，并提示可按 Ctrl+Shift+Space 再次调出窗口"}

<strong>`fluid-launcher`。</strong>可通过全局快捷键重新调出的命令启动器。
@end

### 在手机上运行

同一个应用可在 iPhone、iPad 和 Android 上运行。在窄屏幕上，组件库的侧边栏会变成选择器，每个分类都会占满宽度。代码中没有任何内容仅针对某个平台。

@image{light="/assets/fluidui/mobile-phone-light.webp" dark="/assets/fluidui/mobile-phone-dark.webp" alt="两部 Android 手机上的组件库：一部显示由统计信息块和个人资料卡组成的仪表板，另一部显示图表分类；两者顶部都有 Wails 徽标和分类选择器" expand}

## Constructor 简介

Constructor 是 FluidUI 的可视化编辑器，并且本身也使用 FluidUI 构建。你可以从组件库中选取组件来布置屏幕，将其连接到 Go 代码，运行应用，并观察其内部发生的情况。

它贯穿应用从开始到完成的整个过程：

- <strong>设计。</strong>将组件拖到画布上，然后在检查器中设置其属性、样式和动效。屏幕由一个普通的 JSON 视图文件定义，该文件位于项目中，与 Go 代码相邻。
- <strong>编码。</strong>编辑视图背后的 Go 代码，并使用 gopls 提供的代码补全和问题诊断。
- <strong>测试。</strong>运行应用程序，沿着一次点击所触发的操作、属性更改和控件进行追踪。设置断点，并将鼠标悬停在变量上查看其值。
- <strong>部署。</strong>为 macOS、Windows、Linux、iOS 和 Android 构建、打包并签名。

@carousel{label="Constructor 的各个阶段"}
@image{light="/assets/constructor/design-light.webp" dark="/assets/constructor/design-dark.webp" alt="设计：左侧是组件库，中间是包含视图及其连接对象的画布，右侧是检查器"}

<strong>设计。</strong>组件库、画布和检查器。
---
@image{light="/assets/constructor/test-light.webp" dark="/assets/constructor/test-dark.webp" alt="测试：正在运行的应用程序的时间线，其中选中了对“保存”的点击，并显示了该点击所触发的操作、属性更改和控件"}

<strong>测试。</strong>正在运行的应用程序的时间线。
---
@image{light="/assets/constructor/deploy-light.webp" dark="/assets/constructor/deploy-dark.webp" alt="部署：左侧是应用程序标识及 Package 生成的内容，底部是 Build 和 Package；右侧是从视图开始，经过编译，直至各个 Linux 软件包的流水线"}

<strong>部署。</strong>Package 生成的内容，以及生成这些内容的流水线。
@end

首次打开时，“开始”屏幕会提供六个简短教程，每个时长两到四分钟，内容从创建第一个屏幕一直到将其打包供他人使用。Constructor 还可以将组件交给 AI 智能体：描述你想要的内容，智能体便会在你观看的同时，在 Constructor 中将其构建出来。

```sh
wails3 constructor
```

## 试一试

FluidUI 和 Constructor 仍处于**实验阶段**。它们的 API 和文件格式可能会在不同版本之间发生变化，也仍有一些不够完善之处；这些问题均如实列在[已知限制](/experimental/fluidui/what-to-expect/)中。正因如此，我们希望你现在就试用它们。

[安装 Go 和`wails3`](/experimental/fluidui/install/)，然后：

```sh
wails3 init -n hello -t fluid-starter
cd hello
wails3 dev
```

将`fluid-starter`替换为`fluid-components`即可获取完整的示例库。在 macOS 上需要安装 Xcode Command Line Tools；在 Windows 上无需安装其他任何工具，甚至不需要 C 编译器。构建在 macOS 和 Linux 上会像 Web 项目一样使用 cgo；项目也可以切换到纯 Go 后端，从而无需容器即可在任意计算机上为 macOS 和 Linux 构建。

接下来：

- [快速入门](/experimental/fluidui/first-app/)，用于创建你的第一个应用程序。
- [使用 FluidUI 以 Go 构建笔记应用](/tutorials/05-notes-fluidui/)，这是一篇分步构建真实应用程序的教程。
- [Constructor](/experimental/constructor/)，可视化编辑器指南。

## v3.2.0中的其他更新

- <strong>手机平台已不再处于实验阶段。</strong>从此版本开始，iOS 和 Android 成为受支持的平台。iOS 应用现在使用 UIScene 生命周期，因此可以在 iOS 27 上启动[#6636](https://github.com/wailsapp/wails/pull/6636)，带有`viewport-fit=cover`的页面也会铺满屏幕[#6738](https://github.com/wailsapp/wails/pull/6738)。请参阅[移动端指南](/guides/mobile/)。
- <strong>`wails3 mcp`已不再处于实验阶段。</strong>它现在也提供 FluidUI 的工具：智能体可以创建项目、添加组件并截取屏幕截图。请参阅[由 LLM 控制](/guides/mcp-service/)。
- <strong>`wails3 update`现在会自行更新。</strong>它会自动替换正在运行的 CLI，并继续使用你选择的稳定版或 nightly 更新通道[#6702](https://github.com/wailsapp/wails/pull/6702)。
- <strong>前端调用发生 panic 时不再导致应用崩溃。</strong>现在会改为返回错误[#6716](https://github.com/wailsapp/wails/pull/6716)。

## 此版本的修复与改进

自v3.1.0以来，此版本带来了**136项修复、25项新功能、六项性能改进和两项安全加固更改**。其中一些亮点包括：

- <strong>Linux。</strong>对于带有菜单但未设置点击操作的托盘图标，单击左键会打开菜单[#6687](https://github.com/wailsapp/wails/pull/6687)；托盘菜单会在`Menu.Update`时刷新[#6314](https://github.com/wailsapp/wails/pull/6314)。没有会话总线的应用现在会继续运行，而不会退出[#6281](https://github.com/wailsapp/wails/pull/6281)；`wails3 doctor`会检测 WebKit 沙盒被阻止的情况并给出说明[#6310](https://github.com/wailsapp/wails/pull/6310)；为隐藏的 GTK4 窗口设置的位置会在窗口显示时生效[#6736](https://github.com/wailsapp/wails/pull/6736)。
- <strong>Windows。</strong>WebView2 可以使用 Windows 帐户登录[#6612](https://github.com/wailsapp/wails/pull/6612)；`app.SetIcon`现已正常工作[#6502](https://github.com/wailsapp/wails/pull/6502)；最后一个窗口关闭时会运行关闭钩子[#6507](https://github.com/wailsapp/wails/pull/6507)；上下文菜单会在光标下方打开[#6335](https://github.com/wailsapp/wails/pull/6335)。
- <strong>macOS。</strong>可以使用`Mac.TranslucentMaterial`选择半透明背景的材质[#6648](https://github.com/wailsapp/wails/pull/6648)；Fn/Globe 键现在可以传递给输入法，因此长按听写功能可以正常工作[#6035](https://github.com/wailsapp/wails/pull/6035)。
- <strong>Android。</strong>绑定中会包含你的服务[#6642](https://github.com/wailsapp/wails/pull/6642)，Go 的用户配置和数据目录也可正常使用。
- <strong>关闭。</strong>退出时会销毁所有窗口[#6615](https://github.com/wailsapp/wails/pull/6615)；在服务器模式下，当信号停止服务器时会运行关闭钩子[#6379](https://github.com/wailsapp/wails/pull/6379)。
- **构建资源。**`wails3 update build-assets`会保留你自己的 plist 文件[#6740](https://github.com/wailsapp/wails/pull/6740)以及 Windows 清单中的执行级别[#6731](https://github.com/wailsapp/wails/pull/6731)。
- <strong>安全性。</strong>当重定向离开 HTTPS 时，更新程序会丢弃凭据[#6715](https://github.com/wailsapp/wails/pull/6715)；同时还针对安全警报更新了依赖项[#6684](https://github.com/wailsapp/wails/pull/6684)。

[更新日志](/changelog/)列出了所有更改。

## 升级

此版本没有破坏性的 API 更改，但有少数行为发生了变化：

- <strong>iOS 项目需要新的构建资源才能在 iOS 27 上启动。</strong>运行`wails3 update build-assets`，将场景条目添加到`Info.plist`。
- **iOS 模拟器应用现在是`bin/<name>-ios.app`**，因此不再覆盖 macOS 应用。请更新所有依赖`bin/<name>.app`的脚本。
- **`wails3 generate icons`现在默认写入`build/darwin/icons.icns`**，而不是`icon.icns`[#6180](https://github.com/wailsapp/wails/pull/6180)。
- **在 Linux 上，左键单击未设置点击操作的托盘图标会打开其菜单**；按 Backspace 也不再触发“编辑”菜单中的“删除”项[#6735](https://github.com/wailsapp/wails/pull/6735)。
- **没有会话总线时，单实例应用会在不持有锁的情况下运行**，因此可以同时运行两个实例[#6281](https://github.com/wailsapp/wails/pull/6281)。
- **关闭钩子现在会在以前被跳过的情况下运行**[#6507](https://github.com/wailsapp/wails/pull/6507)、[#6379](https://github.com/wailsapp/wails/pull/6379)。请检查你的关闭钩子在这些情况下运行是否安全。

## 致谢

衷心感谢为此版本作出贡献的每一位：Damon Blais、Grant Martin、DangTAnh、Julian Storer、Aloneangel20、Anguel、Caleb Jasik、catinkayak、Cyril Tovena、GeiserX、gilad-ch、HypherionSA、Ivan Mercedes、John Maguire、lethusang、Melon、Stefan 和 Yuval Meshorer。Damon，在一个版本中提交十个拉取请求，实在令人惊叹。谢谢！

也感谢早期测试者们：在 FluidUI 尚未成形时，你们就开始试用，并告诉我们哪些地方存在问题。还要感谢赞助者们，是你们给予了我们时间来构建这样的作品。

## 最后的话

FluidUI 是我们为 Wails 打造过的最具雄心的项目。试用它，用它构建一些东西，尝试打破它，然后告诉我们你的想法。欢迎前往[Discord](https://discord.gg/JDdSxwjhGf)、[GitHub Discussions](https://github.com/wailsapp/wails/discussions)或[subreddit](https://www.reddit.com/r/wails/)与我们交流。

祝你用得愉快！

&dash;&nbsp;Lea

附言：如果你或你的公司觉得 Wails 很实用，请考虑[赞助本项目](https://github.com/sponsors/leaanthony)。谢谢！
