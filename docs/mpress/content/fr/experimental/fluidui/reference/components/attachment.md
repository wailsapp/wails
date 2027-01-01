---
title: "Pièce jointe"
description: "Une pièce jointe est une pastille de fichier comprenant un nom, une description et un état, par exemple un fichier terminé, un téléversement en cours avec une barre de progression ou une erreur. Elle peut être ouverte ou supprimée."
slug: "experimental/fluidui/reference/components/attachment"
sourcePath: "experimental/fluidui/reference/components/attachment.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/attachment-dark.webp?theme=dark" alt="Trois pastilles de fichier : report.pdf terminé avec un bouton de suppression, design-assets.zip en cours de téléversement à 60 %, et contract.docx dans un état d’erreur" width="828" height="464">
<img src="/assets/fluidui/reference/attachment-light.webp?theme=light" alt="Trois pastilles de fichier : report.pdf terminé avec un bouton de suppression, design-assets.zip en cours de téléversement à 60 %, et contract.docx dans un état d’erreur" width="828" height="464">
</figure>

## Exemple

Voici le code qui a généré l’image ci-dessus. Il renvoie un `Element`, que vous pouvez placer partout où l’arborescence d’une fenêtre accepte ce type d’élément.

```go
func attachmentExample() fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 8},
		fluidui.NewAttachment("report.pdf", fluidui.AttachmentProps{Description: "PDF, 2.4 MB", Status: fluidui.AttachmentDone, OnRemove: func() {}}),
		fluidui.NewAttachment("design-assets.zip", fluidui.AttachmentProps{Description: "ZIP, 18 MB", Status: fluidui.AttachmentUploading, Progress: .6}).ID("assets"),
		fluidui.NewAttachment("contract.docx", fluidui.AttachmentProps{Description: "DOCX, 96 kB", Status: fluidui.AttachmentError}))
}
```

## API

### NewAttachment

```go
func NewAttachment(name string, props AttachmentProps) Element
```

### AttachmentProps

```go
type AttachmentProps struct {
	Description      string
	Image            *Bitmap
	Status           AttachmentStatus
	Progress         float64
	Vertical         bool
	OnOpen, OnRemove func()
}
```

### AttachmentStatus

```go
type AttachmentStatus string
```

```go
const (
	AttachmentReady      AttachmentStatus = "idle"
	AttachmentUploading  AttachmentStatus = "uploading"
	AttachmentProcessing AttachmentStatus = "processing"
	AttachmentError      AttachmentStatus = "error"
	AttachmentDone       AttachmentStatus = "done"
)
```

Pour consulter cette API dans un terminal, exécutez `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewAttachment` avec l’un des noms ci-dessus.
