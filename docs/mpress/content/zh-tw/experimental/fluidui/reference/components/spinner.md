---
title: "旋轉載入指示器"
description: "旋轉載入指示器是一段旋轉的弧線，用於在無法確定完成進度時表示作業正在進行。若進度已知，請使用進度列。"
slug: "experimental/fluidui/reference/components/spinner"
sourcePath: "experimental/fluidui/reference/components/spinner.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/spinner-dark.webp?theme=dark" alt="「正在同步您的程式庫」文字旁的小型旋轉載入指示器" width="289" height="84">
<img src="/assets/fluidui/reference/spinner-light.webp?theme=light" alt="「正在同步您的程式庫」文字旁的小型旋轉載入指示器" width="289" height="84">
</figure>

## 範例

以下程式碼繪製了上圖。它會傳回`Element`，您可以將其放在視窗樹中任何接受此項目的位置。

```go
func spinnerExample() fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Gap: 12, AlignItems: fluidui.AlignCenter},
		fluidui.NewSpinner().WithWidth(fluidui.Px(24)).WithHeight(fluidui.Px(24)),
		fluidui.NewText("Syncing your library…", fluidui.TextProps{}))
}
```

## API

### NewSpinner

```go
func NewSpinner() Element
```

若要在終端機中閱讀此 API，請使用上方任一名稱執行`go doc github.com/wailsapp/wails/v3/pkg/fluidui NewSpinner`。
