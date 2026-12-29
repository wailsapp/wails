---
title: "FluidUI로 만드는 Go 메모 앱"
description: "웹 프런트엔드 없이, GPU로 그려지고 SQLite에 저장되는 메모 애플리케이션을 하나의 Go 파일에 직접 작성합니다"
slug: "tutorials/05-notes-fluidui"
sourcePath: "tutorials/05-notes-fluidui.md"
---

이 튜토리얼에서는 하나의 Go 파일로 메모 애플리케이션을 작성합니다. HTML도, JavaScript도, 웹 뷰도 없습니다. 모든 위젯은 GPU가 그리며, Go 코드 전체가 곧 인터페이스입니다.

![완성된 메모 애플리케이션](/assets/tutorials/notes-fluidui/finished.png)

@note{type="caution" title="실험적 기능"}
FluidUI는 선택해서 사용하는 실험적 기능입니다. 이 튜토리얼을 시작하기 전에 [활성화](/experimental/fluidui/#turn-it-on)하세요.

@end

@note{type="tip"}
한 단계로 만들 수 있고 JSON 파일에 저장하는 비슷한 앱은 [목록, 폼 및 데이터](/experimental/fluidui/notes-app/)를 참조하세요. Go 코드를 작성하지 않고 만들려면 [데이터 파일로 만드는 메모 앱](/experimental/constructor/notes-app/)을 참조하세요.

@end

## 만들게 될 기능

- 왼쪽에는 메모 목록, 오른쪽에는 메모 하나를 편집하는 양식
- 새로 만들기, 저장 및 삭제
- SQL 없이 SQLite에 저장
- 다른 사람에게 전달할 수 있도록 패키징된 애플리케이션
- iOS와 Android에서 실행되는 동일한 애플리케이션

## 배우게 될 내용

- 하나의 구조체만으로 행, 양식 및 저장된 레코드를 모두 나타낼 수 있는 이유
- 속성으로 상태를 위젯에 연결하는 방법
- 액션을 사용해 느린 작업을 인터페이스와 분리하는 방법
- Wails 애플리케이션의 구성 방식: `application.New`, `app.Window`에서 생성하는 창 및 `app.Run`
- 하나의 레이아웃을 창과 휴대전화 모두에 맞추는 방법
- 에이전트처럼 터미널에서 애플리케이션을 살펴보는 방법

## FluidUI 설치

[Go 1.26](https://go.dev/dl/) 이상과 Git, 그리고 시스템별 필수 구성 요소가 필요합니다. `wails3`을 설치하세요. 다음 단계에서 FluidUI 템플릿으로 프로젝트를 만들면 해당 프로젝트에 FluidUI가 활성화됩니다. 자세한 내용은 [활성화](/experimental/fluidui/#turn-it-on)를 참조하세요.

@tabs{sync-key="platform"}
[macOS]
`xcode-select --install`에서 제공하는 Xcode Command Line Tools도 필요합니다.

```bash
export PATH="$(go env GOPATH)/bin:$PATH"
go install github.com/wailsapp/wails/v3/cmd/wails3@latest
wails3 version
```

[Windows]
PowerShell에서 다음을 실행하세요.

```powershell
$env:Path = "$(go env GOPATH)\bin;$env:Path"
go install github.com/wailsapp/wails/v3/cmd/wails3@latest
wails3 version
```

[Linux]
C 컴파일러와 GTK 4 및 WebKitGTK 6.0 개발 패키지도 필요합니다. Ubuntu 또는 Debian에서는 `sudo apt install build-essential pkg-config libgtk-4-dev libwebkitgtk-6.0-dev`을 사용하세요.

```bash
export PATH="$(go env GOPATH)/bin:$PATH"
go install github.com/wailsapp/wails/v3/cmd/wails3@latest
wails3 version
```

@end

`wails3`에서 예상하지 못한 내용이 출력된다면, `PATH`에서 이전 `wails3`이 새 버전보다 앞에 있을 수 있습니다. `which -a wails3`(PowerShell에서는 `where.exe wails3`)을 실행하면 시도되는 순서대로 모든 사본이 표시됩니다.

@note{type="tip" title="GPU가 없는 가상 머신"}
Windows 또는 Linux에서는 사용하는 모든 터미널에서 `export WAILS_FLUIDUI_SOFTWARE=1`을 실행해야 합니다. 그렇지 않으면 애플리케이션이 중지되고 그 이유를 알려 줍니다. PowerShell에서는 `$env:WAILS_FLUIDUI_SOFTWARE = "1"`입니다.

@end

## 앱 빌드

@steps
### 프로젝트 만들기

Go 템플릿을 이름으로 지정하세요. `-t`이 없으면 `wails3 init`에서 웹 프런트엔드를 만듭니다.

```bash
wails3 init -n notes -t fluid-starter
cd notes
wails3 dev
```

처음 실행할 때는 렌더러를 준비하고 툴킷을 컴파일하므로 1~2분 정도 걸립니다. 그러면 창이 열리고 이름을 묻습니다. 이름을 입력하고 **인사하기**를 누르세요.

![시작용 애플리케이션](/assets/tutorials/notes-fluidui/hello.png)

`wails3 dev`을 계속 실행해 두세요. `.go` 파일을 저장할 때마다 애플리케이션을 다시 빌드하고 시작합니다. 코드가 컴파일되지 않으면 터미널에 오류가 표시되며, 오류를 수정할 때까지 애플리케이션은 열린 상태로 유지됩니다.

`main.go`을 여세요. 이 파일 하나가 애플리케이션 전체입니다.

### 메모 목록 표시

`main.go`의 모든 내용을 다음 코드로 바꾸고 저장하세요.

<!-- compile: list -->
```go
package main

import (
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

// Note is the only shape in this application.
type Note struct {
	ID    string
	Title string
	Body  string
}

func noteID(n Note) string { return n.ID }

func noteRow(n Note) fluidui.Element {
	return fluidui.FlexColumn(
		fluidui.Text(n.Title).Weight(600),
		fluidui.Text(n.Body).FontSize(12),
	).Gap(2)
}

func notes() fluidui.Element {
	rows := fluidui.NewProperty([]Note{
		{ID: "1", Title: "Shopping", Body: "Milk and eggs"},
		{ID: "2", Title: "Shopping", Body: "Bread"},
		{ID: "3", Title: "Ideas", Body: "Write a notes app"},
	})

	return fluidui.FlexRow(
		fluidui.FlexColumn(
			fluidui.List(rows, noteRow).Key(noteID).Grow(1),
		).Width(fluidui.Px(280)).NoShrink().Gap(8).Padding(12),
	)
}

func main() {
	app := application.New(application.Options{
		Name: "Notes",
		Mac:  application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
	})
	app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
		Title: "Notes", Width: 900, Height: 600,
		Content: window.Content(notes),
	})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
```

![목록에 표시된 메모 세 개](/assets/tutorials/notes-fluidui/list.png)

`main`부터 살펴보세요. 모든 Wails 애플리케이션에서 동일하기 때문입니다. `application.New`은 애플리케이션을 만듭니다. 이 애플리케이션은 이름, 메뉴, 대화 상자, 서비스, 이벤트처럼 창의 콘텐츠가 아닌 모든 것을 소유합니다. 창은 `app.Window`에서 생성되며, `NewFluidUIWindow`은 제목과 크기를 지정해 창 하나를 요청합니다. `app.Run`은 애플리케이션을 시작하고 종료될 때까지 실행합니다. macOS에서는 반환하지 않습니다. macOS에서는 별도로 종료하도록 요청하지 않는 한 마지막 창이 닫혀도 애플리케이션이 계속 실행되며, `Mac` 줄이 종료를 요청합니다. Windows와 Linux에서는 자동으로 종료됩니다.

`window.Content`은 창에 표시되는 내용입니다. 첫 프레임 전에 실행되어 창의 모든 콘텐츠를 반환하는 함수를 받습니다.

`fluidui.Property`은 상태이며 어느 goroutine에서든 안전하게 사용할 수 있습니다. 모든 위젯은 `Element`입니다. 생성자 다음에 수정자를 연이어 호출하는 방식입니다. 레이아웃은 flexbox이므로 `FlexRow`는 자식 요소를 나란히 배치하고, `Grow(1)`은 남는 높이를 목록에 할당합니다.

`fluidui.List`은 메모마다 `Element`을 하나씩 그립니다. 화면에 보이는 행만 존재하므로 메모가 1만 개여도 한 화면 분량과 같은 비용만 듭니다. `Key`는 행을 식별하는 값을 지정합니다. 따라서 두 메모의 제목이 모두 "Shopping"이어도 서로 다른 두 메모로 유지됩니다.

### 양식에서 메모 편집

`main.go`을 다시 바꾸세요. 다음 코드는 편집 중인 메모인 `current`과 해당 메모의 양식을 추가합니다.

<!-- compile: form -->
```go
package main

import (
	"log"
	"slices"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

// Note is the only shape in this application.
type Note struct {
	ID    string
	Title string
	Body  string
}

func noteID(n Note) string { return n.ID }

func noteRow(n Note) fluidui.Element {
	return fluidui.FlexColumn(
		fluidui.Text(n.Title).Weight(600),
		fluidui.Text(n.Body).FontSize(12),
	).Gap(2)
}

func notes() fluidui.Element {
	rows := fluidui.NewProperty([]Note{
		{ID: "1", Title: "Shopping", Body: "Milk and eggs"},
		{ID: "2", Title: "Shopping", Body: "Bread"},
		{ID: "3", Title: "Ideas", Body: "Write a notes app"},
	})
	current := fluidui.NewProperty(Note{})
	title := fluidui.FieldOf(current, func(n *Note) *string { return &n.Title })
	body := fluidui.FieldOf(current, func(n *Note) *string { return &n.Body })

	save := func(n Note) error {
		all := slices.Clone(rows.Get())
		i := slices.IndexFunc(all, func(o Note) bool { return o.ID == n.ID })
		if i < 0 {
			all = append(all, n)
		} else {
			all[i] = n
		}
		rows.Set(all)
		return nil
	}

	return fluidui.FlexRow(
		fluidui.FlexColumn(
			fluidui.List(rows, noteRow).Key(noteID).Select(current).Grow(1),
		).Width(fluidui.Px(280)).NoShrink().Gap(8).Padding(12),
		fluidui.FormOf(current, save,
			fluidui.Field(fluidui.Input().BindValue(title)).Label("Title").Required(),
			fluidui.Field(fluidui.Textarea().BindValue(body).Height(fluidui.Px(320))).Label("Note"),
			fluidui.FlexRow(fluidui.Button("Save")),
		).Grow(1).Padding(24),
	)
}

func main() {
	app := application.New(application.Options{
		Name: "Notes",
		Mac:  application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
	})
	app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
		Title: "Notes", Width: 900, Height: 600,
		Content: window.Content(notes),
	})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
```

두 번째 "Shopping" 행을 누르세요. 양식에 "Bread"가 표시됩니다. 내용을 바꾸고 **저장**을 누르면 행에도 변경 내용이 반영됩니다. 제목을 지우고 **저장**을 누르면 필드에 저장할 수 없는 이유가 표시됩니다.

![양식에 열린 메모](/assets/tutorials/notes-fluidui/form.png)

`Select`은 선택한 행을 `current`에 복사합니다. `current`은 초안입니다. 입력하는 내용에 따라 초안은 변경되지만, `save`이 실행되기 전까지 목록은 바뀌지 않습니다.

`fluidui.FieldOf`은 구조체의 필드 하나를 컨트롤이 바인딩할 수 있는 형태로 제공합니다. 따라서 **제목**에 입력하면 `Title`은 변경되지만 `Body`은 그대로 유지됩니다. `BindValue`는 컨트롤을 양방향으로 연결합니다.

`fluidui.FormOf`은 `current`에 연결된 양식입니다. 유효성 검사에는 `Required`만 있으면 됩니다. 양식에서 마지막 기본 버튼을 누르면 제출되며, 한 줄 필드에서 Enter를 눌러도 마찬가지입니다. `save`은 바로 그 순간의 메모를 받습니다.

### 새 메모 추가 및 삭제

`main.go`을 한 번 더 바꾸세요.

<!-- compile: actions -->
```go
package main

import (
	"log"
	"slices"
	"strconv"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

// Note is the only shape in this application.
type Note struct {
	ID    string
	Title string
	Body  string
}

func noteID(n Note) string { return n.ID }

func noteRow(n Note) fluidui.Element {
	return fluidui.FlexColumn(
		fluidui.Text(n.Title).Weight(600),
		fluidui.Text(n.Body).FontSize(12),
	).Gap(2)
}

func notes() fluidui.Element {
	rows := fluidui.NewProperty([]Note{
		{ID: "1", Title: "Shopping", Body: "Milk and eggs"},
		{ID: "2", Title: "Shopping", Body: "Bread"},
		{ID: "3", Title: "Ideas", Body: "Write a notes app"},
	})
	current := fluidui.NewProperty(Note{})
	title := fluidui.FieldOf(current, func(n *Note) *string { return &n.Title })
	body := fluidui.FieldOf(current, func(n *Note) *string { return &n.Body })
	editing := fluidui.Computed(current, func(n Note) bool { return n.ID != "" })
	idle := fluidui.Computed(current, func(n Note) bool { return n.ID == "" })

	save := func(n Note) error {
		all := slices.Clone(rows.Get())
		i := slices.IndexFunc(all, func(o Note) bool { return o.ID == n.ID })
		if i < 0 {
			all = append(all, n)
		} else {
			all[i] = n
		}
		rows.Set(all)
		return nil
	}
	remove := func(n Note) error {
		rows.Set(slices.DeleteFunc(slices.Clone(rows.Get()), func(o Note) bool { return o.ID == n.ID }))
		return nil
	}

	return fluidui.FlexRow(
		fluidui.FlexColumn(
			fluidui.Button("New note").OnClick(func() {
				current.Set(Note{ID: strconv.FormatInt(time.Now().UnixNano(), 36)})
			}),
			fluidui.List(rows, noteRow).Key(noteID).Select(current).Grow(1),
		).Width(fluidui.Px(280)).NoShrink().Gap(8).Padding(12),
		fluidui.Text("Choose a note, or start a new one.").BindVisible(idle).Grow(1).Padding(24),
		fluidui.FormOf(current, save,
			fluidui.Field(fluidui.Input().BindValue(title)).Label("Title").Required(),
			fluidui.Field(fluidui.Textarea().BindValue(body).Height(fluidui.Px(320))).Label("Note"),
			fluidui.FlexRow(
				fluidui.Button("Save"),
				fluidui.Button("Delete").Variant(fluidui.Destructive).DoWith(fluidui.With(current, remove)),
			).Gap(8),
		).BindVisible(editing).Grow(1).Padding(24),
	)
}

func main() {
	app := application.New(application.Options{
		Name: "Notes",
		Mac:  application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
	})
	app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
		Title: "Notes", Width: 900, Height: 600,
		Content: window.Content(notes),
	})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
```

**새 메모**를 누르고 내용을 입력한 뒤 저장하세요. 그런 다음 해당 메모를 선택하고 **삭제**를 누르세요.

![아무것도 선택되지 않은 애플리케이션](/assets/tutorials/notes-fluidui/actions.png)

`fluidui.Computed`은 값을 파생하고 최신 상태로 유지합니다. 여기서는 양식과 안내 문구 중 무엇을 표시할지 결정합니다. 새 메모에는 ID가 즉시 할당되지만 아직 목록에는 없습니다. 어떤 행에도 없는 키를 가진 값을 사용하면 아무것도 선택되지 않기 때문입니다. 선택한 행을 삭제하면 `current`이 비워져 안내 문구가 다시 나타납니다.

액션은 UI 스레드 밖에서 한 번에 하나씩 순서대로 실행됩니다. 따라서 `save`과 `remove`은 잠금 없이 `rows`을 읽고 설정할 수 있으며, 실행 시간이 아무리 오래 걸려도 됩니다. `DoWith`과 `fluidui.With`는 버튼을 누른 순간의 메모를 **삭제**에 전달합니다.

액션이 오류를 반환하면 애플리케이션에서 토스트로 표시합니다.

### 데이터베이스에 메모 저장

애플리케이션을 닫으면 메모가 사라집니다. 이를 해결하려면 `main.go`을 다음 코드로 바꾸세요.

<!-- compile: data -->
```go
package main

import (
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/data"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

// Note is the form, the row, the action's argument and the stored record.
type Note struct {
	ID    string
	Title string
	Body  string
}

func noteID(n Note) string { return n.ID }

func noteRow(n Note) fluidui.Element {
	return fluidui.FlexColumn(
		fluidui.Text(n.Title).Weight(600),
		fluidui.Text(n.Body).FontSize(12),
	).Gap(2)
}

func notes() fluidui.Element {
	db, err := data.OpenApp("notes")
	if err != nil {
		log.Fatal(err)
	}
	store, err := data.Open[Note](db)
	if err != nil {
		log.Fatal(err)
	}
	rows, err := store.Rows(data.OrderBy("Title"))
	if err != nil {
		log.Fatal(err)
	}

	current := fluidui.NewProperty(Note{})
	title := fluidui.FieldOf(current, func(n *Note) *string { return &n.Title })
	body := fluidui.FieldOf(current, func(n *Note) *string { return &n.Body })
	editing := fluidui.Computed(current, func(n Note) bool { return n.ID != "" })
	idle := fluidui.Computed(current, func(n Note) bool { return n.ID == "" })

	return fluidui.FlexRow(
		fluidui.FlexColumn(
			fluidui.Button("New note").OnClick(func() {
				current.Set(Note{ID: data.NewID()})
			}),
			fluidui.List(rows, noteRow).Key(noteID).Select(current).Grow(1),
		).Width(fluidui.Px(280)).NoShrink().Gap(8).Padding(12),
		fluidui.Text("Choose a note, or start a new one.").BindVisible(idle).Grow(1).Padding(24),
		fluidui.FormOf(current, store.Put,
			fluidui.Field(fluidui.Input().BindValue(title)).Label("Title").Required(),
			fluidui.Field(fluidui.Textarea().BindValue(body).Height(fluidui.Px(320))).Label("Note"),
			fluidui.FlexRow(
				fluidui.Button("Save"),
				fluidui.Button("Delete").Variant(fluidui.Destructive).DoWith(fluidui.With(current, store.Delete)),
			).Gap(8),
		).BindVisible(editing).Grow(1).Padding(24),
	)
}

func main() {
	app := application.New(application.Options{
		Name: "Notes",
		Mac:  application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
	})
	app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
		Title: "Notes", Width: 900, Height: 600,
		Content: window.Content(notes),
	})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
```

`pkg/data`은 새로 추가한 import이므로 `go.mod`에 해당 드라이버가 필요합니다. 같은 폴더에서 두 번째 터미널을 열고 다음 명령을 한 번 실행하세요.

```bash
go mod tidy
```

`wails3 dev`은 `go.mod`의 변경을 감지해 다시 빌드합니다. 이전 `wails3`로 만든 프로젝트에서는 Go 파일만 감시하므로 `main.go`을 다시 저장하세요. 애플리케이션은 빈 목록으로 시작합니다. 메모를 추가하고 창을 닫은 뒤 다시 실행해도 메모가 그대로 남아 있습니다.

이전 단계와 비교해 보세요. `save` 및 `remove`와 함께 샘플 데이터도 사라졌습니다. 구조체가 스키마 역할을 합니다. `data.Open`가 테이블을 만들거나 새 항목을 추가하므로 SQL은 없습니다. `store.Rows`는 다른 속성과 마찬가지로 바인딩되는 실시간 목록이므로 쓰기 작업이 발생할 때마다 목록이 갱신됩니다. `store.Put` 및 `store.Delete`의 형태는 `FormOf` 및 `With`가 받는 형태와 같으므로 그대로 연결할 수 있습니다.

`data.OpenApp("notes")`는 `data.db`을 애플리케이션 옆이 아니라 사용자 구성 폴더에 보관합니다. 애플리케이션이 쓰기 권한이 없는 위치에 있을 수도 있기 때문입니다. 순수 Go로 구현된 SQLite이므로 빌드에 C 라이브러리를 추가하지 않으며, `pkg/data`을 임포트하지 않는 프로젝트에는 포함되지 않습니다.

### 모양 변경하기

위젯 세트는 하나뿐입니다. 스킨은 위젯의 모양과 움직임만 바꾸며 동작은 절대 바꾸지 않습니다. 모양은 창이 아니라 콘텐츠에 속하므로 `window.Content`의 옵션입니다. 임포트에 `"github.com/wailsapp/wails/v3/pkg/fluidui/skins"`을 추가하고 `main`을 다음 내용으로 바꾸세요:

<!-- compile: theme -->
```go
func main() {
	brand, err := skins.ParseTheme("brand", []byte(`{
		"extends": "australis",
		"tokens": { "primary": "#6d28d9", "ring": "{primary}", "radius": "14px" },
		"dark": { "primary": "#a78bfa" }
	}`))
	if err != nil {
		log.Fatal(err)
	}
	app := application.New(application.Options{
		Name: "Notes",
		Mac:  application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
	})
	app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
		Title: "Notes", Width: 900, Height: 600,
		Content: window.Content(notes, window.Theme(brand)),
	})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
```

테마는 위젯을 교체하는 대신 동일한 위젯을 변경하므로 모든 컨트롤에 적용됩니다. 토큰의 철자가 틀리면 사용할 수 있는 이름과 함께 오류가 보고됩니다. 창은 시스템의 밝은 모드 또는 어두운 모드 설정을 따릅니다.

### 두 번째 창 열기

두 번째 창은 두 번째 호출로 만듭니다. 이 창은 동일한 실시간 목록에서 노트 수를 가져와 표시하므로 저장할 때마다 갱신됩니다. 두 창에서 데이터베이스를 공유할 수 있도록 데이터베이스를 `main`으로 옮기고, `OnShutdown`에서 닫습니다. macOS에서는 애플리케이션이 종료될 때 `app.Run`가 반환되지 않으므로 `main`의 `defer`가 실행되지 않을 수 있습니다. `OnShutdown`가 실행될 때는 진행 중이던 저장 작업이 모두 완료된 상태입니다. `main.go`을 다음 내용으로 바꾸세요:

<!-- compile: windows -->
```go
package main

import (
	"fmt"
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/data"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

// Note is the form, the row, the action's argument and the stored record.
type Note struct {
	ID    string
	Title string
	Body  string
}

func noteID(n Note) string { return n.ID }

func noteRow(n Note) fluidui.Element {
	return fluidui.FlexColumn(
		fluidui.Text(n.Title).Weight(600),
		fluidui.Text(n.Body).FontSize(12),
	).Gap(2)
}

func notes(store *data.Store[Note], rows fluidui.Ref[[]Note]) fluidui.Element {
	current := fluidui.NewProperty(Note{})
	title := fluidui.FieldOf(current, func(n *Note) *string { return &n.Title })
	body := fluidui.FieldOf(current, func(n *Note) *string { return &n.Body })
	editing := fluidui.Computed(current, func(n Note) bool { return n.ID != "" })
	idle := fluidui.Computed(current, func(n Note) bool { return n.ID == "" })

	return fluidui.FlexRow(
		fluidui.FlexColumn(
			fluidui.Button("New note").OnClick(func() {
				current.Set(Note{ID: data.NewID()})
			}),
			fluidui.List(rows, noteRow).Key(noteID).Select(current).Grow(1),
		).Width(fluidui.Px(280)).NoShrink().Gap(8).Padding(12),
		fluidui.Text("Choose a note, or start a new one.").BindVisible(idle).Grow(1).Padding(24),
		fluidui.FormOf(current, store.Put,
			fluidui.Field(fluidui.Input().BindValue(title)).Label("Title").Required(),
			fluidui.Field(fluidui.Textarea().BindValue(body).Height(fluidui.Px(320))).Label("Note"),
			fluidui.FlexRow(
				fluidui.Button("Save"),
				fluidui.Button("Delete").Variant(fluidui.Destructive).DoWith(fluidui.With(current, store.Delete)),
			).Gap(8),
		).BindVisible(editing).Grow(1).Padding(24),
	)
}

func stats(rows fluidui.Ref[[]Note]) fluidui.Element {
	count := fluidui.Computed(rows, func(all []Note) string {
		if len(all) == 1 {
			return "1 note"
		}
		return fmt.Sprint(len(all), " notes")
	})
	return fluidui.Text("").BindText(count).FontSize(24).Weight(600).Padding(24)
}

func main() {
	db, err := data.OpenApp("notes")
	if err != nil {
		log.Fatal(err)
	}
	store, err := data.Open[Note](db)
	if err != nil {
		log.Fatal(err)
	}
	rows, err := store.Rows(data.OrderBy("Title"))
	if err != nil {
		log.Fatal(err)
	}

	app := application.New(application.Options{
		Name:       "Notes",
		Mac:        application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
		OnShutdown: func() { db.Close() },
	})
	app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
		Title: "Notes", Width: 900, Height: 600,
		Content: window.Content(func() fluidui.Element { return notes(store, rows) }),
	})
	app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
		Name: "stats", Title: "Stats", Width: 260, Height: 120,
		Content: window.Content(func() fluidui.Element { return stats(rows) }),
	})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
```

두 창 모두 화면 가운데 열리고 나중에 만든 창이 위에 표시되므로 Stats 창을 옆으로 옮기세요. 한 창에서 노트를 저장하면 다른 창의 개수가 바뀝니다. 각 창에는 자체 위젯이 있지만, 두 창에 바인딩된 값은 하나의 값입니다.

`NewFluidUIWindow`은 언제든 작동하므로 버튼의 `Do`에서도 창을 열 수 있습니다. 이와 같은 작은 창에서는 `Width` 및 `Height` 대신 `SizeToContent: true`를 설정할 수 있으며, 표시하는 콘텐츠의 크기에 맞춰 열립니다. 지정한 `Width`는 고정되고 높이는 계산되므로, `fluidui.Text` 또는 `fluidui.NewTypography`의 텍스트는 `.Truncate()`이 한 줄로 제한하지 않는 한 해당 너비에서 줄바꿈됩니다. 반환값은 Wails 창이므로 `SetTitle`, `Close`을 비롯한 나머지 창 API를 사용할 수 있으며, `app.Window.GetByName("stats")`으로 이 창을 찾을 수 있습니다. 옵션 이름은 웹 창과 동일하며 `MinWidth`, `X`, `Frameless`, `Mac` 등이 있습니다. `app.Window.NewWithOptions`을 사용하면 같은 애플리케이션에서 이러한 창과 웹 창을 함께 둘 수 있습니다.

이 애플리케이션은 일반적인 Wails 애플리케이션이므로 Wails의 나머지 기능도 모두 사용할 수 있습니다. 메뉴는 `app.Menu.Set`에 넣고, Windows 및 Linux에서 메뉴를 표시하는 창에는 `UseApplicationMenu: true`을 사용합니다. 서비스는 `application.Options`에 넣고 이벤트는 `app.Event`을 통해 전달하며, 이 튜토리얼 시리즈의 다른 부분과 같은 방식입니다.

### 터미널에서 살펴보기

Ctrl+C로 `wails3 dev`을 중지하세요. 에이전트는 다음과 같은 방법으로 작업을 확인하며, 여러분도 그렇게 할 수 있습니다:

```bash
wails3 shot --out notes.png
wails3 shot --dark --width 800 --height 600 --out dark.png
```

`wails3 shot`은 프로젝트를 빌드하고 실행한 뒤, 첫 번째 창을 화면 밖의 창에 렌더링하고 중지합니다. 빌드 오류는 텍스트로 반환됩니다. `go doc`은 모든 위젯을 다루는 참고 자료입니다:

```bash
go doc github.com/wailsapp/wails/v3/pkg/fluidui
go doc github.com/wailsapp/wails/v3/pkg/fluidui Element
go doc github.com/wailsapp/wails/v3/pkg/data Store
```

프로젝트의 `AGENTS.md`은 에이전트에게도 같은 내용을 알려 주므로, "노트 아래에 단어 수를 추가해 줘"와 같은 변경을 요청할 수 있습니다. 에이전트가 실행 중인 애플리케이션도 조작하게 하려면 주소를 지정해 시작하세요:

@tabs{sync-key="platform"}
[macOS]
```bash
WAILS_FLUIDUI_MCP=127.0.0.1:8765 wails3 dev
```

[Windows]
PowerShell에서:

```powershell
$env:WAILS_FLUIDUI_MCP = "127.0.0.1:8765"; wails3 dev
```

[Linux]
```bash
WAILS_FLUIDUI_MCP=127.0.0.1:8765 wails3 dev
```

@end

이렇게 하면 모든 위젯을 나열하고 클릭하고 입력하고 스크린샷을 찍고 발생한 일을 읽을 수 있는 도구와 함께 [MCP](https://modelcontextprotocol.io)가 `http://127.0.0.1:8765/mcp`에서 제공됩니다. 주소를 설정하지 않으면 비활성화되며, 빌드된 애플리케이션에서는 전혀 제공할 수 없습니다.

### 휴대전화에서 실행하기

동일한 파일이 iOS와 Android에서 실행됩니다. 휴대폰에서는 두 가지가 다릅니다. 화면이 좁고 애플리케이션의 첫 번째 창만 표시되므로 Stats는 나타나지 않습니다.

목록의 너비는 280픽셀이고 폼이 나머지 공간을 차지하므로, 휴대전화에서는 폼에 사용할 공간이 거의 남지 않습니다. 대신 행이 줄바꿈되도록 하세요. `Basis`은 각 부분이 원하는 너비이고, `Grow`는 남은 공간에서 해당 부분이 차지하는 비율이며, `Wrap`은 들어갈 공간이 없는 부분을 별도의 줄로 옮깁니다. 넓은 창에서는 이전과 마찬가지로 목록과 폼이 나란히 배치되고, 휴대전화에서는 목록이 폼 위로 이동합니다. `notes` 함수를 다음과 같이 바꾸세요:

<!-- compile: phone -->
```go
func notes(store *data.Store[Note], rows fluidui.Ref[[]Note]) fluidui.Element {
	current := fluidui.NewProperty(Note{})
	title := fluidui.FieldOf(current, func(n *Note) *string { return &n.Title })
	body := fluidui.FieldOf(current, func(n *Note) *string { return &n.Body })
	editing := fluidui.Computed(current, func(n Note) bool { return n.ID != "" })
	idle := fluidui.Computed(current, func(n Note) bool { return n.ID == "" })

	return fluidui.FlexRow(
		fluidui.FlexColumn(
			fluidui.Button("New note").OnClick(func() {
				current.Set(Note{ID: data.NewID()})
			}),
			fluidui.List(rows, noteRow).Key(noteID).Select(current).Grow(1),
		).Basis(fluidui.Px(280)).Grow(1).Gap(8).Padding(12),
		fluidui.Text("Choose a note, or start a new one.").BindVisible(idle).Basis(fluidui.Px(320)).Grow(2).Padding(24),
		fluidui.FormOf(current, store.Put,
			fluidui.Field(fluidui.Input().BindValue(title)).Label("Title").Required(),
			fluidui.Field(fluidui.Textarea().BindValue(body).Height(fluidui.Px(320))).Label("Note"),
			fluidui.FlexRow(
				fluidui.Button("Save"),
				fluidui.Button("Delete").Variant(fluidui.Destructive).DoWith(fluidui.With(current, store.Delete)),
			).Gap(8),
		).BindVisible(editing).Basis(fluidui.Px(320)).Grow(2).Padding(24),
	).Wrap()
}
```

네 가지가 변경되었습니다. 목록의 `.Width(fluidui.Px(280)).NoShrink()`은 이제 `.Basis(fluidui.Px(280)).Grow(1)`이고, 텍스트와 폼에서는 `.Grow(1)` 대신 `.Basis(fluidui.Px(320)).Grow(2)`을 사용하며, 행 끝에는 `.Wrap()`이 추가되었습니다. `wails3 dev`을 실행하고 창을 좁히면 폼이 목록 아래로 이동합니다.

휴대전화에 설치하려면 [휴대전화 및 태블릿](/experimental/fluidui/mobile/#what-you-need)에 나열된 항목을 설치하세요. iPhone용으로는 Mac에 Xcode를 설치하고, Android용으로는 NDK가 포함된 Android SDK를 설치합니다. 그런 다음 프로젝트에서 다음을 실행하세요:

```bash
# The iOS Simulator
wails3 run --target ios/arm64
# The Android Emulator on a Mac with Apple silicon, or an Android phone (not yet tried)
wails3 run --target android/arm64
# The Android Emulator on a Linux or Windows PC, or an Intel Mac
wails3 run --target android/amd64
```

각 명령은 애플리케이션을 빌드하고 설치한 후 실행합니다. 메모는 휴대전화의 애플리케이션 전용 저장소에 보관됩니다.

PC의 Android Emulator는 x86_64 Android를 실행합니다. 이 환경은 최신 시스템 호출이 도입되기 전부터 x86_64에 남아 있던 일부 시스템 호출을 사용하는 애플리케이션을 중지하며, `data`에서 사용하는 SQLite가 이러한 호출을 수행합니다. 이 문제가 업스트림에서 수정될 때까지는 `android/amd64`을 실행하기 전에 프로젝트가 패치된 복사본을 가리키도록 설정하세요.

```bash
go mod edit -replace modernc.org/libc=github.com/wailsapp/libc@v1.67.6-wails.1
go mod tidy
```

휴대전화와 Apple silicon이 탑재된 Mac의 에뮬레이터는 arm64 Android를 실행하므로 이 작업이 전혀 필요하지 않습니다.

@video{src="/assets/videos/notes-phones-av1.mp4, /assets/videos/notes-phones-h264.mp4" poster="/assets/videos/notes-phones-poster.webp" title="iOS Simulator와 Android Emulator에서 실행되는 메모 애플리케이션: 메모 두 개를 추가하고 열어 본 후 하나를 삭제하는 모습" width="1248" height="1320"}

@image{light="/assets/tutorials/notes-fluidui/phones-light.webp" dark="/assets/tutorials/notes-fluidui/phones-dark.webp" alt="iOS Simulator와 Android Emulator에서 실행 중인 메모 애플리케이션. 양식 위 목록에 메모 두 개가 있고, 양식에는 첫 번째 메모가 표시되어 있음"}

iPhone에서는 화면의 빈 부분을 탭하여 키보드를 숨기세요. Android 키보드에는 이를 위한 키가 있습니다. `wails3 shot`과 MCP 주소는 데스크톱용이며, 휴대전화 빌드에는 둘 다 없습니다.

### 빌드하여 전달하기

```bash
wails3 build
wails3 package
```

`wails3 build`은 애플리케이션을 `bin/`에 배치하며, 다른 파일은 필요하지 않습니다. `wails3 package`는 다른 사람에게 전달할 파일도 추가합니다. macOS에서는 `.dmg`, Windows에서는 다른 소프트웨어를 설치할 필요가 없는 설치 프로그램, Linux에서는 `.deb`, `.rpm`, Arch 및 AppImage 패키지를 추가하며, 모두 `bin/`에 저장됩니다. 이 명령은 `wails.yaml`이 `formats` 아래에 나열하는 항목을 생성하고, 이 컴퓨터에서 생성할 수 없는 항목은 이유를 제시하고 건너뜁니다.

파일 관리자에서 패키징된 애플리케이션을 열고 노트를 추가한 다음, 닫았다가 다시 여세요.

@end

## 문제가 발생하는 경우

| 표시되는 내용 | 의미 |
| --- | --- |
| `wails3 init`의 `invalid remote git URL` | 사용 중인 `wails3`이 `fluid-starter`을 알지 못하므로 이전 버전입니다. `wails3 version`을 확인하세요 |
| `wails3`이 도움말을 출력하고 아무 작업도 하지 않음 | 명령을 알지 못하는 동일한 이전 버전입니다 |
| `pkg/data`에 대한 `no required module provides package` 또는 `missing go.sum entry` | 프로젝트에서 `go mod tidy`을 실행하세요. Go가 제안하는 `go get` 줄은 여기서 필요한 명령이 아닙니다 |
| Android Emulator에서 애플리케이션이 열리자마자 닫히고, 로그에 `hardware GPU required`이 표시됩니다. | 에뮬레이터가 소프트웨어 렌더링을 사용하고 있습니다. 컴퓨터의 GPU를 사용하도록 다음과 같이 시작하세요. `emulator -avd <name> -gpu host` |
| `wails3 run`의 `requires an Android NDK` | [휴대전화 및 태블릿](/experimental/fluidui/mobile/#android-tools)에 나온 대로 NDK를 설치하고 `ANDROID_HOME`을 설정하세요 |
| 애플리케이션이 시작을 거부하며 렌더링을 언급함 | 이 컴퓨터에는 툴킷에서 사용할 수 있는 GPU가 없습니다. Windows 또는 Linux에서는 한 번 실행할 때 `WAILS_FLUIDUI_SOFTWARE=1`을 설정하세요. macOS에서는 GPU가 필요합니다. |

## 다음 단계

- [FluidUI의 작동 방식](/experimental/fluidui/how-it-works/)에서는 이 튜토리얼에서 사용한 개념을 설명하며, 이어지는 가이드에서는 각 개념을 더 자세히 다룹니다
- 브라우저에서 문서 웹사이트를 열려면 `wails3 docs`을 실행하세요.
- [Windows 가이드](/experimental/fluidui/windows/)에서는 모든 Wails 애플리케이션에서 동일하게 사용하는 메뉴, 대화 상자 및 트레이를 다룹니다
- 비주얼 편집기인 Constructor에서는 드래그 앤 드롭으로 동일한 위젯을 만들 수 있습니다. `wails3 constructor`을 실행하세요
- 이 튜토리얼 때문에 추측해야 했던 부분을 포함하여 [발견한 내용을 알려 주세요](https://github.com/wailsapp/wails/discussions/categories/experiments)
