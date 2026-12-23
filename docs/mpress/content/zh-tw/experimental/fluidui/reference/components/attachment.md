---
title: "附件"
description: "附件是顯示檔名、說明與狀態的檔案標籤，例如已完成的檔案、以進度列顯示的上傳中檔案，或發生錯誤的檔案。附件可開啟或移除。"
slug: "experimental/fluidui/reference/components/attachment"
sourcePath: "experimental/fluidui/reference/components/attachment.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/attachment-dark.webp?theme=dark" alt="三個檔案標籤：已完成並附有移除按鈕的 report.pdf、上傳進度為 60% 的 design-assets.zip，以及處於錯誤狀態的 contract.docx" width="828" height="464">
<img src="/assets/fluidui/reference/attachment-light.webp?theme=light" alt="三個檔案標籤：已完成並附有移除按鈕的 report.pdf、上傳進度為 60% 的 design-assets.zip，以及處於錯誤狀態的 contract.docx" width="828" height="464">
</figure>

## 範例

以下是繪製上圖的程式碼。它會傳回 `Element`，您可以將其放在視窗樹中任何接受此型別的位置。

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

若要在終端機中閱讀此 API，請使用上述任一名稱執行 `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewAttachment`。
