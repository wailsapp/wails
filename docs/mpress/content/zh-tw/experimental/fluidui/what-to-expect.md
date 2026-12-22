---
title: "已知限制"
description: "FluidUI 目前尚未支援的功能。"
slug: "experimental/fluidui/what-to-expect"
sourcePath: "experimental/fluidui/what-to-expect.md"
---

FluidUI 是一項實驗，其檔案格式可能會變更。

## 編輯與工具組限制

- **Go 中的清單：**`fluidui.List`與`fluidui.TableOf`的所有資料列高度都相同，等於目前顯示過的最高資料列。
- <strong>混合使用：</strong>Constructor 會將 Go 元素繪製成預留位置，且不會編輯以 Go 建立的 UI。退出後無法復原。
- <strong>自訂繪圖：</strong>元件會組合現有控制項。若要自行繪製，可以使用公開的`Widget`和`Renderer`，但它們目前尚未穩定。
- <strong>新增狀態需要使用 Go：</strong>元件可以使用應用程式已有的屬性，但新增屬性就必須編輯 Go 程式碼並重新建置。

## Linux 桌面環境

- <strong>沒有桌面工作階段的 Linux：</strong>當沒有任何程式能啟動桌面入口網站時（例如透過 SSH 或使用純 X 伺服器），GTK 會等候桌面入口網站約25秒，因此 Constructor 和應用程式每次執行都需要這麼久才能開啟。桌面環境會啟動入口網站，之後它們便能在數秒內開啟。
- <strong>Linux 上的半透明視窗：</strong>只有合成器提供支援時，桌面環境才會模糊半透明視窗後方的內容；我們曾在搭配 GTK 4.24的 KDE Plasma 6.8上看到此效果。在其他環境（例如 GNOME 或 X11 工作階段）中，這類視窗的側邊欄只會套上一層色調，桌面會未經模糊地透出。macOS 會顯示其毛玻璃效果，Windows 11則會顯示 Mica。請參閱[視窗的外觀](/experimental/fluidui/windows/#how-a-window-looks)。
- <strong>GNOME 上的系統匣圖示：</strong>若未安裝 AppIndicator 擴充功能，GNOME 不會顯示系統匣圖示，因此安裝前不會顯示`fluid-tray`範本的圖示。KDE 則會依原樣顯示。
- <strong>Wayland 上的全域快速鍵：</strong>桌面環境可能拒絕能在另一個應用程式取得焦點時使用的快速鍵（例如`app.GlobalShortcut`所註冊的快速鍵），而且只會在應用程式啟動後透過`ErrorHandler`回報。在 KDE 的`wails3 dev`下，該快速鍵會遭到拒絕，並顯示「需要應用程式 ID」。`fluid-launcher`範本會偵測到這種情況，此時按 Esc 會結束應用程式，而不是將其隱藏，以免應用程式隱藏後無法返回。
- <strong>NVIDIA 顯示卡：</strong>使用 NVIDIA 驅動程式時，FluidUI 應用程式會要求 GTK 使用其 OpenGL 算繪器，因為 GTK 的 Vulkan 算繪器會讓大型視窗在 Wayland 上的畫面更新率減半。如果應用程式啟動時已設定`GSK_RENDERER`，則會保留該設定不變，因此`GSK_RENDERER=vulkan`可恢復由 GTK 自行選擇。

## 檢視、手機與平板電腦

- <strong>`dropzone`與`database-form`：</strong>這些項目目前尚無法在檢視中執行，因此元件庫不會提供它們。
- <strong>手機與平板電腦：</strong>目前尚未在 Android 裝置上執行過任何內容；在 iPhone 上則只測試過輸入與安裝：尚未確認安裝於其中的應用程式能否啟動，也尚未在實機上執行過避免輸入欄位被鍵盤遮擋的功能。旋轉 Android 裝置會清除欄位的選取範圍，而在該裝置上復原時每次只會復原一個字母。浮在其他視窗上方的 iPad 視窗會讓狀態列文字維持白色。只會顯示第一個視窗，而且 FluidUI 視窗內的系統 Web View 目前也不會顯示：請參閱[手機與平板電腦](/experimental/fluidui/mobile/)。

## 在 macOS 上簽署

- **簽署：**`wails3 package`會對 macOS 應用程式進行臨時簽署。應用程式可在您自己的 Mac 上執行，但您傳送給其他人後，對方會看到標題為「未開啟」的對話方塊，指出 Apple 無法驗證該應用程式，而且只有**移到垃圾桶**與**完成**兩個選項。接著，「系統設定 > 隱私權與安全性」會列出該應用程式，並提供**仍要打開**按鈕；我們曾看到此按鈕出現，但尚未確認按下後是否會開啟應用程式。真正的解決方案是使用 Developer ID 憑證與公證：將它們放在`wails.yaml`之`darwin`區塊內的`signing`和`notarization`下方，然後執行`wails3 sign`。

## Wayland 上的 GNOME

- <strong>被遮住的視窗會停止繪製。</strong>當視窗完全不可見時，GNOME 會停止要求該視窗產生新畫面，因此如果另一個視窗遮住應用程式視窗，需要畫面的 MCP 自動化工具（例如螢幕擷取）便無法執行。請先移開遮擋。
- <strong>`raise_window`無法將視窗移至最前方。</strong>GNOME 的防止焦點竊取機制會拒絕應用程式本身提出的要求，因此視窗會留在原處。
- <strong>剪貼簿僅供工作階段使用。</strong>在 MCP 自動化下，工具複製或貼上的內容預設會留在工作階段內，不會影響桌面剪貼簿。

## 舊版專案

### Taskfile 與建置檔案

在原生專案改用 Wake 之前建立的專案會包含`Taskfile.yml`與`build/config.yml`，並繼續使用它們建置：建置、封裝、執行與部署頁面仍可正常運作，而且未經要求不會移轉專案。這些檔案不會自行更新，因此若某項工作與本指南描述的行為不同，請將它們與先前的`wails3 init`進行比較。

`wails3 migrate` 僅在設定 `WAILS_EXP_USE_WAKE=1` 時才會出現，目前還無法遷移這類專案：它會將原生 Taskfile 視為已自訂，並告知你保留該檔案。若要手動遷移，請使用 `wails3 init` 建立新專案，接著複製你的 `main.go`、`views/` 和圖片，並填入你的名稱與版本。

下一篇：[背景](/experimental/fluidui/backgrounds/)。
