---
title: "手机和平板电脑"
description: "使用同一个 main.go 在 iOS 和 Android 上运行 FluidUI 应用程序：所需条件、运行和构建方法，以及在手机上可用的功能。"
slug: "experimental/fluidui/mobile"
sourcePath: "experimental/fluidui/mobile.md"
---

同一个`main.go`可在 iPhone、iPad 或 Android 设备上运行。在 iOS 上，窗口使用 Metal 绘制；在 Android 上，则使用 OpenGL ES。你的代码中没有任何内容是特定于某个平台的。通过`app.Window.NewFluidUIWindow`打开的第一个窗口会铺满屏幕，其中的控件既支持触控，也支持鼠标和键盘。为宽窗口设计的布局在手机上可能需要换行：[笔记教程](/tutorials/05-notes-fluidui/)的最后几个步骤展示了具体做法。

@carousel{label="Android 上的组件库"}
@image{light="/assets/fluidui/mobile-phone-light.webp" dark="/assets/fluidui/mobile-phone-dark.webp" alt="两部 Android 手机上的组件库：一部显示由统计信息图块和个人资料卡片组成的仪表板，另一部显示图表部分；两者顶部均有 Wails 徽标和部分选择器" expand}

<strong>手机。</strong>在窄屏幕上，组件库的侧边栏会变成顶部的选择器，每个部分都会占满屏幕宽度。
---
@image{light="/assets/fluidui/mobile-tablet-light.webp" dark="/assets/fluidui/mobile-tablet-dark.webp" alt="Android 平板电脑横屏模式下的组件库：左侧是各部分的侧边栏，旁边是仪表板" expand}

<strong>平板电脑。</strong>平板电脑有足够空间采用与桌面端相同的布局。两者都会跟随系统的浅色或深色设置。
@end

@video{src="/assets/videos/gallery-android-av1.mp4, /assets/videos/gallery-android-h264.mp4" poster="/assets/videos/gallery-android-poster.webp" title="Android 模拟器中的组件库：仪表板可滚动，深色主题已启用，选择器打开图表" width="540" height="1212"}

@note{type="caution" title="新增"}
手机和平板电脑支持比桌面端更新。在 iPhone 上已测试输入和安装，其余功能则在 iOS Simulator 和 Android Emulator 上测试；尚未在 Android 设备上运行过。有关已知无法工作的功能，请参阅[已知限制](/experimental/fluidui/what-to-expect/)。
@end

## 所需条件

| 平台 | 还需要 |
| --- | --- |
| iOS 和 iPadOS | 安装了完整 Xcode（而非仅安装其命令行工具）的 Mac |
| Android | Android SDK，其中包含 platform-tools、一个 SDK 平台（API 36）、build-tools 和 NDK（r29）；供 Gradle 使用的 JDK，例如 OpenJDK 21；以及设置为该 SDK 的`ANDROID_HOME` |

### Android 工具

`wails3 doctor`会列出它能检测到的 iOS SDK 和 Android 工具。要使用命令行工具安装 Android 组件并创建模拟器，请执行以下操作：

```sh
sdkmanager "platform-tools" "platforms;android-36" "build-tools;36.0.0" \
           "ndk;29.0.14206865" "emulator" "system-images;android-36;google_apis;arm64-v8a"
avdmanager create avd --name wails --device pixel_7 \
           --package "system-images;android-36;google_apis;arm64-v8a"
```

在 Intel 或 AMD 计算机上，请为模拟器使用`x86_64`，而不是`arm64-v8a`。

## 运行应用程序

在项目目录中执行：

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

每个命令都会构建、安装并启动应用程序；在 Android 上还会显示其日志。`--device`用于选择特定设备或模拟器，iPhone 或 iPad 必须指定此项；在 Android 上，`--emulator`用于指定要启动的虚拟设备。`wails3 dev`接受相同的`--target`。

在 PC 上运行的 Android Emulator 使用 x86_64 Android；使用`data`或 SQLite 服务存储数据的应用会在其中立即停止，因为它们使用的 SQLite 会执行 x86_64 Android 禁止的系统调用。在上游修复此问题之前，请先在项目中运行`go mod edit -replace modernc.org/libc=github.com/wailsapp/libc@v1.67.6-wails.1`和`go mod tidy`。手机和 arm64 模拟器不受影响。

Android Emulator 必须使用计算机的 GPU 进行渲染。如果模拟器没有可用的 GPU，便会使用 SwiftShader 进行软件渲染；这种模拟器将被拒绝：应用程序打开后会立即关闭，其日志会显示`hardware GPU required`。目前手机上还没有允许软件渲染的设置，因此请使用 GPU 启动模拟器：
`emulator -avd <name> -gpu host`。

## 构建应用程序

```sh
# An .app for the iOS Simulator: bin/<product_name>-ios.app, beside the macOS .app
wails3 build --targets ios/arm64
# An AAB for Google Play: bin/<binary_name>.aab (wails3 run makes the APK it installs)
wails3 build --targets android/arm64
```

`product_name`和`binary_name`是在`wails.yaml`中`project`下的名称。

### 签名和应用商店

设备、App Store 和 Google Play 都需要签名：在`wails.yaml`的`ios`块中，将签名身份和预置描述文件放在`signing`下；在`android`块中，将密钥库放在`signing`下。`wails3 package --targets android/arm64 --formats aab`会生成`.aab`，`wails3 sign --targets android/arm64 --formats aab`会为其签名，以便用于 Google Play。你需要自行负责上传到任一应用商店。

iPhone、iPad 或 App Store 需要`.ipa`；它是为设备而非 Simulator 构建的。请在`wails.yaml`中为其添加描述文件：

```yaml
profiles:
  appstore:
    targets:
      ios/arm64:
        destination: device
        formats: [ipa]
        sign: true
```

完成上述 iOS 签名配置后，`wails3 package --profile appstore`会生成已签名的`bin/<binary_name>.ipa`。这需要使用 Mac。

## 在手机上

### 屏幕和触控

- <strong>屏幕：</strong>第一个 FluidUI 窗口会占据整个屏幕。其内容会保持在安全区域内，避开刘海、状态栏和导航栏，周围空间则使用页面的颜色。
- <strong>触控：</strong>轻触、拖动和滚动的工作方式与其他触摸屏相同。手指抬起时会使字段获得焦点，在字段上拖动则会滚动。

### 文本和键盘

- <strong>文本：</strong>获得焦点的字段会通过平台自身的控件进行编辑，并覆盖在工具包绘制的文本上：插入符、选区及其控制柄、放大镜、编辑菜单以及带建议的键盘均由 iOS 或 Android 提供。字段会保持在键盘上方。用于一次性代码、时间和富文本的字段仍使用工具包自身的编辑功能。
- <strong>键盘、鼠标和触控板：</strong>硬件键盘可操作内容，包括方向键、快捷键及其他所有按键。触控板或鼠标会移动指针，使元素显示悬停状态，并且可以像在桌面端一样滚动。

### 剪贴板和系统设置

- **复制和粘贴**使用系统剪贴板，并保留工具包复制的富格式。与所有应用一样，在应用粘贴由另一个应用复制的内容前，iOS 会征求用户同意。
- **状态栏**会根据页面颜色显示为深色或浅色，除非应用程序设置了其样式。
- <strong>设置：</strong>内容会随浅色和深色模式、文本大小、减少动态效果、增强对比度、语言和地区的变化而调整；在 Android 上，还会跟随24小时制时钟和系统强调色。

### 无障碍功能和文件

- **VoiceOver 和 TalkBack**会按阅读顺序朗读内容，包括文本、字段、按钮、开关、滑块和滚动区域及其状态，并读出其中的通知。
- **拖放的文件**（例如来自 iPad 上的“文件”应用，或 Android 分屏另一侧的文件）会被复制到应用自身的文件夹中，并作为拖放文件提供给内容。

### 生命周期和限制

- <strong>进入和离开：</strong>应用处于后台时不会绘制任何内容，返回前台后会从离开时的状态继续运行。在 Android 上，“返回”与“主屏幕”一样，会将应用置于后台。iOS 应用不会退出。
- 对于窗口大小和位置、标题栏、光标及菜单，**不会发生任何操作**，并且只会显示第一个窗口。FluidUI 窗口内的系统 Web 视图目前也不会显示。
- <strong>iOS 上没有代理服务器：</strong>iOS 应用不提供 `WAILS_FLUIDUI_MCP`，因此代理无法检查或操控该应用。请在桌面端使用相同的 `main.go`。

## 与桌面端共用一个 main.go

在手机上，`runtime.GOOS`是`"ios"`或`"android"`。仅应为 Mac 构建的文件需要使用`//go:build darwin && !ios`，因为`ios`也算作`darwin`；仅应为 Linux 桌面端构建的文件需要使用`//go:build linux && !android`，因为`android`也算作`linux`。

### 对话框和文件夹

保存文件对话框在两个平台上都会返回错误，并且 Android 无法选择文件夹。请改为写入应用自身的存储空间，并提供分享所创建内容的选项。

下一篇：[组件库](/experimental/fluidui/components/)。
