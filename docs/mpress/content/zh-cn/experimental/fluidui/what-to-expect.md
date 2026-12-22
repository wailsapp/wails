---
title: "已知限制"
description: "FluidUI 尚未实现的功能。"
slug: "experimental/fluidui/what-to-expect"
sourcePath: "experimental/fluidui/what-to-expect.md"
---

FluidUI 是一项实验，其文件格式可能会发生变化。

## 编辑和工具包限制

- **Go 中的列表：**`fluidui.List`和`fluidui.TableOf`的所有行高度都相同，取迄今显示过的最高行的高度。
- <strong>混合使用：</strong>Constructor 会将 Go 元素绘制为占位符，但不会编辑由 Go 构建的 UI。弹出后无法恢复。
- <strong>自定义绘制：</strong>组件会组合现有控件。若要自行绘制，可以使用公开的`Widget`和`Renderer`，但它们目前尚不稳定。
- <strong>新状态需要 Go：</strong>组件可以使用应用已有的属性，但添加新属性意味着需要编辑 Go 代码并重新构建。

## Linux 桌面

- <strong>没有桌面会话的 Linux：</strong>如果没有任何程序能启动桌面门户（例如通过 SSH 连接或使用纯 X 服务器时），GTK 会等待桌面门户约25秒，因此 Constructor 和应用每次运行时都需要等待这么久才能打开。桌面环境会启动该门户，使它们能在数秒内打开。
- <strong>Linux 上的半透明窗口：</strong>仅当合成器提供相应功能时，桌面才会模糊半透明窗口后方的内容；我们曾在使用 GTK 4.24的 KDE Plasma 6.8上看到过这种效果。在其他环境（如 GNOME 或 X11 会话）中，这类窗口的侧边栏只会呈现一层色调，让未模糊的桌面透出来。macOS 会显示其磨砂玻璃效果，Windows 11则会显示 Mica 效果。请参阅[窗口的外观](/experimental/fluidui/windows/#how-a-window-looks)。
- <strong>GNOME 上的托盘图标：</strong>未安装 AppIndicator 扩展时，GNOME 不显示托盘图标，因此`fluid-tray`模板的图标在安装该扩展前不会显示。KDE 则会直接显示这些图标。
- <strong>Wayland 上的全局快捷键：</strong>桌面环境可能会拒绝注册在其他应用获得焦点时仍可使用的快捷键（如`app.GlobalShortcut`所注册的快捷键），并且只会在应用启动后通过`ErrorHandler`报告此情况。在 KDE 的`wails3 dev`下，注册会因“需要应用 ID”而被拒绝。`fluid-launcher`模板会检测到此情况，此时按 Esc 将退出应用而非隐藏应用，避免应用隐藏后无法恢复。
- <strong>NVIDIA 显卡：</strong>使用 NVIDIA 驱动程序时，FluidUI 应用会要求 GTK 使用其 OpenGL 渲染器，因为在 Wayland 上，GTK 的 Vulkan 渲染器会使大窗口的帧率减半。如果应用启动时已设置`GSK_RENDERER`，则会保留其设置，因此使用`GSK_RENDERER=vulkan`可恢复由 GTK 自行选择渲染器。

## 视图、手机和平板电脑

- <strong>`dropzone`和`database-form`：</strong>这些功能目前无法在视图中运行，因此 Library 不提供它们。
- <strong>手机和平板电脑：</strong>目前尚未在 Android 设备上运行过任何内容；在 iPhone 上也只尝试过输入和安装：尚未确认安装到设备上的应用能够启动，也未在设备上运行过用于防止字段被键盘遮挡的功能。旋转 Android 设备会丢失字段中的选区，而且撤销操作每次只会撤销一个字母。悬浮于其他窗口之上的 iPad 窗口会使状态栏文字保持白色。只有第一个窗口会显示，并且 FluidUI 窗口内的系统 Web 视图目前也不会显示：请参阅[手机和平板电脑](/experimental/fluidui/mobile/)。

## 在 macOS 上签名

- **签名：**`wails3 package`会对 macOS 应用进行临时签名。这样可以在您自己的 Mac 上运行，但收到该应用的其他人会看到标题为“未打开”的对话框，其中说明 Apple 无法验证该应用，并且只有**移到废纸篓**和**完成**两个选项。随后，“系统设置 > 隐私与安全性”会列出该应用并显示**仍要打开**按钮；我们见过该按钮出现，但尚未确认点击后是否能打开应用。真正的解决方案是使用 Developer ID 证书并进行公证：在`wails.yaml`的`darwin`块中，将它们分别设置到`signing`和`notarization`下，然后运行`wails3 sign`。

## Wayland 上的 GNOME

- <strong>被遮挡的窗口会停止绘制。</strong>当窗口完全不可见时，GNOME 会停止要求该窗口生成新帧，因此，当另一个窗口遮挡应用窗口时，需要帧的 MCP 自动化工具（例如截图工具）将无法运行。请先取消遮挡。
- <strong>`raise_window`无法将窗口置于前台。</strong>GNOME 的防焦点窃取机制会拒绝应用自身发出的请求，因此窗口会留在原处。
- <strong>剪贴板仅供会话使用。</strong>在 MCP 自动化环境下，工具复制或粘贴的内容默认仅保留在会话内，不会影响桌面剪贴板。

## 旧版项目

### Taskfile 和构建文件

在原生项目改用 Wake 之前创建的项目包含`Taskfile.yml`和`build/config.yml`，并会继续使用它们构建：Build、Package、Run 和 Deploy 页面仍然都能正常工作，而且未经请求，不会迁移项目。这些文件不会自行更新，因此，如果某项任务的行为与本指南不同，请将这些文件与以前`wails3 init`中的对应文件进行比较。

`wails3 migrate` 仅在设置了 `WAILS_EXP_USE_WAKE=1` 时才会出现，但目前还不能迁移此类项目：它会将原生 Taskfile 视为已自定义，并提示你保留该文件。要手动迁移，请使用 `wails3 init` 创建一个新项目，然后复制你的 `main.go`、`views/` 和图片，以及项目名称和版本。

下一步：[背景](/experimental/fluidui/backgrounds/)。
