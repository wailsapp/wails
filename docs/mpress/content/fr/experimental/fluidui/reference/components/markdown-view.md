---
title: "Vue Markdown"
description: "Une vue Markdown affiche du texte mis en forme : titres, listes, tableaux, blocs de code, liens et images. Son contenu s’adapte à sa largeur et peut défiler ; l’utilisateur peut sélectionner du texte, et les clics sur les liens sont transmis à votre code au lieu d’ouvrir ces liens."
slug: "experimental/fluidui/reference/components/markdown-view"
sourcePath: "experimental/fluidui/reference/components/markdown-view.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/markdown-view-dark.webp?theme=dark" alt="Un document Markdown comprenant un titre Bien démarrer, un lien, un tableau de commandes à deux colonnes, un bloc de code Go et, en dessous, une ligne indiquant le dernier lien" width="723" height="469">
<img src="/assets/fluidui/reference/markdown-view-light.webp?theme=light" alt="Un document Markdown comprenant un titre Bien démarrer, un lien, un tableau de commandes à deux colonnes, un bloc de code Go et, en dessous, une ligne indiquant le dernier lien" width="723" height="469">
</figure>

## Exemple

Voici le code qui a produit l’image ci-dessus. Il renvoie un `Element`, que vous pouvez placer partout où l’arborescence d’une fenêtre en accepte un.

```go
func markdownViewExample() fluidui.Element {
	status := fluidui.NewText("Links report where they point", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12},
		fluidui.NewMarkdownView(fluidui.MarkdownViewOptions{
			Text: "# Getting started\n\nInstall the CLI, then read the [guide](https://wails.io/docs).\n\n" +
				"| Command | What it does |\n| --- | --- |\n| `wails3 init` | Create a project |\n| `wails3 dev` | Run with live reload |\n\n" +
				"```go\napp := application.New(application.Options{Name: \"notes\"})\n```\n",
			Flex:   &fluidui.FlexStyle{Height: fluidui.Px(290)},
			OnLink: func(url string) { status.Widget.Text = "Link: " + url },
		}).ID("readme"),
		status)
}
```

## API

### NewMarkdownView

```go
func NewMarkdownView(options MarkdownViewOptions) Element
```

NewMarkdownView est un document Markdown placé dans une zone de défilement normale ou, avec Options.AutoHeight, une colonne aussi haute que le document. Options.ID est remplacé par id. Utilisez Into pour accéder à son \*MarkdownView.

### MarkdownViewOptions

```go
type MarkdownViewOptions struct {
	ID, Parent string
	Text       string
	Bounds     Rect
	Flex       *FlexStyle
	// AutoHeight lays the document out at its natural height for the width it
	// is given, with no scroll area of its own, so that it sits in a
	// MessageScroller or a FlexColumn like a paragraph: a chat reply, say. It
	// measures again when its width or its text changes. Whatever holds it does
	// the scrolling, and a Height or MaxHeight in Flex is ignored. Selection,
	// links, tables and code blocks work as usual.
	AutoHeight bool
	// Images configures inline image sources and their display limits.
	Images MarkdownImageOptions
	// Padding is the space around the document. Nil keeps 16 on every side.
	// A transcript sets it smaller so a reply lines up with the rows around it.
	Padding *Edges
	// OnLink receives a sanitised destination after a click, Enter or Space.
	// The viewer never launches a browser itself. Links with active content
	// schemes (javascript:, data:, vbscript:, file:) are not activated.
	OnLink func(url string)
}
```

MarkdownViewOptions configure un document Markdown en lecture seule. La visionneuse défile verticalement, adapte le texte à la largeur de sa zone d’affichage et dessine le texte et les formes avec le même rendu GPU que le reste de la bibliothèque de composants.

### UI.AddMarkdownView

```go
func (ui *UI) AddMarkdownView(options MarkdownViewOptions) (*MarkdownView, error)
```

AddMarkdownView monte un document Markdown natif dans une zone de défilement normale. Le texte est mis en page avec l’outil de mesure de l’interface utilisateur ou, si un appelant sans interface graphique n’en a pas fourni, avec une solution de repli déterministe.

### MarkdownView

```go
type MarkdownView struct {
	// contains filtered or unexported fields
}
```

MarkdownView est un document natif conservé en mémoire. SetText analyse à nouveau la source et replace la zone d’affichage en haut, comme TextView.

#### Méthodes

```go
func (v *MarkdownView) CopyMarkdownSelection() error
```

CopyMarkdownSelection écrit dans le presse-papiers du système hôte le Markdown d’origine des blocs concernés lorsque la correspondance avec la source est disponible.

```go
func (v *MarkdownView) CopySelection() error
```

CopySelection écrit le texte brut sélectionné dans le presse-papiers du système hôte. Si la sélection est vide, le presse-papiers reste inchangé. La visionneuse n’écrit jamais de HTML.

```go
func (v *MarkdownView) Images() []MarkdownImage
```

Images renvoie les images de la mise en page actuelle. Appelez Layout après WaitForImages pour obtenir les chargements terminés et leurs limites finales.

```go
func (v *MarkdownView) Root() *Widget
```

```go
func (v *MarkdownView) SelectAll()
```

SelectAll sélectionne l’intégralité du texte brut du document.

```go
func (v *MarkdownView) SelectedMarkdown() (string, bool)
```

SelectedMarkdown renvoie le Markdown normalisé d’origine correspondant aux lignes visuelles sélectionnées. Les sélections partielles sont étendues à l’intégralité du bloc source associé à chaque ligne concernée, afin que le résultat soit toujours du Markdown valide. Le booléen vaut false dès qu’une ligne concernée ne possède pas de plage source.

```go
func (v *MarkdownView) SelectedText() string
```

SelectedText renvoie le texte sélectionné dans l’ordre du document. Les lignes visuelles créées par le retour automatique à la ligne sont réunies ; les sauts de ligne explicites et les limites de blocs restent des retours à la ligne.

```go
func (v *MarkdownView) Selection() (anchor, caret int)
```

Selection renvoie l’ancre et le curseur actif sous forme de décalages en runes dans le texte brut aplati du document.

```go
func (v *MarkdownView) SetSelection(anchor, caret int)
```

SetSelection positionne l’ancre et le curseur actif. Les décalages sont limités aux bornes du texte brut actuel. La sélection nécessite un document déjà mesuré ; appelez cette méthode après la mise en page ou depuis un rappel d’événement.

```go
func (v *MarkdownView) SetText(text string) error
```

SetText remplace la source et replace la visionneuse en haut. Une vue AutoHeight adopte la hauteur du nouveau document lors de la prochaine mise en page.

```go
func (v *MarkdownView) Text() string
```

```go
func (v *MarkdownView) WaitForImages(ctx context.Context) error
```

WaitForImages bloque l’exécution jusqu’à ce que tous les chargements d’images en attente soient terminés ou que ctx prenne fin. Appelez cette méthode depuis une goroutine de l’application ; le décodage des images ne s’exécute jamais dans la goroutine de l’interface utilisateur, ce qui permet à la vue de continuer à afficher ses espaces réservés entre-temps.

Pour consulter cette API dans un terminal, exécutez `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewMarkdownView` avec l’un des noms ci-dessus.
