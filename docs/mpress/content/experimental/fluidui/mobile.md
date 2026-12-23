---
title: "Phones and tablets"
description: "Run a FluidUI application on iOS and Android from the same main.go: what you need, how to run and build it, and what works on a phone."
slug: "experimental/fluidui/mobile"
sourcePath: "experimental/fluidui/mobile.md"
---

The same `main.go` runs on an iPhone, an iPad or an Android device. On iOS the window draws
with Metal, and on Android with OpenGL ES. Nothing in your code is for one platform. The first
window you open with `app.Window.NewFluidUIWindow` fills the screen, and the widgets take touch
as well as a mouse and keyboard. A layout made for a wide window may need to wrap on a phone:
the [notes tutorial](/tutorials/05-notes-fluidui/) shows how in its last steps.

@carousel{label="The component gallery on Android"}
@image{light="/assets/fluidui/mobile-phone-light.webp" dark="/assets/fluidui/mobile-phone-dark.webp" alt="The component gallery on two Android phones: one shows the dashboard of stat tiles and a profile card, the other the charts section, each under the Wails logo and a section picker" expand}

**Phone.** On a narrow screen the gallery's sidebar becomes a picker at the top, and each section fills the width.
---
@image{light="/assets/fluidui/mobile-tablet-light.webp" dark="/assets/fluidui/mobile-tablet-dark.webp" alt="The component gallery on an Android tablet in landscape: the sidebar of sections on the left and the dashboard beside it" expand}

**Tablet.** A tablet has room for the same layout as the desktop. Both follow the system's light or dark setting.
@end

@video{src="/assets/videos/gallery-android-av1.mp4, /assets/videos/gallery-android-h264.mp4" poster="/assets/videos/gallery-android-poster.webp" title="The component gallery on the Android Emulator: the dashboard scrolls, the dark theme is turned on, and the picker opens the charts" width="540" height="1212"}

@note{type="caution" title="New"}
Phones and tablets are newer than the desktop. Typing and installing have been tried on an
iPhone, and the rest on the iOS Simulator and the Android Emulator; nothing has run on an
Android device yet. See [Known limits](/experimental/fluidui/what-to-expect/) for what is
known not to work.
@end

## What you need

| Platform | Also needed |
| --- | --- |
| iOS and iPadOS | A Mac with the whole of Xcode, not only its command line tools |
| Android | The Android SDK with platform-tools, an SDK platform (API 36), build-tools and the NDK (r29); a JDK, such as OpenJDK 21, for Gradle; and `ANDROID_HOME` set to the SDK |

### Android tools

`wails3 doctor` lists the iOS SDKs and the Android tools it can see. To install the Android
pieces with the command line tools, and make an emulator:

```sh
sdkmanager "platform-tools" "platforms;android-36" "build-tools;36.0.0" \
           "ndk;29.0.14206865" "emulator" "system-images;android-36;google_apis;arm64-v8a"
avdmanager create avd --name wails --device pixel_7 \
           --package "system-images;android-36;google_apis;arm64-v8a"
```

On an Intel or AMD computer, use `x86_64` in place of `arm64-v8a` for the emulator.

## Run it

From your project:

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

Each builds the application, installs it and starts it, and on Android shows its log.
`--device` chooses a particular device or simulator, and an iPhone or iPad needs it; on
Android `--emulator` names the virtual device to start. `wails3 dev` takes the same `--target`.

An application that stores data with `data` or the SQLite service stops at once in the Android Emulator on a PC, which runs x86_64 Android: the SQLite they use makes system calls that x86_64 Android forbids. Until that is fixed upstream, run `go mod edit -replace modernc.org/libc=github.com/wailsapp/libc@v1.67.6-wails.1` and `go mod tidy` in the project first. Phones and the arm64 emulator are not affected.

The Android Emulator must draw with your computer's GPU. One that draws in software, with
SwiftShader, as an emulator does when it has no GPU to use, is refused: the application opens
and closes at once, and its log says `hardware GPU required`. On a phone there is no setting
that allows software drawing yet, so start the emulator with the GPU:
`emulator -avd <name> -gpu host`.

## Build it

```sh
# An .app for the iOS Simulator: bin/<product_name>-ios.app, beside the macOS .app
wails3 build --targets ios/arm64
# An AAB for Google Play: bin/<binary_name>.aab (wails3 run makes the APK it installs)
wails3 build --targets android/arm64
```

`product_name` and `binary_name` are the names under `project` in `wails.yaml`.

### Signing and stores

A device, the App Store and Google Play need signing: put a signing identity and
provisioning profile under `signing` in the `ios` block of `wails.yaml`, and a keystore under
`signing` in the `android` block. `wails3 package --targets android/arm64 --formats aab`
makes an `.aab`, and `wails3 sign --targets android/arm64 --formats aab` signs it for Google
Play. Uploading to either store is up to you.

An iPhone, an iPad or the App Store takes an `.ipa`, which is built for a device, not the
Simulator. Add a profile for it to `wails.yaml`:

```yaml
profiles:
  appstore:
    targets:
      ios/arm64:
        destination: device
        formats: [ipa]
        sign: true
```

With the iOS signing above in place, `wails3 package --profile appstore` makes a signed
`bin/<binary_name>.ipa`. That needs a Mac.

## On a phone

### Screen and touch

- **The screen:** the first FluidUI window is the whole screen. Its content stays inside the safe
  area, clear of the notch, the status bar and the navigation bar, and the space around it
  takes the page's colour.
- **Touch:** tapping, dragging and scrolling work as on any touch screen. A finger focuses a
  field as it lifts, and a drag over one scrolls.

### Text and keyboards

- **Text:** a focused field is edited with the platform's own controls, over the text the
  toolkit draws: the caret, the selection and its handles, the magnifier, the edit menu and
  the keyboard with its suggestions are iOS's or Android's. The field stays above the
  keyboard. Fields for one-time codes, times and rich text keep the toolkit's own editing.
- **Keyboards, mice and trackpads:** a hardware keyboard reaches the content, arrows,
  shortcuts and all. A trackpad or mouse moves a pointer, so things show their hover, and it
  scrolls as on a desktop.

### Clipboard and system settings

- **Copy and paste** use the system clipboard, with the rich formats the toolkit copies. iOS
  asks the person before an app pastes what another app copied, as it does for every app.
- **The status bar** is dark or light to suit the page's colour, unless the application sets
  its style.
- **Settings:** the content follows light and dark, the text size, reduced motion, higher
  contrast, the language and region as they change, and on Android the 24-hour clock and the
  system's accent colour.

### Accessibility and files

- **VoiceOver and TalkBack** read the content: its text, fields, buttons, toggles, sliders and
  scroll areas, with their states, in reading order, and speak its announcements.
- **Dropped files**, such as from Files on an iPad or the other side of a split screen on
  Android, are copied into the app's own folder and given to the content as dropped files.

### Lifecycle and limits

- **Coming and going:** nothing is drawn while the app is in the background, and it carries on
  where it was. On Android, Back sends the app to the background, as Home does. An iOS app
  does not quit.
- **Nothing happens** for window size and position, title bars, cursors and menus, and only
  the first window is shown. A system web view inside a FluidUI window does not show yet.
- **No agent server on iOS:** `WAILS_FLUIDUI_MCP` is not served by an iOS app, so an agent
  cannot inspect or drive one. Use it on the desktop with the same `main.go`.

## Share one main.go with the desktop

`runtime.GOOS` is `"ios"` or `"android"` on a phone. A file that should build only for a Mac
needs `//go:build darwin && !ios`, because `ios` counts as `darwin`, and one only for a Linux
desktop needs `//go:build linux && !android`, because `android` counts as `linux`.

### Dialogs and folders

A save-file dialog returns an error on both, and Android cannot choose a folder. Write inside
the app's own storage instead, and offer to share what you made.

Next: [Component gallery](/experimental/fluidui/components/).
