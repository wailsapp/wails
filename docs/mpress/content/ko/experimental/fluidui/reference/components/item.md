---
title: "항목"
description: "항목은 목록의 한 행으로, 아이콘, 제목, 설명으로 구성됩니다. 설정, 검색 결과 및 각 항목이 무언가의 이름을 나타내는 모든 목록에 사용하세요."
slug: "experimental/fluidui/reference/components/item"
sourcePath: "experimental/fluidui/reference/components/item.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/item-dark.webp?theme=dark" alt="두 개의 목록 행: 아이콘과 윤곽선이 있는 문서, 아이콘과 윤곽선이 없는 릴리스 정보" width="644" height="263">
<img src="/assets/fluidui/reference/item-light.webp?theme=light" alt="두 개의 목록 행: 아이콘과 윤곽선이 있는 문서, 아이콘과 윤곽선이 없는 릴리스 정보" width="644" height="263">
</figure>

## 예제

위 그림을 그린 코드입니다. 이 코드는 `Element`을 반환하며, 창 트리에서 이를 받는 모든 위치에 넣을 수 있습니다.

```go
func itemExample() fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 8, Width: fluidui.Px(420)},
		fluidui.NewItem("Documentation", fluidui.ItemProps{Description: "Guides and the API reference.", Icon: "info", Variant: fluidui.Outline}),
		fluidui.NewItem("Release notes", fluidui.ItemProps{Description: "What changed in version 3.2."}))
}
```

## API

### NewItem

```go
func NewItem(title string, props ItemProps) Element
```

### ItemProps

```go
type ItemProps struct {
	Description, Icon string
	Variant           Variant
}
```

터미널에서 이 API를 읽으려면 위 이름 중 하나를 사용하여 `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewItem`을 실행하세요.
