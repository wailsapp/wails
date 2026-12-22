---
title: "데이터 파일로 만드는 메모 앱"
description: "직접 Go 코드를 작성하지 않고 뷰와 데이터 파일로 메모 애플리케이션을 빌드합니다."
slug: "experimental/constructor/notes-app"
sourcePath: "experimental/constructor/notes-app.md"
---

지금까지는 모두 Go에서 시작했습니다. 이번에는 다릅니다. 명령 네 개로 작성한 내용을 저장하는 메모 앱을 만듭니다.

@image{light="/assets/constructor/notes-design-light.webp" dark="/assets/constructor/notes-design-dark.webp" alt="Constructor의 Notes 예제: 캔버스에 있는 목록, 편집기, 상태 표시줄이 각각 해당 속성이나 액션에 연결되어 있습니다" expand}

```sh
wails3 init -n notes -t views-blank
cd notes
wails3 edit data new note --fields 'title!,body:text,done:bool'
wails3 edit data scaffold note --view home --replace
wails3 dev
```

## 만들어지는 결과

New, Save, Delete가 있는 폼 옆에 메모 목록이 표시됩니다. 메모는 애플리케이션 폴더의 `os.UserConfigDir()` 아래에 있는 `data.db`에 저장되며, 다음에 시작할 때도 그대로 남아 있습니다.
첫 번째 객체는 데이터베이스를 프로젝트에 추가하므로 `go mod tidy`를 실행합니다. 데이터 파일이 없는 프로젝트에는 SQLite가 포함되지 않습니다.

## 데이터 객체 만들기

`wails3 edit data new`가 메모의 단일 진실 공급원인 `views/data/note.data.json`을 작성했습니다.
항상 같은 순서를 유지하는 파일 하나의 객체 하나로 구성된 일반 JSON입니다.

```json
{
  "version": 1,
  "name": "Note",
  "table": "note",
  "fields": [
    { "id": "id", "name": "ID", "type": "string", "key": true },
    { "id": "title", "name": "Title", "type": "string", "required": true },
    { "id": "body", "name": "Body", "type": "text" },
    { "id": "done", "name": "Done", "type": "bool" }
  ]
}
```

## Go 구조체 생성하기

이를 바탕으로 `wails3 edit sync`가 직접 작성할 법한 구조체인 `views/note_gen.go`을 작성하며, 실제로 배포되는 것은 이 구조체입니다.

```go
type Note struct {
	ID    string `data:"id,key"`
	Title string `data:"title"`
	Body  string `data:"body"`
	Done  bool   `data:"done"`
}
```

## 뷰 스캐폴딩하기

`wails3 edit data scaffold`가 일반적인 뷰를 작성했으므로 다른 뷰처럼 수정하면 됩니다. Delphi의 `TDataSource`와 같은 `data-source` 노드가 뷰를 연결합니다. 이 노드 자체는 아무것도 그리지 않습니다.

```json
{ "id": "data", "type": "data-source", "props": { "object": "note", "name": "notes" } }
```

### 데이터 소스가 제공하는 이름

목록과 폼은 데이터 소스가 제공하는 항목을 직접 만든 모델에서 사용할 법한 이름으로 바인딩합니다.

| 이름 | 의미 |
| --- | --- |
| `notes.rows` | 목록의 `rows` |
| `notes.current` | 목록의 `selected`이자 폼에서 편집하는 메모 |
| `notes.current.title` | 해당 객체의 필드 하나 |
| `notes.new` | 새 메모를 시작합니다 |
| `notes.save` | `notes.current`을 저장합니다. 폼의 `submit`이나 버튼의 `click`에 지정합니다 |
| `notes.delete` | `notes.current`을 삭제합니다 |
| `notes.remove` | 이 항목이 사용된 행을 삭제합니다 |

정렬하려면 필드를 쉼표로 구분하여 `"order": "-title"`을 추가하고, 처음 50개 항목에는 `"limit": 50`을 추가합니다. 같은 노드를 사용하는 두 뷰는 행을 공유합니다.

## 실행 중 객체 변경하기

애플리케이션이 실행 중일 때 객체를 변경합니다.

```sh
wails3 edit data add-field note mood
wails3 edit data scaffold note --view home --replace
```

컴파일하지 않아도 1초 안에 실행 중인 창에 필드가 나타나고, 그 뒤에서 `wails3 dev`가 다시 빌드합니다. 빌드가 끝날 때까지 창은 파일에서 만든 타입으로 실행되며, 로그에도 이 사실이 표시됩니다. 각 명령은 실행 중인 애플리케이션에 변경 사항을 표시할 수 있는지와 그 이유를 `rebuild` 및 `why`로 출력합니다. 첫 번째 객체는 애플리케이션에 아직 데이터베이스가 없으므로 빌드가 필요하다고 알립니다.

### 필드 이름 바꾸기

필드 이름을 바꾸려면 다음과 같이 합니다.

```sh
wails3 edit data rename-field note title heading
```

ID는 유지되므로 열과 그 값도 유지되며, 데이터 파일은 이전 이름을 기억합니다.
해당 필드를 사용하는 뷰는 새 이름에 맞게 변경되지만, 필드 이름을 지정하는 부분만 변경됩니다. 입력란 위의 **Title** 같은 컨트롤 레이블은 필요에 맞게 변경할 수 있는 텍스트입니다. 메모뿐 아니라 다른 항목의 목록도 포함하는 뷰는 직접 수정해야 합니다. `{row.title}`만으로는 어느 목록을 뜻하는지 알 수 없으며, 명령에도 이 사실이 표시됩니다.

`wails3 edit sync`는 Go 코드에서 `data.Where`, `data.OrderBy`, `data.Condition` 및 `data.Query`의 필드 이름을 읽습니다. 이전 이름이 남아 있으면 현재 이름을 알리며 빌드를 중단합니다.
쿼리가 어떤 저장소에 연결되는지 확인할 수 있을 때만 확실하게 판단할 수 있습니다. 다른 곳에서 만든 쿼리는 그 이름을 가진 구조체가 하나도 없을 때만 보고됩니다.

### 필드 제거하기

`wails3 edit data remove-field`는 뷰에서 사용하거나 레코드에 값이 저장된 필드의 제거를 거부합니다. `--force`을 사용하면 필드는 구조체에서 제거되지만 해당 열과 값은 데이터베이스에 남습니다. 같은 이름과 타입으로 `add-field`을 실행하면 값까지 모두 복원됩니다.

## 훅 추가하기

노코드로 처리할 수 없는 작업에는 훅을 추가합니다. 훅은 생성된 구조체의 메서드이며, 구조체 옆에 별도의 파일로 직접 작성합니다.

```sh
wails3 edit data hook note BeforeSave
```

```go
func (n *Note) BeforeSave() error {
	n.Mood = "checked by a hook"
	return nil
}
```

훅은 Go 코드이므로 이 경우에는 빌드가 필요합니다. `BeforeSave`는 메모를 변경하거나 오류를 반환해 저장을 중단할 수 있으며, 삭제 작업에는 이에 대응하는 `BeforeDelete`이 있습니다. 파일에서 만든 타입에는 메서드가 없으므로 파일의 변경 사항이 빌드보다 앞서 있는 동안에는 훅이 실행되지 않으며, 로그와 명령 모두 이 사실을 알립니다.

## 노코드에서 완전히 벗어나기

노코드에서 완전히 벗어나려면 같은 이름을 사용하는 모델을 작성합니다. `note_gen.go` 옆에 `Rows` 및 `Current` 속성과 `New`, `Save`, `Delete` 및 `Remove`을 갖는 `Notes` 타입을 두면 이 타입이 데이터 소스를 넘겨받으며 뷰는 변경되지 않습니다. Go로 작성한 액션 하나는 해당 액션만 대체합니다. `pkg/fluidui/view/datasource`의 `datasource.New` 및 `datasource.Bind`를 사용하면 일반 Go 코드에서 `data-source`을 얻을 수 있으며, `fluidui.List` 및 `fluidui.FormOf`은 그 구성 요소를 그대로 받습니다.

## 빌드와 파일이 일치하지 않을 때

데이터 파일에 대응하는 `note_gen.go` 없이 `production` 빌드를 실행하면 뷰에서 사용하는 항목을 정의하는 것이 없으므로 컴파일되지 않습니다. `note_gen.go`가 데이터 파일보다 오래된 빌드는 시작을 거부하고 그 이유를 알립니다. `wails3 build`는 먼저 이를 생성하므로, 이 작업을 수행하지 않은 단독 `go build`에서만 이런 상황이 발생합니다.
동기화는 이름이 같은 객체 두 개, ID가 같은 필드 두 개, 직접 작성한 중복 구조체, 그리고 `remove-field` 없이 데이터 파일에서 제거된 필드를 거부합니다.

Go로 작성한 동일한 앱은 한 파일로 된 [메모 앱 작성하기](/experimental/fluidui/notes-app/)에서 볼 수 있으며, [FluidUI로 Go에서 메모 앱 만들기](/tutorials/05-notes-fluidui/)에서는 단계별로 설명합니다.

다음: [컴포넌트와 테마](/experimental/constructor/components-themes/).
