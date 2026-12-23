---
title: "길게 눌러 확인"
description: "길게 눌러 확인 버튼은 파괴적인 동작을 보호합니다. 사용자는 진행 표시가 다 채워질 때까지 포인터나 Enter 또는 Space로 버튼을 누르고 있어야 하며, 일찍 놓으면 취소됩니다."
slug: "experimental/fluidui/reference/components/hold-to-confirm"
sourcePath: "experimental/fluidui/reference/components/hold-to-confirm.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/hold-to-confirm-dark.webp?theme=dark" alt="빨간색 Delete project 버튼과 그 아래의 Press and hold to delete라는 줄" width="263" height="137">
<img src="/assets/fluidui/reference/hold-to-confirm-light.webp?theme=light" alt="빨간색 Delete project 버튼과 그 아래의 Press and hold to delete라는 줄" width="263" height="137">
</figure>

## 예제

위 그림을 그린 코드입니다. 이 코드는 `Element`를 반환하며, 창의 트리에서 요소를 받는 곳이라면 어디에나 넣을 수 있습니다.

```go
func holdToConfirmExample() fluidui.Element {
	status := fluidui.NewText("Press and hold to delete", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, AlignItems: fluidui.AlignStart},
		fluidui.NewHoldToConfirm("Delete project", fluidui.HoldToConfirmProps{
			Variant:   fluidui.Destructive,
			Duration:  1500 * time.Millisecond,
			OnConfirm: func() { status.Widget.Text = "Project deleted" },
			OnCancel:  func() { status.Widget.Text = "Released too soon, nothing deleted" },
		}),
		status)
}
```

## API

### NewHoldToConfirm

```go
func NewHoldToConfirm(text string, props HoldToConfirmProps) Element
```

NewHoldToConfirm은 길게 눌러 확인하는 동작을 갖춘 작은 버튼을 만듭니다. 버튼은 화면에 보이는 텍스트를 접근성 이름으로 유지하고, 포인터, 키보드, 보조 기술로 작동시키는 방법에 대한 안내를 추가합니다.

생성된 상태는 내부용입니다. Element는 한 번만 마운트하고, 컨트롤러 메서드는 UI 고루틴에서 호출하세요. \*HoldToConfirm에 접근하려면 Into를 사용하세요.

### HoldToConfirmProps

```go
type HoldToConfirmProps struct {
	Variant     Variant
	Disabled    bool
	Duration    time.Duration
	Description string
	OnConfirm   func()
	OnCancel    func()
}
```

HoldToConfirmProps는 계속 누르고 있어야만 완료되는, 파괴적이거나 영향이 큰 동작을 구성합니다.

Duration의 기본값은 1.5s입니다. 영이나 음수 값은 기본값을 선택하며, 양수 지속 시간은 지정한 그대로 사용됩니다. OnConfirm은 지속 시간이 지난 뒤 누를 때마다 한 번 실행됩니다. OnCancel은 완료되기 전에 포인터를 놓거나 컨트롤을 벗어나거나, 해당 키를 놓거나, 포커스가 다른 곳으로 옮겨 가거나, 컨트롤이 비활성화, 숨김 또는 로딩 상태가 되면 한 번 실행됩니다.

Description은 접근성 설명을 덮어씁니다. 생성되는 설명은 누르고 있어야 하는 시간과 취소 동작을 모두 설명합니다.

### HoldToConfirm

```go
type HoldToConfirm struct {
	// contains filtered or unexported fields
}
```

HoldToConfirm은 유지되는 동작입니다. Element가 이를 마운트하며, Progress와 Holding은 애플리케이션과 테스트를 위해 실시간 상태를 노출합니다. 포인터와 키보드 입력은 같은 UI.AnimationTime 시계를 공유하므로 둘 다 설정한 지속 시간에 정확히 완료됩니다.

포인터: 컨트롤 안에서 누르고 있으면 되며, 경계를 벗어나거나 일찍 놓으면 취소됩니다. 키보드: 포커스를 두고 Enter 또는 Space를 누르고 있으면 되며, 해당 키를 놓으면 취소됩니다. 포커스를 잃거나, 비활성화되거나, 조상이 숨겨져도 취소됩니다.

시각적 피드백은 누르고 있는 동안 버튼을 왼쪽에서 오른쪽으로 채우고 경과한 백분율을 보여 줍니다. UI.ReducedMotion을 쓰면 채움이 연속으로 움직이지 않고 여덟 단계로 끊겨 움직이지만, 누르고 있어야 하는 시간과 완료 기준은 그대로입니다. 취소된 누름 뒤에는 짧게 "Cancelled" 상태가 나타납니다. 보조 기술로 작동시켜도 이를 건너뛰지 않고 같은 누름 타이머를 시작합니다.

#### Methods

```go
func (h *HoldToConfirm) Holding() bool
```

Holding은 포인터 또는 키보드로 누르고 있는 상태가 현재 진행 중인지 알려 줍니다.

```go
func (h *HoldToConfirm) Progress() float64
```

Progress는 현재 누른 비율을 \[0, 1] 범위로 반환합니다. 동작이 확인되면 하나에 도달하고, 놓거나 취소한 뒤에는 영으로 돌아갑니다.

```go
func (h *HoldToConfirm) Root() *Widget
```

Root는 유지되는 버튼 위젯을 반환합니다.

터미널에서 이 API를 읽으려면 위의 이름 중 하나를 넣어 `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewHoldToConfirm`을 실행하세요.
