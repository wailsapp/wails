---
title: "Champ de recherche"
description: "Un champ de recherche est une zone de saisie de texte dotée d’une loupe et d’un bouton d’effacement, conçue pour rechercher des éléments dans un document. Il transmet la requête et propose des actions Précédent et Suivant pour parcourir les correspondances."
slug: "experimental/fluidui/reference/components/search-field"
sourcePath: "experimental/fluidui/reference/components/search-field.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/search-field-dark.webp?theme=dark" alt="Un champ de recherche avec une icône de loupe, le texte indicatif Rechercher un fichier et des chevrons Précédent et Suivant à droite, au-dessus d’une ligne d’état indiquant 5 fichiers" width="511" height="137">
<img src="/assets/fluidui/reference/search-field-light.webp?theme=light" alt="Un champ de recherche avec une icône de loupe, le texte indicatif Rechercher un fichier et des chevrons Précédent et Suivant à droite, au-dessus d’une ligne d’état indiquant 5 fichiers" width="511" height="137">
</figure>

## Exemple

Voici le code qui a produit l’image ci-dessus. Il renvoie un `Element`, que vous pouvez placer partout où l’arborescence d’une fenêtre en accepte un.

```go
func searchFieldExample() fluidui.Element {
	files := []string{"README.md", "main.go", "main_test.go", "go.mod", "ui.go"}
	status := fluidui.NewText("5 files", fluidui.TextProps{})
	var matches []string
	step := 0
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, Width: fluidui.Px(340)},
		fluidui.NewSearchField(fluidui.SearchFieldProps{
			Placeholder: "Find a file",
			OnChange: func(query string) {
				matches, step = nil, 0
				for _, f := range files {
					if query != "" && strings.Contains(f, strings.ToLower(query)) {
						matches = append(matches, f)
					}
				}
				status.Widget.Text = fmt.Sprintf("%d matches", len(matches))
			},
			OnNext: func() {
				if len(matches) > 0 {
					step = (step + 1) % len(matches)
					status.Widget.Text = "Showing " + matches[step]
				}
			},
			OnPrevious: func() {
				if len(matches) > 0 {
					step = (step + len(matches) - 1) % len(matches)
					status.Widget.Text = "Showing " + matches[step]
				}
			},
		}),
		status)
}
```

## API

### NewSearchField

```go
func NewSearchField(p SearchFieldProps) Element
```

NewSearchField renvoie le SearchField sous forme d’élément. Utilisez Into pour accéder à son \*SearchField.

### SearchFieldProps

```go
type SearchFieldProps struct {
	Placeholder        string
	OnChange           func(query string)
	OnNext, OnPrevious func()
}
```

SearchFieldProps configure un champ de recherche : une zone de saisie de requête accompagnée d’un libellé d’état et d’actions Précédent/Suivant. Entrée passe à la correspondance suivante, Maj+Entrée à la précédente et Échap efface la requête.

### SearchField

```go
type SearchField struct {
	// contains filtered or unexported fields
}
```

SearchField est un élément composite ; utilisez Element pour le monter, puis les méthodes pour le consulter et le mettre à jour.

#### Méthodes

```go
func (s *SearchField) InputID() string
```

```go
func (s *SearchField) Query() string
```

```go
func (s *SearchField) SetQuery(q string)
```

```go
func (s *SearchField) SetStatus(text string)
```

SetStatus affiche le nombre de correspondances, par exemple « 3 sur 12 ».

Pour consulter cette API dans un terminal, exécutez `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewSearchField` avec l’un des noms ci-dessus.
