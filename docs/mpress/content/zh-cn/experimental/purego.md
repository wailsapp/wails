---
title: "无 CGO 构建（purego）"
description: "使用 CGO_ENABLED=0 构建 macOS 和 Linux 应用：无需 C 工具链，并且无需 Docker 即可交叉编译。"
slug: "experimental/purego"
sourcePath: "experimental/purego.md"
---

@note{type="caution" title="实验性功能"}
无 CGO 后端是需要通过 `purego` 构建标签（或 `WAILS_PUREGO=1`）选择启用的功能，**并非**默认后端。如果不启用，macOS 和 Linux 构建将与以前完全一样使用 cgo 后端。其行为可能会随版本而变化。

@end

## 功能简介

在 macOS 和 Linux 上，Wails 通常通过 cgo 与系统 UI 库通信（macOS 上为 AppKit 和 WKWebView，Linux 上为 GTK 和 WebKitGTK）。无 CGO 后端使用 [purego](https://github.com/ebitengine/purego) 从纯 Go 发起相同的调用，并在运行时加载系统库。

公开的应用 API 保持不变。构建时选择后端即可；无需更改应用代码。分发应用前，请在目标系统上进行测试。

你将获得以下优势：

- <strong>Go 编译无需 C 工具链。</strong>Go 构建不需要 Xcode 命令行工具、`gcc`或 Linux 开发头文件。前端构建仍需要其常规 JavaScript 工具链。
- <strong>无需 Docker 即可交叉编译。</strong>可在任意操作系统上使用普通的 `go build` 构建 macOS 或 Linux 二进制文件。

Windows 构建本来就不使用 cgo，因此不受影响。

## 启用前的准备

请使用均包含此实验性功能的 CLI 和框架版本。仅更新 CLI 不会将该后端添加到应用 `go.mod` 中较旧的框架依赖项。若要试用开发版本，请在应用目录中运行以下命令：

```sh
go install github.com/wailsapp/wails/v3/cmd/wails3@master
go get github.com/wailsapp/wails/v3@master
```

这两个命令都会跟踪不断变动的 `master` 分支。为确保构建可复现，请为 CLI 和框架使用同一个经过测试的提交。请按照 [安装指南](/getting-started/installation/)配置 Go 工具链和 CLI。

实验性的 macOS 和 Linux 后端支持 `amd64` 和 `arm64`。交叉编译会为指定目标创建可执行文件，但不会在构建机器上运行该文件。请在目标操作系统和体系结构上进行测试。

## 使用方法

请选择以下任一种方式来指定后端。

### 使用 Wails CLI

在使用此版本 CLI 生成的项目中，启用 `WAILS_PUREGO` 后，`build`、`package`和 `dev` 将使用实验性后端。在 POSIX shell 中：

```sh
WAILS_PUREGO=1 wails3 dev
WAILS_PUREGO=1 wails3 build
WAILS_PUREGO=1 wails3 package
```

在 PowerShell 中：

```powershell
$env:WAILS_PUREGO = "1"
wails3 build
```

CLI 可识别 `1`、`true`、`on`和 `yes`，不区分大小写，并忽略两端空白。空值不会启用此实验性功能。

也可以将该标签传递给单次构建或打包命令：

```sh
wails3 build -tags purego
wails3 package -tags purego
```

设置该标签后，更新后的标准 Taskfile 将使用主机的 Go 工具链通过 `CGO_ENABLED=0` 进行构建。例如，在 macOS 或 Windows 上构建 Linux ARM64 可执行文件：

```sh
wails3 build -tags purego GOOS=linux ARCH=arm64
```

旧项目会保留其现有 Taskfile。请将自定义构建任务与更新后的模板进行比较，或者使用普通 Go 测试该后端，而无需更改这些任务。该环境变量会在 Wails CLI 命令中选择此标签；使用普通的 `go build` 时，需要显式指定该标签。

### 使用普通 Go

请先构建前端，确保 `go:embed` 引用的所有资源均已存在，然后编译应用：

```sh
CGO_ENABLED=0 go build -tags purego,production .
```

`CGO_ENABLED=1 go build -tags purego` 也可以使用：后端保持不变，只是 cgo 仍可供程序的其余部分使用。

进行交叉构建时，还需设置 `GOOS` 和 `GOARCH`：

```sh
GOOS=darwin GOARCH=arm64 CGO_ENABLED=0 go build -tags purego,production -o myapp .
```

在 Linux 上，使用 `-tags purego,gtk3,production` 选择 GTK3 技术栈。

若要恢复默认后端，请移除 `purego` 标签并取消设置 `WAILS_PUREGO`（在 POSIX shell 中使用 `unset WAILS_PUREGO`，在 PowerShell 中使用 `Remove-Item Env:WAILS_PUREGO`）。恢复使用 macOS 或 Linux cgo 后端时，还要移除显式的 `CGO_ENABLED=0` 设置。

如果使用 `CGO_ENABLED=0` 构建却忘记添加该标签，构建会停止并显示一条说明修复方法的错误：

```
undefined: requires_CGO_ENABLED_1_or_build_tag_purego
```

## 运行时要求

应用启动时会加载系统库，因此与 cgo 构建一样，目标机器必须安装这些库：

| 平台 | 库 | 最低支持版本 |
|---|---|---|
| macOS | AppKit、WebKit（操作系统的一部分） | 与 cgo 后端相同 |
| Linux（默认） | GTK 4、WebKitGTK 6.0 | GTK 4.8、WebKitGTK 2.40（Debian 12） |
| Linux（`gtk3`） | GTK 3、WebKit2GTK 4.1 | GTK 3.24、WebKit2GTK 2.36（Ubuntu 22.04） |

应用启动时会查找比这些最低版本更新的函数，并且仅在已安装的库提供这些函数时才使用，因此同一个二进制文件可同时在新旧系统上运行。

应用仍使用原生 UI 库，并且可能会动态链接 Linux 的 libc 等系统库。`CGO_ENABLED=0` 并不表示可执行文件完全静态链接。如果缺少必需的运行时库，请在目标系统上安装对应的 GTK/WebKit 技术栈；在构建机器上安装 C 头文件无法解决运行时库缺失问题。

## 打包和签名

该后端消除了编译阶段对 C 工具链的要求。每种软件包格式仍有各自的要求。尤其是，选择 `purego` 并不会使现有 AppImage 部署工具支持跨平台运行。请参阅 [Linux 打包](/guides/build/linux/)。

交叉构建的 macOS 应用在分发前仍需要适当的签名和公证。Windows 安装程序仍需要相应的安装程序工具链。请参阅 [macOS 打包](/guides/build/macos/)和 [Windows 打包](/guides/build/windows/)。对于使用 cgo 的依赖项，`CGO_ENABLED=1` 还需要 C 编译器以及目标平台所需的所有头文件或库；选择 Wails 纯 Go 后端并不会消除这些依赖项自身的要求。

## 验证

生成绑定检查和 `puregocheck` 会检查原生符号、可选版本保护机制和后端覆盖情况。Linux 一致性工作流会使用两个后端分别测试 GTK4 和 GTK3，包括资源请求、二进制请求正文和原生分派；该工作流还会交叉编译 Linux ARM64 目标。交叉编译检查用于确认代码能够构建，而运行时检查则会实际调用测试机器上安装的原生库。

[后端测试指南](https://github.com/wailsapp/wails/blob/master/v3/TESTING.md)介绍了一致性探测和端到端输入测试。报告问题时，请区分编译失败与运行时或打包失败。

## 已知差异

- <strong>Linux 上的菜单快捷键使用应用级注册。</strong>请避免为不同菜单分配相互冲突的快捷键。使用 `SetMenu(nil)` 显式移除某个窗口的菜单后，已移除菜单的快捷键也不会再在该窗口中触发；其他窗口仍保留各自的菜单和快捷键。
- **macOS 打开和保存面板**与使用 cgo 时一样，在单独的系统进程中运行；测试会检查它们能否正常打开和取消。

还发现了其他问题？请告诉我们。

## 反馈

请在[实验](https://github.com/wailsapp/wails/discussions/categories/experiments)下的**无 CGO 构建**主题中告诉我们使用体验：你的操作系统及版本、构建方式，以及哪些功能正常、哪些功能异常。对我们来说，最有帮助的报告是附有`wails3 doctor`输出的失败案例。
