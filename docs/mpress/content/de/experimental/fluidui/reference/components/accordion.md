---
title: "Akkordeon"
description: "Ein Akkordeon ist ein Stapel von Überschriften, die sich jeweils öffnen lassen, um ihren Inhalt anzuzeigen. Es können einzelne oder mehrere Abschnitte gleichzeitig geöffnet und geöffnete Abschnitte wieder geschlossen werden."
slug: "experimental/fluidui/reference/components/accordion"
sourcePath: "experimental/fluidui/reference/components/accordion.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/accordion-dark.webp?theme=dark" alt="Eine Liste mit drei Fragen und Aufklapp-Chevrons; die erste Frage zum Versand ist geöffnet und zeigt ihre Antwort, die beiden anderen sind geschlossen" width="828" height="298">
<img src="/assets/fluidui/reference/accordion-light.webp?theme=light" alt="Eine Liste mit drei Fragen und Aufklapp-Chevrons; die erste Frage zum Versand ist geöffnet und zeigt ihre Antwort, die beiden anderen sind geschlossen" width="828" height="298">
</figure>

## Beispiel

Dieser Code hat die obige Abbildung erzeugt. Er gibt ein `Element` zurück, das überall verwendet werden kann, wo der Baum eines Fensters ein solches Element akzeptiert.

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

NewAccordion ordnet unter jedem Auslöser echte Inhalts-Kindelemente an. Geschlossener Inhalt bleibt erhalten, beansprucht jedoch keinen Platz im Layout.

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

Um diese API in einem Terminal anzuzeigen, führe `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewAccordion` mit einem beliebigen der oben genannten Namen aus.
