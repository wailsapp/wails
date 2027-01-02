---
title: "Myna"
description: "在桌面上把一个视频发布到所有社交网络"
slug: "community/showcase/myna"
sourcePath: "community/showcase/myna.md"
---

![Myna 截图](/assets/showcase-images/myna.webp)

Myna 是一款开源桌面应用，可将同一个视频发布并定时发布到 YouTube、TikTok、LinkedIn、Instagram、Bluesky 和 X，每个账号可设置各自的发布时间。它可在 macOS、Windows 和 Linux 上运行，既可在应用窗口中使用，也可通过内置的命令行和 MCP 服务器交给 AI 代理操作。

你的账号是一个由 24 个单词组成的身份，你的各台设备通过 Kolo 库以点对点加密的方式相互同步帖子列表。视频不会被存储，而是使用你自己的开发者密钥，从你的电脑直接发送到各个平台。设备默认通过 Kolo 的公共入口节点互相发现，这些节点可以看到连接元数据；当两台设备无法直连时，可选的中继会负责加密同步。使用 Wails 3、Go 和 React 构建。

[官网](https://myna.ciranda.dev) | [GitHub](https://github.com/ciranda-dev/myna)
