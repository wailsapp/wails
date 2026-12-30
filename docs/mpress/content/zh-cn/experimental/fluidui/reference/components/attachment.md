---
title: "附件"
description: "附件是一种文件标签，包含名称、描述和状态，例如已完成的文件、带进度条的上传中任务或错误。可以打开或移除附件。"
slug: "experimental/fluidui/reference/components/attachment"
sourcePath: "experimental/fluidui/reference/components/attachment.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/attachment-dark.webp?theme=dark" alt="三个文件标签：已完成且带有移除按钮的 report.pdf、上传进度为 60% 的 design-assets.zip，以及处于错误状态的 contract.docx" width="828" height="464">
<img src="/assets/fluidui/reference/attachment-light.webp?theme=light" alt="三个文件标签：已完成且带有移除按钮的 report.pdf、上传进度为 60% 的 design-assets.zip，以及处于错误状态的 contract.docx" width="828" height="464">
</figure>

## 示例

以下是绘制上图的代码。它返回一个`Element`，可将其放在窗口树中任何接受该类型的位置。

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

要在终端中阅读此 API，请使用上面的任意名称运行`go doc github.com/wailsapp/wails/v3/pkg/fluidui NewAttachment`。
