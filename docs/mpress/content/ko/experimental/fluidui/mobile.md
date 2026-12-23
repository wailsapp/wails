---
title: "휴대전화와 태블릿"
description: "동일한 main.go로 iOS와 Android에서 FluidUI 애플리케이션을 실행하는 데 필요한 사항, 실행 및 빌드 방법, 휴대전화에서 작동하는 기능을 설명합니다."
slug: "experimental/fluidui/mobile"
sourcePath: "experimental/fluidui/mobile.md"
---

동일한 `main.go`가 iPhone, iPad 또는 Android 기기에서 실행됩니다. iOS에서는 창이 Metal로 렌더링되고 Android에서는 OpenGL ES로 렌더링됩니다. 코드에는 특정 플랫폼 전용 부분이 없습니다. `app.Window.NewFluidUIWindow`로 처음 여는 창은 화면을 가득 채우며, 위젯은 마우스와 키보드뿐 아니라 터치 입력도 받습니다. 넓은 창을 기준으로 만든 레이아웃은 휴대폰에서 줄바꿈이 필요할 수 있습니다. 방법은 [notes 튜토리얼](/tutorials/05-notes-fluidui/)의 마지막 단계에서 확인할 수 있습니다.

@carousel{label="Android의 컴포넌트 갤러리"}
@image{light="/assets/fluidui/mobile-phone-light.webp" dark="/assets/fluidui/mobile-phone-dark.webp" alt="Android 휴대전화 두 대에 표시된 컴포넌트 갤러리. 한쪽에는 통계 타일과 프로필 카드로 구성된 대시보드가, 다른 쪽에는 차트 섹션이 표시되며, 둘 다 Wails 로고와 섹션 선택기 아래에 있습니다." expand}

**휴대전화.** 화면이 좁으면 갤러리의 사이드바가 상단의 선택기로 바뀌고 각 섹션이 너비를 가득 채웁니다.
---
@image{light="/assets/fluidui/mobile-tablet-light.webp" dark="/assets/fluidui/mobile-tablet-dark.webp" alt="가로 방향 Android 태블릿의 컴포넌트 갤러리. 왼쪽에는 섹션 사이드바가 있고 그 옆에는 대시보드가 있습니다." expand}

**태블릿.** 태블릿은 데스크톱과 동일한 레이아웃을 표시할 공간이 충분합니다. 둘 다 시스템의 라이트 또는 다크 설정을 따릅니다.
@end

@video{src="/assets/videos/gallery-android-av1.mp4, /assets/videos/gallery-android-h264.mp4" poster="/assets/videos/gallery-android-poster.webp" title="Android Emulator의 컴포넌트 갤러리: 대시보드를 스크롤할 수 있고, 어두운 테마가 켜져 있으며, 선택 도구로 차트를 열 수 있습니다" width="540" height="1212"}

@note{type="caution" title="신규"}
휴대전화 및 태블릿 지원은 데스크톱 지원보다 새롭습니다. iPhone에서는 입력과 설치를 시험했으며, 나머지는 iOS Simulator와 Android Emulator에서 시험했습니다. 아직 Android 기기에서는 실행해 보지 않았습니다. 작동하지 않는 것으로 알려진 사항은 [알려진 제한 사항](/experimental/fluidui/what-to-expect/)을 참조하세요.
@end

## 필요한 항목

| 플랫폼 | 추가로 필요한 항목 |
| --- | --- |
| iOS 및 iPadOS | 명령줄 도구만이 아닌 전체 Xcode가 설치된 Mac |
| Android | platform-tools, SDK 플랫폼(API 36), build-tools 및 NDK(r29)가 포함된 Android SDK, Gradle용 JDK(예: OpenJDK 21), SDK로 설정된 `ANDROID_HOME` |

### Android 도구

`wails3 doctor`은 인식할 수 있는 iOS SDK와 Android 도구를 나열합니다. 명령줄 도구로 Android 구성 요소를 설치하고 에뮬레이터를 만들려면 다음을 실행하세요.

```sh
sdkmanager "platform-tools" "platforms;android-36" "build-tools;36.0.0" \
           "ndk;29.0.14206865" "emulator" "system-images;android-36;google_apis;arm64-v8a"
avdmanager create avd --name wails --device pixel_7 \
           --package "system-images;android-36;google_apis;arm64-v8a"
```

Intel 또는 AMD 컴퓨터에서는 에뮬레이터에 `arm64-v8a` 대신 `x86_64`을 사용하세요.

## 실행하기

프로젝트에서 다음을 실행하세요.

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

각 명령은 애플리케이션을 빌드하고 설치한 후 시작하며, Android에서는 로그도 표시합니다. `--device`은 특정 기기나 시뮬레이터를 선택하며 iPhone 또는 iPad에서는 필수입니다. Android에서는 `--emulator`이 시작할 가상 기기의 이름을 지정합니다. `wails3 dev`에는 동일한 `--target`을 사용합니다.

`data` 또는 SQLite 서비스를 사용하여 데이터를 저장하는 애플리케이션은 x86_64 Android를 실행하는 PC의 Android Emulator에서 즉시 종료됩니다. 이들이 사용하는 SQLite가 x86_64 Android에서 금지된 시스템 호출을 수행하기 때문입니다. 이 문제가 업스트림에서 해결될 때까지 먼저 프로젝트에서 `go mod edit -replace modernc.org/libc=github.com/wailsapp/libc@v1.67.6-wails.1` 및 `go mod tidy`을 실행하세요. 휴대전화와 arm64 에뮬레이터는 영향을 받지 않습니다.

Android Emulator는 컴퓨터의 GPU를 사용하여 렌더링해야 합니다. 사용할 GPU가 없을 때 에뮬레이터가 하듯이 SwiftShader를 사용하여 소프트웨어로 렌더링하면 실행이 거부됩니다. 애플리케이션이 열리자마자 닫히고 로그에 `hardware GPU required`이 표시됩니다. 휴대전화에서는 아직 소프트웨어 렌더링을 허용하는 설정이 없으므로 다음과 같이 GPU를 사용하여 에뮬레이터를 시작하세요.
`emulator -avd <name> -gpu host`.

## 빌드하기

```sh
# An .app for the iOS Simulator: bin/<product_name>-ios.app, beside the macOS .app
wails3 build --targets ios/arm64
# An AAB for Google Play: bin/<binary_name>.aab (wails3 run makes the APK it installs)
wails3 build --targets android/arm64
```

`product_name`과 `binary_name`은 `wails.yaml`의 `project` 아래에 있는 이름입니다.

### 서명 및 스토어

기기, App Store 및 Google Play에는 서명이 필요합니다. `wails.yaml`의 `ios` 블록에서 `signing` 아래에 서명 ID와 프로비저닝 프로필을 지정하고, `android` 블록에서 `signing` 아래에 키 저장소를 지정하세요. `wails3 package --targets android/arm64 --formats aab`은 `.aab`을 만들고, `wails3 sign --targets android/arm64 --formats aab`은 Google Play용으로 서명합니다. 어느 스토어에든 직접 업로드해야 합니다.

iPhone, iPad 또는 App Store에는 Simulator용이 아닌 기기용으로 빌드된 `.ipa`이 필요합니다. 해당 프로필을 `wails.yaml`에 추가하세요.

```yaml
profiles:
  appstore:
    targets:
      ios/arm64:
        destination: device
        formats: [ipa]
        sign: true
```

위의 iOS 서명을 설정한 상태에서 `wails3 package --profile appstore`은 서명된 `bin/<binary_name>.ipa`을 만듭니다. 이 작업에는 Mac이 필요합니다.

## 휴대전화에서

### 화면 및 터치

- **화면:** 첫 번째 FluidUI 창이 화면 전체를 차지합니다. 콘텐츠는 노치, 상태 표시줄 및 탐색 모음을 피해 안전 영역 안에 유지되며, 그 주변 공간에는 페이지 색상이 적용됩니다.
- **터치:** 탭, 드래그 및 스크롤은 일반적인 터치스크린에서처럼 작동합니다. 필드를 누른 손가락을 떼면 해당 필드에 포커스가 가고, 필드 위에서 드래그하면 스크롤됩니다.

### 텍스트 및 키보드

- **텍스트:** 포커스가 있는 필드는 툴킷이 그린 텍스트 위에서 플랫폼 자체 컨트롤로 편집합니다. 캐럿, 선택 영역과 핸들, 돋보기, 편집 메뉴, 추천 항목이 표시되는 키보드는 iOS 또는 Android의 기능을 사용합니다. 필드는 키보드 위에 유지됩니다. 일회용 코드, 시간 및 서식 있는 텍스트용 필드는 툴킷 자체 편집 기능을 계속 사용합니다.
- **키보드, 마우스 및 트랙패드:** 하드웨어 키보드로 콘텐츠를 조작할 수 있으며 화살표 키, 단축키 등 모든 기능을 사용할 수 있습니다. 트랙패드나 마우스로 포인터를 움직이면 요소에 호버 상태가 표시되고 데스크톱에서처럼 스크롤됩니다.

### 클립보드 및 시스템 설정

- **복사 및 붙여넣기**는 툴킷이 복사하는 서식 있는 형식과 함께 시스템 클립보드를 사용합니다. iOS는 모든 앱에서와 마찬가지로 앱이 다른 앱에서 복사한 내용을 붙여넣기 전에 사용자에게 묻습니다.
- **상태 표시줄**은 애플리케이션에서 스타일을 설정하지 않는 한 페이지 색상에 맞춰 다크 또는 라이트로 표시됩니다.
- **설정:** 콘텐츠는 라이트 및 다크 모드, 텍스트 크기, 동작 줄이기, 고대비, 언어 및 지역 설정의 변경 사항을 따릅니다. Android에서는 24시간제 시계와 시스템 강조 색상도 따릅니다.

### 접근성 및 파일

- **VoiceOver 및 TalkBack**은 콘텐츠의 텍스트, 필드, 버튼, 토글, 슬라이더 및 스크롤 영역을 각 상태와 함께 읽기 순서대로 읽고 알림도 음성으로 전달합니다.
- **드롭한 파일**은 앱 자체 폴더로 복사된 후 드롭된 파일로 콘텐츠에 전달됩니다. 예를 들어 iPad의 Files 앱이나 Android 분할 화면의 반대편에서 파일을 드롭할 수 있습니다.

### 수명 주기 및 제한 사항

- **백그라운드 전환 및 복귀:** 앱이 백그라운드에 있는 동안에는 아무것도 그리지 않으며, 다시 돌아오면 이전 상태에서 계속됩니다. Android에서는 Home과 마찬가지로 Back도 앱을 백그라운드로 보냅니다. iOS 앱은 종료되지 않습니다.
- **아무 동작도 하지 않는 항목:** 창 크기와 위치, 제목 표시줄, 커서 및 메뉴는 아무 효과가 없으며 첫 번째 창만 표시됩니다. FluidUI 창 안의 시스템 웹 뷰는 아직 표시되지 않습니다.
- **iOS에서는 에이전트 서버를 사용할 수 없습니다:** iOS 앱은 `WAILS_FLUIDUI_MCP`을 제공하지 않으므로 에이전트가 앱을 검사하거나 조작할 수 없습니다. 동일한 `main.go`을 사용하여 데스크톱에서 이용하세요.

## 데스크톱과 하나의 main.go 공유하기

휴대전화에서 `runtime.GOOS`은 `"ios"` 또는 `"android"`입니다. `ios`은 `darwin`로 간주되므로 Mac 전용으로 빌드할 파일에는 `//go:build darwin && !ios`이 필요합니다. 또한 `android`은 `linux`로 간주되므로 Linux 데스크톱 전용 파일에는 `//go:build linux && !android`이 필요합니다.

### 대화 상자 및 폴더

파일 저장 대화 상자는 두 플랫폼 모두에서 오류를 반환하며, Android에서는 폴더를 선택할 수 없습니다. 대신 앱 자체 저장소에 쓰고 만든 항목을 공유할 수 있도록 하세요.

다음: [컴포넌트 갤러리](/experimental/fluidui/components/).
