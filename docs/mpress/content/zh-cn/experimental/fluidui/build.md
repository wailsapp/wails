---
title: "构建和打包"
description: "为计算机构建和打包应用程序，并在没有 GPU 的计算机上运行应用程序。"
slug: "experimental/fluidui/build"
sourcePath: "experimental/fluidui/build.md"
---

运行以下命令：

```sh
wails3 build
```

应用程序位于`bin/`中。它不需要其他文件，也不会监视更改。

## 打包应用程序

要将应用程序交付给他人，请运行以下命令：

```sh
wails3 package
```

此命令会在 macOS 上生成一个`.app`和一个`.dmg`，在 Windows 上生成`.exe`和安装程序，并在 Linux 上生成程序以及`.deb`、`.rpm`、Arch 和 AppImage 软件包；所有文件均位于`bin/`中。`.app`和`.dmg`采用项目的产品名称。如果当前计算机无法生成某种软件包，该软件包会被跳过并显示原因，其余软件包仍会生成。安装程序使用 Go 生成；只有当项目要求使用仅 NSIS 才能提供的功能（例如自定义安装程序脚本）时，才需要 NSIS。AppImage 只能在 Linux 上生成。

### 选择软件包格式

代码、视图、图像和主题都会编译到应用程序中，因此无需选择文件。可以在`wails.yaml`中选择应用程序的封装格式：

```yaml
darwin:
  formats: [dmg]
windows:
  formats: [nsis]
linux:
  formats: [deb, rpm, archlinux, appimage]
```

移除某种格式后，`wails3 package`便不会生成该格式。`.app`、`.exe`和程序始终都会生成。每台计算机读取各自的列表。

## 手机和平板电脑

同一个项目可以为 iOS 和 Android 构建：`wails3 build --targets ios/arm64`为 iOS 模拟器生成`bin/<product_name>-ios.app`，`wails3 build --targets android/arm64`为 Google Play 生成 AAB。有关各自的要求以及如何运行和签名，请参阅[手机和平板电脑](/experimental/fluidui/mobile/)。

## 图标和构建

`build/appicon.png`是应用程序在所有平台上的图标：替换它后，下一次`wails3 package`便会使用新图标。最好使用正方形、尺寸为1024 × 1024的图像。磁盘映像窗口显示的是`build/darwin/dmg-background.png`，尺寸为540 × 380；其初始内容是 Wails 图像，因此在将应用程序交付给任何人之前，也请替换它。

### Wake 和构建计划

原生项目使用 Wails 构建引擎 Wake 进行构建，只需`wails.yaml`中的`project.native: true`即可。`wails3 build --plan`会输出构建将执行的操作，但不会实际执行；构建生成的内容保存在`.wails/`中，该目录不纳入 Git。

## 在没有 GPU 的计算机上

除非有人明确允许，否则构建后的应用程序会拒绝使用软件渲染器。它会立即将原因写入 stderr（无论 stderr 指向何处），然后以状态码1退出。`WAILS_FLUIDUI_SOFTWARE=1`允许它在该次运行中使用软件渲染器。

### 软件渲染对话框

如果从文件管理器启动，导致无人能够读取 stderr，应用程序还会显示一个对话框询问用户：选择**使用软件渲染**会重新启动应用程序，并在用户配置文件夹中的`Wails/software-rendering`内记住此应用程序的选择。删除其中的文件后，下次会再次询问。此选项仅允许应用程序接受软件设备；如果计算机配有 GPU，应用程序仍会使用 GPU。当 stderr 是终端、管道或文件时，设置了`CI`或`SSH_CONNECTION`时，或者没有显示设备时，都不会显示对话框；SIGTERM 或 SIGINT 会终止正在等待的应用程序。在 Windows 上，从 PowerShell 运行构建后的应用程序时，应用程序会在提示符出现后输出原因，而 PowerShell 无法获取其退出状态。macOS 没有可用的软件渲染器。

下一步：[手机和平板电脑](/experimental/fluidui/mobile/)。
