---
title: "安装"
description: "安装 Go 和 wails3，启用 FluidUI，并检查你的 macOS、Windows 或 Linux 计算机能否运行它。"
slug: "experimental/fluidui/install"
sourcePath: "experimental/fluidui/install.md"
---

本页将帮助你准备好计算机。完成后，`wails3`便可创建并运行 FluidUI 项目。

## 所需环境

你需要[Go 1.26](https://go.dev/dl/)或更高版本，以及 Git。渲染器和文本塑形引擎已包含在工具包中，无需另行下载。

你的系统还需要以下组件：

@tabs{sync-key="platform"}
[macOS]
Xcode 命令行工具：

```sh
xcode-select --install
```

[Windows]
无需其他组件，也不需要 C 编译器。

[Linux]
C 编译器、`pkg-config`，以及 GTK 4和 WebKitGTK 6.0开发包。在 Ubuntu 或 Debian 上：

```sh
sudo apt install build-essential pkg-config libgtk-4-dev libwebkitgtk-6.0-dev
```

在其他发行版上，安装`wails3`后，可通过`wails3 doctor`列出这些组件。

FluidUI 窗口需要 GTK 4，因此`wails3`会拒绝在 FluidUI 项目中使用`-tags gtk3`。

@end

如果还想在手机或平板电脑上运行（可选），请参阅[手机和平板电脑](/experimental/fluidui/mobile/)，了解还需要哪些组件。

## 安装 Go 和 wails3

安装[Go](https://go.dev/dl/)，打开一个新终端并检查安装：

```sh
go version
```

然后安装`wails3`命令：

```sh
go install github.com/wailsapp/wails/v3/cmd/wails3@latest
```

Go 会将它放入`GOPATH`的`bin`文件夹。该文件夹必须位于`PATH`中。如果终端找不到`wails3`，请参阅[检查 PATH](#-path)。

## 启用 FluidUI

FluidUI 是一项实验性功能，因此`wails3`在你主动启用之前不会提供它。使用 FluidUI 模板创建项目即表示启用：

```sh
wails3 init -n myapp -t fluid-starter
```

项目的`wails.yaml`会表明这是一个 FluidUI 项目（`native: true`），因此在该文件夹中无需再进行其他设置。构建出的应用程序在计算机上运行时完全不需要任何设置。

若还要在`wails3 init -l`中看到 FluidUI 模板，请设置`WAILS_EXP_FLUIDUI`：

@tabs{sync-key="platform"}
[macOS]
```sh
export WAILS_EXP_FLUIDUI=1
```

[Windows]
在 PowerShell 中：

```powershell
$env:WAILS_EXP_FLUIDUI = "1"
```

[Linux]
```sh
export WAILS_EXP_FLUIDUI=1
```

@end

`wails3 constructor`和`wails3 mcp`会自行启用 FluidUI。将该变量设为`0`或`false`，会在 FluidUI 项目以及`wails3 mcp`中禁用 FluidUI。`wails3 constructor`是例外：它始终会启用 FluidUI。你的 Web 项目不会改变。

FluidUI 项目使用[Wake](/experimental/yaml-builds/)构建，这是一套需要主动启用的构建系统。`wails3`会为这些项目启用它，因此你无需自行设置`WAILS_EXP_USE_WAKE`。

## 检查环境配置

现在`wails3`已安装，请让它检查所发现的环境：

```sh
wails3 doctor
```

在 FluidUI 项目中运行时，它会将仅供 Web 项目使用的 npm 标记为不需要。在其他位置运行时，它也会要求安装 npm。FluidUI 不需要 npm。

## 没有 GPU 的计算机

FluidUI 使用 GPU 绘制界面。在没有 GPU 的 Windows 或 Linux 虚拟机中，请在使用的每个终端里启用软件渲染。否则，应用程序会拒绝启动并说明原因。macOS 没有软件渲染器，因此必须配备 GPU。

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

应用程序拒绝启动时，Constructor 的 Console 会以按钮形式提供同一开关；从桌面启动已构建的应用程序时，也会在对话框中提供该开关：请参阅[构建和打包](/experimental/fluidui/build/)。

## 检查 PATH

如果之前已经安装过 Wails，请检查实际运行的是哪个`wails3`。如果`PATH`中较靠前的位置存在旧版本，它无法识别`constructor`或`edit`，却不会报告错误：它只会输出帮助信息，然后像一切正常一样退出。请将 Go 的`bin`文件夹放到最前面，然后检查：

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

如果找不到`wails3`，或者找到的不是刚安装的版本，则说明`PATH`这一行未应用于当前终端。`which -a wails3`（PowerShell 中为`where.exe wails3`）会按尝试顺序列出每个副本。

## Cgo 和交叉编译

在需要为其他系统构建之前，可以跳过本节。

在 macOS 和 Linux 上，`wails3 build`、`wails3 dev`和 Constructor 会像构建 Web 项目一样使用 cgo 构建项目；在 Windows 上则不使用 cgo。直接使用`go build`也可以。为其他系统构建的方式与 Web 项目相同：在 macOS 或 Linux 上使用 Docker 或 Podman；在 Windows 上只能为 Windows 构建，因为这些容器无法在那里运行。Constructor 的**工具**选项卡会说明缺少哪些组件。

如果要在没有 C 编译器或开发包的情况下构建，请在`wails.yaml`中为每个 macOS 和 Linux 目标设置`CGO_ENABLED: "0"`。手机始终使用 cgo 构建，因此应在桌面目标上设置，而不是针对整个构建设置：

```yaml
targets:
  darwin/arm64:
    environment:
      CGO_ENABLED: "0"
  linux/amd64:
    environment:
      CGO_ENABLED: "0"
```

这些目标随后会使用纯 Go 后端，因此可以从包括 Windows 在内的任何其他系统构建和打包，无需容器。未设置的目标会继续使用 cgo。导入了用 cgo 编写的软件包的项目无法采用这种方式构建。

下一步：[快速入门](/experimental/fluidui/first-app/)。
