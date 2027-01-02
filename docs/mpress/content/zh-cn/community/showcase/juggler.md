---
title: "Juggler"
description: "面向本地和远程编码智能体的图形界面"
slug: "community/showcase/juggler"
sourcePath: "community/showcase/juggler.md"
---

![Juggler 截图](/assets/showcase-images/juggler.webp)

[Juggler](https://juggler.studio) 是一个编码智能体，在对话旁边提供 Git、终端和实时预览。它可以在你的笔记本电脑上运行，也可以在无显示器的 Linux 机器上运行。它基于 Wails v3 构建，支持 macOS、Windows 和 Linux，并大量使用了 Wails 提供的功能：

- **一个进程中的多个窗口。** 每个窗口都是一个无边框视图，连接本地或远程的智能体服务器。Juggler 负责处理它们在多个屏幕上的位置和尺寸，以及缩放和单实例移交。
- **原生集成。** Juggler 使用应用程序菜单和键盘快捷键、文件对话框、可在运行时开启和关闭的原生文件拖放，以及自动更新器。
- **没有窗口的 WebView。** 智能体服务器是一个无窗口的后台应用，它的工具运行在一个隐藏的 WebView 中，该 WebView 在隐藏时仍保持活跃。
- **在 Wails WebView 中测试。** 浏览器测试套件在三个平台上都运行于一组屏幕外的 Wails WebView 中。

Juggler 需要而 Wails 尚未提供的功能，正以提案和拉取请求的形式贡献给上游。

[网站](https://juggler.studio) | [在 GitHub 上查看](https://github.com/juggler-ai/juggler)
