---
title: "이벤트와 액션"
description: "클릭, 변경 및 키 입력에 응답하고, 오래 걸리는 작업은 UI 스레드 밖에서 실행하며, 오류를 보고합니다."
slug: "experimental/fluidui/events"
sourcePath: "experimental/fluidui/events.md"
---

사용자에게 응답하는 방법은 두 가지입니다. `OnClick` 같은 핸들러는 UI 스레드에서 즉시 실행됩니다. `Do`에 전달한 액션은 차례를 기다렸다가 UI 스레드 밖에서 실행됩니다.

| | 실행 위치 | 용도 |
| --- | --- | --- |
| `OnClick`, `OnChange`, `OnCommit` | UI 스레드 | 빠른 변경: 속성 설정, 항목 열기 |
| `Do`, `DoWith` | 창의 액션 큐 | 실행을 막을 수 있는 작업: 파일 저장, 서비스 호출 |

UI 스레드는 창을 그리고 입력을 처리합니다. 핸들러가 실행을 막으면 창이 멈춥니다.

## 핸들러

```go
fluidui.Button("Add one").OnClick(func() { count.Set(count.Get() + 1) })

fluidui.Input().OnChange(func(text string) { log.Println("typing:", text) })
fluidui.Input().OnCommit(func(text string) { log.Println("Enter:", text) })
fluidui.Checkbox().OnChange(func(on bool) { log.Println("ticked:", on) })
```

- `OnClick`은 `func()`을 받습니다.
- `OnChange`은 값이 바뀔 때마다 실행됩니다. 컨트롤에 맞는 `func(string)`, `func(bool)` 또는 `func(float64)`을 받습니다. 탭은 `func(string)`을 받고 아코디언은 `func([]string)`을 받습니다. 대부분의 컨트롤에서는 다른 타입의 함수를 사용하면 패닉이 발생합니다.
- `OnCommit`은 편집이 끝날 때 실행됩니다. 한 줄 필드에서는 Enter를 누를 때, 슬라이더에서는 손을 뗄 때 실행됩니다.
- 일부 요소에는 `OnScroll`, `OnOpenChange`, `OnFileDrop` 같은 자체 핸들러가 있습니다. 목록에는 `OnRow`이 있습니다. `OnFileDrop`과 `OnRow`은 액션 큐에서 실행됩니다.

핸들러는 **before** 바인딩이 새 값을 쓰기 전에 실행됩니다. `OnChange`에서는 인수를 사용하세요. 같은 컨트롤에 바인딩된 속성에는 여전히 이전 값이 들어 있습니다. 액션은 값이 기록된 뒤 실행되므로 새 값을 읽습니다.

## 액션

```go
fluidui.Button("Save").Do(func() error {
	return saveFile(document.Get())
})
```

`Do`은 컨트롤이 사용될 때 함수를 실행합니다. 버튼 클릭, 한 줄 필드에서 Enter 입력, 슬라이더에서 손 떼기, 체크박스·스위치·선택 항목 등의 변경이 이에 해당합니다. 텍스트 한 줄처럼 실행할 동작이 없는 요소에 사용하면 오류가 발생합니다.

- 각 창에는 큐가 하나씩 있습니다. 액션은 발생한 순서대로 한 번에 하나씩 실행됩니다. 느린 액션도 창을 멈추지는 않지만, 그 뒤의 액션은 기다립니다.
- 액션이 10초 후에도 실행 중이면 "아직 작업 중" 토스트가 표시됩니다. 액션은 계속 실행됩니다.
- 256개의 액션이 대기 중이면 새 액션은 거부됩니다.

액션은 실행될 때 값을 읽으므로, 그 시점에는 사용자가 다른 내용을 입력했을 수도 있습니다. `DoWith`은 버튼을 눌렀을 당시의 값을 받습니다.

```go
fluidui.Button("Save").DoWith(fluidui.With(title, func(text string) error {
	return saveFile(text)
}))
```

## UI로 돌아가기

액션이나 어떤 goroutine에서든 화면의 내용을 변경하려면 속성을 설정하세요. 나머지는 바인딩이 처리합니다.

포커스 이동처럼 속성으로 표현할 수 없는 작업에는 `Post`을 사용하세요. 이 함수는 UI 스레드에서 함수를 실행하며 어떤 goroutine에서든 호출할 수 있습니다.

```go
ui.Post(func() { _ = ui.Focus(nameField) })
```

창이 닫힌 뒤에는 `Post`이 `false`을 반환합니다.

### 코드에서 창에 접근하기

`ui`은 창의 `*fluidui.UI`입니다. `window.WithView`은 창이 표시되기 전에 이를 전달합니다.

```go
var ui *fluidui.UI

content := window.Content(form, window.WithView(func(v *window.View) {
	ui = v.UI
}))
```

창마다 고유한 값이 있으므로 각 창에 별도의 변수를 사용하세요.

## 오류

액션에서 오류를 반환하면 오류 텍스트와 함께 "작업에 실패했습니다"라는 제목의 토스트가 사용자에게 표시됩니다. 이후의 액션은 계속 실행됩니다. 액션에서 발생한 패닉도 같은 방식으로 보고됩니다.

실패를 직접 처리하려면 `OnActionError`을 설정하고, 사용자에게 이미 알렸음을 나타내도록 `true`을 반환하세요. 토스트를 유지하려면 `false`을 반환하세요. 창이 표시되기 전에 설정해야 합니다.

```go
window.Content(form, window.WithView(func(v *window.View) {
	v.UI.OnActionError = func(failure *fluidui.ActionError) bool {
		log.Print(failure)
		status.Set("Could not save: " + failure.Err.Error())
		return true
	}
}))
```

어떤 goroutine에서든 실행될 수 있으므로 그 안에서는 속성을 설정하거나 `Post`만 사용하세요. 또한 10초 후의 보고도 전달받습니다. 어떤 보고인지 `errors.Is(failure, fluidui.ErrActionStalled)`으로 확인할 수 있습니다.

`OnClick` 같은 핸들러는 아무것도 반환하지 않습니다. 핸들러의 실패는 속성을 사용해 표시하세요.

직접 만든 goroutine처럼 액션이 아닌 작업도 어떤 goroutine에서든 안전한 `ReportError`을 사용해 같은 방식으로 오류를 보고할 수 있습니다. `ui`은 [코드에서 창에 접근하기](#--)에서 설명한 창의 UI입니다.

```go
go func() {
	if err := syncNow(); err != nil {
		ui.ReportError("sync", err) // OnActionError hears it, or a toast shows it
	}
}()
```

## 키보드 단축키

직접 작성한 코드를 실행하는 단축키를 만들려면 창의 옵션에 `KeyBindings`을 추가하세요.

```go
app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
	Title: "form", Width: 420, Height: 220,
	Content: content,
	KeyBindings: map[string]func(application.Window){
		"CmdOrCtrl+S": func(application.Window) {
			ui.Post(func() {
				ui.Enqueue(fluidui.Action{Name: "save", Run: save})
			})
		},
	},
})
```

키 바인딩은 UI 스레드가 아닌 자체 goroutine에서 실행됩니다. `Enqueue`은 `Do`과 같은 큐에 작업을 넣으며 UI 스레드에서 호출해야 하므로 `Post`이 필요합니다. `app.KeyBinding`과 메뉴 액셀러레이터도 사용할 수 있습니다. 필드에 입력 중인 키는 해당 필드가 처리하도록 둡니다.

`UI.OnKey`은 창의 키 바인딩보다 먼저 UI 스레드에서 키 입력을 받습니다. 키를 처리했으면 `true`을 반환하세요. `window.WithView`에서 설정합니다.

```go
v.UI.OnKey = func(key fluidui.Key, mods fluidui.Modifiers) bool {
	if key == fluidui.KeyF5 {
		refresh.Set(true)
		return true
	}
	return false
}
```

열린 메뉴나 대화 상자가 키를 먼저 받고, 해당 키를 처리하는 포커스된 위젯도 먼저 받습니다. Enter나 Backspace 같은 키에 대해 `true`을 반환하면 포커스된 필드가 그 키를 받지 못합니다.

## Wails 이벤트

FluidUI 창은 표시 내용을 변경하는 데 이벤트가 필요하지 않습니다. 속성이 그 역할을 합니다. 하지만 일반적인 Wails 애플리케이션에서처럼 창 밖에서 발생하는 일을 처리할 때는 여전히 Wails 이벤트를 사용할 수 있습니다. `app.Event.On`은 서비스, 다른 창 또는 웹 페이지에서 보낸 사용자 지정 이벤트를 수신하고, `OnWindowEvent`은 포커스 같은 창 자체의 이벤트를 수신합니다.

```go
status := fluidui.NewProperty("Waiting")

app.Event.On("sync-finished", func(e *application.CustomEvent) {
	status.Set("Synced")
})

w := app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
	Title:   "events",
	Content: window.Content(func() fluidui.Element { return fluidui.Text("").BindText(status) }),
})
w.OnWindowEvent(events.Common.WindowFocus, func(*application.WindowEvent) {
	status.Set("Focused")
})
```

콜백은 UI 스레드가 아닌 자체 goroutine에서 실행되므로, 이 예처럼 그 안에서 속성을 설정하거나 `Post`을 사용하세요. 다른 곳에 알리려면 액션이나 핸들러에서 `app.Event.Emit("name", data)`을 호출하세요. 같은 애플리케이션의 웹 창도 이벤트를 수신합니다. [웹 창과 FluidUI 창 함께 사용하기](/experimental/fluidui/windows/#web-and-fluidui-windows-together)를 참조하세요.

## 장시간 작업, 진행률 및 취소

`fluidui.Job`은 장시간 작업을 취소할 수 있는 액션으로 실행하고 진행 정도를 표시합니다. `job.Run`은 `Do`에 사용할 액션을 만듭니다. 작업에는 `job.Cancel`이 종료시키는 `context.Context`과, 0부터 1까지의 `job.Progress` 값을 설정하는 함수가 전달됩니다. 실행 중에는 `job.Running`이 true입니다. 둘 다 바인딩하세요.

취소 버튼에는 반드시 `OnClick`을 사용해야 합니다. 액션을 사용하면 중단하려는 작업 뒤에서 큐를 기다리게 됩니다. 취소되어 중단된 작업이 컨텍스트의 오류를 반환하는 경우에는 실패가 아니므로 토스트가 표시되지 않습니다.

이 프로그램은 파일 내보내기를 흉내 냅니다. 실패하는 모습을 보려면 먼저 확인란을 선택하세요.

<!-- compile: events -->
```go
package main

import (
	"context"
	"errors"
	"log"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

const failBox = "fail"

func main() {
	job := fluidui.NewJob()
	fail := fluidui.NewProperty(false)
	status := fluidui.NewProperty("Ready")
	idle := fluidui.Computed(job.Running, func(b bool) bool { return !b })

	export := job.Run(func(ctx context.Context, progress func(float64)) error {
		status.Set("Exporting")
		const steps = 20
		for step := 1; step <= steps; step++ {
			select {
			case <-ctx.Done():
				status.Set("Cancelled")
				return ctx.Err()
			case <-time.After(200 * time.Millisecond): // the slow part
			}
			if step == steps/2 && fail.Get() {
				status.Set("Failed")
				return errors.New("the disk is full")
			}
			progress(float64(step) / steps)
		}
		status.Set("Exported")
		return nil
	})

	exporter := func() fluidui.Element {
		return fluidui.FlexColumn(
			fluidui.Text("").BindText(status).FontSize(24),
			fluidui.NewProgress(0).BindNumber(job.Progress).Fluid(),
			fluidui.FlexRow(
				fluidui.Button("Export").BindEnabled(idle).Do(export),
				fluidui.Button("Cancel").Variant(fluidui.Outline).BindEnabled(job.Running).
					OnClick(job.Cancel),
			).Gap(8),
			fluidui.FlexRow(
				fluidui.Checkbox().ID(failBox).BindChecked(fail),
				fluidui.NewLabel("Make it fail").For(failBox),
			).Gap(8),
		).Padding(24).Gap(12)
	}

	app := application.New(application.Options{
		Name: "export",
		Mac:  application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
	})
	app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
		Title: "export", Width: 420, Height: 260,
		Content: window.Content(exporter),
	})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
```

- 작업은 UI 스레드 밖에서 실행되므로 대기할 수 있으며 창은 계속 응답합니다.
- 실행 중에는 `job.Running`이 **취소**를 활성화하고, `idle`이 **내보내기**를 비활성화합니다.
- 작업은 `select`으로 대기하므로 다음 단계가 끝난 뒤가 아니라 즉시 취소를 감지합니다.
- 반환된 오류는 토스트로 표시됩니다. 취소는 표시되지 않습니다.

작업은 액션이므로 실행 중에는 창의 후속 액션이 기다리며, 10초가 지나면 "아직 작업 중" 토스트가 이를 알립니다. 이 때문에 `idle`이 **내보내기**를 비활성화합니다. 버튼을 두 번 누르면 두 번째 작업은 큐에서 기다렸다가 첫 번째 작업이 끝난 뒤 다시 내보냅니다. 창을 닫아도 작업은 취소되지 않습니다. 창이 닫힐 때 작업을 중단해야 한다면 `job.Cancel`을 호출하세요.

다른 액션을 지연시키지 않아야 하는 작업은 `OnClick`에서 시작한 자체 goroutine에 넣을 수 있습니다. 위와 같이 `ReportError`으로 오류를 보고하세요.

다음: [목록, 폼 및 데이터](/experimental/fluidui/notes-app/)
