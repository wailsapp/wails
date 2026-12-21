---
title: "CLI 命令概覽"
description: "依用途尋找 Wails CLI 命令：專案、建置、簽署、工具與服務"
slug: "reference/cli"
sourcePath: "reference/cli.md"
---

從這裡開始依用途尋找命令。如需特定命令的旗標與使用範例，請參閱[CLI 旗標與範例](/guides/cli/)。

## 概覽

Wails CLI（`wails3`）是建立、開發、建置、簽署、封裝及檢查 Wails 3應用程式的命令列進入點。大部分建置協調工作會委派給各專案的 Taskfile（位於專案的`build/`下）——許多`wails3`命令只是叫用特定任務的輕量包裝。

若要取得任何命令的最新說明，請執行：

```bash
wails3 --help
wails3 <command> --help
```

## 專案生命週期

| 命令 | 說明 |
| --- | --- |
| `wails3 init` | 從範本建立新專案。旗標：`-n`（專案名稱）、`-t`（範本，預設為`vanilla`）、`-p`（Go 套件名稱，預設為`main`）、`-d`（專案目錄，預設為`.`）、`-q`（安靜模式）、`-l`（列出範本）、`-mod`（Go 模組路徑）、`--git`（Git 儲存庫 URL）、`--skipgomodtidy`、`-s`（略過遠端範本警告）、`--productname`/`--productdescription`/`--productversion`/`--productcompany`/`--productcopyright`/`--productcomments`/`--productidentifier`。 |
| `wails3 dev` | 以開發模式執行應用程式，並啟用前端熱重新載入。旗標：`--config`（預設為`./build/config.yml`）、`--port`（Vite 開發連接埠）、`-s`（啟用 HTTPS）。 |
| `wails3 build` | 建置專案。這是 Taskfile `build`任務的輕量包裝。旗標：`--tags`（以`EXTRA_TAGS=`轉送）、`--obfuscated`（使用 Garble 建置；請參閱[混淆建置](/guides/build/obfuscation/)）、`--garbleargs`（在`build`子命令之前，將額外旗標轉送給`garble`）。 |
| `wails3 package` | 執行平台專屬的`package` Taskfile 任務。 |
| `wails3 task [name]` | 執行任意 Taskfile 任務；未指定名稱時，`--list`會顯示所有已註冊的任務。 |
| `wails3 mcp` | 啟動專案 MCP 伺服器。由代理程式啟動的程序會自動使用 stdio；在互動式終端機中則使用迴路介面的 Streamable HTTP。 |
| `wails3 doctor` | 輸出環境診斷報告。 |
| `wails3 doctor-ng` | `doctor`的新版 TUI 變體。 |
| `wails3 version` | 輸出 CLI 版本。 |
| `wails3 releasenotes` | 輸出近期版本資訊。 |
| `wails3 docs` | 在這台電腦上提供文件，並在瀏覽器中開啟。 |
| `wails3 sponsor` | 開啟贊助頁面。 |

## 產生

`wails3 generate <subcommand>`：

| 子命令 | 說明 |
| --- | --- |
| `generate bindings` | 產生從 Go 到前端的繫結。旗標：`-d`（輸出目錄）、`-models`、`-index`、`-ts`、`-i`（介面）、`-b`（套件組合）、`-names`（輸出`Call.ByName`）、`-noevents`、`-noindex`、`-dry`、`-silent`、`-v`、`-clean`（預設為`true`）、`-f`、`-obfuscated`（產生含有穩定繫結 ID 的`wails_obfuscated.gen.go`，供 Garble 建置使用；請參閱[混淆建置](/guides/build/obfuscation/)）、`-obfuscated-output`（產生檔案的目錄；預設為 main 套件目錄）。接受套件模式（例如`./...`）；若未提供，則改用目前目錄。 |
| `generate icons` | 將來源 PNG 轉換為各平台的圖示格式。旗標：`-input`、`-windowsfilename`、`-macfilename`、`-iconcomposerinput`、`-macassetdir`。 |
| `generate build-assets` | 根據`build/config.yml`產生`build/`目錄內容（Taskfile 片段、NSIS 檔案、`Info.plist`、`.desktop`範本等）。 |
| `generate runtime` | 匯出 CLI 內嵌的正式環境／偵錯 JavaScript 套件組合（以`-d`選取目的地）。 |
| `generate syso` | 產生 Windows `.syso`資源檔（圖示 + 資訊清單 + 版本資訊）。 |
| `generate webview2bootstrapper` | 產生適用於 Windows 的 WebView2 啟動安裝程式。 |
| `generate constants` | 從 Go 事件型別產生 JS 事件名稱常數。 |
| `generate template` | 建立新專案範本的骨架。 |
| `generate .desktop` | 產生 Linux `.desktop`檔案（供 AppImage/DEB/RPM 使用）。 |
| `generate appimage` | 產生 AppImage 建置目錄。 |

## 更新

`wails3 update`會就地更新目前執行中的 CLI。穩定版安裝會維持在穩定版本，預發行版／開發版安裝則會維持在 nightly 頻道。必須具備 Go 工具鏈以及安裝目錄的寫入權限。

| 命令 | 說明 |
| --- | --- |
| `update` | 安裝目前穩定版／nightly 頻道的最新版本。 |
| `update -nightly` | 切換至最新 nightly 版本。 |
| `update -stable` | 切換至最新穩定版本。 |

頻道切換選項彼此互斥。切換頻道可能會安裝較低的版本。如果要求的頻道沒有任何發行版本，命令會回報錯誤。更新程序會跟隨符號連結、保留可執行權限，且只會在成功建置後取代二進位檔。在 Windows 上，取代期間會先將正在執行的映像檔重新命名並移至一旁；備份可能會保留到後續更新能夠移除它為止。

其他更新子命令：

| 子命令 | 說明 |
| --- | --- |
| `update build-assets` | 使用`build/config.yml`重新整理`build/`目錄（會盡可能保留使用者的編輯）。 |
| `update cli` | 自行更新`wails3`二進位檔。 |

## 程式碼簽署與封裝

| 命令 | 說明 |
| --- | --- |
| `wails3 signing` | 互動式精靈，會為其在`build/`中偵測到的平台設定簽署。旗標：`--platform`（可重複指定；預設從建置目錄自動偵測）。 |
| `wails3 entitlements` | macOS 權利設定的互動式精靈。旗標：`--output`（路徑；預設為`build/darwin/entitlements.plist`）。 |
| `wails3 sign [GOOS=…]` | 包裝命令，會針對目前的作業系統（或透過`GOOS`指定的作業系統）執行平台專用的`*:sign` Taskfile 任務。 |
| `wails3 tool sign` | 低階直接簽署進入點。旗標：`--input`、`--output`、`--verbose`、`--certificate`、`--password`、`--thumbprint`、`--timestamp`、`--identity`、`--entitlements`、`--hardened-runtime`、`--notarize`、`--keychain-profile`、`--pgp-key`、`--pgp-password`、`--role`。 |

在此版本中，CLI 剖析器會在頂層公開`signing`和`entitlements`。請查看`wails3 signing --help`和`wails3 entitlements --help`；`wails3 setup signing`不會選取簽署精靈。若要直接管理認證資訊，請使用`xcrun notarytool store-credentials`或`gpg`。

## 工具

`wails3 tool <subcommand>`：

| 子命令 | 說明 |
| --- | --- |
| `tool checkport` | 檢查 TCP 連接埠是否開啟（等待 Vite 時很有用）。 |
| `tool watcher` | 每當受監看檔案變更時執行命令。 |
| `tool cp` | 跨平台複製檔案。 |
| `tool buildinfo` | 輸出二進位檔內嵌的 Go 建置資訊。 |
| `tool package` | 從`build/linux/nfpm`建置 Linux 套件（`deb`、`rpm`、`archlinux`）。 |
| `tool version` | 遞增專案的語意化版本。 |
| `tool lipo` | 將多個 macOS 架構的二進位檔合併為通用二進位檔。 |
| `tool capabilities` | 探測系統是否提供 GTK3/GTK4／WebKit。 |
| `tool sign` | （請參閱[程式碼簽署與封裝](#heading-4)。） |

## 服務

`wails3 service <subcommand>`：

| 子命令 | 說明 |
| --- | --- |
| `service init` | 建立新服務套件的基本架構。 |

## iOS

`wails3 ios <subcommand>`：

| 子命令 | 說明 |
| --- | --- |
| `ios overlay:gen` | 產生 iOS 橋接墊片的 Go overlay。 |
| `ios xcode:gen` | 在輸出目錄中產生 Xcode 專案。 |

## 建置輸出路徑

- 原生二進位檔會輸出至`bin/<APP_NAME>`（在 Windows 上則為`bin/<APP_NAME>.exe`）。不存在`build/bin/`。
- 封裝後的輸出（`.app`、`.dmg`、NSIS 安裝程式、MSIX、DEB/RPM/AppImage）同樣會輸出至`bin/`（或相關 Taskfile 任務所建立的平台專用子目錄下）。

## 共用旗標

| 旗標 | 適用對象 | 說明 |
| --- | --- | --- |
| `-nocolour` | 在`--help`中公開此旗標的命令（例如`init`和`update cli`） | 停用 CLI 輸出中的 ANSI 色彩。並非所有命令都接受此旗標，包括`version`。 |

---

<strong>有問題嗎？</strong>請在[Discord](https://discord.gg/JDdSxwjhGf)中提問，或查看[範例](https://github.com/wailsapp/wails/tree/v3.0.0/v3/examples)。
