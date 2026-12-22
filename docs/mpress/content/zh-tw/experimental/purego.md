---
title: "無 CGO 建置（purego）"
description: "使用 CGO_ENABLED=0 建置 macOS 與 Linux 應用程式：不需要 C 工具鏈，且無須 Docker 即可進行交叉編譯。"
slug: "experimental/purego"
sourcePath: "experimental/purego.md"
---

@note{type="caution" title="實驗性功能"}
無 CGO 後端必須透過 `purego` 建置標籤（或 `WAILS_PUREGO=1`）選擇啟用，**並非**預設後端。若未啟用，macOS 與 Linux 建置會與以往完全相同，繼續使用 cgo 後端。其行為可能隨版本而變更。

@end

## 功能簡介

在 macOS 與 Linux 上，Wails 通常會透過 cgo 與系統 UI 函式庫通訊（macOS 使用 AppKit 和 WKWebView，Linux 使用 GTK 和 WebKitGTK）。無 CGO 後端使用 [purego](https://github.com/ebitengine/purego)，直接從純 Go 發出相同呼叫，並在執行階段載入系統函式庫。

公開的應用程式 API 保持不變。建置時選擇後端即可，無須修改應用程式程式碼。散布應用程式前，請先在目標系統上測試。

您可以獲得以下優點：

- <strong>Go 編譯不需要 C 工具鏈。</strong>Go 建置不需要 Xcode 命令列工具、`gcc`或 Linux 開發標頭檔。前端建置仍需要其慣用的 JavaScript 工具。
- <strong>無須 Docker 即可進行交叉編譯。</strong>在任何作業系統上使用一般的 `go build` 建置 macOS 或 Linux 二進位檔。

Windows 本來就不使用 cgo 建置，因此不受影響。

## 啟用前須知

請使用均包含這項實驗功能的 CLI 與框架版本。若只更新 CLI，不會將此後端加入應用程式 `go.mod` 中較舊的框架相依性。若要試用開發版本，請在應用程式目錄中執行以下命令：

```sh
go install github.com/wailsapp/wails/v3/cmd/wails3@master
go get github.com/wailsapp/wails/v3@master
```

這兩個命令都會追蹤持續變動的 `master` 分支。若要建立可重現的建置，CLI 與框架請使用同一個經過測試的提交。請依照 [安裝指南](/getting-started/installation/)設定 Go 工具鏈與 CLI。

實驗性的 macOS 與 Linux 後端支援 `amd64` 和 `arm64`。交叉編譯會為指定目標建立可執行檔，但不會在建置機器上執行該檔案。請在目標作業系統與架構上進行測試。

## 使用方式

請選擇下列其中一種方式指定後端。

### 使用 Wails CLI

在使用此版本 CLI 產生的專案中，啟用 `WAILS_PUREGO` 後，`build`、`package`和 `dev` 會使用實驗性後端。在 POSIX shell 中：

```sh
WAILS_PUREGO=1 wails3 dev
WAILS_PUREGO=1 wails3 build
WAILS_PUREGO=1 wails3 package
```

在 PowerShell 中：

```powershell
$env:WAILS_PUREGO = "1"
wails3 build
```

CLI 可辨識 `1`、`true`、`on`和 `yes`，且不區分大小寫並忽略前後空白。空值不會啟用這項實驗功能。

或者，將標籤傳給單次建置或封裝命令：

```sh
wails3 build -tags purego
wails3 package -tags purego
```

設定標籤後，更新過的內建 Taskfile 會使用主機的 Go 工具鏈及 `CGO_ENABLED=0` 進行建置。例如，從 macOS 或 Windows 建置 Linux ARM64 可執行檔：

```sh
wails3 build -tags purego GOOS=linux ARCH=arm64
```

較舊的專案會保留現有的 Taskfile。請將自訂建置工作與更新後的範本比較，或使用一般的 Go，在不修改這些工作的情況下測試後端。此環境變數會在 Wails CLI 命令中選取標籤；一般的 `go build` 則需要明確指定標籤。

### 使用一般的 Go

請先建置前端，確保 `go:embed` 引用的所有資產均已存在，然後編譯應用程式：

```sh
CGO_ENABLED=0 go build -tags purego,production .
```

`CGO_ENABLED=1 go build -tags purego` 也可以使用：後端保持不變，只是程式的其餘部分仍可使用 cgo。

進行交叉建置時，還需設定 `GOOS` 和 `GOARCH`：

```sh
GOOS=darwin GOARCH=arm64 CGO_ENABLED=0 go build -tags purego,production -o myapp .
```

在 Linux 上，請使用 `-tags purego,gtk3,production` 選取 GTK3 技術堆疊。

若要恢復使用預設後端，請移除 `purego` 標籤並取消設定 `WAILS_PUREGO`（在 POSIX shell 中使用 `unset WAILS_PUREGO`，在 PowerShell 中則使用 `Remove-Item Env:WAILS_PUREGO`）。恢復使用 macOS 或 Linux cgo 後端時，也請移除明確的 `CGO_ENABLED=0` 設定。

若使用 `CGO_ENABLED=0` 建置但忘記指定標籤，建置會停止並顯示一則指出修正方式的錯誤：

```
undefined: requires_CGO_ENABLED_1_or_build_tag_purego
```

## 執行階段需求

應用程式啟動時會載入系統函式庫，因此目標機器必須安裝這些函式庫，這與 cgo 建置相同：

| 平台 | 函式庫 | 最低支援版本 |
|---|---|---|
| macOS | AppKit、WebKit（作業系統的一部分） | 與 cgo 後端相同 |
| Linux（預設） | GTK 4、WebKitGTK 6.0 | GTK 4.8、WebKitGTK 2.40（Debian 12） |
| Linux（`gtk3`） | GTK 3、WebKit2GTK 4.1 | GTK 3.24、WebKit2GTK 2.36（Ubuntu 22.04） |

應用程式啟動時會查找比這些最低版本更新的函式，且僅在已安裝的函式庫提供這些函式時才會使用，因此同一個二進位檔可在新舊系統上執行。

應用程式仍使用原生 UI 函式庫，並且可能動態連結 Linux libc 等系統函式庫。`CGO_ENABLED=0` 並不表示可執行檔完全採用靜態連結。若缺少必要的執行階段函式庫，請在目標系統上安裝對應的 GTK/WebKit 技術堆疊；在建置機器上安裝 C 標頭檔無法解決執行階段函式庫缺失的問題。

## 封裝與簽署

此後端免除了編譯階段對 C 工具鏈的需求，但每種套件格式仍有各自的需求。特別是，選取 `purego` 並不會讓現有的 AppImage 部署工具支援跨平台。請參閱 [Linux 封裝](/guides/build/linux/)。

交叉建置的 macOS 應用程式在散布前仍需經過適當的簽署與公證。Windows 安裝程式仍需要相應的安裝程式工具。請參閱 [macOS 封裝](/guides/build/macos/)和 [Windows 封裝](/guides/build/windows/)。對於使用 cgo 的相依性，`CGO_ENABLED=1` 仍需要 C 編譯器，以及目標所需的任何標頭檔或函式庫；選取 Wails 純 Go 後端並不會免除這些相依性的需求。

## 驗證

產生的繫結檢查與 `puregocheck` 會檢查原生符號、選用版本的防護機制及後端涵蓋範圍。Linux 對等性工作流程會使用兩種後端測試 GTK4 和 GTK3，包括資產請求、二進位請求本文及原生分派；也會交叉編譯 Linux ARM64 目標。交叉編譯檢查可確認程式碼能夠建置，而執行階段檢查則會實際使用測試機器上安裝的原生函式庫。

[後端測試指南](https://github.com/wailsapp/wails/blob/master/v3/TESTING.md)說明對等性探測與端對端輸入測試。回報問題時，請區分編譯失敗與執行階段或封裝失敗。

## 已知差異

- <strong>Linux 上的選單快速鍵採用應用程式層級的註冊方式。</strong>請避免將互相衝突的快速鍵指派給不同選單。使用 `SetMenu(nil)` 明確移除視窗的選單後，已移除選單的快速鍵也不會在該視窗中觸發；其他視窗則會保留各自的選單與快速鍵。
- **macOS 的開啟與儲存面板**和使用 cgo 時一樣，會在獨立的系統程序中執行；測試會確認面板能正常開啟並取消。

發現其他問題了嗎？請告訴我們。

## 意見回饋

請在[實驗](https://github.com/wailsapp/wails/discussions/categories/experiments)下的**無 CGO 建置**討論串中告訴我們使用結果，包括您的作業系統及版本、建置方式，以及哪些功能正常或無法運作。對我們而言，附上`wails3 doctor`輸出的失敗案例是最有用的回報。
