---
title: "빌드 및 패키징"
description: "컴퓨터용 애플리케이션을 빌드하고 패키징하며, GPU가 없는 머신에서 실행합니다."
slug: "experimental/fluidui/build"
sourcePath: "experimental/fluidui/build.md"
---

다음을 실행하세요:

```sh
wails3 build
```

애플리케이션은 `bin/`에 있습니다. 다른 파일은 필요하지 않으며 변경 사항을 감시하지 않습니다.

## 패키징

다른 사람에게 전달하려면 다음을 실행하세요:

```sh
wails3 package
```

이 명령은 macOS에서는 `.app`와 `.dmg`를, Windows에서는 `.exe`와 설치 프로그램을, Linux에서는 프로그램과 `.deb`, `.rpm`, Arch 및 AppImage 패키지를 만듭니다. 모두 `bin/`에 생성됩니다. `.app`와 `.dmg`에는 프로젝트의 제품 이름이 사용됩니다. 이 컴퓨터에서 만들 수 없는 패키지는 이유와 함께 건너뛰지만, 나머지는 계속 만듭니다. 설치 프로그램은 Go로 만들어집니다. 프로젝트에서 자체 설치 프로그램 스크립트처럼 NSIS에서만 제공하는 기능을 요구할 때만 NSIS가 필요합니다. AppImage는 Linux에서만 만들 수 있습니다.

### 패키지 형식 선택

코드, 뷰, 이미지 및 테마는 애플리케이션에 컴파일되므로 선택할 파일은 없습니다. 대신 `wails.yaml`에서 애플리케이션을 어떤 형식으로 감쌀지 선택할 수 있습니다:

```yaml
darwin:
  formats: [dmg]
windows:
  formats: [nsis]
linux:
  formats: [deb, rpm, archlinux, appimage]
```

형식을 제거하면 `wails3 package`에서 해당 형식을 만들지 않습니다. `.app`, `.exe` 및 프로그램은 항상 만들어집니다. 각 컴퓨터는 자체 목록을 읽습니다.

## 휴대전화 및 태블릿

같은 프로젝트를 iOS 및 Android용으로 빌드할 수 있습니다. `wails3 build --targets ios/arm64`은 iOS Simulator용 `bin/<product_name>-ios.app`를 만들고, `wails3 build --targets android/arm64`은 Google Play용 AAB를 만듭니다. 각 빌드에 필요한 사항과 실행 및 서명 방법은 [휴대전화 및 태블릿](/experimental/fluidui/mobile/)에서 확인할 수 있습니다.

## 아이콘과 빌드

`build/appicon.png`은 모든 플랫폼에서 애플리케이션 아이콘으로 사용됩니다. 이 파일을 교체하면 다음 `wails3 package`에서 새 아이콘을 사용합니다. 정사각형인 1024 × 1024 크기가 가장 좋습니다. 디스크 이미지 창에는 `build/darwin/dmg-background.png`(540 × 380)가 표시됩니다. 처음에는 Wails 이미지가 들어 있으므로 다른 사람에게 전달하기 전에 이 파일도 교체하세요.

### Wake 및 빌드 계획

네이티브 프로젝트는 Wails 빌드 엔진인 Wake로 빌드되며, 빌드에 필요한 것은 `wails.yaml`의 `project.native: true`뿐입니다. `wails3 build --plan`은 실제로 빌드하지 않고 빌드에서 수행할 작업을 출력합니다. 빌드에서 생성된 항목은 Git에 포함되지 않는 `.wails/`에 보관됩니다.

## GPU가 없는 머신에서 실행

빌드된 애플리케이션은 누군가 허용하지 않는 한 소프트웨어 렌더러 사용을 거부합니다. stderr가 어디로 연결되어 있든 즉시 그 이유를 기록하고 상태 1으로 종료합니다. `WAILS_FLUIDUI_SOFTWARE=1`을 사용하면 해당 실행에 한해 소프트웨어 렌더러로 실행할 수 있습니다.

### 소프트웨어 렌더링 대화 상자

stderr를 읽을 수 없는 파일 관리자에서 시작하면 대화 상자로도 묻습니다. **소프트웨어 렌더링 사용**을 선택하면 애플리케이션을 다시 시작하고, 사용자 구성 폴더의 `Wails/software-rendering`에 이 애플리케이션에 대한 선택을 저장합니다. 다시 묻게 하려면 그 위치의 파일을 삭제하세요. 이 선택은 소프트웨어 장치를 허용하기만 합니다. 컴퓨터에 GPU가 있으면 GPU를 사용합니다. stderr가 터미널, 파이프 또는 파일일 때, `CI` 또는 `SSH_CONNECTION`이 설정되어 있을 때, 또는 디스플레이가 없을 때는 대화 상자가 표시되지 않습니다. 대기 중인 애플리케이션은 SIGTERM 또는 SIGINT로 종료됩니다.
Windows에서 빌드된 애플리케이션을 PowerShell에서 실행하면 프롬프트가 표시된 뒤에 그 이유가 출력되며, PowerShell에서는 애플리케이션의 종료 상태를 확인할 수 없습니다.
macOS에는 사용할 수 있는 소프트웨어 렌더러가 없습니다.

다음: [휴대전화 및 태블릿](/experimental/fluidui/mobile/).
