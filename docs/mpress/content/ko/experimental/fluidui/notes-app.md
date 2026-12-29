---
title: "목록, 폼 및 데이터"
description: "레코드 목록, 레코드 하나를 편집하는 폼, 디스크 또는 데이터베이스에 저장하는 방법을 하나의 Go 파일로 만든 메모 앱을 통해 설명합니다."
slug: "experimental/fluidui/notes-app"
sourcePath: "experimental/fluidui/notes-app.md"
---

이 가이드에서는 대부분의 애플리케이션에 필요한 요소인 레코드 목록, 레코드 하나를 편집하는 폼, 그리고 이를 디스크나 데이터베이스에 보관할 저장소를 보여 줍니다. 하나의 파일로 작성된 완전한 메모 앱을 먼저 제시한 다음 각 부분을 설명합니다. `main.go`의 모든 내용을 이것으로 바꾸고 저장하세요.

이 가이드는 [상태와 바인딩](/experimental/fluidui/state/) 및
[이벤트와 액션](/experimental/fluidui/events/)을 이해하고 있다고 가정합니다. SQLite 저장소를 사용하는 비슷한 앱을
단계별로 빌드하려면 [FluidUI를 사용하여 Go로 메모 앱 만들기](/tutorials/05-notes-fluidui/) 튜토리얼을 따라 진행하세요.
Go 코드를 작성하지 않고 메모 앱을 만들려면
[데이터 파일로 메모 앱 만들기](/experimental/constructor/notes-app/)를 참조하세요.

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

@image{light="/assets/fluidui/notes-light.webp" dark="/assets/fluidui/notes-dark.webp" alt="메모 세 개가 있는 메모 앱. 목록에서 장보기가 선택되어 있고, 제목과 메모가 편집할 수 있도록 열려 있으며 저장 및 삭제 버튼이 표시됨" expand}

## 메모 앱의 작동 방식

### 모든 용도에 하나의 타입 사용

`Note`은 목록의 행, 폼의 값, 저장 함수의 인수, 디스크에 기록되는 데이터라는 네 가지 역할을 합니다. 필드를 한 데이터 구조에서 다른 구조로 복사할 필요가 없습니다.

### 창과 상태

`notes`은 창이며, 창에는 `Element`을 반환하는 함수만 있으면 되므로 `window.Content`이 이를 받습니다. `rows`에는 모든 메모가 들어 있습니다. `current`에는 편집 중인 메모, 즉 초안이 들어 있습니다. 이 초안의 변경 사항은 `save`이 실행될 때 `rows`에 반영됩니다.

### 목록

`fluidui.List`은 `rows`을 행마다 하나의 `Element`으로 표시합니다. 화면에 보이는 행만 존재하므로 메모가 만 개여도 화면 하나를 채우는 분량만큼의 비용만 듭니다. `Key`은 행을 식별하는 값을 지정합니다. `Select`는 선택한 행을 `current`에 복사하므로 행을 누르면 폼이 채워집니다. 어떤 행에도 없는 키를 가진 값은 아무것도 선택하지 않습니다. 이 방식으로 **새 메모**는 아직 목록에 없는 메모를 만들기 시작하며, 행을 삭제하면 `current`이 비워집니다.

### ID

테스트에서 누르거나, 입력하거나, 읽는 대상에만 ID가 있으며, ID는 상수이므로 오타가 있으면 컴파일에 실패합니다. 그 밖의 요소에는 ID가 필요하지 않습니다. 창은 나머지 요소를 그 위치로 식별하고, 목록의 행에 있는 요소도 행 안의 위치로 식별합니다.

### 필드와 파생 값

`fluidui.FieldOf`은 `current`의 필드 하나를 컨트롤이 바인딩할 수 있는 형태로 제공합니다. 따라서 **제목**에 입력하면 `Title`은 변경되지만 `Body`은 그대로 유지됩니다. `fluidui.Computed`은 값을 파생하고 그 값을 최신 상태로 유지합니다. 여기서는 메모 개수를 구하고, 폼과 안내 문구 중 무엇을 표시할지 결정합니다.

### 폼과 액션

`fluidui.FormOf`은 `current`을 사용하는 폼입니다. 필요한 것은 `Required`뿐입니다. 제목을 비워 둔 채 **저장**을 누르면 필드에 그 이유가 표시되고 포커스가 이동합니다. 기본 변형의 마지막 버튼은 폼을 제출하며, 한 줄 필드에서 Enter를 눌러도 폼이 제출됩니다. 그러면 `save`가 그 시점의 메모를 인수로 받아 실행됩니다. 액션은 UI 스레드 밖에서 한 번에 하나씩 순서대로 실행되므로 `save`과 `remove`은 잠금 없이 `rows`을 읽고 설정할 수 있습니다. `DoWith`과 `fluidui.With`은 **삭제**에도 같은 방식을 적용합니다.

### 디스크에 저장

`fluidui.Keep`은 변경될 때마다 UI 스레드 밖에서 `store`을 호출하므로 인터페이스가 디스크 작업을 기다리지 않습니다. 저장 중에 변경 사항이 추가로 들어오면 최신 내용만 기록됩니다. `store`은 새 파일을 쓴 다음 이름을 바꾸므로 쓰기에 실패해도 아무것도 손실되지 않습니다. 저장할 데이터는 애플리케이션 옆이 아니라 `os.UserConfigDir()`에 보관하세요. 애플리케이션이 쓰기 권한이 없는 위치에 있을 수 있기 때문입니다.

### 오류

액션이나 `Keep`이 오류를 반환하면 토스트에 오류가 표시되므로 `store`은 무엇이 잘못되었는지만 알려 주면 됩니다. 기본 동작은 바꿀 수 있습니다. `UI.OnActionError`은 모든 실패를 전달받습니다.

## 레코드 목록

레코드 목록은 슬라이스의 `fluidui.Property`, 행을 만드는 함수, 그리고 `Key`으로 구성됩니다. `main.go`을 다음 내용으로 바꾸고 실행하세요. 제목이 같은 메모 두 개가 있습니다.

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

@image{light="/assets/fluidui/rows-light.webp" dark="/assets/fluidui/rows-dark.webp" alt="제목이 같은 레코드 두 개 중 두 번째 레코드가 선택되어 있고, 아래 필드에 그 본문과 어떤 메모가 열렸는지가 표시됨" expand}

### 행에 키가 필요한 이유

두 번째 행을 누르면 **밀가루와 버터**가 나타납니다. 행에 무엇이 표시되든 `Key`이 그 행을 식별하는 값은 `ID`이라고 지정하기 때문입니다. 이 덕분에 선택한 행을 안전하게 저장하거나 삭제할 수 있습니다. 키는 고유하고 비어 있지 않아야 하며 레코드를 편집하는 동안 바뀌면 안 됩니다. 따라서 제목이 아닌 ID를 사용하세요. `Select`에는 `Key`이 필요하며, 이것이 없으면 시작되지 않습니다.

### 행 선택 및 열기

`Select`은 전체 행의 복사본을 `current`에 보관하며, 폼은 이 복사본을 편집합니다. `OnRow`은 선택된 행을 받아 액션 큐에서 실행되므로 실행 시간이 길어도 되며, 해당 행은 선택 당시의 상태로 전달됩니다.

### 목록 높이

목록에 높이를 지정하지 않으면 부모 영역을 가득 채웁니다. 스크롤되는 요소 안에는 채울 높이가 없으므로 목록은 창 높이를 한도로 행 전체의 높이만큼 커지고, 나머지 내용은 목록 자체에서 스크롤됩니다.

## 데이터베이스에 저장

### 테이블 정의

`pkg/data`은 순수 Go로 구조체를 SQLite에 보관하므로 빌드에 C 라이브러리가 추가되지 않습니다. 구조체가 스키마이며 SQL은 사용하지 않으므로 폼, 행, 레코드가 하나의 값입니다.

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
store, err := data.Open[Note](db) // makes the table, or adds what is new
if err != nil {
	log.Fatal(err)
}
all, err := store.Rows(data.OrderBy("Title")) // a live list, loaded before the window opens
if err != nil {
	log.Fatal(err)
}
```

### 인터페이스에 바인딩

`all`은 다른 `Ref`과 같은 방식으로 바인딩됩니다. `store.Put`과 `store.Delete`은 폼과 액션이 각각 받는 함수이며, 그 사이에 다른 계층은 없습니다. 위의 전체 애플리케이션에서와 마찬가지로 `fields`은 폼의 필드를 나타냅니다.

```go
fluidui.List(all, row).ID(noteList).Key(noteID).Select(current)
fluidui.FormOf(current, store.Put, fields...).ID(noteForm)
fluidui.Button("Delete").ID(deleteButton).DoWith(fluidui.With(current, store.Delete))
fluidui.Button("New note").ID(newButton).OnClick(func() { current.Set(Note{ID: data.NewID()}) })
```

쓰기 작업은 다른 액션과 마찬가지로 UI 스레드 밖에서 실행되며, 액션이 끝날 때에는 목록에도 그 결과가 반영되어 있습니다. 실패는 해당 액션의 오류가 됩니다. 초안을 만들 때 ID를 지정하여 두 번 저장해도 하나의 레코드가 업데이트되도록 하세요.

### 의존성 및 이름 변경

처음으로 import한 후 `go mod tidy`을 실행하면 드라이버가 `go.mod`에 추가됩니다. `pkg/data`을 한 번도 import하지 않는 프로젝트에는 SQLite가 포함되지 않습니다. 필드 이름을 바꾸려면 ``Heading string `data:"Title"` ``처럼 이전 이름이 들어 있는 태그로 ID를 유지하세요. 그러면 열과 그 값이 그대로 유지됩니다. 나머지 내용은 `go doc github.com/wailsapp/wails/v3/pkg/data`에서 확인할 수 있습니다.

다음: [화면 및 탐색](/experimental/fluidui/screens/).
