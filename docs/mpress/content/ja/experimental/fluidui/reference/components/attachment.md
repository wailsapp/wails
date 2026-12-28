---
title: "添付ファイル"
description: "添付ファイルは、名前、説明、ステータスを持つファイルチップです。ステータスには、処理が完了したファイル、進捗バー付きでアップロード中のファイル、エラーが発生したファイルなどがあります。添付ファイルは開いたり削除したりできます。"
slug: "experimental/fluidui/reference/components/attachment"
sourcePath: "experimental/fluidui/reference/components/attachment.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/attachment-dark.webp?theme=dark" alt="3つのファイルチップ：削除ボタン付きで完了状態の report.pdf、60 パーセントまでアップロード済みの design-assets.zip、エラー状態の contract.docx" width="828" height="464">
<img src="/assets/fluidui/reference/attachment-light.webp?theme=light" alt="3つのファイルチップ：削除ボタン付きで完了状態の report.pdf、60 パーセントまでアップロード済みの design-assets.zip、エラー状態の contract.docx" width="828" height="464">
</figure>

## 例

上の画像を描画したコードを示します。このコードは `Element` を返します。これは、ウィンドウツリーで同じ型を受け取る任意の場所に配置できます。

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

ターミナルでこの API を参照するには、上記のいずれかの名前を指定して `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewAttachment` を実行します。
