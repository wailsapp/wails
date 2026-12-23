---
title: "元件展示庫"
description: "建立一個包含即時 FluidUI 元件展示庫的專案，其中包括按鈕、圖表、地圖和 PDF 檢視器，並可複製其中任何元件的 Go 程式碼。"
slug: "experimental/fluidui/components"
sourcePath: "experimental/fluidui/components.md"
---

有一個範本展示了許多元件，而且每個元件都能實際運作。使用此範本建立專案：

```sh
wails3 init -n components -t fluid-components
cd components
wails3 dev
```

## 瀏覽展示庫

@carousel{label="元件展示庫"}
@image{light="/assets/fluidui/components-light.webp" dark="/assets/fluidui/components-dark.webp" alt="元件展示庫：側邊欄列出各區段，上方有搜尋方塊，儀表板則包含統計資訊磚、圖表、行事曆和工作表格" expand}

**儀表板。**側邊欄會列出各區段。在**尋找元件**中輸入文字以縮小範圍，再選擇區段前往該處。
---
@image{light="/assets/fluidui/components-buttons-light.webp" dark="/assets/fluidui/components-buttons-dark.webp" alt="四種樣式的按鈕、按住才會確認的按鈕、頭像群組、附分隔線的圖片比較、輸入欄位、標籤輸入欄位、日期與時間選擇器、滑桿和旋鈕" expand}

<strong>控制項。</strong>按鈕、按住才會確認的按鈕、頭像、圖片比較、輸入欄位、標籤、日期與時間、滑桿和旋鈕。
---
@image{light="/assets/fluidui/components-charts-light.webp" dark="/assets/fluidui/components-charts-dark.webp" alt="依地區顯示每週活動的長條圖、顯示總計的環圈圖，以及工作區儲存空間的矩形式樹狀圖" expand}

<strong>圖表。</strong>長條圖、環圈圖和矩形式樹狀圖，支援游標懸停、選取和圖例。
---
@image{light="/assets/fluidui/components-data-grid-light.webp" dark="/assets/fluidui/components-data-grid-dark.webp" alt="包含800個檔案、可調整欄寬並支援分頁的資料網格，繪出愛心的像素網格，以及附工具列的富文字編輯器" expand}

<strong>資料網格與富文字。</strong>排序、調整大小、重新排序和分頁、像素網格，以及可編輯的富文字。
---
@image{light="/assets/fluidui/components-graph-light.webp" dark="/assets/fluidui/components-graph-dark.webp" alt="關聯圖、具有相連節點和迷你地圖的工作流程建構器、卡片虛擬網格，以及可編輯的網格" expand}

<strong>圖形與網格。</strong>關聯圖、工作流程建構器、包含1,200張卡片的虛擬網格，以及儲存格可編輯的網格。
---
@image{light="/assets/fluidui/components-inspectors-light.webp" dark="/assets/fluidui/components-inspectors-dark.webp" alt="檢查器包含搜尋方塊、路徑列、大綱、屬性清單和盒模型，下方是可停駐的工作區" expand}

<strong>檢查器與停駐。</strong>搜尋、大綱、屬性清單和盒模型，以及可拖曳分離並放回原位的面板。
---
@image{light="/assets/fluidui/components-terminal-light.webp" dark="/assets/fluidui/components-terminal-dark.webp" alt="支援 ANSI 色彩的終端機、圖示按鈕與切換開關、對話方塊啟動器、三種提示風格的通知、進度和卡片堆疊" expand}

<strong>終端機與回饋。</strong>終端機、圖示工具、對話方塊、通知、進度和卡片堆疊。
---
@image{light="/assets/fluidui/components-conversation-light.webp" dark="/assets/fluidui/components-conversation-dark.webp" alt="通知、進度、卡片堆疊、排版範例，以及包含訊息、活動列和訊息編輯器的對話" expand}

<strong>對話。</strong>包含頭像與活動的訊息，以及用來撰寫下一則訊息的編輯器。
---
@image{light="/assets/fluidui/components-map-light.webp" dark="/assets/fluidui/components-map-dark.webp" alt="地圖區段：雪梨的 OpenStreetMap 圖磚上方有城市搜尋方塊，地圖上標示該城市並提供縮放按鈕" expand}

<strong>地圖。</strong>移動地圖時會載入 OpenStreetMap 圖磚，搜尋方塊則可尋找城市。
---
@image{light="/assets/fluidui/components-pdf-light.webp" dark="/assets/fluidui/components-pdf-dark.webp" alt="PDF 檢視器顯示《This is Wales》手冊：左側是直向頁面縮圖，下方標有頁碼，旁邊的封面以173% 顯示，上方則有頁面與縮放控制項" expand}

<strong>PDF 檢視器。</strong>它使用 Go 讀取並繪製文件，並提供頁面縮圖、頁面與縮放控制項。
@end

### 切換淺色與深色模式

頁首中的切換開關可在淺色與深色模式之間切換，而視窗會跟隨桌面的設定。使用此開關後，它會維持所選模式，直到桌面設定下次變更為止。

## 包含的內容

- 控制項：按鈕、按住才會確認的按鈕、切換開關、滑桿、旋鈕、輸入欄位、標籤、日期與時間、色彩、選單和快顯功能表。
- 資料：支援排序、調整大小、重新排序及分頁的資料格，以及儲存格可編輯的資料格、包含 1,200 張卡片的虛擬格線、樹狀結構、屬性清單和大綱。
- 圖表：長條圖、環圈圖、矩形式樹狀圖、色調曲線和關聯圖。
- 文件：可編輯的富文字、Markdown、統一差異格式、終端機和 PDF 檢視器。
- 版面配置：可拖曳分離並放回原位的停駐面板、網格版面配置、卡片堆疊和對話方塊。
- 對話：包含頭像與活動的訊息，以及用來撰寫下一則訊息的編輯器。
- 媒體：附滑桿的圖片比較、頭像和圖示。

## 尋找程式碼

`main.go`會開啟視窗。其中的所有內容都屬於`gallery`套件，僅以`github.com/wailsapp/wails/v3/pkg/fluidui`建構，未使用 Wails 的其他部分。每個區段都是`Demo`上的方法，會傳回該區段在視窗中的部分。若要查看某個區段的建構方式，請找到它的方法，例如`gallery/maps.go`中的`func (d *Demo) maps()`，再將所需內容複製到你自己的專案。

整個展示庫都使用此工具組本身的小工具，因此你在這裡看到的小工具都可直接使用。`go doc github.com/wailsapp/wails/v3/pkg/fluidui NewDataGrid`之類的項目會逐一說明這些小工具。

下一步：[元件](/experimental/fluidui/reference/components/)，其中每個元件都有專屬頁面，包含圖片、範例和 API。
