---
title: "Wails v3.2.0: FluidUI와 Constructor"
description: "애플리케이션 전체를 Go로 작성할 수 있는 GPU 렌더링 UI 툴킷 FluidUI와 이를 사용해 만든 비주얼 편집기 Constructor를 소개합니다. 또한 휴대전화 지원과 실험 단계를 벗어난 wails3 mcp, 그리고 136개의 수정 사항을 담았습니다."
authors: ["leaanthony"]
tags: ["wails", "v3", "release", "fluidui", "constructor"]
date: "2026-12-23"
slug: "blog/wails-v3-2-released"
image: "/assets/blog-images/v3-2-share.jpg"
sourcePath: "blog/wails-v3-2-released.md"
---

@video{src="/assets/videos/fluidui-release-av1.mp4, /assets/videos/fluidui-release-h264.mp4" poster="/assets/videos/fluidui-release-poster.webp" title="Wails의 실험적 기능 FluidUI 소개" width="1280" height="720"}

지금 데스크톱 애플리케이션 생태계는 놀라울 정도로 빠르게 변하고 있습니다. 매주 새로운 프레임워크나 UI 프레임워크를 갖춘 새로운 언어가 등장하는 듯합니다. 제가 2018에 Wails를 처음 시작했을 때는 HTML, JS, CSS의 삼박자가 풍부한 데스크톱 UI를 구현하는 데 가장 좋은 선택지였습니다. 오늘날에는 AI의 발전 덕분에 웹 기술 없이도 빠르고 아름다운 UI를 만들 수 있습니다.

Wails는 언제나 최상의 데스크톱 애플리케이션 개발 경험을 제공하는 데 전념해 왔으며, 이번 릴리스에서도 그 약속을 이어갑니다. 오늘 Wails 애플리케이션을 위한 GPU 렌더링 UI 프레임워크 FluidUI를 출시합니다. 100개 이상의 컴포넌트를 제공하면서도 API가 충분히 유연하여 기존 Wails 앱을 FluidUI를 사용하도록 포팅할 수 있습니다. 저희는 `wails3 setup`에 실제로 이를 적용했습니다. Claude에게 FluidUI로 포팅해 달라고 요청했고, 결과는 놀라웠습니다. FluidUI와 함께 FluidUI 기반 앱 개발을 지원하는 IDE인 Constructor도 출시합니다. Constructor는 앱을 만드는 더 나은 방법과 앱 작동 방식에 대한 더 깊은 통찰, 익숙한 개발자 도구를 제공하려는 야심 찬 시도입니다. 실험 단계에 있는 동안에는 다듬어지지 않은 부분이 많겠지만, 저희만큼 여러분도 즐겁게 사용하시기를 바랍니다.

## FluidUI 소개

FluidUI는 Go로 사용자 인터페이스를 구축하는 툴킷입니다. Go 함수로 창을 기술하면 FluidUI가 GPU에서 창을 그립니다. HTML도, JavaScript도, 웹 뷰도 없습니다.

FluidUI는 Wails를 대체하는 것이 아니라 Wails의 일부입니다. FluidUI 창은 Wails 창이므로 메뉴, 대화 상자, 시스템 트레이, 이벤트, 서비스가 모두 지금과 동일하게 작동합니다. 웹 프런트엔드에 만족하신다면 달라지는 것은 없습니다. 애플리케이션 전체를 Go만으로 작성하고 싶었다면 이제 그렇게 할 수 있습니다.

다음은 텍스트 한 줄과 버튼 하나로 이루어진 완전한 애플리케이션입니다.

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

@columns
@column
@image{light="/assets/blog-images/v3-2-hello-light.webp" dark="/assets/blog-images/v3-2-hello-dark.webp" alt="처음 열린 hello 창: 넓은 Greet 버튼 위에 Hello가 표시됨" caption="처음 열었을 때."}
@end
@column
@image{light="/assets/blog-images/v3-2-hello-greeted-light.webp" dark="/assets/blog-images/v3-2-hello-greeted-dark.webp" alt="Greet를 누른 뒤의 hello 창: Greet 버튼 위에 Hello from Go가 표시됨" caption="Greet를 누른 뒤."}
@end
@end

`greeting`은 창이 따르는 값인 `Property`입니다. 버튼을 누르면 속성이 바뀌고 그에 따라 텍스트도 바뀝니다. 이것이 모델의 전부입니다. 상태는 Go에 있고 창은 그 상태를 계속 반영합니다.

### 포함된 기능

- **컴포넌트.** 버튼, 필드, 테이블, 데이터 그리드, 트리, 차트, 대화 상자, 도킹 패널, PDF 뷰어, 동영상, 지도 등 수많은 컴포넌트를 제공하며, 각 컴포넌트마다 [참조 페이지](/experimental/fluidui/reference/)가 있습니다.
- **라이트와 다크, 두 가지 디자인.** Borealis와 Australis가 각각 라이트 및 다크 테마를 제공하며, 원하는 색상을 직접 사용할 수도 있습니다.
- **모션.** 모든 요소에 진입, 퇴장, 전환, 모핑을 적용할 수 있으며, 그 밖의 효과에는 Kage로 작성한 자체 셰이더를 사용할 수 있습니다.
- **상태와 액션.** 속성, 바인딩, 폼, 목록뿐 아니라 진행률 표시와 취소 기능이 있는 장시간 작업을 위한 `Job`, UI 스레드 밖에서 발생하는 오류를 위한 `ReportError`도 제공합니다.
- **모든 데스크톱과 휴대전화.** 동일한 앱이 macOS, Windows, Linux뿐 아니라 iOS와 Android에서도 실행됩니다.
- **에이전트를 위한 설계.** `wails3 shot`은 화면 없이 창을 PNG로 렌더링하며, 개발 중에는 AI 에이전트가 실행 중인 애플리케이션을 살펴보고 직접 사용할 수 있습니다.

@image{light="/assets/fluidui/components-light.webp" dark="/assets/fluidui/components-dark.webp" alt="컴포넌트 갤러리: 위에 검색 상자가 있는 섹션 사이드바와 통계 타일, 차트, 달력, 작업 테이블로 구성된 대시보드" expand}

*`wails3 init -t fluid-components`의 컴포넌트 갤러리입니다. 모든 섹션이 실제로 작동하며, 해당 Go 코드를 바로 복사할 수 있습니다.*

### GPU로 가능해진 것

FluidUI는 모든 픽셀을 직접 그리므로 창이 가만히 있는 직사각형일 필요가 없습니다. 다음은 작은 그라디언트 스튜디오 Forma입니다. Inspector가 별도의 창으로 튀어나왔다가 다시 도킹되며, 이 전환은 셰이더로 그려집니다.

@video{src="/assets/videos/forma-shaders-av1.mp4, /assets/videos/forma-shaders-h264.mp4" poster="/assets/videos/forma-shaders-poster.webp" title="Forma: 별도의 창으로 튀어나왔다가 다시 도킹되는 Inspector를 셰이더로 렌더링" width="1920" height="1202"}

다음 예제는 순전히 기술을 뽐내기 위한 것입니다. 버튼을 누르면 창 전체가 바람에 펄럭이는 깃발로 변합니다. 그 위의 컨트롤은 여전히 작동합니다. 색상을 바꾸면 천의 색상도 함께 바뀝니다.

@video{src="/assets/videos/flag-demo-av1.mp4, /assets/videos/flag-demo-h264.mp4" poster="/assets/videos/flag-demo-poster.webp" title="움직이는 중에도 클릭할 수 있는, 펄럭이는 깃발로 변하는 FluidUI 창" width="1920" height="1202"}

### FluidUI로 만든 애플리케이션

FluidUI는 소규모 도구만을 위한 것이 아닙니다. Firebird는 Windows 또는 Intel Mac용 게임을 Apple silicon으로 포팅하는 도구이며 FluidUI로 제작되었습니다. 라이브러리, 검색, 다운로드, 변환 진행률이 모두 GPU에서 렌더링됩니다.

@video{src="/assets/videos/firebird-demo-av1.mp4, /assets/videos/firebird-demo-h264.mp4" poster="/assets/videos/firebird-demo-poster.webp" title="FluidUI로 제작된 Firebird가 게임을 찾아 다운로드하고 Apple silicon으로 포팅하는 모습" width="1920" height="1268"}

### 레이아웃으로 시작하기

`wails3 init`에는 대부분의 데스크톱 애플리케이션 구조에 맞는 템플릿이 있습니다.

@carousel{label="wails3 init으로 생성한 레이아웃 템플릿"}
@image{light="/assets/blog-images/v3-2-fluid-sidebar-light.webp" dark="/assets/blog-images/v3-2-fluid-sidebar-dark.webp" alt="새 fluid-sidebar 프로젝트: 프로젝트 이름과 Home, Projects, Settings가 표시된 사이드바가 Home 페이지 옆에 배치됨"}

**`fluid-sidebar`.** 선택한 페이지 옆에 여러 페이지로 구성된 사이드바가 표시됩니다.
---
@image{light="/assets/blog-images/v3-2-fluid-tray-light.webp" dark="/assets/blog-images/v3-2-fluid-tray-dark.webp" alt="fluid-tray 패널: 프로젝트 이름, 실행 시간, Running 및 Notifications 스위치, Quit가 표시됨"}

**`fluid-tray`.** 트레이 아이콘으로 여는 작은 패널입니다.
---
@image{light="/assets/blog-images/v3-2-fluid-navbar-light.webp" dark="/assets/blog-images/v3-2-fluid-navbar-dark.webp" alt="새 fluid-navbar 프로젝트: 페이지 사이드바와 세 가지 수치가 표시된 Overview 위에 검색, Help, 아바타가 있는 상단 바가 배치됨"}

**`fluid-navbar`.** 사이드바와 페이지 위쪽을 가로지르는 내비게이션 바입니다.
---
@image{light="/assets/blog-images/v3-2-fluid-list-detail-light.webp" dark="/assets/blog-images/v3-2-fluid-list-detail-dark.webp" alt="새 fluid-list-detail 프로젝트: 왼쪽에는 연락처 목록, 오른쪽에는 선택한 연락처의 세부 정보가 있고 그 사이에 구분선이 있음"}

**`fluid-list-detail`.** 선택한 항목 옆에 목록이 있고, 드래그할 수 있는 구분선으로 나뉩니다.
---
@image{light="/assets/blog-images/v3-2-fluid-wizard-light.webp" dark="/assets/blog-images/v3-2-fluid-wizard-dark.webp" alt="새 fluid-wizard 프로젝트의 첫 단계: 진행률 표시줄, Welcome 페이지, Back 및 Next 버튼과 함께 4단계 중 1단계가 표시됨"}

**`fluid-wizard`.** 진행률 표시줄과 Back 및 Next가 있는 단계별 화면입니다.
---
@image{light="/assets/blog-images/v3-2-fluid-launcher-light.webp" dark="/assets/blog-images/v3-2-fluid-launcher-dark.webp" alt="fluid-launcher 창: 명령 목록 위에 검색 필드가 있고 Ctrl+Shift+Space로 창을 다시 불러올 수 있다는 안내가 표시됨"}

**`fluid-launcher`.** 전역 단축키로 다시 불러오는 명령 실행기입니다.
@end

### 휴대전화에서 실행하기

동일한 앱이 iPhone, iPad, Android에서 실행됩니다. 좁은 화면에서는 갤러리의 사이드바가 선택 메뉴로 바뀌고 각 섹션이 화면 너비를 채웁니다. 코드의 어느 부분도 특정 플랫폼 전용이 아닙니다.

@image{light="/assets/fluidui/mobile-phone-light.webp" dark="/assets/fluidui/mobile-phone-dark.webp" alt="두 대의 Android 휴대전화에서 실행되는 컴포넌트 갤러리: 한쪽에는 통계 타일 대시보드와 프로필 카드가, 다른 쪽에는 차트 섹션이 표시되며, 둘 다 Wails 로고와 섹션 선택 메뉴 아래에 배치됨" expand}

## Constructor 소개

Constructor는 FluidUI용 비주얼 편집기이며, 자체적으로도 FluidUI를 사용해 제작되었습니다. 컴포넌트 라이브러리로 화면을 구성하고 Go 코드에 연결한 다음 실행하여 내부에서 일어나는 일을 확인할 수 있습니다.

애플리케이션의 처음부터 끝까지 함께합니다.

- **디자인.** 컴포넌트를 캔버스로 드래그하고 Inspector에서 속성, 스타일, 모션을 설정합니다. 화면은 프로젝트에서 Go 코드 옆에 저장되는 일반 JSON 뷰 파일입니다.
- **코드.** gopls가 제공하는 자동 완성과 문제 진단을 활용해 뷰의 기반이 되는 Go 코드를 편집합니다.
- **테스트.** 애플리케이션을 실행하고 클릭 한 번이 어떤 액션, 속성 변경, 컨트롤로 이어졌는지 따라가세요. 중단점을 설정하고 마우스 포인터를 올려 변수 값을 확인하세요.
- **배포.** macOS, Windows, Linux뿐 아니라 iOS와 Android용으로 빌드하고 패키징하고 서명하세요.

@carousel{label="Constructor의 단계"}
@image{light="/assets/constructor/design-light.webp" dark="/assets/constructor/design-dark.webp" alt="디자인: 왼쪽에는 컴포넌트 Library, 가운데에는 뷰와 뷰에 연결된 항목이 표시되는 캔버스, 오른쪽에는 Inspector가 있습니다"}

**디자인.** Library, 캔버스, Inspector.
---
@image{light="/assets/constructor/test-light.webp" dark="/assets/constructor/test-dark.webp" alt="테스트: 실행 중인 애플리케이션의 Timeline에서 Save 클릭이 선택되어 있으며, 이 클릭으로 이어진 액션, 속성 변경, 컨트롤이 표시됩니다"}

**테스트.** 실행 중인 애플리케이션의 Timeline.
---
@image{light="/assets/constructor/deploy-light.webp" dark="/assets/constructor/deploy-dark.webp" alt="배포: 왼쪽에는 애플리케이션 ID와 Package가 생성하는 항목이 표시되고 하단에는 Build와 Package가 있으며, 오른쪽에는 뷰에서 컴파일을 거쳐 각 Linux 패키지로 이어지는 Pipeline이 있습니다"}

**배포.** Package가 생성하는 항목과 이를 만드는 파이프라인.
@end

처음 열면 Start 화면에 첫 화면을 만드는 과정부터 다른 사람에게 전달할 수 있도록 패키징하는 과정까지, 각각 2~4분 분량의 짧은 튜토리얼 여섯 개가 있습니다. Constructor는 컴포넌트를 AI 에이전트에 맡길 수도 있습니다. 원하는 것을 설명하면 지켜보는 동안 에이전트가 Constructor에서 이를 빌드합니다.

```sh
wails3 constructor
```

## 사용해 보기

FluidUI와 Constructor는 **실험적 기능**입니다. 릴리스 사이에 API와 파일 형식이 변경될 수 있고 아직 다듬어지지 않은 부분도 있으며, 이러한 사항은 [알려진 제한 사항](/experimental/fluidui/what-to-expect/)에 솔직하게 정리되어 있습니다. 바로 그렇기 때문에 지금 사용해 보시기를 바랍니다.

[Go와 `wails3`](/experimental/fluidui/install/)을 설치한 후 다음을 실행하세요.

```sh
wails3 init -n hello -t fluid-starter
cd hello
wails3 dev
```

전체 갤러리를 받으려면 `fluid-starter`을 `fluid-components`으로 바꾸세요. macOS에서는 Xcode Command Line Tools가 필요합니다. Windows에서는 C 컴파일러를 비롯해 아무것도 더 필요하지 않습니다. 빌드는 웹 프로젝트와 마찬가지로 macOS와 Linux에서 cgo를 사용하며, 프로젝트를 Go 전용 백엔드로 전환하면 컨테이너 없이 어떤 컴퓨터에서든 macOS와 Linux용으로 빌드할 수 있습니다.

그다음에는 다음 문서를 살펴보세요.

- 첫 애플리케이션을 위한 [빠른 시작](/experimental/fluidui/first-app/).
- 실제 애플리케이션을 단계별로 만드는 튜토리얼인 [FluidUI로 Go 메모 앱 만들기](/tutorials/05-notes-fluidui/).
- 비주얼 편집기에 관한 [Constructor](/experimental/constructor/).

## v3.2.0의 다른 변경 사항

- **휴대전화 지원은 더 이상 실험적 기능이 아닙니다.** 이 릴리스부터 iOS와 Android가 지원 플랫폼에 포함됩니다. 이제 iOS 앱은 UIScene 수명 주기를 사용하므로 iOS 27에서 실행되며 [#6636](https://github.com/wailsapp/wails/pull/6636), `viewport-fit=cover`이 있는 페이지는 화면을 가득 채웁니다 [#6738](https://github.com/wailsapp/wails/pull/6738). [모바일 가이드](/guides/mobile/)를 참조하세요.
- **`wails3 mcp`은 더 이상 실험적 기능이 아닙니다.** 이제 FluidUI 도구도 제공합니다. 에이전트가 프로젝트를 만들고, 컴포넌트를 추가하고, 스크린샷을 촬영할 수 있습니다. [LLM 제어](/guides/mcp-service/)를 참조하세요.
- **`wails3 update`은 자동으로 업데이트됩니다.** 실행 중인 CLI를 스스로 교체하며 stable 또는 nightly 중 현재 사용 중인 채널을 유지합니다 [#6702](https://github.com/wailsapp/wails/pull/6702).
- **프런트엔드 호출에서 패닉이 발생해도 더 이상 앱이 비정상 종료되지 않습니다.** 대신 오류를 반환합니다 [#6716](https://github.com/wailsapp/wails/pull/6716).

## 이번 릴리스의 수정 및 개선 사항

v3.1.0 이후 이번 릴리스에는 **136개의 수정 사항, 25개의 새로운 기능, 성능 개선 6건, 보안 강화 변경 2건이 포함되었습니다**. 주요 내용은 다음과 같습니다.

- **Linux.** 메뉴가 있고 클릭 액션은 없는 트레이를 왼쪽 클릭하면 메뉴가 열리며 [#6687](https://github.com/wailsapp/wails/pull/6687), `Menu.Update` 시 트레이 메뉴가 새로 고쳐집니다 [#6314](https://github.com/wailsapp/wails/pull/6314). 이제 세션 버스가 없는 앱도 종료되지 않고 실행되며 [#6281](https://github.com/wailsapp/wails/pull/6281), WebKit 샌드박스가 차단되면 `wails3 doctor`이 이를 감지하고 설명합니다 [#6310](https://github.com/wailsapp/wails/pull/6310). 숨겨진 GTK4 창에 설정한 위치는 창이 표시될 때 적용됩니다 [#6736](https://github.com/wailsapp/wails/pull/6736).
- **Windows.** WebView2에서 Windows 계정으로 로그인할 수 있고 [#6612](https://github.com/wailsapp/wails/pull/6612), `app.SetIcon`이 작동하며 [#6502](https://github.com/wailsapp/wails/pull/6502), 마지막 창이 닫히면 종료 훅이 실행됩니다 [#6507](https://github.com/wailsapp/wails/pull/6507). 컨텍스트 메뉴는 커서 아래에서 열립니다 [#6335](https://github.com/wailsapp/wails/pull/6335).
- **macOS.** `Mac.TranslucentMaterial`으로 반투명 배경의 재질을 선택할 수 있으며 [#6648](https://github.com/wailsapp/wails/pull/6648), 이제 Fn/Globe 키가 입력기에 전달되므로 길게 눌러 받아쓰는 기능이 작동합니다 [#6035](https://github.com/wailsapp/wails/pull/6035).
- **Android.** 바인딩에 사용자의 서비스가 포함되며 [#6642](https://github.com/wailsapp/wails/pull/6642), Go의 사용자 구성 및 데이터 폴더가 작동합니다.
- **종료.** 애플리케이션을 종료하면 모든 창이 제거되며 [#6615](https://github.com/wailsapp/wails/pull/6615), 서버 모드에서는 신호가 서버를 중지할 때 종료 훅이 실행됩니다 [#6379](https://github.com/wailsapp/wails/pull/6379).
- **빌드 자산.** `wails3 update build-assets`은 사용자가 만든 plist 파일 [#6740](https://github.com/wailsapp/wails/pull/6740)과 Windows 매니페스트의 실행 수준을 유지합니다 [#6731](https://github.com/wailsapp/wails/pull/6731).
- **보안.** 리디렉션이 HTTPS를 벗어나면 업데이터가 자격 증명을 제거하며 [#6715](https://github.com/wailsapp/wails/pull/6715), 보안 경고에 대응해 종속성을 업데이트했습니다 [#6684](https://github.com/wailsapp/wails/pull/6684).

모든 변경 사항은 [변경 로그](/changelog/)에서 확인할 수 있습니다.

## 업그레이드

이번 릴리스에는 호환성을 깨는 API 변경이 없지만, 몇 가지 동작은 변경되었습니다.

- **iOS 27에서 실행하려면 iOS 프로젝트에 새로운 빌드 자산이 필요합니다.** `Info.plist`에 scene 항목을 추가하려면 `wails3 update build-assets`을 실행하세요.
- <strong>이제 iOS Simulator 앱은 `bin/<name>-ios.app`</strong>이므로 더 이상 macOS 앱을 덮어쓰지 않습니다. `bin/<name>.app`을 전제로 하는 모든 스크립트를 업데이트하세요.
- <strong>`wails3 generate icons`은 이제 기본적으로 `icon.icns`이 아니라 `build/darwin/icons.icns`</strong>을 작성합니다 [#6180](https://github.com/wailsapp/wails/pull/6180).
- **Linux에서는 클릭 액션이 없는 트레이를 왼쪽 클릭하면 메뉴가 열리며**, Backspace 키가 더 이상 Edit 메뉴의 Delete 항목을 실행하지 않습니다 [#6735](https://github.com/wailsapp/wails/pull/6735).
- **세션 버스가 없으면 단일 인스턴스 앱이 잠금 없이 실행되므로**, 두 인스턴스가 동시에 실행될 수 있습니다 [#6281](https://github.com/wailsapp/wails/pull/6281).
- **이전에는 건너뛰었던 경우에도 이제 종료 훅이 실행됩니다** [#6507](https://github.com/wailsapp/wails/pull/6507), [#6379](https://github.com/wailsapp/wails/pull/6379). 해당 상황에서 사용자의 종료 훅이 안전하게 실행되는지 확인하세요.

## 감사합니다

이번 릴리스에 기여해 주신 모든 분께 진심으로 감사드립니다. Damon Blais, Grant Martin, DangTAnh, Julian Storer, Aloneangel20, Anguel, Caleb Jasik, catinkayak, Cyril Tovena, GeiserX, gilad-ch, HypherionSA, Ivan Mercedes, John Maguire, lethusang, Melon, Stefan, Yuval Meshorer. Damon, 한 릴리스에 풀 리퀘스트 열 건이라니 정말 놀랍습니다. 감사합니다!

FluidUI가 아직 완성되지 않은 상태였을 때 사용해 보고 불편한 점을 알려 주신 초기 테스터 여러분께도 감사드립니다. 그리고 이런 기능을 개발할 시간을 마련해 주시는 후원자 여러분께도 감사드립니다.

## 마지막으로

FluidUI는 지금까지 Wails를 위해 만든 것 중 가장 야심 찬 결과물입니다. 직접 사용해 보고, 무언가를 만들고, 망가뜨려도 보면서 의견을 들려주세요. [Discord](https://discord.gg/JDdSxwjhGf), [GitHub Discussions](https://github.com/wailsapp/wails/discussions) 또는 [subreddit](https://www.reddit.com/r/wails/)에 들러 인사해 주세요.

즐겁게 사용하세요!

&dash;&nbsp;Lea

추신: 여러분이나 여러분의 회사에서 Wails를 유용하게 사용하고 있다면 [프로젝트 후원](https://github.com/sponsors/leaanthony)을 고려해 주세요. 감사합니다!
