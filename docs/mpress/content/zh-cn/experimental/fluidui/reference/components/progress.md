---
title: "进度条"
description: "进度条以从0到1的比例显示任务的完成进度。随着工作推进更改其 Widget.Value，或将其绑定到一个数值。"
slug: "experimental/fluidui/reference/components/progress"
sourcePath: "experimental/fluidui/reference/components/progress.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/progress-dark.webp?theme=dark" alt="两个带说明文字的进度条：正在上传照片，进度为60%，进度条部分填充；备份已完成，进度条已填满" width="560" height="184">
<img src="/assets/fluidui/reference/progress-light.webp?theme=light" alt="两个带说明文字的进度条：正在上传照片，进度为60%，进度条部分填充；备份已完成，进度条已填满" width="560" height="184">
</figure>

## 示例

以下是绘制上图的代码。它返回一个`Element`，你可以将其放在窗口树中任何接受该类型的位置。

```go
func progressExample() fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 16, Width: fluidui.Px(360)},
		fluidui.NewText("Uploading photos, 60%", fluidui.TextProps{}),
		fluidui.NewProgress(0.6),
		fluidui.NewText("Backup complete", fluidui.TextProps{}),
		fluidui.NewProgress(1))
}
```

## API

### NewProgress

```go
func NewProgress(value float64) Element
```

NewProgress 以从0（未完成）到1（已完成）的值显示任务进度。随着工作推进更改 Widget.Value，或使用 BindNumber 进行绑定。

要在终端中阅读此 API，请使用上面的任意名称运行`go doc github.com/wailsapp/wails/v3/pkg/fluidui NewProgress`。
