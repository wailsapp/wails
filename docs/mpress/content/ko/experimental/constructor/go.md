---
title: "뷰를 Go에 연결하기"
description: "뷰를 Go 속성과 액션에 바인딩하고, 폼과 목록 및 시작 시 불러온 데이터를 사용하며, Go와 뷰를 함께 구성하고, JSON을 벗어나세요."
slug: "experimental/constructor/go"
sourcePath: "experimental/constructor/go.md"
---

뷰에는 로직이 들어가지 않습니다. 뷰는 Go 상태와 액션의 이름을 지정하고, Wails는 이를 연결합니다.

@image{light="/assets/constructor/events-light.webp" dark="/assets/constructor/events-dark.webp" alt="Save 버튼의 Properties: 레이블, variant, 바인딩과 preferences.save를 호출하는 Click 이벤트" expand}

## 속성과 액션 추가하기

`views/preferences.go`에 카운터를 추가하세요. 구조체에 새 필드 두 개를 추가하고 그 아래에 새 메서드 하나를 추가합니다.

```go
type Preferences struct {
	Name       fluidui.Property[string]
	Updates    fluidui.Property[bool]
	Appearance fluidui.Property[string]
	Status     fluidui.Property[string]
	Count      fluidui.Property[string]
	taps       int
}

// Tap counts presses of the Tap button.
func (p *Preferences) Tap() error {
	p.taps++
	p.Count.Set(fmt.Sprintf("Tapped %d times", p.taps))
	return nil
}
```

내보낸 필드는 뷰에서 바인딩할 수 있으며, 내보내지 않은 필드는 직접 사용할 수 있습니다. 속성의 `Get()`는 값을 읽고 `Set()`는 값을 변경하며, 뷰는 그 변경을 따릅니다. 저장하면 실행 프로세스가 바인딩을 다시 생성하고 빌드한 뒤 재시작합니다.

### 뷰에서 새 이름 사용하기

이제 새 이름을 사용할 수 있으며 Constructor에도 표시됩니다. 뷰에서 페이지의 `children` 목록에 다음 두 노드를 Save 버튼 뒤에 추가하세요.

```json
{
  "id": "tap",
  "type": "button",
  "props": { "label": "Tap" },
  "events": { "click": "preferences.tap" }
},
{
  "id": "count",
  "type": "text",
  "props": { "text": "" },
  "bindings": { "text": { "source": "preferences.count", "mode": "oneWay" } }
}
```

`preferences.tap`는 `Preferences` 타입의 `Tap` 메서드를 뜻하고, `preferences.count`는 해당 타입의 `Count` 필드를 뜻합니다. 컴파일이 필요했던 변경은 Go 변경이었습니다. 그 뒤의 뷰 변경에는 컴파일이 필요하지 않았습니다.

## 폼, 목록 및 데이터

### 폼

폼에는 액션 하나가 필요합니다. 필드와 버튼을 `form`에 넣고 해당 폼의 `submit` 이벤트를 연결하세요.

```json
{
  "id": "note",
  "type": "form",
  "props": { "reset": true },
  "events": { "submit": "notes.save" },
  "children": [
    {
      "id": "title",
      "type": "input",
      "props": { "label": "Title", "required": true },
      "bindings": {
        "value": { "source": "notes.title", "mode": "twoWay" },
        "error": { "source": "notes.titleError", "mode": "oneWay" }
      }
    },
    { "id": "save", "type": "button", "props": { "label": "Save" } }
  ]
}
```

`submit`는 한 줄 필드에서 Enter를 누르거나 폼의 마지막 기본 버튼을 누르면 실행됩니다. `required`, `pattern`, `minlength`, `inputType` 같은 규칙은 필드를 벗어날 때와 제출할 때 실행됩니다. 검증에 실패한 필드에는 이유가 표시되고 액션은 실행되지 않습니다. 필드에 직접 작성한 메시지를 표시하려면 액션에서 `error`에 바인딩된 속성을 설정하세요. `reset`는 성공적으로 제출된 뒤 폼을 지웁니다. 전체 목록은 각 프로젝트의 `AGENTS.md`에 있습니다.

### 목록

레코드 목록은 뷰로 작성한 `fluidui.List`의 [레코드 목록](/experimental/fluidui/notes-app/#lists-of-records)입니다. Constructor에서 **Blank** 템플릿이나 다른 템플릿으로 만든 프로젝트에 하나를 구성하세요.

1. Library에서 <strong>List</strong>를 추가하고 마우스 오른쪽 버튼으로 클릭한 다음 <strong>Bind rows (records)…</strong>를 선택하세요.
2. `notes` 같은 이름을 입력하고 Enter를 누르세요. `views/home.go`에는 행 속성이 추가되며, 행에 사용할 구조체가 없으면 구조체도 추가됩니다.

   ```go
   type Home struct {
   	Message fluidui.Property[string]
   	Notes   fluidui.Property[[]Note]
   }

   // Note is one record. ID identifies it, so keep it unique and unchanging: a list
   // follows its rows, and finds the chosen one, by this and never by what they say.
   type Note struct {
   	ID    string
   	Title string
   }
   ```

   구조체 이름은 속성 이름에서 가져옵니다. 프로젝트에 이미 구조체가 있으면 팝오버에서 각 구조체에 대해 **New rows of**도 제공합니다. 같은 단계에서 목록도 연결됩니다. `id`가 행 키가 되고, `{row.title}`를 표시하는 Text가 포함된 Row가 반복할 행이 됩니다. 그때까지 구조체를 변경하지 않았다면 Undo 한 번으로 Go 코드를 포함해 이 모든 변경을 취소할 수 있습니다. 캔버스와 Preview에는 샘플 행 세 개가 표시되며, 첫 번째 행을 편집합니다.
3. 목록을 마우스 오른쪽 버튼으로 클릭하고 <strong>Bind selected (the chosen record)…</strong>를 선택한 다음 Enter를 누르세요. 그러면 `Selected fluidui.Property[Note]`가 추가되고 선택한 행의 값이 그곳에 보관됩니다.
4. `Note`에 필드를 추가하면 해당 필드를 사용할 수 있는 모든 위치에 표시됩니다. 직접 입력하지 않고 `{row.title}`를 사용하려면 행의 컨트롤을 마우스 오른쪽 버튼으로 클릭하고 <strong>Show a row field…</strong>를 선택하거나 Inspector의 <strong>Row field</strong>를 사용하세요. 다른 곳의 Input을 마우스 오른쪽 버튼으로 클릭하면 <strong>Bind value…</strong>에 `home.selected.title`가 표시되며, 이를 통해 선택한 레코드의 해당 필드를 편집할 수 있습니다.
5. 목록의 <strong>On click…</strong>는 행을 전달받는 액션 `func (h *Home)
   Opened(row Note) error`를 만듭니다. 행 안의 버튼도 같은 방식으로 동작하며, 이를 이용해 행에 Delete를 추가합니다.

#### 행 키 선택하기

Inspector의 **Row key**에서는 구조체 필드 중 하나를 선택합니다. Constructor는 `id`를 먼저 선택하고, 그다음 `uuid` 또는 `guid`, 이어서 `noteID`처럼 구조체 자체의 필드, `ID`로 끝나는 필드, 마지막으로 `key` 또는 `slug`를 선택합니다. 해당하는 필드가 하나도 없으면 아무것도 선택하지 않고 그 사실을 알리며, 제목은 사용하지 않습니다. 제목이 같은 노트 두 개가 하나의 행이 되는 이유가 바로 이것입니다.

#### 뷰 파일의 목록

뷰 파일에서 같은 목록은 다음과 같습니다.

```json
{
  "id": "notes",
  "type": "list",
  "props": { "rowKey": "id" },
  "bindings": {
    "rows": { "source": "home.notes", "mode": "oneWay" },
    "selected": { "source": "home.selected", "mode": "twoWay" }
  },
  "events": { "click": "home.opened" },
  "children": [
    {
      "id": "row",
      "type": "row",
      "children": [{ "id": "title", "type": "text", "props": { "text": "{row.title}" } }]
    }
  ]
}
```

- 유일한 자식이 행입니다. 행에 컨트롤을 두 개 이상 넣으려면 `row` 또는 `card`를 사용하세요.
- 행 안의 텍스트에 있는 `{row.title}`는 해당 행의 `Title`이고, `ID`는 `{row.id}`입니다. 행은 값으로 구성되므로 이러한 요소는 있지만 `bindings`는 없습니다. 애플리케이션은 뷰를 불러올 때 구조체에 없는 필드를 지목합니다. `wails3 edit check`는 구조체를 확인할 수 없으므로 샘플 행에 필드가 없을 때만 경고합니다.
- 행도 같은 방식으로 모양을 선택합니다. badge의 `"variant": "{row.tone}"` 또는 `style`에 있는 `"background": "{row.colour}"`를 사용합니다. 컴포넌트가 받을 수 없는 값은 기본값으로 표시되고 한 번 보고됩니다. 행 밖에서는 대신 `variant` 또는 `style.background`를 문자열 속성에 바인딩하세요.
- `rows`는 단방향이며, `selected`에는 `rowKey`가 필요합니다. `string`, `bool`, `float64` 또는 `[]string`인 `selected`의 필드는 `home.selected.title`처럼 이름으로 바인딩할 수 있습니다.
- 구조체를 받는 액션에는 목록의 `click`나 행 안의 컨트롤에서 해당 행이 전달됩니다. 그 밖의 위치에서는 `"with": { "click": "home.selected" }`를 사용해 값의 출처를 지정하세요.

#### 일반 텍스트 목록

텍스트만 포함된 목록도 `fluidui.Property[[]string]`일 수 있습니다. 행에는 `items`를 사용하고, 선택한 항목을 보관하는 `fluidui.Property[string]`에는 `value`를 사용하며, **Selectable**을 켭니다. `value`를 바인딩하면 Constructor가 Selectable을 켭니다. `props`의 `items`는 캔버스용 샘플 행이며, 애플리케이션에서는 대신 속성을 표시합니다.

```json
{
  "id": "tags",
  "type": "list",
  "props": { "selectable": true, "items": ["Home", "Work"] },
  "bindings": {
    "items": { "source": "home.tags", "mode": "oneWay" },
    "value": { "source": "home.tag", "mode": "twoWay" }
  }
}
```

텍스트 행은 표시하는 내용만으로 식별되며 다른 식별 정보는 없습니다. 같은 내용을 표시하는 두 행은 하나의 선택 항목입니다. `value`에는 텍스트가 보관되므로 어느 행을 눌렀는지 구별할 수 없고, 두 행 모두 선택되었음을 나타내도록 표시됩니다. 사용자가 저장하거나 삭제할 수 있는 항목에는 이 형식을 사용하지 마세요. 두 행이 일치하면 샘플 행에 대해 `wails3 edit check`가 경고하고, 행이 Go에서 제공될 때는 개발 실행 중 터미널과 Console에 경고가 출력됩니다.

Go에서 `value`를 설정하면 `selected`를 설정할 때와 마찬가지로 선택 표시가 이동하며, 값을 지우면 아무것도 선택되지 않습니다.

### 애플리케이션 시작 시 데이터 불러오기

페이지를 마우스 오른쪽 버튼으로 클릭하고 <strong>로드 시…</strong>를 선택하세요. 그러면 뷰의 타입에 빈 메서드가 추가됩니다.

```go
// Load is an action home.view.json can call.
func (h *Home) Load() error {
	return nil
}
```

다음과 같이 로드할 내용을 메서드에 작성하세요.
`h.Notes.Set([]Note{{ID: "1", Title: "First note"}})`

뷰가 처음 열릴 때 UI 스레드 밖에서 한 번 실행됩니다. 저장으로 뷰가 다시 로드되어도 재실행되지 않으며, 창을 닫았다가 다시 열어도 재실행되지 않습니다. `LoadView` 전에 `main.go`에서 실행할 수도 있으며, Settings는 이 방식으로 `preferences.Open()`를 호출합니다.

저장할 내용은 애플리케이션 옆이 아니라 `os.UserConfigDir()`에 보관하세요. 애플리케이션이 있는 위치에는 쓰기 권한이 없을 수 있습니다. Settings의 `views/preferences.go`가 이 작업을 수행합니다.

## Go와 뷰 함께 사용하기

### 뷰 안에 Go 넣기

뷰에는 Go를 넣을 수 있습니다. `fluidui.Element`를 반환하는 메서드를 뷰의 타입에 추가하세요.

```go
// Stamp is Go inside the view.
func (h *Home) Stamp() fluidui.Element {
	return fluidui.Button("Drawn by Go").Do(func() error {
		h.Message.Set("Pressed in Go")
		return nil
	})
}
```

Library에서 **Go element**를 추가하고 Inspector의 **Slot**에 `home.stamp`를 선택하세요. Constructor는 사용자의 Go 코드를 실행하지 않으므로 캔버스와 Preview에는 `Go element · home.stamp`라고 표시된 자리표시자가 나타나고, 실행 중인 애플리케이션에는 버튼이 표시됩니다. 뷰 파일에서는 노드 하나로 표현됩니다.

```json
{ "id": "stamp", "type": "go-element", "props": { "slot": "home.stamp" } }
```

`views.Register`가 메서드를 자동으로 연결합니다. 뷰의 타입에 속하지 않는 함수라면 `LoadView` 전에 `bindings.Slot("home.stamp", build)`를 호출하세요.

### Go 안에 뷰 넣기

Go에도 뷰를 넣을 수 있습니다. `Element`는 직접 만든 트리에 불러온 뷰를 넣습니다. 이 뷰는 주변 요소의 스킨을 따르며, 바인딩과 액션은 창에서와 동일하게 작동합니다.

```go
home := &views.Home{}
bindings := view.NewBindings()
views.Register(bindings, home)
page, err := view.LoadView(views.Files, "home.view.json", bindings)
if err != nil {
	log.Fatal(err)
}
app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
	Title: "Notes", Width: 760, Height: 640,
	Content: window.Content(func() fluidui.Element {
		return fluidui.FlexRow(
			fluidui.Button("From Go").Do(func() error {
				home.Message.Set("Set by the Go around it")
				return nil
			}),
			page.Element("home"),
		).Gap(12).Padding(12)
	}),
})
```

## 뷰를 Go로 변환하기(eject)

화면이 뷰로 감당하기 어려울 만큼 커졌다면 다음 명령을 한 번 실행해 Go 코드로 작성하세요:

```sh
wails3 edit eject --view home.view.json
```

그러면 직접 입력했을 생성자 코드를 사용해 `func HomeView(home *Home) fluidui.Element`이 포함된 `views/home_view.go`을 작성합니다. 행 목록은 `Key`, `Select`, `OnRow`이 포함된 `fluidui.List`으로 변환됩니다. 이 파일은 사용자가 직접 관리합니다. 생성된 파일임을 나타내는 헤더가 없고 어떤 도구도 파일을 다시 읽어 들이지 않으므로 변환은 단방향이며, eject는 이 파일을 덮어쓰지 않습니다. `main.go`에서 다음과 같이 표시하세요:

```go
home := &views.Home{}
app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
	Title: "Notes", Width: 560, Height: 620,
	Content: window.Content(func() fluidui.Element { return views.HomeView(home) }),
})
```

### 승계되지 않는 항목

Eject는 승계되지 않은 항목을 출력하며, 각 항목은 코드에서 `TODO`으로 표시됩니다. 일반적인 예는 바인딩된 텍스트입니다. 뷰는 속성에 값이 생길 때까지 자체 텍스트를 표시하지만, Go에서는 속성을 표시하므로 Go에서 값을 설정하세요. Constructor에는 이 작업을 위한 버튼이 없으므로 터미널에서 실행하세요.

다음: [데이터 파일로 만드는 메모 앱](/experimental/constructor/notes-app/).
