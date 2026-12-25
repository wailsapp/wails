---
title: "Myna"
description: "在桌面上把一支影片發佈到所有社群網路"
slug: "community/showcase/myna"
sourcePath: "community/showcase/myna.md"
---

![Myna 螢幕截圖](/assets/showcase-images/myna.webp)

Myna 是一款開源桌面應用程式，可將同一支影片發佈並排程到 YouTube、TikTok、LinkedIn、Instagram、Bluesky 和 X，每個帳號可設定各自的發佈時間。它可在 macOS、Windows 和 Linux 上執行，既可在應用程式視窗中使用，也可透過內建的命令列和 MCP 伺服器交給 AI 代理操作。

你的帳號是由 24 個單字組成的身分，你的各部裝置透過 Kolo 函式庫以點對點加密的方式互相同步貼文清單。影片不會被儲存，而是使用你自己的開發者金鑰，從你的電腦直接傳送到各個平台。裝置預設透過 Kolo 的公共入口節點互相發現，這些節點可以看到連線中繼資料；當兩部裝置無法直接連線時，選用的中繼會負責加密同步。使用 Wails 3、Go 和 React 建置。

[官方網站](https://myna.ciranda.dev) | [GitHub](https://github.com/ciranda-dev/myna)
