---
title: "레이아웃"
description: "행과 열, 간격, 크기, 줄 바꿈, 그리드, 스크롤, 좁은 화면을 사용하여 FluidUI 창을 배치합니다."
slug: "experimental/fluidui/layout"
sourcePath: "experimental/fluidui/layout.md"
---

FluidUI의 레이아웃은 CSS와 마찬가지로 flexbox를 사용하지만 스타일시트는 없습니다. 요소를 행과 열에 배치하고, 요소의 메서드를 호출하여 간격과 크기를 설정합니다. 아직 창을 만들지 않았다면 [빠른 시작](/experimental/fluidui/first-app/)부터 살펴보세요.

## 행과 열

`fluidui.FlexRow`은 자식 요소를 왼쪽에서 오른쪽으로 배치하고, `fluidui.FlexColumn`은 위에서 아래로 배치합니다. 둘 다 다른 행과 열을 포함하여 원하는 수만큼 요소를 받을 수 있습니다.

```go
fluidui.FlexColumn(
	fluidui.Text("Delete this file?"),
	fluidui.FlexRow(
		fluidui.Button("Cancel").Variant(fluidui.Outline),
		fluidui.Button("Delete").Variant(fluidui.Destructive),
	).Gap(8),
).Gap(12).Padding(24)
```

가장 바깥쪽 요소는 자체 너비나 높이를 지정하지 않으면 창을 가득 채웁니다.

@image{light="/assets/fluidui/guides/layout-rows-columns-light.webp" dark="/assets/fluidui/guides/layout-rows-columns-dark.webp" alt="왼쪽에는 1, 2, 3 상자를 나란히 배치한 FlexRow가 있고, 오른쪽에는 같은 상자를 위아래로 배치한 FlexColumn이 있음"}

## 간격과 안쪽 여백

`Gap`은 자식 요소 사이의 공간입니다. `Padding`은 요소 테두리 안쪽의 공간이고, `Margin`은 바깥쪽의 공간입니다. 크기는 논리 픽셀 단위이므로 고밀도 화면에서도 동일하게 보입니다.

`Padding`과 `Margin`에는 모든 면에 적용할 값 하나, 위·아래와 왼쪽·오른쪽 순서로 적용할 값 두 개, 또는 위·오른쪽·아래·왼쪽 순서로 적용할 값 네 개를 전달합니다. 그 밖의 개수로 전달한 값은 무시됩니다. `GapXY(row, column)`은 행과 열의 간격을 서로 다르게 지정합니다.

@image{light="/assets/fluidui/guides/layout-gap-padding-light.webp" dark="/assets/fluidui/guides/layout-gap-padding-dark.webp" alt="음영 처리된 컨테이너 안에 상자 세 개가 한 행으로 배치되어 있으며, 상자 둘레의 24픽셀 영역은 Padding(24), 상자 사이의 12픽셀 간격은 Gap(12)으로 표시되어 있음"}

## 메서드 체이닝과 FlexStyle

가이드에서는 메서드를 체이닝합니다. [컴포넌트 페이지](/experimental/fluidui/reference/components/)에서는 대신 `fluidui.FlexStyle`와 함께 `fluidui.NewFlex`을 사용하는 경우가 많습니다. 두 방식의 결과는 같습니다.

```go
fluidui.FlexColumn(title).Gap(12).Padding(24).Align(fluidui.AlignCenter)

fluidui.NewFlex(fluidui.FlexStyle{
	Direction:  fluidui.Column,
	Gap:        12,
	Padding:    fluidui.AllEdges(24),
	AlignItems: fluidui.AlignCenter,
}, title)
```

| 메서드 | `FlexStyle` 필드 |
| --- | --- |
| `FlexRow`, `FlexColumn` | `Direction: fluidui.Row` 또는 `fluidui.Column` |
| `Gap(12)` | `Gap: 12` |
| `Padding(24)` | `Padding: fluidui.AllEdges(24)` |
| `Align(a)` | `AlignItems: a` |
| `AlignSelf(a)` | `AlignSelf: a` |
| `Justify(j)` | `Justify: j` |
| `Wrap()` | `Wrap: fluidui.Wrap` |
| `Grow(1)` | `Grow: 1` |
| `NoShrink()` | `NoShrink: true` |
| `Basis(l)`, `Width(l)`, `Height(l)` | `Basis: l`, `Width: l`, `Height: l` |

비어 있는 `FlexStyle`은 행입니다. `WithFlex(style)`은 요소의 전체 레이아웃 스타일을 교체하므로 생략한 필드는 초기화됩니다. 한 가지만 변경하려면 해당 메서드를 사용하세요.

## 크기 설정

별도로 지정하지 않으면 요소의 크기는 콘텐츠에 필요한 만큼으로 정해집니다. 크기는 `fluidui.Length`입니다.

- `fluidui.Px(280)`은 고정된 논리 픽셀 수입니다.
- `fluidui.Percent(50)`은 부모 크기의 절반입니다. `0.5`이 아니라 `50`을 작성하세요.
- `fluidui.TextPx(32)`은 `Px`과 비슷하지만 시스템의 텍스트 크기에 따라 커집니다. 텍스트를 포함하는 컨트롤의 높이에 사용하세요.

`Width`, `Height`, `MinWidth`, `MaxWidth`, `MinHeight` 또는 `MaxHeight`에 크기 하나를 전달하세요. 다음과 같은 단축 메서드도 있습니다.

| 메서드 | 기능 |
| --- | --- |
| `Size(48, 48)` | 너비와 높이를 픽셀 단위로 설정 |
| `Fluid()` | 너비를 100%로 설정 |
| `Fill()` | 너비와 높이를 100%로 설정 |

@image{light="/assets/fluidui/guides/layout-sizing-light.webp" dark="/assets/fluidui/guides/layout-sizing-dark.webp" alt="같은 컨테이너 안에 막대 네 개가 있으며, 각각 레이블 너비만큼의 막대, 너비가 280픽셀인 막대, 컨테이너 너비의 절반인 막대, Fluid()로 컨테이너를 가득 채운 막대임"}

## 확장과 축소

행이나 열에서 `Grow`은 남은 공간을 나눠 줍니다. `Grow(2)`인 요소는 `Grow(1)`인 요소보다 그 공간을 두 배 더 차지합니다. `Basis`은 공간을 나누기 전에 행이나 열 방향을 따라 요소가 시작하는 크기입니다.

포함된 내용과 관계없이 열의 너비를 같게 하려면 각 열의 시작 크기를 0으로 설정하세요.

```go
fluidui.FlexRow(
	fluidui.Card(fluidui.Text("One")).Grow(1).Basis(fluidui.Px(0)),
	fluidui.Card(fluidui.Text("A much longer second card")).Grow(1).Basis(fluidui.Px(0)),
).Gap(12)
```

공간이 부족하면 요소가 축소됩니다. 요소는 크기가 0이 될 때까지 축소될 수 있으므로, 이를 방지해야 하는 곳에는 `MinWidth` 또는 `MinHeight`을 설정하세요. 요소의 크기를 유지하려면 `NoShrink`을 호출하세요.

```go
fluidui.FlexRow(
	fluidui.Card(fluidui.Text("Fixed")).Width(fluidui.Px(120)).NoShrink(),
	fluidui.Card(fluidui.Text("The rest")).Grow(1),
).Gap(12)
```

@image{light="/assets/fluidui/guides/layout-grow-light.webp" dark="/assets/fluidui/guides/layout-grow-dark.webp" alt="세 개의 행: 0을 기준 크기로 하여 동일하게 늘어나는 두 상자, 한 상자가 다른 상자보다 두 배 빠르게 늘어나 더 넓어지는 두 상자, 그리고 줄어들지 않는 고정 120픽셀 상자와 나머지 공간을 채우도록 늘어나는 상자"}

## 정렬

`Justify`은 자식 요소를 행이나 열의 진행 방향을 따라 배치합니다. `Align`은 그 방향을 가로질러 배치합니다. 둘 다 부모 요소에 설정합니다.

- `Justify`: `JustifyStart`, `JustifyCenter`, `JustifyEnd`, `SpaceBetween`, `SpaceAround` 및 `SpaceEvenly`.
- `Align`: `AlignStretch`, `AlignStart`, `AlignCenter`, `AlignEnd` 및 `AlignBaseline`. 아무것도 설정하지 않으면 자식 요소가 가로 방향으로 늘어납니다.

각 이름은 `fluidui.SpaceBetween`에서처럼 `fluidui` 패키지에 있습니다. `AlignSelf`을 사용하면 자식 요소 하나를 다른 요소와 다르게 정렬할 수 있고, `Center()`은 자식 요소를 양방향으로 가운데 정렬합니다.

@image{light="/assets/fluidui/guides/layout-justify-light.webp" dark="/assets/fluidui/guides/layout-justify-dark.webp" alt="상자 세 개로 이루어진 여섯 개의 행으로, 각 행의 상자는 JustifyStart, JustifyCenter, JustifyEnd, SpaceBetween, SpaceAround, SpaceEvenly에 따라 행 방향으로 배치되어 있음"}

@image{light="/assets/fluidui/guides/layout-align-light.webp" dark="/assets/fluidui/guides/layout-align-dark.webp" alt="높이가 서로 다른 상자 세 개로 이루어진 네 개의 행으로, 상자는 행의 높이를 채우는 AlignStretch와 AlignStart, AlignCenter, AlignEnd에 따라 교차 방향으로 배치되어 있음"}

## 줄 바꿈

`Wrap()`을 사용하면 자식 요소가 한 행에 들어가지 않을 때 다음 줄로 이어서 배치할 수 있습니다. 각 자식 요소에 원하는 너비인 `Basis`을 지정하고, 줄을 채우도록 `Grow(1)`을 지정하세요.

@image{light="/assets/fluidui/guides/layout-wrap-light.webp" dark="/assets/fluidui/guides/layout-wrap-dark.webp" alt="Wrap()을 적용한 한 행의 상자 일곱 개: 첫 줄에 네 개가 들어가고 나머지 세 개는 둘째 줄로 넘어가며, 각 줄의 상자가 줄을 채우도록 늘어남"}

## 그리드

서로 맞춰 정렬되는 행과 열에는 `fluidui.NewGrid`을 사용하세요. 각 열의 너비를 지정하면 자식 요소가 순서대로 셀을 채웁니다.

```go
fluidui.NewGrid(fluidui.GridStyle{
	Columns: []fluidui.GridTrack{fluidui.FixedTrack(120), fluidui.FractionTrack(1)},
},
	fluidui.Text("Name"),
	fluidui.Input().Fluid(),
	fluidui.Text("Email"),
	fluidui.Input().Fluid(),
	fluidui.Button("Save").InGrid(fluidui.GridCell{Column: 1, ColumnSpan: -1}),
).Gap(12)
```

@image{light="/assets/fluidui/guides/layout-grid-light.webp" dark="/assets/fluidui/guides/layout-grid-dark.webp" alt="그리드 예제로 그린 폼: 120픽셀 너비의 열에 있는 Name 및 Email 레이블, 그 옆에서 나머지 공간을 채우는 입력란, 아래에서 두 열에 걸쳐 배치된 Save 버튼"}

`FixedTrack`은 픽셀 단위의 너비이고, `FractionTrack`은 남은 공간에서 차지할 비율이며, `ContentTrack`는 콘텐츠 너비에 맞춥니다. `InGrid`는 자식 하나를 배치합니다. 열 번호는 1부터 시작하며, `ColumnSpan`가 `-1`이면 마지막 열까지 차지합니다.

## 스크롤

창은 자체적으로 스크롤되지 않습니다. 공간에 들어가지 않을 수 있는 콘텐츠를 `fluidui.ScrollArea` 안에 넣으세요.

```go
fluidui.ScrollArea(
	fluidui.FlexColumn(rows...).Gap(8).Fluid(),
).Fill()
```

- 스크롤 영역의 초기 크기는 300×200입니다. `Fill`, `Size` 또는 `Height`으로 크기를 지정하세요.
- 그 안에 행이나 열 하나를 넣고, 나머지 모든 요소를 여기에 연결하세요.
- 콘텐츠의 너비는 요청한 만큼만 정해지므로, 영역을 채우려면 `Fluid()`을 추가하세요.

긴 레코드 목록에는 `fluidui.List`을 사용하세요. 이 요소는 자체적으로 스크롤되며 화면에 보이는 행만 생성합니다. [메모 앱](/experimental/fluidui/notes-app/)을 참고하세요.

## 좁은 창과 휴대전화

같은 레이아웃이 데스크톱과 휴대전화에서 실행되므로 줄 바꿈이 가능하게 만드세요. 이 프로그램은 카드 옆에 사이드바를 배치합니다. 넓은 창에서는 둘이 나란히 표시됩니다. 둘 다 배치할 공간이 없으면 콘텐츠가 사이드바 아래로 이동합니다.

<!-- compile: layout -->
```go
package main

import (
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

// bookCard is one book in the list.
func bookCard(title, author string) fluidui.Element {
	return fluidui.Card(
		fluidui.Text(title).Weight(600),
		fluidui.Text(author).FontSize(12).Muted(),
	).Gap(4).Padding(16).Basis(fluidui.Px(180)).Grow(1)
}

func library() fluidui.Element {
	sidebar := fluidui.FlexColumn(
		fluidui.Text("Library").FontSize(20).Weight(700),
		fluidui.Button("All books").Variant(fluidui.Secondary),
		fluidui.Button("Reading now").Variant(fluidui.Ghost),
		fluidui.Button("Finished").Variant(fluidui.Ghost),
	).Gap(8).Padding(16).Basis(fluidui.Px(200)).Grow(1).
		Background(fluidui.Solid(fluidui.ColorMuted))

	content := fluidui.FlexColumn(
		fluidui.FlexRow(
			fluidui.Text("All books").FontSize(24).Weight(600),
			fluidui.Button("Add book"),
		).Justify(fluidui.SpaceBetween).Align(fluidui.AlignCenter).Gap(12),
		fluidui.FlexRow(
			bookCard("Middlemarch", "George Eliot"),
			bookCard("Kindred", "Octavia E. Butler"),
			bookCard("Stoner", "John Williams"),
			bookCard("Beloved", "Toni Morrison"),
			bookCard("Orlando", "Virginia Woolf"),
		).Wrap().Gap(12),
	).Gap(16).Padding(24).Basis(fluidui.Px(400)).Grow(4)

	return fluidui.ScrollArea(
		fluidui.FlexRow(sidebar, content).Wrap().Fluid().MinHeight(fluidui.Percent(100)),
	).Fill()
}

func main() {
	app := application.New(application.Options{
		Name: "Library",
		Mac:  application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
	})
	app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
		Title: "Library", Width: 900, Height: 560,
		Content: window.Content(library),
	})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
```

- 사이드바는 200픽셀을 요청하고 콘텐츠는 400을 요청합니다. 창 크기가 600보다 작으면 `Wrap`이 둘을 두 줄에 배치합니다. 그러면 `Grow`이 각각을 창 너비만큼 늘립니다.
- 넓은 창에서는 콘텐츠가 사이드바보다 네 배 더 많이 확장됩니다.
- 카드도 같은 방식으로 줄 바꿈되어 한 줄에 세 개, 두 개 또는 한 개씩 배치됩니다.
- `MinHeight(fluidui.Percent(100))`은 페이지 높이가 최소한 창 높이만큼 되도록 합니다.

창 크기를 조절하지 않고 좁은 레이아웃을 확인하려면 이미지를 캡처하세요.

```sh
wails3 shot --width 390 --height 800
```

기기에서 실행하는 방법은 [휴대전화와 태블릿](/experimental/fluidui/mobile/)에서 설명합니다.

다음: [상태와 바인딩](/experimental/fluidui/state/).
