---
title: "Juggler"
description: "適用於本機與遠端程式設計代理的圖形介面"
slug: "community/showcase/juggler"
sourcePath: "community/showcase/juggler.md"
---

![Juggler 螢幕截圖](/assets/showcase-images/juggler.webp)

[Juggler](https://juggler.studio) 是一個程式設計代理，在對話旁邊提供 Git、終端機和即時預覽。它可以在你的筆電上執行，也可以在沒有螢幕的 Linux 機器上執行。它以 Wails v3 打造，支援 macOS、Windows 和 Linux，並大量使用了 Wails 提供的功能：

- **一個程序中的多個視窗。** 每個視窗都是一個無邊框檢視，連線到本機或遠端的代理伺服器。Juggler 負責處理它們在多個螢幕上的位置與尺寸，以及縮放和單一執行個體交接。
- **原生整合。** Juggler 使用應用程式選單和鍵盤快速鍵、檔案對話方塊、可在執行階段開啟與關閉的原生檔案拖放，以及自動更新程式。
- **沒有視窗的 WebView。** 代理伺服器是一個無視窗的背景應用程式，它的工具在一個隱藏的 WebView 中執行，該 WebView 在隱藏時仍保持運作。
- **在 Wails WebView 中測試。** 瀏覽器測試套件在三個平台上都於一組螢幕外的 Wails WebView 中執行。

Juggler 需要而 Wails 尚未提供的功能，正以提案和提取請求的形式貢獻給上游。

[網站](https://juggler.studio) | [在 GitHub 上查看](https://github.com/juggler-ai/juggler)
