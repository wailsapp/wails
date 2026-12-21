---
title: "명령어 참조"
description: "FluidUI 프로젝트를 위한 모든 wails3 명령어와 업데이트 방법입니다."
slug: "experimental/fluidui/reference"
sourcePath: "experimental/fluidui/reference.md"
---

## 명령어

| 명령어 | 기능 |
| --- | --- |
| `wails3 init -n <name> -t fluid-starter` | [애플리케이션 만들기](/experimental/fluidui/#create-an-application)에서처럼 Go로 프로젝트를 만듭니다. 다른 모양을 사용하려면 `--look australis`를 추가하고, 저장소를 생성하지 않으려면 `--no-git`을 추가합니다. |
| `wails3 init -n <name> -t fluid-sidebar` | [레이아웃으로 시작하기](/experimental/fluidui/#start-from-a-layout)에서처럼 `fluid-sidebar`, `fluid-tray`, `fluid-navbar`, `fluid-list-detail`, `fluid-wizard` 또는 `fluid-launcher` 레이아웃으로 프로젝트를 만듭니다. |
| `wails3 init -n <name> -t fluid-motion` | 모든 종류의 애니메이션이 포함된 하나의 `main.go`인 모션 둘러보기를 만듭니다. |
| `wails3 init -n <name> -t fluid-components` | Go에서 복사해 사용할 수 있도록 [모든 컴포넌트](/experimental/fluidui/components/)를 실제로 보여 주는 컴포넌트 갤러리를 만듭니다. |
| `wails3 init -n <name> -t demo-notes` | `demo-notes`, `demo-tasks`, `demo-dashboard`, `demo-chat`, `demo-gallery` 또는 `demo-settings` 예제를 만듭니다. 각 예제에는 샘플 데이터와 살펴볼 내용을 설명하는 README가 포함됩니다. |
| `wails3 init -l --json` | 템플릿을 JSON 형식으로 나열합니다. |
| `wails3 docs` | 브라우저에서 Wails 문서의 첫 애플리케이션 가이드를 엽니다. |
| `wails3 dev` | Run과 마찬가지로 라이브 리로드를 사용해 실행합니다. 프로젝트당 한 번만 실행할 수 있습니다. 다시 빌드해도 앱의 상태는 유지됩니다. `--fresh`는 아무 상태도 유지하지 않으며, `n`를 누른 다음 Enter를 누르면 상태를 유지하지 않고 한 번 다시 시작합니다. [다시 빌드할 때 상태 유지하기](/experimental/fluidui/rebuild-state/)를 참조하세요. |
| `wails3 build` | 애플리케이션을 빌드합니다. |
| `wails3 package` | `.app`, 설치 프로그램 또는 Linux 패키지를 만듭니다. |
| `wails3 shot` | 표시되는 창 없이 첫 번째 창을 `shot.png`에 렌더링합니다. 화면 밖의 실제 창이 사용 가능한 그래픽 장치에서 디스플레이 배율로 이미지를 캡처합니다. `--out`, `--dark`, `--width` 및 `--height`는 선택 사항이며, `--view <file>`는 프로젝트를 실행하지 않고 뷰를 렌더링합니다. |
| `wails3 mcp` | 프로젝트 MCP 서버를 실행합니다. `wails3 edit data`와 같은 작업을 수행하는 뷰 도구 및 `wails_data_*` 도구를 비롯한 34 도구를 제공합니다. |

뷰와 Constructor용 명령어는 [Constructor 명령어](/experimental/constructor/commands/)에 있습니다.

## FluidUI 업데이트

업데이트하려면 `go install github.com/wailsapp/wails/v3/cmd/wails3@latest`를 다시 실행하세요. 렌더러는 툴킷의 나머지 부분과 마찬가지로 릴리스에 포함됩니다.

다음: [알려진 제한 사항](/experimental/fluidui/what-to-expect/).
