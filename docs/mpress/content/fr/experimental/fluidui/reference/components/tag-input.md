---
title: "Saisie d’étiquettes"
description: "Un champ de saisie d’étiquettes contient une liste d’étiquettes courtes. La touche Entrée ou une virgule en ajoute une, la touche Retour arrière ou le bouton de suppression en supprime une, et un validateur peut refuser une étiquette en affichant un message."
slug: "experimental/fluidui/reference/components/tag-input"
sourcePath: "experimental/fluidui/reference/components/tag-input.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/tag-input-dark.webp?theme=dark" alt="Un champ Sujets avec une description sous son libellé et trois étiquettes, go, gpu et desktop, chacune dotée d’un bouton de suppression, suivies d’une zone vide permettant d’en ajouter une autre" width="588" height="106">
<img src="/assets/fluidui/reference/tag-input-light.webp?theme=light" alt="Un champ Sujets avec une description sous son libellé et trois étiquettes, go, gpu et desktop, chacune dotée d’un bouton de suppression, suivies d’une zone vide permettant d’en ajouter une autre" width="588" height="106">
</figure>

## Exemple

Voici le code qui a produit l’illustration ci-dessus. Il renvoie un `Element`, que vous pouvez placer partout où l’arborescence d’une fenêtre en accepte un.

```go
func tagInputExample() fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, Width: fluidui.Px(380)},
		fluidui.NewTagInput(fluidui.TagInputOptions{
			Label:       "Topics",
			Description: "Press Enter or comma to add a tag.",
			Placeholder: "Add a topic",
			Tags:        []string{"go", "gpu", "desktop"},
			MaxTags:     6,
			Validate: func(tag string) error {
				if len(tag) < 2 {
					return fmt.Errorf("tags need at least two characters")
				}
				return nil
			},
		}))
}
```

## API

### NewTagInput

```go
func NewTagInput(options TagInputOptions) Element
```

NewTagInput permet de modifier une liste de valeurs courtes affichées sous forme de pastilles. Options.ID est remplacé par id. Utilisez Into pour accéder à son \*TagInput.

### TagInputOptions

```go
type TagInputOptions struct {
	ID, Parent      string
	Tags            []string
	Separators      []rune
	Placeholder     string
	Label           string
	Description     string
	MaxTags         int
	AllowDuplicates bool
	Disabled        bool
	Invalid         bool
	Validate        func(string) error
	OnChange        func(TagInputState)
	Flex            *FlexStyle
}
```

TagInputOptions configure un champ de texte à jetons. Les étiquettes sont des valeurs et non des widgets enfants : l’application détermine donc leur signification. La touche Entrée et tout séparateur configuré valident la saisie en cours ; quitter le champ la valide également.

Lorsque Separators vaut nil, sa valeur par défaut est une virgule. Une tranche vide non nil permet de valider uniquement avec la touche Entrée. Validate s’exécute après la suppression des espaces superflus ainsi que les contrôles des doublons et de MaxTags. La comparaison des doublons ne tient pas compte de la casse, sauf si AllowDuplicates est défini. Toutes les méthodes et fonctions de rappel doivent s’exécuter dans la goroutine de mise à jour de l’interface utilisateur.

### TagInput

```go
type TagInput struct {
	// contains filtered or unexported fields
}
```

TagInput est un champ d’étiquettes conservé. Les boutons de ses pastilles permettent de supprimer des étiquettes à l’aide du pointeur ou du clavier ; le champ de saisie en cours conserve les fonctions ordinaires d’édition de texte.

#### Méthodes

```go
func (t *TagInput) AddTag(value string) error
```

AddTag valide et ajoute une étiquette. Les valeurs non valides sont conservées dans Errors et signalées via OnChange ; elles ne remplacent jamais les étiquettes actuelles.

```go
func (t *TagInput) Error() error
```

Error renvoie l’erreur de validation la plus récente, ou nil.

```go
func (t *TagInput) Errors() []TagInputError
```

Errors renvoie une copie des erreurs de validation actuelles.

```go
func (t *TagInput) RemoveTag(value string) bool
```

RemoveTag supprime la première étiquette qui correspond exactement et indique si elle existait.

```go
func (t *TagInput) Root() *Widget
```

Root renvoie le widget racine conservé.

```go
func (t *TagInput) SetTags(tags []string) error
```

SetTags remplace les étiquettes acceptées après validation. Cette méthode n’émet OnChange que si la tranche change effectivement.

```go
func (t *TagInput) Tags() []string
```

Tags renvoie une copie des étiquettes acceptées dans leur ordre d’affichage.

### UI.AddTagInput

```go
func (ui *UI) AddTagInput(options TagInputOptions) (*TagInput, error)
```

AddTagInput monte un champ de saisie d’étiquettes et renvoie son contrôleur. Parent et Flex positionnent la racine ; le champ lui-même s’agrandit lorsque les pastilles passent sur des lignes supplémentaires.

Pour consulter cette API dans un terminal, exécutez `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewTagInput` avec l’un des noms ci-dessus.
