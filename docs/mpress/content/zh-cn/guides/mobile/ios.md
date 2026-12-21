---
title: "iOS"
description: "在 iOS 上构建和运行 Wails 应用——包括环境设置、模拟器、设备构建、配置和原生功能"
slug: "guides/mobile/ios"
sourcePath: "guides/mobile/ios.md"
---

@note{type="caution" title="实验性功能"}
iOS 支持仍处于实验阶段，未来版本中可能会发生变化。

@end

@note{type="tip"}
刚开始使用 Wails 进行移动端开发？请先阅读[你的第一个移动应用 →](/guides/mobile/first-mobile-app/)，按照分步指南完成操作，然后返回此处查阅完整参考。

@end

Wails v3应用在 iOS 上以完全原生的应用形式运行——最棒的是，它们与桌面版本的工作方式*完全*相同。同一个 Go 后端、同一个前端、同一套`@wailsio/runtime`：服务绑定、事件、对话框和剪贴板的行为全都一致，**完全无需**针对移动端重新接线。无需单独维护移动端代码库，无需移植层，也无需学习特殊 API——现有 Wails 应用可直接在 iOS 上运行。移植过程真正无缝：保持应用原样迁移并发布即可。

同一份`main.go`可同时为桌面端和 iOS 构建；iOS 专属设置通过`application.Options.IOS`进行配置。

## 要求

- macOS，并已安装**完整的 Xcode**（仅安装命令行工具还不够）——`wails3 doctor`会显示其能够找到的 iOS SDK
- Go 1.26+ 和 npm

## 模拟器

在项目目录中运行：

```bash
wails3 task ios:run
```

这会构建应用；如果尚无模拟器正在运行，则会启动一个模拟器，然后在其中启动应用。

实用的配套命令：

```bash
wails3 task ios:logs:dev    # stream the app's logs from the simulator
wails3 task ios:xcode       # open the generated Xcode project
```

在调试构建中，可以通过 Safari 的“开发”菜单检查 WebView。

## 打包

```bash
wails3 task ios:package             # production bin/<name>-ios.app for the simulator
wails3 task ios:deploy-simulator    # install + launch it
```

这些是经过优化并移除了调试信息的生产构建。

## 设备构建

```bash
wails3 task ios:package IOS_PLATFORM=device \
    CODESIGN_IDENTITY="Apple Development: You (TEAMID)" \
    PROVISIONING_PROFILE=path/to/profile.mobileprovision

wails3 task ios:deploy-device [DEVICE_ID=<udid>]     # install + launch on a device
wails3 task ios:package:ipa IOS_PLATFORM=device ...  # distribution .ipa
```

`IOS_PLATFORM=device`会为物理设备构建。权限声明来自`build/ios/entitlements.plist`，且仅适用于设备构建——请添加应用所需的功能键。

@note{type="tip"}
如需自动管理签名、预置描述文件和 App Store 归档，请使用`wails3 task ios:xcode`打开生成的 Xcode 项目，然后改为从 Xcode 构建。

@end

## 配置

`build/config.yml`:

```yaml
ios:
  bundleID: com.example.myapp
  displayName: My App
  version: 1.0.0
  minIOSVersion: "15.0"
```

启动选项（`application.Options.IOS`）包括`DisableScroll`、`DisableBounce`、`DisableScrollIndicators`、`DisableInputAccessoryView`、`EnableBackForwardNavigationGestures`、`DisableLinkPreview`、`EnableInlineMediaPlayback`、`EnableAutoplayWithoutUserAction`、`DisableInspectable`、`UserAgent`、`ApplicationNameForUserAgent`、`BackgroundColour`，以及通过`EnableNativeTabs`和`NativeTabsItems`配置的原生底部标签页。

## 原生功能

iOS 专属功能可通过`application.IOS`使用。请在`//go:build ios`文件内从 Go 调用这些功能，以使共享代码与平台无关。Android 通过`application.Android`提供同一组功能。

一次性操作会立即返回：

```go
//go:build ios

application.IOS.Haptic("impact-medium") // impact-light|impact-medium|impact-heavy|success|warning|error|selection
application.IOS.Share(`{"text":"Hi","url":"https://wails.io"}`)
application.IOS.SetKeepAwake(true)
application.IOS.PostNotification(`{"title":"Done","body":"Build finished","delay":2}`)
application.IOS.SecureSet("token", "abc") // stored securely
```

查询辅助函数以 JSON 形式返回结果，包括`SafeAreaJSON()`、`AppInfoJSON()`、`PowerJSON()`、`NetworkJSON()`、`StorageJSON()`、`GetOrientation()`和`GetBrightness()`。`StoragePath()`返回应用的 Application Support 目录绝对路径，该目录非常适合存放数据库和其他持久化文件（相当于 iOS 中的 Android `getFilesDir()`）。首次访问时会创建该目录；如果无法创建，`StoragePath()`会返回空字符串，因此使用前请检查是否为`""`。

### 事件

凡是稍后才会完成的操作——例如权限提示、传感器数据流或相机拍摄——都会通过**事件**传递结果，而不是使用返回值；你可以在 Go 或前端中监听这些事件。与 Android 共享的功能以`common:`为名称前缀，仅限 iOS 的功能以`ios:`为名称前缀。

```go
// Go
app.Event.On("common:location", func(e *application.CustomEvent) {
    // e.Data -> {"lat":..,"lng":..,"accuracy":..} or {"error":..}
})
```

```js
// frontend
import { Events } from "@wailsio/runtime";
Events.On("common:notification", (e) => { /* {ok, scheduled, presented, tapped, error} */ });
```

| 事件 | 触发操作 | 载荷 |
| --- | --- | --- |
| `common:biometric` | `BiometricAuthenticate(reason)` | `{ok, error}` |
| `common:location` | `GetLocation()` | `{lat, lng, accuracy}` / `{error}` |
| `common:motion` | `SetMotion(true)` | `{x, y, z}` |
| `common:proximity` | `SetProximity(true)` | `{near}` |
| `common:keyboard` | `SetKeyboardWatch(true)` | `{visible, height}` |
| `common:torch` | `SetTorch(bool)` | `{on, available}` |
| `common:notification` | `PostNotification(json)` | `{ok, scheduled, presented, tapped, error}` |
| `common:capture` | `CapturePhoto()` / `CaptureVideo()` | `{type, path, size, thumb}` |
| `common:screenCapture` | `SetScreenProtect(true)` | `{screenshot, recording}` |
| `ios:backgroundTask` | `BeginBackgroundTask(seconds)` | `{message, granted}` |

`v3/examples/mobile`下的综合示例端到端接入了上述所有功能。

## WebView 控制

还可以在运行时从 Go 更改一些 WebView 行为：

```go
application.IOS.SetScrollEnabled(false)
application.IOS.SetBounceEnabled(false)
application.IOS.SetScrollIndicatorsEnabled(false)
application.IOS.SetBackForwardGesturesEnabled(true)
application.IOS.SetLinkPreviewEnabled(false)
application.IOS.SetInspectableEnabled(true)
application.IOS.SetCustomUserAgent("MyApp/1.0")
```

捆绑的`@wailsio/runtime`还公开了一个小型的 iOS **前端**命名空间：

```js
import { IOS } from "@wailsio/runtime";
await IOS.Haptics.Impact("medium"); // light|medium|heavy|soft|rigid
const info = await IOS.Device.Info();
```

原生底部标签页的选择会以`nativeTabSelected`事件的形式到达`window`。

## 支持状态

| 功能领域 | 状态 |
| --- | --- |
| 前端渲染和资源 | ✅ |
| 服务绑定、事件（双向） | ✅ |
| 消息对话框 | ✅ |
| 打开文件 / 多个文件 / 目录对话框 | ✅ 作为沙盒副本导入 |
| 保存文件对话框 | ❌ 请改为写入应用沙盒内 |
| 剪贴板 | ✅ |
| 屏幕 API | ✅ 包含安全区域工作区 |
| 生命周期事件 | ✅ |
| 窗口几何属性、菜单、系统托盘 | 在 iOS 上不执行任何操作 |
| 多个窗口 | 仅显示第一个窗口 |

## 移植说明

- 桌面端代码无需修改即可为 iOS 构建——窗口、菜单和系统托盘调用不会执行任何操作。
- 将保存文件对话框替换为写入应用沙盒并共享。
- 采用响应式设计构建前端。默认情况下，页面保持在安全区域内。若要铺满屏幕，请像标准模板一样，在 viewport meta 标签中添加`viewport-fit=cover`，并使用`env(safe-area-inset-*)`使内容避开刘海区域。
