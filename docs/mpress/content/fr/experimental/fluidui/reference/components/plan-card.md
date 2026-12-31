---
title: "Carte de plan"
description: "Une carte de plan affiche, en Markdown, le plan proposé par un agent avant que celui-ci ne commence. Un menu dans l’en-tête regroupe les actions applicables au plan, tandis que les boutons en bas permettent à l’utilisateur de poursuivre la planification ou de passer à l’exécution."
slug: "experimental/fluidui/reference/components/plan-card"
sourcePath: "experimental/fluidui/reference/components/plan-card.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/plan-card-dark.webp?theme=dark" alt="Une carte de plan avec un titre, trois étapes numérotées, un bouton de menu dans l’en-tête, les boutons Continuer la planification et Mettre en œuvre le plan, ainsi qu’une ligne d’état en dessous" width="828" height="362">
<img src="/assets/fluidui/reference/plan-card-light.webp?theme=light" alt="Une carte de plan avec un titre, trois étapes numérotées, un bouton de menu dans l’en-tête, les boutons Continuer la planification et Mettre en œuvre le plan, ainsi qu’une ligne d’état en dessous" width="828" height="362">
</figure>

## Exemple

Voici le code qui a produit l’image ci-dessus. Il renvoie un `Element`, que vous pouvez placer
partout où l’arborescence d’une fenêtre en accepte un.

```go
func planCardExample() fluidui.Element {
	status := fluidui.NewText("Choose what happens to the plan", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12},
		fluidui.NewPlanCard(fluidui.PlanCardProps{
			Text:    "# Apply config defaults before decoding\n\n1. Move `applyDefaults` ahead of `json.Unmarshal` in `LoadConfig`.\n2. Add a test for an empty path.\n3. Run `go test ./pkg/config/...`.",
			Actions: []fluidui.SelectOption{{Value: "copy", Label: "Copy to clipboard"}},
			Buttons: []fluidui.PlanAction{
				{Value: "keep", Label: "Keep planning"},
				{Value: "implement", Label: "Implement plan", Primary: true},
			},
			OnAction: func(value string) { status.Widget.Text = "Chose: " + value },
		}).ID("plan"),
		status)
}
```

## API

### NewPlanCard

```go
func NewPlanCard(props PlanCardProps) Element
```

NewPlanCard est une carte contenant un plan rédigé en Markdown. Son en-tête comporte un badge « Plan » et un titre : le premier titre du plan, qui est alors omis du corps, ou « Plan proposé » si le plan n’en comporte aucun. Un plan long, de plus de 20 lignes ou 900 caractères, est initialement replié sur ses dix premières lignes, avec un fondu dans la carte. Un bouton « Développer le plan » placé en dessous permet de l’afficher entièrement, puis « Replier le plan » de le replier à nouveau. Le corps peut être sélectionné et copié, et ses liens et tableaux fonctionnent comme dans toute MarkdownView. Utilisez Into pour accéder à son \*PlanCard :

	var plan *fluidui.PlanCard
	fluidui.NewPlanCard(fluidui.PlanCardProps{
		Text:    proposal,
		Actions: []fluidui.SelectOption{{Value: "copy", Label: "Copy to clipboard"}},
		Buttons: []fluidui.PlanAction{{Value: "implement", Label: "Implement plan", Primary: true}, {Value: "revise", Label: "Keep planning"}},
		OnAction: func(value string) {
			if value == "copy" {
				_ = view.Clipboard.WriteText(plan.Text())
			}
		},
	}).Into(&plan)

### PlanCardProps

```go
type PlanCardProps struct {
	Text     string
	Actions  []SelectOption
	Buttons  []PlanAction
	Expanded bool
	OnAction func(value string)
}
```

PlanCardProps configure une PlanCard. Text contient le plan au format Markdown, par exemple celui qu’un agent propose avant de commencer son travail. Actions alimente un menu « ⋯ » dans l’en-tête de la carte pour les opérations applicables au plan, comme sa copie. Buttons place en bas de la carte les boutons correspondant aux étapes suivantes, comme « Mettre en œuvre le plan » et « Continuer la planification ». OnAction reçoit la Value de l’élément de menu ou du bouton choisi par l’utilisateur. Expanded affiche initialement un plan long sous forme développée.

### PlanAction

```go
type PlanAction struct {
	Value, Label string
	Primary      bool
}
```

PlanAction est un bouton situé en bas d’une PlanCard, comme « Mettre en œuvre le plan ». Value est la valeur reçue par OnAction et Label est le libellé lu par l’utilisateur ; les deux sont obligatoires. Primary l’affiche comme bouton par défaut pour l’action choisie par la plupart des utilisateurs.

### PlanCard

```go
type PlanCard struct {
	// contains filtered or unexported fields
}
```

PlanCard représente, sous forme de carte dans la chronologie d’un agent, un plan proposé par celui-ci : un titre, le plan au format Markdown et les actions que l’utilisateur peut effectuer sur ce plan.

#### Méthodes

```go
func (p *PlanCard) Expanded() bool
```

Expanded indique si le plan est entièrement affiché. Un plan court l’est toujours.

```go
func (p *PlanCard) Long() bool
```

Long indique si le plan est assez long pour être replié.

```go
func (p *PlanCard) Root() *Widget
```

Root renvoie la carte.

```go
func (p *PlanCard) SetExpanded(expanded bool)
```

SetExpanded affiche le plan en entier ou replie un plan long sur ses premières lignes.

```go
func (p *PlanCard) SetText(text string)
```

SetText remplace le plan à mesure qu’un plan diffusé en continu s’allonge ou lorsqu’une version révisée arrive. Un plan qui devient long se replie, sauf si l’utilisateur l’a développé.

```go
func (p *PlanCard) Text() string
```

Text renvoie le plan tel qu’il a été fourni, titre compris.

```go
func (p *PlanCard) Title() string
```

Title renvoie le titre du plan : son premier titre ou « Plan proposé ».

Pour consulter cette API dans un terminal, exécutez `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewPlanCard` en utilisant l’un des noms ci-dessus.
