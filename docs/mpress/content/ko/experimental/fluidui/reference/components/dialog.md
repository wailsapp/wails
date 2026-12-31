---
title: "대화 상자"
description: "대화 상자는 닫힐 때까지 포커스를 유지하며 애플리케이션 위에 표시되는 창입니다. 버튼에서 대화 상자를 Trigger로 지정하면 열리고, Escape 키나 닫기 버튼 또는 대화 상자를 CloseTarget으로 지정한 버튼을 누르면 닫힙니다. StayOpen이 설정되어 있지 않으면 대화 상자 바깥을 눌러도 닫힙니다."
slug: "experimental/fluidui/reference/components/dialog"
sourcePath: "experimental/fluidui/reference/components/dialog.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/dialog-dark.webp?theme=dark" alt="어두워진 창 위에 열린 Edit profile 대화 상자. 설명, 텍스트 입력란, Done 버튼과 이 대화 상자를 연 Open dialog 버튼이 표시되어 있습니다." width="840" height="319">
<img src="/assets/fluidui/reference/dialog-light.webp?theme=light" alt="어두워진 창 위에 열린 Edit profile 대화 상자. 설명, 텍스트 입력란, Done 버튼과 이 대화 상자를 연 Open dialog 버튼이 표시되어 있습니다." width="840" height="319">
</figure>

## 예제

위 그림을 그린 코드입니다. 이 코드는 `Element`을 반환하며, 창의 트리에서 이를 받는 곳이라면 어디에나 넣을 수 있습니다.

```go
func dialogExample() fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, AlignItems: fluidui.AlignStart},
		fluidui.NewButton("Open dialog", fluidui.ButtonProps{Variant: fluidui.Outline, Trigger: "dialog"}).ID("open"),
		fluidui.NewDialog(fluidui.DialogProps{
			Title:       "Edit profile",
			Description: "Make changes to your profile, then choose Done.",
			Options:     fluidui.DialogOptions{ContentID: "dialog-body"},
		},
			fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, Width: fluidui.Px(280)},
				fluidui.NewInput(fluidui.InputProps{Placeholder: "Your name"}).ID("name"),
				fluidui.NewButton("Done", fluidui.ButtonProps{CloseTarget: "dialog"})).ID("dialog-body")).ID("dialog"))
}
```

## API

### NewDialog

```go
func NewDialog(props DialogProps, children ...Element) Element
```

NewDialog는 뷰포트 중앙에 배치됩니다. 일반 자식 요소는 16px 간격의 세로 콘텐츠 스택을 구성합니다. ContentID는 사용자 지정 콘텐츠 컨테이너를 선택하고, FooterID는 지정된 푸터를 해당 스택 외부에 유지합니다. FooterID가 없으면 마지막 자식 요소가 버튼 행일 때 그 행이 푸터가 됩니다. ManualPosition은 제공된 children과 Bounds를 그대로 사용합니다.

대화 상자의 높이는 제목, 콘텐츠, 푸터를 모두 포함하되 창 높이에서 16px 여백을 뺀 값까지 늘어납니다. 이를 초과하면 콘텐츠는 스크롤되고, ID가 ID::scroll인 스크롤 영역이 Options.ContentID가 되며, 제목과 푸터는 제자리에 유지됩니다. 대화 상자에 Height를 설정하면 대신 해당 값이 높이로 사용됩니다.

### DialogProps

```go
type DialogProps struct {
	Title, Description string
	Options            DialogOptions
	Open, HideClose    bool
	OnOpenChange       func(bool)
}
```

### DialogOptions

```go
type DialogOptions struct {
	ContentID      string
	FooterID       string
	ManualPosition bool
	// StayOpen ignores presses outside the dialog. Escape still closes it.
	StayOpen bool
}
```

DialogOptions는 shadcn의 중앙 정렬된 뷰포트 상대 배치를 사용합니다. 기본 너비는 640px 중단점부터 최대 512px로 제한되며, 그보다 작을 때는 좌우에 16px 여백을 둡니다. Height는 헤더, 자식 요소, 선택적 FooterID 플렉스 자식 요소를 포함합니다. ContentID로 직접 연결된 플렉스 또는 스크롤 영역 자식 요소의 이름을 선택적으로 지정할 수 있습니다. 이 요소는 좌우 24px 패딩과 16px 간격을 두고 헤더와 푸터 사이의 공간을 채웁니다. 자체 Height가 없는 스크롤 영역은 포함한 콘텐츠의 높이를 따르며, 대화 상자도 창 높이에서 16px 여백을 뺀 값까지 함께 늘어납니다. 이를 초과하면 스크롤 영역이 스크롤되고 헤더와 푸터는 제자리에 유지됩니다. 대화 상자의 Height, MinHeight, MaxHeight 또는 Bounds 높이를 지정하면 대신 해당 값으로 높이가 설정됩니다. 대화 상자가 열려 있는 동안 콘텐츠 높이가 바뀌면 중심을 기준으로 새 크기까지 부드럽게 전환됩니다. 자식 좌표는 시트 및 경고 대화 상자와 마찬가지로 테두리 안쪽에서 시작합니다. ManualPosition은 제공된 Bounds와 상위 요소 기준 좌표를 그대로 유지합니다.

### UI.OpenOverlay

```go
func (ui *UI) OpenOverlay(id string) error
```

OpenOverlay는 대화 상자 또는 팝오버를 표시하고 OpenChange를 내보내며, 활성화된 첫 번째 자식 요소에 포커스를 둡니다. 닫으면 이전 포커스가 복원됩니다. 대화 상자는 키보드 포커스를 내부에 가둡니다.

터미널에서 이 API를 확인하려면 위 이름 중 하나와 함께 `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewDialog`을 실행하세요.
