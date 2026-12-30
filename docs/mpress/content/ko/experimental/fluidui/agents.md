---
title: "스크린샷과 AI 에이전트"
description: "AI 에이전트는 실행 중인 애플리케이션을 검사하고 스크린샷을 찍고 조작할 수 있으며, 화면 없이도 창을 그릴 수 있습니다."
slug: "experimental/fluidui/agents"
sourcePath: "experimental/fluidui/agents.md"
---

지금까지 만든 것은 모두 하나의 Go 파일에 있으므로 에이전트도 작업할 수 있습니다. 각 프로젝트에는 실행 방법, 위젯을 찾는 방법, 요소와 바인딩의 작동 방식을 설명하는
`AGENTS.md`이 포함되어 있습니다. "노트 아래에 단어 수를 추가해 줘"와 같은 변경을 요청해 보세요.
[튜토리얼: AI 에이전트로 빌드하기](/experimental/fluidui/agent-tutorial/)에서는 애플리케이션 생성부터 컴포넌트 추가와 에이전트가 만든 항목 누르기까지, 에이전트를 연결하는 과정을 안내합니다.

@image{light="/assets/fluidui/agent-light.webp" dark="/assets/fluidui/agent-dark.webp" alt="show_input을 켠 상태로 작업 중인 에이전트: 이름 필드에 있는 에이전트의 포인터와 창 아래에 표시된 에이전트가 입력한 문자" expand}

## 스크린샷 찍기

에이전트도 사용자와 같은 방식으로 작업 결과를 확인합니다.

```sh
wails3 shot                  # draw the first window to shot.png
wails3 shot --dark           # the same in dark mode
wails3 shot --width 800 --height 900 --out tall.png
```

@image{light="/assets/fluidui/wails3-shot-light.webp" dark="/assets/fluidui/wails3-shot-dark.webp" alt="화면에 창을 표시하지 않고 wails3 shot이 그린 시작 애플리케이션" expand}

`wails3 shot`은 보이는 창 없이 프로젝트를 빌드하고 실행한 다음 첫 번째 창을 그리고 종료하므로 터미널과 가상 머신에서도 작동합니다. 화면 밖에 있는 실제 창이 소프트웨어 장치를 포함해 사용 가능한 그래픽 장치에서 디스플레이 배율로 이미지를 캡처합니다. 빌드 오류는 텍스트로 반환됩니다. 첫 프레임을 표시하므로 속성에는 `main`이 지정한 값이 들어 있고 어떤 버튼도 눌리지 않은 상태입니다. 상태를 확인하려면 `app.Run` 전에 속성을 설정하세요.

## 에이전트 연결하기

`wails3 mcp`은 프로젝트 작업을 위해 에이전트가 직접 시작하는 MCP 서버입니다. 템플릿으로 프로젝트를 만들고 그리며 뷰와 데이터 파일을 편집합니다. 이 서버는 해당 폴더 안에서만 작동하므로 에이전트가 작업할 폴더에 추가하세요.

```sh
claude mcp add wails -- wails3 mcp      # Claude Code
codex mcp add wails -- wails3 mcp       # Codex
```

다른 에이전트에서는 `{ "mcpServers": { "wails": { "command": "wails3", "args": ["mcp"] } } }`을 사용합니다.
서버가 에이전트에 자체 토큰을 직접 제공합니다. Go 프로젝트용 도구로는 템플릿을 나열하는 `wails_project_templates`, 템플릿 중 하나로 프로젝트를 만드는 `wails_project_init`, 그리고 그림도 함께 반환하는 `wails3 shot`인 `wails_project_shot`이 있습니다. 나머지는 [AI 에이전트로 작업하기](/experimental/constructor/agents/)에서 확인할 수 있습니다.

## 실행 중인 애플리케이션 사용하기

실행 중인 애플리케이션도 사용하려면 에이전트가 해당 애플리케이션에 연결할 수 있는 루프백 주소가 필요합니다.
이 주소는 데스크톱용이며, iOS 앱은 루프백 주소를 제공하지 않습니다.

@tabs{sync-key="platform"}
[macOS]
```sh
WAILS_FLUIDUI_MCP=127.0.0.1:8765 wails3 dev
```

[Windows]
PowerShell에서는 다음과 같이 실행합니다.

```powershell
$env:WAILS_FLUIDUI_MCP = "127.0.0.1:8765"; wails3 dev
```

[Linux]
```sh
WAILS_FLUIDUI_MCP=127.0.0.1:8765 wails3 dev
```

@end

### 애플리케이션 서버 추가하기

그러면 창이 열린 뒤 `http://127.0.0.1:8765/mcp`에서 [MCP](https://modelcontextprotocol.io)를 제공하며, 로그에도 이 사실이 표시됩니다. 에이전트에 추가하세요.

```sh
claude mcp add --transport http app http://127.0.0.1:8765/mcp   # Claude Code
codex mcp add app --url http://127.0.0.1:8765/mcp               # Codex
```

### 실행 중인 애플리케이션용 도구

서버는 에이전트에 다음 도구를 제공합니다.

| 도구 | 기능 |
| --- | --- |
| `inspect` | 모든 위젯에 대해 지정한 ID, 종류, 텍스트, 화면상의 위치와 포커스됨, 숨겨짐 또는 비활성화됨 여부를 제공합니다. 스크롤 영역은 `scroll_x`, `scroll_y` 및 `scrolling`도 제공하며, `settled`은 부드러운 스크롤이 아직 움직이는 중인지 나타냅니다. |
| `input` | 사람이 하는 순서대로 클릭, 스크롤, 키 입력 및 텍스트 입력을 수행합니다. 응답은 간략합니다. 아래 내용을 참조하세요. |
| `screenshot` | GPU가 그린, 창에 표시되는 내용 |
| `view_trace` | 그 결과 발생한 이벤트, 동작 및 변경된 각 속성 |
| `show_input` | 위 그림처럼 스크린샷과 녹화에 나타나도록 에이전트의 포인터, 클릭 및 창에 입력한 키를 그립니다. |
| `logs` | 브라우저 콘솔에 표시되는 것과 같은 애플리케이션 로그. 아래 내용을 참조하세요. |
| `frame_timing` | 창이 얼마나 부드럽게 그려졌는지 보여 줍니다. 아래 내용을 참조하세요. |
| `start_video`, `stop_video` | 창 녹화 |
| `list_properties`, `get_property`, `set_property` | 이름이 지정된 속성을 읽고 변경합니다. 아래 내용을 참조하세요. |
| `windows`, `select_window`, `raise_window` | 열린 창, 다른 도구가 작업할 창 및 해당 창을 앞으로 가져오라는 요청. 아래 내용을 참조하세요. |
| `close_window` | 닫기 버튼을 누른 것처럼 창에 닫기를 요청합니다. |
| `add_components`, `replace_components` | 실험을 위해 메모리에 있는 위젯만 변경하므로 다시 시작하면 변경 사항이 사라집니다. |

### 입력 응답

`input`은 클릭할 때마다 약 58 KB였던 전체 트리 대신 `ok`, `focused`(포커스된 위젯의 ID), `viewport` 및 `settled`로 응답합니다. 또한 마지막 `inspect` 또는 `changed`/`full` 응답 이후 상태나 경계가 달라진 위젯을 받으려면 `"inspect": "changed"`을 설정하세요. 사라진 ID는 `removed`으로 받으며, 모든 위젯을 받으려면 `"inspect": "full"`을 사용합니다.
`add_components`와 `replace_components`도 같은 옵션을 사용하며 기본값은 `changed`입니다.
부드러운 스크롤은 여러 프레임에 걸쳐 애니메이션으로 처리됩니다. 스크롤하는 `input` 배치는 최대 3초 동안 스크롤이 멈출 때까지 기다린 후 응답하므로, `bounds`에는 위젯의 실제 위치가 들어가고 `settled`은 스크롤이 멈췄는지 나타냅니다.

### 숨겨진 창

다른 창에 가려지거나 최소화된 창은 그리기를 중단할 수 있습니다. GNOME을 비롯한 Wayland 컴포지터는 숨겨진 창에 프레임을 보내지 않으며, 창은 그릴 때만 업데이트되기 때문입니다.
약 2초 동안 프레임이 없으면 `inspect`, `list_properties`, `get_property` 및 `frame_timing`은 마지막으로 그린 프레임을 바탕으로 `"stale": true` 및 `last_frame_age_ms`과 함께 응답합니다. `input` 및 `screenshot`처럼 프레임이 필요한 도구는 30초 동안 기다리지 않고 "the window isn't drawing" 오류로 즉시 실패합니다. 창이 다시 보이게 하면 도구가 다시 작동합니다. `raise_window`은 창 시스템에 창을 올리고 포커스를 맞추도록 요청할 뿐이며, 컴포지터가 거부할 수도 있습니다. Wayland의 GNOME은 프로그램의 포커스 요청을 무시하지만 도구는 요청했다고 응답합니다. 창이 앞으로 나오지 않으면 직접 앞으로 가져오세요.

Linux에서는 트레이 아이콘으로 표시하는 창처럼 숨김 상태로 생성된 창은 처음 표시될 때까지 콘텐츠가 없으므로, 그때까지는 `windows`에 해당 창이 나열되지 않습니다.

### 사용 중인 주소

이전 실행이 아직 주소를 점유하고 있으면 로그에 즉시 표시되며, 창은 해당 실행이 종료될 때까지 최대 30초 동안 기다립니다. 이전 실행이 중지되기 전에 새 빌드를 시작하는 `wails3 dev`에는 이 동작이 필요합니다.

### 클립보드

`WAILS_FLUIDUI_MCP`에서는 테스트가 사용자의 데이터를 건드리지 않도록 각 창의 클립보드가 에이전트 세션 전용으로 분리됩니다. 애플리케이션 안에서 복사하고 붙여 넣는 것은 작동하지만 다른 프로그램에서 복사한 텍스트를 붙여 넣어도 아무 동작도 하지 않습니다. 시스템 클립보드를 대신 사용하려면 `WAILS_FLUIDUI_MCP_CLIPBOARD=system`을 설정하세요.

### 다시 빌드하기

`wails3 dev`에서 저장할 때마다 애플리케이션이 같은 주소에서 다시 시작되며 속성과 입력했던 내용이 복원됩니다.

### 속성

`list_properties`은 애플리케이션에서 이름이 지정된 속성을 각각의 Go 타입 및 값과 함께 나열하고, `get_property`은 속성 하나를 읽습니다. 다시 빌드할 때 유지되는 이름으로는 필드 `name`에 바인딩된 속성의 `name.value` 등이 있습니다. [다시 빌드해도 상태 유지하기](/experimental/fluidui/rebuild-state/)를 참조하세요. `set_property`은 애플리케이션 실행 중에 컨트롤처럼 속성 하나를 변경하므로 여기에 바인딩된 항목도 그에 따라 변경됩니다. 값은 `"Ada"` 또는 `5`처럼 속성 타입의 JSON이며, 타입이 잘못된 값은 거부됩니다. `fluidui.Nav`은 `"settings"`과 같은 위치 또는 전체 기록인 `{"entries": ["home", "settings"], "at": 1}`을 받습니다. 비밀 값은 값 없이 나열되며 읽거나 변경할 수 없습니다. `view_trace`은 각 변경 사항을 `set from outside`으로 표시합니다.

### 로그

`logs`은 첫 번째 창이 열린 이후 애플리케이션이 Go의 `log` 패키지로 기록한 내용을 브라우저 콘솔에 표시되는 것처럼 반환합니다. 여기에는 slog의 기본 로거와 툴킷 자체 메시지도 포함됩니다. 새 내용만 읽으려면 마지막 응답의 `next`를 `since`으로 전달하세요. stderr에 직접 기록된 내용이나 Wails 애플리케이션 로거처럼 자체 핸들러가 있는 로거의 내용은 확인하지 못합니다. 이러한 내용도 읽게 하려면 `slog.Default()`을 통해 기록하세요. 마지막 2000줄이 유지됩니다.

### 프레임 타이밍

`frame_timing`는 창이 얼마나 부드럽게 그려지는지 측정합니다. `"reset": true`로 호출하고 측정할 동작(긴 목록 스크롤, 페이지 열기)을 수행한 다음 다시 호출하세요. 화면을 변경한 각 프레임에 대해 이전 프레임 이후의 시간과 해당 프레임에 소요된 CPU 시간을 밀리초 단위의 p50, p95, p99 및 최댓값으로 보고하며, 60, 120, 144 Hz에서 한 번의 새로 고침보다 느린 프레임의 비율도 보고합니다. 에이전트가 연결되어 있는 동안에는 창이 아무것도 변경하지 않는 프레임도 디스플레이보다 빠르지 않은 일정한 속도로 그립니다. 이러한 프레임은 초당 프레임 수에는 포함되지만 시간 통계에는 포함되지 않습니다. 에이전트 자체의 입력은 다음 프레임에서 처리되므로 클릭 후 첫 번째 변경은 해당 프레임을 기다립니다. 따라서 단일 클릭보다는 프레임을 연속으로 그리는 스크롤과 애니메이션을 측정하세요. GPU 자체의 처리 시간은 측정하지 않습니다.

### 접근

일반 `wails3 dev`에서는 이 기능이 꺼져 있습니다. 컴퓨터의 어떤 프로그램이든 해당 주소에 접근할 수 있고, 빌드된 애플리케이션에서는 이 기능을 아예 제공할 수 없기 때문입니다.

다음: [AI 에이전트로 빌드하기 튜토리얼](/experimental/fluidui/agent-tutorial/).
