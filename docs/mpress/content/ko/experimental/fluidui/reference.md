---
title: "명령어 참조"
description: "FluidUI 프로젝트에서 사용하는 모든 wails3 명령어와 업데이트 방법입니다."
slug: "experimental/fluidui/reference"
sourcePath: "experimental/fluidui/reference.md"
---

## 명령어

| 명령어 | 기능 |
| --- | --- |
| `wails3 init -n <name> -t fluid-starter` | [애플리케이션 만들기](/experimental/fluidui/#create-an-application)에서처럼 Go 프로젝트를 만듭니다. 다른 모양을 사용하려면 `--look australis`를 추가하고, 저장소를 만들지 않으려면 `--no-git`를 추가하세요. |
| `wails3 init -n <name> -t fluid-sidebar` | [레이아웃으로 시작하기](#-)에서처럼 `fluid-sidebar`, `fluid-tray`, `fluid-navbar`, `fluid-list-detail`, `fluid-wizard` 또는 `fluid-launcher` 레이아웃으로 프로젝트를 만듭니다. |
| `wails3 init -n <name> -t fluid-motion` | 모든 종류의 애니메이션이 포함된 `main.go` 하나로 모션 둘러보기를 만듭니다. |
| `wails3 init -n <name> -t fluid-components` | 복사하여 사용할 수 있도록 Go로 구현된 [모든 컴포넌트](/experimental/fluidui/components/)를 실제로 실행해 볼 수 있는 컴포넌트 갤러리를 만듭니다. |
| `wails3 init -n <name> -t demo-notes` | `demo-notes`, `demo-tasks`, `demo-dashboard`, `demo-chat`, `demo-gallery` 또는 `demo-settings` 예제를 만듭니다. 각 예제에는 샘플 데이터와 살펴볼 부분을 설명하는 README가 포함됩니다. |
| `wails3 init -l --json` | 템플릿 목록을 JSON으로 표시합니다. |
| `wails3 docs` | 브라우저에서 Wails 문서의 첫 애플리케이션 가이드를 엽니다. |
| `wails3 dev` | Run과 마찬가지로 실시간 리로드를 사용해 실행합니다. 프로젝트마다 하나만 실행할 수 있습니다. 다시 빌드해도 앱의 상태는 유지됩니다. `--fresh`는 아무것도 유지하지 않으며, `n`를 누른 다음 Enter를 누르면 아무것도 유지하지 않은 상태로 한 번 다시 시작합니다. [다시 빌드할 때 상태 유지하기](/experimental/fluidui/rebuild-state/)를 참조하세요. |
| `wails3 build` | 애플리케이션을 빌드합니다. |
| `wails3 package` | `.app`, 설치 프로그램 또는 Linux 패키지를 만듭니다. |
| `wails3 shot` | 표시되는 창 없이 첫 번째 창을 `shot.png`에 렌더링합니다. 화면 밖에 있는 실제 창이 사용 가능한 그래픽 장치에서 디스플레이 배율로 이미지를 캡처합니다. `--out`, `--dark`, `--width` 및 `--height`는 선택 사항이며, `--view <file>`는 프로젝트를 실행하지 않고 뷰를 렌더링합니다. |
| `wails3 mcp` | 프로젝트 MCP 서버를 실행합니다. `wails3 edit data`와 같은 작업을 수행하는 뷰 도구와 `wails_data_*` 도구를 비롯한 34 도구를 제공합니다. |

뷰와 Constructor용 명령어는 [Constructor 명령어](/experimental/constructor/commands/)에 있습니다.

## 레이아웃으로 시작하기

이 템플릿들도 `main.go`이며, 각각 일반적인 형태의 애플리케이션이 이미 배치되어 있어 내용을 채워 넣기만 하면 됩니다. 다음 `wails3 init -n hello -t fluid-sidebar` 예시처럼 `fluid-starter` 대신 하나를 사용하세요:

| 템플릿 | 설명 |
| --- | --- |
| `fluid-sidebar` | 시스템의 반투명 배경 위에 페이지 사이드바가 있고 그 옆에 단색 콘텐츠 영역이 있는 표준 창 |
| `fluid-tray` | 시스템 트레이 또는 macOS 메뉴 막대에서 실행되며, 아이콘을 누르면 작은 패널이 열리는 애플리케이션 |
| `fluid-navbar` | 상단에는 탐색 모음이 있고 그 아래에는 페이지 사이드바와 선택한 페이지가 있는 레이아웃 |
| `fluid-list-detail` | 선택한 항목의 세부 정보 옆에 목록이 있고, 그 사이에 드래그할 수 있는 구분선이 있는 레이아웃 |
| `fluid-wizard` | 단계, 진행률 표시줄, 뒤로 및 다음 버튼으로 구성된 설정 도우미 |
| `fluid-launcher` | 전역 단축키로 다시 불러올 수 있는 Spotlight 방식의 프레임 없는 명령 실행기 |

@carousel{label="wails3 init에서 생성되는 레이아웃 템플릿"}
@image{light="/assets/fluidui/templates/fluid-sidebar-light.webp" dark="/assets/fluidui/templates/fluid-sidebar-dark.webp" alt="새 fluid-sidebar 프로젝트: 프로젝트 이름과 Home, Projects, Settings가 표시된 사이드바가 Home 페이지 옆에 배치되어 있음"}

**`fluid-sidebar`.** 선택한 페이지 옆에 페이지 사이드바를 표시합니다.
---
@image{light="/assets/fluidui/templates/fluid-tray-light.webp" dark="/assets/fluidui/templates/fluid-tray-dark.webp" alt="fluid-tray 패널: 프로젝트 이름, 실행 시간, Running 및 Notifications 스위치, Quit가 표시되어 있음"}

**`fluid-tray`.** 트레이 아이콘으로 여는 작은 패널입니다.
---
@image{light="/assets/fluidui/templates/fluid-navbar-light.webp" dark="/assets/fluidui/templates/fluid-navbar-dark.webp" alt="새 fluid-navbar 프로젝트: 검색, Help, 아바타가 있는 상단 표시줄이 페이지 사이드바와 세 가지 수치가 표시된 Overview 위에 배치되어 있음"}

**`fluid-navbar`.** 사이드바와 페이지 위를 가로지르는 상단 탐색 모음입니다.
---
@image{light="/assets/fluidui/templates/fluid-list-detail-light.webp" dark="/assets/fluidui/templates/fluid-list-detail-dark.webp" alt="새 fluid-list-detail 프로젝트: 왼쪽에는 연락처 목록이, 오른쪽에는 선택한 연락처의 세부 정보가 표시되고 그 사이에 구분선이 있음"}

**`fluid-list-detail`.** 선택한 항목 옆에 목록이 있고, 드래그할 수 있는 구분선으로 나뉩니다.
---
@image{light="/assets/fluidui/templates/fluid-wizard-light.webp" dark="/assets/fluidui/templates/fluid-wizard-dark.webp" alt="새 fluid-wizard 프로젝트의 첫 단계: 진행률 표시줄, Welcome 페이지, Back 및 Next 버튼과 함께 4단계 중 1단계가 표시되어 있음"}

**`fluid-wizard`.** 진행률 표시줄과 Back 및 Next가 있는 단계별 화면입니다.
---
@image{light="/assets/fluidui/templates/fluid-launcher-light.webp" dark="/assets/fluidui/templates/fluid-launcher-dark.webp" alt="fluid-launcher 창: 명령 목록 위에 검색 필드가 있고, Ctrl+Shift+Space를 누르면 창이 다시 나타난다는 안내가 표시되어 있음"}

**`fluid-launcher`.** 전역 단축키로 다시 불러올 수 있는 명령 실행기입니다.
@end

각 프로젝트의 README에는 무엇이 어디에 있으며 무엇을 먼저 변경해야 하는지 설명되어 있습니다.

## FluidUI 업데이트

업데이트하려면 `go install github.com/wailsapp/wails/v3/cmd/wails3@latest`를 다시 실행하세요. 렌더러는 툴킷의 나머지 구성 요소와 마찬가지로 릴리스에 포함됩니다.

다음: [다시 빌드할 때 상태 유지](/experimental/fluidui/rebuild-state/).
