---
title: "Pile de cartes"
description: "Une pile de cartes affiche une carte au premier plan et laisse entrevoir les suivantes derrière elle. Ses boutons, le clavier ou un geste de balayage permettent de parcourir les cartes. Elle convient à une courte séquence, telle que les étapes d’une configuration."
slug: "experimental/fluidui/reference/components/card-stack"
sourcePath: "experimental/fluidui/reference/components/card-stack.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/card-stack-dark.webp?theme=dark" alt="Une carte intitulée Créer un compte, Étape 1 sur 3, derrière laquelle apparaissent les bords de deux autres cartes, avec un compteur 1 / 3 et des flèches Précédent et Suivant en bas à droite" width="833" height="345">
<img src="/assets/fluidui/reference/card-stack-light.webp?theme=light" alt="Une carte intitulée Créer un compte, Étape 1 sur 3, derrière laquelle apparaissent les bords de deux autres cartes, avec un compteur 1 / 3 et des flèches Précédent et Suivant en bas à droite" width="833" height="345">
</figure>

## Exemple

Voici le code qui a produit l’image ci-dessus. Il renvoie un `Element`, que vous pouvez placer
partout où l’arborescence d’une fenêtre en accepte un.

```go
func cardStackExample() fluidui.Element {
	return fluidui.NewCardStack(fluidui.CardStackProps{Label: "Setup steps", Height: 200},
		fluidui.CardStackCard{Title: "Create an account", Description: "Step 1 of 3",
			Content: []fluidui.Element{fluidui.NewText("Choose a name and a password.", fluidui.TextProps{})}},
		fluidui.CardStackCard{Title: "Verify your email", Description: "Step 2 of 3",
			Content: []fluidui.Element{fluidui.NewText("Follow the link we sent you.", fluidui.TextProps{})}},
		fluidui.CardStackCard{Title: "Invite your team", Description: "Step 3 of 3",
			Content: []fluidui.Element{fluidui.NewText("Add colleagues by email address.", fluidui.TextProps{})}})
}
```

## API

### NewCardStack

```go
func NewCardStack(props CardStackProps, cards ...CardStackCard) Element
```

NewCardStack compose des cartes flex conservées avec une racine de pile pouvant recevoir le focus. La racine expose la position active et son libellé en tant que groupe. Chaque carte visible est un groupe doté d’un libellé ; le texte de son titre et de sa description est omis de l’arbre d’accessibilité afin d’éviter la répétition des libellés.

Clavier : Gauche/Haut et Droite/Bas permettent de passer d’une carte à l’autre, tandis que Début/Fin accèdent directement à une extrémité. Pointeur : faire glisser horizontalement la carte active change de carte, tandis qu’appuyer sur une carte située derrière la carte active la fait passer au premier plan. Les contrôles Précédent et Suivant générés prennent en charge l’activation ordinaire des boutons, y compris les actions d’accessibilité. Les identifiants générés sont « \<id>::card:\<index> », « \<id>::previous », « \<id>::next », « \<id>::position », « \<id>::controls » et « \<id>::focus-ring ». Utilisez Into pour accéder à son \*CardStack.

### CardStackProps

```go
type CardStackProps struct {
	Label         string
	Active        int
	Depth         int
	Height        float64
	Loop          bool
	HideControls  bool
	ReducedMotion bool
	Motion        *Transition
	OnChange      func(CardStackState)
}
```

CardStackProps configure une pile de cartes ordonnées. La carte active est la seule carte interactive ; les cartes voisines restent visibles derrière elle pour fournir du contexte.

Depth indique le nombre de cartes visibles derrière la carte active. La valeur zéro utilise la valeur par défaut de 3 ; une valeur négative affiche uniquement la carte active. Le nombre de cartes est limité au nombre disponible. Par défaut, la hauteur est de 240 pixels logiques.

Avec Loop, la navigation reprend à l’autre extrémité. Sans cette option, Next et Previous s’arrêtent aux extrémités. Par défaut, le mouvement utilise une transformation avec ralentissement sur 220 ms ; ReducedMotion effectue plutôt une transition instantanée. Les contrôles peuvent être masqués, tandis que la navigation au clavier et par balayage reste disponible.

### CardStackCard

```go
type CardStackCard struct {
	ID, Title, Description string
	Content                []Element
}
```

CardStackCard représente une carte conservée. ID est facultatif ; un ID vide devient « \<stack-id>::card:\<index> ». Title et Description sont affichés au-dessus de Content et constituent également le libellé et la description accessibles de la carte.

### CardStackState

```go
type CardStackState struct {
	Index, Count         int
	ActiveID, Title      string
	CanPrevious, CanNext bool
}
```

CardStackState décrit la position active et la disponibilité de la navigation.

### CardStack

```go
type CardStack struct {
	// contains filtered or unexported fields
}
```

#### Méthodes

```go
func (s *CardStack) Active() int
```

Active renvoie l’indice de la carte active, à partir de zéro.

```go
func (s *CardStack) Next() bool
```

Next sélectionne la carte suivante. Cette méthode indique si la position a changé.

```go
func (s *CardStack) Previous() bool
```

Previous sélectionne la carte précédente. Cette méthode indique si la position a changé.

```go
func (s *CardStack) SetActive(index int) bool
```

SetActive sélectionne une carte et indique si la position active a changé. Sans Loop, l’indice est limité à la plage disponible.

```go
func (s *CardStack) State() CardStackState
```

State renvoie la position actuelle et la disponibilité de la navigation.

Pour consulter cette API dans un terminal, exécutez `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewCardStack` avec l’un des noms ci-dessus.
