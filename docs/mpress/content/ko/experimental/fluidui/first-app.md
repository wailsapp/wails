---
title: "빠른 시작"
description: "Wails 애플리케이션, FluidUI 창, 레이아웃, 상태, 액션을 하나씩 추가하며 fluid-starter 애플리케이션을 빌드합니다."
slug: "experimental/fluidui/first-app"
sourcePath: "experimental/fluidui/first-app.md"
---

Wails 애플리케이션을 작성해 본 적이 있다면 이 내용은 대부분 이미 알고 있을 것입니다. FluidUI가 바꾸는 것은 창 안에 들어가는 내용이지, 창을 둘러싼 애플리케이션이 아닙니다. 이 페이지에서는 `fluid-starter` 애플리케이션을 하나씩 구성하면서 각 줄의 역할을 설명합니다.

`wails3 init -n hello -t fluid-starter`에서 완성된 `main.go`을 확인할 수 있습니다. 직접 따라 하려면 `main`의 내용을 비우고, 읽으면서 각 부분을 추가하세요.

## 애플리케이션

```go
app := application.New(application.Options{
	Name: "hello",
	Mac:  application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
})
if err := app.Run(); err != nil {
	log.Fatal(err)
}
```

- `application.New`과 `app.Run`은 일반적인 Wails 애플리케이션과 같습니다. 메뉴, 대화 상자, 서비스, 이벤트도 모두 이전과 동일하게 작동합니다.
- `Assets`은 설정하지 않습니다. FluidUI 창은 자체적으로 위젯을 그리므로 제공할 웹 프런트엔드가 없습니다.
- `Mac` 줄은 마지막 창이 닫힐 때 종료하도록 macOS에 요청합니다. Windows와 Linux에서는 별도 설정 없이도 그렇게 작동합니다.

## 창

`app.Run` 앞에서 창을 요청하세요.

```go
app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
	Title: "hello", Width: 420, Height: 220,
	Content: window.Content(func() fluidui.Element {
		return fluidui.Text("Who are you?")
	}),
})
```

- `NewFluidUIWindow`은 `NewWithOptions`을 대신합니다. 옵션은 `WebviewWindowOptions`에서 사용하던 것과 같지만, 웹 페이지에만 의미가 있는 옵션은 제외됩니다.
- `Content`은 `URL`을 대체합니다. 이 함수는 창에 표시할 내용을 반환합니다. `window.Content`은 첫 프레임 전에 창마다 이 함수를 한 번 실행합니다.
- `fluidui.Text`은 요소입니다. 여기서는 텍스트 한 줄로 된 위젯 하나입니다.

`wails3 dev`을 실행하면 질문이 표시된 창이 열립니다.

## 레이아웃

`Text`을 세 위젯으로 이루어진 열로 바꾸세요.

```go
return fluidui.FlexColumn(
	fluidui.Text("Who are you?").FontSize(24).Weight(600),
	fluidui.Input().Placeholder("Your name").Fluid(),
	fluidui.Button("Greet"),
).Padding(24).Gap(12)
```

- 각 생성자는 위젯에 표시할 내용을 인수로 받고 `Element`을 반환합니다.
- 요소의 메서드는 요소의 모양과 동작을 설정한 뒤 그 요소를 반환하므로 연쇄 호출할 수 있습니다. `FontSize`과 `Weight`은 텍스트의 스타일을 지정하고, `Placeholder`은 빈 필드에 힌트를 표시하며, `Fluid`은 필드 너비를 열 너비에 맞춥니다.
- 레이아웃에는 flexbox를 사용합니다. `FlexColumn`은 자식 요소를 쌓고, `Padding`은 자식 요소와 가장자리 사이에 여백을 두며, `Gap`은 자식 요소 사이의 간격을 설정합니다.

저장하면 `wails3 dev`이 필드와 버튼을 포함하도록 애플리케이션을 다시 빌드합니다.

## 상태

아직 필드는 아무 작업도 하지 않습니다. `main`의 맨 위에 속성 두 개를 만드세요.

```go
name, greeting := fluidui.NewProperty(""), fluidui.NewProperty("Who are you?")
```

그런 다음 제목과 필드를 이 속성들에 바인딩하세요.

```go
fluidui.Text("").BindText(greeting).FontSize(24).Weight(600),
fluidui.Input().Placeholder("Your name").BindValue(name).Fluid(),
```

- `fluidui.Property`은 값을 보관하며, 여기에 바인딩된 모든 항목은 그 값을 따릅니다. 어느 goroutine에서든 안전하게 사용할 수 있습니다. 상태는 Go에 그대로 유지되므로 생성된 바인딩이 없으며 동기화해야 할 JavaScript도 없습니다.
- `BindText`은 단방향입니다. `greeting`이 바뀌면 제목도 바뀝니다. 이제 속성이 텍스트를 제공하므로 제목 자체의 텍스트는 비어 있습니다.
- `BindValue`은 양방향입니다. 입력하면 `name`이 바뀌고, `name`을 설정하면 필드가 바뀝니다.

## 액션

버튼이 수행할 작업을 지정하세요.

```go
fluidui.Button("Greet").Do(func() error {
	greeting.Set("Hello, " + name.Get())
	return nil
}),
```

- `Do`은 버튼을 누르면 해당 함수를 실행합니다. 함수는 UI 스레드 밖에서 액션이 발생한 순서대로 한 번에 하나씩 실행되므로, 실행 시간이 길어도 창이 멈추지 않습니다.
- 액션에서든 다른 어디에서든 속성을 설정하면 그 속성에 바인딩된 항목이 업데이트됩니다.
- 반환한 오류는 사용자에게 표시됩니다.

이름을 입력하고 **Greet**를 누르세요.

## 전체 파일

다음은 `wails3 init`에서 생성한 `main.go`입니다. 콘텐츠를 빌드하는 함수에는 `hello`이라는 이름이 있으며, 이 함수를 `window.Content`에 전달합니다.

<!-- compile: hello -->
```go
package main

import (
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

func main() {
	name, greeting := fluidui.NewProperty(""), fluidui.NewProperty("Who are you?")
	hello := func() fluidui.Element {
		return fluidui.FlexColumn(
			fluidui.Text("").BindText(greeting).FontSize(24).Weight(600),
			fluidui.Input().Placeholder("Your name").BindValue(name).Fluid(),
			fluidui.Button("Greet").Do(func() error {
				greeting.Set("Hello, " + name.Get())
				return nil
			}),
		).Padding(24).Gap(12)
	}

	app := application.New(application.Options{
		Name: "hello",
		Mac:  application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
	})
	app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
		Title: "hello", Width: 420, Height: 220,
		Content: window.Content(hello),
	})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
```

@image{light="/assets/fluidui/greeted-light.webp" dark="/assets/fluidui/greeted-dark.webp" alt="Ada Lovelace를 입력하고 Greet를 누른 뒤의 시작 애플리케이션: 제목에 Hello, Ada Lovelace가 표시됨" expand}

## 변경하고 다시 빌드하기

이름을 입력한 다음 `"Greet"`을 `"Say hello"`로 바꾸고 저장하세요. `wails3 dev`이 애플리케이션을 다시 빌드하고 재시작해도 이름은 필드에 그대로 남습니다. 실행 중이던 빌드가 자신을 대체하는 빌드에 상태를 넘겨주기 때문입니다. 컴파일되지 않으면 터미널에 오류가 표시되고, 오류를 수정할 때까지 애플리케이션은 열린 상태로 유지됩니다.

필드를 바인딩하면서 해당 속성에 이름이 지정되었고, 이름이 있는 속성은 유지되므로 이름이 복원되었습니다. 아무 항목에도 바인딩되지 않은 속성도 `fluidui.NewProperty(0).Named("count")`처럼 `Named`으로 이름을 지정하면 복원됩니다. `fluidui.NewProperty("")`의 `""`처럼 코드에서 속성의 시작 값을 바꾸면 새 값이 대신 표시됩니다. 유지된 항목 없이 시작하려면 `wails3 dev` 터미널에 `n`을 입력하고 Enter를 누르세요. 자세한 내용은 [다시 빌드해도 상태 유지하기](/experimental/fluidui/rebuild-state/)를 참조하세요.

## 요소에 ID 지정하기

이 애플리케이션에는 ID가 지정된 항목이 없으며, ID가 필요하지도 않습니다. 창은 첫 번째 열의 첫 번째 필드를 나타내는 `@flex1/input1`처럼 위치에 따라 각 위젯을 식별합니다. 어떤 항목이 요소를 다시 찾아야 한다면 `ID`으로 요소에 ID를 지정하세요.

- `Focus`, `Lookup`, `ScrollTo` 및 그 밖의 `UI` 메서드를 통해 요소를 찾는 코드
- 다른 요소: `Trigger`, `CloseTarget`, `For`은 각각 열거나 닫거나 레이블을 지정할 항목을 이름으로 지정합니다.
- ID로 위젯을 조작하는 AI 에이전트 또는 테스트
- 요소의 위치를 옮긴 뒤 수행하는 다시 빌드. 필드 위에 다른 필드를 추가하면 해당 필드의 위치가 바뀌며, ID가 있어야만 텍스트가 복원됩니다.

오타 때문에 아무것도 찾지 못하는 대신 컴파일에 실패하도록 ID를 상수로 선언하세요.

```go
const nameField = "name"

fluidui.Input().ID(nameField).Placeholder("Your name").BindValue(name).Fluid()
```

ID는 해당 창 안에서 고유해야 하며, 비어 있거나 `@`으로 시작해서는 안 됩니다.

## 그 밖의 기능 살펴보기

Go에 물어보세요.

```sh
go doc github.com/wailsapp/wails/v3/pkg/fluidui
go doc github.com/wailsapp/wails/v3/pkg/fluidui Element
go doc github.com/wailsapp/wails/v3/pkg/fluidui Element.BindValue
go doc github.com/wailsapp/wails/v3/pkg/fluidui/window
```

다음: [튜토리얼: 메모 앱](/tutorials/05-notes-fluidui/)을 진행하거나, 먼저 개념을 알아보려면 [FluidUI의 작동 방식](/experimental/fluidui/how-it-works/)을 살펴보세요.
