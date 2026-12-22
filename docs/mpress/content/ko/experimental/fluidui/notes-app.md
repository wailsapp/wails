---
title: "메모 앱 작성하기"
description: "하나의 Go 파일로 만드는 메모 앱입니다. 속성, 액션, 목록을 살펴본 다음 데이터베이스에 레코드를 저장합니다."
slug: "experimental/fluidui/notes-app"
sourcePath: "experimental/fluidui/notes-app.md"
---

이것은 메모 목록, 메모 하나를 편집하는 폼, 디스크의 JSON까지 하나의 파일에 담은 완전한 애플리케이션입니다. `main.go`의 내용을 모두 이것으로 바꾸고 저장하세요.

좀 더 천천히 단계별로 진행하는 버전에서는 각 부분을 하나씩 만들고 데이터베이스에 저장합니다.
이 과정을 따라 하려면 [FluidUI를 사용해 Go로 메모 앱 만들기](/tutorials/05-notes-fluidui/)를 읽어 보세요. Go 코드를 작성하지 않고
메모 앱을 만들려면 [데이터 파일로 메모 앱 만들기](/experimental/constructor/notes-app/)를 참조하세요.

## 전체 애플리케이션

<!-- compile: notes -->
```go
// Command notes is a notes application in one file: a list of structs, a form on a
// struct, and JSON kept under the user's config directory.
package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

// Note is the form, the row, the action's argument and the stored record.
type Note struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	Body  string `json:"body"`
}

func noteID(n Note) string { return n.ID }

// The IDs of what a test presses, types into and reads. Nothing else needs one: a
// window names the rest by their place.
const (
	newButton    = "new"
	noteList     = "notes"
	noteCount    = "count"
	hint         = "nothing"
	noteForm     = "note"
	titleField   = "title"
	titleInput   = "title-input"
	bodyInput    = "body-input"
	saveButton   = "save"
	deleteButton = "delete"
)

func load(file string) ([]Note, error) {
	data, err := os.ReadFile(file)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var notes []Note
	return notes, json.Unmarshal(data, &notes)
}

// store replaces the file in one step, so a failed write loses nothing.
func store(file string, notes []Note) error {
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(notes, "", "  ")
	if err != nil {
		return err
	}
	if err := os.WriteFile(file+".tmp", data, 0o644); err != nil {
		return err
	}
	return os.Rename(file+".tmp", file)
}

// notes is the window. It reads the notes first, so a file it cannot read stops here.
func notes() fluidui.Element {
	dir, err := os.UserConfigDir()
	if err != nil {
		log.Fatal(err)
	}
	file := filepath.Join(dir, "wails-notes", "notes.json")
	stored, err := load(file)
	if err != nil {
		log.Fatal(err)
	}
	rows := fluidui.NewProperty(stored)
	current := fluidui.NewProperty(Note{})
	fluidui.Keep(rows, func(all []Note) error { return store(file, all) })

	save := func(n Note) error {
		all := rows.Get()
		if i := slices.IndexFunc(all, func(o Note) bool { return o.ID == n.ID }); i >= 0 {
			all[i] = n
		} else {
			all = append(all, n)
		}
		rows.Set(all)
		return nil
	}
	remove := func(n Note) error {
		rows.Set(slices.DeleteFunc(rows.Get(), func(o Note) bool { return o.ID == n.ID }))
		return nil
	}
	row := func(n Note) fluidui.Element {
		return fluidui.FlexColumn(fluidui.Text(n.Title).Weight(600), fluidui.Text(n.Body).FontSize(12)).Gap(2)
	}
	editing := fluidui.Computed(current, func(n Note) bool { return n.ID != "" })
	idle := fluidui.Computed(current, func(n Note) bool { return n.ID == "" })
	count := fluidui.Computed(rows, func(all []Note) string {
		if len(all) == 1 {
			return "1 note"
		}
		return fmt.Sprint(len(all), " notes")
	})
	title := fluidui.FieldOf(current, func(n *Note) *string { return &n.Title })
	body := fluidui.FieldOf(current, func(n *Note) *string { return &n.Body })

	return fluidui.FlexRow(
		fluidui.FlexColumn(
			fluidui.Button("New note").ID(newButton).OnClick(func() {
				current.Set(Note{ID: strconv.FormatInt(time.Now().UnixNano(), 36)})
			}),
			fluidui.List(rows, row).ID(noteList).Key(noteID).Select(current).Grow(1),
			fluidui.Text("").ID(noteCount).BindText(count).FontSize(12),
		).Width(fluidui.Px(280)).NoShrink().Gap(8).Padding(12),
		fluidui.Text("Choose a note, or start a new one.").ID(hint).BindVisible(idle).Grow(1).Padding(24),
		fluidui.FormOf(current, save,
			fluidui.Field(fluidui.Input().ID(titleInput).BindValue(title)).ID(titleField).Label("Title").Required(),
			fluidui.Field(fluidui.Textarea().ID(bodyInput).BindValue(body).Height(fluidui.Px(320))).Label("Note"),
			fluidui.FlexRow(
				fluidui.Button("Save").ID(saveButton),
				fluidui.Button("Delete").ID(deleteButton).Variant(fluidui.Destructive).DoWith(fluidui.With(current, remove)),
			).Gap(8),
		).ID(noteForm).BindVisible(editing).Grow(1).Padding(24),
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

@image{light="/assets/fluidui/notes-light.webp" dark="/assets/fluidui/notes-dark.webp" alt="메모 세 개가 있는 메모 앱. 목록에서 Groceries가 선택되어 있고, 제목과 메모가 편집할 수 있도록 열려 있으며 Save 및 Delete 버튼이 표시되어 있음" expand}

## 메모 앱의 작동 방식

### 모든 용도에 하나의 타입 사용하기

`Note`은 네 가지 역할을 합니다. 목록의 행, 폼의 값, 저장 함수의 인수, 디스크에 기록되는 데이터입니다. 한 형태에서 다른 형태로 필드를 복사할 필요가 없습니다.

### 창과 상태

`notes`은 창이며, 창에는 `Element`을 반환하는 함수만 있으면 되므로 `window.Content`이 이를 받습니다. `rows`에는 모든 메모가 들어 있습니다. `current`에는 편집 중인 메모, 즉 초안이 들어 있습니다. 이 초안의 변경 사항은 `save`이 실행될 때 `rows`에 반영됩니다.

### 목록

`fluidui.List`은 `rows`을 표시하며, 각 행에는 `Element`이 하나씩 있습니다. 화면에 보이는 행만 존재하므로 메모가 만 개여도 화면 하나를 채우는 만큼의 비용만 듭니다. `Key`은 행을 식별하는 값을 지정합니다. `Select`는 선택한 행을 `current`에 복사하므로 행을 누르면 폼이 채워집니다. 어떤 행에도 없는 키를 가진 값은 아무것도 선택하지 않습니다. 이 방식으로 **새 메모**는 아직 목록에 없는 메모를 만들기 시작하며, 행을 삭제하면 `current`이 비워집니다.

### ID

테스트에서 누르거나, 입력하거나, 읽는 항목에만 ID가 있습니다. ID는 상수이므로 오타가 있으면 컴파일에 실패합니다. 그 밖의 항목에는 ID가 필요하지 않습니다. 창은 나머지 항목을 위치로 식별하고, 목록의 행 안에 있는 항목도 해당 행에서의 위치로 식별합니다.

### 필드와 파생 값

`fluidui.FieldOf`은 `current`의 필드 하나를 컨트롤이 바인딩할 수 있는 형태로 제공합니다. 따라서 **제목**에 입력하면 `Title`은 변경되지만 `Body`은 그대로 유지됩니다. `fluidui.Computed`은 값을 파생하고 그 값을 최신 상태로 유지합니다. 여기서는 메모 개수와 폼 및 안내 문구 중 무엇을 표시할지 파생합니다.

### 폼과 액션

`fluidui.FormOf`은 `current`을 사용하는 폼입니다. `Required`만 있으면 됩니다. 제목이 빈 상태에서 **저장**을 누르면 해당 필드에 이유가 표시되고 포커스가 이동합니다. 기본 변형의 마지막 버튼은 폼을 제출하며, 한 줄 필드에서 Enter를 눌러도 마찬가지입니다. 그러면 `save`가 그 시점의 메모를 인수로 받아 실행됩니다. 액션은 UI 스레드 밖에서 한 번에 하나씩 순서대로 실행되므로 `save`과 `remove`은 잠금 없이 `rows`을 읽고 설정할 수 있습니다. `DoWith`과 `fluidui.With`은 **삭제**에도 같은 처리를 적용합니다.

### 디스크에 저장하기

`fluidui.Keep`은 변경될 때마다 UI 스레드 밖에서 `store`을 호출하므로 인터페이스가 디스크 작업을 기다리지 않습니다. 저장 중에 변경 사항이 추가로 들어오면 가장 최신 내용만 기록됩니다. `store`은 새 파일을 작성한 뒤 이름을 바꾸므로 쓰기에 실패해도 아무것도 손실되지 않습니다. 저장할 데이터는 애플리케이션 옆이 아니라 `os.UserConfigDir()`에 보관하세요. 애플리케이션이 쓰기 권한이 없는 위치에 있을 수 있습니다.

### 오류

액션이나 `Keep`이 오류를 반환하면 토스트에 표시되므로 `store`은 무엇이 잘못되었는지만 설명하면 됩니다. 기본 동작은 교체할 수 있습니다. `UI.OnActionError`는 모든 실패를 전달받습니다.

## 레코드 목록

레코드 목록은 슬라이스의 `fluidui.Property`, 행을 만드는 함수, `Key`으로 구성됩니다. `main.go`를 다음 코드로 바꾸고 실행하세요. 제목이 같은 메모 두 개가 있습니다:

<!-- compile: rows -->
```go
package main

import (
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

type Note struct {
	ID, Title, Body string
}

func main() {
	notes := fluidui.NewProperty([]Note{
		{"1", "Shopping list", "Milk and eggs"},
		{"2", "Shopping list", "Flour and butter"},
	})
	current, opened := fluidui.NewProperty(Note{}), fluidui.NewProperty("Nothing opened yet")
	body := fluidui.FieldOf(current, func(n *Note) *string { return &n.Body })
	records := func() fluidui.Element {
		return fluidui.FlexColumn(
			fluidui.List(notes, func(n Note) fluidui.Element { return fluidui.Text(n.Title) }).
				Key(func(n Note) string { return n.ID }).
				Select(current).
				OnRow(func(n Note) error {
					opened.Set("Opened note " + n.ID)
					return nil
				}).Height(fluidui.Px(120)),
			fluidui.Input().BindValue(body).Fluid(),
			fluidui.Text("").BindText(opened).Muted(),
		).Padding(24).Gap(12)
	}

	app := application.New(application.Options{
		Name: "Records",
		Mac:  application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
	})
	app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
		Title: "Records", Width: 420, Height: 300,
		Content: window.Content(records),
	})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
```

@image{light="/assets/fluidui/rows-light.webp" dark="/assets/fluidui/rows-dark.webp" alt="제목이 같은 레코드 두 개 중 두 번째 레코드가 선택되어 있고, 아래 필드에 본문과 어떤 메모가 열렸는지가 표시되어 있음" expand}

### 행에 키가 필요한 이유

두 번째 행을 누르면 **Flour and butter**가 나타납니다. 행에 무엇이 표시되든 `Key`이 해당 행의 `ID`을 식별자로 지정하기 때문입니다. 덕분에 선택한 행을 안전하게 저장하거나 삭제할 수 있습니다. 키는 고유해야 하고 비어 있으면 안 되며 레코드를 편집하는 동안 바뀌어서도 안 됩니다. 따라서 제목이 아닌 ID를 사용하세요. `Select`에는 `Key`이 필요하며, 이것이 없으면 시작되지 않습니다.

### 행 선택하고 열기

`Select`은 전체 행의 복사본을 `current`에 보관하며, 폼은 이 복사본을 편집합니다. `OnRow`는 선택된 행을 인수로 받아 액션 큐에서 실행되므로 시간이 오래 걸려도 됩니다. 이때 전달되는 행은 선택된 시점의 상태입니다.

### 목록 높이

목록에 높이를 지정하지 않으면 부모 영역을 채웁니다. 스크롤되는 요소 안에는 채울 높이가 없으므로 목록은 행 전체의 높이만큼 늘어나되 창 높이까지만 커지고, 나머지는 목록 자체에서 스크롤됩니다.

## 맨 위로 스크롤하기

스크롤 영역은 콘텐츠가 바뀌어도 오프셋을 유지하므로 다른 항목을 표시하는 페이지는 이전 항목에서 마지막으로 머물렀던 위치에서 시작합니다. 사용자가 이동할 때 `UI.ScrollTo`을 호출하고, 맨 위를 나타내려면 `0, 0`을 사용하세요. `ui`는 창의 `*fluidui.UI`, 즉 창의 `window.View`에 있는 `UI` 필드입니다:

```go
const pageArea = "page" // the ID given to the page's fluidui.ScrollArea

nav := fluidui.NewNav("notes") // the name of the page to start on, not an ID
nav.Watch(func(string) {
	ui.Post(func() { _ = ui.ScrollTo(pageArea, 0, 0) })
})
```

`ScrollToSmooth`은 같은 인수를 받고 해당 위치까지 부드럽게 스크롤합니다. 둘 다 오프셋을 콘텐츠 범위로 제한하며, ID가 스크롤 영역을 가리키지 않으면 오류를 반환합니다.

## 데이터베이스에 저장하기

### 테이블 정의하기

`pkg/data`은 순수 Go로 SQLite에 구조체를 저장하므로 빌드에 C 라이브러리를 추가하지 않습니다. 구조체 자체가 스키마이고 SQL은 없으므로 폼, 행, 레코드가 하나의 값입니다:

```go
type Note struct {
	ID    string
	Title string
	Body  string
}

db, err := data.OpenApp("notes") // data.db in the user's config folder
if err != nil {
	log.Fatal(err)
}
notes, err := data.Open[Note](db) // makes the table, or adds what is new
if err != nil {
	log.Fatal(err)
}
all, err := notes.Rows(data.OrderBy("Title")) // a live list, loaded before the window opens
if err != nil {
	log.Fatal(err)
}
```

### 인터페이스에 바인딩하기

`all`은 다른 `Ref`과 같은 방식으로 바인딩됩니다. `notes.Put`와 `notes.Delete`은 폼과 액션이 받는 함수이며, 중간에 다른 계층은 없습니다:

```go
fluidui.List(all, row).ID(noteList).Key(noteID).Select(current)
fluidui.FormOf(current, notes.Put, fields...).ID(noteForm)
fluidui.Button("Delete").ID(deleteButton).DoWith(fluidui.With(current, notes.Delete))
fluidui.Button("New note").ID(newButton).OnClick(func() { current.Set(Note{ID: data.NewID()}) })
```

쓰기 작업은 다른 액션과 마찬가지로 UI 스레드 밖에서 실행되며, 액션이 끝날 때에는 목록에도 결과가 반영되어 있습니다. 실패는 액션의 오류가 됩니다. 초안을 만들 때 ID를 지정하여 두 번 저장해도 하나의 레코드가 업데이트되도록 하세요.

### 의존성과 이름 변경

처음으로 import한 뒤 `go mod tidy`을 실행하세요. 그러면 드라이버가 `go.mod`에 추가됩니다. `pkg/data`를 전혀 import하지 않는 프로젝트에는 SQLite가 포함되지 않습니다. 필드 이름을 바꾸려면 ``Heading string `data:"Title"` ``처럼 이전 이름을 담은 태그로 ID를 유지하세요. 그러면 열과 그 값이 그대로 유지됩니다. 나머지는 `go doc github.com/wailsapp/wails/v3/pkg/data`에서 확인할 수 있습니다.

다음: [창](/experimental/fluidui/windows/).
