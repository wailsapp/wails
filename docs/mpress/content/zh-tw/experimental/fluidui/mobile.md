---
title: "手機與平板電腦"
description: "使用同一個 main.go 在 iOS 和 Android 上執行 FluidUI 應用程式：所需項目、執行與建置方式，以及手機上支援的功能。"
slug: "experimental/fluidui/mobile"
sourcePath: "experimental/fluidui/mobile.md"
---

同一個`main.go`可在 iPhone、iPad 或 Android 裝置上執行。在 iOS 上，視窗使用 Metal 繪製；在 Android 上則使用 OpenGL ES。您的程式碼中沒有任何內容是針對單一平台編寫的。您使用`app.Window.NewFluidUIWindow`開啟的第一個視窗會填滿螢幕，而小工具除了滑鼠和鍵盤外，也接受觸控操作。為寬視窗設計的版面配置在手機上可能需要換行：[筆記教學](/tutorials/05-notes-fluidui/)的最後幾個步驟示範了做法。

@carousel{label="Android 上的元件展示庫"}
@image{light="/assets/fluidui/mobile-phone-light.webp" dark="/assets/fluidui/mobile-phone-dark.webp" alt="兩部 Android 手機上的元件展示庫：一部顯示包含統計資訊方塊和個人資料卡片的儀表板，另一部顯示圖表區段；兩者上方都有 Wails 標誌和區段選擇器" expand}

<strong>手機。</strong>在窄螢幕上，展示庫的側邊欄會變成頂端的選擇器，每個區段都會填滿寬度。
---
@image{light="/assets/fluidui/mobile-tablet-light.webp" dark="/assets/fluidui/mobile-tablet-dark.webp" alt="橫向 Android 平板電腦上的元件展示庫：左側是區段側邊欄，旁邊是儀表板" expand}

<strong>平板電腦。</strong>平板電腦有足夠空間採用與桌面版相同的版面配置。兩者都會配合系統的淺色或深色設定。
@end

@video{src="/assets/videos/gallery-android-av1.mp4, /assets/videos/gallery-android-h264.mp4" poster="/assets/videos/gallery-android-poster.webp" title="Android 模擬器中的元件展示區：儀表板可捲動、已開啟深色主題，且選擇器會開啟圖表" width="540" height="1212"}

@note{type="caution" title="新功能"}
手機和平板電腦支援比桌面版更新。已在 iPhone 上測試輸入和安裝，其餘功能則在 iOS Simulator 和 Android Emulator 上測試；目前尚未在實體 Android 裝置上執行。請參閱[已知限制](/experimental/fluidui/what-to-expect/)，瞭解目前已知無法運作的功能。
@end

## 所需項目

| 平台 | 其他需求 |
| --- | --- |
| iOS 和 iPadOS | 安裝完整 Xcode 的 Mac，不能只安裝其命令列工具 |
| Android | Android SDK，包含 platform-tools、一個 SDK 平台（API 36）、build-tools 和 NDK（r29）；供 Gradle 使用的 JDK，例如 OpenJDK 21；以及設為 SDK 路徑的`ANDROID_HOME` |

### Android 工具

`wails3 doctor`會列出它能找到的 iOS SDK 和 Android 工具。若要使用命令列工具安裝 Android 元件並建立模擬器：

```sh
sdkmanager "platform-tools" "platforms;android-36" "build-tools;36.0.0" \
           "ndk;29.0.14206865" "emulator" "system-images;android-36;google_apis;arm64-v8a"
avdmanager create avd --name wails --device pixel_7 \
           --package "system-images;android-36;google_apis;arm64-v8a"
```

在 Intel 或 AMD 電腦上，請對模擬器使用`x86_64`，取代`arm64-v8a`。

## 執行應用程式

從您的專案執行：

```sh
# The iOS Simulator
wails3 run --target ios/arm64
# A connected iPhone or iPad, by its identifier
wails3 run --target ios/arm64 --destination device --device <udid>
# A connected Android device, or the Android Emulator on a Mac with Apple silicon
wails3 run --target android/arm64
# The Android Emulator on a Linux or Windows PC, or an Intel Mac
wails3 run --target android/amd64
```

每個命令都會建置、安裝並啟動應用程式；在 Android 上還會顯示其記錄。`--device`會選擇特定裝置或模擬器，iPhone 或 iPad 必須指定此項；在 Android 上，`--emulator`會指定要啟動的虛擬裝置。`wails3 dev`接受相同的`--target`。

在 PC 上執行的 Android Emulator 使用 x86_64 Android；使用 `data` 或 SQLite 服務儲存資料的應用程式會在其中立即停止，因為它們所使用的 SQLite 會執行 x86_64 Android 禁止的系統呼叫。在上游修正此問題之前，請先在專案中執行 `go mod edit -replace modernc.org/libc=github.com/wailsapp/libc@v1.67.6-wails.1` 和 `go mod tidy`。手機和 arm64 模擬器不受影響。

Android 模擬器必須使用電腦的 GPU 進行繪製。如果模擬器沒有可用的 GPU，就會改用 SwiftShader 以軟體方式繪製；這種情況會遭到拒絕：應用程式會在開啟後立即關閉，且日誌會顯示 `hardware GPU required`。目前在手機上還沒有允許軟體繪製的設定，因此請以 GPU 啟動模擬器：
`emulator -avd <name> -gpu host`。

## 建置應用程式

```sh
# An .app for the iOS Simulator: bin/<product_name>-ios.app, beside the macOS .app
wails3 build --targets ios/arm64
# An AAB for Google Play: bin/<binary_name>.aab (wails3 run makes the APK it installs)
wails3 build --targets android/arm64
```

`product_name`和`binary_name`是`wails.yaml`中`project`底下的名稱。

### 簽署與應用程式商店

裝置、App Store 和 Google Play 都需要簽署：請在`wails.yaml`的`ios`區塊中，於`signing`底下放入簽署身分和佈建描述檔；並在`android`區塊中，於`signing`底下放入金鑰庫。`wails3 package --targets android/arm64 --formats aab`會建立`.aab`，`wails3 sign --targets android/arm64 --formats aab`則會為其簽署以供 Google Play 使用。您需自行負責上傳至任一應用程式商店。

iPhone、iPad 或 App Store 需要為實體裝置（而非 Simulator）建置的`.ipa`。請將其描述檔新增至`wails.yaml`：

```yaml
profiles:
  appstore:
    targets:
      ios/arm64:
        destination: device
        formats: [ipa]
        sign: true
```

完成上述 iOS 簽署設定後，`wails3 package --profile appstore`會建立已簽署的`bin/<binary_name>.ipa`。這需要使用 Mac。

## 在手機上

### 螢幕與觸控

- <strong>螢幕：</strong>第一個 FluidUI 視窗會占滿整個螢幕。其內容會保持在安全區域內，避開瀏海、狀態列和導覽列；周圍空間則採用頁面的色彩。
- <strong>觸控：</strong>點按、拖曳和捲動的運作方式與任何觸控螢幕相同。手指從欄位抬起時，該欄位會取得焦點；在欄位上拖曳則會捲動。

### 文字與鍵盤

- <strong>文字：</strong>取得焦點的欄位會使用平台本身的控制項進行編輯，並覆蓋在工具組繪製的文字上：插入點、選取範圍及其控點、放大鏡、編輯選單，以及含建議功能的鍵盤，均由 iOS 或 Android 提供。欄位會保持在鍵盤上方。一次性驗證碼、時間和富文字欄位則保留工具組本身的編輯功能。
- <strong>鍵盤、滑鼠和觸控板：</strong>硬體鍵盤可操作內容，包括方向鍵、快速鍵及所有其他按鍵。觸控板或滑鼠會移動指標，因此項目會顯示其游標暫留狀態，捲動方式也與桌面環境相同。

### 剪貼簿與系統設定

- **複製與貼上**會使用系統剪貼簿，並保留工具組複製的富格式。如同對待所有應用程式一樣，當應用程式要貼上另一個應用程式所複製的內容時，iOS 會先詢問使用者。
- **狀態列**會依頁面色彩採用深色或淺色，除非應用程式自行設定其樣式。
- <strong>設定：</strong>內容會隨淺色與深色模式、文字大小、減少動態效果、提高對比度、語言和地區等設定的變更而調整；在 Android 上，也會配合24小時制時鐘和系統強調色。

### 輔助使用與檔案

- **VoiceOver 和 TalkBack**會依閱讀順序朗讀內容，包括文字、欄位、按鈕、切換開關、滑桿和捲動區域及其狀態，並讀出內容發出的公告。
- **拖放的檔案**（例如從 iPad 上的「檔案」或 Android 分割畫面的另一側拖入）會複製到應用程式自己的資料夾，並以拖放檔案的形式提供給內容。

### 生命週期與限制

- <strong>進入與離開：</strong>應用程式位於背景時不會繪製任何內容；返回前景後，會從原本的狀態繼續執行。在 Android 上，「返回」與「主畫面」一樣會將應用程式送到背景。iOS 應用程式不會結束。
- **不會有任何作用**的項目包括視窗大小與位置、標題列、游標和選單，而且只會顯示第一個視窗。FluidUI 視窗內的系統 WebView 目前也不會顯示。
- <strong>iOS 上沒有代理伺服器：</strong>iOS 應用程式不會提供`WAILS_FLUIDUI_MCP`，因此代理無法檢查或操控該應用程式。請在桌面平台上搭配相同的`main.go`使用。

## 與桌面版共用同一個 main.go

在手機上，`runtime.GOOS`是`"ios"`或`"android"`。只應為 Mac 建置的檔案需要`//go:build darwin && !ios`，因為`ios`也算作`darwin`；只應為 Linux 桌面環境建置的檔案則需要`//go:build linux && !android`，因為`android`也算作`linux`。

### 對話方塊與資料夾

儲存檔案對話方塊在兩個平台上都會傳回錯誤，而且 Android 無法選擇資料夾。請改為寫入應用程式自己的儲存空間，並提供分享所建立內容的選項。

下一步：[元件庫](/experimental/fluidui/components/)。
