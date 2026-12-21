---
title: "Вложение"
description: "Вложение — это элемент в виде файла с именем, описанием и состоянием: например, готовый файл, выполняющаяся загрузка с индикатором выполнения или ошибка. Его можно открыть или удалить."
slug: "experimental/fluidui/reference/components/attachment"
sourcePath: "experimental/fluidui/reference/components/attachment.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/attachment-dark.webp?theme=dark" alt="Три элемента в виде файлов: готовый report.pdf с кнопкой удаления, загружаемый design-assets.zip с прогрессом 60 процентов и contract.docx в состоянии ошибки" width="828" height="464">
<img src="/assets/fluidui/reference/attachment-light.webp?theme=light" alt="Три элемента в виде файлов: готовый report.pdf с кнопкой удаления, загружаемый design-assets.zip с прогрессом 60 процентов и contract.docx в состоянии ошибки" width="828" height="464">
</figure>

## Пример

Это код, который создал изображение выше. Он возвращает `Element`, который можно поместить в любое место, где дерево окна принимает такой элемент.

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

Чтобы прочитать документацию по этому API в терминале, выполните `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewAttachment`, указав любое из приведённых выше имён.
