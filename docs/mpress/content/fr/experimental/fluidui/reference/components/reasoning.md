---
title: "Raisonnement"
description: "Une ligne de raisonnement montre ce qu’un modèle a pensé avant de répondre. Elle peut être repliée et, tant que le modèle réfléchit, elle affiche « Réflexion en cours » avec un effet de scintillement."
slug: "experimental/fluidui/reference/components/reasoning"
sourcePath: "experimental/fluidui/reference/components/reasoning.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/reasoning-dark.webp?theme=dark" alt="Deux lignes de raisonnement : une ligne « Réflexion » ouverte contenant deux paragraphes en Markdown et une ligne « Réflexion en cours » toujours active" width="796" height="249">
<img src="/assets/fluidui/reference/reasoning-light.webp?theme=light" alt="Deux lignes de raisonnement : une ligne « Réflexion » ouverte contenant deux paragraphes en Markdown et une ligne « Réflexion en cours » toujours active" width="796" height="249">
</figure>

## Exemple

Voici le code qui a généré l’image ci-dessus. Il renvoie un `Element`, que vous pouvez placer partout où l’arborescence d’une fenêtre en accepte un.

```go
func reasoningExample() fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 8},
		fluidui.NewReasoning(fluidui.ReasoningProps{
			Open: true,
			Text: "The user wants the **defaults** applied before the file is read.\n\nThe loader zeroes the struct, so the defaults are lost. I'll apply them first, then decode.",
		}),
		// An active row says "Thinking" and shimmers until you set it inactive.
		fluidui.NewReasoning(fluidui.ReasoningProps{Active: true, Text: "Let me check the tests"}))
}
```

## API

### NewReasoning

```go
func NewReasoning(props ReasoningProps) Element
```

NewReasoning est une ligne qui affiche le raisonnement d’un modèle dans la chronologie d’un agent. Lorsqu’elle est fermée, elle tient sur une seule ligne : une icône de cerveau, « Réflexion en cours » avec un effet de scintillement tant qu’elle est Active, ou « Réflexion » une fois terminée, puis le début du raisonnement sous forme de texte brut estompé, tronqué pour tenir dans l’espace disponible, et enfin un chevron. Vous pouvez l’ouvrir avec le pointeur, Entrée ou Espace afin d’afficher le raisonnement en Markdown, dans une couleur estompée, sous le libellé. Les longs raisonnements défilent au-delà d’une hauteur limitée. Tant que la ligne est Active et ouverte, elle maintient le texte le plus récent à l’écran, sauf si la personne qui lit a fait défiler le contenu vers le haut. BindOpen permet de l’ouvrir et de la fermer. Utilisez Into pour accéder à son \*Reasoning :

	var thought *fluidui.Reasoning
	fluidui.NewReasoning(fluidui.ReasoningProps{Active: true}).Into(&thought)
	// as deltas stream in
	thought.AppendText(delta)
	// when the model stops thinking
	thought.SetActive(false)

### ReasoningProps

```go
type ReasoningProps struct {
	Text         string
	Active, Open bool
	OnOpenChange func(bool)
}
```

ReasoningProps configure une ligne Reasoning. Text contient le raisonnement du modèle, en Markdown. Active indique que le modèle réfléchit encore : la ligne affiche « Réflexion en cours » avec un effet de scintillement, puis « Réflexion » lorsqu’elle n’est plus active. Open définit son état initial comme ouvert. OnOpenChange est appelée lorsque l’utilisateur l’ouvre ou la ferme.

### Reasoning

```go
type Reasoning struct {
	// contains filtered or unexported fields
}
```

Reasoning représente la réflexion d’un modèle dans la chronologie d’un agent : une ligne discrète qui s’ouvre pour l’afficher intégralement.

#### Méthodes

```go
func (c *Reasoning) Active() bool
```

Active indique si le modèle réfléchit encore.

```go
func (c *Reasoning) AppendText(delta string)
```

AppendText ajoute un fragment à la fin du raisonnement à mesure que le modèle le transmet en continu.

```go
func (c *Reasoning) Open() bool
```

Open indique si la ligne affiche l’intégralité du raisonnement.

```go
func (c *Reasoning) Root() *Widget
```

Root renvoie le widget repliable de la ligne.

```go
func (c *Reasoning) SetActive(active bool)
```

SetActive indique si le modèle réfléchit encore : « Réflexion en cours » avec un effet de scintillement, ou « Réflexion ». Une ligne inactive ne demande aucune image.

```go
func (c *Reasoning) SetOpen(open bool)
```

SetOpen ouvre ou ferme la ligne comme le ferait l’utilisateur, de sorte que OnOpenChange est appelée.

```go
func (c *Reasoning) SetText(text string)
```

SetText remplace le raisonnement.

```go
func (c *Reasoning) Text() string
```

Text renvoie le raisonnement en Markdown.

Pour consulter cette API dans un terminal, exécutez `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewReasoning` avec l’un des noms ci-dessus.
