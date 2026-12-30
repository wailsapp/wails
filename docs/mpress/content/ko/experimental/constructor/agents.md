---
title: "AI 에이전트와 작업하기"
description: "AI 에이전트가 뷰를 편집하고 검사하며 살펴보고, 자신이 빌드한 요소를 누르게 합니다."
slug: "experimental/constructor/agents"
sourcePath: "experimental/constructor/agents.md"
---

뷰, 컴포넌트, 테마 및 데이터는 일반 파일이므로 에이전트도 이 가이드의 모든 작업을 수행할 수 있으며, 각 프로젝트에는 그 방법을 설명하는 `AGENTS.md`이 포함되어 있습니다. 변경 과정을 지켜볼 수 있도록 애플리케이션을 계속 실행하고, "새 컴포넌트를 사용하여 알림 섹션 추가"와 같은 변경을 요청해 보세요. [튜토리얼: AI 에이전트로 빌드하기](/experimental/fluidui/agent-tutorial/)에서는 지켜보는 동안 Constructor에서 컴포넌트를 빌드하는 과정을 포함해 단계별로 안내합니다.

@image{light="/assets/constructor/agent-wizard-light.webp" dark="/assets/constructor/agent-wizard-dark.webp" alt="에이전트가 새 컴포넌트를 빌드할 때의 마지막 단계: Claude Code에 Constructor를 추가하는 명령, 다른 에이전트용 MCP 서버 및 요청할 내용" expand}

## 에이전트가 사용할 수 있는 도구

에이전트는 사용자가 사용할 수 있는 것과 동일한 도구를 사용합니다.

```sh
wails3 edit list --json       # every component, property and theme token
wails3 edit check --json      # problems, naming the node and property at fault
wails3 edit shot --out a.png  # a picture of the view; add --height 900 for a long one
```

MCP를 지원하는 에이전트는 `wails3 mcp`을 사용하여 이 작업을 직접 수행할 수 있습니다. 에이전트가 이를 시작하며, 시작된 폴더 안에서만 작동하므로 해당 폴더에 추가하세요.

```sh
claude mcp add wails -- wails3 mcp      # Claude Code
codex mcp add wails -- wails3 mcp       # Codex
```

다른 에이전트에는 `{ "mcpServers": { "wails": { "command": "wails3", "args": ["mcp"] } } }`을 사용합니다. 터미널에서 직접 실행하면 `wails3 mcp`은 대신 사용 가능한 포트에서 Streamable HTTP를 제공하고 주소와 토큰을 출력합니다. `--stdio`과 `--http`은 방식을 선택하고, `--port`는 포트를 설정하며, `--root`는 작업을 허용할 폴더를 설정합니다.

여기에는 34 도구가 있습니다. 그중 14개는 뷰용입니다. `wails_view_catalog`, `wails_view_files`, `wails_view_read`, `wails_view_write`, `wails_view_check`, `wails_view_shot`, `wails_view_add_property`, `wails_view_add_action`, `wails_view_method_read`, `wails_view_method_write`, `wails_view_file_read`, `wails_view_file_write`, `wails_view_remove_property` 및 `wails_view_remove_action`입니다. 8개는 데이터 객체용이며 아무것도 컴파일하지 않습니다. `wails_data_list`, `wails_data_read`, `wails_data_new`, `wails_data_add_field`, `wails_data_rename_field`, `wails_data_remove_field`, `wails_data_scaffold` 및 `wails_data_add_hook`입니다. 12개는 프로젝트를 만들고 실행합니다. `wails_project_templates`, `wails_project_init`, `wails_project_inspect`, `wails_project_shot`, `wails_project_doctor`, `wails_project_task_list`, `wails_project_task_run`, `wails_project_build`, `wails_project_dev_start`, `wails_project_generate_bindings`, `wails_job_status` 및 `wails_job_stop`입니다. `wails_project_shot`은 실제 값을 사용하여 애플리케이션 전체를 그리는 반면, `wails_view_shot`은 뷰 하나를 그리고 바인딩된 속성의 이름을 표시합니다.

각 쓰기 작업은 `views/`에 반영되므로 실행 중인 애플리케이션이 다시 그려지고 작업 내용도 이미 저장됩니다. 에이전트는 검증되지 않는 파일을 거치는 경우가 많으므로 `wails_view_write`은 그런 파일도 작성하고, `wails_view_check`와 마찬가지로 `ok` 및 `problems`을 반환합니다. 쓰기 작업에는 세션 토큰이 필요하며, `wails3 mcp`가 지침을 통해 에이전트에 이 토큰을 제공합니다. 직접 선택하려면 `WAILS_MCP_TOKEN`을 설정하세요.

## 에이전트가 실행 중인 앱을 사용하도록 허용하기

에이전트가 실행 중인 애플리케이션도 보고 사용할 수 있게 하려면 루프백 주소를 지정하여 시작하세요.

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

그러면 에이전트는 `inspect`, `screenshot` 및 `input`을 위해 `http://127.0.0.1:8765/mcp`에 연결하고, 방금 빌드한 요소를 누른 다음 컴포넌트 이벤트가 도착하는 것을 확인할 수 있습니다. [스크린샷과 AI 에이전트](/experimental/fluidui/agents/)에 나온 것처럼 Go에서 생성한 창에도 이 기능이 작동합니다.

### 포트가 활성화되는 경우

일반적인 `wails3 dev`에서는 해당 주소를 설정하지 않는 한 이 기능이 꺼져 있습니다. 컴퓨터의 어떤 프로그램에서든 접근할 수 있기 때문입니다. Constructor에서 실행하면 Preview와 검사가 이 기능을 사용하므로 해당 실행 중에는 활성화됩니다. `127.0.0.1`의 사용 가능한 포트에서만 수신 대기하며 Console에 주소가 출력됩니다. 빌드된 애플리케이션에는 이 기능이 절대 포함되지 않습니다.

## 지켜보는 동안 빌드되는 컴포넌트

에이전트는 뷰를 작성하는 것처럼 `wails_view_write`을 사용하여 컴포넌트 파일을 작성할 수 있습니다. 대신 에이전트가 컴포넌트를 빌드하는 과정을 지켜보고 마음에 들지 않는 변경을 실행 취소하려면 Library에서 <strong>새 컴포넌트…</strong>를 선택한 다음 <strong>에이전트에게 빌드 요청</strong>을 선택하세요. 마지막 단계에서는 Constructor를 Claude Code에 추가하는 명령, 다른 에이전트용 JSON 형식의 동일한 서버 및 에이전트에 요청할 내용을 제공합니다. 열려 있는 컴포넌트에서 이 단계를 다시 표시하려면 Component Editor의 <strong>에이전트에게 요청…</strong>을 선택하세요.

### 에이전트에 제공되는 도구

그러면 Constructor는 마법사 또는 컴포넌트가 열려 있는 동안 이 컴퓨터에서만 `http://127.0.0.1:8766/mcp`을 수신 대기하며, 해당 포트가 사용 중이면 사용 가능한 포트를 사용합니다. 명령에 포함된 토큰이 필요하며 이 토큰은 보관되므로 명령은 한 번만 필요합니다. 에이전트에는 다음 도구가 제공되지만 사용자의 마우스, 키보드 또는 닫기 버튼은 제공되지 않습니다.

| 도구 | 기능 |
| --- | --- |
| `component_get` | 열려 있는 컴포넌트: 이름, 파일, 저장 여부, 속성, 이벤트, 트리, `ok` 및 `problems` |
| `component_create`, `component_open` | `clone`을 사용하여 특정 유형에서 새 컴포넌트를 시작하거나 프로젝트의 컴포넌트 중 하나를 열기 |
| `component_catalog` | 컴포넌트의 기반으로 사용할 수 있는 항목과, `type`을 지정한 경우 해당 항목의 속성, 옵션 및 이벤트 |
| `component_set_tree`, `component_set_node` | 전체 트리를 교체하거나 한 노드의 `props`, `style` 또는 `children` 변경 |
| `component_set_props` | 레이블, 설명, Library 섹션, 속성 및 이벤트 |
| `component_expose` | 각 사용자가 자신이 정한 이름으로 노드의 속성을 설정할 수 있게 하거나, 노드의 이벤트를 컴포넌트의 이벤트 중 하나로 변환 |
| `component_preview` | 라이트 및 다크 모드에서의 캔버스와 모든 상태 이미지 |
| `component_save` | `views/components/<name>.component.json`을 작성하되 로드할 수 없는 내용은 거부 |
| `component_delete` | 하나를 삭제하되, 무언가가 사용 중이면 `inline_uses`이 true인 경우를 제외하고 거부 |

각 변경은 실행 취소 한 단계에 해당하며, `component_save` 전까지는 프로젝트에 아무것도 반영되지 않습니다.

다음: [배경, shadcn 가져오기, 모션, 창 및 빌드](/experimental/constructor/more/).
