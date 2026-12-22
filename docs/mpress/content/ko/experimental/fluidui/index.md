---
title: "FluidUI"
description: "웹 프런트엔드 없이 Go로 네이티브 데스크톱 애플리케이션을 빌드하세요. 하나의 Go 파일로 작성되고 GPU로 그려지며 AI 에이전트가 볼 수 있습니다."
slug: "experimental/fluidui"
sourcePath: "experimental/fluidui/index.md"
---

@image{light="/assets/fluidui/dashboard-light.webp" dark="/assets/fluidui/dashboard-dark.webp" alt="FluidUI로 그린 영업 대시보드의 어두운 테마 화면: 통계 타일, 꺾은선형 차트, 도넛형 차트, 막대형 차트, 최근 주문 표" expand}

*GPU로 그린 `demo-dashboard` 예제입니다. `wails3 init -n dashboard -t demo-dashboard`를 사용하면 직접 만들 수 있습니다.*

@note{type="caution" title="실험적 기능"}
FluidUI는 선택해서 사용하는 실험적 기능입니다. [활성화](#heading)하기 전까지 꺼져 있으며, 릴리스 간에 API와 파일 형식이 변경될 수 있습니다.

@end

FluidUI를 사용하면 웹 프런트엔드 없이 Go로 네이티브 데스크톱 애플리케이션을 빌드할 수 있습니다. 하나의 Go 파일에 전체 인터페이스를 직접 작성하면 GPU가 이를 그립니다. AI 에이전트도 같은 작업을 하고 자신이 만든 결과를 볼 수 있습니다.

**이 가이드는 약 15분이 소요됩니다.** 툴킷을 설치하고, 애플리케이션을 만들고, 코드를 한 줄씩 살펴보고, 하나의 파일에 메모 앱을 작성하고, 모양을 바꾸고, 에이전트가 앱을 볼 수 있게 한 다음 빌드합니다. 일반 파일에 같은 위젯을 기술하는 Views와 이를 위한 비주얼 편집기인 [Constructor](/experimental/constructor/)는 선택 사항이며 별도의 페이지에서 설명합니다.

## 요구 사항

[Go 1.26](https://go.dev/dl/) 이상과 Git이 필요합니다. Go는 필요한 최신 툴체인을 자체적으로 다운로드합니다. 패치된 Ebitengine인 렌더러와 텍스트 셰이퍼가 툴킷에 포함되어 있으므로 그 밖에 설치하거나 준비할 것은 없습니다. Go가 없으면 `wails3`에서 이를 알리고 다운로드 위치를 안내합니다. Go를 설치하고 새 터미널을 연 다음 명령을 다시 실행하세요.

### 시스템 요구 사항

시스템에 추가로 필요한 항목은 다음과 같습니다.

@tabs{sync-key="platform"}
[macOS]
Xcode Command Line Tools:

```sh
xcode-select --install
```

[Windows]
추가로 필요한 것이 없습니다. C 컴파일러도 필요하지 않습니다.

[Linux]
C 컴파일러, `pkg-config`, GTK 4 및 WebKitGTK 6.0 개발 패키지가 필요합니다. Ubuntu 또는 Debian에서는 다음과 같이 설치합니다.

```sh
sudo apt install build-essential pkg-config libgtk-4-dev libwebkitgtk-6.0-dev
```

`wails3 doctor`에서 사용 중인 배포판에 필요한 패키지를 확인할 수 있습니다.

GPU 창에는 GTK 4이 필요하므로 `wails3`는 이러한 프로젝트에서 `-tags gtk3`를 거부합니다.

@end

`wails3 build`, `wails3 dev` 및 Constructor는 웹 프로젝트와 마찬가지로 macOS와 Linux에서는 cgo를 사용하고 Windows에서는 cgo 없이 프로젝트를 빌드합니다. 다른 시스템용 빌드는 웹 프로젝트와 같은 방식으로 작동합니다. macOS 또는 Linux에서는 Docker나 Podman을 사용하며, 컨테이너가 Windows에서 실행되지 않으므로 Windows에서는 Windows용으로만 빌드할 수 있습니다. Constructor의 **도구** 탭에 누락된 항목이 표시됩니다.

일반 `go build`도 사용할 수 있습니다.

C 컴파일러나 개발 패키지 없이 cgo를 사용하지 않고 빌드하려면 `wails.yaml`의 각 macOS 및 Linux 대상에 `CGO_ENABLED: "0"`을 설정하세요. 휴대전화는 항상 cgo로 빌드되므로 전체 빌드가 아닌 데스크톱 대상에 설정해야 합니다.

```yaml
targets:
  darwin/arm64:
    environment:
      CGO_ENABLED: "0"
  linux/amd64:
    environment:
      CGO_ENABLED: "0"
```

그러면 해당 대상은 Go 전용 백엔드를 사용하므로 Windows를 포함한 다른 어떤 시스템에서도 컨테이너 없이 빌드하고 패키징할 수 있습니다. 생략한 대상은 계속 cgo를 사용합니다. cgo로 작성된 패키지를 가져오는 프로젝트는 이 방식으로 빌드할 수 없습니다.

### 휴대전화 및 태블릿

선택 사항으로 휴대전화나 태블릿에서도 실행하려면 Mac의 Xcode 또는 Android SDK, NDK 및 JDK가 필요합니다. [휴대전화 및 태블릿](/experimental/fluidui/mobile/)을 참조하세요.

### 설정 확인

`wails3 doctor`는 감지한 항목을 보여 줍니다. FluidUI 프로젝트 안에서 실행하면 웹 프로젝트에서만 사용하는 npm을 불필요한 항목으로 표시하고 준비 상태 판단에 포함하지 않습니다. 다른 곳에서 실행하면 npm도 요구합니다.

### GPU가 없는 머신

뷰는 GPU로 렌더링됩니다. GPU가 없는 Windows 또는 Linux 가상 머신에서는 사용하는 모든 터미널에서 다음 명령을 실행해야 합니다. 그렇지 않으면 애플리케이션이 시작되지 않고 그 이유를 알려 줍니다. macOS에는 소프트웨어 렌더러가 없으므로 GPU가 필요합니다.

@tabs{sync-key="platform"}
[Windows]
PowerShell에서는 다음과 같이 실행합니다.

```powershell
$env:WAILS_FLUIDUI_SOFTWARE = "1"
```

[Linux]
```sh
export WAILS_FLUIDUI_SOFTWARE=1
```

@end


애플리케이션이 시작을 거부하면 Constructor의 Console에서 같은 전환 옵션을 버튼으로 제공하며, 데스크톱에서 시작한 빌드된 애플리케이션은 이를 대화 상자에 표시합니다. [빌드 및 패키징](/experimental/fluidui/build/)을 참조하세요.

## 활성화

FluidUI는 실험적 기능이므로 요청하기 전까지 `wails3`에서 비활성화된 상태로 둡니다. 일반적인 방식으로 `wails3`를 설치하세요.

```sh
go install github.com/wailsapp/wails/v3/cmd/wails3@latest
```

FluidUI 템플릿으로 프로젝트를 만들면 이 기능을 사용하도록 선택하게 됩니다.

```sh
wails3 init -n myapp -t fluid-starter
```

프로젝트의 `wails.yaml`에는 해당 프로젝트가 FluidUI 프로젝트(`native: true`)라고 명시되어 있으므로 그 폴더에서는 추가 설정 없이 `wails3 build`, `wails3 dev`, `wails3 edit` 및 `wails3 constructor`가 작동합니다. FluidUI로 빌드한 애플리케이션은 어떤 컴퓨터에서든 별도 설정 없이 실행됩니다.

`wails3 constructor`는 어디서나 별도 설정 없이 작동합니다. `wails3 init -l`에서 FluidUI 템플릿을 보려면 `WAILS_EXP_FLUIDUI`를 설정하세요. Bash 또는 Zsh에서는 다음과 같이 설정합니다.

```sh
export WAILS_EXP_FLUIDUI=1
```

Windows PowerShell에서는 다음과 같이 설정합니다.

```powershell
$env:WAILS_EXP_FLUIDUI = "1"
```

이 값을 `0` 또는 `false`로 설정하면 프로젝트뿐 아니라 `wails3 mcp`에서도 FluidUI가 비활성화됩니다.
단, `wails3 constructor`은 예외로 항상 FluidUI를 활성화합니다. FluidUI 프로젝트가 아니고 이 설정도 없다면 기존 프로젝트나 작업 흐름은 전혀 달라지지 않습니다.

FluidUI 프로젝트는 동일한 선택형 빌드 시스템인 [Wake](/experimental/yaml-builds/)로 빌드되며, `wails3`가 이를 자동으로 활성화합니다. `WAILS_EXP_USE_WAKE`를 직접 설정하지 마세요.

### PATH 확인

Wails가 이미 설치되어 있다면 어떤 `wails3`가 실행되는지 확인하세요. `PATH`에서 앞에 있는 이전 버전은 `constructor` 또는 `edit`를 인식하지 못하며 이를 알리지도 않습니다. 아무 문제가 없는 것처럼 도움말을 출력하고 종료합니다. Go의 bin 폴더를 맨 앞에 두고 다음과 같이 확인하세요.

@tabs{sync-key="platform"}
[macOS]
```sh
export PATH="$(go env GOPATH)/bin:$PATH"
wails3 version
```

[Windows]
PowerShell에서는 다음과 같이 실행합니다.

```powershell
$env:Path = "$(go env GOPATH)\bin;$env:Path"
wails3 version
```

[Linux]
```sh
export PATH="$(go env GOPATH)/bin:$PATH"
wails3 version
```

@end

`wails3`를 찾을 수 없거나 방금 설치한 버전이 아니라면 `PATH` 줄이 이 터미널에 적용되지 않은 것입니다. `which -a wails3`(PowerShell에서는 `where.exe wails3`)는 모든 사본을 시도되는 순서대로 나열합니다.

## 애플리케이션 만들기

프로젝트를 만드세요.

```sh
wails3 init -n hello -t fluid-starter
cd hello
wails3 dev
```

### 첫 실행

처음에는 `wails3 init`가 Go 모듈을 확인하고 첫 빌드에서 툴킷을 컴파일하므로 1~2분 정도 걸립니다. 그런 다음 창이 열리고 사용자가 누구인지 묻습니다. 이름을 입력하고 **인사하기**를 누르세요. 다음 페이지에서도 사용할 수 있도록 계속 실행해 두세요.

@image{light="/assets/fluidui/starter-light.webp" dark="/assets/fluidui/starter-dark.webp" alt="사용자가 누구인지 묻는 제목, 이름 필드, 인사하기 버튼으로 구성된 스타터 애플리케이션" expand}

### 프로젝트 파일

작업할 파일은 다음과 같습니다.

| 파일 | 설명 |
| --- | --- |
| `main.go` | 전체 애플리케이션 |
| `AGENTS.md` | 프로젝트에서 작업하는 AI 에이전트를 위한 지침 |
| `wails.yaml`, `build/` | 빌드 및 패키징 방식과 사용하는 이미지 |

### 프로젝트 옵션

프로젝트에는 Git 저장소와 첫 번째 커밋이 포함됩니다. 이를 제외하려면 `--no-git`를 추가하고, 다른 모양으로 시작하려면 `--look australis`를 추가하세요. 나머지는 `wails3 init -l`에서 확인할 수 있습니다. `-t`가 없으면 `wails3 init`는 일반적인 Wails 웹 프런트엔드 또는 Wails 기본값에 저장한 템플릿을 만듭니다.

### 레이아웃으로 시작하기

이 템플릿들도 `main.go`이며, 각각 공통적인 형태의 애플리케이션이 이미 배치되어 있어 내용을 채워 넣기만 하면 됩니다. 다음 `wails3 init -n hello -t fluid-sidebar` 예시처럼 `fluid-starter` 대신 템플릿을 사용하세요:

| 템플릿 | 설명 |
| --- | --- |
| `fluid-sidebar` | 표준 창: 시스템의 반투명 배경 위에 페이지 사이드바가 있고, 그 옆에 단색 콘텐츠 영역이 있습니다 |
| `fluid-tray` | 시스템 트레이 또는 macOS의 메뉴 막대에서 실행되며, 아이콘을 누르면 작은 패널이 열리는 애플리케이션 |
| `fluid-navbar` | 상단에 탐색 모음이 있고, 그 아래에 페이지 사이드바와 선택한 페이지가 있습니다 |
| `fluid-list-detail` | 목록과 선택한 항목의 세부 정보가 나란히 있으며, 그 사이의 구분선을 드래그할 수 있습니다 |
| `fluid-wizard` | 설정 도우미: 여러 단계, 진행률 표시줄, 뒤로 및 다음 버튼으로 구성됩니다 |
| `fluid-launcher` | Spotlight와 같은 프레임 없는 명령 실행기로, 전역 단축키를 누르면 다시 나타납니다 |

각 프로젝트의 README에는 무엇이 어디에 있으며 무엇부터 변경해야 하는지 설명되어 있습니다.

## 가이드

각 페이지가 이전 페이지의 내용을 바탕으로 이어지므로 순서대로 읽으세요.

1. [빠른 시작](/experimental/fluidui/first-app/)
2. [메모 앱 작성하기](/experimental/fluidui/notes-app/)
3. [창](/experimental/fluidui/windows/)
4. [테마와 스킨](/experimental/fluidui/themes/)
5. [스크린샷과 AI 에이전트](/experimental/fluidui/agents/)
6. [빌드 및 패키징](/experimental/fluidui/build/)
7. [휴대전화와 태블릿](/experimental/fluidui/mobile/)
8. [명령어 참조](/experimental/fluidui/reference/) 및 [컴포넌트](/experimental/fluidui/reference/components/)
9. [알려진 제한 사항](/experimental/fluidui/what-to-expect/)

튜토리얼보다 더 깊이 다루는 가이드가 세 가지 있습니다. 모든 요소 뒤의 색상, 그라데이션 또는 이미지를 다루는 [배경](/experimental/fluidui/backgrounds/), 요소를 움직이는 방법을 다루는 [모션](/experimental/fluidui/motion/), 그리고 모든 컴포넌트가 포함된 프로젝트인 [컴포넌트 갤러리](/experimental/fluidui/components/)입니다.

다음: [빠른 시작](/experimental/fluidui/first-app/).

## 발견한 내용을 알려 주세요

FluidUI는 실험적인 프로젝트이므로 사용 경험을 듣고 싶습니다. [GitHub Discussions의 Experiments 카테고리](https://github.com/wailsapp/wails/discussions/categories/experiments)에 게시해 주세요. 무엇을 시도했고 어떤 결과가 있었는지, 사용한 플랫폼은 무엇인지 알려 주세요. 스크린샷도 도움이 됩니다. 특히 이 가이드의 어느 부분부터 제대로 작동하지 않았는지, 무엇을 만들려고 했지만 만들 수 없었는지 듣고 싶습니다.
