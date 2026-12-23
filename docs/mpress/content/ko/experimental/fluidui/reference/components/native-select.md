---
title: "네이티브 선택 메뉴"
description: "네이티브 셀렉트는 단순한 옵션 목록을 받아 플랫폼의 셀렉트처럼 동작하는 드롭다운입니다. 운영 체제가 그리는 메뉴가 아니라, 창의 나머지 부분과 함께 GPU에서 그려지는 메뉴입니다."
slug: "experimental/fluidui/reference/components/native-select"
sourcePath: "experimental/fluidui/reference/components/native-select.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/native-select-dark.webp?theme=dark" alt="언어 선택 자리표시자와 펼침표가 있는 드롭다운 상자, 그 아래에 표시된 언어를 선택하세요 문구" width="420" height="147">
<img src="/assets/fluidui/reference/native-select-light.webp?theme=light" alt="언어 선택 자리표시자와 펼침표가 있는 드롭다운 상자, 그 아래에 표시된 언어를 선택하세요 문구" width="420" height="147">
</figure>

## 예제

위 그림을 그린 코드입니다. 이 코드는 `Element`을 반환하며, 창 트리에서 이를 받는 곳이면 어디에나 배치할 수 있습니다.

```go
func nativeSelectExample() fluidui.Element {
	status := fluidui.NewText("Pick a language", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, Width: fluidui.Px(260)},
		fluidui.NewNativeSelect(fluidui.NativeSelectProps{
			Placeholder: "Choose a language",
			Options: []fluidui.SelectOption{
				{Value: "go", Label: "Go"},
				{Value: "rust", Label: "Rust"},
				{Value: "ts", Label: "TypeScript"},
			},
			OnChange: func(language string) { status.Widget.Text = "Selected: " + language },
		}),
		status)
}
```

## API

### NewNativeSelect

```go
func NewNativeSelect(props NativeSelectProps) Element
```

### NativeSelectProps

```go
type NativeSelectProps struct {
	Options            []SelectOption
	Value, Placeholder string
	Disabled, Invalid  bool
	OnChange           func(string)
}
```

NativeSelectProps는 네이티브 GPU 메뉴를 통해 플랫폼 스타일의 선택 동작을 제공합니다. 운영 체제가 소유하는 팝업이나 HTML select가 아닙니다.

### SelectOption

```go
type SelectOption struct {
	Value, Label string
	// Icons occupies the label row; selection marks, shortcuts and submenu arrows retain their own slots.
	Icons    IconSlots
	Disabled bool
	Kind     MenuItemKind
	Checked  bool
	Group    string
	Variant  Variant
	// Children turn an action into a submenu trigger. Values are unique across
	// the whole menu tree so Click and Change identify a single item.
	Children     []SelectOption
	SubmenuWidth float64
	Shortcut     string
	Inset        bool
}
```

SelectOption은 Go에 전달되는 값과 화면에 표시되는 레이블을 분리합니다.

터미널에서 이 API를 확인하려면 위 이름 중 하나를 사용하여 `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewNativeSelect`을 실행하세요.
