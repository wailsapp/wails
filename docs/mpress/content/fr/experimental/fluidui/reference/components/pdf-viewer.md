---
title: "Visionneuse PDF"
description: "Une visionneuse PDF affiche les pages d’un document PDF avec des commandes de navigation et de zoom. Elle ouvre des données binaires déjà en mémoire ou un fichier sur disque, avec ou sans mot de passe."
slug: "experimental/fluidui/reference/components/pdf-viewer"
sourcePath: "experimental/fluidui/reference/components/pdf-viewer.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/pdf-viewer-dark.webp?theme=dark" alt="Une visionneuse PDF avec une barre d’outils comprenant des flèches de navigation entre les pages, un champ de page et des boutons de zoom, une colonne de miniatures de pages à gauche et, à côté, la couverture de la brochure This is Wales, représentant une ville portuaire aux maisons colorées sous le clocher d’une église" width="796" height="606">
<img src="/assets/fluidui/reference/pdf-viewer-light.webp?theme=light" alt="Une visionneuse PDF avec une barre d’outils comprenant des flèches de navigation entre les pages, un champ de page et des boutons de zoom, une colonne de miniatures de pages à gauche et, à côté, la couverture de la brochure This is Wales, représentant une ville portuaire aux maisons colorées sous le clocher d’une église" width="796" height="606">
</figure>

## Exemple

Voici le code qui a produit l’image ci-dessus. Il renvoie un `Element`, que vous pouvez placer partout où l’arbre d’une fenêtre accepte ce type d’élément.

```go
// samplePDF is the document the PDF viewer example opens: Visit Wales's This is Wales. Here the
// gallery embeds the one copy of the file; in your own program, embed yours with
// //go:embed sample.pdf over a []byte variable.
var samplePDF = components.SamplePDF()

func pdfViewerExample() fluidui.Element {
	// samplePDF holds the file's bytes, from go:embed or os.ReadFile. To open a
	// file by path use NewPDFViewerFromFile, and for a protected one the
	// WithPassword variants.
	viewer, err := fluidui.NewPDFViewerFromBytes("manual", samplePDF, fluidui.PDFViewerProps{
		Label:    "Sample document",
		FitWidth: true,
	})
	if err != nil {
		return fluidui.NewText("Cannot open the document: "+err.Error(), fluidui.TextProps{})
	}
	return viewer.Element.WithHeight(fluidui.Px(420))
}
```

## API

### NewPDFViewerFromBytes

```go
func NewPDFViewerFromBytes(id string, data []byte, props PDFViewerProps) (*PDFViewer, error)
```

NewPDFViewerFromBytes est l’équivalent en mémoire de NewPDFViewerFromFile.

### NewPDFViewerFromBytesWithPassword

```go
func NewPDFViewerFromBytesWithPassword(id string, data []byte, password string, props PDFViewerProps) (*PDFViewer, error)
```

NewPDFViewerFromBytesWithPassword est l’équivalent chiffré en mémoire de NewPDFViewerFromFileWithPassword.

### NewPDFViewerFromFile

```go
func NewPDFViewerFromFile(id, path string, props PDFViewerProps) (*PDFViewer, error)
```

NewPDFViewer crée la visionneuse, mais ne l’ajoute pas à une interface utilisateur. Ajoutez Element une seule fois avec UI.AddTree et appelez Layout avant toute interaction. Un fournisseur nil constitue un état vide valide : il affiche un message de configuration au lieu de provoquer une panique. NewPDFViewerFromFile ouvre un véritable fichier PDF à l’aide du lecteur natif inclus dans le dépôt et renvoie une visionneuse qui s’appuie sur celui-ci. Le document n’est analysé qu’une seule fois ; la rastérisation des pages reste asynchrone grâce au worker de la visionneuse. Après l’ouverture, la visionneuse n’est pas propriétaire du fichier.

### NewPDFViewerFromFileWithPassword

```go
func NewPDFViewerFromFileWithPassword(id, path, password string, props PDFViewerProps) (*PDFViewer, error)
```

NewPDFViewerFromFileWithPassword correspond à NewPDFViewerFromFile avec un mot de passe pour les documents protégés par Standard Security Handler. Les erreurs de mot de passe sont renvoyées sous la forme pdf.ErrPasswordRequired (pour Open) ou pdf.ErrInvalidPassword.

### NewPDFViewer

```go
func NewPDFViewer(id string, props PDFViewerProps) *PDFViewer
```

### PDFViewerProps

```go
type PDFViewerProps struct {
	Provider     PDFPageProvider
	Page         int
	Zoom         float64
	Label        string
	FitWidth     bool
	OnPageChange func(page int)
	OnError      func(error)
}
```

PDFViewerProps configure une visionneuse de pages reposant sur un fournisseur. Page est l’index initial de la page, à partir de zéro. Zoom est un multiplicateur dans lequel 1 correspond à 72 DPI ; une valeur nulle utilise 1 par défaut. FitWidth démarre en mode d’ajustement à la largeur dès que la mise en page fournit une zone d’affichage. Les fonctions de rappel reçoivent des index de page à partir de zéro et ne sont jamais exécutées par les méthodes de définition programmatiques.

### PDFPageProvider

```go
type PDFPageProvider interface {
	PageCount() int
	PageSize(page int) (width, height float64, err error)
	RenderPage(page int, dpi float64) (image.Image, error)
}
```

PDFPageProvider fournit la géométrie des pages et leur contenu rastérisé. RenderPage peut être lent ; la visionneuse l’appelle depuis une goroutine de travail et publie le résultat par l’intermédiaire de Poll. Les implémentations doivent prendre en charge de manière sûre le petit nombre d’appels de rendu simultanés de la visionneuse et ne doivent pas modifier l’état de l’interface utilisateur.

Il s’agit délibérément d’une abstraction native de fournisseur de pages. Le moteur de rendu ASMR/HTML peut afficher l’interface HTML, mais pas le contenu des pages PDF ; la visionneuse ne lui transmet donc pas les pages. Un hôte qui souhaite proposer un aperçu HTML peut intégrer cette visionneuse à côté d’une surface ASMR, mais le bitmap de la page et la couche de texte restent ici.

### PDFViewer

```go
type PDFViewer struct {
	Element Element
	// contains filtered or unexported fields
}
```

PDFViewer est une visionneuse de documents multipages dotée d’une barre d’outils, d’un volet de pages et d’une surface de pages défilante. Les pages rendues sont mises en cache sous forme de Bitmaps et dessinées avec Renderer.DrawBitmap. Utilisez Poll, ou une boucle de mise à jour de l’hôte qui l’appelle, pour transmettre les rendus terminés ; la goroutine de l’interface utilisateur n’est jamais bloquée par le fournisseur.

Pour consulter cette API dans un terminal, exécutez `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewPDFViewerFromBytes` avec l’un des noms ci-dessus.
