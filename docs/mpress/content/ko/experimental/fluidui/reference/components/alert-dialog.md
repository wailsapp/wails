---
title: "경고 대화상자"
description: "경고 대화 상자는 되돌릴 수 없는 작업을 확인하도록 사용자에게 요청합니다. 이 대화 상자는 모달 방식으로 동작하고 외부 클릭을 무시하며, CancelID로 취소 버튼을 지정하면 해당 버튼에 포커스를 두어 Enter 키를 실수로 눌러 작업이 확인되지 않도록 합니다."
slug: "experimental/fluidui/reference/components/alert-dialog"
sourcePath: "experimental/fluidui/reference/components/alert-dialog.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/alert-dialog-dark.webp?theme=dark" alt="‘이 프로젝트를 삭제하시겠습니까?’라고 묻는 열린 경고 대화상자. 작업을 실행 취소할 수 없다는 경고와 취소 및 삭제 버튼이 표시되어 있으며, 뒤쪽의 어두워진 창에는 프로젝트 삭제 버튼이 있음" width="840" height="324">
<img src="/assets/fluidui/reference/alert-dialog-light.webp?theme=light" alt="‘이 프로젝트를 삭제하시겠습니까?’라고 묻는 열린 경고 대화상자. 작업을 실행 취소할 수 없다는 경고와 취소 및 삭제 버튼이 표시되어 있으며, 뒤쪽의 어두워진 창에는 프로젝트 삭제 버튼이 있음" width="840" height="324">
</figure>

## 예제

위 그림을 그리는 코드입니다. `Element`을 반환하며, 창 트리에서 이를 받는 곳이면 어디에나 배치할 수 있습니다.

```go
func alertDialogExample() fluidui.Element {
	status := fluidui.NewText("Project kept", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, AlignItems: fluidui.AlignStart},
		fluidui.NewButton("Delete project", fluidui.ButtonProps{Variant: fluidui.Destructive, Trigger: "confirm"}),
		status,
		// Cancel gets the focus first, so Enter never confirms by accident.
		fluidui.NewAlertDialog(fluidui.AlertDialogProps{
			Title:       "Delete this project?",
			Description: "This removes all 14 files and cannot be undone.",
			Options:     fluidui.AlertDialogOptions{CancelID: "cancel", FooterID: "confirm-footer"},
		},
			fluidui.NewFlex(fluidui.FlexStyle{Gap: 8},
				fluidui.NewButton("Cancel", fluidui.ButtonProps{Variant: fluidui.Outline, CloseTarget: "confirm"}).ID("cancel"),
				fluidui.NewButton("Delete", fluidui.ButtonProps{Variant: fluidui.Destructive, CloseTarget: "confirm",
					OnClick: func() { status.Widget.Text = "Project deleted" }})).ID("confirm-footer")).ID("confirm"))
}
```

## API

### NewAlertDialog

```go
func NewAlertDialog(props AlertDialogProps, children ...Element) Element
```

NewAlertDialog는 제목, 설명, 버튼으로 구성된 확인 대화상자입니다. FooterID가 없으면 행이 하나뿐인 경우 해당 행이 푸터가 되며, 마지막 행이 버튼으로 구성된 경우에도 해당 행이 푸터가 됩니다. 행이 지정되지 않은 버튼에는 행이 하나 할당됩니다. AlertDialog를 참조하세요.

### AlertDialogProps

```go
type AlertDialogProps struct {
	Title, Description string
	Options            AlertDialogOptions
	Open               bool
	OnOpenChange       func(bool)
}
```

### AlertDialogOptions

```go
type AlertDialogOptions struct {
	Small    bool
	CancelID string
	FooterID string
}
```

AlertDialogOptions는 확인 모달을 구성합니다. CancelID는 삽입 순서와 관계없이 처음 포커스를 받을 활성화된 하위 요소를 식별합니다. 사용할 수 있는 취소 컨트롤이 없으면 모달 자체가 포커스를 받습니다. 버튼은 CloseTarget을 사용해 모달을 닫을 수 있습니다. 모달 외부에서 포인터를 눌러도 모달은 닫히지 않습니다. FooterID에는 직계 FlexKind 하위 요소의 이름을 선택적으로 지정할 수 있으며, 이 요소의 반응형 배치는 AlertDialogFooter와 같습니다. Small은 shadcn의 간결한 중앙 정렬 320px 변형을 사용합니다.

### UI.OpenOverlay

```go
func (ui *UI) OpenOverlay(id string) error
```

OpenOverlay는 대화상자나 팝오버를 표시하고 OpenChange를 발생시키며, 처음으로 활성화된 하위 요소에 포커스를 둡니다. 닫으면 이전 포커스가 복원됩니다. 대화상자는 키보드 포커스를 내부에 가둡니다.

### UI.CloseOverlay

```go
func (ui *UI) CloseOverlay(id string) error
```

CloseOverlay는 오버레이와 그 안에 중첩된 모든 오버레이 및 선택 컨트롤을 닫으며, 아래에 있는 컨트롤은 활성화하지 않습니다.

터미널에서 이 API를 읽으려면 `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewAlertDialog`을 실행하고 위 이름 중 하나를 지정하세요.
