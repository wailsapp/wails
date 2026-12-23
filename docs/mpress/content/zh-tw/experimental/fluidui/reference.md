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
| `wails3 init -n <name> -t fluid-components` | 建立元件展示庫：[元件展示庫](/experimental/fluidui/components/)，以 Go 即時執行，可直接複製使用 |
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

@carousel{label="wails3 init 所建立的版面配置範本"}
@image{light="/assets/fluidui/templates/fluid-sidebar-light.webp" dark="/assets/fluidui/templates/fluid-sidebar-dark.webp" alt="新的 fluid-sidebar 專案：側邊欄顯示專案名稱及「首頁」、「專案」和「設定」，位於首頁頁面旁"}

**`fluid-sidebar`.** 所選頁面旁設有包含各頁面的側邊欄。
---
@image{light="/assets/fluidui/templates/fluid-tray-light.webp" dark="/assets/fluidui/templates/fluid-tray-dark.webp" alt="fluid-tray 面板：顯示專案名稱、已執行時間、「執行中」與「通知」開關，以及「結束」"}

**`fluid-tray`.** 點選系統匣圖示時開啟的小面板。
---
@image{light="/assets/fluidui/templates/fluid-navbar-light.webp" dark="/assets/fluidui/templates/fluid-navbar-dark.webp" alt="新的 fluid-navbar 專案：頂端列包含搜尋、「說明」和使用者頭像，位於頁面側邊欄及顯示三項數據的「概觀」上方"}

**`fluid-navbar`.** 頂端有導覽列，下方是側邊欄和頁面。
---
@image{light="/assets/fluidui/templates/fluid-list-detail-light.webp" dark="/assets/fluidui/templates/fluid-list-detail-dark.webp" alt="新的 fluid-list-detail 專案：左側是聯絡人清單，右側是所選聯絡人的詳細資料，中間設有分隔線"}

**`fluid-list-detail`.** 所選項目旁設有清單，並可拖曳分隔線。
---
@image{light="/assets/fluidui/templates/fluid-wizard-light.webp" dark="/assets/fluidui/templates/fluid-wizard-dark.webp" alt="新 fluid-wizard 專案的第一個步驟：第 1 步，共 4 步，包含進度列、歡迎頁面，以及「上一步」和「下一步」按鈕"}

**`fluid-wizard`.** 包含進度列、「上一步」和「下一步」的多個步驟。
---
@image{light="/assets/fluidui/templates/fluid-launcher-light.webp" dark="/assets/fluidui/templates/fluid-launcher-dark.webp" alt="fluid-launcher 視窗：命令清單上方有搜尋欄位，並提示可按 Ctrl+Shift+Space 重新叫出視窗"}

**`fluid-launcher`.** 可使用全域快速鍵重新叫出的命令啟動器。
@end

每個專案的 README 都會說明各項內容的位置，以及應優先變更哪些內容。

## 更新 FluidUI

若要更新，請再次執行`go install github.com/wailsapp/wails/v3/cmd/wails3@latest`。算繪器與工具組的其他部分一樣，隨版本一併提供。

下一篇：[跨重新建置保留狀態](/experimental/fluidui/rebuild-state/)。
