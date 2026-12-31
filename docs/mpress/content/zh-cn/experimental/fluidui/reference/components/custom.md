---
title: "自定义绘制"
description: "自定义元素会自行绘制：NewCustom 接受一个函数，该函数使用 Renderer 在布局分配的空间内进行绘制。可将它用于没有现成组件能够绘制的形状。它本身没有尺寸，因此需要为其指定尺寸；颜色应取自 Renderer 的 Theme，以便适配浅色和深色模式。Renderer 是公开 API，但可能会发生变化。"
slug: "experimental/fluidui/reference/components/custom"
sourcePath: "experimental/fluidui/reference/components/custom.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/custom-dark.webp?theme=dark" alt="三个带标签的条形图：存储空间，已使用 72%；内存，已使用 35%；电池，剩余 90%。每个条形图都有一个圆角灰色轨道，并按相应比例填充强调色" width="459" height="229">
<img src="/assets/fluidui/reference/custom-light.webp?theme=light" alt="三个带标签的条形图：存储空间，已使用 72%；内存，已使用 35%；电池，剩余 90%。每个条形图都有一个圆角灰色轨道，并按相应比例填充强调色" width="459" height="229">
</figure>

## 示例

这是绘制上图的代码。它返回一个`Element`，可将其放在窗口树中任何接受该类型的位置。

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

NewCustom 在常规的布局、裁剪和不透明度系统中保留一个自定义绘制回调。Renderer 方法使用所选的渲染后端。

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

要在终端中查看此 API，请使用上述任意名称运行`go doc github.com/wailsapp/wails/v3/pkg/fluidui NewCustom`。
