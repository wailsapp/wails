---
title: "建置、封裝與簽署"
description: "為應用程式命名、選擇 Package 要為各系統產生的項目、進行簽署，並在 Constructor 的 Deploy 階段透過 Pipeline 追蹤建置流程。"
slug: "experimental/constructor/deploy"
sourcePath: "experimental/constructor/deploy.md"
---

**Deploy** 階段會將專案轉換成可交付給他人的成品。左側面板會顯示應用程式的名稱及要產生的項目。底部有 **Build** 和 **Package**，中間的 **Pipeline** 則會在每個步驟執行時追蹤其進度。

@image{light="/assets/constructor/deploy-light.webp" dark="/assets/constructor/deploy-dark.webp" alt="Deploy：左側顯示應用程式識別資訊及 Package 產生的項目，底部有 Build 和 Package；右側則是 Pipeline，顯示從各個檢視、編譯到每個 Linux 套件的流程" expand}

## 命名

Deploy 面板頂端是應用程式的識別資訊：**Product name**、**Company**、**Application ID**、**Version**，以及 **Details** 下的 **Description**。離開欄位時，每個值都會儲存至 `wails.yaml` 的 `project:` 下。重新命名產品時，標題仍為舊名稱的視窗也會一併重新命名。

所有系統共用同一個圖示：最好使用尺寸為 1024 × 1024 的正方形 PNG 或 JPEG，並儲存為 `build/appicon.png`。按下 **Change…** 可選擇其他圖片。非正方形圖片會遭拒絕；尺寸過小的圖片可接受，但會顯示成像模糊的警告。

## 建置與封裝

- **Build** 是 `wails3 build`：為這部電腦建置應用程式，但不進行封裝。
- **Package** 是 `wails3 package`：建置應用程式，以及在 **Package makes** 下選取的套件。

Console 會顯示其輸出，完成時標題會顯示「Built」或「Packaged」，並提供 **Reveal** 以在檔案管理員中顯示結果，以及 **Open built app** 以啟動應用程式。若發生失敗，標題會說明原因，失敗的步驟在 Pipeline 中會變成紅色，後續步驟則會顯示「Blocked」。

## 選擇 Package 產生的項目

**Package makes** 會列出這部電腦可產生的項目。應用程式本身一律會建置。每個套件都有一個開關，旁邊的 **>** 可開啟其設定。

@tabs{sync-key="platform"}
[macOS]
- **Disk image**（`.dmg`）：使用者可從其視窗將應用程式拖入 Applications。預設開啟。

[Windows]
- **Installer**（`.exe`）：NSIS 安裝程式。預設開啟。內建安裝程式以 Go 建置，因此只有使用自訂指令碼、定義或英文以外的語言時，才需要安裝 NSIS 本身。
- **MSIX**。

[Linux]
- **Debian and Ubuntu**（`.deb`）、**Fedora**（`.rpm`）、**Arch**（`.pkg.tar.zst`）和 **Void**（`.xbps`），這些套件會向系統要求 GTK 和 WebKitGTK。
- **AppImage**，會自行隨附這些元件。預設開啟。

@end

您的選擇會儲存在`wails.yaml`中，並列於各系統下的`formats:`。若套件所需的工具不存在，其開關旁會顯示警告按鈕，例如**需要 NSIS**。

下方的 **Other targets** 會列出其他系統，以及各系統可產生的套件數量。當這部電腦具備相應能力時，選擇一個系統即可設定其產生項目，並從這裡為該系統封裝。**Tools** 會說明為其他系統建置所需的工具，例如 Docker 或 Podman。

## 簽署

開啟 **Sign** 可簽署 Package 產生的項目，讓它們在其他人的電腦上開啟時不會出現警告。旁邊的附註會說明簽署達到的程度，例如「Signed and notarised」或「Not signed」。簽署前必須先設定下列項目：

@tabs{sync-key="platform"}
[macOS]
在 macOS 設定的**簽署**下設定**簽署身分**。若未設定，應用程式會以臨時方式簽署，且僅適用於這台 Mac。若使用來自`xcrun notarytool store-credentials`的**鑰匙圈描述檔**，或使用 App Store Connect API 金鑰及其 ID 和簽發者 ID，Package 也會為應用程式進行公證。

[Windows]
在 Windows 設定的 **Signing** 下設定 **Certificate file**（`.pfx`）或 **Certificate thumbprint**。使用憑證指紋需要 SignTool。除非另行設定，**Timestamp server** 為 `http://timestamp.digicert.com`。

[Linux]
在 Linux 設定的 **Signing** 下設定 **PGP key file**。AppImage 和 Void 套件都不會被簽署，因此若要簽署其他套件，請關閉這兩項。

@end

Sign 會將名為 `signed` 的設定檔寫入 `wails.yaml`；開啟 Sign 後，Package 為 `wails3 build signed`。若 `wails.yaml` 中已有同名但並非由 Sign 寫入的設定檔，請先將其重新命名。

## 各系統的設定

套件旁的 **>**，或 **Other targets** 下的系統，會在 **Targets** 面板中開啟其設定。關閉此面板之前，它會取代 Pipeline 和 Console。面板分頁包括 **macOS**、**Windows**、**Linux**、**Defaults** 和 **Tools**。

@tabs{sync-key="platform"}
[macOS]
- **App**：**Minimum macOS**。
- **Disk image**：**Design disk image…** 會開啟其視窗設計工具。拖曳圖示以調整位置，並選擇尺寸、背景色彩、漸層或圖片。你每次變更時，設計都會儲存至 `build/darwin/dmg.json`。
- 上述的 **Signing** 和 **Notarising**。

[Windows]
- **Installer**：**Install for** 所有使用者或僅安裝者本人、**Language**、**Shortcuts**、**Compression**、**Install folder**、**License file**，以及對於包含 Web 檢視的應用程式，是否要在缺少 **WebView2** 時加以安裝。你自己的 **Installer script** 會取代內建指令碼。
- **MSIX**：必須與憑證主體相符的 **Publisher**，以及 **Manifest**。
- 上述的 **Signing**。

[Linux]
- **All packages**：以 `Name <email>` 表示的 **Maintainer**。
- 每個套件的 **Dependencies**，以及 `.deb` 的 **Section**。
- **AppImage**：其**類別**、**GTK** 3或4、**更新資訊**，以及一個
  **總和檢查碼檔案**。
- 上文的**簽署**。

@end

設定值取自專案的`wails.yaml`；若未設定，則取自您的預設值；再無則使用內建值。其標籤會指出來源。將指標停在設定上，即可為此專案設定該值、恢復為預設值，或**儲存為所有專案的預設值**。**預設值**分頁會列出您的預設值；這些值在所有系統上都儲存於`~/.config/wails/defaults.yaml`，若已設定`$XDG_CONFIG_HOME`，則儲存於其下。

## 工具

**工具**分頁會顯示這台電腦上已安裝的工具。Go 是唯一必須安裝的工具；其餘工具只在套件或目標明確要求時才需要，例如 NSIS、Docker 或 Podman、Xcode 或 SignTool。缺少的工具會提供**安裝方式**及適用於您系統的命令；安裝完成後，**再次檢查**會重新檢查。

## 管線

**管線**會在建置與封裝步驟執行前，根據建置系統[Wake](/experimental/wake/)的計畫繪出這些步驟：檢視畫面、圖示、編譯、簽署及各個套件。執行時，每個步驟會亮起，接著顯示所耗時間；若沒有任何變更，則顯示「已是最新狀態」。按一下已完成的步驟可查看其產出；若步驟失敗，按一下即可在主控台中查看原因。拖曳即可在管線中移動。使用滑鼠滾輪、雙指撥動縮放手勢或按住 Ctrl 滾動即可縮放。

在 Wake 推出前建立的專案會使用 Taskfile 建置。其 Deploy 階段可以運作，但部分設定會呈灰色，而 Sign 會顯示「僅限 Wake」。`wails3 migrate`目前尚無法移轉這類專案；若要將其移至 Wake，請使用`wails3 init`建立新專案，再依照[已知限制](/experimental/fluidui/what-to-expect/)中的說明，複製您的`main.go`、`views/`和圖片。

下一步：[設定與教學課程](/experimental/constructor/settings/)。
