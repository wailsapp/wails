---
title: "Vue de texte"
description: "Une vue de texte affiche du texte en lecture seule dans une police à chasse fixe, avec éventuellement des numéros de ligne et une coloration syntaxique. L’utilisateur peut faire défiler et sélectionner le texte, tandis que votre code en conserve la copie."
slug: "experimental/fluidui/reference/components/text-view"
sourcePath: "experimental/fluidui/reference/components/text-view.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/text-view-dark.webp?theme=dark" alt="Un fichier source Go avec des numéros de ligne et une coloration syntaxique des mots-clés, des chaînes et des appels de fonction" width="814" height="425">
<img src="/assets/fluidui/reference/text-view-light.webp?theme=light" alt="Un fichier source Go avec des numéros de ligne et une coloration syntaxique des mots-clés, des chaînes et des appels de fonction" width="814" height="425">
</figure>

## Exemple

Voici le code qui a produit l’image ci-dessus. Il renvoie un `Element`, que vous pouvez placer partout où l’arborescence d’une fenêtre accepte ce type d’élément.

```go
func textViewExample() fluidui.Element {
	return fluidui.NewTextView(fluidui.TextViewOptions{
		Text: `package main

import (
	"log"
	"net/http"
)

func main() {
	http.Handle("/", http.FileServer(http.Dir("public")))
	log.Fatal(http.ListenAndServe(":8080", nil))
}
`,
		Language:    syntax.Go,
		LineNumbers: true,
		Flex:        &fluidui.FlexStyle{Height: fluidui.Px(270)},
	}).ID("server")
}
```

## API

### NewTextView

```go
func NewTextView(options TextViewOptions) Element
```

NewTextView est un document texte défilant en lecture seule. id remplace Options.ID. Utilisez Into pour accéder à son \*TextView.

### TextViewOptions

```go
type TextViewOptions struct {
	ID, Parent, Text string
	Bounds           Rect
	Flex             *FlexStyle
	LineNumbers      bool
	Language         syntax.Language
}
```

TextViewOptions configure un document à chasse fixe, sans retour automatique à la ligne et en lecture seule. La copie relève de l’application ; Text renvoie exactement le texte d’origine, y compris les sauts de ligne.

### UI.AddTextView

```go
func (ui *UI) AddTextView(options TextViewOptions) (*TextView, error)
```

### TextView

```go
type TextView struct {
	// contains filtered or unexported fields
}
```

TextView ne dessine que les lignes visibles et utilise les barres de défilement natives habituelles. Il s’agit d’un aperçu de document, et non d’un éditeur : l’interface utilisateur ne permet ni la sélection ni la modification.

#### Méthodes

```go
func (v *TextView) Root() *Widget
```

```go
func (v *TextView) SetLanguage(language syntax.Language) error
```

```go
func (v *TextView) SetText(text string) error
```

SetText remplace le document et ramène la position de défilement en haut à gauche.

```go
func (v *TextView) Text() string
```


Pour consulter cette API dans un terminal, exécutez `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewTextView` avec l’un des noms ci-dessus.
