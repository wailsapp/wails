---
title: "進度"
description: "進度列以 0 到 1 之間的比例顯示工作完成的程度。隨著工作進行變更其 Widget.Value，或將其繫結至數字。"
slug: "experimental/fluidui/reference/components/progress"
sourcePath: "experimental/fluidui/reference/components/progress.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/progress-dark.webp?theme=dark" alt="兩個附有說明文字的進度列：正在上傳照片，進度為 60%，已填滿一部分；備份完成，已填滿至末端" width="560" height="184">
<img src="/assets/fluidui/reference/progress-light.webp?theme=light" alt="兩個附有說明文字的進度列：正在上傳照片，進度為 60%，已填滿一部分；備份完成，已填滿至末端" width="560" height="184">
</figure>

## 範例

這是繪製上圖的程式碼。它會傳回 `Element`，您可以將其放在視窗樹中任何接受此型別的位置。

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

NewProgress 以 0（尚未開始）到 1（完成）之間的值顯示工作的完成程度。隨著工作進行變更 Widget.Value，或使用 BindNumber 將其繫結。

若要在終端機中閱讀此 API，請執行 `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewProgress`，並使用上方任一名稱。
