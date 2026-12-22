---
title: "FluidUI"
description: "데스크톱과 휴대전화에서 HTML이나 JavaScript 없이 GPU로 그리는 네이티브 사용자 인터페이스용 Go 툴킷입니다."
slug: "experimental/fluidui"
sourcePath: "experimental/fluidui/index.md"
---

@image{light="/assets/fluidui/dashboard-light.webp" dark="/assets/fluidui/dashboard-dark.webp" alt="FluidUI로 그린 어두운 테마의 영업 대시보드: 통계 타일, 꺾은선형 차트, 도넛형 차트, 막대형 차트, 최근 주문 표" expand}

*GPU로 그린 `demo-dashboard` 예제입니다.*

@note{type="caution" title="실험적 기능"}
FluidUI는 선택적으로 활성화하는 실험적 기능입니다. [활성화](#heading)하기 전까지는 꺼져 있으며, 릴리스 간에 API와 파일 형식이 변경될 수 있습니다.

@end

FluidUI는 Go로 사용자 인터페이스를 구축하는 툴킷입니다. Go 함수로 창을 정의하면 FluidUI가 GPU에서 창을 그립니다. HTML도, JavaScript도, 웹 뷰도 사용하지 않습니다.

FluidUI는 Wails v3의 일부입니다. FluidUI 창은 Wails 창이므로 메뉴, 대화 상자, 시스템 트레이, 이벤트 및 서비스가 다른 Wails 애플리케이션과 동일하게 작동합니다. 애플리케이션 전체를 Go로 작성하려는 경우 사용하세요.

## 작은 프로그램

다음은 텍스트 한 줄과 버튼 하나가 있는 창으로 구성된 완전한 애플리케이션입니다.

```go
package main

import (
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

func main() {
	greeting := fluidui.NewProperty("Hello")
	content := func() fluidui.Element {
		return fluidui.FlexColumn(
			fluidui.Text("").BindText(greeting).FontSize(24),
			fluidui.Button("Greet").Do(func() error {
				greeting.Set("Hello from Go")
				return nil
			}),
		).Padding(24).Gap(12)
	}

	app := application.New(application.Options{
		Name: "hello",
		Mac:  application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
	})
	app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
		Title: "hello", Width: 420, Height: 220,
		Content: window.Content(content),
	})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
```

`greeting`은 창이 따르는 값인 `Property`입니다. 버튼을 누르면 속성이 변경되고 그에 따라 텍스트도 변경됩니다.

## 제공되는 기능

- **컴포넌트:** 버튼, 필드, 표, 목록, 차트, 대화 상자 등 다양한 컴포넌트를 제공합니다. [컴포넌트 갤러리](/experimental/fluidui/components/)를 참조하세요.
- **테마:** 각각 밝은 모드와 어두운 모드를 지원하는 두 가지 디자인과 사용자 지정 색상을 제공합니다.
- **모션:** 모든 요소에 등장, 퇴장, 전환 및 모핑 효과를 적용할 수 있습니다.
- **Constructor:** 뷰 파일로 작성된 화면을 위한 선택적 [비주얼 편집기](/experimental/constructor/)입니다.
- **에이전트:** AI 에이전트가 애플리케이션의 스크린샷을 찍고 개발 중에 애플리케이션을 사용할 수 있습니다.

FluidUI는 macOS, Windows, Linux뿐 아니라 데스크톱 지원보다 [더 최근에 추가된](/experimental/fluidui/mobile/) iOS와 Android에서도 실행됩니다.

## 활성화하기

Go와 [설치](/experimental/fluidui/install/) `wails3`을 설치하세요. FluidUI 템플릿으로 프로젝트를 만들면 해당 프로젝트에서 FluidUI가 활성화되므로 별도로 설정할 항목은 없습니다. 환경 변수에 대해서는 [FluidUI 활성화하기](/experimental/fluidui/install/#turn-fluidui-on)를 참조하세요.

## 애플리케이션 만들기

```sh
wails3 init -n hello -t fluid-starter
cd hello
wails3 dev
```

처음 실행할 때는 Go 모듈을 확인하고 툴킷을 컴파일하므로 1~2분 정도 걸립니다. 그런 다음 창이 열리고 사용자가 누구인지 묻습니다. 이름을 입력하고 **인사하기**를 누르세요.

@image{light="/assets/fluidui/starter-light.webp" dark="/assets/fluidui/starter-dark.webp" alt="사용자가 누구인지 묻는 제목, 이름 필드, 인사하기 버튼으로 구성된 시작 애플리케이션" expand}

프로젝트에는 다음 파일이 있습니다.

| 파일 | 설명 |
| --- | --- |
| `main.go` | 전체 애플리케이션 |
| `AGENTS.md` | 프로젝트에서 작업하는 AI 에이전트를 위한 지침 |
| `wails.yaml`, `build/` | 빌드 및 패키징 방법과 사용하는 이미지 |

Git 저장소와 첫 번째 커밋도 생성됩니다. 이를 제외하려면 `--no-git`을 추가하고, 다른 디자인으로 시작하려면 `--look australis`을 추가하세요.

### 레이아웃에서 시작하기

사이드바, 트레이 패널, 마법사 및 기타 일반적인 형태를 갖춘 템플릿도 있습니다. [레이아웃에서 시작하기](/experimental/fluidui/reference/#start-from-a-layout)를 참조하세요.

## 시작할 위치

다음 문서를 순서대로 읽으세요.

**시작하기**

1. [설치](/experimental/fluidui/install/)
2. [빠른 시작](/experimental/fluidui/first-app/)
3. [튜토리얼: 메모 앱](/tutorials/05-notes-fluidui/)
4. [FluidUI의 작동 방식](/experimental/fluidui/how-it-works/)

**인터페이스 구축하기**

- [레이아웃](/experimental/fluidui/layout/)
- [상태와 바인딩](/experimental/fluidui/state/)
- [이벤트와 액션](/experimental/fluidui/events/)
- [목록, 양식 및 데이터](/experimental/fluidui/notes-app/)
- [화면과 탐색](/experimental/fluidui/screens/)
- [사용자 지정 컴포넌트](/experimental/fluidui/components-in-go/)
- [창](/experimental/fluidui/windows/)

**디자인과 사용감**

- [테마와 스킨](/experimental/fluidui/themes/)
- [배경](/experimental/fluidui/backgrounds/)
- [모션](/experimental/fluidui/motion/)

**테스트 및 배포**

- [스크린샷과 AI 에이전트](/experimental/fluidui/agents/)
- [튜토리얼: AI 에이전트로 구축하기](/experimental/fluidui/agent-tutorial/)
- [빌드 및 패키징](/experimental/fluidui/build/)
- [휴대전화와 태블릿](/experimental/fluidui/mobile/)

**참조**

- [컴포넌트 갤러리](/experimental/fluidui/components/)
- [컴포넌트](/experimental/fluidui/reference/components/)
- [명령어](/experimental/fluidui/reference/)
- [재빌드 후에도 상태 유지하기](/experimental/fluidui/rebuild-state/)
- [알려진 제한 사항](/experimental/fluidui/what-to-expect/)

## 발견한 내용을 알려주세요

FluidUI는 실험적 기능이므로 사용 경험을 듣고 싶습니다. [GitHub Discussions의 Experiments 카테고리](https://github.com/wailsapp/wails/discussions/categories/experiments)에 게시해 주세요. 무엇을 시도했고 어떤 일이 일어났는지, 어떤 플랫폼을 사용했는지 알려주세요. 스크린샷도 도움이 됩니다. 특히 이 문서의 어느 부분부터 제대로 작동하지 않았는지, 무엇을 만들려고 했지만 만들 수 없었는지 알려주시기 바랍니다.

다음: [설치](/experimental/fluidui/install/).
