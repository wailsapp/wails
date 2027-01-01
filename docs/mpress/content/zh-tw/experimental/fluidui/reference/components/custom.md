---
title: "自訂繪製"
description: "自訂元素會自行繪製：NewCustom 接受一個函式，該函式使用 Renderer 在版面配置分配的空間內繪圖。當沒有元件能繪製所需形狀時，請使用它。它本身沒有尺寸，因此請為它指定尺寸，並從 Renderer 的 Theme 取得色彩，使其能配合淺色與深色模式。Renderer 是公開 API，但日後可能變更。"
slug: "experimental/fluidui/reference/components/custom"
sourcePath: "experimental/fluidui/reference/components/custom.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/custom-dark.webp?theme=dark" alt="三個帶標籤的長條：儲存空間，已使用 72%；記憶體，已使用 35%；電池，剩餘 90%。每個長條都有圓角灰色軌道，並以強調色填滿至對應比例" width="459" height="229">
<img src="/assets/fluidui/reference/custom-light.webp?theme=light" alt="三個帶標籤的長條：儲存空間，已使用 72%；記憶體，已使用 35%；電池，剩餘 90%。每個長條都有圓角灰色軌道，並以強調色填滿至對應比例" width="459" height="229">
</figure>

## 範例

以下是繪製上圖的程式碼。它會傳回一個`Element`，可放在視窗樹中任何接受此項目的位置。

```go
func customExample() fluidui.Element {
	// meter is a bar filled to share, from 0 to 1, painted by hand.
	meter := func(share float64) fluidui.Element {
		return fluidui.NewCustom(func(r *fluidui.Renderer, b fluidui.Rect) {
			r.Fill(b, 4, r.Theme.Muted)
			r.Fill(fluidui.Rect{X: b.X, Y: b.Y, W: b.W * share, H: b.H}, 4, r.Theme.Primary)
		}).Height(fluidui.Px(8))
	}
	row := func(label string, share float64) fluidui.Element {
		return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 6},
			fluidui.NewText(label, fluidui.TextProps{}), meter(share))
	}
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 16, Width: fluidui.Px(320)},
		row("Storage, 72% used", .72), row("Memory, 35% used", .35), row("Battery, 90% left", .9))
}
```

## API

### NewCustom

```go
func NewCustom(paint func(*Renderer, Rect)) Element
```

NewCustom 會在一般的版面配置、裁切與不透明度系統中保留自訂繪製回呼。Renderer 方法會使用所選的渲染後端。

### Renderer

```go
type Renderer struct {
	Theme Theme
	Font  string
	// contains filtered or unexported fields
}
```

### Rect

```go
type Rect struct{ X, Y, W, H float64 }
```

若要在終端機中閱讀此 API，請執行`go doc github.com/wailsapp/wails/v3/pkg/fluidui NewCustom`，並使用上方任一名稱。
