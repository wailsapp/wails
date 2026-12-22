---
title: "命令參考"
description: "FluidUI 專案的所有 wails3 命令及更新方式。"
slug: "experimental/fluidui/reference"
sourcePath: "experimental/fluidui/reference.md"
---

## 命令

| 命令 | 功能 |
| --- | --- |
| `wails3 init -n <name> -t fluid-starter` | 使用 Go 建立專案，如[建立應用程式](/experimental/fluidui/#create-an-application)所述。加入`--look australis`可改用另一種外觀，或加入`--no-git`以略過儲存庫 |
| `wails3 init -n <name> -t fluid-sidebar` | 從版面配置建立專案：`fluid-sidebar`、`fluid-tray`、`fluid-navbar`、`fluid-list-detail`、`fluid-wizard`或`fluid-launcher`，如[從版面配置開始](#heading-1)所述 |
| `wails3 init -n <name> -t fluid-motion` | 建立動態效果導覽，即一個包含各種動畫的`main.go` |
| `wails3 init -n <name> -t fluid-components` | 建立元件展示庫：以 Go 即時呈現[所有元件](/experimental/fluidui/components/)，供你複製使用 |
| `wails3 init -n <name> -t demo-notes` | 建立範例：`demo-notes`、`demo-tasks`、`demo-dashboard`、`demo-chat`、`demo-gallery`或`demo-settings`。每個範例都附有範例資料，以及說明重點內容的 README |
| `wails3 init -l --json` | 以 JSON 列出範本 |
| `wails3 docs` | 在瀏覽器中開啟 Wails 文件的第一個應用程式指南 |
| `wails3 dev` | 以即時重新載入模式執行，與 Run 的行為相同。每個專案一次只能執行一個。重新建置會保留應用程式狀態；`--fresh`不保留任何狀態，而按`n`後再按 Enter，會重新啟動一次且不保留任何狀態：請參閱[跨重新建置保留狀態](/experimental/fluidui/rebuild-state/) |
| `wails3 build` | 建置應用程式 |
| `wails3 package` | 製作`.app`、安裝程式或 Linux 套件 |
| `wails3 shot` | 在沒有可見視窗的情況下，將第一個視窗繪製至`shot.png`：位於螢幕外的真實視窗會使用現有的圖形裝置，依顯示器縮放比例擷取影像。`--out`、`--dark`、`--width`和`--height`皆為選用項目，而`--view <file>`可在不執行專案的情況下繪製檢視 |
| `wails3 mcp` | 執行專案 MCP 伺服器：提供34工具，包括檢視工具以及功能與`wails3 edit data`相同的`wails_data_*`工具 |

檢視與 Constructor 的命令位於[Constructor 命令](/experimental/constructor/commands/)。

## 從版面配置開始

這些範本也是`main.go`，每個範本都已配置好常見的應用程式結構，可直接填入內容。請用其中一個取代`fluid-starter`，如下所示：`wails3 init -n hello -t fluid-sidebar`

| 範本 | 內容 |
| --- | --- |
| `fluid-sidebar` | 標準視窗：在系統的毛玻璃背景上顯示頁面側邊欄，旁邊是純色內容區域 |
| `fluid-tray` | 位於系統匣（macOS 上則位於選單列）的應用程式，按一下圖示即可開啟小型面板 |
| `fluid-navbar` | 頂端橫跨整個畫面的導覽列，下方是頁面側邊欄及你選取的頁面 |
| `fluid-list-detail` | 清單與所選項目的詳細資料並排顯示，中間有可拖曳的分隔線 |
| `fluid-wizard` | 設定助理：包含步驟、進度列、上一步和下一步 |
| `fluid-launcher` | 類似 Spotlight 的無框命令啟動器，可透過全域快速鍵再次叫出 |

每個專案的 README 都會說明各項內容的位置，以及應優先變更哪些內容。

## 更新 FluidUI

若要更新，請再次執行`go install github.com/wailsapp/wails/v3/cmd/wails3@latest`。算繪器與工具組的其他部分一樣，隨版本一併提供。

下一篇：[跨重新建置保留狀態](/experimental/fluidui/rebuild-state/)。
