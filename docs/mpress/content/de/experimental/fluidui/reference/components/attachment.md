---
title: "Anhang"
description: "Ein Anhang ist ein Datei-Chip mit einem Namen, einer Beschreibung und einem Status, etwa eine fertiggestellte Datei, ein laufender Upload mit Fortschrittsbalken oder ein Fehler. Er kann geöffnet oder entfernt werden."
slug: "experimental/fluidui/reference/components/attachment"
sourcePath: "experimental/fluidui/reference/components/attachment.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/attachment-dark.webp?theme=dark" alt="Drei Datei-Chips: report.pdf ist fertig und hat eine Schaltfläche zum Entfernen, design-assets.zip wird zu 60 Prozent hochgeladen und contract.docx befindet sich in einem Fehlerzustand" width="828" height="464">
<img src="/assets/fluidui/reference/attachment-light.webp?theme=light" alt="Drei Datei-Chips: report.pdf ist fertig und hat eine Schaltfläche zum Entfernen, design-assets.zip wird zu 60 Prozent hochgeladen und contract.docx befindet sich in einem Fehlerzustand" width="828" height="464">
</figure>

## Beispiel

Dies ist der Code, mit dem die obige Abbildung erstellt wurde. Er gibt ein `Element` zurück, das überall verwendet werden kann, wo der Baum eines Fensters ein solches Element akzeptiert.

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

Um diese API in einem Terminal anzuzeigen, führe `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewAttachment` mit einem beliebigen der oben genannten Namen aus.
