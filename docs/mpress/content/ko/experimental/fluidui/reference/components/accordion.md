---
title: "아코디언"
description: "아코디언은 각각 펼치면 콘텐츠가 표시되는 제목을 쌓아 놓은 구성 요소입니다. 한 번에 한 섹션만 또는 여러 섹션을 열 수 있으며, 열린 섹션을 다시 닫을 수도 있습니다."
slug: "experimental/fluidui/reference/components/accordion"
sourcePath: "experimental/fluidui/reference/components/accordion.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/accordion-dark.webp?theme=dark" alt="펼침 표시 화살표가 있는 세 가지 질문 목록입니다. 첫 번째 배송 관련 질문은 열려 있어 답변이 표시되고, 나머지 두 질문은 닫혀 있습니다." width="828" height="298">
<img src="/assets/fluidui/reference/accordion-light.webp?theme=light" alt="펼침 표시 화살표가 있는 세 가지 질문 목록입니다. 첫 번째 배송 관련 질문은 열려 있어 답변이 표시되고, 나머지 두 질문은 닫혀 있습니다." width="828" height="298">
</figure>

## 예제

위 그림을 그리는 코드입니다. 이 코드는 `Element`을 반환하며, 창 트리에서 이를 받는 모든 위치에 배치할 수 있습니다.

```go
func accordionExample() fluidui.Element {
	return fluidui.NewAccordion(fluidui.AccordionProps{
		Collapsible: true,
		Values:      []string{"shipping"},
		Items: []fluidui.AccordionItem{
			{Value: "shipping", Title: "How long does shipping take?", Children: []fluidui.Element{
				fluidui.NewText("Orders leave the warehouse within two working days and arrive in three to five.", fluidui.TextProps{})}},
			{Value: "returns", Title: "Can I return an order?", Children: []fluidui.Element{
				fluidui.NewText("Yes, within 30 days, as long as it is unused.", fluidui.TextProps{})}},
			{Value: "gift", Title: "Do you wrap gifts?", Children: []fluidui.Element{
				fluidui.NewText("We do, for a small fee at checkout.", fluidui.TextProps{})}},
		},
	})
}
```

## API

### NewAccordion

```go
func NewAccordion(props AccordionProps) Element
```

NewAccordion은 각 트리거 아래에 실제 콘텐츠 자식을 구성합니다. 닫힌 콘텐츠는 유지되지만 레이아웃 공간을 차지하지 않습니다.

### AccordionProps

```go
type AccordionProps struct {
	Items                 []AccordionItem
	Values                []string
	Multiple, Collapsible bool
	OnChange              func([]string)
}
```

### AccordionItem

```go
type AccordionItem struct {
	Value, Title, Description string
	Disabled                  bool
	// Icons place Lucide icons beside the title; the disclosure chevron keeps its own slot.
	Icons    IconSlots
	Children []Element
}
```

터미널에서 이 API를 확인하려면 위 이름 중 하나를 사용하여 `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewAccordion`을 실행하세요.
