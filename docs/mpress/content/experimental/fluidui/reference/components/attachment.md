---
title: "Attachment"
description: "An attachment is a file chip with a name, a description and a status, such as a finished file, an upload in progress with a bar, or an error. It can be opened or removed."
slug: "experimental/fluidui/reference/components/attachment"
sourcePath: "experimental/fluidui/reference/components/attachment.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/attachment-dark.webp?theme=dark" alt="Three file chips: report.pdf done with a remove button, design-assets.zip uploading at 60 percent, and contract.docx in an error state" width="828" height="464">
<img src="/assets/fluidui/reference/attachment-light.webp?theme=light" alt="Three file chips: report.pdf done with a remove button, design-assets.zip uploading at 60 percent, and contract.docx in an error state" width="828" height="464">
</figure>

## Example

This is the code that drew the picture above. It returns an `Element`, which you can put
anywhere a window's tree takes one.

```go
func attachmentExample() fluidui.Element {
	return fluidui.NewFlex("attachments", fluidui.FlexStyle{Direction: fluidui.Column, Gap: 8},
		fluidui.NewAttachment("report", "report.pdf", fluidui.AttachmentProps{Description: "PDF, 2.4 MB", Status: fluidui.AttachmentDone, OnRemove: func() {}}),
		fluidui.NewAttachment("assets", "design-assets.zip", fluidui.AttachmentProps{Description: "ZIP, 18 MB", Status: fluidui.AttachmentUploading, Progress: .6}),
		fluidui.NewAttachment("scan", "contract.docx", fluidui.AttachmentProps{Description: "DOCX, 96 kB", Status: fluidui.AttachmentError}))
}
```

## API

### NewAttachment

```go
func NewAttachment(id, name string, props AttachmentProps) Element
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

To read this API in a terminal, run `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewAttachment`, with any name above.
