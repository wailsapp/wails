---
title: "建置與封裝"
description: "為您的電腦建置並封裝應用程式，以及在沒有 GPU 的機器上執行應用程式。"
slug: "experimental/fluidui/build"
sourcePath: "experimental/fluidui/build.md"
---

執行：

```sh
wails3 build
```

應用程式位於`bin/`。它不需要其他檔案，也不會監看變更。

## 封裝應用程式

若要將應用程式交給他人，請執行：

```sh
wails3 package
```

這會在 macOS 上建立`.app`和`.dmg`，在 Windows 上建立`.exe`和安裝程式，並在 Linux 上建立程式以及`.deb`、`.rpm`、Arch 和 AppImage 套件；這些項目全都位於`bin/`中。`.app`和`.dmg`會採用專案的產品名稱。若此電腦無法建立某種套件，該套件會連同原因一併略過，其餘套件仍會繼續建立。安裝程式以 Go 建立；只有當專案要求使用僅 NSIS 能提供的功能（例如自訂安裝程式指令碼）時，才需要 NSIS。AppImage 只能在 Linux 上建立。

### 選擇套件格式

您的程式碼、檢視、影像和佈景主題都會編譯進應用程式，因此沒有檔案需要選擇。您可以在`wails.yaml`中選擇的是應用程式要封裝成哪些格式：

```yaml
darwin:
  formats: [dmg]
windows:
  formats: [nsis]
linux:
  formats: [deb, rpm, archlinux, appimage]
```

移除某個格式後，`wails3 package`便不會建立該格式。`.app`、`.exe`和程式一律會建立。每部電腦都會讀取自己的清單。

## 手機與平板電腦

同一個專案也能為 iOS 和 Android 建置：`wails3 build --targets ios/arm64`會為 iOS 模擬器建立`bin/<product_name>-ios.app`，而`wails3 build --targets android/arm64`會為 Google Play 建立 AAB。各自需要的項目，以及如何執行和簽署，請參閱[手機與平板電腦](/experimental/fluidui/mobile/)。

## 圖示與建置

`build/appicon.png`是應用程式在所有平台上的圖示：替換它之後，下次執行`wails3 package`便會使用新圖示。最好採用正方形，尺寸為1024 × 1024。磁碟映像檔的視窗會顯示`build/darwin/dmg-background.png`，尺寸為540 × 380；它一開始使用 Wails 的影像，因此在交給任何人之前也請替換它。

### Wake 與建置計畫

原生專案使用 Wails 建置引擎 Wake 進行建置，只需要`wails.yaml`中的`project.native: true`。`wails3 build --plan`會列印建置將執行的動作，但不會實際執行；建置產生的內容會保留在`.wails/`中，而該位置不納入 Git。

## 在沒有 GPU 的機器上

除非有人明確允許，否則建置完成的應用程式會拒絕使用軟體轉譯器。它會立即將原因寫入 stderr（無論 stderr 指向何處），並以狀態碼1結束。`WAILS_FLUIDUI_SOFTWARE=1`可允許它在該次執行中使用軟體轉譯器。

### 軟體轉譯對話方塊

若從檔案管理員啟動，而沒有任何程式能讀取 stderr，它也會顯示對話方塊詢問：**使用軟體轉譯**會再次啟動應用程式，並將此應用程式的選擇記錄在使用者設定資料夾內的`Wails/software-rendering`。刪除該處的檔案後，下次便會再次詢問。此選擇只允許應用程式接受軟體裝置。如果電腦有 GPU，仍會使用 GPU。當 stderr 是終端機、管線或檔案，已設定`CI`或`SSH_CONNECTION`，或沒有顯示器時，不會出現對話方塊；SIGTERM 或 SIGINT 會結束正在等待的應用程式。在 Windows 上，從 PowerShell 執行的已建置應用程式會在提示字元出現後才列印原因，而且 PowerShell 不會取得其結束狀態。macOS 沒有可供使用的軟體轉譯器。

下一篇：[手機與平板電腦](/experimental/fluidui/mobile/)。
