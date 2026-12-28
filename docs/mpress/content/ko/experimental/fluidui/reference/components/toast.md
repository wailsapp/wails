---
title: "토스트"
description: "토스트는 창 모서리에 잠시 나타났다가 자동으로 사라지는 메시지입니다. 창에 NewToaster를 배치한 다음, 코드에서 이 토스터에 토스트를 추가하고 필요에 따라 실행 취소와 같은 작업을 제공할 수 있습니다."
slug: "experimental/fluidui/reference/components/toast"
sourcePath: "experimental/fluidui/reference/components/toast.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/toast-dark.webp?theme=dark" alt="저장 및 실패 버튼이 있는 창과 오른쪽 아래 모서리에 표시된 두 개의 토스트 카드: 실행 취소 및 닫기 버튼이 있는 변경 사항 저장됨 카드와 빨간색 저장할 수 없음 카드" width="554" height="383">
<img src="/assets/fluidui/reference/toast-light.webp?theme=light" alt="저장 및 실패 버튼이 있는 창과 오른쪽 아래 모서리에 표시된 두 개의 토스트 카드: 실행 취소 및 닫기 버튼이 있는 변경 사항 저장됨 카드와 빨간색 저장할 수 없음 카드" width="554" height="383">
</figure>

## 예제

위 그림을 그린 코드입니다. 이 코드는 `Element`을 반환하며, 창 트리에서 이를 받는 곳이라면 어디에나 넣을 수 있습니다.

```go
func toastExample() fluidui.Element {
	var toaster *fluidui.Toaster
	return fluidui.NewFlex(fluidui.FlexStyle{Gap: 8},
		fluidui.NewButton("Save", fluidui.ButtonProps{Variant: fluidui.Outline, OnClick: func() {
			_, _ = toaster.Add(fluidui.ToastOptions{Title: "Changes saved", Description: "Your profile was updated.",
				ActionLabel: "Undo", OnAction: func() {}})
		}}).ID("saved"),
		fluidui.NewButton("Fail", fluidui.ButtonProps{Variant: fluidui.Destructive, OnClick: func() {
			_, _ = toaster.Add(fluidui.ToastOptions{Title: "Could not save", Description: "The server did not answer.", Variant: fluidui.Destructive})
		}}).ID("failed"),
		// Put the toaster last in the window's root, so toasts draw above everything else.
		fluidui.NewToaster(fluidui.ToasterOptions{Position: fluidui.ToastBottomRight}).ID("toaster").Into(&toaster))
}
```

## API

### NewToaster

```go
func NewToaster(options ToasterOptions) Element
```

NewToaster는 창 모서리에 알림을 표시합니다. 토스트가 형제 요소 위에 그려지도록 루트의 맨 마지막에 직접 배치하세요. 이 위치에서는 공간을 차지하지 않습니다. Options.ID는 id로 대체됩니다. Into를 사용하여 해당 \*Toaster에 접근한 다음 Add를 호출하세요.

### ToasterOptions

```go
type ToasterOptions struct {
	ID         string
	Position   ToastPosition
	MaxVisible int
}
```

### Toaster

```go
type Toaster struct {
	// contains filtered or unexported fields
}
```

#### 메서드

```go
func (t *Toaster) Add(options ToastOptions) (string, error)
```

Add는 실제 알림을 대기열에 추가하고 안정적인 ID를 반환합니다. 마우스 포인터가 위에 있거나 키보드 포커스를 받은 동안에는 제한 시간이 일시 중지됩니다. 대기열의 항목은 화면에 표시될 때만 경과 시간이 늘어납니다.

```go
func (t *Toaster) Dismiss(id string) error
```

```go
func (t *Toaster) KeepFootClear(height float64)
```

KeepFootClear는 애플리케이션이 창 아래쪽에 배치한 바를 위해, 아래쪽 모서리의 토스트가 창 하단에서 이 거리만큼 위에 표시되도록 합니다. 0을 지정하면 하단 공간을 다시 사용합니다.

```go
func (t *Toaster) Root() *Widget
```

```go
func (t *Toaster) State() []ToastState
```


### ToastOptions

```go
type ToastOptions struct {
	ID, Title, Description string
	Variant                Variant
	Duration               time.Duration
	Persistent             bool
	ActionLabel            string
	OnAction               func()
	OnDismiss              func()
}
```

### ToastPosition

```go
type ToastPosition string
```

```go
const (
	ToastBottomRight ToastPosition = ""
	ToastBottomLeft  ToastPosition = "bottom-left"
	ToastTopRight    ToastPosition = "top-right"
	ToastTopLeft     ToastPosition = "top-left"
)
```

### UI.AddToaster

```go
func (ui *UI) AddToaster(options ToasterOptions) (*Toaster, error)
```

터미널에서 이 API를 읽으려면 위 이름 중 하나와 함께 `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewToaster`을 실행하세요.
