---
title: "테스트 및 디버그"
description: "Constructor에서 애플리케이션을 실행하고, Console 출력을 확인하고, 상태를 관찰하며, 중단점과 단계별 실행 및 코드의 값을 사용해 Go 코드를 디버그합니다."
slug: "experimental/constructor/test"
sourcePath: "experimental/constructor/test.md"
---

**Test** 단계에서는 애플리케이션이 실행됩니다. 어느 단계에서든 **Run**을 누르면 Constructor가 저장되지 않은 내용을 저장하고 애플리케이션을 빌드한 다음 별도의 창에서 엽니다. 실행 중에는 저장할 때마다 다시 빌드됩니다.

@image{light="/assets/constructor/test-light.webp" dark="/assets/constructor/test-dark.webp" alt="Test: 실행 중인 애플리케이션의 Timeline. 선택된 Save 클릭과 이로 인해 발생한 작업, 속성 변경 및 컨트롤이 표시되어 있습니다." expand}

## 실행

Run은 프로젝트 폴더에서 `wails3 dev`을 실행합니다. **Console**에는 출력 내용이 표시되며, 헤드라인에는 현재 상태가 "시작 중…", "실행 중" 또는 중지된 이유로 표시됩니다.

- 애플리케이션이 실행되는 동안에는 **Stop**이 Run을 대신합니다.
- **Restart fresh**는 애플리케이션을 중지하고 상태를 지운 뒤 다시 시작합니다.
- Test의 **Show app**은 애플리케이션 창을 앞으로 가져옵니다. Windows에서는 시스템이 창을 뒤에 그대로 두고 대신 작업 표시줄 버튼을 깜박일 수 있습니다.
- 한 번에 하나의 명령만 실행됩니다. Build 또는 Package가 실행되는 동안에는 Run이 흐리게 표시됩니다. 애플리케이션 실행 중에 Build 또는 Package를 누르면 먼저 애플리케이션을 중지할지 묻습니다.
- 터미널에서 `wails3 dev`이 이미 프로젝트를 실행 중이면 Console에 이 사실과 함께 **Stop it and run**이 표시됩니다.

변경한 내용이 컴파일되지 않으면 애플리케이션은 마지막으로 정상 빌드된 버전을 계속 실행합니다. Console에는 "마지막으로 컴파일된 빌드를 실행 중"이라고 표시되며, **Open file**을 사용해 문제가 있는 곳으로 이동할 수 있습니다. Code의 **Problems**에는 문제가 있는 모든 줄이 나열됩니다.

가상 머신에서처럼 애플리케이션이 GPU를 찾지 못하면 실행이 중지되고 Console에 **Use software rendering**이 표시됩니다.

## 실행 결과 확인

Run은 애플리케이션의 동작도 기록합니다. Console 옆의 **Timeline**에는 각 클릭, 작업 및 속성 변경이 시간축에 표시됩니다. 항목을 선택하면 무엇이 이를 발생시켰는지와 해당 코드의 위치를 확인할 수 있습니다. **State** 패널에는 애플리케이션의 이름이 지정된 속성이 나열되며, 실행 중에도 속성을 변경할 수 있습니다. 두 기능에 관한 설명은 [Debug with the Timeline](/experimental/constructor/visual-editor/#debug-with-the-timeline) 및 [The State panel](/experimental/constructor/visual-editor/#the-state-panel)에서 확인할 수 있습니다.

기록은 사용자의 컴퓨터에만 저장되며 프로덕션 빌드에서는 기록할 수 없습니다.

## Go 코드 디버그

**Debug**는 모든 변수를 읽을 수 있도록 최적화 없이 빌드된 애플리케이션을 Go 디버거인 [Delve](https://github.com/go-delve/delve)에서 실행합니다. 처음 사용할 때 Delve가 없으면 Console에 **Install Delve**가 표시되며, 이를 선택하면 `go install github.com/go-delve/delve/cmd/dlv@latest`이 실행됩니다.

특정 위치에서 중지하려면 **Code**에서 파일을 열고 줄 번호를 클릭하거나, 해당 줄에 캐럿을 놓고 F9를 누릅니다. 그런 다음 **Debug** 또는 F5를 누르고 그 위치에 도달할 때까지 애플리케이션을 사용합니다. Constructor가 Code로 이동하여 해당 줄을 표시하고 편집기 아래에 다음 세 패널을 엽니다.

- **Threads & Variables**: 중지된 goroutine, 호출 스택, 지역 변수 및 인수를 표시합니다. 상자에 식을 입력해 평가하거나 Enter를 눌러 조사식에 추가합니다.
- **Goroutines**: 모든 goroutine을 현재 위치에 따라 그룹화하여 표시합니다. **Show the runtime's goroutines**을 선택하면 Go 자체의 goroutine도 추가됩니다.
- **중단점**: 각 중단점이 표시되며, 확인란으로 비활성화하고 **×** 버튼으로 제거할 수 있습니다.
  중단점을 선택하면 조건을 지정하거나("count > 3 같은 조건식이 참일 때만 중단"),
  지정한 횟수만큼 지난 후에만 중단하거나, 메시지를 기록한 뒤 계속 실행하도록 설정할 수 있습니다.

일시 중지된 동안에는 값이 코드 옆에 나타나며, 이름 위에 포인터를 올리면 해당 값이 표시됩니다. **Settings**에서 각 기능을 끌 수 있습니다.

| 키 | 기능 |
| --- | --- |
| F5 | 디버그 또는 일시 중지 상태에서 계속 실행 |
| Shift+F5 | 중지 |
| F6 | 일시 중지 |
| F9 | 캐럿이 있는 줄에 중단점 설정 |
| F10 | 프로시저 단위 실행 |
| F11 | 한 단계씩 코드 실행 |
| Shift+F11 | 현재 함수에서 나가기 |

디버거 도구 모음과 Settings에 있는 **Pause on panics**는 애플리케이션이 종료되기 전 panic 발생 지점에서 중지하므로 원인을 확인할 수 있습니다.

일시 중지된 상태에서 저장하면 상태를 유지하기 위해 애플리케이션이 계속 실행되어야 하므로, 다시 빌드된 애플리케이션이 시작될 때까지 중단점이 비활성화됩니다.

## 창 크기 시험

애플리케이션 창 크기는 Design에서 설정합니다. 창을 선택한 다음 Inspector에서 "Compact desktop · 800 × 600", "Phone · 390 × 844", "Tablet · 820 × 1180" 등의 **Viewport preset**을 선택하거나 너비와 높이를 입력합니다. **Rotate orientation**은 너비와 높이를 서로 바꿉니다. 창 크기의 단위는 논리 픽셀입니다.

다음: [Build, package and sign](/experimental/constructor/deploy/).
