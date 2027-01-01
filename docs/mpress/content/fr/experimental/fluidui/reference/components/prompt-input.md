---
title: "Saisie d’invite"
description: "Une saisie d’invite est la zone de composition d’une conversation avec un agent. Elle s’agrandit à mesure que l’utilisateur saisit du texte, peut comporter un pied de page pour afficher des indications ou sélectionner un modèle et, pendant que l’agent travaille, son bouton Envoyer devient Arrêter."
slug: "experimental/fluidui/reference/components/prompt-input"
sourcePath: "experimental/fluidui/reference/components/prompt-input.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/prompt-input-dark.webp?theme=dark" alt="Une zone d’invite multiligne avec le texte indicatif Demandez à l’assistant de modifier quelque chose, une indication en pied de zone et un bouton Envoyer, ainsi qu’une ligne d’état en dessous" width="828" height="237">
<img src="/assets/fluidui/reference/prompt-input-light.webp?theme=light" alt="Une zone d’invite multiligne avec le texte indicatif Demandez à l’assistant de modifier quelque chose, une indication en pied de zone et un bouton Envoyer, ainsi qu’une ligne d’état en dessous" width="828" height="237">
</figure>

## Exemple

Voici le code qui a produit l’image ci-dessus. Il renvoie un `Element`, que vous pouvez placer partout où l’arborescence d’une fenêtre en accepte un.

```go
func promptInputExample() fluidui.Element {
	status := fluidui.NewText("Ask for a change", fluidui.TextProps{})
	var prompt *fluidui.PromptInput
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12},
		fluidui.NewPromptInput(fluidui.PromptInputProps{
			Placeholder: "Ask the assistant to change something",
			Footer:      []fluidui.Element{fluidui.NewText("Enter to send, Shift+Enter for a new line", fluidui.TextProps{Size: 12, Truncate: true}).Muted()},
			OnSubmit: func(text string) {
				status.Widget.Text = "Working on: " + text
				// While busy the Send button becomes Stop.
				prompt.SetBusy(true)
			},
			OnStop: func() {
				status.Widget.Text = "Stopped"
				prompt.SetBusy(false)
			},
		}).Into(&prompt),
		status)
}
```

## API

### NewPromptInput

```go
func NewPromptInput(props PromptInputProps) Element
```

NewPromptInput est une zone de composition de conversation : un champ encadré qui s’agrandit avec son texte, au-dessus d’une ligne d’éléments Footer et d’un bouton Envoyer, remplacé par Arrêter lorsque Busy est actif. BindValue lie le texte du champ comme pour un Textarea, tandis que BindEnabled active l’ensemble de la zone de composition. Utilisez Into pour accéder à son \*PromptInput :

	var prompt *fluidui.PromptInput
	fluidui.NewPromptInput(fluidui.PromptInputProps{
		Placeholder: "Ask Claude to change something…",
		OnSubmit:    func(text string) { prompt.SetBusy(true); go run(text) },
		OnStop:      cancel,
	}).Into(&prompt)

### PromptInputProps

```go
type PromptInputProps struct {
	Placeholder      string
	Value            string
	SubmitLabel      string
	StopLabel        string
	Busy             bool
	Disabled         bool
	MinRows, MaxRows int
	OnSubmit         func(text string)
	OnStop           func()
	OnChange         func(string)
	Footer           []Element
}
```

PromptInputProps configure un PromptInput, la zone de composition d’une conversation avec un agent. Value définit le brouillon initial et Placeholder s’affiche lorsque le champ est vide. SubmitLabel et StopLabel définissent le libellé des boutons, respectivement « Envoyer » et « Arrêter » par défaut. MinRows et MaxRows limitent la hauteur du champ à respectivement 2 et 10 lignes par défaut : il s’agrandit avec le texte saisi, puis devient défilable.

Entrée envoie le texte et Maj+Entrée commence une nouvelle ligne. L’envoi nécessite un texte qui ne se limite pas à des espaces, une zone de composition qui n’est ni Busy ni désactivée, et aucune composition par une méthode de saisie en cours ; ainsi, la touche Entrée qui valide une composition ne fait que la valider. Lors de l’envoi, le champ est vidé et OnSubmit reçoit le texte sans les espaces qui l’entourent. Lorsque Busy est actif, le bouton Envoyer cède la place à Arrêter, qui appelle OnStop ; le brouillon reste modifiable. OnChange est appelé à chaque modification du texte, y compris lorsque le champ est vidé lors de l’envoi. Footer est une ligne d’éléments à gauche des boutons, destinée aux indications ou à un sélecteur de modèle.

### UI.AddPromptInput

```go
func (ui *UI) AddPromptInput(id string, props PromptInputProps) (*PromptInput, error)
```

AddPromptInput équivaut à NewPromptInput suivi de AddTree.

### PromptInput

```go
type PromptInput struct {
	// contains filtered or unexported fields
}
```

PromptInput est une zone de composition multiligne dotée des boutons Envoyer et Arrêter. Il utilise la zone de texte du toolkit pour l’édition ; la sélection, le presse-papiers, l’annulation et les méthodes de saisie fonctionnent donc comme dans tout champ de texte.

#### Méthodes

```go
func (p *PromptInput) Busy() bool
```

Busy indique si l’agent travaille, afin d’afficher Arrêter à la place d’Envoyer.

```go
func (p *PromptInput) Focus() error
```

Focus place le focus clavier dans le champ, avec le curseur après le brouillon, sauf si le champ avait déjà le focus clavier.

```go
func (p *PromptInput) Root() *Widget
```

Root renvoie le cadre de la zone de composition.

```go
func (p *PromptInput) SetBusy(busy bool)
```

SetBusy affiche Arrêter à la place d’Envoyer pendant que l’agent travaille, puis rétablit Envoyer. Si le bouton remplacé avait le focus clavier, celui-ci passe à Arrêter ou revient dans le champ.

```go
func (p *PromptInput) SetValue(value string)
```

SetValue remplace le brouillon et place le curseur à la fin. OnChange est appelé et une Ref liée est mise à jour.

```go
func (p *PromptInput) Submit() bool
```

Submit produit le même effet qu’Entrée : sauf si la zone de composition est Busy, désactivée ou vide, il vide le champ et appelle OnSubmit avec le texte dont les espaces aux extrémités ont été supprimés. Il indique si l’envoi a eu lieu.

```go
func (p *PromptInput) Value() string
```

Value renvoie le brouillon tel qu’il a été saisi, espaces environnants compris.

Pour consulter cette API dans un terminal, exécutez `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewPromptInput` avec l’un des noms ci-dessus.
