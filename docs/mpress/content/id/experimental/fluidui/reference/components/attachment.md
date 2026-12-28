---
title: "Lampiran"
description: "Lampiran adalah chip file dengan nama, deskripsi, dan status, seperti file yang telah selesai, unggahan yang sedang berlangsung dengan bilah progres, atau galat. Lampiran dapat dibuka atau dihapus."
slug: "experimental/fluidui/reference/components/attachment"
sourcePath: "experimental/fluidui/reference/components/attachment.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/attachment-dark.webp?theme=dark" alt="Tiga chip file: report.pdf telah selesai dengan tombol hapus, design-assets.zip sedang diunggah pada 60 persen, dan contract.docx dalam status galat" width="828" height="464">
<img src="/assets/fluidui/reference/attachment-light.webp?theme=light" alt="Tiga chip file: report.pdf telah selesai dengan tombol hapus, design-assets.zip sedang diunggah pada 60 persen, dan contract.docx dalam status galat" width="828" height="464">
</figure>

## Contoh

Berikut adalah kode yang menggambar gambar di atas. Kode ini mengembalikan `Element`, yang dapat Anda tempatkan di mana pun struktur pohon jendela menerima nilai tersebut.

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

Untuk membaca API ini di terminal, jalankan `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewAttachment` dengan salah satu nama di atas.
