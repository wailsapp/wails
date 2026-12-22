---
title: "튜토리얼: AI 에이전트와 함께 빌드하기"
description: "코딩 에이전트를 Wails에 연결하고, 애플리케이션을 만들고 구성 요소를 추가하게 한 다음, 에이전트가 만든 것을 직접 누르게 합니다."
slug: "experimental/fluidui/agent-tutorial"
sourcePath: "experimental/fluidui/agent-tutorial.md"
---

이 튜토리얼에서는 코딩 에이전트가 작업하고 사용자는 그 과정을 지켜봅니다. 에이전트는 애플리케이션을 만들고,
그린 결과를 살펴본 뒤 구성 요소를 추가하여 세 번 사용하고, 실행 중인 애플리케이션의
버튼을 누릅니다. 후반부에는 뷰로 구성된 프로젝트에 구성 요소를 추가합니다. 먼저 파일로
추가한 다음, 사용자가 지켜보는 가운데 Constructor에서 추가합니다.

@image{light="/assets/fluidui/agent-tutorial-light.webp" dark="/assets/fluidui/agent-tutorial-dark.webp" alt="이 튜토리얼에서 에이전트가 빌드하는 애플리케이션: 하나의 구성 요소로 만든 세 개의 타일 위 인사말 양식" expand}

약 20분이 걸립니다. 다음이 필요합니다.

- [활성화하기](/experimental/fluidui/#turn-it-on)에 설명된 대로 FluidUI를 켠 상태로 설치된 `wails3`이 필요합니다.
  `wails3 doctor` 검사를 통과해야 합니다.
- [MCP](https://modelcontextprotocol.io)를 지원하는 에이전트가 필요합니다. 여기의 명령은
  [Claude Code](https://claude.com/claude-code)용이며, Codex 및 일반적인 JSON 구성을 읽는
  모든 에이전트에 해당하는 명령도 함께 제공합니다.

## 세 가지 서버

에이전트는 세 가지 MCP 서버를 통해 Wails에 접근합니다. 이 튜토리얼에서 모두 사용합니다.

| 서버 | 시작 방법 | 에이전트가 서버로 하는 작업 |
| --- | --- | --- |
| `wails3 mcp` | 에이전트가 시작 | 프로젝트를 만들고 그리고, 뷰·구성 요소·데이터 파일을 편집하고, 빌드 |
| 실행 중인 애플리케이션 | `WAILS_FLUIDUI_MCP=127.0.0.1:8765 wails3 dev` | 위젯을 확인하고, 클릭하고 입력하며, 스크린샷을 찍고, 발생한 결과를 확인 |
| Constructor | **새 구성 요소**를 선택한 다음 **에이전트에게 빌드 요청**을 선택 | 사용자가 지켜보는 동안 Component Editor에서 구성 요소를 빌드하며, 각 단계마다 실행 취소 가능 |

에이전트는 모든 새 프로젝트에 포함된 `AGENTS.md`도 읽습니다. 이 파일은 해당 종류의
프로젝트에 관한 안내서로, 프로젝트 실행 방법, 위젯·상태·구성 요소의 작동 방식, 각 도구의
용도를 설명합니다. 그 옆의 `CLAUDE.md`는 Claude Code가 이 파일을 참조하도록 합니다.

이 서버들은 `mcp` 태그로 빌드된 웹 애플리케이션용인 [LLM Control (MCP)](/guides/mcp-service/) 서버와는 다릅니다.

## 1. `wails3 mcp` 연결하기

### 서버 추가하기

에이전트가 작업할 폴더를 만들고 그 폴더에 서버를 추가합니다.

```sh
mkdir agent-apps
cd agent-apps
claude mcp add wails -- wails3 mcp
```

### 다른 에이전트

Codex에서는 `codex mcp add wails -- wails3 mcp`을 사용합니다. 다른 에이전트에는 다음 구성을 사용합니다.

```json
{ "mcpServers": { "wails": { "command": "wails3", "args": ["mcp"] } } }
```

### 연결 확인하기

연결되는지 확인합니다.

```sh
claude mcp list
```

```text
wails: wails3 mcp - ✔ Connected
```

### 작동 범위와 토큰

에이전트는 현재 작업 중인 폴더에서 서버를 시작하며, 서버는 해당 폴더 안에서만
작동합니다. 에이전트가 연결할 때 읽는 서버 지침에는 토큰이 들어 있습니다. 에이전트는 무언가를
변경하거나 프로세스를 시작하는 각 도구에 이 토큰을 `token`로 전송합니다. 읽거나 그리기만
하는 도구에는 토큰이 필요하지 않습니다. 사용자가 토큰을 복사할 필요는 없습니다.

`claude mcp add`은 이 폴더에서만 서버를 유지합니다. `--scope project`을 사용하면 대신
폴더를 여는 모든 사용자를 위해 `.mcp.json`에 기록합니다. 그러면 Claude Code는 이 폴더에서
`claude`를 시작하고 승인할 때까지 서버를 "승인 대기 중"으로 표시합니다.

## 2. 애플리케이션을 만들게 하기

### 애플리케이션 요청하기

`agent-apps`에서 에이전트를 시작하고 다음과 같이 요청합니다.

```text
Use the wails MCP server to make a native Wails application called pulse. It has a
greeting form, and under it two tiles: Visits 1,204 and Sign-ups 87. Show me a picture.
```

### 에이전트가 호출하는 항목

에이전트가 무엇을 호출하는지 살펴봅니다.

1. `wails_project_templates`은 템플릿을 나열합니다. `native`로 표시된 템플릿은 웹 프런트엔드 없이
   GPU에서 그려집니다. `fluid-starter`은 빈 템플릿이며, `fluid-sidebar` 및 `fluid-tray` 같은 여섯 가지
   레이아웃은 애플리케이션의 기본 형태가 이미 배치된 상태로 시작합니다.
2. `name: pulse` 및 `template: fluid-starter`와 함께 `wails_project_init`을 사용하면
   `agent-apps/pulse`을 만들고 그 안의 내용을 반환합니다.
3. 에이전트는 `pulse/AGENTS.md` 및 `main.go`을 읽고 자체 파일 도구로 `main.go`을 변경합니다.
   전체 인터페이스가 이 파일 하나에 들어 있습니다.
4. `wails_project_shot`은 화면에 창을 표시하지 않고 애플리케이션을 빌드하여 첫 번째 창을 그린 뒤,
   그 이미지를 반환합니다. 빌드에 실패하면 대신 파일과 줄이 각각 포함된 컴파일러 메시지가
   반환되며, 에이전트는 코드를 수정한 후 다시 시도합니다.

### 창 크기와 이미지

스타터의 창 크기는 420 × 220이며, 캡처에는 그 안에 들어가는 부분만 표시됩니다. 첫 번째 이미지에서는
타일이 잘리거나 눌려 보일 수 있으며, 에이전트는 `AGENTS.md`의 지침에 따라 `FluidUIWindowOptions`에서
`Width`와 `Height`을 늘립니다. 560 × 300이면 양식과 타일 한 줄이 들어갑니다.
이미지는 디스플레이 배율에 맞춰 그려집니다. Retina Mac에서는 1120 × 600이고,
배율이 100%인 디스플레이에서는 560 × 300입니다.

대신 웹 애플리케이션을 만들었다면 기본 템플릿을 선택한 것입니다. `fluid-starter`을 이름으로 지정하여 요청합니다.

## 3. 구성 요소 추가하기

### 변경 요청하기

동일한 인터페이스 부분을 두 번 이상 사용해야 하는 변경을 요청합니다.

```text
Make the tile a component, and add a third one: Revenue £3,420.
```

### Go의 구성 요소

Go에서 구성 요소는 `Element`을 반환하는 함수입니다. `AGENTS.md`에 방법이 나와 있으므로
에이전트는 다음과 같은 함수를 작성합니다.

```go
// statTile is a caption over a large number.
func statTile(id, caption string, value fluidui.Ref[string]) fluidui.Element {
	return fluidui.Card(
		fluidui.Text(caption).ID(id+"-caption").FontSize(12).Muted(),
		fluidui.Text("").ID(id+"-value").BindText(value).FontSize(28).Weight(700),
	).ID(id).Gap(4).Padding(16).Grow(1).Basis(fluidui.Px(0))
}
```

```go
visits, signups, revenue := fluidui.NewProperty("1,204"), fluidui.NewProperty("87"), fluidui.NewProperty("£3,420")
fluidui.FlexRow(
	statTile("visits", "Visits", visits),
	statTile("signups", "Sign-ups", signups),
	statTile("revenue", "Revenue", revenue),
).ID("tiles").Gap(12)
```

### 재사용할 수 있는 이유

두 가지 특성 덕분에 재사용할 수 있습니다. 창 안의 ID는 고유해야 하므로 내부의 모든 ID는
전달받은 ID로 시작합니다. 따라서 두 번째 타일의 숫자는 `signups-value`입니다. 또한 값을
`fluidui.Ref`로 받으므로 속성이 구성 요소를 제어합니다. 작업에서 `revenue`을 설정하면 타일에도
반영됩니다. `Grow(1).Basis(fluidui.Px(0))`은 세 타일이 행을 같은 비율로 나누게 합니다.

`wails_project_shot`은 이 페이지 위쪽의 이미지와 같은 결과를 너비가 560인 창에 표시합니다.
더 좁은 창에서는 "£3,420"이 줄바꿈되므로 에이전트가 창을 다시 넓힙니다.

## 4. 실행 중인 애플리케이션을 사용하게 하기

캡처는 첫 번째 프레임일 뿐입니다. 버튼을 누르려면 에이전트가 접근할 수 있는 루프백 주소에서
애플리케이션이 실행 중이어야 합니다. 별도의 터미널에서 `agent-apps/pulse`으로 이동한 후 다음을 실행합니다.

@tabs{sync-key="platform"}
[macOS]
```sh
WAILS_FLUIDUI_MCP=127.0.0.1:8765 wails3 dev
```

[Windows]
PowerShell에서 다음을 실행합니다.

```powershell
$env:WAILS_FLUIDUI_MCP = "127.0.0.1:8765"; wails3 dev
```

[Linux]
```sh
WAILS_FLUIDUI_MCP=127.0.0.1:8765 wails3 dev
```

@end

### 실행 중인 애플리케이션에 연결하기

창이 열리면 로그에 `View automation: http://127.0.0.1:8765/mcp`이 표시됩니다. `agent-apps`에서
해당 서버를 에이전트에 추가합니다.

```sh
claude mcp add --transport http app http://127.0.0.1:8765/mcp
```

Codex에서는 `codex mcp add app --url http://127.0.0.1:8765/mcp`을 사용합니다. 새 서버를 인식하도록 에이전트를
다시 시작한 후 다음과 같이 요청합니다.

```text
In the running app, type Ada in the name field, press Greet, and show me the window.
```

### 에이전트가 하는 작업

에이전트는 `inspect`을 호출하여 모든 위젯의 ID와 위치를 가져온 다음, 사람처럼 `input`을 사용해 필드를 클릭하고
입력한 뒤 **인사하기**를 클릭합니다. `view_trace`은 이로 인해 발생한 필드 변경과 버튼 작업,
그리고 인사말이 "누구신가요?"에서 "안녕하세요, Ada"로 바뀐 것을 보여 줍니다.
`screenshot`는 화면에 표시된 현재 창을 반환합니다.

### 저장할 때 다시 빌드

`main.go`을 저장할 때마다 애플리케이션을 다시 빌드하여 같은 주소에서 재시작하고,
입력했던 내용을 복원합니다. 재시작 중에 도구 호출이 실패하면 에이전트가 다시 시도합니다.
에이전트의 작업을 확인하려면 먼저 `show_input`을 호출하도록 요청합니다. 그러면 스크린샷에
포인터와 클릭한 위치, 입력한 내용이 표시됩니다.

`WAILS_FLUIDUI_MCP`을 설정하지 않으면 아무것도 수신 대기하지 않으며, 빌드된 애플리케이션에서는 이를 제공할 수 없습니다.

## 5. 뷰 프로젝트의 컴포넌트

뷰로 구성된 프로젝트는 JSON 파일로 인터페이스를 기술합니다. Constructor는 이 파일을 편집하고, 실행 중인 애플리케이션은 파일이 변경될 때마다 화면을 다시 그립니다. 여기서 컴포넌트는 `views/components/`에 있는 파일이며 Constructor의 라이브러리에 표시됩니다. 다음과 같이 요청하세요.

```text
Make a views project called stats with a component stat-tile, a caption over a number.
Use it twice on the home view, for Visits 1,204 and Sign-ups 87, and show me.
```

### 컴포넌트 파일 작성하기

에이전트는 `template: views-blank`을 사용해 `wails_project_init`을 호출하고, 컴포넌트 파일을 설명하는 새 `AGENTS.md`을 읽은 다음, `wails_view_write`을 사용해 `views/components/stat-tile.component.json`을 작성합니다.

```json
{
  "version": 1,
  "description": "A number with a caption",
  "category": "display",
  "props": [
    { "name": "caption", "default": "Total" },
    { "name": "value", "default": "0" }
  ],
  "root": {
    "id": "tile",
    "type": "card",
    "children": [
      { "id": "caption", "type": "text", "props": { "text": "{caption}", "muted": true } },
      { "id": "value", "type": "heading", "props": { "text": "{value}", "level": 2 } }
    ]
  }
}
```

### 뷰에서 사용하기

파일 이름이 새 타입의 이름이므로 뷰에서는 이를 `"type": "stat-tile"`으로 사용합니다. 에이전트는 `views/home.view.json`에서 페이지의 `children`에 두 개로 구성된 행을 추가합니다. 이 항목들은 `windows[0].root.children`에 있으며, `flex-basis`이 0인 `flex-grow`을 사용하면 행의 공간을 똑같이 나눠 가집니다.

```json
{
  "id": "tiles",
  "type": "row",
  "style": { "gap": "12px" },
  "children": [
    { "id": "visits", "type": "stat-tile", "props": { "caption": "Visits", "value": "1,204" },
      "style": { "flex-grow": "1", "flex-basis": "0px" } },
    { "id": "signups", "type": "stat-tile", "props": { "caption": "Sign-ups", "value": "87" },
      "style": { "flex-grow": "1", "flex-basis": "0px" } }
  ]
}
```

### 결과 확인하기

`wails_view_catalog`에는 뷰에서 사용할 수 있는 모든 타입이 나열되며 새 타입도 포함됩니다. 각 쓰기 작업은 `ok`과 모든 `problems`을 반환하며, 문제가 있는 파일, 노드, 속성을 알려 줍니다. 에이전트는 그 내용에 따라 문제를 수정합니다. `wails_view_shot`은 하나의 뷰를 그리며 바인딩된 속성의 이름을 표시합니다. `wails_project_shot`은 실제 값을 사용해 전체 애플리케이션을 그립니다. 다시 빌드할 필요가 없습니다. 파일을 작성하는 즉시 실행 중인 애플리케이션에서 해당 컴포넌트를 사용할 수 있습니다.

## 6. 지켜보면서 Constructor에서 컴포넌트 만들기

각 변경 사항이 적용되는 모습을 확인하고 마음에 들지 않는 변경을 실행 취소하려면, 에이전트가 Constructor에서 작업하도록 하세요.

1. 프로젝트를 여세요: `wails3 constructor stats`.
2. 라이브러리에서 <strong>새 컴포넌트…</strong>를 선택한 다음, <strong>에이전트에게 빌드 요청</strong>과 <strong>다음</strong>을 차례로 선택하세요.
3. `trend-badge` 같은 이름을 지정하고 용도를 설명하세요. 예: "숫자의 증가 또는 감소를 작은 배지로 표시". **다음**을 선택하세요.

@image{light="/assets/constructor/agent-wizard-light.webp" dark="/assets/constructor/agent-wizard-dark.webp" alt="에이전트가 새 컴포넌트를 빌드할 때 표시되는 마지막 단계: Claude Code에 Constructor를 추가하는 명령, 다른 에이전트용 MCP 서버, 요청할 내용" expand}

### 에이전트 연결하기

마지막 단계에는 복사할 항목이 세 개 있습니다.

- 시스템에서 연 셸에서 Claude Code에 Constructor를 추가하는 **명령**입니다. 형식은 다음과 같습니다.

  ```sh
  cd <project> && claude mcp add --transport http constructor http://127.0.0.1:8766/mcp --header "Authorization: Bearer <token>"
  ```

  토큰은 이 컴퓨터에 보관되므로 서버는 한 번만 추가하면 됩니다.
- 다른 에이전트에서 사용할 수 있도록 JSON으로 제공되는 **MCP 서버**입니다.
- **요청할 내용**입니다. 도구 이름을 명시한 문장으로 컴포넌트 이름, 프로젝트, 용도를 설명합니다.

명령을 실행하고 프로젝트에서 에이전트를 시작한 다음 요청할 내용을 붙여 넣으세요. 에이전트가 연결되면 아래의 점이 녹색으로 바뀌고 **연결됨**이라고 표시됩니다. 이제 **편집기 열기**를 선택하거나, 에이전트가 처음 변경할 때 편집기가 열리도록 둘 수 있습니다.

### 에이전트가 사용하는 도구

에이전트는 다음 도구로 빌드합니다. 각 변경 사항은 사용자가 실행 취소할 수 있는 한 단계가 되며, `component_save` 전에는 어떤 변경도 프로젝트에 반영되지 않습니다.

| 도구 | 기능 |
| --- | --- |
| `component_get` | 열린 컴포넌트의 속성, 이벤트, 트리 및 모든 문제 |
| `component_create`, `component_open` | 새 컴포넌트를 시작하거나 프로젝트에 있는 컴포넌트 열기 |
| `component_catalog` | 컴포넌트를 구성할 수 있는 요소와 `type`을 사용한 해당 요소의 속성 |
| `component_set_tree`, `component_set_node` | 전체 트리를 교체하거나 노드 하나 변경하기 |
| `component_set_props` | 컴포넌트의 레이블, 설명, 라이브러리 섹션, 속성 및 이벤트 |
| `component_expose` | 컴포넌트를 사용할 때마다 내부 노드의 속성을 설정하거나 컴포넌트 자체 이벤트를 발생시킬 수 있게 하기 |
| `component_preview` | 라이트 및 다크 모드에서 캔버스와 각 상태를 보여 주는 이미지 |
| `component_save`, `component_delete` | `views/components/<name>.component.json`을 작성하거나 삭제하기 |

배지를 만들 때는 `badge`과 흐리게 표시된 `text`을 한 행에 배치하고, 배지 텍스트는 `change`으로, 배지 변형은 `tone`으로, 텍스트는 `period`으로 노출합니다. 그러면 사용할 때마다 `{ "change": "-3%", "tone": "danger" }`처럼 지정할 수 있습니다.

### 접근 제한

Constructor는 이 컴퓨터에서만, 마법사나 컴포넌트가 열려 있는 동안에만 수신 대기합니다. 컴포넌트 도구만 제공하며 그 밖의 기능은 제공하지 않습니다. 에이전트는 사용자의 마우스, 키보드 또는 닫기 버튼을 제어할 수 없습니다.

## 문제가 발생한 경우

- **서버에 "승인 대기 중"이라고 표시됩니다.** 서버가 `--scope project`을 사용해 추가되었습니다. 해당 폴더에서 `claude`을 시작해 승인하거나, `--scope` 없이 다시 추가하세요.
- **"허용된 MCP 루트 외부에 있습니다".** `wails3 mcp`은 에이전트가 시작된 폴더 내에서만 작동합니다. 프로젝트가 들어 있는 폴더에서 에이전트를 시작하세요.
- **애플리케이션 도구가 응답하지 않습니다.** 저장할 때마다 애플리케이션이 다시 시작됩니다. 로그에 `View automation`이 표시될 때까지 기다린 후 다시 시도하세요.
- **가상 머신에서 화면이 표시되지 않습니다.** `wails3 shot`에는 GPU가 필요하지 않습니다. Windows 또는 Linux에서 `wails3 dev`을 사용하려면 `WAILS_FLUIDUI_SOFTWARE=1`을 설정하세요.
- **Constructor의 명령에 8766이 아닌 포트가 있습니다.** 다른 항목이 8766을 사용 중이어서 Constructor가 사용 가능한 포트를 선택한 것입니다. 올바른 포트가 포함된, Constructor에 표시되는 명령을 실행하세요.

처음 두 서버의 모든 도구는 [스크린샷 및 AI 에이전트](/experimental/fluidui/agents/)에, 뷰 도구는 [AI 에이전트와 작업하기](/experimental/constructor/agents/)에 나열되어 있습니다.

다음: [빌드 및 패키징](/experimental/fluidui/build/).
