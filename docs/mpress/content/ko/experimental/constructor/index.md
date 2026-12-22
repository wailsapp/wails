---
title: "Constructor"
description: "FluidUI 툴킷에서 Constructor로 뷰를 시각적으로 배치하고 Go에 연결한 다음 애플리케이션을 빌드하고 패키징합니다."
slug: "experimental/constructor"
sourcePath: "experimental/constructor/index.md"
---

@note{type="caution" title="실험적 기능"}
Constructor는 선택적으로 사용하는 실험적 기능입니다. 먼저 [활성화](/experimental/fluidui/#turn-it-on)하고, 릴리스마다 파일 형식이 변경될 수 있음을 염두에 두십시오.

@end

Constructor는 뷰를 위한 시각적 편집기입니다. 뷰는 일반 JSON 파일로 기술된 화면이며, Go로 작성된 [FluidUI](/experimental/fluidui/) 애플리케이션과 동일한 위젯으로 구성됩니다.
Constructor는 컴퓨터에 설치된 Go, gopls 및 디버거를 사용하므로 macOS, Windows 및 Linux에서 실행됩니다. Constructor로 만든 애플리케이션은 [휴대전화와 태블릿](/experimental/fluidui/mobile/)에서도 실행할 수 있습니다.

시작하기 전에 FluidUI 페이지의 [활성화](/experimental/fluidui/#turn-it-on) 안내를 따르십시오. 이 페이지에서는 [애플리케이션 만들기](/experimental/fluidui/#create-an-application)에서 만든 `hello` 프로젝트가 옆에 준비되어 있다고 가정하며, 해당 페이지의 [명령어](/experimental/constructor/commands/)와 [예상 결과](/experimental/fluidui/what-to-expect/)도 여기에서 똑같이 적용됩니다.

## Constructor 열기

Constructor는 [뷰 파일](/experimental/constructor/views/)에서 설명하는 JSON 파일인 뷰를 위한 시각적 편집기입니다. Go 코드와 동일한 툴킷과 위젯을 사용해 화면을 빠르게 배치할 수 있습니다. Go로 빌드한 UI는 편집하지 않으므로 `hello`에서는 열 수 있는 항목이 없으며, Constructor에도 그렇게 표시됩니다.

### 컴파일에 필요한 항목

Constructor는 Wails 애플리케이션이며, 처음 실행할 때 사용자의 컴퓨터에서 컴파일됩니다. 필요한 항목이 없으면 이를 알려 줍니다.

@tabs{sync-key="platform"}
[macOS]
Xcode Command Line Tools가 필요합니다.

```sh
xcode-select --install
```

[Windows]
추가 항목도 컴파일러도 필요하지 않습니다.

[Linux]
컴파일러는 필요하지 않으며 WebKitGTK가 아닌 GTK 4만 필요합니다.

@end

### Constructor 시작하기

`hello` 밖으로 이동한 다음 Constructor를 시작하십시오.

```sh
cd ..
wails3 constructor
```

대신 `wails3`에서 명령어 목록을 출력한다면, `PATH`에서 이전 버전의 `wails3`이 먼저 검색되는 것입니다. `wails3 version`에서는 어느 버전이 실행되는지 확인할 수 있고, `which -a wails3`(PowerShell에서는 `where.exe wails3`)에서는 모든 복사본을 나열합니다.

### 시작 화면

처음에는 Constructor를 컴파일하므로 약 1분이 걸립니다. 그다음 시작 화면이 열립니다. 처음 시작 화면에는 튜토리얼이 표시되고 그 아래에는 각 창의 모습이 그림으로 표시된 템플릿이 나옵니다. 프로젝트가 생기면 프로젝트가 먼저 표시되고 템플릿은 그 옆에 표시됩니다.

@image{light="/assets/constructor/start-light.webp" dark="/assets/constructor/start-dark.webp" alt="처음 실행한 시작 화면: 환영 메시지, 여섯 개의 튜토리얼, 각 창의 모습이 그림으로 표시된 템플릿" expand}

템플릿은 시작점으로 사용할 **스타터**, **레이아웃**, **예제**의 세 탭으로 구성됩니다.

@image{light="/assets/constructor/start-examples-light.webp" dark="/assets/constructor/start-examples-dark.webp" alt="예제 탭이 열려 있고 각 예제 창의 그림이 표시된 시작 화면" expand}

### 프로젝트 만들기

**설정**을 선택하고 프로젝트 이름을 `prefs`(으)로 지정한 다음 **프로젝트 만들기**를 누르십시오. 확정하기 전에 사용할 경로를 확인하고 모양을 선택할 수 있습니다. 대화 상자에는 선택한 모양이 적용된 템플릿이 그림으로 표시됩니다. 프로젝트는 Git 저장소 및 첫 번째 커밋과 함께 생성되며 즉시 Constructor에서 열립니다.

@image{light="/assets/constructor/new-project-light.webp" dark="/assets/constructor/new-project-dark.webp" alt="새 프로젝트 대화 상자: 이름, 저장할 폴더, 템플릿, 모양 및 Git 저장소 옆에 선택한 모양이 적용된 템플릿 그림이 표시됨" expand}

### 애플리케이션 실행하기

실행하는 데 터미널은 필요하지 않습니다. Constructor 도구 모음에서 **실행**을 누르십시오.

Preferences라는 창이 Constructor 뒤에 열리므로 작업하던 위치를 그대로 유지할 수 있습니다.
**Test**로 전환한 후 **Show app**을 눌러 창을 앞으로 가져오세요. 첫 빌드에는 시간이 조금 더 걸립니다. 튜토리얼의 나머지 단계를 진행하는 동안 애플리케이션을 계속 실행해 두세요. 코드가 컴파일되지 않으면 Console에 오류가 표시되며, 함께 표시되는 버튼을 누르면 Constructor의 Code 작업 공간에서 해당 파일의 오류가 발생한 줄이 열립니다. 애플리케이션은 열린 상태로 유지되며, 오류를 수정하면 다시 빌드됩니다. 창을 닫으면 실행이 종료됩니다.

### 창 위치와 크기

첫 실행 이후 Constructor에서 실행하거나 터미널에서 `wails3 dev`을 실행할 때마다 창은 마지막으로 둔 위치와 크기로 복원됩니다. 다시 빌드해도 동일하며, 창은 이전에 포커스가 있었던 경우에만 포커스를 받습니다. 터미널에서 `wails3 dev`을 처음 실행하면 다른 애플리케이션과 마찬가지로 앞에 열립니다. Project 탭에서 창의 **너비** 또는 **높이**를 변경하면 애플리케이션에 해당 값이 생긴 뒤에는 그 크기가 우선합니다. 저장된 상태에는 사용자가 드래그해 변경한 값만 유지됩니다.

### Constructor에서 할 수 있는 작업

Constructor에서는 다음 작업을 할 수 있습니다.

| Constructor 항목 | 기능 |
| --- | --- |
| **실행** 및 **중지** | 모든 항목을 저장한 다음 라이브 리로드로 애플리케이션을 시작하거나 중지합니다. `wails3 dev`과 같습니다. 다시 빌드해도 애플리케이션이 유지하던 상태는 보존됩니다. [다시 빌드할 때 상태 유지하기](/experimental/fluidui/rebuild-state/)를 참조하십시오. |
| **새로 다시 시작** | 애플리케이션이 실행 중일 때 이를 중지하고 아무 상태도 유지하지 않은 채 다시 시작합니다. |
| **빌드** | `bin/`에 애플리케이션을 만듭니다. `wails3 build`과 같습니다. |
| **패키징** | 다른 사람에게 전달할 결과물을 만들고, 각 결과물에 **열기**와 **위치 표시**를 함께 나열합니다. `wails3 package`과 같습니다. |
| **앱 표시** | 애플리케이션이 실행 중일 때 해당 창을 앞으로 가져옵니다. Windows에서 이를 거부하면 상태에 그 사실이 표시되고 작업 표시줄 버튼이 깜박입니다. |
| **Code** | Go용 작업 공간입니다. 편집기와 함께 `main.go`을 포함하여 프로젝트의 모든 Go 파일에 접근할 수 있는 목록을 제공합니다. |
| **Console** | 실행 중인 애플리케이션의 출력, 로그 및 컴파일 오류를 표시합니다. **빌드된 앱 열기**는 Build 또는 Package로 만든 결과물을 실행하고, **위치 표시**는 파일 관리자에서 해당 결과물을 선택합니다. |
| **Timeline** | 실행 중인 애플리케이션이 수행한 작업과 그 이유를 시간 축에서 보여 줍니다. 이벤트, 액션 및 속성 변경이 표시됩니다. [Timeline으로 디버깅하기](/experimental/constructor/visual-editor/#debug-with-the-timeline)를 참조하십시오. |
| **State** | 실행 중인 애플리케이션의 명명된 속성과 해당 값을 표시합니다. 실행 중에 속성을 변경하려면 새 값을 입력하고 Enter를 누르십시오. [State 패널](/experimental/constructor/visual-editor/#the-state-panel)을 참조하십시오. |
| **미리 보기** | 인터페이스를 편집하는 대신 캔버스에서 사용해 봅니다. Go 코드는 **실행** 후에만 실행됩니다. |
| **배포** | 애플리케이션의 이름, 버전, 식별자와 아이콘, Package가 만드는 결과물, 그리고 Build와 Package를 단계별로 따라가는 **파이프라인**을 표시합니다. 완료된 단계를 클릭하면 생성된 결과물의 위치가 표시되고, 실패한 단계를 클릭하면 Console이 표시됩니다. 손가락으로 오므리거나 Ctrl 키를 누른 채 스크롤하여 확대 또는 축소할 수 있습니다. |
| Inspector의 **Project** 탭 | 모양, 창 제목과 크기, 새 뷰, 구성 요소 및 테마를 관리합니다. 프로젝트 테마를 모양으로 선택한 경우 기본 색상, 배경 및 모서리 반경을 여기에서 편집할 수 있습니다. 변경 내용은 테마 파일에 기록되며 변경하는 즉시 캔버스에 표시됩니다. |
| Library에서 프로젝트 구성 요소를 마우스 오른쪽 버튼으로 클릭 | 구성 요소를 <strong>편집</strong>, <strong>복제…</strong> 또는 <strong>삭제…</strong>합니다. 삭제할 때는 수행할 작업을 먼저 알려 주며, Design에서 실행 취소하면 구성 요소가 복원됩니다. 행의 정보 버튼을 누르면 미리 보기가 표시되고, 여기에서도 편집하고 삭제할 수 있습니다. |
| 캔버스나 Layers에서 컨트롤을 마우스 오른쪽 버튼으로 클릭합니다. | JSON을 직접 수정하지 않고 연결할 수 있습니다. <strong>클릭 시…</strong>에서 액션을 선택하거나 만들고, <strong>텍스트 바인딩…</strong>에서 속성을 선택하거나 만듭니다. 같은 메뉴에는 <strong>코드 편집</strong>, <strong>정의로 이동</strong>, <strong>구성 요소로 만들기…</strong>도 있습니다. 구성 요소로 만들면 컨트롤 대신 새 구성 요소가 배치되고, 컨트롤의 텍스트는 속성이 되며 이벤트와 바인딩은 그대로 연결된 상태로 유지됩니다. 실행 취소하면 컨트롤이 복원되지만 구성 요소는 Library에 남습니다. |
| **코드 편집** | **Code** 작업 공간에서 액션의 Go 코드를 엽니다. 코드는 `views/`에 저장되며, 컴파일 성공 여부도 알려 줍니다. |

프로젝트는 한 번만 실행되므로 Run 또는 `wails3 dev` 중 하나만 사용해야 합니다. `wails3 dev`에서 이미 프로젝트를 실행 중이면 Run이 그 사실을 알리고 중지할지 묻고, 두 번째 `wails3 dev` 실행은 시작되지 않습니다. Constructor를 닫으면 Constructor가 시작한 프로세스도 중지되며, 먼저 확인을 요청합니다.

### 터미널에서 동일한 작업 수행하기

Constructor에서 할 수 있는 모든 작업은 명령줄에서도 할 수 있습니다. 내부적으로 Start 화면에서는 다음 명령을 실행했습니다.

```sh
wails3 init -n prefs -d . -t fluid-views -mod prefs -productname prefs --look borealis
```

원한다면 직접 사용하거나 스크립트에서 사용해도 됩니다. `wails3 init -l`은 템플릿 목록을 표시합니다. `fluid-views`은 Settings, `views-blank`은 Go 속성 하나와 액션 하나가 있는 단일 페이지, `fluid-starter`은 Blank Go입니다. 프로젝트가 들어 있는 폴더에서 `wails3 constructor`을 실행하면 `wails3 edit`처럼 프로젝트가 열립니다. 대신 Start 화면을 열려면 `--start`을 추가하고, 그 화면에서 New Project를 시작할 경로를 지정합니다.

### 예제 프로젝트

Start 화면의 **Examples** 탭에는 완성된 소규모 애플리케이션 여섯 개가 있습니다. 각 애플리케이션에는 샘플 데이터와 살펴볼 내용을 설명하는 README가 포함되어 있습니다. 터미널에서는 다른 템플릿과 마찬가지로 사용할 수 있습니다.

| 템플릿 | 설명 | 보여 주는 기능 |
| --- | --- | --- |
| `demo-notes` | 검색, 편집기 및 Save 기능이 있는 메모 | 목록, 텍스트, 사용자 지정 구성 요소, 디스크에 저장 |
| `demo-tasks` | 3열 작업 보드 | 드래그 앤 드롭, 순서 변경, 폼이 있는 대화 상자, 뷰 내부의 Go 코드 |
| `demo-dashboard` | 실시간 수치를 표시하는 영업 대시보드 | Go에 바인딩된 차트, 속성에 데이터를 공급하는 고루틴, 사용자 지정 요소 |
| `demo-chat` | 번들로 제공되는 조류 안내서를 바탕으로 답하는 채팅 | 내용이 늘어남에 따라 자동으로 따라가는 대화, 스트리밍 텍스트, 모션 |
| `demo-gallery` | 즐겨찾기 기능이 있는 이미지 갤러리 | 이미지, 가상 그리드, 세부 정보 패널, 전체 크기 대화 상자 |
| `demo-settings` | 실시간 스킨, 밝은 테마와 어두운 테마, 강조색을 지원하는 Settings | 유효성 검사가 적용된 폼, 테마 파일, 디스크에 저장 |

### Blank Go와 레이아웃

**Starters** 아래의 **Blank Go**는 [애플리케이션 만들기](/experimental/fluidui/#create-an-application)에서 생성하는 프로젝트입니다. Constructor가 프로젝트를 만든 뒤에도 그릴 뷰가 없으므로 Start 화면에 머물면서 다음에 이동할 위치를 알려 줍니다.

**Layouts** 탭에는 Go로 작성된 프로젝트가 여섯 개 더 있습니다. 각각 반투명 사이드바, 트레이 애플리케이션, 사이드바 위의 내비게이션 바, 세부 정보 옆의 목록, 단계별 설정, 명령 실행기처럼 흔히 쓰이는 애플리케이션 구조가 미리 배치되어 있습니다. 하나를 선택하면 Constructor가 Blank Go와 같은 방식으로 프로젝트를 만듭니다. [레이아웃에서 시작하기](/experimental/fluidui/#start-from-a-layout)에서 각 레이아웃의 설명을 볼 수 있습니다.

## 새로운 기능

업데이트 후 Constructor를 처음 시작하면 변경 사항을 나열한 **FluidUI의 새로운 기능** 창이 열립니다. 각 릴리스 노트 묶음마다 한 번만 표시됩니다. 다시 읽으려면 **Help**, **FluidUI의 새로운 기능**을 차례로 선택합니다.

## 다음 단계

1. [편집기 사용하기](/experimental/constructor/visual-editor/): 네 단계, 애플리케이션 실행 중 뷰 변경, Timeline.
2. [Constructor 창](/experimental/constructor/window/): 모든 패널, 항목이 저장되는 위치, 키보드 단축키.
3. [뷰 파일](/experimental/constructor/views/): 뷰의 개념과 직접 편집하는 방법.
4. [뷰를 Go에 연결하기](/experimental/constructor/go/): 속성, 액션, 폼, 목록과 데이터, Go와 뷰 함께 사용하기.
5. [데이터 파일로 만드는 메모 앱](/experimental/constructor/notes-app/).
6. [사용자 지정 구성 요소와 테마](/experimental/constructor/components-themes/).
7. [AI 에이전트와 작업하기](/experimental/constructor/agents/).
8. [테스트 및 디버깅](/experimental/constructor/test/): Run, Console, 중단점, 단계별 실행.
9. [빌드, 패키징 및 서명](/experimental/constructor/deploy/): 애플리케이션 ID, 각 시스템용 패키지, 서명, Pipeline.
10. [배경, shadcn 가져오기, 모션, 창 및 빌드](/experimental/constructor/more/): 배경, shadcn/ui, 모션, 추가 창, 빌드.
11. [Settings, 튜토리얼 및 Start 화면](/experimental/constructor/settings/).

## 발견한 내용을 알려 주세요

Constructor는 실험 단계이므로 사용 경험을 들려주시기 바랍니다. [GitHub Discussions의 Experiments 카테고리](https://github.com/wailsapp/wails/discussions/categories/experiments)에 게시해 주세요. 시도한 작업, 발생한 결과, 사용 플랫폼을 적어 주세요. 스크린샷도 도움이 됩니다. 특히 이 가이드에서 더 이상 제대로 진행되지 않은 지점과 만들려고 했지만 만들 수 없었던 것이 무엇인지 알려 주세요.
