---
title: "每月更新：2026年12月"
description: "次要版本改為每兩週發布一次，GPU 繪製的 UI 正在測試中，Wails v2 進入維護階段。"
authors: ["leaanthony"]
tags: ["wails", "v3", "v2", "update"]
date: "2026-12-02"
slug: "blog/monthly-update-december-2026"
image: "/assets/blog-images/christmas-2026.webp"
sourcePath: "blog/monthly-update-december-2026.md"
---

@image{src="/assets/blog-images/christmas-2026.webp" alt="戴著聖誕帽的 Wails 標誌，一側是有雪人的雪中冬季小屋，另一側是夕陽下擺著烤肉架的澳洲海灘。" expand}

歡迎閱讀第一篇 Wails 每月更新。我們每個月都會分享 Wails 發布方式的變化、我們正在進行的工作，以及您需要事先規劃的事項。

## 次要版本改為每兩週發布一次

發布v3.0.0時，我們原本計畫每週推出一個新的次要版本。但實際上並未做到：v3.1.0於11月1日推出，此後就沒有再發布任何次要版本。

等待一個非夜間版本的發布，一個月是很長的時間。修正與新功能一直陸續進入夜間版本，但如果您固定使用穩定版本，就還看不到這些變更。

因此我們要調整發布節奏。<strong>次要版本今後將每兩週發布一次。</strong>這是我們能夠維持的時程，而且仍能讓您比過去更快取得變更。

其他一切維持不變：

- **夜間版本**照常提供，讓想要第一時間取得最新變更的人使用。
- 有緊急問題需要修正時，**緊急修正**仍會以修補版本的形式發布。
- <strong>`@latest`</strong>仍會解析為最新的穩定版本，我們也仍建議在正式環境中固定使用確切的版本。

關於版本、標籤與發布通道的運作方式，請參閱[發布政策](/contributing/release-policy/)。

## GPU 繪製的 UI 正在測試中

我們一直在為 Wails 打造一套由 GPU 繪製的 UI 工具組，目前已有一小群早期測試者在試用。到目前為止，成果看起來很不錯。

它讓您能完全以 Go 建構原生桌面應用程式，不需要 Web 前端。您用 Go 撰寫介面，由 GPU 在 Wails 視窗中繪製。您的服務、事件以及 Wails 的其他部分都與現在的運作方式相同。

以下是用這套工具組重新打造的`wails3 setup`。它與 Web 版精靈具有相同的步驟、文字與行為，只是改以原生方式繪製：

@image{light="/assets/screenshots/fluidui/setup-welcome-light.png" dark="/assets/screenshots/fluidui/setup-welcome-dark.png" alt="由 FluidUI 工具組繪製的 wails3 設定精靈「Welcome」步驟，畫面上有 Wails 標誌、「Let's Start」按鈕，以及列出七個設定階段的側邊欄。" expand}

*這套 API 非常靈活，能讓您的 GPU 應用程式看起來與 Web 應用程式一模一樣。*

### 以 Go 打造

- <strong>在 Windows 或 Linux 上不需要 C 編譯器。</strong>應用程式在停用 CGO 的情況下建置。對平台圖形 API 的呼叫透過 purego 進行，文字塑形也在 Go 中完成。
- <strong>各平台皆使用原生圖形 API。</strong>macOS 上使用 Metal，Windows 上使用 Direct3D 11，Linux 上則透過 GTK 4 使用 OpenGL。GPU 視窗不會建立任何 webview。
- <strong>由 Go 驅動介面。</strong>版面配置、輸入與動畫都在 Go 中執行。GPU 負責繪製形狀、陰影、裁剪與透明效果，而且只會重新繪製視窗中有變更的部分。

### 工具組包含哪些內容

- <strong>元件。</strong>移植了 shadcn/ui 目錄中全部64個元件系列，從按鈕、表單到圖表、資料表格、側邊欄與抽屜。淺色與深色主題皆為標準配備。
- <strong>版面配置。</strong>Flexbox 與 Grid 版面配置引擎，支援響應式表單與文字基線對齊。
- <strong>豐富內容。</strong>文字編輯、語法突顯、1,866個 Lucide 圖示、地圖、工作流程畫布、影片播放與 PDF 檢視器。
- <strong>動態效果。</strong>彈簧動畫、關鍵影格、時間軸、手勢驅動動畫，以及97個現成的動畫預設集。
- <strong>原生視窗。</strong>半透明側邊欄在 macOS 上使用毛玻璃效果，在 Windows 11 上使用 Mica。在 Linux 上，只要合成器支援，桌面環境就會為其套用模糊效果。

### 周邊工具

- <strong>範本。</strong>提供六種應用程式版面配置作為起點：半透明側邊欄、系統匣應用程式、位於側邊欄上方的導覽列、清單搭配詳細資訊、逐步設定流程，以及指令啟動器。
- <strong>即時檢查器。</strong>在執行中的應用程式裡選取任一元素，即可查看其版面配置、它在您程式碼中的建立位置以及常見的無障礙問題，並即時編輯其屬性。
- <strong>重新建置後保留狀態。</strong>在`wails3 dev`下儲存 Go 檔案後，重新建置的應用程式開啟時會保有相同的值、分頁、捲動位置與游標。
- **無需視窗即可截圖。**`wails3 shot`會將應用程式直接繪製成圖片。上方的設定精靈截圖也是以同樣方式製作的。
- <strong>為 AI 代理打造。</strong>代理可以透過 MCP 建立專案、新增元件、擷取截圖，並以虛擬滑鼠與鍵盤輸入操作應用程式。
- <strong>移植現有應用程式。</strong>一個 Claude Code 技能可將 Wails v3 的 Web 前端（React、Vue、Svelte 或純 JavaScript）移植到原生視窗。您的 Go 服務維持不變。

這仍是早期預覽版。檔案格式可能會變更，對手機與平板的支援也還在初期階段。等到可以讓您試用時，我們會再分享更多資訊。

## Wails v2 進入維護模式

發布v3.0.0時，我們曾表示v2不會消失，並將持續獲得關鍵更新。以下具體說明從現在起這代表什麼：

- <strong>不再新增功能。</strong>我們不會再為v2新增功能，也不會接受新的功能 pull request。新功能應加入v3。在v3.0.0於2026年10月26日發布之前提交的功能 pull request，仍會針對v2進行審查。
- <strong>錯誤修正持續到2027年4月26日。</strong>在v3.0.0發布後的六個月內，也就是直到2027年4月26日為止，我們會繼續修正v2的錯誤，並接受錯誤修正的 pull request。
- <strong>安全性更新將持續提供。</strong>我們會繼續為v2發布安全性修正。

如果您仍在使用v2，現在正是規劃遷移的好時機。[v3遷移指南](/migration/v2-to-v3/)說明了相關變更，您也可以在[Discord](https://discord.gg/JDdSxwjhGf)或[GitHub Discussions](https://github.com/wailsapp/wails/discussions)中提問。

感謝您使用 Wails 進行開發。我們下個月見！

祝所有歡度聖誕節的朋友聖誕快樂！
