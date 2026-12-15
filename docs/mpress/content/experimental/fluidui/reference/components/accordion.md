---
title: "Accordion"
description: "An accordion is a stack of headings that each open to reveal their content. Open one section at a time or several, and let the open one be closed again."
slug: "experimental/fluidui/reference/components/accordion"
sourcePath: "experimental/fluidui/reference/components/accordion.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/accordion-dark.webp?theme=dark" alt="A list of three questions with disclosure chevrons; the first, about shipping, is open and shows its answer, and the other two are closed" width="828" height="298">
<img src="/assets/fluidui/reference/accordion-light.webp?theme=light" alt="A list of three questions with disclosure chevrons; the first, about shipping, is open and shows its answer, and the other two are closed" width="828" height="298">
</figure>

## Example

This is the code that drew the picture above. It returns an `Element`, which you can put
anywhere a window's tree takes one.

```go
func accordionExample() fluidui.Element {
	return fluidui.NewAccordion("faq", fluidui.AccordionProps{
		Collapsible: true,
		Values:      []string{"shipping"},
		Items: []fluidui.AccordionItem{
			{Value: "shipping", Title: "How long does shipping take?", Children: []fluidui.Element{
				fluidui.NewText("shipping-text", "Orders leave the warehouse within two working days and arrive in three to five.", fluidui.TextProps{})}},
			{Value: "returns", Title: "Can I return an order?", Children: []fluidui.Element{
				fluidui.NewText("returns-text", "Yes, within 30 days, as long as it is unused.", fluidui.TextProps{})}},
			{Value: "gift", Title: "Do you wrap gifts?", Children: []fluidui.Element{
				fluidui.NewText("gift-text", "We do, for a small fee at checkout.", fluidui.TextProps{})}},
		},
	})
}
```

## API

### NewAccordion

```go
func NewAccordion(id string, props AccordionProps) Element
```

NewAccordion composes real content children below each trigger. Closed content stays retained but consumes no layout space.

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

To read this API in a terminal, run `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewAccordion`, with any name above.
