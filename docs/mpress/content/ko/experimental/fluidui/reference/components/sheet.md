---
title: "시트"
description: "시트는 설정과 같은 보조 작업을 위해 창의 한쪽 가장자리에서 슬라이드되어 나타나는 패널이며, 페이지는 그 뒤에 그대로 유지됩니다. 시트는 모달이며 Escape 키, 닫기 버튼 또는 바깥쪽 클릭으로 닫힙니다."
slug: "experimental/fluidui/reference/components/sheet"
sourcePath: "experimental/fluidui/reference/components/sheet.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/sheet-dark.webp?theme=dark" alt="어둡게 표시된 창 위에 설정이라는 제목으로 오른쪽 가장자리에 열린 시트. 설명, 표시 이름 입력란, 켜진 이메일 알림 스위치, 변경 사항 저장 버튼이 있음" width="475" height="475">
<img src="/assets/fluidui/reference/sheet-light.webp?theme=light" alt="어둡게 표시된 창 위에 설정이라는 제목으로 오른쪽 가장자리에 열린 시트. 설명, 표시 이름 입력란, 켜진 이메일 알림 스위치, 변경 사항 저장 버튼이 있음" width="475" height="475">
</figure>

## 예제

위 그림을 그리는 코드입니다. `Element`을 반환하며, 창 트리에서 이를 받는 곳이라면 어디에든 배치할 수 있습니다.

```go
func sheetExample() fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, AlignItems: fluidui.AlignStart},
		fluidui.NewButton("Open settings", fluidui.ButtonProps{Variant: fluidui.Outline, Trigger: "settings"}).ID("open"),
		// The children stack under the title and scroll if they need to; a last
		// row of buttons stays at the foot.
		fluidui.NewSheet(fluidui.SheetProps{
			Title:       "Settings",
			Description: "Change how the app looks and behaves.",
			Options:     fluidui.SheetOptions{Side: fluidui.SheetRight, Extent: 320},
		},
			fluidui.NewInput(fluidui.InputProps{Placeholder: "Display name"}),
			fluidui.NewFlex(fluidui.FlexStyle{Gap: 8, AlignItems: fluidui.AlignCenter},
				fluidui.NewSwitch(fluidui.SwitchProps{Checked: true}).ID("notify"),
				fluidui.NewText("Email notifications", fluidui.TextProps{})),
			fluidui.NewFlex(fluidui.FlexStyle{Gap: 8},
				fluidui.NewButton("Save changes", fluidui.ButtonProps{CloseTarget: "settings"}).ID("save"))).ID("settings"))
}
```

## API

### NewSheet

```go
func NewSheet(props SheetProps, children ...Element) Element
```

NewSheet는 창 가장자리에서 안쪽으로 슬라이드해 나타나는 패널입니다. 일반 자식 요소는 제목과 설명 아래에 16px 간격으로 쌓이며, 사용 가능한 공간보다 높아지면 스크롤됩니다. 마지막 자식 요소가 버튼 행이거나 FooterID로 지정된 자식 요소이면 패널 하단의 푸터가 됩니다. 콘텐츠를 직접 배치하려면 스크롤 영역을 Options.ContentID로 지정하고, 정확한 위치에 배치하려면 자식 요소에 Bounds를 설정하세요.

### SheetProps

```go
type SheetProps struct {
	Title, Description string
	Options            SheetOptions
	Open, HideClose    bool
	OnOpenChange       func(bool)
}
```

### SheetOptions

```go
type SheetOptions struct {
	Side     SheetSide
	Extent   float64
	FooterID string
	// ContentID names a direct ScrollArea child that the sheet gives the room under
	// its header and above its footer. What it holds is laid out across the sheet,
	// and scrolls when it is taller than that room.
	ContentID string
	// StayOpen ignores presses outside the sheet. Escape still closes it.
	StayOpen bool
}
```

SheetOptions는 뷰포트에 고정된 모달 패널을 제어합니다. 기본 Side는 오른쪽입니다. Extent는 선택적 너비(왼쪽/오른쪽) 또는 높이(위쪽/아래쪽)입니다. 값이 0이면 shadcn의 반응형 사이드 너비 또는 가로 시트의 콘텐츠 높이를 사용합니다. FooterID로 직계 FlexKind 자식을 선택적으로 지정할 수 있습니다. 해당 자식의 자식 요소는 8px 간격으로 세로 배치되며, 푸터와 시트 가장자리 사이에는 16px 간격이 유지됩니다. Text와 Content는 제목과 설명을 제공합니다. 사용자 지정 헤더 자식 요소를 사용하려면 생략하십시오. 일반 자식 요소의 좌표는 단일 테두리 안쪽에서 시작합니다.

### SheetSide

```go
type SheetSide string
```

SheetSide는 시트가 연결되는 뷰포트 가장자리입니다.

```go
const (
	SheetRight  SheetSide = "right"
	SheetLeft   SheetSide = "left"
	SheetTop    SheetSide = "top"
	SheetBottom SheetSide = "bottom"
)
```

### UI.OpenOverlay

```go
func (ui *UI) OpenOverlay(id string) error
```

OpenOverlay는 대화 상자 또는 팝오버를 표시하고 OpenChange를 내보낸 다음, 활성화된 첫 번째 자식 요소로 포커스를 이동합니다. 닫으면 이전 포커스가 복원됩니다. 대화 상자는 키보드 포커스를 내부에 가둡니다.

### UI.CloseOverlay

```go
func (ui *UI) CloseOverlay(id string) error
```

CloseOverlay는 아래에 있는 컨트롤을 활성화하지 않고 오버레이와 그 안에 중첩된 모든 오버레이 및 선택 메뉴를 닫습니다.

터미널에서 이 API를 읽으려면 위 이름 중 하나와 함께 `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewSheet`을 실행하십시오.
