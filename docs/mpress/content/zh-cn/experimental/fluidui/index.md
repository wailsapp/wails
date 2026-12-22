---
title: "FluidUI"
description: "使用 Go 构建没有 Web 前端的原生桌面应用：只需一个由 GPU 绘制、AI 智能体能够查看的 Go 文件。"
slug: "experimental/fluidui"
sourcePath: "experimental/fluidui/index.md"
---

@image{light="/assets/fluidui/dashboard-light.webp" dark="/assets/fluidui/dashboard-dark.webp" alt="FluidUI 绘制的深色主题销售仪表板：统计信息卡、折线图、圆环图、条形图和近期订单表格" expand}

*由 GPU 绘制的`demo-dashboard`示例。`wails3 init -n dashboard -t demo-dashboard`可创建你自己的应用。*

@note{type="caution" title="实验性功能"}
FluidUI 是一项需要主动启用的实验性功能。在你[将其开启](#heading-4)之前，它一直处于关闭状态；其 API 和文件格式可能会随版本变化。

@end

FluidUI 让你可以使用 Go 构建没有 Web 前端的原生桌面应用。你在一个 Go 文件中手动编写整个界面，由 GPU 负责绘制；AI 智能体也可以完成同样的工作，并查看自己的成果。

<strong>本指南大约需要15分钟。</strong>你将安装工具包、创建应用、逐行阅读其代码、在一个文件中编写笔记应用、更改其外观、让智能体查看它，并完成构建。视图（即用纯文本文件描述相同的组件）和可视化编辑视图的[Constructor](/experimental/constructor/)均为可选功能，并各有专门的页面。

## 要求

你需要[Go 1.26](https://go.dev/dl/)或更高版本以及 Git。Go 会自行下载所需的任何较新工具链。渲染器（经过修补的 Ebitengine）和文本塑形器已包含在工具包中，因此无需安装或准备其他内容。如果缺少 Go，`wails3`会说明这一点并告知下载位置。安装 Go 后，打开新终端并再次运行该命令。

### 系统要求

你的系统还需要满足以下要求：

@tabs{sync-key="platform"}
[macOS]
Xcode 命令行工具：

```sh
xcode-select --install
```

[Windows]
无需其他内容，也不需要 C 编译器。

[Linux]
需要 C 编译器、`pkg-config`，以及 GTK 4和 WebKitGTK 6.0开发包。在 Ubuntu 或 Debian 上：

```sh
sudo apt install build-essential pkg-config libgtk-4-dev libwebkitgtk-6.0-dev
```

`wails3 doctor`会列出适用于你的发行版的软件包。

GPU 窗口需要 GTK 4，因此`wails3`会拒绝在这些项目上执行`-tags gtk3`。

@end

`wails3 build`、`wails3 dev`和 Constructor 在 macOS 和 Linux 上使用 cgo 构建项目，就像构建 Web 项目一样；在 Windows 上则不使用 cgo。为其他系统构建的方式也与 Web 项目相同：在 macOS 或 Linux 上使用 Docker 或 Podman；在 Windows 上只能为 Windows 构建，因为容器无法在那里运行。Constructor 的**工具**选项卡会说明缺少哪些内容。

普通的`go build`也可以使用。

如果要在没有 C 编译器或开发包的情况下构建，即不使用 cgo，请在`wails.yaml`中为每个 macOS 和 Linux 目标设置`CGO_ENABLED: "0"`。手机始终使用 cgo 构建，因此应将其设置在桌面目标上，而不是整个构建上：

```yaml
targets:
  darwin/arm64:
    environment:
      CGO_ENABLED: "0"
  linux/amd64:
    environment:
      CGO_ENABLED: "0"
```

随后，这些目标会使用纯 Go 后端，因此可以从包括 Windows 在内的任何其他系统上构建并打包，无需容器。未包含的目标仍使用 cgo。导入了使用 cgo 编写的软件包的项目无法以这种方式构建。

### 手机和平板电脑

如果还要在手机或平板电脑上运行（此项为可选），则需要在 Mac 上安装 Xcode，或者安装 Android SDK、NDK 和 JDK。请参阅[手机和平板电脑](/experimental/fluidui/mobile/)。

### 检查你的环境

`wails3 doctor`会显示它找到的内容。在 FluidUI 项目中运行时，它会将仅供 Web 项目使用的 npm 标记为不需要，并且不会因缺少 npm 而判定环境尚未就绪。在其他位置运行时，它也会要求安装 npm。

### 没有 GPU 的计算机

视图由 GPU 绘制。在没有 GPU 的 Windows 或 Linux 虚拟机中，请在使用的每个终端里运行此命令，否则应用程序会拒绝启动并告知原因。macOS 没有软件渲染器，因此需要 GPU。

@tabs{sync-key="platform"}
[Windows]
在 PowerShell 中：

```powershell
$env:WAILS_FLUIDUI_SOFTWARE = "1"
```

[Linux]
```sh
export WAILS_FLUIDUI_SOFTWARE=1
```

@end


当应用拒绝运行时，Constructor 的控制台会以按钮形式提供相同的开关；从桌面启动已构建的应用时，则会在对话框中提供该开关。请参阅[构建和打包](/experimental/fluidui/build/)。

## 将其开启

FluidUI 是一项实验性功能，因此在你明确要求之前，`wails3`会保持其关闭状态。按通常方式安装`wails3`：

```sh
go install github.com/wailsapp/wails/v3/cmd/wails3@latest
```

通过 FluidUI 模板创建项目即可选择启用：

```sh
wails3 init -n myapp -t fluid-starter
```

项目的`wails.yaml`会表明这是 FluidUI 项目（`native: true`），因此在该文件夹中，无需进行其他设置即可使用`wails3 build`、`wails3 dev`、`wails3 edit`和`wails3 constructor`。使用 FluidUI 构建的应用可在任何计算机上运行，完全无需进行设置。

`wails3 constructor`可在任何位置使用，无需进行设置。要在`wails3 init -l`中查看 FluidUI 模板，请设置`WAILS_EXP_FLUIDUI`。对于 Bash 或 Zsh：

```sh
export WAILS_EXP_FLUIDUI=1
```

在 Windows 的 PowerShell 中：

```powershell
$env:WAILS_EXP_FLUIDUI = "1"
```

将其设为`0`或`false`会关闭 FluidUI，这既适用于项目，也适用于`wails3 mcp`。
`wails3 constructor`是个例外：它始终会启用 FluidUI。如果既没有 FluidUI 项目，也未进行此项设置，你现有的项目或工作流程都不会发生任何变化。

FluidUI 项目使用同样需要主动启用的构建系统[Wake](/experimental/yaml-builds/)进行构建，`wails3`会为这些项目自动启用它。你无需自行设置`WAILS_EXP_USE_WAKE`。

### 检查 PATH

如果已安装 Wails，请检查实际运行的是哪个`wails3`。如果`PATH`中靠前的位置存在旧版本，它不会识别`constructor`或`edit`，也不会说明这一点：它只会输出帮助信息并退出，就像没有任何问题一样。将 Go 的 bin 文件夹放在最前面，然后进行检查：

@tabs{sync-key="platform"}
[macOS]
```sh
export PATH="$(go env GOPATH)/bin:$PATH"
wails3 version
```

[Windows]
在 PowerShell 中：

```powershell
$env:Path = "$(go env GOPATH)\bin;$env:Path"
wails3 version
```

[Linux]
```sh
export PATH="$(go env GOPATH)/bin:$PATH"
wails3 version
```

@end

如果找不到`wails3`，或者找到的不是你刚安装的版本，则说明`PATH`这一行未应用于当前终端。`which -a wails3`（PowerShell 中为`where.exe wails3`）会按尝试顺序列出所有副本。

## 创建应用

创建项目：

```sh
wails3 init -n hello -t fluid-starter
cd hello
wails3 dev
```

### 首次运行

首次运行时，`wails3 init`会解析 Go 模块，而第一次构建还会编译工具包，因此需要一两分钟。随后会打开一个窗口，询问你是谁。输入名字，然后按下**问候**。让它继续运行，以便完成下一页的内容。

@image{light="/assets/fluidui/starter-light.webp" dark="/assets/fluidui/starter-dark.webp" alt="入门应用：询问你是谁的标题、姓名字段和“问候”按钮" expand}

### 项目文件

你将使用以下文件：

| 文件 | 用途 |
| --- | --- |
| `main.go` | 整个应用 |
| `AGENTS.md` | 供处理该项目的 AI 智能体使用的说明 |
| `wails.yaml`, `build/` | 构建和打包方式，以及所使用的图片 |

### 项目选项

该项目包含一个 Git 仓库和首次提交。添加`--no-git`可省略它们，添加`--look australis`可改用另一种外观开始。`wails3 init -l`会列出其余选项。如果不使用`-t`，`wails3 init`会创建常规的 Wails Web 前端，或者使用你在 Wails 默认设置中保存的模板。

### 从布局开始

这些模板也`main.go`，每个模板都已布置好一种常见的应用程序结构，可直接填充内容。可以用其中一个代替`fluid-starter`，例如`wails3 init -n hello -t fluid-sidebar`：

| 模板 | 说明 |
| --- | --- |
| `fluid-sidebar` | 标准窗口：在系统的磨砂背景上显示页面侧边栏，旁边是纯色内容区 |
| `fluid-tray` | 驻留在系统托盘（macOS 上为菜单栏）中的应用程序，点击其图标会打开一个小面板 |
| `fluid-navbar` | 顶部横向导航栏，下方是页面侧边栏和所选页面 |
| `fluid-list-detail` | 列表与所选条目的详细信息并排显示，中间的分隔条可拖动 |
| `fluid-wizard` | 设置助手：包含操作步骤、进度条、“上一步”和“下一步” |
| `fluid-launcher` | 类似 Spotlight 的无边框命令启动器，可通过全局快捷键再次调出 |

每个项目的 README 都会说明各部分的位置以及首先需要修改的内容。

## 指南

请按顺序阅读：每一页都以前一页为基础。

1. [快速入门](/experimental/fluidui/first-app/)
2. [编写笔记应用](/experimental/fluidui/notes-app/)
3. [窗口](/experimental/fluidui/windows/)
4. [主题和皮肤](/experimental/fluidui/themes/)
5. [屏幕截图和 AI 智能体](/experimental/fluidui/agents/)
6. [构建和打包](/experimental/fluidui/build/)
7. [手机和平板电脑](/experimental/fluidui/mobile/)
8. [命令参考](/experimental/fluidui/reference/)和[组件](/experimental/fluidui/reference/components/)
9. [已知限制](/experimental/fluidui/what-to-expect/)

还有三篇比本教程更深入的指南：[背景](/experimental/fluidui/backgrounds/)，介绍如何设置内容后方的颜色、渐变或图像；[动效](/experimental/fluidui/motion/)，介绍如何让内容动起来；以及[组件库](/experimental/fluidui/components/)，这是一个包含所有组件的项目。

下一篇：[快速入门](/experimental/fluidui/first-app/)。

## 告诉我们你的发现

FluidUI 是一项实验，因此我们希望了解你的使用体验。请在[GitHub Discussions 的 Experiments 分类](https://github.com/wailsapp/wails/discussions/categories/experiments)中发帖。请说明你尝试了什么、结果如何以及所用平台。附上屏幕截图会更有帮助。我们尤其希望了解本指南在哪一步失效，以及你曾尝试构建但未能实现的内容。
