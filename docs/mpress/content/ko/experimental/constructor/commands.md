---
title: "Constructor 명령어"
description: "Constructor용 wails3 명령어와 이 명령어로 편집하는 JSON 뷰입니다."
slug: "experimental/constructor/commands"
sourcePath: "experimental/constructor/commands.md"
---

다음은 Constructor용 명령어와 이 명령어로 편집하는 뷰입니다. 모든 FluidUI 프로젝트에서 사용하는 `wails3 dev` 및 `wails3 build` 같은 명령어는 [명령어 참조](/experimental/fluidui/reference/)에서 확인할 수 있습니다.

## Constructor 열기

| 명령어 | 기능 |
| --- | --- |
| `wails3 constructor [path] [--start]` | 현재 위치의 프로젝트를 열거나, 프로젝트를 만들 수 있는 시작 화면을 엽니다. `--start`을 사용하면 해당 경로가 새 프로젝트의 시작 위치가 됩니다 |
| `wails3 init -n <name> -t fluid-views` | 프로젝트를 만듭니다. 다른 모양을 사용하려면 `--look australis`을 추가하고, 저장소를 제외하려면 `--no-git`을 추가합니다 |
| `wails3 edit` | Constructor를 엽니다. 뷰를 선택하려면 `--view <file>`을 추가합니다 |

## 뷰 및 속성 추가

| 명령어 | 기능 |
| --- | --- |
| `wails3 edit sync` | Go를 변경한 후 바인딩을 다시 생성합니다. `wails3 dev`을 사용하면 이 작업이 자동으로 수행됩니다 |
| `wails3 edit new view\|component\|theme <name>` | 시작 파일을 추가합니다 |
| `wails3 edit add property <model>.<Name> <type>` | 뷰의 Go 코드에 속성을 추가하고 동기화합니다. `<type>`에는 `string`, `bool`, `float64`, `[]string` 또는 `Note`나 `[]Note` 형식의 구조체를 사용할 수 있습니다. 구조체가 없으면 `ID` 및 `Title`과 함께 작성됩니다 |
| `wails3 edit add action [--trigger <text>] [--takes <Struct>] <model>.<Name>` | `func() error` 메서드를 추가하고 동기화합니다. `--trigger`은 해당 메서드의 주석을 완성합니다. `--takes Note`을 사용하면 목록의 각 행이 해당 행을 인수로 호출하는 `func(row Note) error` 메서드가 됩니다 |

## Go 코드 읽기 및 변경

| 명령어 | 기능 |
| --- | --- |
| `wails3 edit code get <model>.<Name>` | 액션의 Go 코드를 `set`에 필요한 해시와 함께 JSON으로 출력합니다 |
| `wails3 edit code set --hash <hash> <model>.<Name>` | stdin에서 읽은 내용으로 액션의 Go 코드를 바꿉니다. `get` 이후 파일이 변경되었다면 작업을 거부합니다 |
| `wails3 edit code get-file <file.go\|model\|model.Name>` | 파싱할 수 없는 파일도 포함하여 Go 파일 전체를 JSON으로 출력합니다 |
| `wails3 edit code set-file --hash <hash> <file.go\|model\|model.Name>` | stdin에서 읽은 내용으로 Go 파일 전체를 바꿉니다. 파싱할 수 없는 텍스트도 기록하며, 결과에 잘못된 부분이 표시됩니다 |
| `wails3 edit code where <model>.<Name>` | 속성 또는 액션이 선언된 위치를 출력합니다 |
| `wails3 edit code uses <name.view.json>` | 뷰 모델의 각 멤버를 제거할 수 있는지 출력하고, 제거할 수 없다면 그 이유도 출력합니다 |
| `wails3 edit remove property [--type <type>] <model>.<Name>` | 프로젝트에서 아무것도 사용하지 않는 속성을 제거하고 동기화합니다. 뷰 또는 Go 코드에서 해당 속성을 사용하거나 속성에 주석이 있으면 이유와 함께 작업을 거부합니다 |
| `wails3 edit remove action <model>.<Name>` | 아직 `add action`에서 작성한 스텁 상태인 액션을 제거하고 동기화합니다. 코드가 들어 있는 액션은 그대로 유지됩니다 |

## 데이터 객체 작업

| 명령어 | 기능 |
| --- | --- |
| `wails3 edit data new [--fields <fields>] <object>` | 데이터 객체와 생성된 구조체를 만듭니다. 필드는 `title!,body:text,done:bool` 형식이며, `!`을 사용하면 필수 필드가 됩니다. 사용할 수 있는 형식은 `string`, `text`, `bool`, `int`, `float64`, `time` 및 `[]string`입니다. 결과는 JSON입니다 |
| `wails3 edit data list\|show` | 객체 목록을 표시하거나 데이터 파일 하나를 출력합니다 |
| `wails3 edit data add-field [--required] <object> <name[:type]>` | 필드를 추가하거나 제거했던 필드를 복원합니다 |
| `wails3 edit data rename-field <object> <field> <name>` | 필드의 ID와 값을 유지하면서 이름을 바꾸고, 해당 필드를 사용하는 뷰도 변경합니다 |
| `wails3 edit data remove-field [--force] <object> <field>` | 필드를 제거합니다. 뷰에서 해당 필드를 사용하거나 레코드에 값이 저장되어 있으면 작업을 거부합니다. 해당 열은 그대로 유지됩니다 |
| `wails3 edit data scaffold [--view <name>] [--replace] <object>` | 목록, 양식, 새로 만들기, 저장 및 삭제 기능이 있는 뷰를 작성합니다 |
| `wails3 edit data hook <object> <BeforeSave\|BeforeDelete>` | 직접 작성한 Go 코드에 훅용 스텁을 추가합니다 |

## 프로젝트 검사 및 미리 보기

| 명령어 | 기능 |
| --- | --- |
| `wails3 edit toolkit` | 프로젝트를 이동한 후 FluidUI와 연결된 프로젝트 링크를 복구합니다 |
| `wails3 edit eject [--view <file>]` | 뷰를 `views/<name>_view.go`에 Go 코드로 작성합니다. 이는 뷰를 작성하는 한 가지 방법입니다 |
| `wails3 edit check --json` | 뷰, 컴포넌트 및 테마의 유효성을 검사합니다 |
| `wails3 edit list --json` | 컴포넌트, 속성 및 테마 토큰 목록을 표시합니다 |
| `wails3 edit shot --out <file>` | 뷰를 PNG로 렌더링합니다. 바인딩된 텍스트에는 속성 이름이 표시됩니다. `--view`, `--dark`, `--width` 및 `--height`은 선택 사항입니다 |

## 테마 가져오기

| 명령어 | 기능 |
| --- | --- |
| `wails3 edit import theme <css> <name>` | shadcn 스타일시트를 변환합니다 |
| `wails3 edit import shadcn <directory>` | 변환 작업 목록을 생성합니다 |
