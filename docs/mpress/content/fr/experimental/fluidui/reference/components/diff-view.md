---
title: "Vue des différences"
description: "Une vue des différences présente, ligne par ligne, les modifications entre deux textes, avec les anciens et nouveaux numéros de ligne, des marqueurs plus et moins ainsi que des lignes ombrées. Les lignes ajoutées et supprimées conservent leurs couleurs syntaxiques."
slug: "experimental/fluidui/reference/components/diff-view"
sourcePath: "experimental/fluidui/reference/components/diff-view.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/diff-view-dark.webp?theme=dark" alt="Diff unifié d’une fonction Go dans lequel une ligne est supprimée en rouge et deux lignes sont ajoutées en vert, avec les numéros de ligne à gauche" width="828" height="319">
<img src="/assets/fluidui/reference/diff-view-light.webp?theme=light" alt="Diff unifié d’une fonction Go dans lequel une ligne est supprimée en rouge et deux lignes sont ajoutées en vert, avec les numéros de ligne à gauche" width="828" height="319">
</figure>

## Exemple

Voici le code qui a produit l’image ci-dessus. Il renvoie un `Element`, que vous pouvez placer partout où l’arborescence d’une fenêtre en accepte un.

```go
func diffViewExample() fluidui.Element {
	before := "func parseConfig(path string) (Config, error) {\n\tif path == \"\" {\n\t\treturn Config{}, errNoPath\n\t}\n\tcfg, err := load(path)\n\treturn cfg, err\n}\n"
	after := "func parseConfig(path string) (Config, error) {\n\tif path == \"\" {\n\t\treturn Config{}, errNoPath\n\t}\n\tcfg := defaults()\n\terr := load(path, &cfg)\n\treturn cfg, err\n}\n"
	// CompareText can take a while on large files; call it off the UI goroutine there.
	changes, err := fluidui.CompareText(context.Background(), before, after)
	if err != nil {
		return fluidui.NewText(err.Error(), fluidui.TextProps{})
	}
	return fluidui.NewDiffView(fluidui.DiffViewOptions{
		Diff:     changes,
		Language: syntax.Go,
		Flex:     &fluidui.FlexStyle{Height: fluidui.Px(215)},
	}).ID("config")
}
```

## API

### NewDiffView

```go
func NewDiffView(options DiffViewOptions) Element
```

NewDiffView est un diff unifié avec des numéros de ligne et des marqueurs +/-. id remplace Options.ID. Utilisez Into pour accéder à son \*DiffView.

### DiffViewOptions

```go
type DiffViewOptions struct {
	ID, Parent string
	Bounds     Rect
	Flex       *FlexStyle
	Diff       TextDiff
	Language   syntax.Language
}
```

### CompareText

```go
func CompareText(ctx context.Context, before, after string) (TextDiff, error)
```

CompareText calcule les différences ligne par ligne sans normaliser les fins de ligne. Elle peut s’exécuter dans une goroutine de travail. L’annulation du contexte limite la phase de mise en correspondance ; pour les entrées volumineuses sans correspondance, un remplacement complet évite un traitement quadratique.

### TextDiff

```go
type TextDiff struct {
	Lines                 []DiffLine
	Insertions, Deletions int
	// Coarse reports a large unmatched block shown as deletions then insertions.
	// All text remains represented; matching is bounded to four million cells.
	Coarse bool
}
```

### UI.AddDiffView

```go
func (ui *UI) AddDiffView(options DiffViewOptions) (*DiffView, error)
```

### DiffView

```go
type DiffView struct {
	// contains filtered or unexported fields
}
```

DiffView affiche une comparaison unifiée ligne par ligne, avec les numéros de ligne avant et après, des marqueurs +/- et un ombrage des lignes adapté au thème. Son document utilise le défilement et le rendu de la zone d’affichage de TextView. Calculez les différences hors du thread avec CompareText.

#### Méthodes

```go
func (d *DiffView) ChangeCount() int
```

ChangeCount compte les blocs contigus de modifications. ScrollToChange utilise une indexation à partir de zéro.

```go
func (d *DiffView) ChangeRows() []int
```

```go
func (d *DiffView) Root() *Widget
```

```go
func (d *DiffView) ScrollToChange(index int) error
```

```go
func (d *DiffView) SetDiff(diff TextDiff) error
```

SetDiff copie ses données et réinitialise le défilement. Si le type d’une ligne est incorrect, le document précédent reste intact. Le texte d’une ligne de diff doit contenir au maximum une ligne source.

```go
func (d *DiffView) SetLanguage(language syntax.Language) error
```


Pour consulter cette API dans un terminal, exécutez `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewDiffView` avec l’un des noms ci-dessus.
