---
title: "Éditeur de texte enrichi"
description: "Un éditeur de texte enrichi permet de modifier du texte mis en forme avec des titres, du gras, de l’italique, des listes et des liens. Le document est une valeur simple que vous pouvez enregistrer au format Markdown ou HTML, et il signale chaque modification."
slug: "experimental/fluidui/reference/components/rich-text-editor"
sourcePath: "experimental/fluidui/reference/components/rich-text-editor.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/rich-text-editor-dark.webp?theme=dark" alt="Un éditeur contenant des notes de version avec un titre, un paragraphe comprenant des mots en gras et en italique, ainsi qu’une liste à puces, avec le nombre de caractères affiché en dessous" width="828" height="361">
<img src="/assets/fluidui/reference/rich-text-editor-light.webp?theme=light" alt="Un éditeur contenant des notes de version avec un titre, un paragraphe comprenant des mots en gras et en italique, ainsi qu’une liste à puces, avec le nombre de caractères affiché en dessous" width="828" height="361">
</figure>

## Exemple

Voici le code qui a produit l’image ci-dessus. Il renvoie un `Element`, que vous pouvez placer partout où l’arborescence d’une fenêtre en accepte un.

```go
func richTextEditorExample() fluidui.Element {
	status := fluidui.NewText("Edit the note, or select text to format it", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12},
		fluidui.NewRichTextEditor(fluidui.RichTextEditorOptions{
			Document: fluidui.ParseRichTextMarkdown("# Release notes\n\nVersion **2.4** is out. It adds *offline mode* and fixes the sync bug.\n\n- Faster start-up\n- Dark theme for the editor\n- Fewer crashes on resume\n"),
			Label:    "Release notes",
			Flex:     &fluidui.FlexStyle{Height: fluidui.Px(190)},
			OnChange: func(d fluidui.RichTextDocument) {
				status.Widget.Text = fmt.Sprintf("%d characters", d.TextLength())
			},
		}),
		status)
}
```

## API

### NewRichTextEditor

```go
func NewRichTextEditor(options RichTextEditorOptions) Element
```

NewRichTextEditor est un document modifiable dans une zone de défilement native. id remplace Options.ID. Utilisez Into pour accéder à son \*RichTextEditor.

### RichTextEditorOptions

```go
type RichTextEditorOptions struct {
	ID, Parent        string
	Document          RichTextDocument
	Bounds            Rect
	Flex              *FlexStyle
	Placeholder       string
	Label             string
	Description       string
	OnChange          func(RichTextDocument)
	ReadOnly          bool
	OnLink            func(string)
	ResolveAttachment func(RichTextAttachment) *Bitmap
}
```

RichTextEditorOptions configure un document de texte enrichi modifiable. Document est copié et normalisé ; OnChange reçoit une copie indépendante après chaque modification du contenu ou de la mise en forme. Label fournit le nom accessible.

### RichTextDocument

```go
type RichTextDocument struct {
	Blocks []RichTextBlock `json:"blocks"`
}
```

RichTextDocument est la valeur sérialisable modifiée par un RichTextEditor. Chaque segment de texte appartient à un seul bloc exactement ; les blocs sont séparés par un saut de ligne logique. Normalized fusionne les segments adjacents portant les mêmes marques.

### ParseRichTextMarkdown

```go
func ParseRichTextMarkdown(source string) RichTextDocument
```

ParseRichTextMarkdown réutilise l’analyseur Markdown natif. Les tableaux deviennent des paragraphes séparés par des tabulations ; les autres blocs pris en charge conservent leur structure documentaire.

### UI.AddRichTextEditor

```go
func (ui *UI) AddRichTextEditor(options RichTextEditorOptions) (*RichTextEditor, error)
```

AddRichTextEditor monte un document modifiable dans une zone de défilement native.

### RichTextEditor

```go
type RichTextEditor struct {
	// contains filtered or unexported fields
}
```

RichTextEditor est un document natif modifiable comportant des marques en ligne et des blocs de paragraphe ou de liste. Appelez Focus avant d’envoyer du texte ou des entrées au clavier. Les méthodes liées au pointeur, au clavier et à la barre d’outils partagent un même historique d’annulation, qui enregistre à la fois le texte et la mise en forme.

#### Méthodes

```go
func (e *RichTextEditor) ActiveMarks() RichTextMark
```

ActiveMarks renvoie les marques appliquées au nouveau texte saisi.

```go
func (e *RichTextEditor) Attributes() RichTextAttributes
```

Attributes renvoie le style appliqué au nouveau texte à la sélection actuelle.

```go
func (e *RichTextEditor) CanRedo() bool
```

CanRedo indique si une étape de rétablissement est disponible.

```go
func (e *RichTextEditor) CanUndo() bool
```

CanUndo indique si une étape d’annulation est disponible.

```go
func (e *RichTextEditor) Document() RichTextDocument
```

Document renvoie une copie indépendante du document actuel.

```go
func (e *RichTextEditor) Focus() error
```

Focus place le focus clavier sur le document modifiable.

```go
func (e *RichTextEditor) Format(change func(*RichTextAttributes)) bool
```

Format applique une modification de style à la sélection ou au texte saisi par la suite. La fonction de rappel s’exécute pour les caractères sélectionnés. Elle ne doit pas modifier l’éditeur.

```go
func (e *RichTextEditor) FormatParagraphs(change func(*RichTextBlock)) bool
```

FormatParagraphs modifie chaque paragraphe touché par la sélection en une seule étape d’annulation.

```go
func (e *RichTextEditor) Indent(levels int) bool
```

```go
func (e *RichTextEditor) InsertAttachment(attachment RichTextAttachment) bool
```

InsertAttachment insère un objet sélectionnable. ResolveAttachment fournit ses pixels.

```go
func (e *RichTextEditor) PlainText() string
```

PlainText renvoie le texte du document avec des sauts de ligne entre les blocs.

```go
func (e *RichTextEditor) ReadOnly() bool
```

```go
func (e *RichTextEditor) Redo() bool
```

Redo réapplique la prochaine modification annulée.

```go
func (e *RichTextEditor) ReplaceSelection(text string) bool
```

ReplaceSelection insère du texte brut dans le style de saisie actuel en une seule étape d’annulation.

```go
func (e *RichTextEditor) Root() *Widget
```

Root renvoie le widget de zone de défilement de l’éditeur.

```go
func (e *RichTextEditor) SelectedText() string
```

SelectedText renvoie le texte sélectionné dans l’ordre du document.

```go
func (e *RichTextEditor) Selection() (anchor, caret int)
```

Selection renvoie le point d’ancrage et le curseur actif sous forme de décalages en runes. Les sauts de ligne entre les blocs comptent comme un seul décalage.

```go
func (e *RichTextEditor) SetAlignment(a RichTextAlignment) bool
```

```go
func (e *RichTextEditor) SetBlockKind(kind RichTextBlockKind) bool
```

SetBlockKind applique un type de bloc structurel à chaque bloc sélectionné ou, lorsque la sélection est réduite à un curseur, au bloc contenant celui-ci.

```go
func (e *RichTextEditor) SetDocument(document RichTextDocument) error
```

SetDocument remplace le document et réinitialise l’historique d’annulation. La sélection est limitée aux bornes du nouveau texte.

```go
func (e *RichTextEditor) SetHeading(level int) bool
```

```go
func (e *RichTextEditor) SetLink(link string) bool
```

SetLink définit un lien Web ou de messagerie. Les schémas non sûrs sont rejetés, même lorsqu’un hôte fournit OnLink.

```go
func (e *RichTextEditor) SetList(ordered bool) bool
```

SetList convertit les blocs sélectionnés en éléments de liste à puces ou numérotée.

```go
func (e *RichTextEditor) SetParagraph() bool
```

SetParagraph convertit les blocs sélectionnés en paragraphes.

```go
func (e *RichTextEditor) SetReadOnly(readOnly bool)
```

```go
func (e *RichTextEditor) SetSelection(anchor, caret int) error
```

SetSelection définit le point d’ancrage et le curseur sans modifier le contenu.

```go
func (e *RichTextEditor) SetTaskList() bool
```

```go
func (e *RichTextEditor) ToggleBold() bool
```

ToggleBold applique ou retire le gras à la sélection ou, lorsque la sélection est réduite à un curseur, active ou désactive les marques pour le prochain caractère saisi.

```go
func (e *RichTextEditor) ToggleInlineCode() bool
```

ToggleInlineCode applique ou retire le code en ligne.

```go
func (e *RichTextEditor) ToggleItalic() bool
```

ToggleItalic applique ou retire l’italique.

```go
func (e *RichTextEditor) ToggleMark(mark RichTextMark) bool
```

ToggleMark applique une marque à une sélection non vide. Si tous les caractères sélectionnés la portent déjà, la marque est retirée à la place. Une sélection réduite à un curseur ne concerne que le texte saisi par la suite.

```go
func (e *RichTextEditor) ToggleTask(index int) bool
```

```go
func (e *RichTextEditor) Undo() bool
```

Undo restaure le contenu, la mise en forme et la sélection précédents.

Pour consulter cette API dans un terminal, exécutez `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewRichTextEditor` avec l’un des noms ci-dessus.
