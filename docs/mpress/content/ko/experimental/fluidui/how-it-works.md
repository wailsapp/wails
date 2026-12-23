---
title: "FluidUI의 작동 방식"
description: "요소, 콘텐츠 함수, 상태와 바인딩, ID, 스레드, 그리고 다시 빌드해도 유지되는 항목을 이해하기 위한 개념 모델입니다."
slug: "experimental/fluidui/how-it-works"
sourcePath: "experimental/fluidui/how-it-works.md"
---

이 페이지에서는 FluidUI 애플리케이션의 기본 개념을 설명합니다. 단계별 절차는 아닙니다. [빠른 시작](/experimental/fluidui/first-app/)을 읽은 후, 코드가 왜 이런 형태인지 알고 싶을 때 읽어 보세요.

## 창은 요소로 이루어진 트리입니다

창은 트리로 표현합니다. 각 노드는 `fluidui.Element`이며, 함수를 호출하여 만듭니다.

```go
fluidui.FlexColumn(
	fluidui.Text("Settings").FontSize(24),
	fluidui.FlexRow(
		fluidui.Button("Cancel").Variant(fluidui.Outline),
		fluidui.Button("Save"),
	).Gap(8),
).Padding(24).Gap(12)
```

`Padding` 또는 `Variant` 같은 요소의 메서드는 해당 요소의 속성을 설정하고 요소 자체를 반환하므로 호출을 체이닝할 수 있습니다. 레이아웃에는 flexbox를 사용합니다. [레이아웃](/experimental/fluidui/layout/)을 참조하세요.

직접 만드는 컴포넌트는 요소를 반환하는 함수입니다. [사용자 정의 컴포넌트](/experimental/fluidui/components-in-go/)를 참조하세요.

## 요소를 만드는 두 가지 방법

많은 위젯에는 짧은 이름과 `New` 이름이 있습니다.

```go
fluidui.Button("Save").Variant(fluidui.Outline).OnClick(save)
fluidui.NewButton("Save", fluidui.ButtonProps{Variant: fluidui.Outline, OnClick: save})
```

- **짧은 이름**에는 위젯에 표시할 내용을 전달하고, 나머지는 메서드 체이닝으로 추가합니다. 가이드에서는 이 방식을 사용합니다.
- **`New` 이름**에는 props 또는 options 구조체를 전달합니다. [컴포넌트 페이지](/experimental/fluidui/reference/components/)에서는 이 방식을 사용하며, `NewDataTable` 같은 일부 대형 위젯은 이 형식만 제공합니다.

두 방식 모두 `Element`을 반환하고 같은 메서드를 지원하며, 하나의 트리에서 함께 사용할 수 있습니다.

## 콘텐츠 함수는 한 번 실행됩니다

`window.Content`에는 트리를 반환하는 함수를 전달합니다. FluidUI는 창이 열릴 때 이 함수를 **각 창마다 한 번만** 호출합니다. 이 함수는 렌더링 함수가 아닙니다. 값을 변경해도 다시 호출되지 않으며, 이전 트리와 새 트리를 비교하지도 않습니다.

함수가 반환한 결과는 실제 위젯이 되어 계속 유지됩니다. 각 위젯은 필드에 입력된 텍스트나 목록의 스크롤 위치 같은 자체 상태를 유지합니다. 창에 표시되는 내용을 변경하려면 위젯에 바인딩된 값을 변경하세요. 요소의 메서드는 요소를 구성하기 위한 것이므로 창에 요소를 추가하기 전에 호출하세요.

목록에서는 코드가 다시 실행됩니다. `fluidui.List`은 화면에 새로 나타나거나 변경되는 각 행에 대해 행 함수를 호출합니다. [목록, 폼 및 데이터](/experimental/fluidui/notes-app/)를 참조하세요.

## 상태는 속성에 저장됩니다

`fluidui.Property`은 값을 보관합니다. **바인딩**은 속성을 위젯의 한 가지 항목에 연결합니다. 속성이 변경되면 해당 위젯이 그 자리에서 업데이트됩니다.

```go
name := fluidui.NewProperty("")

fluidui.Input().BindValue(name) // both ways: typing sets name, and setting name fills the field
fluidui.Text("").BindText(name) // one way: the text follows name
```

속성은 콘텐츠 함수 밖에서 만드세요. 특정 창에서만 사용한다면 함수 안에서 만들어도 됩니다. 두 창이 같은 속성에 바인딩되면 하나의 값을 공유하므로 두 창 모두 그 값을 따릅니다.

새 값이 이전 값과 같으면 `Set`은 아무 작업도 하지 않습니다. 따라서 포인터나 맵이 가리키는 대상을 변경한 뒤 다시 `Set`하지 마세요. 변경 사실이 전달되지 않습니다. 변경된 복사본을 만들어 그것을 `Set`하세요. `Get`에서 얻은 슬라이스는 슬라이스의 복사본이므로 항목을 추가한 뒤 그 결과를 `Set`할 수 있습니다.

다른 바인딩과 다른 값에서 계산되는 값은 [상태와 바인딩](/experimental/fluidui/state/)에서 설명합니다.

## ID

대부분의 요소에는 ID가 필요하지 않습니다. FluidUI는 트리 안의 위치에 따라 각 위젯에 이름을 지정합니다. 코드, 다른 요소(예: 대화 상자를 여는 버튼), 테스트 또는 AI 에이전트가 요소를 다시 찾아야 할 때는 `.ID(...)`으로 ID를 지정하세요.

```go
const nameField = "name"

fluidui.Input().ID(nameField).Placeholder("Your name")
```

ID는 창 안에서 고유해야 합니다.

## 액션과 스레드

창에는 화면을 그리고 입력을 처리하는 **UI 스레드**가 있습니다. 위젯에 응답하는 방법은 두 가지이며, 서로 다른 위치에서 실행됩니다.

| 작성하는 코드 | 실행 위치 | 용도 |
| --- | --- | --- |
| `OnClick`, `OnChange` | UI 스레드에서 | 속성 설정이나 포커스 이동 같은 빠른 작업 |
| `Do`, `DoWith` | UI 스레드 밖에서 창별로 한 번에 하나씩 순서대로 | 파일, 네트워크, 데이터베이스처럼 느리거나 실패할 수 있는 모든 작업 |

`OnClick`이 느리면 창이 멈춥니다. 액션이 느려도 창은 멈추지 않지만, 그 뒤의 액션은 대기합니다. 액션에서 오류가 발생하면 사용자에게 표시됩니다.

```go
fluidui.Button("Clear").OnClick(func() { name.Set("") })
fluidui.Button("Save").DoWith(fluidui.With(name, save))
```

`DoWith`은 버튼을 누른 시점의 값을 함수에 전달합니다. 여기서 `save`은 `func(string) error`입니다.

어떤 goroutine에서든 안전하게 속성을 설정할 수 있으므로 액션이나 직접 만든 goroutine에서 `Set`을 호출하면 됩니다. `Focus`처럼 창 자체에 대한 호출은 UI 스레드에서 실행해야 합니다. 다른 위치에서는 다음 절에 나온 것처럼 `Post`에 전달하세요. [이벤트와 액션](/experimental/fluidui/events/)을 참조하세요.

## Element, Widget 및 UI

API에는 세 가지 이름이 등장합니다. 대부분의 경우 첫 번째만 알면 됩니다.

- <strong>`Element`</strong>은 만들 대상을 기술합니다. 이러한 요소로 트리를 구성합니다.
- <strong>`Widget`</strong>은 요소 뒤에서 실제로 동작하는 컨트롤입니다. 공개되어 있지만 안정적이지 않으므로 바인딩을 우선 사용하세요.
- <strong>`UI`</strong>은 한 창에 속한 실제 위젯의 집합입니다. ID로 위젯을 조작하거나 UI 스레드에서 작업을 실행할 때 사용하세요.

`window.WithView`은 창이 열릴 때 해당 창의 `UI`를 제공합니다.

```go
var ui *fluidui.UI

content := window.Content(build, window.WithView(func(v *window.View) { ui = v.UI }))
```

나중에 액션에서는 다음과 같이 사용합니다.

```go
ui.Post(func() { _ = ui.Focus(nameField) })
```

## 다시 빌드할 때

`wails3 dev`에서 Go 파일을 저장하면 새 프로그램을 빌드하고 다시 시작합니다. 새 프로그램에서는 콘텐츠 함수가 다시 실행됩니다. 이전 프로그램은 종료되기 전에 명명된 속성과 입력, 선택 및 스크롤 상태를 넘겨줍니다. 속성을 바인딩하면 해당 속성에 이름이 지정됩니다. 어떤 상태가 복원되고 어떤 상태가 복원되지 않는지는 [다시 빌드해도 상태 유지하기](/experimental/fluidui/rebuild-state/)를 참조하세요.

## React, Flutter 또는 SwiftUI를 사용해 본 경우

함수로 트리를 구성한다는 점에서 코드는 익숙해 보이지만 동작 방식은 다릅니다.

| 예상할 수 있는 동작 | FluidUI의 동작 |
| --- | --- |
| 상태가 변경될 때 다시 실행되는 렌더링 함수, `build` 함수 또는 `body` 함수 | 콘텐츠 함수는 각 창마다 한 번 실행됩니다 |
| 프레임워크가 트리를 비교하고 달라진 부분을 업데이트합니다 | 바인딩이 해당 위젯을 직접 업데이트합니다 |
| 컴포넌트 내부에 선언된 상태 | `Property`은 일반적인 Go 값입니다. 원하는 곳에 보관하고 인수로 전달하세요 |
| 렌더링 중에 다시 계산되는 파생 값 | `fluidui.Computed`은 자신이 읽어 오는 값을 따릅니다 |
| 트리에서 `if`으로 항목 표시하기 | 항목을 구성한 뒤 `BindVisible`으로 표시하거나 숨깁니다 |

콘텐츠 함수에서 `if`이나 루프를 사용해도 됩니다. 이는 창의 초기 구성을 결정하며 다시 실행되지 않습니다.

다음: [레이아웃](/experimental/fluidui/layout/).
