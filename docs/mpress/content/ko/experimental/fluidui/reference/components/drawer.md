---
title: "드로어"
description: "드로어는 아래쪽 가장자리에서 올라와 여러 크기에 맞춰지는 시트입니다. 사용자는 핸들을 드래그하거나 핸들에서 화살표 키를 사용하여 높이를 늘리거나 줄일 수 있습니다."
slug: "experimental/fluidui/reference/components/drawer"
sourcePath: "experimental/fluidui/reference/components/drawer.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/drawer-dark.webp?theme=dark" alt="어두워진 창 위로 창 하단에 열린 드로어가 있으며, 드래그 핸들, 일일 활동 목표라는 제목, 설명, 슬라이더, 완료 버튼이 있고 핸들 위에는 작은 툴팁이 표시된 모습" width="840" height="380">
<img src="/assets/fluidui/reference/drawer-light.webp?theme=light" alt="어두워진 창 위로 창 하단에 열린 드로어가 있으며, 드래그 핸들, 일일 활동 목표라는 제목, 설명, 슬라이더, 완료 버튼이 있고 핸들 위에는 작은 툴팁이 표시된 모습" width="840" height="380">
</figure>

## 예제

위 그림을 그린 코드입니다. 이 코드는 `Element`을 반환하며, 창의 트리에서 이를 받는 곳이라면 어디든 배치할 수 있습니다.

```go
func drawerExample() fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, AlignItems: fluidui.AlignStart},
		fluidui.NewButton("Set daily goal", fluidui.ButtonProps{Variant: fluidui.Outline, Trigger: "goal"}).ID("open"),
		// A drawer rises from the bottom and snaps to the sizes in SnapPoints; drag its handle or use the arrow keys.
		fluidui.NewDrawer(fluidui.DrawerOptions{
			Title:       "Daily move goal",
			Description: "Set how many calories you want to burn each day.",
			SnapPoints:  []float64{.6, .9},
			Content: []fluidui.Element{
				fluidui.NewSlider(fluidui.SliderProps{Value: 350, Min: 100, Max: 800}),
			},
			Footer: []fluidui.Element{fluidui.NewButton("Done", fluidui.ButtonProps{CloseTarget: "goal"})},
		}).ID("goal"))
}
```

## API

### NewDrawer

```go
func NewDrawer(options DrawerOptions) Element
```

NewDrawer는 여러 크기에 맞춰지며 그립으로 드래그할 수 있는 시트입니다. Options.ID는 id로 대체됩니다. Into를 사용하여 해당 \*Drawer에 접근하세요.

### DrawerOptions

```go
type DrawerOptions struct {
	ID, Parent, Title, Description string
	Side                           SheetSide
	SnapPoints                     []float64
	InitialSnap                    int
	Open                           bool
	Content, Footer                []Element
	AnimationDuration              time.Duration
	OnEvent                        func(Event)
	OnOpenChange                   func(bool)
	OnSnapChange                   func(DrawerSnap)
}
```

DrawerOptions는 키보드로 접근할 수 있는 드래그 핸들, 독립적으로 스크롤되는 Content, 고정된 Footer를 갖춘 모달 Sheet를 구성합니다. Side의 기본값은 bottom입니다. SnapPoints는 뷰포트의 해당 축을 기준으로 (0,1] 범위에서 오름차순으로 지정한 비율입니다. 생략하면 기본 지점은 50%와 85%입니다. InitialSnap은 0부터 시작하는 인덱스입니다. AnimationDuration을 지정하면 UI.Update의 시계를 사용하여 스냅 지점 사이를 부드럽게 전환하며, 0이면 변경 사항을 즉시 적용합니다. 열기와 닫기에는 기존 모달 수명 주기를 사용합니다.

### Drawer

```go
type Drawer struct {
	HandleID, ContentID, BodyID, FooterID string
	// contains filtered or unexported fields
}
```

Drawer는 상태가 유지되는 Sheet 컨트롤러입니다. Root는 일반 버튼의 Trigger 또는 CloseTarget으로 사용할 수 있습니다. 드래그는 HandleID로 제한되므로 콘텐츠를 스크롤하거나 편집할 때 드로어 제스처가 시작되지 않습니다.

### UI.AddDrawer

```go
func (ui *UI) AddDrawer(options DrawerOptions) (*Drawer, error)
```

### UI.OpenOverlay

```go
func (ui *UI) OpenOverlay(id string) error
```

OpenOverlay는 대화 상자 또는 팝오버를 표시하고 OpenChange를 내보내며, 활성화된 첫 번째 자식 요소에 포커스를 둡니다. 닫으면 이전 포커스가 복원됩니다. 대화 상자는 키보드 포커스를 내부에 가둡니다.

터미널에서 이 API를 읽으려면 위 이름 중 하나와 함께 `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewDrawer`을 실행하세요.
