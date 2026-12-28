---
title: "安裝"
description: "在 macOS、Windows 或 Linux 上安裝 Go 與 wails3、啟用 FluidUI，並確認您的電腦可以執行它。"
slug: "experimental/fluidui/install"
sourcePath: "experimental/fluidui/install.md"
---

本頁將協助您備妥電腦環境。完成後，`wails3`便可建立並執行 FluidUI 專案。

## 所需項目

您需要[Go 1.26](https://go.dev/dl/)或更新版本，以及 Git。算繪器與文字塑形器已包含在工具組中，不必另外下載。

您的系統還需要下列項目：

@tabs{sync-key="platform"}
[macOS]
Xcode 命令列工具：

```sh
xcode-select --install
```

[Windows]
不需要其他項目，也不需要 C 編譯器。

[Linux]
C 編譯器、`pkg-config`，以及 GTK 4與 WebKitGTK 6.0開發套件。在 Ubuntu 或 Debian 上：

```sh
sudo apt install build-essential pkg-config libgtk-4-dev libwebkitgtk-6.0-dev
```

在其他發行版上，安裝`wails3`後，`wails3 doctor`會列出這些套件。

FluidUI 視窗需要 GTK 4，因此`wails3`會拒絕在 FluidUI 專案中使用`-tags gtk3`。

@end

如果還想在手機或平板電腦上執行（此為選用功能），請參閱[手機與平板電腦](/experimental/fluidui/mobile/)，瞭解還需要哪些項目。

## 安裝 Go 與 wails3

安裝[Go](https://go.dev/dl/)，開啟新的終端機並檢查安裝結果：

```sh
go version
```

接著安裝`wails3`命令：

```sh
go install github.com/wailsapp/wails/v3/cmd/wails3@latest
```

Go 會將它放入您`GOPATH`中的`bin`資料夾。該資料夾必須位於您的`PATH`中。如果終端機找不到`wails3`，請參閱[檢查 PATH](#-path)。

## 啟用 FluidUI

FluidUI 是實驗性功能，因此在您主動要求前，`wails3`不會提供此功能。使用 FluidUI 範本建立專案，即表示您提出了要求：

```sh
wails3 init -n myapp -t fluid-starter
```

專案的`wails.yaml`會表明這是 FluidUI 專案（`native: true`），因此您不必在該資料夾中設定其他項目。建置出的應用程式在電腦上執行時完全不需要任何設定。

若也要在`wails3 init -l`中看到 FluidUI 範本，請設定`WAILS_EXP_FLUIDUI`：

@tabs{sync-key="platform"}
[macOS]
```sh
export WAILS_EXP_FLUIDUI=1
```

[Windows]
在 PowerShell 中：

```powershell
$env:WAILS_EXP_FLUIDUI = "1"
```

[Linux]
```sh
export WAILS_EXP_FLUIDUI=1
```

@end

`wails3 constructor`與`wails3 mcp`會自行啟用 FluidUI。將變數設為`0`或`false`，會在 FluidUI 專案及`wails3 mcp`中停用 FluidUI。`wails3 constructor`是例外：它一律會啟用 FluidUI。您的 Web 專案不會改變。

FluidUI 專案使用[Wake](/experimental/yaml-builds/)建置，這是一套需要主動選用的建置系統。`wails3`會為這些專案啟用它，因此您不必自行設定`WAILS_EXP_USE_WAKE`。

## 檢查您的設定

安裝`wails3`後，讓它檢查找到的項目：

```sh
wails3 doctor
```

在 FluidUI 專案內執行時，它會將只有 Web 專案才會使用的 npm 標示為不需要。在其他位置執行時，它也會要求 npm。FluidUI 不需要 npm。

## 沒有 GPU 的電腦

FluidUI 使用 GPU 繪圖。在沒有 GPU 的 Windows 或 Linux 虛擬機器中，請在使用的每個終端機內啟用軟體算繪。若未啟用，應用程式會拒絕啟動並說明原因。macOS 沒有軟體算繪器，因此需要 GPU。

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

應用程式拒絕啟動時，Constructor 的 Console 會以按鈕提供相同的切換選項；從桌面啟動已建置的應用程式時，則會在對話方塊中提供此選項。請參閱[建置與封裝](/experimental/fluidui/build/)。

## 檢查 PATH

如果先前已安裝 Wails，請檢查實際執行的是哪個`wails3`。若您的`PATH`中較前面的位置有舊版本，它不認得`constructor`或`edit`，也不會指出問題：它只會顯示說明，然後像一切正常般結束。請將 Go 的`bin`資料夾放在最前面，然後檢查：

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

如果找不到`wails3`，或找到的不是您剛安裝的版本，表示`PATH`那一行尚未套用到此終端機。`which -a wails3`（PowerShell 中為`where.exe wails3`）會依嘗試順序列出每個副本。

## Cgo 與交叉編譯

在您想為其他系統建置之前，可以略過本節。

在 macOS 與 Linux 上，`wails3 build`、`wails3 dev`和 Constructor 會使用 cgo 建置您的專案，就像建置 Web 專案一樣；在 Windows 上則不使用 cgo。直接執行`go build`也可以。為其他系統建置的方式與 Web 專案相同：在 macOS 或 Linux 上使用 Docker 或 Podman；由於容器無法在 Windows 上執行，因此在 Windows 上只能為 Windows 建置。Constructor 的**工具**分頁會指出缺少的項目。

若要在沒有 C 編譯器或開發套件的情況下停用 cgo 進行建置，請在`wails.yaml`中的每個 macOS 與 Linux 目標上設定`CGO_ENABLED: "0"`。手機一律使用 cgo 建置，因此應將此設定放在桌面目標上，而不是套用至整個建置：

```yaml
targets:
  darwin/arm64:
    environment:
      CGO_ENABLED: "0"
  linux/amd64:
    environment:
      CGO_ENABLED: "0"
```

這些目標之後會使用純 Go 後端，因此可從任何其他系統建置並封裝，無須容器，Windows 也包含在內。未設定的目標會繼續使用 cgo。匯入以 cgo 編寫之套件的專案無法用此方式建置。

下一步：[快速入門](/experimental/fluidui/first-app/)。
