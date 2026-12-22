---
title: "컴포넌트와 테마"
description: "뷰를 바탕으로 나만의 컴포넌트와 테마를 만듭니다."
slug: "experimental/constructor/components-themes"
sourcePath: "experimental/constructor/components-themes.md"
---

## 나만의 컴포넌트 만들기

컴포넌트는 다른 컴포넌트들을 조합한 파일입니다. Constructor에서 컴포넌트를 만들려면 Inspector의 <strong>Project</strong> 탭을 열고 <strong>New component…</strong>를 선택합니다. 파일이 디자인 옆에 열리며, 나중에 같은 탭에서 <strong>Edit stat-tile</strong>을 선택하면 다시 열 수 있습니다. 또는 터미널에서 다음을 실행합니다:

@image{light="/assets/constructor/component-wizard-light.webp" dark="/assets/constructor/component-wizard-dark.webp" alt="New component의 첫 단계: 빈 상태로 시작하거나, 기존 컴포넌트를 복제하거나, 에이전트에게 빌드를 요청합니다" expand}

```sh
wails3 edit new component stat-tile
```

### 컴포넌트 파일 작성하기

`views/components/stat-tile.component.json`의 내용을 모두 다음으로 바꾸고 저장합니다:

```json
{
  "version": 1,
  "description": "A number with a caption",
  "props": [
    { "name": "caption", "default": "Total" },
    { "name": "value", "default": "0" }
  ],
  "events": ["press"],
  "root": {
    "id": "tile",
    "type": "card",
    "children": [
      { "id": "caption", "type": "text", "props": { "text": "{caption}", "muted": true } },
      { "id": "value", "type": "heading", "props": { "text": "{value}", "level": 3 } },
      { "id": "open", "type": "button", "props": { "label": "Open" }, "events": { "click": "{press}" } }
    ]
  }
}
```

### 뷰에서 사용하기

다른 컴포넌트와 마찬가지로 뷰의 `children` 목록에 추가합니다. `value`을 직접 설정하거나 바인딩할 수 있으며, 바인딩은 이름이 정확히 `{value}`인 모든 내부 속성에 적용됩니다:

```json
{
  "id": "taps",
  "type": "stat-tile",
  "props": { "caption": "Taps" },
  "bindings": { "value": { "source": "preferences.count", "mode": "oneWay" } }
}
```

저장하는 즉시 표시되며 Constructor의 Library에서 Project 아래에 추가됩니다. 표준 컨트롤만 사용하므로 모든 테마에서 작동합니다. `{ "type": "slot" }` 노드는 자식 요소가 들어갈 위치를 나타냅니다. 다른 프로젝트에서 재사용하려면 파일을 복사합니다.

### 컴포넌트 이벤트

컴포넌트 이벤트는 Go 코드가 없어도 작동합니다. `events`에서 `press`을 선언하고, 버튼에서 `{press}`을 사용해 이 이벤트를 발생시킵니다. Open을 누르면 Console에 `component event`이 표시됩니다. 준비가 되면 `"events": { "press": "preferences.tap" }`을 사용해 액션에 연결하거나, `main.go`에서 `LoadView` 뒤에 다음을 추가해 모든 컴포넌트의 이벤트를 수신합니다:

```go
page.OnComponentEvent(func(event view.ComponentEvent) {
	log.Printf("%s %q raised %s", event.Component, event.Node, event.Event)
})
```

### 실행 중 컴포넌트 추가하기

컴포넌트는 데이터이므로 애플리케이션이 실행되는 동안에도 어디에서든 컴포넌트를 받을 수 있습니다. 예를 들어 사용자가 선택한 파일이나 서버의 응답에서 받을 수 있습니다. `main.go`에 `bindings`이 이미 있고 `data`에 컴포넌트 파일의 내용이 `[]byte` 형식으로 들어 있다면 다음과 같이 합니다:

```go
err := bindings.RegisterComponent("stat-tile", data)
```

그 이후에는 다른 컴포넌트와 동일하게 취급되며, 이 컴포넌트를 사용하는 열린 뷰가 다시 그려집니다. 빌드된 애플리케이션에서도 작동하므로 플러그인이나 LLM이 애플리케이션에 컴포넌트를 추가할 수 있습니다.

## 나만의 테마 만들기

### 기본 제공 스타일 비교하기

`borealis`과 `australis`이라는 두 가지 스타일이 기본으로 제공됩니다. 비교하려면 Inspector의 **Project** 탭에 있는 **Look**에서 하나를 선택합니다. 캔버스는 즉시 바뀌지만 Constructor 자체 패널은 그대로 유지됩니다. **Save all**을 눌러 뷰 파일에 적용하면 실행 중인 애플리케이션에도 반영됩니다. 직접 설정하려면 뷰 맨 위에 `theme.family`을 지정합니다. 라이트 모드와 다크 모드는 부드럽게 전환됩니다. 실행 중인 애플리케이션에서 **Appearance**를 사용해 보세요.

@image{light="/assets/constructor/project-tab-light.webp" dark="/assets/constructor/project-tab-dark.webp" alt="Inspector의 Project 탭: 스타일, 테마의 기본 색상과 모서리 반경, 새 뷰, 컴포넌트 및 테마" expand}

### 나만의 테마 작성하기

직접 테마를 만들려면 Project 탭에서 <strong>새 테마…</strong>를 선택하여 디자인 옆에 파일을 열거나 테마 파일을 생성하세요. Go에서는 `skins.ParseTheme`가 동일한 형식을 읽고, `window.Theme`는 이 함수가 반환한 값을 받습니다. 터미널에서 파일을 생성하려면 다음을 실행하세요:

```sh
wails3 edit new theme brand
```

`views/themes/brand.theme.json`의 내용을 모두 다음으로 바꿉니다:

```json
{
  "extends": "australis",
  "tokens": { "primary": "#6d28d9", "ring": "{primary}", "radius": "14px" },
  "dark": { "primary": "#a78bfa" },
  "metrics": { "buttonHeight": 40 }
}
```

### 테마 적용하기

Look에서 **Brand**를 선택하거나 뷰에서 `"theme": { "family": "brand" }`을 설정한 다음 저장합니다. 테마는 위젯을 교체하지 않고 동일한 위젯을 변경하므로 모든 컨트롤에 적용됩니다. 토큰의 철자가 틀리면 사용할 수 있는 이름과 함께 오류가 보고됩니다.

애플리케이션은 실행 중에도 테마를 변경할 수 있습니다. 예를 들어 설정 화면에서 로드된 뷰에 `page.SetFamily("brand")`을 사용하면 됩니다. 컨트롤의 상태는 유지됩니다.

다음: [AI 에이전트와 작업하기](/experimental/constructor/agents/).
