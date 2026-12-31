---
title: "FluidUI"
description: "一套適用於桌面和手機的 Go 原生使用者介面工具組，以 GPU 繪製，不使用 HTML 或 JavaScript。"
slug: "experimental/fluidui"
sourcePath: "experimental/fluidui/index.md"
---

@image{light="/assets/fluidui/dashboard-light.webp" dark="/assets/fluidui/dashboard-dark.webp" alt="FluidUI 以深色主題繪製的銷售儀表板：統計資訊方塊、折線圖、環圈圖、長條圖和近期訂單表格" expand}

*以 GPU 繪製的`demo-dashboard`範例。*

@note{type="caution" title="實驗性功能"}
FluidUI 是一項選用的實驗性功能。在您[啟用它](#-fluidui)之前，它會保持停用；其 API 和檔案格式可能會隨版本變更。

@end

FluidUI 是一套使用 Go 建構使用者介面的工具組。您以 Go 函式描述視窗，FluidUI 則使用 GPU 繪製視窗。它不使用 HTML、JavaScript 或 Web View。

它是 Wails v3的一部分。FluidUI 視窗就是 Wails 視窗，因此選單、對話方塊、系統匣、事件和服務的運作方式都與任何 Wails 應用程式相同。當您想要完全以 Go 編寫應用程式時，請使用它。

## 一個小程式

這是一個完整的應用程式：包含一行文字和一個按鈕的視窗。

```go
package main

import (
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

func main() {
	greeting := fluidui.NewProperty("Hello")
	content := func() fluidui.Element {
		return fluidui.FlexColumn(
			fluidui.Text("").BindText(greeting).FontSize(24),
			fluidui.Button("Greet").Do(func() error {
				greeting.Set("Hello from Go")
				return nil
			}),
		).Padding(24).Gap(12)
	}

	app := application.New(application.Options{
		Name: "hello",
		Mac:  application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
	})
	app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
		Title: "hello", Width: 420, Height: 220,
		Content: window.Content(content),
	})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
```

`greeting`是一個`Property`：視窗會追蹤的值。按下按鈕後，屬性會變更，文字也會隨之改變。

## 提供的功能

- <strong>元件：</strong>按鈕、欄位、表格、清單、圖表、對話方塊等眾多元件。請參閱[元件圖庫](/experimental/fluidui/components/)。
- <strong>主題：</strong>兩種外觀，各自提供淺色與深色模式，還可使用自訂色彩。
- <strong>動態效果：</strong>任何元素都能套用進入、離開、轉場和形變效果。
- <strong>Constructor：</strong>選用的[視覺化編輯器](/experimental/constructor/)，適用於以檢視檔案編寫的畫面。
- <strong>代理程式：</strong>AI 代理程式可以擷取應用程式畫面，並在您開發期間使用該畫面。

FluidUI 可在 macOS、Windows 和 Linux 上執行，也支援[比桌面版本更新](/experimental/fluidui/mobile/)的 iOS 與 Android 版本。

## 啟用 FluidUI

[安裝](/experimental/fluidui/install/) Go 和`wails3`。從 FluidUI 範本建立專案時，會為該專案啟用 FluidUI，因此不必進行其他設定。如需環境變數的相關資訊，請參閱[啟用 FluidUI](/experimental/fluidui/install/#turn-fluidui-on)。

## 建立應用程式

```sh
wails3 init -n hello -t fluid-starter
cd hello
wails3 dev
```

第一次執行時，系統會解析 Go 模組並編譯工具組，因此需要一兩分鐘。接著會開啟視窗並詢問您的身分。輸入名稱，然後按下**打招呼**。

@image{light="/assets/fluidui/starter-light.webp" dark="/assets/fluidui/starter-dark.webp" alt="入門應用程式：詢問您是誰的標題、名稱欄位和「打招呼」按鈕" expand}

專案包含下列檔案：

| 檔案 | 用途 |
| --- | --- |
| `main.go` | 完整的應用程式 |
| `AGENTS.md` | 供處理此專案的 AI 代理程式使用的指示 |
| `wails.yaml`、`build/` | 建置與封裝方式，以及使用的圖片 |

專案還包含 Git 儲存庫和第一個提交。新增`--no-git`可省略它們，或新增`--look australis`以使用另一種外觀開始。

### 從版面配置開始

此外，也有包含側邊欄、系統匣面板、精靈及其他常見配置的範本。請參閱[從版面配置開始](/experimental/fluidui/reference/#start-from-a-layout)。

## 從哪裡開始

請依序閱讀以下內容。

**開始使用**

1. [安裝](/experimental/fluidui/install/)
2. [快速入門](/experimental/fluidui/first-app/)
3. [教學課程：筆記應用程式](/tutorials/05-notes-fluidui/)
4. [FluidUI 的運作方式](/experimental/fluidui/how-it-works/)

**建構介面**

- [版面配置](/experimental/fluidui/layout/)
- [狀態與繫結](/experimental/fluidui/state/)
- [事件與動作](/experimental/fluidui/events/)
- [清單、表單與資料](/experimental/fluidui/notes-app/)
- [畫面與導覽](/experimental/fluidui/screens/)
- [自訂元件](/experimental/fluidui/components-in-go/)
- [視窗](/experimental/fluidui/windows/)

**外觀與操作體驗**

- [主題與外觀樣式](/experimental/fluidui/themes/)
- [背景](/experimental/fluidui/backgrounds/)
- [動態效果](/experimental/fluidui/motion/)

**測試與發布**

- [螢幕擷取畫面與 AI 代理程式](/experimental/fluidui/agents/)
- [教學課程：使用 AI 代理程式建構應用程式](/experimental/fluidui/agent-tutorial/)
- [建置與封裝](/experimental/fluidui/build/)
- [手機與平板電腦](/experimental/fluidui/mobile/)

**參考資料**

- [元件圖庫](/experimental/fluidui/components/)
- [元件](/experimental/fluidui/reference/components/)
- [命令](/experimental/fluidui/reference/)
- [跨重建保留狀態](/experimental/fluidui/rebuild-state/)
- [已知限制](/experimental/fluidui/what-to-expect/)

## 告訴我們您的發現

FluidUI 是一項實驗，因此我們想知道您的使用情況。請在[GitHub Discussions 的 Experiments 類別](https://github.com/wailsapp/wails/discussions/categories/experiments)中發文。請說明您嘗試了什麼、結果如何，以及您使用的平台。附上螢幕擷取畫面會很有幫助。我們尤其想知道這些頁面的哪些內容無法正常操作，以及您曾嘗試建構但未能完成的項目。

下一步：[安裝](/experimental/fluidui/install/)。
