---
title: "나만의 컴포넌트"
description: "요소를 반환하는 Go 함수를 작성하여 FluidUI 인터페이스의 일부를 재사용합니다."
slug: "experimental/fluidui/components-in-go"
sourcePath: "experimental/fluidui/components-in-go.md"
---

나만의 컴포넌트는 `fluidui.Element`을 반환하는 Go 함수입니다. 등록하거나 생성할 것은 없습니다.

## 요소를 반환하는 함수

```go
// statTile is a caption over a large number.
func statTile(caption string, value fluidui.Ref[string]) fluidui.Element {
	return fluidui.Card(
		fluidui.Text(caption).FontSize(12).Muted(),
		fluidui.Text("").BindText(value).FontSize(28).Weight(700),
	).Gap(4).Padding(16).Grow(1).Basis(fluidui.Px(0))
}
```

매개변수는 사용할 때마다 달라지는 부분입니다. `caption`은 고정 텍스트입니다. `value`은 `fluidui.Ref`이며, `fluidui.Property`도 마찬가지이므로 숫자가 변경되면 그에 따라 바뀝니다. `Grow(1).Basis(fluidui.Px(0))`는 한 행에 있는 타일에 [동일한 너비](/experimental/fluidui/layout/#growing-and-shrinking)를 부여합니다.

이 함수는 일반 요소를 반환하므로 호출자는 `statTile("Visits", visits).Width(fluidui.Px(200))`처럼 계속 메서드를 체이닝할 수 있습니다. 매개변수가 많으면 대신 구조체를 받으세요.

필요할 때마다 함수를 호출하세요. `Element`은 창에 한 번만 배치할 수 있으므로 변수에 보관해 두었다가 두 번 사용하지 마세요.

## 상태

프로퍼티를 어디에서 생성하는지에 따라 누가 이를 공유하는지가 결정됩니다.

- 위의 `value`처럼 **전달받아** 사용하면 호출자가 소유하며 값을 읽고 변경할 수 있습니다. 컴포넌트 외부의 무엇이든 이 값을 사용해야 할 때 이렇게 하세요.
- 함수 **내부에서 생성하면** 호출할 때마다 각자 별도의 프로퍼티를 가지며 다른 곳에서는 접근할 수 없습니다. 컴포넌트 자체에서만 다루는 상태에 사용하세요.

```go
// tally counts presses. Each tally has a count of its own.
func tally(label string) fluidui.Element {
	count := fluidui.NewProperty(0)
	shown := fluidui.Computed(count, func(n int) string {
		return fmt.Sprintf("%s: %d", label, n)
	})
	return fluidui.Button("").BindText(shown).Variant(fluidui.Outline).OnClick(func() {
		count.Set(count.Get() + 1)
	})
}
```

창의 콘텐츠 함수는 한 번만 실행되므로 카운트가 변경되어도 `tally`은 다시 호출되지 않으며 카운트도 초기화되지 않습니다.

## 전체 프로그램

세 번 사용되는 타일 하나와 카운터 두 개입니다.

<!-- compile: components -->
```go
package main

import (
	"fmt"
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

// statTile is a caption over a large number.
func statTile(caption string, value fluidui.Ref[string]) fluidui.Element {
	return fluidui.Card(
		fluidui.Text(caption).FontSize(12).Muted(),
		fluidui.Text("").BindText(value).FontSize(28).Weight(700),
	).Gap(4).Padding(16).Grow(1).Basis(fluidui.Px(0))
}

// tally counts presses. Each tally has a count of its own.
func tally(label string) fluidui.Element {
	count := fluidui.NewProperty(0)
	shown := fluidui.Computed(count, func(n int) string {
		return fmt.Sprintf("%s: %d", label, n)
	})
	return fluidui.Button("").BindText(shown).Variant(fluidui.Outline).OnClick(func() {
		count.Set(count.Get() + 1)
	})
}

func main() {
	visits := fluidui.NewProperty("1,204")
	signups := fluidui.NewProperty("87")
	revenue := fluidui.NewProperty("£3,420")

	dashboard := func() fluidui.Element {
		return fluidui.FlexColumn(
			fluidui.FlexRow(
				statTile("Visits", visits),
				statTile("Sign-ups", signups),
				statTile("Revenue", revenue),
			).Gap(12),
			fluidui.FlexRow(tally("Coffee"), tally("Tea")).Gap(8),
			fluidui.Button("Refresh").OnClick(func() {
				visits.Set("1,311")
				signups.Set("92")
				revenue.Set("£3,610")
			}),
		).Padding(24).Gap(16)
	}

	app := application.New(application.Options{
		Name: "Dashboard",
		Mac:  application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
	})
	app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
		Title: "Dashboard", Width: 600, Height: 280,
		Content: window.Content(dashboard),
	})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
```

## 컴포넌트의 ID

컴포넌트 자체에는 ID가 필요하지 않으므로 원하는 만큼 사용할 수 있습니다. 창은 각 위젯을 배치된 위치로 식별합니다.

코드, AI 에이전트, 테스트 또는 `Trigger`, `CloseTarget`, `For`을 통해 다른 요소가 위젯을 찾아야 할 때만 ID를 지정하세요. ID는 창 안에서 고유하므로 두 번 호출하는 함수 안에 고정 ID를 작성해서는 안 됩니다. ID를 매개변수로 받으세요.

```go
// setting is a switch with a caption. Pressing the caption flips the switch.
func setting(id, label string, on fluidui.Ref[bool]) fluidui.Element {
	return fluidui.FlexRow(
		fluidui.Switch().ID(id).BindChecked(on),
		fluidui.NewLabel(label).For(id),
	).Gap(8).Align(fluidui.AlignCenter)
}
```

컴포넌트 전체에 이름을 지정하려면 함수가 반환하는 값에 `ID`을 호출하세요.

## 나중에 위젯 제어하기

테이블이나 토스터처럼 데이터를 보유하는 일부 위젯에는 컨트롤러가 있습니다. `Into`은 컨트롤러를 변수에 저장하며, 이를 사용하는 항목을 반환할 수 있습니다.

```go
// notices returns a place for toasts, and a function that shows one.
func notices() (fluidui.Element, func()) {
	var toasts *fluidui.Toaster
	element := fluidui.NewToaster(fluidui.ToasterOptions{}).Into(&toasts)
	return element, func() { toasts.Add(fluidui.ToastOptions{Title: "Saved"}) }
}
```

요소를 트리에 넣고 UI 스레드에서 실행되는 `OnClick` 같은 핸들러에서 함수를 호출하세요. 컨트롤러가 없는 위젯에 `Into`을 호출하면 패닉이 발생합니다.

## 직접 그리기

대부분의 컴포넌트는 다른 위젯으로 구성됩니다. 어떤 위젯도 그리지 않는 도형이 필요하면 `fluidui.NewCustom`에 도형을 그리는 함수를 전달하세요.

```go
// meter is a bar filled to share, from 0 to 1.
func meter(share float64) fluidui.Element {
	return fluidui.NewCustom(func(r *fluidui.Renderer, b fluidui.Rect) {
		r.Fill(b, 4, r.Theme.Muted)
		r.Fill(fluidui.Rect{X: b.X, Y: b.Y, W: b.W * share, H: b.H}, 4, r.Theme.Primary)
	}).Height(fluidui.Px(8))
}
```

`b`은 레이아웃이 요소에 할당한 공간이므로 `b.X`과 `b.Y`에서 그리세요. 사용자 정의 요소에는 자체 크기가 없으므로 크기를 지정하세요. `r.Theme`에서 색상을 가져오면 라이트 모드와 다크 모드를 따릅니다. `Renderer`은 공개되어 있지만 [아직 안정적이지 않으므로](/experimental/fluidui/what-to-expect/) 페인팅 코드를 변경해야 할 수 있습니다.

## 고급 확장 지점

다음 세 가지는 위의 방법으로 처리할 수 없는 경우를 위해 공개되어 있습니다. 페인팅을 수행하는 항목은 변경될 수 있는 `Renderer`을 사용합니다.

**사용자 정의 요소.** `fluidui.NewCustomElement`은 `Measure`, `Layout`, `Paint` 메서드를 갖춘 사용자 정의 타입을 받아 자체 크기를 요청할 수 있게 합니다. 포인터 및 키보드 입력을 받고, 시간에 따라 업데이트되며, 제거될 때 알림을 받도록 선택적 인터페이스를 구현할 수도 있습니다. 요소마다 이 타입의 값을 하나씩 만드세요. 포커스를 받는 요소는 `CustomElementOptions`을 통해 스크린 리더용 설명도 제공해야 합니다. `go doc github.com/wailsapp/wails/v3/pkg/fluidui CustomElement`을 참조하세요.

**임베디드 서피스.** `fluidui.NewEmbeddedSurface`은 FluidUI 레이아웃 안에서 다른 렌더러를 호스팅합니다. 페인팅과 포인터, 휠, 키보드 및 텍스트 입력을 처리하는 콜백을 제공하면 FluidUI가 위치, 클리핑 및 포커스를 처리합니다. 콜백은 UI 스레드에서 실행됩니다.

**시스템 웹 뷰.** `fluidui.NewSystemWebView`은 운영체제의 브라우저를 레이아웃에 배치하며, `URL` 또는 `HTML` 중 하나를 표시하지만 둘 다 표시하지는 않습니다. JavaScript는 직접 켜지 않는 한 비활성화되어 있으며 페이지는 서비스나 파일에 전혀 접근할 수 없습니다. 다른 위젯과 별도로 그려지므로 글래스 및 필터 효과가 적용되지 않으며, 회전되거나 반투명하거나 필터가 적용되는 동안에는 숨겨집니다. 아직 휴대전화에서는 표시되지 않습니다.

다음: [창](/experimental/fluidui/windows/).
