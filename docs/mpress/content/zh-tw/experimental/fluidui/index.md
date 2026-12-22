---
title: "FluidUI"
description: "使用 Go 建置沒有網頁前端的原生桌面應用程式：只需一個由 GPU 繪製、AI 代理程式也能看見的 Go 檔案。"
slug: "experimental/fluidui"
sourcePath: "experimental/fluidui/index.md"
---

@image{light="/assets/fluidui/dashboard-light.webp" dark="/assets/fluidui/dashboard-dark.webp" alt="由 FluidUI 以深色主題繪製的銷售儀表板：統計資訊方塊、折線圖、環圈圖、長條圖及近期訂單表格" expand}

*由 GPU 繪製的`demo-dashboard`範例。`wails3 init -n dashboard -t demo-dashboard`可建立您自己的範例。*

@note{type="caution" title="實驗性功能"}
FluidUI 是一項須自行選用的實驗性功能。在您[啟用它](#-fluidui)之前，這項功能會維持關閉，而且其 API 和檔案格式可能隨版本而變更。

@end

FluidUI 可讓您使用 Go 建置沒有網頁前端的原生桌面應用程式。整個介面都由您在一個 Go 檔案中手寫，再交由 GPU 繪製；AI 代理程式也能以相同方式操作，並查看自己建立的成果。

<strong>本指南約需15分鐘。</strong>您將安裝工具組、建立應用程式、逐行閱讀程式碼、在單一檔案中編寫筆記應用程式、變更其外觀、讓代理程式查看它，並完成建置。「檢視」是以純文字檔案描述的相同小工具；其視覺化編輯器[Constructor](/experimental/constructor/)則可供選用，並有各自的說明頁面。

## 需求

您需要[Go 1.26](https://go.dev/dl/)或更新版本，以及 Git。Go 會自行下載所需的任何較新工具鏈。算繪器（修補過的 Ebitengine）和文字塑形器都是工具組的一部分，因此不必再安裝或準備其他項目。如果缺少 Go，`wails3`會指出這一點，並告知下載位置。安裝後，請開啟新的終端機並再次執行該命令。

### 系統需求

您的系統還需要下列項目：

@tabs{sync-key="platform"}
[macOS]
Xcode Command Line Tools：

```sh
xcode-select --install
```

[Windows]
不需要其他項目，也不需要 C 編譯器。

[Linux]
C 編譯器、`pkg-config`，以及 GTK 4和 WebKitGTK 6.0開發套件。在 Ubuntu 或 Debian 上：

```sh
sudo apt install build-essential pkg-config libgtk-4-dev libwebkitgtk-6.0-dev
```

`wails3 doctor`會列出您所用發行版需要的套件。

GPU 視窗需要 GTK 4，因此`wails3`會拒絕在這類專案上執行`-tags gtk3`。

@end

在 macOS 和 Linux 上，`wails3 build`、`wails3 dev`及 Constructor 會像建置網頁專案一樣使用 cgo 建置您的專案；在 Windows 上則不使用 cgo。跨系統建置的運作方式也與網頁專案相同：在 macOS 或 Linux 上使用 Docker 或 Podman；在 Windows 上則只能為 Windows 建置，因為容器無法在該處執行。Constructor 的**工具**分頁會指出缺少哪些項目。

一般的`go build`也可以使用。

若要在沒有 C 編譯器或開發套件的情況下停用 cgo 建置，請在`wails.yaml`中，為每個 macOS 和 Linux 目標設定`CGO_ENABLED: "0"`。手機一律使用 cgo 建置，因此應將此設定放在桌面目標上，而不是套用到整個建置：

```yaml
targets:
  darwin/arm64:
    environment:
      CGO_ENABLED: "0"
  linux/amd64:
    environment:
      CGO_ENABLED: "0"
```

這些目標之後會使用純 Go 後端，因此可從包括 Windows 在內的任何其他系統建置及封裝，而不需要容器。未列出的目標會繼續使用 cgo。匯入以 cgo 編寫之套件的專案無法用這種方式建置。

### 手機和平板電腦

若還想在手機或平板電腦上執行（此功能為選用），您需要 Mac 上的 Xcode，或 Android SDK、NDK 及 JDK。請參閱[手機和平板電腦](/experimental/fluidui/mobile/)。

### 檢查您的設定

`wails3 doctor`會顯示找到的項目。在 FluidUI 專案中執行時，它會將只有網頁專案才使用的 npm 標示為不需要，因此不會因缺少 npm 而判定環境尚未就緒。在其他位置執行時，它也會要求 npm。

### 沒有 GPU 的電腦

檢視畫面由 GPU 繪製。在沒有 GPU 的 Windows 或 Linux 虛擬機器中，請在使用的每個終端機內執行此命令，否則應用程式會拒絕啟動並告知原因。macOS 沒有軟體轉譯器，因此需要 GPU。

@tabs{sync-key="platform"}
[Windows]
在 PowerShell 中：

```powershell
$env:WAILS_FLUIDUI_SOFTWARE = "1"
```

[Linux]
```sh
export WAILS_FLUIDUI_SOFTWARE=1
```

@end


當您的應用程式拒絕啟動時，Constructor 的主控台會以按鈕提供相同的切換選項；從桌面啟動已建置的應用程式時，則會在對話方塊中提供此選項。請參閱[建置與封裝](/experimental/fluidui/build/)。

## 啟用 FluidUI

FluidUI 是一項實驗性功能，因此`wails3`會將它維持在關閉狀態，直到您要求啟用為止。請以一般方式安裝`wails3`：

```sh
go install github.com/wailsapp/wails/v3/cmd/wails3@latest
```

從 FluidUI 範本建立專案，即表示您選擇啟用這項功能：

```sh
wails3 init -n myapp -t fluid-starter
```

專案的`wails.yaml`會指出這是 FluidUI 專案（`native: true`），因此在該資料夾中，不必設定其他項目即可使用`wails3 build`、`wails3 dev`、`wails3 edit`和`wails3 constructor`。使用 FluidUI 建置的應用程式可在任何電腦上執行，完全不需要任何設定。

`wails3 constructor`可在任何位置運作，不需要進行任何設定。若要在`wails3 init -l`中查看 FluidUI 範本，請設定`WAILS_EXP_FLUIDUI`。在 Bash 或 Zsh 中：

```sh
export WAILS_EXP_FLUIDUI=1
```

在 Windows 的 PowerShell 中：

```powershell
$env:WAILS_EXP_FLUIDUI = "1"
```

將其設為`0`或`false`會關閉 FluidUI，這同時適用於專案和`wails3 mcp`。
`wails3 constructor`是例外：它一律會開啟 FluidUI。如果沒有 FluidUI 專案，也未進行此設定，現有專案或工作流程都不會有任何變化。

FluidUI 專案使用[Wake](/experimental/yaml-builds/)建置；這是另一個須自行選用的建置系統，而`wails3`會自動為這些專案啟用該系統。您不必自行設定`WAILS_EXP_USE_WAKE`。

### 檢查您的 PATH

如果已安裝 Wails，請檢查實際執行的是哪一個`wails3`。如果`PATH`中較前面的位置有舊版本，它不會辨識`constructor`或`edit`，也不會加以說明：它只會印出說明並結束，彷彿沒有任何問題。請將 Go 的 bin 資料夾放在最前面，然後檢查：

@tabs{sync-key="platform"}
[macOS]
```sh
export PATH="$(go env GOPATH)/bin:$PATH"
wails3 version
```

[Windows]
在 PowerShell 中：

```powershell
$env:Path = "$(go env GOPATH)\bin;$env:Path"
wails3 version
```

[Linux]
```sh
export PATH="$(go env GOPATH)/bin:$PATH"
wails3 version
```

@end

如果找不到`wails3`，或找到的不是您剛安裝的版本，表示`PATH`那一行並未套用到這個終端機。`which -a wails3`（PowerShell 中為`where.exe wails3`）會依嘗試執行的順序列出所有副本。

## 建立應用程式

建立專案：

```sh
wails3 init -n hello -t fluid-starter
cd hello
wails3 dev
```

### 第一次執行

第一次執行時，`wails3 init`會解析 Go 模組，而第一次建置也會編譯工具組，因此需要一兩分鐘。接著會開啟一個視窗，詢問您是誰。輸入名稱後按下**問候**。請讓它繼續執行，以供下一頁使用。

@image{light="/assets/fluidui/starter-light.webp" dark="/assets/fluidui/starter-dark.webp" alt="入門應用程式：詢問您是誰的標題、名稱欄位及「問候」按鈕" expand}

### 專案檔案

您將使用下列檔案：

| 檔案 | 用途 |
| --- | --- |
| `main.go` | 完整的應用程式 |
| `AGENTS.md` | 供處理此專案的 AI 代理程式使用的指示 |
| `wails.yaml`, `build/` | 建置與封裝方式，以及所使用的圖片 |

### 專案選項

專案內含 Git 儲存庫和第一次提交。加入`--no-git`可略過這些項目；加入`--look australis`則可從另一種外觀開始。`wails3 init -l`會列出其他選項。若未指定`-t`，`wails3 init`會建立一般的 Wails 網頁前端，或使用您儲存在 Wails 預設值中的範本。

### 從版面配置開始

這些範本也都屬於`main.go`，每個範本都已配置好一種常見的應用程式架構，可直接填入內容。請用其中一個取代`fluid-starter`，例如`wails3 init -n hello -t fluid-sidebar`：

| 範本 | 用途 |
| --- | --- |
| `fluid-sidebar` | 標準視窗：在系統的毛玻璃背景上顯示頁面側邊欄，旁邊是純色內容區域 |
| `fluid-tray` | 位於系統匣（macOS 上則位於選單列）的應用程式，按一下圖示會開啟小型面板 |
| `fluid-navbar` | 頂端橫跨整個介面的導覽列，下方是頁面側邊欄和所選頁面 |
| `fluid-list-detail` | 清單與所選項目的詳細資料並列，中間有可拖曳的分隔線 |
| `fluid-wizard` | 設定精靈：包含步驟、進度列、「上一步」和「下一步」 |
| `fluid-launcher` | 類似 Spotlight 的無框命令啟動器，可透過全域快速鍵再次叫出 |

每個專案的 README 都會說明各項內容的位置，以及應先修改什麼。

## 指南

請依序閱讀：每一頁都以前一頁為基礎。

1. [快速入門](/experimental/fluidui/first-app/)
2. [編寫筆記應用程式](/experimental/fluidui/notes-app/)
3. [視窗](/experimental/fluidui/windows/)
4. [主題與外觀](/experimental/fluidui/themes/)
5. [螢幕擷取畫面與 AI 代理程式](/experimental/fluidui/agents/)
6. [建置與封裝](/experimental/fluidui/build/)
7. [手機與平板電腦](/experimental/fluidui/mobile/)
8. [命令參考](/experimental/fluidui/reference/)與[元件](/experimental/fluidui/reference/components/)
9. [已知限制](/experimental/fluidui/what-to-expect/)

另有三份比教學更深入的指南：[背景](/experimental/fluidui/backgrounds/)，介紹如何設定各種元素後方的色彩、漸層或影像；[動態效果](/experimental/fluidui/motion/)，介紹如何讓元素動起來；以及[元件展示](/experimental/fluidui/components/)，這是一個包含所有元件的專案。

下一篇：[快速入門](/experimental/fluidui/first-app/)。

## 告訴我們你的發現

FluidUI 是一項實驗，因此我們想知道你的使用情況。請在[GitHub Discussions 的 Experiments 分類](https://github.com/wailsapp/wails/discussions/categories/experiments)中發文，說明你嘗試了什麼、結果如何，以及你使用的平台。附上螢幕擷取畫面會更有幫助。我們尤其想知道本指南在哪裡開始無法正常運作，以及你曾想建置卻無法完成的內容。
