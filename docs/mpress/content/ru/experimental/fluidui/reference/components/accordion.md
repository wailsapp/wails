---
title: "Аккордеон"
description: "Аккордеон — это набор заголовков, каждый из которых раскрывается и показывает своё содержимое. Можно открыть один или несколько разделов, а затем снова закрыть открытый раздел."
slug: "experimental/fluidui/reference/components/accordion"
sourcePath: "experimental/fluidui/reference/components/accordion.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/accordion-dark.webp?theme=dark" alt="Список из трёх вопросов со стрелками раскрытия; первый вопрос, о доставке, раскрыт и показывает ответ, а два остальных закрыты" width="828" height="298">
<img src="/assets/fluidui/reference/accordion-light.webp?theme=light" alt="Список из трёх вопросов со стрелками раскрытия; первый вопрос, о доставке, раскрыт и показывает ответ, а два остальных закрыты" width="828" height="298">
</figure>

## Пример

Это код, с помощью которого создано изображение выше. Он возвращает `Element`, который можно поместить
в любое место дерева окна, где допустим такой элемент.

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

NewAccordion размещает реальные дочерние элементы содержимого под каждым элементом управления раскрытием. Содержимое закрытых разделов сохраняется, но не занимает места в макете.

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

Чтобы просмотреть документацию этого API в терминале, выполните `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewAccordion`, указав любое из приведённых выше имён.
