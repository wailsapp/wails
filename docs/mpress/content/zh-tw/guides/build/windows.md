---
title: "Windows 封裝"
description: "封裝 Wails 應用程式以便在 Windows 上發佈"
slug: "guides/build/windows"
sourcePath: "guides/build/windows.md"
---

## NSIS 安裝程式

預設封裝格式會建立 NSIS 安裝程式：

```bash
wails3 package GOOS=windows
```

這會執行`wails3 task windows:package`，其作用如下：

1. 建置應用程式
2. 產生 WebView2 啟動載入器
3. 建立 NSIS 安裝程式

輸出：`bin/<AppName>-<arch>-installer.exe`。NSIS 來源指令碼會保留在`build/windows/nsis/`下。

### MSIX 套件

若要透過 Microsoft Store 發佈或使用現代化 Windows 部署：

```bash
wails3 package GOOS=windows FORMAT=msix
```

輸出：`bin/<AppName>-<arch>.msix`

@note{type="note"}
MSIX 需要`makeappx.exe`（Windows SDK）或獨立的 MSIX 工具。Windows Taskfile 將安裝工作公開為`wails3 task install:msix:tools`。

@end

## 安裝程式選項

Wake 專案可在`wails.yaml`中設定安裝程式選項，也可在 Constructor 的部署階段設定：

```yaml
packages:
  nsis:
    install_scope: user        # machine or user
    language: Welsh            # one of NSIS's language files
    license: build/eula.txt    # a .txt or .rtf that has to be accepted
    install_directory: Acme\Notes # under Program Files, or the user's Programs folder
    shortcuts: start_menu      # both, start_menu, desktop or none
    compression: lzma          # zlib, bzip2 or lzma
    webview2: skip             # install or skip
```

## 所有專案的預設值

專案省略的值會取自`~/.config/wails/defaults.yaml`；專案設定的值則優先採用，即使是空值也一樣。此檔案的`targets`區段中，每種格式各有一個區塊，而`linux`則用於所有 Linux 套件共用的設定：

```yaml
targets:
  nsis:
    install_scope: user
    language: Welsh
  dmg:
    window_width: 640
  linux:
    maintainer: Ada <ada@example.com>
```

`wails3 build --plan --json`會顯示每個值的來源：若某個值取自預設值檔案，作業的`origins`會標示該檔案。預設值中的路徑必須是完整路徑。密鑰不會儲存在這裡。簽署密碼會保留在鑰匙圈或環境中。

## 自訂安裝程式

NSIS 設定位於`build/windows/nsis/project.nsi`。編輯此檔案即可自訂：

- 安裝程式使用者介面與品牌識別
- 安裝目錄
- 開始功能表與桌面捷徑
- 檔案關聯
- 授權合約

應用程式中繼資料來自`build/windows/info.json`：

```json
{
  "fixed": {
    "file_version": "1.0.0"
  },
  "info": {
    "0409": {
      "ProductVersion": "1.0.0",
      "CompanyName": "My Company",
      "FileDescription": "My Application",
      "ProductName": "MyApp"
    }
  }
}
```

## 程式碼簽署

簽署可執行檔與安裝程式，以避免出現 SmartScreen 警告：

```bash
# Using the wrapper (auto-detects platform)
wails3 sign GOOS=windows

# Or using tasks directly
wails3 task windows:sign
wails3 task windows:sign:installer
```

在`build/windows/Taskfile.yml`中設定簽署：

```yaml
vars:
  SIGN_CERTIFICATE: "path/to/certificate.pfx"
  # Or use thumbprint for certificates in Windows store
  SIGN_THUMBPRINT: "certificate-thumbprint"
  TIMESTAMP_SERVER: "http://timestamp.digicert.com"
```

安全地儲存憑證密碼：

```bash
wails3 signing
```

如需詳細資訊，請參閱[簽署應用程式](/guides/build/signing/)。

## 為 ARM 建置

```bash
wails3 build GOOS=windows GOARCH=arm64
wails3 package GOOS=windows GOARCH=arm64
```

## 疑難排解

### 找不到 makensis

安裝 NSIS：

```bash
# Windows
winget install NSIS.NSIS

# Or download from https://nsis.sourceforge.io/
```

### SmartScreen 警告

您的可執行檔尚未簽署。請參閱上方的[程式碼簽署](#heading-3)。

### 缺少 WebView2

安裝程式包含 WebView2 啟動載入器，會在需要時下載執行階段。若需要離線安裝，請從 Microsoft 下載 Evergreen Standalone Installer。
