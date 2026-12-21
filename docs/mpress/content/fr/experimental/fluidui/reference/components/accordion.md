---
title: "Accordéon"
description: "Un accordéon est une pile d’en-têtes qui s’ouvrent chacun pour afficher leur contenu. Ouvrez une seule section à la fois ou plusieurs, et permettez de refermer celle qui est ouverte."
slug: "experimental/fluidui/reference/components/accordion"
sourcePath: "experimental/fluidui/reference/components/accordion.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/accordion-dark.webp?theme=dark" alt="Une liste de trois questions accompagnées de chevrons de développement ; la première, qui porte sur la livraison, est ouverte et affiche sa réponse, tandis que les deux autres sont fermées" width="828" height="298">
<img src="/assets/fluidui/reference/accordion-light.webp?theme=light" alt="Une liste de trois questions accompagnées de chevrons de développement ; la première, qui porte sur la livraison, est ouverte et affiche sa réponse, tandis que les deux autres sont fermées" width="828" height="298">
</figure>

## Exemple

Voici le code qui a généré l’image ci-dessus. Il renvoie un `Element`, que vous pouvez placer partout où l’arborescence d’une fenêtre en accepte un.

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

NewAccordion place de véritables éléments de contenu enfants sous chaque déclencheur. Le contenu fermé reste conservé, mais n’occupe aucun espace dans la mise en page.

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

Pour consulter cette API dans un terminal, exécutez `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewAccordion` avec l’un des noms ci-dessus.
