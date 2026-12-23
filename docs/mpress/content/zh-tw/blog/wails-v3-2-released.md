---
title: "Wails v3.2.0：FluidUI 與 Constructor"
description: "FluidUI 是一套以 GPU 繪製的 UI 工具組，可讓您完全使用 Go 編寫整個應用程式；Constructor 則是以 FluidUI 建置的視覺化編輯器。此外，手機支援與 wails3 mcp 也已脫離實驗階段，並包含 136 項修正。"
authors: ["leaanthony"]
tags: ["wails", "v3", "release", "fluidui", "constructor"]
date: "2026-12-23"
slug: "blog/wails-v3-2-released"
image: "/assets/blog-images/v3-2-share.jpg"
sourcePath: "blog/wails-v3-2-released.md"
---

@video{src="/assets/videos/fluidui-release-av1.mp4, /assets/videos/fluidui-release-h264.mp4" poster="/assets/videos/fluidui-release-poster.webp" title="隆重介紹 Wails 實驗性功能 FluidUI" width="1280" height="720"}

現在的桌面應用程式領域正處於一個瘋狂的時期。似乎每週都會出現一套新框架，或是一門附帶 UI 框架的新語言。當我在 2018 首次著手開發 Wails 時，HTML、JS 與 CSS 這個黃金組合，是當時建置豐富桌面 UI 的最佳選擇。如今，隨著 AI 的進步，不使用 Web 技術也能建置快速、美觀的 UI。

Wails 一直致力於提供最佳的桌面應用程式開發體驗，這個版本延續了這項承諾。今天，我們推出 FluidUI：一套適用於 Wails 應用程式、由 GPU 算繪的 UI 框架。它內建 100 多個元件，API 也足夠靈活，可將現有 Wails 應用程式移植至 FluidUI。我們已經為 `wails3 setup` 做過這件事：我們請 Claude 將它移植至 FluidUI，成果令人驚豔。除了 FluidUI，我們也推出 Constructor，這是一套協助使用 FluidUI 建置應用程式的 IDE。Constructor 是一項雄心勃勃的嘗試，旨在提供更好的應用程式建置方式、更深入的運作洞察，以及開發者熟悉的工具。它們仍處於實驗階段，難免會有許多不完善之處，但希望您也能像我們一樣樂在其中。

## 隆重介紹 FluidUI

FluidUI 是一套使用 Go 建置使用者介面的工具組。您使用 Go 函式描述視窗，FluidUI 則在 GPU 上繪製視窗。不需要 HTML、JavaScript 或 Web View。

它是 Wails 的一部分，而不是 Wails 的替代品。FluidUI 視窗就是 Wails 視窗，因此選單、對話方塊、系統匣、事件和服務的運作方式都與目前相同。如果您滿意現有的 Web 前端，則不會有任何改變。如果您曾希望整個應用程式都能只用 Go 編寫，現在可以了。

以下是一個完整的應用程式：一行文字和一個按鈕。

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

@columns
@column
@image{light="/assets/blog-images/v3-2-hello-light.webp" dark="/assets/blog-images/v3-2-hello-dark.webp" alt="剛開啟的 hello 視窗：寬大的 Greet 按鈕上方顯示 Hello" caption="剛開啟時。"}
@end
@column
@image{light="/assets/blog-images/v3-2-hello-greeted-light.webp" dark="/assets/blog-images/v3-2-hello-greeted-dark.webp" alt="按下 Greet 後的 hello 視窗：Greet 按鈕上方顯示 Hello from Go" caption="按下 Greet 後。"}
@end
@end

`greeting` 是一個 `Property`，也就是視窗會追蹤的值。按下按鈕後，屬性會改變，文字也隨之變更。這就是完整的模型：狀態存放在 Go 中，而視窗會同步更新。

### 包含哪些內容

- <strong>元件。</strong>按鈕、欄位、表格、資料格、樹狀檢視、圖表、對話方塊、停駐面板、PDF 檢視器、影片、地圖等眾多元件，而且[每個元件都有參考頁面](/experimental/fluidui/reference/)。
- <strong>兩種外觀，皆有淺色與深色模式。</strong>Borealis 和 Australis 各自提供淺色與深色佈景主題，您也可以使用自己的色彩。
- <strong>動態效果。</strong>任何元素都能套用進場、退場、轉場和變形效果；其餘效果則可使用以 Kage 編寫的自訂著色器。
- <strong>狀態與動作。</strong>屬性、繫結、表單和清單，另有 `Job` 可處理具備進度與取消功能的長時間工作，以及 `ReportError` 可處理 UI 執行緒之外發生的錯誤。
- <strong>支援所有桌面平台與手機。</strong>同一個應用程式可在 macOS、Windows、Linux、iOS 和 Android 上執行。
- **專為代理程式打造。**`wails3 shot`無須螢幕即可將視窗繪製成 PNG；開發期間，AI 代理程式也能查看並操作正在執行的應用程式。

@image{light="/assets/fluidui/components-light.webp" dark="/assets/fluidui/components-dark.webp" alt="元件展示庫：左側是上方附有搜尋方塊的分類側邊欄，右側是包含統計資訊方塊、圖表、行事曆和工作表格的儀表板" expand}

*來自 `wails3 init -t fluid-components` 的元件展示庫。每個區段都能實際操作，並附有可複製的 Go 程式碼。*

### GPU 帶來的可能性

由於 FluidUI 自行繪製每個像素，視窗不必是靜止不動的矩形。這是 Forma，一套小型漸層設計工具。它的 Inspector 可以彈出成獨立視窗，再重新停駐回去，轉場效果則由著色器繪製：

@video{src="/assets/videos/forma-shaders-av1.mp4, /assets/videos/forma-shaders-h264.mp4" poster="/assets/videos/forma-shaders-poster.webp" title="Forma：以著色器繪製，可彈出成獨立視窗再重新停駐的 Inspector" width="1920" height="1202"}

而這個範例純粹是為了炫技。按下按鈕後，整個視窗會變成一面迎風飄揚的旗幟。上面的控制項仍然可以操作：變更顏色，布料也會隨之改變。

@video{src="/assets/videos/flag-demo-av1.mp4, /assets/videos/flag-demo-h264.mp4" poster="/assets/videos/flag-demo-poster.webp" title="FluidUI 視窗變成飄揚的旗幟，移動時仍可點選" width="1920" height="1202"}

### 使用 FluidUI 建置

FluidUI 不只適合建置小型工具。Firebird 是一套將遊戲從 Windows 或 Intel Mac 移植到 Apple silicon 的工具，並且使用 FluidUI 建置：它的遊戲庫、搜尋、下載和轉換進度全都由 GPU 繪製。

@video{src="/assets/videos/firebird-demo-av1.mp4, /assets/videos/firebird-demo-h264.mp4" poster="/assets/videos/firebird-demo-poster.webp" title="使用 FluidUI 建置的 Firebird 正在尋找遊戲、下載遊戲並將其移植到 Apple silicon" width="1920" height="1268"}

### 從版面配置開始

`wails3 init` 提供多數桌面應用程式常用形式的範本：

@carousel{label="由 wails3 init 建立的版面配置範本"}
@image{light="/assets/blog-images/v3-2-fluid-sidebar-light.webp" dark="/assets/blog-images/v3-2-fluid-sidebar-dark.webp" alt="新的 fluid-sidebar 專案：側邊欄顯示專案名稱以及 Home、Projects 和 Settings，旁邊是 Home 頁面"}

<strong>`fluid-sidebar`。</strong>所選頁面旁有其他頁面的側邊欄。
---
@image{light="/assets/blog-images/v3-2-fluid-tray-light.webp" dark="/assets/blog-images/v3-2-fluid-tray-dark.webp" alt="fluid-tray 面板：顯示專案名稱、已執行時間、Running 和 Notifications 開關，以及 Quit"}

<strong>`fluid-tray`。</strong>由系統匣圖示開啟的小型面板。
---
@image{light="/assets/blog-images/v3-2-fluid-navbar-light.webp" dark="/assets/blog-images/v3-2-fluid-navbar-dark.webp" alt="新的 fluid-navbar 專案：頂端列包含搜尋、Help 和頭像，下方是頁面側邊欄，以及顯示三項數值的 Overview"}

<strong>`fluid-navbar`。</strong>頂端橫跨整個畫面的導覽列，下方是側邊欄與頁面。
---
@image{light="/assets/blog-images/v3-2-fluid-list-detail-light.webp" dark="/assets/blog-images/v3-2-fluid-list-detail-dark.webp" alt="新的 fluid-list-detail 專案：左側是聯絡人清單，右側是所選聯絡人的詳細資料，中間有分隔線"}

<strong>`fluid-list-detail`。</strong>所選項目旁有清單，兩者之間的分隔線可拖曳。
---
@image{light="/assets/blog-images/v3-2-fluid-wizard-light.webp" dark="/assets/blog-images/v3-2-fluid-wizard-dark.webp" alt="新 fluid-wizard 專案的第一個步驟：第 1 步，共 4 步，畫面包含進度列、Welcome 頁面，以及 Back 和 Next 按鈕"}

<strong>`fluid-wizard`。</strong>附有進度列、Back 和 Next 的步驟。
---
@image{light="/assets/blog-images/v3-2-fluid-launcher-light.webp" dark="/assets/blog-images/v3-2-fluid-launcher-dark.webp" alt="fluid-launcher 視窗：搜尋欄位下方是命令清單，另有提示指出按 Ctrl+Shift+Space 可再次開啟"}

<strong>`fluid-launcher`。</strong>可透過全域快速鍵再次開啟的命令啟動器。
@end

### 在手機上執行

同一個應用程式可在 iPhone、iPad 和 Android 上執行。在狹窄螢幕上，展示庫的側邊欄會變成選擇器，每個區段都會填滿寬度。程式碼中沒有任何內容是專為單一平台編寫的。

@image{light="/assets/fluidui/mobile-phone-light.webp" dark="/assets/fluidui/mobile-phone-dark.webp" alt="兩支 Android 手機上的元件展示庫：一支顯示統計資訊方塊儀表板與個人資料卡，另一支顯示圖表區段；兩者上方都有 Wails 標誌與區段選擇器" expand}

## 隆重介紹 Constructor

Constructor 是 FluidUI 的視覺化編輯器，本身也使用 FluidUI 建置。您可以從元件庫配置畫面、將畫面連接至 Go、執行應用程式，並觀察其內部發生的情況。

它會全程跟隨應用程式從開始到完成：

- <strong>設計。</strong>將元件拖曳到畫布上，並在 Inspector 中設定其屬性、樣式和動態效果。畫面是一個純 JSON 檢視檔案，與 Go 程式碼一同存放在專案中。
- <strong>程式碼。</strong>編輯檢視背後的 Go 程式碼，並由 gopls 提供自動完成與問題診斷。
- <strong>測試。</strong>執行應用程式，並沿著一次點擊追蹤它所觸發的動作、屬性變更和控制項。設定中斷點，然後將游標停留在變數上以查看其值。
- <strong>部署。</strong>為 macOS、Windows、Linux、iOS 和 Android 建置、封裝及簽署應用程式。

@carousel{label="Constructor 的各個階段"}
@image{light="/assets/constructor/design-light.webp" dark="/assets/constructor/design-dark.webp" alt="設計：左側是元件庫，中間是包含檢視及其連接項目的畫布，右側是檢查器"}

<strong>設計。</strong>元件庫、畫布和檢查器。
---
@image{light="/assets/constructor/test-light.webp" dark="/assets/constructor/test-dark.webp" alt="測試：執行中應用程式的時間軸，其中選取了一次「儲存」點擊，以及它所觸發的動作、屬性變更和控制項"}

<strong>測試。</strong>執行中應用程式的時間軸。
---
@image{light="/assets/constructor/deploy-light.webp" dark="/assets/constructor/deploy-dark.webp" alt="部署：左側是應用程式的身分資訊與「封裝」所產生的內容，底部是「建置」和「封裝」；右側是從檢視、編譯到各個 Linux 套件的管線"}

**部署。**「封裝」所產生的內容，以及產生這些內容的管線。
@end

第一次開啟時，「開始」畫面會提供六個簡短教學，每個長度為兩到四分鐘，從建立第一個畫面到將它封裝給其他人使用。Constructor 也能將元件交給 AI 代理程式：描述你想要的內容，代理程式就會在你觀看時於 Constructor 中建置它。

```sh
wails3 constructor
```

## 試用看看

FluidUI 和 Constructor 仍屬於**實驗性功能**。它們的 API 和檔案格式可能會在不同版本之間變更，也仍有一些不完善之處；這些問題都如實列在[已知限制](/experimental/fluidui/what-to-expect/)中。這正是我們希望你現在就試用它們的原因。

[安裝 Go 和 `wails3`](/experimental/fluidui/install/)，然後：

```sh
wails3 init -n hello -t fluid-starter
cd hello
wails3 dev
```

將`fluid-starter`換成`fluid-components`，即可取得完整展示集。在 macOS 上需要 Xcode Command Line Tools；在 Windows 上不需要任何其他工具，連 C 編譯器也不需要。建置會像 Web 專案一樣，在 macOS 和 Linux 上使用 cgo；專案也可以改用純 Go 後端，無須容器即可從任何電腦為 macOS 和 Linux 建置。

接下來：

- [快速入門](/experimental/fluidui/first-app/)：建立你的第一個應用程式。
- [使用 Go 和 FluidUI 建立筆記應用程式](/tutorials/05-notes-fluidui/)：逐步建置實際應用程式的教學。
- [Constructor](/experimental/constructor/)：視覺化編輯器。

## v3.2.0的其他更新

- <strong>手機支援不再是實驗性功能。</strong>從此版本起，iOS 和 Android 都是受支援的平台。iOS 應用程式現在使用 UIScene 生命週期，因此可在 iOS 27 上啟動[#6636](https://github.com/wailsapp/wails/pull/6636)，而使用`viewport-fit=cover`的頁面會填滿螢幕[#6738](https://github.com/wailsapp/wails/pull/6738)。請參閱[行動裝置指南](/guides/mobile/)。
- <strong>`wails3 mcp`不再是實驗性功能。</strong>它現在也提供 FluidUI 的工具：代理程式可以建立專案、新增元件並擷取螢幕畫面。請參閱[LLM 控制](/guides/mcp-service/)。
- <strong>`wails3 update`會自行更新。</strong>它會自行取代執行中的 CLI，並保留在你所選的 stable 或 nightly 頻道[#6702](https://github.com/wailsapp/wails/pull/6702)。
- <strong>前端呼叫發生 panic 時，不再導致應用程式當機。</strong>它會改為傳回錯誤[#6716](https://github.com/wailsapp/wails/pull/6716)。

## 此版本的修正與改進

自v3.1.0以來，此版本帶來了**136項修正、25項新功能、六項效能改進，以及兩項安全性強化變更**。部分重點如下：

- <strong>Linux。</strong>對具有選單但未設定點擊動作的系統匣圖示按一下滑鼠左鍵，現在會開啟選單[#6687](https://github.com/wailsapp/wails/pull/6687)；系統匣選單也會在`Menu.Update`時重新整理[#6314](https://github.com/wailsapp/wails/pull/6314)。沒有工作階段匯流排的應用程式現在會繼續執行，而不是結束[#6281](https://github.com/wailsapp/wails/pull/6281)；`wails3 doctor`會偵測並說明 WebKit 沙箱遭封鎖的情況[#6310](https://github.com/wailsapp/wails/pull/6310)；為隱藏的 GTK4 視窗設定的位置，現在會在顯示視窗時套用[#6736](https://github.com/wailsapp/wails/pull/6736)。
- <strong>Windows。</strong>WebView2 可使用 Windows 帳戶登入[#6612](https://github.com/wailsapp/wails/pull/6612)；`app.SetIcon`現在可以正常運作[#6502](https://github.com/wailsapp/wails/pull/6502)；最後一個視窗關閉時會執行關機掛鉤[#6507](https://github.com/wailsapp/wails/pull/6507)；快顯功能表則會在游標下方開啟[#6335](https://github.com/wailsapp/wails/pull/6335)。
- <strong>macOS。</strong>可使用`Mac.TranslucentMaterial`選擇半透明背景的材質[#6648](https://github.com/wailsapp/wails/pull/6648)；Fn/Globe 鍵現在也能傳遞至輸入法，因此按住以聽寫的功能可以正常運作[#6035](https://github.com/wailsapp/wails/pull/6035)。
- <strong>Android。</strong>繫結現在會包含你的服務[#6642](https://github.com/wailsapp/wails/pull/6642)，Go 的使用者設定和資料資料夾也可正常運作。
- <strong>關機。</strong>結束應用程式時會銷毀所有視窗[#6615](https://github.com/wailsapp/wails/pull/6615)；在伺服器模式下，訊號停止伺服器時也會執行關機掛鉤[#6379](https://github.com/wailsapp/wails/pull/6379)。
- **建置資產。**`wails3 update build-assets`會保留你自己的 plist 檔案[#6740](https://github.com/wailsapp/wails/pull/6740)，以及 Windows 資訊清單中的執行層級[#6731](https://github.com/wailsapp/wails/pull/6731)。
- <strong>安全性。</strong>當重新導向離開 HTTPS 時，更新程式會移除認證資訊[#6715](https://github.com/wailsapp/wails/pull/6715)；也已針對安全性警示更新相依套件[#6684](https://github.com/wailsapp/wails/pull/6684)。

[變更記錄](/changelog/)包含所有變更。

## 升級

此版本沒有破壞相容性的 API 變更，但有幾項行為已經改變：

- <strong>iOS 專案需要新的建置資產，才能在 iOS 27上啟動。</strong>執行`wails3 update build-assets`，將場景項目新增至`Info.plist`。
- **iOS Simulator 應用程式現在是`bin/<name>-ios.app`**，因此不再覆寫 macOS 應用程式。請更新所有預期使用`bin/<name>.app`的指令碼。
- **`wails3 generate icons`現在預設寫入`build/darwin/icons.icns`**，而不是`icon.icns`[#6180](https://github.com/wailsapp/wails/pull/6180)。
- **在 Linux 上，對未設定點擊動作的系統匣圖示按一下滑鼠左鍵會開啟其選單**；Backspace 也不再觸發「編輯」選單中的「刪除」項目[#6735](https://github.com/wailsapp/wails/pull/6735)。
- **沒有工作階段匯流排時，單一執行個體應用程式會在未取得鎖定的情況下執行**，因此可以同時執行兩個副本[#6281](https://github.com/wailsapp/wails/pull/6281)。
- **關機掛鉤現在會在先前略過的情況下執行**[#6507](https://github.com/wailsapp/wails/pull/6507)、[#6379](https://github.com/wailsapp/wails/pull/6379)。請確認你的掛鉤在這些情況下執行是安全的。

## 感謝大家

衷心感謝所有為此版本做出貢獻的人：Damon Blais、Grant Martin、DangTAnh、Julian Storer、Aloneangel20、Anguel、Caleb Jasik、catinkayak、Cyril Tovena、GeiserX、gilad-ch、HypherionSA、Ivan Mercedes、John Maguire、lethusang、Melon、Stefan 和 Yuval Meshorer。Damon，在一個版本中提交十個提取要求，真的非常了不起。謝謝你！

也感謝早期測試者，在 FluidUI 尚未成形時就試用它，並告訴我們哪些地方有問題。還要感謝贊助者，是你們讓我們有時間打造這樣的成果。

## 結語

FluidUI 是我們為 Wails 打造過最具企圖心的成果。試用它、用它建構些東西、想辦法弄壞它，然後告訴我們你的想法。歡迎到 [Discord](https://discord.gg/JDdSxwjhGf)、[GitHub Discussions](https://github.com/wailsapp/wails/discussions) 或 [subreddit](https://www.reddit.com/r/wails/) 上和我們打聲招呼。

祝你使用愉快！

&dash;&nbsp;Lea

附註：如果你或你的公司覺得 Wails 很實用，請考慮[贊助本專案](https://github.com/sponsors/leaanthony)。謝謝！
