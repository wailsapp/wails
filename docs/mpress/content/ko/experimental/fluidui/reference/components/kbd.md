---
title: "키보드 키"
description: "Kbd는 키 캡을 그려 도움말 텍스트와 메뉴에서 단축키를 사용자가 누르는 키 형태로 표시할 수 있게 합니다. 키마다 Kbd 하나를 사용하세요."
slug: "experimental/fluidui/reference/components/kbd"
sourcePath: "experimental/fluidui/reference/components/kbd.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/kbd-dark.webp?theme=dark" alt="각각 키 캡이 뒤따르는 두 줄의 텍스트: Ctrl 키와 S 키를 사용하는 저장, command 키, shift 키, P 키를 사용하는 명령 팔레트" width="308" height="118">
<img src="/assets/fluidui/reference/kbd-light.webp?theme=light" alt="각각 키 캡이 뒤따르는 두 줄의 텍스트: Ctrl 키와 S 키를 사용하는 저장, command 키, shift 키, P 키를 사용하는 명령 팔레트" width="308" height="118">
</figure>

## 예제

위 그림을 그린 코드입니다. 이 코드는 `Element`을 반환하며, 창 트리에서 이를 받는 곳이면 어디에나 넣을 수 있습니다.

```go
func kbdExample() fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12},
		fluidui.NewFlex(fluidui.FlexStyle{Gap: 6, AlignItems: fluidui.AlignCenter},
			fluidui.NewText("Save", fluidui.TextProps{}),
			fluidui.NewKbd("Ctrl"), fluidui.NewKbd("S")).ID("save"),
		fluidui.NewFlex(fluidui.FlexStyle{Gap: 6, AlignItems: fluidui.AlignCenter},
			fluidui.NewText("Command palette", fluidui.TextProps{}),
			fluidui.NewKbd("⌘").ID("cmd"), fluidui.NewKbd("⇧"), fluidui.NewKbd("P")))
}
```

## API

### NewKbd

```go
func NewKbd(text string) Element
```

터미널에서 이 API를 읽으려면 위 이름 중 하나를 사용하여 `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewKbd`을 실행하세요.
