---
title: "상태와 바인딩"
description: "속성, 파생 값, 바인딩을 사용하여 FluidUI 창을 최신 상태로 유지하는 방법입니다."
slug: "experimental/fluidui/state"
sourcePath: "experimental/fluidui/state.md"
---

`window.Content`에 전달한 함수는 각 창에서 첫 프레임 전에 한 번 실행됩니다. FluidUI는 무언가 변경되어도 이 함수를 다시 실행하지 않습니다. 대신 위젯을 값에 바인딩하면 값이 변경될 때 바인딩이 해당 위젯을 그 자리에서 변경합니다.

따라서 트리를 빌드하는 동안 읽은 값은 당시 상태로 유지됩니다. `fluidui.Text(name.Get())`은 창이 열렸을 당시의 이름을 표시합니다. `fluidui.Text("").BindText(name)`은 이름의 변경을 반영합니다.

## 속성

`fluidui.Property`은 어떤 타입이든 값 하나를 보관합니다.

```go
count := fluidui.NewProperty(0)

count.Set(5)
n := count.Get() // 5
```

- `Set`은 값을 저장하고 이를 관찰하는 대상에 알립니다. 현재 값과 같은 값을 설정하면 아무 작업도 하지 않습니다.
- 어떤 goroutine에서든 안전하게 사용할 수 있습니다. 바인딩은 변경 사항을 자동으로 UI 스레드에 전달합니다.
- 슬라이스는 `NewProperty`, `Set`, `Get`에 의해 복사됩니다. 이후 원래 슬라이스를 변경해도 속성은 변경되지 않습니다.
- 얕은 복사입니다. 맵, 포인터, 그리고 슬라이스 항목이 가리키는 대상은 속성과 공유됩니다.

`Get` 다음에 `Set`을 수행하면 두 단계로 처리됩니다. 두 고루틴이 이 방식으로 동일한 카운트에 각각 1을 더하면 한쪽의 덧셈 결과가 유실될 수 있습니다. `Update`은 읽기와 쓰기를 단일 단계로 수행하므로 어느 고루틴에서든 안전합니다:

```go
count.Update(func(n int) int { return n + 1 })
```

이 함수는 속성이 잠긴 동안 실행되므로 빠르게 끝내고, 함수 안에서 동일한 속성을 사용하지 마세요.

### 속성 관찰하기

`Watch`은 값이 변경될 때마다 전달한 함수를 호출합니다. 반환되는 함수를 호출하면 관찰을 중지할 수 있습니다.

```go
cancel := count.Watch(func(n int) {
	log.Println("count is now", n)
})
defer cancel()
```

- 관찰을 시작할 당시 속성이 가진 값에 대해서는 호출되지 않습니다.
- `Set`을 호출한 goroutine에서 실행됩니다. 컨트롤이 값을 쓴 경우에는 UI 스레드에서 실행됩니다. 빠르게 끝나도록 하고, 이 함수에서 위젯을 조작하지 마세요.
- 여러 goroutine이 속성을 설정하면 호출 순서가 뒤바뀔 수 있습니다. 최신 값이 필요할 때는 `Get`을 호출하세요.

값을 화면에 표시할 때는 `Watch`이 필요하지 않습니다. 값을 바인딩하세요.

## Ref

`fluidui.Ref[T]`은 바인딩할 수 있는 모든 대상입니다.

```go
type Ref[T any] interface {
	Get() T
	Set(T)
	Watch(func(T)) (cancel func())
}
```

일반적으로는 `*fluidui.Property`을 사용합니다. `Computed`, `Mapped`, `FieldOf`, `Lens`가 반환하는 값도 `Ref`이며, `fluidui.Nav`도 마찬가지입니다. 데이터베이스에 보관된 값처럼 직접 구현할 수도 있습니다. 구현한 타입의 `Set`은 같은 값에 대해 관찰자에게 알리지 않아야 합니다.

## 파생 값

`fluidui.Computed`은 다른 값 하나로부터 값을 계산합니다. `Computed2`은 두 값으로부터 같은 작업을 수행합니다.

```go
summary := fluidui.Computed(count, func(n int) string {
	return fmt.Sprintf("%d items", n)
})
greeting := fluidui.Computed2(first, last, func(a, b string) string {
	return "Hello, " + a + " " + b
})
```

- 결과는 읽을 수 있지만 쓸 수 없는 `Ref`입니다. 이 값의 `Set`은 아무 작업도 하지 않습니다.
- 무언가가 이 값에 바인딩되어 있거나 이 값을 관찰하는 동안에는 소스가 변경될 때마다 값을 다시 계산하고, 결과가 다를 때만 전달합니다. 관찰하는 대상이 없으면 `Get`을 호출할 때 값을 계산합니다.
- 이 함수는 소스를 설정하거나 값을 요청한 goroutine에서 실행됩니다. 계산만 수행해야 합니다. 이 함수에서 속성을 설정하거나 위젯을 조작하지 마세요.

## 값을 다른 타입으로 표시하기

`fluidui.Mapped`은 복사본을 보관하지 않고 `Ref`을 다른 타입으로 양방향 변환하여 제공합니다. 자체 타입을 컨트롤에 연결할 때 사용합니다.

```go
type Mode string

mode := fluidui.NewProperty(Mode("light"))
choice := fluidui.Mapped(mode,
	func(m Mode) string { return string(m) },
	func(s string) Mode { return Mode(s) })
```

`choice`을 `Select`에 바인딩하면 항목을 선택할 때 `mode`이 설정됩니다. 읽기 전용 값으로 만들려면 마지막 인수로 `nil`을 전달하세요.

구조체의 필드 하나를 편집하려면 `fluidui.FieldOf`을 사용하세요. 필드의 주소를 가져올 수 없는 경우에는 `fluidui.Lens`이 같은 작업을 수행합니다. 해당 부분을 읽는 함수와 그 부분이 변경된 전체 값을 반환하는 함수를 전달하세요.

## 요소에 바인딩하기

다음 항목은 각각 요소의 메서드입니다. 표시된 타입의 `Ref`을 받습니다.

| 메서드 | 값 | 요소 | 방향 |
| --- | --- | --- | --- |
| `BindText` | `string` | 텍스트 및 타이포그래피, 레이블, 배지, 버튼, 토글, 키보드 키, 알림, 드롭다운 버튼, 텍스트 영역, 텍스트 뷰, Markdown 뷰 | 표시 |
| `BindValue` | `string` | 입력, 텍스트 영역, 프롬프트 입력, 선택, 라디오 그룹, 토글 그룹, 탭, 콤보박스, 명령, OTP 입력, 페이지네이션, 이동 경로, 트리 뷰, 사이드바, 날짜 선택기, 달력, 시간 선택기, 아코디언 | 양방향 |
| `BindValue` | `string` | 드롭다운 메뉴, 컨텍스트 메뉴 | 선택할 때마다 쓰기 |
| `BindChecked` | `bool` | 체크박스, 스위치, 토글 | 양방향 |
| `BindNumber` | `float64` | 슬라이더, 캐러셀 | 양방향 |
| `BindNumber` | 0부터 1까지의 `float64` | 진행률 표시줄 | 표시 |
| `BindItems` | `[]string` | 선택, 드롭다운 메뉴, 컨텍스트 메뉴, 콤보박스, 명령 | 표시 |
| `BindItems` | `[]string` | 태그 입력 | 양방향 |
| `BindOptions` | `[]fluidui.SelectOption` | 선택, 드롭다운 메뉴, 컨텍스트 메뉴 | 표시 |
| `BindEnabled` | `bool` | 모든 요소 | 표시 |
| `BindVisible` | `bool` | 모든 요소. 대화 상자 또는 다른 오버레이가 열리고 닫힘 | 표시 |
| `BindOpen` | `bool` | 대화 상자, 경고 대화 상자, 시트, 드로어, 팝오버, 호버 카드, 접이식 영역, 아코디언 | 양방향 |
| `BindTitle` | `string` | 대화 상자, 경고 대화 상자, 시트, 팝오버, 호버 카드(드로어는 `DrawerOptions`에서 제목을 가져옵니다) | 표시 |
| `BindDescription` | `string` | 대화 상자, 경고 대화 상자, 시트, 팝오버, 호버 카드 | 표시 |
| `BindError` | `string` | 폼 안의 입력, 텍스트 영역, 날짜 선택기 또는 시간 선택기. 빈 값은 내용을 지움 | 표시 |
| `BindImage` | 이미지 소스인 `string` | 이미지, 아바타 | 표시 |
| `BindMorphState` | `string` | 모프 상태가 있는 요소 | 표시 |
| `BindMotionVariant` | `string` | `WithMotion`이 있는 요소. `WithMotion` 이후에 호출 | 표시 |

- 날짜는 `YYYY-MM-DD`이고 시간은 `HH:MM:SS`입니다. 여러 날짜, 토글 또는 아코디언 섹션은 쉼표로 구분된 하나의 문자열입니다.
- 포커스된 텍스트 필드는 사용자가 입력 중인 내용을 유지합니다. 포커스를 잃거나 다음 편집이 발생할 때 새 값을 적용합니다.
- 요소가 표시할 수 없는 대상을 바인딩하면 오류가 발생하며 창이 열리지 않습니다.
- 색상 선택기는 요소가 아닙니다. 자체 `BindValue` 메서드가 있습니다.

## 창이 열린 후 바인딩하기

`fluidui.Bind`은 이미 창 안에 있는 위젯을 연결합니다. 창의 `*fluidui.UI`, 위젯의 ID, `Ref`, 그리고 변경할 대상을 지정하는 `Target`이 필요합니다. UI 스레드에서 호출하세요.

```go
_, err := fluidui.Bind(ui, "status", status, fluidui.Target[string]{Name: "text"})
```

바인딩을 해제하는 함수와, 알 수 없는 ID이거나 대상 항목을 표시할 수 없는 위젯인 경우의 오류를 반환합니다. [이벤트와 액션](/experimental/fluidui/events/#reach-the-window-from-your-code)에서는 `ui`을 가져오는 방법을 설명합니다.

## 폼

구조체를 편집하려면 각 컨트롤을 한 속성의 `fluidui.FieldOf`에 바인딩한 다음, 전체 값을 검사하고 제출하는 `fluidui.FormOf`에 넣으세요. [목록, 폼 및 데이터](/experimental/fluidui/notes-app/)를 참조하세요.

## 이름과 비밀 정보

`Named`은 `wails3 dev` 아래에서 다시 빌드해도 속성 값을 유지하며, `MarkSecret`은 해당 값이 개발 기록에 포함되지 않도록 합니다. [다시 빌드해도 상태 유지하기](/experimental/fluidui/rebuild-state/)를 참조하세요.

## 완전한 프로그램

버튼을 눌러 숫자를 세세요. 카운트를 숨기려면 체크박스의 선택을 해제하세요.

<!-- compile: state -->
```go
package main

import (
	"fmt"
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

const showBox = "show"

func main() {
	count, show := fluidui.NewProperty(0), fluidui.NewProperty(true)
	label := fluidui.Computed(count, func(n int) string {
		return fmt.Sprintf("Pressed %d times", n)
	})
	counter := func() fluidui.Element {
		return fluidui.FlexColumn(
			fluidui.Text("").BindText(label).BindVisible(show).FontSize(24),
			fluidui.Button("Add one").OnClick(func() {
				count.Set(count.Get() + 1)
			}),
			fluidui.FlexRow(
				fluidui.Checkbox().ID(showBox).BindChecked(show),
				fluidui.NewLabel("Show the count").For(showBox),
			).Gap(8),
		).Padding(24).Gap(12)
	}

	app := application.New(application.Options{
		Name: "counter",
		Mac:  application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
	})
	app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
		Title: "counter", Width: 420, Height: 220,
		Content: window.Content(counter),
	})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
```

- `count`과 `show`은 상태입니다. `label`은 `count`에서 파생되므로 둘을 동기화하기 위해 별도로 처리할 필요가 없습니다.
- 버튼은 `count`만 변경합니다. 텍스트는 그 변경을 따릅니다.
- 체크박스를 누르면 `show`에 값이 기록되고, `BindVisible`은 텍스트를 숨기거나 표시합니다.
- `For`과 함께 `NewLabel`을 사용하면 문구가 체크박스의 일부가 되어, 문구를 누르면 체크박스가 선택됩니다.

## 흔히 하는 실수

- **트리를 빌드하는 동안 값을 읽는 경우.** `.Disabled(busy.Get())`은 한 번만 결정됩니다. `Ref`와 함께 `BindEnabled`을 사용하세요.
- **`Get`이 반환한 값을 변경하기만 하는 경우.** 속성에는 변경 사실이 전달되지 않았습니다. `Set`을 호출하세요.
- **맵이나 포인터가 가리키는 구조체를 제자리에서 변경한 다음, 이를 사용해 `Set`을 호출하는 경우.** 속성이 이미 해당 맵이나 포인터를 보유하므로 두 값은 같으며 아무에게도 변경 사실이 전달되지 않습니다. 포인터 슬라이스도 마찬가지입니다. 대신 새 값을 만드세요:

  ```go
  next := maps.Clone(scores.Get())
  next["Ada"] = 10
  scores.Set(next)
  ```

- **`Watch`이나 `Computed` 함수에서 오래 걸리는 작업을 하는 경우.** 이들은 `Set`을 호출한 goroutine에서 실행됩니다. 이 goroutine은 UI 스레드일 수 있으므로 창이 멈춥니다.

다음: [이벤트와 액션](/experimental/fluidui/events/)
