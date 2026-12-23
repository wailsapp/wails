---
title: "Constructor 창"
description: "상단 표시줄, 네 단계와 각 패널, 패널을 도킹하고 숨기는 방법, 모든 키보드 단축키를 보여 주는 Constructor 창 안내도입니다."
slug: "experimental/constructor/window"
sourcePath: "experimental/constructor/window.md"
---

이 페이지는 항목의 위치를 확인하고 싶을 때 다시 찾아볼 수 있는 Constructor 창 안내도입니다. [편집기 사용하기](/experimental/constructor/visual-editor/)에서는 프로젝트를 연 상태로 각 부분을 살펴봅니다.

@image{light="/assets/constructor/design-light.webp" dark="/assets/constructor/design-dark.webp" alt="Design 단계: 왼쪽에는 구성 요소 Library, 가운데에는 뷰와 연결 대상을 표시하는 캔버스, 오른쪽에는 Inspector가 있습니다" expand}

## 상단 표시줄

상단 표시줄은 창의 제목 표시줄이므로 빈 부분을 드래그하면 창을 이동할 수 있습니다.

- **메뉴.** Windows와 Linux에서는 왼쪽 끝의 버튼을 누르면 File, Edit, View, Help가 포함된 애플리케이션 메뉴가 열립니다. macOS에서는 이 메뉴가 시스템 메뉴 막대에 있습니다.
- 가운데에는 **단계**인 Design, Code, Test, Deploy가 있습니다. 각 단계에 표시되는 색상 점은 다음 상태를 나타냅니다.
  - Design: 저장하지 않은 변경 사항이 있습니다.
  - Code: 프로젝트가 컴파일되지 않으면 빨간색, 코드를 저장하지 않았으면 주황색입니다.
  - Test: 애플리케이션이 실행되는 동안 녹색입니다.
  - Deploy: 빌드 또는 패키징이 실행되는 동안 주황색입니다.

  구성 요소가 열려 있는 동안에는 다섯 번째 단계인 **Component**가 표시됩니다. Go 없이 `constructor.json`만으로 이루어진 프로젝트에는 Design 단계만 있습니다.
- 프로젝트에 창이 두 개 이상 있으면 브랜드 옆에 **창 선택기**가 표시됩니다.
- **오른쪽**에는 왼쪽부터 다음 항목이 있습니다.
  - **Run**. 애플리케이션이 실행되는 동안에는 **Stop**으로 바뀝니다.
  - Deploy를 제외하고 아무것도 실행 중이지 않을 때 표시되는 **디버그**.
  - Deploy를 제외하고 애플리케이션이 실행 중일 때 표시되는 **새로 다시 시작**. 애플리케이션을 중지한 다음 상태를 지우고 다시 시작합니다.
  - Test 단계의 **Show app**. 실행 중인 애플리케이션 창을 앞으로 가져옵니다.
  - **Save all**. 저장할 항목이 없으면 흐리게 표시됩니다.
  - **Appearance**: System, Light 또는 Dark.
  - **More**(**⋯**): Project…, Settings…, Start screen…, Reset layout, 튜토리얼, What's new.

각 단계로 이동하면 사용법 힌트가 표시됩니다. 예를 들어 Design 단계에서는 "구성 요소를 창으로 드래그하세요 · 텍스트를 변경하려면 두 번 클릭하세요 · 더 많은 옵션을 보려면 마우스 오른쪽 버튼으로 클릭하세요"가 표시됩니다.

## 단계와 각 패널

| 단계 | 패널 | 용도 |
| --- | --- | --- |
| **Design** | Library, Canvas, Inspector | 뷰를 배치합니다. Library에서 드래그하고, 캔버스에서 선택하고, Inspector에서 변경합니다 |
| **Code** | Files, Editor, Problems | Go 코드를 다룹니다. 디버깅하는 동안 디버거 패널과 Console이 Problems에 추가됩니다 |
| **Test** | Console, Timeline, State | 실행 중인 애플리케이션의 출력, 수행한 작업, 현재 속성을 확인합니다 |
| **Deploy** | Deploy, Pipeline, Console. Targets가 열려 있는 동안에는 마지막 두 패널을 대신합니다 | 애플리케이션의 이름 지정, 빌드, 패키징, 서명을 수행합니다 |
| **Component** | Library, Canvas, Component, Inspector | 구성 요소 하나를 독립적으로 다룹니다 |

### 각 패널의 내용

각 패널에는 다음 내용이 있습니다.

- <strong>Library</strong>: 캔버스로 드래그할 구성 요소가 있으며, 검색 상자와 <strong>New component…</strong>가 있습니다. 드롭다운에서 페이지 트리인 <strong>Layers</strong>로 전환할 수 있습니다.
- <strong>Canvas</strong>: 뷰가 표시되며 실행 취소, 다시 실행, 확대/축소와 실제로 작동할 인터페이스를 시험해 볼 수 있는 <strong>Preview</strong>가 있습니다. <strong>Connections</strong>는 각 컨트롤이 Go의 어떤 대상에 연결되어 있는지 선으로 표시합니다. 컨트롤을 마우스 오른쪽 버튼으로 클릭하면 Cut, Copy, Paste, Duplicate, Move earlier, Move later, Delete, <strong>Make component…</strong>를 사용할 수 있습니다.
- **Inspector**: 선택한 컨트롤의 **Properties**, **Style**, **Motion**과 모양 및 테마를 설정하는 **Project** 탭, **History**가 있습니다.
- **Files**: 프로젝트 파일이 표시됩니다. 파일을 두 번 클릭하면 Editor에서 열립니다. 드롭다운에서 **Project**로 전환할 수 있습니다.
- **Editor**: Go 파일을 탭으로 표시하며 자동 완성과 찾기 기능을 제공합니다.
- **Problems**: 컴파일되지 않는 항목을 각각의 파일 및 줄과 함께 표로 표시합니다. 행을 누르면 해당 위치가 열립니다.
- **Console**: Run, Build, Package의 출력을 표시하며 **Clear**와 **Copy**가 있습니다. 문제가 없는 GTK 및 GLib 경고는 버튼 뒤에 접힌 상태로 숨겨집니다.
- **Timeline** 및 **State**: [테스트 및 디버깅](/experimental/constructor/test/)을 참조하세요.
- **Threads & Variables**, **Goroutines**, **Breakpoints**: 디버거 패널입니다. [테스트 및 디버깅](/experimental/constructor/test/)에서도 설명합니다.
- **Deploy**, **Pipeline**, **Targets**: [빌드, 패키징 및 서명](/experimental/constructor/deploy/)을 참조하세요.

## 패널 배치하기

각 단계는 자체 패널 배치를 유지하며, 프로젝트는 마지막으로 나갔을 때의 단계에서 열립니다.

- 탭을 드래그하여 다른 그룹으로 옮기거나, 그룹 가장자리로 옮겨 그룹을 분할하세요.
- 탭의 **×** 버튼을 누르면 탭이 닫힙니다. 그룹의 탭 목록 버튼인 **탭 다시 열기…** 버튼에는 열려 있는 탭이 나열되며, 닫은 탭을 다시 열 수 있습니다.
- 그룹 메뉴에서는 그룹을 플로팅하거나 최대화할 수 있으며(Ctrl+Shift+Enter, macOS에서는 ⌘⇧Enter), **자동 숨기기**로 설정해 필요할 때까지 스트립으로 접어 둘 수 있습니다. Escape를 누르면 펼쳐진 스트립을 숨기고 최대화된 그룹에서 나갑니다.
- More 메뉴의 **Reset layout**은 현재 단계의 배치를 초기 상태로 되돌립니다.

## Constructor의 데이터 저장 위치

Constructor는 프로젝트에 속하지 않고 사용자에게 속한 데이터를 자체 폴더에 보관합니다. 이 폴더에는 다음 항목이 있습니다.

- `settings.json`에는 설정이 저장됩니다.
- `panels.json`에는 각 단계의 배치가 저장됩니다.
- `recent-projects.json`에는 Start 화면의 목록이 저장됩니다.
- `tour.json`에는 튜토리얼을 얼마나 진행했는지가 저장됩니다.
- `agent-token`에는 코딩 에이전트가 Constructor에 접근할 때 사용하는 키가 저장되며, 이 키는 본인만 읽을 수 있습니다.

### 폴더 위치

@tabs{sync-key="platform"}
[macOS]
`~/Library/Application Support/FluidUI/Constructor`

[Windows]
`%AppData%\FluidUI\Constructor`

[Linux]
`~/.config/FluidUI/Constructor`에 있으며, `$XDG_CONFIG_HOME`을 설정한 경우에는 그 아래에 있습니다.

@end

### 다른 폴더 사용하기

대신 사용할 폴더를 직접 지정하려면 `WAILS_CONSTRUCTOR_STATE`을 설정하세요. 예를 들어 시작 화면을 건드리지 않고 무언가를 시험해 볼 때 유용합니다.

## 키보드 단축키

@tabs{sync-key="platform"}
[macOS]
| 키 | 기능 |
| --- | --- |
| ⌘1, ⌘2, ⌘3, ⌘4 | 디자인, 코드, 테스트, 배포. 컴포넌트가 열려 있는 동안에는 ⌘5이 컴포넌트입니다 |
| ⌘S | 모두 저장 |
| ⌘O | 프로젝트… |
| ⌘, | 설정… |
| ⌘Z, ⌘⇧Z | 실행 취소, 다시 실행. 텍스트 필드에서는 해당 필드 자체의 |
| ⌘C, ⌘X, ⌘V | 캔버스 또는 레이어에서 컴포넌트 복사, 잘라내기 및 붙여넣기 |
| ⌘D | 선택한 컴포넌트 복제 |
| Delete | 선택한 컴포넌트 삭제 |
| ⌥↑, ⌥↓ | 선택한 컴포넌트를 앞이나 뒤로 이동 |
| 화살표 키 | 부모의 방향을 따라 이동: 행에서는 왼쪽과 오른쪽, 열에서는 위와 아래 |
| Space 누르기 | 캔버스 이동 |
| ⌘0, ⌘⇧0 | 화면에 맞게 확대/축소, 실제 크기 |
| ⌘=, ⌘- | 확대, 축소 |
| ⌘F | 열린 파일에서 찾기. ⌘G와 ⌘⇧G는 각각 다음 일치 항목과 이전 일치 항목으로 이동 |
| Control-Space | 에디터에서 자동 완성 요청 |
| F5 | 디버깅하거나 일시 중지된 경우 계속 실행 |
| ⇧F5 | 디버깅 중지 |
| F6 | 일시 중지 |
| F9 | 코드에서 캐럿이 있는 줄에 중단점 설정 |
| F10, F11, ⇧F11 | 프로시저 단위 실행, 한 단계씩 코드 실행, 프로시저 나가기 |
| ⌘⌃F | 전체 화면 |
| Escape | 끌기, 크기 조절, 편집 또는 자동 완성 목록 취소 |

[Windows]
| 키 | 기능 |
| --- | --- |
| Ctrl+1, Ctrl+2, Ctrl+3, Ctrl+4 | 디자인, 코드, 테스트, 배포. 컴포넌트가 열려 있는 동안에는 Ctrl+5이 컴포넌트입니다 |
| Ctrl+S | 모두 저장 |
| Ctrl+O | 프로젝트… |
| Ctrl+, | 설정… |
| Ctrl+Z, Ctrl+Shift+Z 또는 Ctrl+Y | 실행 취소, 다시 실행. 텍스트 필드에서는 해당 필드 자체의 |
| Ctrl+C, Ctrl+X, Ctrl+V | 캔버스 또는 레이어에서 컴포넌트 복사, 잘라내기 및 붙여넣기 |
| Ctrl+D | 선택한 컴포넌트 복제 |
| Delete 또는 Backspace | 선택한 컴포넌트 삭제 |
| Alt+Up, Alt+Down | 선택한 컴포넌트를 앞이나 뒤로 이동 |
| 화살표 키 | 부모의 방향을 따라 이동: 행에서는 왼쪽과 오른쪽, 열에서는 위와 아래 |
| Space 누르기 | 캔버스 이동 |
| Ctrl+0, Ctrl+Shift+0 | 화면에 맞게 확대/축소, 실제 크기 |
| Ctrl+=, Ctrl+- | 확대, 축소 |
| Ctrl+F | 열린 파일에서 찾기. Ctrl+G와 Ctrl+Shift+G는 각각 다음 일치 항목과 이전 일치 항목으로 이동 |
| Ctrl+Space | 에디터에서 자동 완성 요청 |
| F5 | 디버깅하거나 일시 중지된 경우 계속 실행 |
| Shift+F5 | 디버깅 중지 |
| F6 | 일시 중지 |
| F9 | 코드에서 캐럿이 있는 줄에 중단점 설정 |
| F10, F11, Shift+F11 | 프로시저 단위 실행, 한 단계씩 코드 실행, 프로시저 나가기. 일시 중지 상태가 아닐 때 F11은 전체 화면 |
| Ctrl+Q | 종료 |
| Escape | 끌기, 크기 조절, 편집 또는 자동 완성 목록 취소 |

[Linux]
| 키 | 기능 |
| --- | --- |
| Ctrl+1, Ctrl+2, Ctrl+3, Ctrl+4 | 디자인, 코드, 테스트, 배포. 컴포넌트가 열려 있는 동안에는 Ctrl+5이 컴포넌트입니다 |
| Ctrl+S | 모두 저장 |
| Ctrl+O | 프로젝트… |
| Ctrl+, | 설정… |
| Ctrl+Z, Ctrl+Shift+Z 또는 Ctrl+Y | 실행 취소, 다시 실행. 텍스트 필드에서는 해당 필드 자체의 |
| Ctrl+C, Ctrl+X, Ctrl+V | 캔버스 또는 Layers에서 컴포넌트 복사, 잘라내기 및 붙여넣기 |
| Ctrl+D | 선택한 컴포넌트 복제 |
| Delete 또는 Backspace | 선택한 컴포넌트 삭제 |
| Alt+Up, Alt+Down | 선택한 컴포넌트를 앞이나 뒤로 이동 |
| 화살표 키 | 부모의 방향을 따라 이동: 행에서는 왼쪽과 오른쪽으로, 열에서는 위와 아래로 이동 |
| Space 길게 누르기 | 캔버스 이동 |
| Ctrl+0, Ctrl+Shift+0 | 화면에 맞게 확대/축소, 실제 크기 |
| Ctrl+=, Ctrl+- | 확대, 축소 |
| Ctrl+F | 열린 파일에서 찾기. Ctrl+G와 Ctrl+Shift+G로 각각 다음 일치 항목과 이전 일치 항목으로 이동 |
| Ctrl+Space | Editor에서 자동 완성 요청 |
| F5 | 디버깅하거나 일시 중지된 경우 계속 실행 |
| Shift+F5 | 디버깅 중지 |
| F6 | 일시 중지 |
| F9 | Code에서 캐럿이 있는 줄에 중단점 설정 |
| F10, F11, Shift+F11 | 프로시저 단위 실행, 한 단계씩 코드 실행, 프로시저 나가기. 일시 중지 상태가 아닐 때 F11은 전체 화면 전환 |
| Ctrl+Q | 종료 |
| Escape | 끌기, 크기 조절, 편집 또는 자동 완성 목록 취소 |

@end

다음: [테스트 및 디버깅](/experimental/constructor/test/).
