---
title: "命令參考"
description: "FluidUI 專案的所有 wails3 命令，以及更新方式。"
slug: "experimental/fluidui/reference"
sourcePath: "experimental/fluidui/reference.md"
---

## 命令

| 命令 | 功能 |
| --- | --- |
| `wails3 init -n <name> -t fluid-starter` | 使用 Go 建立專案，如[建立應用程式](/experimental/fluidui/#create-an-application)所示。加入`--look australis`可使用另一種外觀，或加入`--no-git`以不建立儲存庫 |
| `wails3 init -n <name> -t fluid-sidebar` | 從版面配置建立專案：`fluid-sidebar`、`fluid-tray`、`fluid-navbar`、`fluid-list-detail`、`fluid-wizard`或`fluid-launcher`，如[從版面配置開始](/experimental/fluidui/#start-from-a-layout)所示 |
| `wails3 init -n <name> -t fluid-motion` | 建立動態效果導覽，其中以一個`main.go`呈現各種動畫 |
| `wails3 init -n <name> -t fluid-components` | 建立元件展示庫：以可即時互動的方式呈現[所有元件](/experimental/fluidui/components/)，並提供可複製使用的 Go 程式碼 |
| `wails3 init -n <name> -t demo-notes` | 建立範例：`demo-notes`、`demo-tasks`、`demo-dashboard`、`demo-chat`、`demo-gallery`或`demo-settings`。每個範例都附有範例資料和 README，說明應查看的內容 |
| `wails3 init -l --json` | 以 JSON 列出範本 |
| `wails3 docs` | 在瀏覽器中開啟 Wails 文件的第一個應用程式指南 |
| `wails3 dev` | 以即時重新載入模式執行，與「執行」功能相同。每個專案一次只能執行一個。重新建置會保留應用程式的狀態；`--fresh`不保留任何狀態，而按下`n`後再按 Enter，則會重新啟動一次且不保留任何狀態：請參閱[跨重新建置保留狀態](/experimental/fluidui/rebuild-state/) |
| `wails3 build` | 建置應用程式 |
| `wails3 package` | 製作`.app`、安裝程式或 Linux 套件 |
| `wails3 shot` | 在沒有可見視窗的情況下，將第一個視窗繪製至`shot.png`：由螢幕外的真實視窗使用可用的圖形裝置，以顯示縮放比例擷取圖片。`--out`、`--dark`、`--width`和`--height`皆為選用，而`--view <file>`可在不執行專案的情況下繪製檢視 |
| `wails3 mcp` | 執行專案 MCP 伺服器：提供34工具，包括檢視工具和`wails_data_*`工具；後者執行與`wails3 edit data`相同的操作 |

檢視和 Constructor 的命令位於[Constructor 命令](/experimental/constructor/commands/)。

## 更新 FluidUI

若要更新，請再次執行`go install github.com/wailsapp/wails/v3/cmd/wails3@latest`。轉譯器與工具組的其餘部分一樣，隨版本一併提供。

下一篇：[已知限制](/experimental/fluidui/what-to-expect/)。
