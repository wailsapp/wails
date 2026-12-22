---
title: "빌드, 패키징 및 서명"
description: "애플리케이션의 이름을 지정하고, 각 시스템에서 Package가 생성할 항목을 선택하고, 서명한 다음 Constructor의 Deploy 단계에서 Pipeline을 통해 빌드 과정을 확인합니다."
slug: "experimental/constructor/deploy"
sourcePath: "experimental/constructor/deploy.md"
---

**Deploy** 단계에서는 프로젝트를 다른 사람에게 전달할 수 있는 형태로 만듭니다. 왼쪽 패널에는 애플리케이션 이름과 생성할 항목이 표시됩니다. 아래쪽에는 **Build**와 **Package**가 있으며, 가운데의 **Pipeline**에서는 각 단계가 실행되는 과정을 확인할 수 있습니다.

@image{light="/assets/constructor/deploy-light.webp" dark="/assets/constructor/deploy-dark.webp" alt="Deploy: 왼쪽에는 애플리케이션의 식별 정보와 Package가 생성할 항목이 있고 그 아래에는 Build와 Package가 있으며, 오른쪽에는 뷰부터 컴파일을 거쳐 각 Linux 패키지까지 이어지는 Pipeline이 있습니다." expand}

## 이름 지정

Deploy 패널 상단에는 애플리케이션의 식별 정보인 **Product name**, **Company**, **Application ID**, **Version**과 **Details** 아래의 **Description**이 있습니다. 각 항목은 필드에서 벗어날 때 `project:` 아래의 `wails.yaml`에 저장됩니다. 제품 이름을 바꾸면 제목이 이전 이름이었던 창의 제목도 함께 바뀝니다.

아이콘은 모든 시스템에서 사용하는 하나의 이미지로, 정사각형 PNG 또는 JPEG여야 하며 최적 크기는 1024 × 1024이고 `build/appicon.png`로 보관됩니다. 다른 이미지를 선택하려면 <strong>Change…</strong>를 누르세요. 정사각형이 아닌 이미지는 거부되며, 작은 이미지는 흐릿하게 보일 수 있다는 경고와 함께 허용됩니다.

## 빌드 및 패키징

- **Build**는 `wails3 build`입니다. 패키징하지 않고 이 컴퓨터용 애플리케이션만 만듭니다.
- **Package**는 `wails3 package`입니다. 애플리케이션과 **Package makes**에서 선택한 패키지를 만듭니다.

Console에는 Build와 Package의 출력이 표시됩니다. 작업이 끝나면 제목에 "Built" 또는 "Packaged"가 표시되며, **Reveal**을 사용하여 파일 관리자에서 결과를 확인하거나 **Open built app**을 사용하여 실행할 수 있습니다. 문제가 발생하면 제목에 원인이 표시되고, 실패한 단계가 Pipeline에서 빨간색으로 바뀌며, 이후 단계에는 "Blocked"가 표시됩니다.

## Package가 생성할 항목 선택

**Package 생성 항목** 목록에는 이 컴퓨터에서 만들 수 있는 항목이 표시됩니다. 애플리케이션 자체는 항상 만들어집니다. 각 패키지에는 스위치가 있으며, 옆에 있는 **>** 버튼을 누르면 해당 설정이 열립니다.

@tabs{sync-key="platform"}
[macOS]
- **Disk image**(`.dmg`): 사용자가 이 창에서 애플리케이션을 Applications로 드래그합니다. 기본적으로 켜져 있습니다.

[Windows]
- **Installer**(`.exe`): NSIS 설치 프로그램입니다. 기본적으로 켜져 있습니다. 기본 제공 설치 프로그램은 Go로 빌드되므로, NSIS 자체는 사용자 지정 스크립트나 define을 사용하거나 영어 이외의 언어를 사용할 때만 필요합니다.
- **MSIX**.

[Linux]
- **Debian and Ubuntu**(`.deb`), **Fedora**(`.rpm`), **Arch**(`.pkg.tar.zst`), **Void**(`.xbps`): 시스템에서 GTK와 WebKitGTK를 사용합니다.
- **AppImage**: GTK와 WebKitGTK를 함께 포함합니다. 기본적으로 켜져 있습니다.

@end

선택한 항목은 `wails.yaml`에 저장되며, 각 시스템 아래의 `formats:`에 기록됩니다. 필요한 도구가 설치되지 않은 패키지의 경우 스위치 옆에 **NSIS 필요**와 같은 경고 버튼이 표시됩니다.

아래의 **Other targets**에는 다른 시스템과 각 시스템에서 생성하는 패키지 수가 나열됩니다. 이 컴퓨터에서 가능한 경우, 시스템을 선택하여 생성할 항목을 설정하고 여기에서 해당 시스템용으로 패키징할 수 있습니다. **Tools**에는 다른 시스템용으로 빌드할 때 필요한 Docker 또는 Podman 같은 도구가 표시됩니다.

## 서명

Package가 생성하는 항목에 서명하여 다른 사람의 컴퓨터에서 경고 없이 열리게 하려면 **Sign**을 켜세요. 옆에는 "Signed and notarised" 또는 "Not signed"처럼 서명 적용 범위를 나타내는 안내가 표시됩니다. Sign을 사용하려면 먼저 다음 항목을 설정해야 합니다.

@tabs{sync-key="platform"}
[macOS]
macOS 설정의 **서명** 아래에서 **서명 ID**를 지정합니다. 이를 지정하지 않으면 애플리케이션은 현재 Mac에서만 사용할 수 있도록 임시(ad hoc) 서명됩니다. `xcrun notarytool store-credentials`의 **키체인 프로필**이나 App Store Connect API 키와 해당 키의 ID 및 발급자 ID가 있으면 Package가 공증도 수행합니다.

[Windows]
Windows 설정의 **Signing** 아래에서 **Certificate file**(`.pfx`) 또는 **Certificate thumbprint**를 설정합니다. 지문을 사용하려면 SignTool이 필요합니다. 다른 서버를 설정하지 않으면 **Timestamp server**는 `http://timestamp.digicert.com`입니다.

[Linux]
Linux 설정의 **Signing** 아래에서 **PGP key file**을 설정합니다. AppImage 또는 Void 패키지에는 서명할 수 없으므로, 나머지 패키지에 서명하려면 이 두 패키지를 끄세요.

@end

Sign은 `signed`라는 프로필을 `wails.yaml`에 작성하며, Sign이 켜져 있으면 Package는 `wails3 build signed`입니다. `wails.yaml`에 Sign이 작성하지 않은 같은 이름의 프로필이 이미 있다면 먼저 이름을 바꾸세요.

## 시스템별 설정

패키지 옆의 **>** 또는 **Other targets** 아래의 시스템을 누르면 **Targets** 패널에서 해당 설정이 열립니다. 이 패널은 닫을 때까지 Pipeline과 Console을 대신합니다. 탭에는 **macOS**, **Windows**, **Linux**, **Defaults**, **Tools**가 있습니다.

@tabs{sync-key="platform"}
[macOS]
- **App**: **Minimum macOS**.
- <strong>Disk image</strong>: <strong>Design disk image…</strong>를 누르면 해당 창의 디자이너가 열립니다. 아이콘을 드래그하여 배치하고 크기와 배경색, 그라데이션 또는 이미지를 선택하세요. 변경할 때마다 `build/darwin/dmg.json`에 저장됩니다.
- 위에서 설명한 **Signing** 및 **Notarising**.

[Windows]
- **Installer**: 모든 사용자 또는 설치하는 사용자만을 대상으로 하는 **Install for**, **Language**, **Shortcuts**, **Compression**, **Install folder**, **License file**과 웹 뷰가 있는 애플리케이션에서 **WebView2**가 없을 때 설치할지 여부를 설정합니다. 사용자 지정 **Installer script**를 지정하면 기본 제공 스크립트를 대체합니다.
- **MSIX**: 인증서의 주체와 일치해야 하는 **Publisher**와 **Manifest**.
- 위에서 설명한 **Signing**.

[Linux]
- **All packages**: `Name <email>` 형식의 **Maintainer**.
- 각 패키지의 **Dependencies** 및 `.deb`의 **Section**.
- **AppImage**: **카테고리**, **GTK** 3 또는 4, **업데이트 정보** 및
  **체크섬 파일**.
- 위의 **서명**.

@end

설정값은 프로젝트의 `wails.yaml`에서 가져오며, 없으면 사용자가 지정한 기본값, 그것도 없으면
내장값을 사용합니다. 레이블에는 값의 출처가 표시됩니다. 설정 위에 포인터를 올리면 이 프로젝트에
값을 설정하거나, 기본값으로 되돌리거나, **모든 프로젝트의 기본값으로 저장**할 수 있습니다.
**기본값** 탭에는 사용자가 지정한 기본값이 표시됩니다. 이 값은 모든 시스템에서 `~/.config/wails/defaults.yaml`에 저장되며,
`$XDG_CONFIG_HOME`이 설정된 경우에는 해당 위치 아래에 저장됩니다.

## 도구

**도구** 탭에는 이 컴퓨터에 설치된 항목이 표시됩니다. 반드시 설치해야 하는 것은 Go뿐입니다.
나머지는 NSIS, Docker 또는 Podman, Xcode, SignTool처럼 해당 도구를 명시한 패키지와 대상에만 필요합니다.
누락된 도구에는 시스템에 맞는 명령이 포함된 **설치 방법**이 표시되며,
설치한 후 **다시 확인**을 선택하면 다시 검사합니다.

## 파이프라인

**파이프라인**에는 빌드 시스템인 [Wake](/experimental/wake/)의 계획에 따라 Build와 Package가 실행되기 전에
뷰, 아이콘, 컴파일, 서명 및 각 패키지 단계가 표시됩니다. 실행 중에는 각 단계가 밝게 표시된 다음 소요 시간이 나타나며,
변경 사항이 없으면 "최신 상태"가 표시됩니다. 완료된 단계를 클릭하면 생성된 항목을 확인할 수 있고,
실패한 단계를 클릭하면 Console에서 실패 원인을 확인할 수 있습니다. 드래그하여 화면을 이동할 수 있습니다. 마우스 휠, 핀치 또는
Ctrl-스크롤로 확대하거나 축소할 수 있습니다.

Wake 이전에 만든 프로젝트는 Taskfile을 사용해 빌드됩니다. Deploy 단계는 작동하지만 일부 설정은 비활성화되어 흐리게 표시되고, Sign에는 "Wake 전용"이라고 표시됩니다. `wails3 migrate`는 아직 이러한 프로젝트를 자동으로 이전하지 못합니다. 따라서 프로젝트를 Wake로 이전하려면 `wails3 init`로 새 프로젝트를 만든 다음, [알려진 제한 사항](/experimental/fluidui/what-to-expect/)의 설명에 따라 기존 `main.go`, `views/` 및 이미지 파일을 복사해 넣으십시오.

다음: [설정 및 튜토리얼](/experimental/constructor/settings/).
