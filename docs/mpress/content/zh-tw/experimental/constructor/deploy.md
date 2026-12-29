---
title: "建置、封裝與簽署"
description: "為應用程式命名、選擇 Package 要為各系統產生的項目、進行簽署，並從 Constructor 的 Deploy 階段在 Pipeline 中追蹤建置流程。"
slug: "experimental/constructor/deploy"
sourcePath: "experimental/constructor/deploy.md"
---

**Deploy** 階段會將專案轉換成可交付給他人的成品。左側面板會顯示應用程式的名稱以及要產生的項目。面板底部有 **Build** 和 **Package**，右側的 **Pipeline** 則會在每個步驟執行時追蹤其進度。

@image{light="/assets/constructor/deploy-light.webp" dark="/assets/constructor/deploy-dark.webp" alt="Deploy：左側顯示應用程式識別資訊與 Package 要產生的項目，底部有 Build 和 Package；右側則是 Pipeline，從各個 view、編譯一路到每個 Linux 套件" expand}

## 為應用程式命名

Deploy 面板頂端是應用程式的識別資訊：**Product name**、**Company**、**Application ID**、**Version**，以及 **Details** 下的 **Description**。離開欄位時，每個值都會儲存至 `wails.yaml` 的 `project:` 下。重新命名產品時，標題仍為舊名稱的視窗也會一併重新命名。

所有系統共用同一張圖示：最好是 1024 × 1024 的正方形 PNG 或 JPEG，並儲存為 `build/appicon.png`。按下 **Change…** 可選擇另一張圖片。非正方形的圖片會遭到拒絕；尺寸較小的圖片可以使用，但會顯示警告，指出成像看起來會模糊。

## 建置與封裝

- **Build** 是 `wails3 build`：為這台電腦建置應用程式，但不進行封裝。
- **Package** 是 `wails3 package`：建置應用程式，以及在 **Package makes** 下選取的套件。

Console 會顯示其輸出；完成時，標題會顯示「Built」或「Packaged」，並提供 **Reveal**，以在檔案管理員中顯示結果，以及 **Open built app**，以啟動應用程式。如果發生失敗，標題會顯示原因，失敗的步驟會在 Pipeline 中變成紅色，其後的步驟則會顯示「Blocked」。

## 選擇 Package 要產生的項目

**Package makes** 會列出這台電腦可以產生的項目。應用程式本身一律會建置。每種套件都有一個開關，旁邊的 **>** 可開啟其設定。

@tabs{sync-key="platform"}
[macOS]
- **Disk image**（`.dmg`）：使用者可從其視窗將應用程式拖曳至 Applications。預設開啟。

[Windows]
- **Installer**（`.exe`）：NSIS 安裝程式。預設開啟。內建安裝程式以 Go 建置，因此只有在使用自訂指令碼、defines 或非英文語言時，才需要 NSIS 本身。
- **MSIX**。

[Linux]
- **Debian and Ubuntu**（`.deb`）、**Fedora**（`.rpm`）、**Arch**（`.pkg.tar.zst`）和 **Void**（`.xbps`）：這些套件會要求系統提供 GTK 和 WebKitGTK。
- **AppImage**：會將兩者一併附帶。預設開啟。

@end

您的選擇會儲存在 `wails.yaml` 中，作為每個系統下的 `formats:`。若缺少某套件所需的工具，其開關旁會顯示警告按鈕，例如 **Needs NSIS**。

下方的 **Other targets** 會列出其他系統，並顯示各系統可產生的套件數量。選擇其中一個，即可設定要產生的項目；若這台電腦具備相應能力，也可直接在此為該系統封裝。**Tools** 會說明為其他系統建置所需的工具，例如 Docker 或 Podman。

## 簽署成品

開啟 **Sign**，即可簽署 Package 產生的項目，使其在他人的電腦上開啟時不會出現警告。旁邊的附註會說明簽署達到的程度，例如「Signed and notarised」或「Not signed」。使用 Sign 前必須先設定以下其中一項：

@tabs{sync-key="platform"}
[macOS]
在 macOS 設定的 **Signing** 下設定 **Signing identity** 或 **Certificate file**（`.p12`）。若兩者皆未設定，應用程式只會以 ad hoc 方式簽署，且僅適用於這台 Mac。若具有來自 `xcrun notarytool store-credentials` 的 **Keychain profile**，或具有 App Store Connect API 金鑰及其 ID 和簽發者 ID，Package 也會對其進行公證。

[Windows]
在 Windows 設定的 **Signing** 下設定 **Certificate file**（`.pfx`）或 **Certificate thumbprint**。使用憑證指紋需要 SignTool。除非您另行設定，否則 **Timestamp server** 為 `http://timestamp.digicert.com`。

[Linux]
在 Linux 設定的 **Signing** 下設定 **PGP key file**。AppImage 和 Void 套件都不會被簽署，因此若要簽署其他套件，請關閉這兩項。

@end

Sign 會將名為 `signed` 的設定檔寫入 `wails.yaml`；開啟 Sign 後，Package 即為 `wails3 build signed`。如果 `wails.yaml` 中已有同名但並非由 Sign 寫入的設定檔，請先將其重新命名。

## 各系統的設定

套件旁的 **>**，或 **Other targets** 下的系統，可在 **Targets** 面板中開啟其設定。關閉此面板前，它會取代 Pipeline 和 Console。面板分頁包括 **macOS**、**Windows**、**Linux**、**Defaults** 和 **Tools**。

@tabs{sync-key="platform"}
[macOS]
- **App**：**Minimum macOS**。
- **Disk image**：**Design disk image…** 會開啟磁碟映像檔視窗的設計工具。拖曳圖示以調整位置，並選擇尺寸、背景色彩、漸層或圖片。變更時，設計會儲存至 `build/darwin/dmg.json`。
- 上述的 **Signing** 和 **Notarising**。

[Windows]
- **Installer**：**Install for** 所有使用者或僅執行安裝的人員、**Language**、**Shortcuts**、**Compression**、**Install folder**、**License file**，以及對於具有 web view 的應用程式，在缺少 **WebView2** 時是否進行安裝。自訂的 **Installer script** 會取代內建指令碼。
- **MSIX**：必須與憑證主體相符的 **Publisher**，以及 **Manifest**。
- 上述的 **Signing**。

[Linux]
- **All packages**：以 `Name <email>` 格式填寫的 **Maintainer**。
- 各套件的 **Dependencies**，以及 `.deb` 的 **Section**。
- **AppImage**：其**類別**、**GTK** 3或4、**更新資訊**，以及一個
  **總和檢查碼檔案**。
- 上文的**簽署**。

@end

設定會依序取自專案的`wails.yaml`、您自己的預設值或內建值，其標籤會指出來源。將指標停在設定上，即可為此專案設定該值、還原為預設值，或**儲存為所有專案的預設值**。**預設值**分頁會列出您的預設值；在每個系統上，這些值都儲存在`~/.config/wails/defaults.yaml`中，若已設定`$XDG_CONFIG_HOME`，則儲存在其下。

## 手機與平板電腦

**其他目標**也會列出 iOS 和 Android。選擇其中一個；如果專案尚無法針對該目標建置，**新增 iOS**或**新增 Android**會加入該目標。這只會將目標寫入`wails.yaml`：您的檢視畫面與 Go 程式碼會維持原樣，而 Wake 每次建置時都會在`.wails`下建立手機專案。使用 Taskfile 建置的專案必須先移轉至 Wake。

- **iOS**須在裝有 Xcode 的 Mac 上建置。在 Windows 或 Linux 上，您仍可新增並設定 iOS，然後在 Mac 上建置。**為模擬器建置**會建立供 iOS Simulator 使用的 App，且不需要 Apple 帳號。**封裝 iOS**會建立供裝置或 App Store 使用的`.ipa`，並需要**簽署身分**與**佈建描述檔**。
- **Android**需要 Java、Android SDK 和 Android NDK；**工具**分頁會說明如何安裝各項工具。**封裝 Android**會建立未簽署的套件，因此 Play Console 會拒絕該套件。**封裝並簽署**會建立已簽署的套件，並需要**金鑰儲存區**、**金鑰別名**和**密碼變數**：也就是儲存密碼的環境變數名稱，且必須在啟動 Constructor 前設定。

手機的頁面會列出缺少的所有工具，而每次建置產生的內容會顯示在管線中。[手機與平板電腦](/experimental/fluidui/mobile/)涵蓋所需工具，以及如何在模擬器、仿真器或實體裝置上執行。

## 工具

**工具**分頁會顯示這台電腦上已安裝的項目。Go 是唯一必須安裝的工具；其他工具僅在套件或目標明確要求時才需要，例如 NSIS、Docker 或 Podman、Xcode 或 SignTool。缺少的工具會提供**如何安裝**，其中包含適用於您系統的命令；安裝後，**再次檢查**會重新檢查。

## 管線

**管線**會在「建置」與「封裝」執行前，依據建置系統[Wake](/experimental/wake/)的計畫繪出各步驟：檢視畫面、圖示、編譯、簽署及每種套件。執行期間，每個步驟會亮起，完成後顯示所花時間；若沒有任何變更，則顯示「已是最新狀態」。按一下已完成的步驟可查看其產生的內容；按一下失敗的步驟，可在主控台中查看原因。拖曳即可在管線中移動。使用滑鼠滾輪、雙指撥動或按住 Ctrl 捲動即可縮放。

在 Wake 推出前建立的專案使用 Taskfile 建置。其「部署」階段可以運作，但部分設定會變暗，而「簽署」會顯示「僅限 Wake」。`wails3 migrate`目前尚無法移轉這類專案；若要將專案移轉至 Wake，請使用`wails3 init`建立新專案，再依照[已知限制](/experimental/fluidui/what-to-expect/)中的說明，複製您的`main.go`、`views/`和圖片。

下一步：[設定與教學課程](/experimental/constructor/settings/)。
