---
title: "FluidUI 範例"
description: "六個可供閱讀、執行及保留的小型原生應用程式：筆記、任務看板、儀表板、聊天、圖庫和主題設定"
slug: "tutorials/06-fluidui-examples"
sourcePath: "tutorials/06-fluidui-examples.md"
---

每個範例都是小型且完整的 FluidUI 應用程式，並附有各自的範例資料，因此首次執行時無須帳號或網路，就能呈現實際使用中的樣貌。每個範例都很精簡，可以一次讀完，而各專案的`README.md`會說明應查看的重點。

@note{type="caution" title="實驗性功能"}
FluidUI 是一項需主動啟用的實驗性功能。請先[啟用它](/experimental/fluidui/#turn-it-on)，再依照本頁操作。

@end

## 取得範例

在 Constructor 的起始畫面開啟「**範例**」分頁，選擇一個範例，然後為它指定名稱和資料夾。若從終端機操作：

```bash
wails3 init -n tasks -t demo-tasks
cd tasks
wails3 dev
```

啟用[FluidUI](/experimental/fluidui/#turn-it-on)後，`wails3 init -l`會列出所有範例，而`wails3 constructor`會開啟專案，並透過 Connections 圖表顯示各項元件之間的連接關係。

## 範例

| 範本 | 內容 | 展示項目 |
| --- | --- | --- |
| `demo-notes` | 具備搜尋、編輯器和儲存功能的筆記 | 清單、文字、`{row.title}`資料列、無須編譯的自訂元件、磁碟上的檔案 |
| `demo-tasks` | 三欄式任務看板 | 使用滑鼠或鍵盤進行拖放、重新排序、含表單的對話方塊、檢視中的 Go 程式碼，以及無須視窗即可測試拖曳操作的測試 |
| `demo-dashboard` | 包含即時數據的銷售儀表板 | 繫結至 Go 的圖表、由 goroutine 持續更新屬性、具有繫結值的元件，以及能自行繪製的自訂元素 |
| `demo-chat` | 根據隨附鳥類指南回答問題的聊天應用程式 | 隨內容增加而自動捲動跟隨的對話、逐字送達的回覆、表單、動態效果 |
| `demo-gallery` | 具備最愛功能的圖片庫 | 圖片、虛擬化網格、詳細資料面板、全尺寸對話方塊、鍵盤導覽 |
| `demo-settings` | 具備即時外觀、淺色與深色模式及強調色的設定 | 具備驗證功能的表單、無須編譯的主題檔案、`SetFamily`和`SetAppearance`，以及儲存至磁碟 |

每個範例都使用`pkg/fluidui`中的公開 API 編寫，並將檢視檔案與其 Go 程式碼放在一起，方便複製任何實用的部分。
