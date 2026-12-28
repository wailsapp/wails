---
title: "像素网格"
description: "像素网格是一种可缩放的彩色单元格网格，适用于像素画、精灵编辑器和小型数值表。单元格在任何缩放级别下都保持清晰，应用可以允许或拒绝编辑。"
slug: "experimental/fluidui/reference/components/pixel-grid"
sourcePath: "experimental/fluidui/reference/components/pixel-grid.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/pixel-grid-dark.webp?theme=dark" alt="一个由单元格组成的网格，其中红色单元格构成心形，下方一行文字说明指针所在的行和列" width="828" height="415">
<img src="/assets/fluidui/reference/pixel-grid-light.webp?theme=light" alt="一个由单元格组成的网格，其中红色单元格构成心形，下方一行文字说明指针所在的行和列" width="828" height="415">
</figure>

## 示例

以下代码绘制了上图。它返回一个`Element`，可以放在窗口树中任何接受该类型的位置。

```go
func pixelGridExample() fluidui.Element {
	status := fluidui.NewText("Hover or choose a cell", fluidui.TextProps{})
	// A heart, one character a cell.
	art := []string{
		"..##..##..",
		".########.",
		".########.",
		".########.",
		"..######..",
		"...####...",
		"....##....",
	}
	cells := make([]fluidui.PixelGridCell, 0, len(art)*len(art[0]))
	for _, row := range art {
		for _, c := range row {
			cell := fluidui.PixelGridCell{}
			if c == '#' {
				cell.Color = fluidui.RGB(0xe11d48)
			}
			cells = append(cells, cell)
		}
	}
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12},
		fluidui.NewPixelGrid(fluidui.PixelGridOptions{
			Rows: len(art), Cols: len(art[0]),
			CellSize: 28,
			Cells:    cells,
			Label:    "Heart sprite",
			Flex:     &fluidui.FlexStyle{Height: fluidui.Px(230)},
			OnInspect: func(p fluidui.PixelGridPoint, _ fluidui.PixelGridCell, ok bool) {
				if ok {
					status.Widget.Text = fmt.Sprintf("Row %d, column %d", p.Row+1, p.Col+1)
				}
			},
		}),
		status)
}
```

## API

### NewPixelGrid

```go
func NewPixelGrid(o PixelGridOptions) Element
```

NewPixelGrid 是一个单元格可绘制的网格。Rows 和 Cols 必须为正数。Options.ID 会被 id 替换。使用 Into 访问其\*PixelGrid。

### PixelGridOptions

```go
type PixelGridOptions struct {
	ID, Parent string
	Bounds     Rect
	Flex       *FlexStyle

	Rows, Cols int
	// CellSize (16) is the cell pitch in logical pixels at zoom 1.
	CellSize float64
	// Gap is the boundary width in logical pixels (1). Set HideGrid to omit
	// boundaries entirely. Gaps wider than one third of a cell are clamped.
	Gap      float64
	HideGrid bool

	// Zoom defaults to 1 and is constrained to MinZoom (0.5) and MaxZoom (8).
	Zoom               float64
	MinZoom, MaxZoom   float64
	Cells              []PixelGridCell
	Cursor             *PixelGridPoint
	Selection          *PixelGridRegion
	Ink                color.NRGBA
	Label, Description string

	// OnSelect reports a user-driven cursor or selection change. OnActivate
	// reports Enter or a double-click on a cell. OnInspect reports the cell
	// under the pointer; ok is false when the pointer leaves the grid.
	OnSelect   func(PixelGridSelection)
	OnActivate func(PixelGridSelection)
	OnInspect  func(PixelGridPoint, PixelGridCell, bool)
	// OnEdit is called before a text, delete or paint edit is applied. Return
	// the cell to store and true to accept, or false to reject the edit. A nil
	// callback makes the grid read-only.
	OnEdit func(PixelGridEdit) (PixelGridCell, bool)
	// OnZoom reports an accepted zoom change (keyboard, SetZoom or ZoomBy).
	OnZoom func(float64)
}
```

PixelGridOptions 用于配置二维可缩放单元格网格。

当网格内容超出控件时，网格从左上角开始绘制；内容能够容纳时则居中显示。单元格的位置和大小会与渲染器的设备像素网格对齐，因此在任何缩放级别和显示密度下，边界都能保持清晰，不会因小数像素累积而产生接缝。Cells 按行优先排列，其长度可以小于 Rows\*Cols；其余单元格为空。

### PixelGridCell

```go
type PixelGridCell struct {
	Color color.NRGBA
	Text  string
}
```

PixelGridCell 是 PixelGrid 中一个可寻址的单元格。Color 是单元格的填充色；Alpha 为零时会显示网格背景。Text 居中绘制，并且也会报告以供检查，因此同一个网格既可显示像素画，也可显示小型数据值。

### PixelGridPoint

```go
type PixelGridPoint struct{ Row, Col int }
```

PixelGridPoint 使用从零开始的行索引和列索引寻址单元格。

### PixelGridSelection

```go
type PixelGridSelection struct {
	Cursor PixelGridPoint
	Region PixelGridRegion
}
```

PixelGridSelection 是报告给回调的光标和选区。光标始终位于该区域内。

### UI.AddPixelGrid

```go
func (ui *UI) AddPixelGrid(o PixelGridOptions) (*PixelGrid, error)
```

AddPixelGrid 向 UI 添加像素单元格网格。PixelGridOptions.Rows 和 Cols 必须为正数；选项无效时，UI 保持不变。

### PixelGrid

```go
type PixelGrid struct {
	// contains filtered or unexported fields
}
```

PixelGrid 是一个采用保留模式、由应用控制的单元格网格。它拥有单元格缓冲区和选区，使用主题进行绘制，并通过 OnEdit 传递编辑，以便由应用决定哪些更改生效。所有方法都必须在应用的更新 goroutine 上调用。

键盘操作：方向键移动光标，Shift+方向键扩展选区，Home/End 移至行边缘（Ctrl/Cmd+Home/End 移至网格角点），Page Up/Down 按一个视口移动，Escape 折叠选区。Enter 执行激活操作，Space 使用当前画笔颜色绘制选区，Delete/Backspace 清除选区，Ctrl/Cmd+A 全选。数字键盘上的 +/− 用于缩放，数字键盘上的0将缩放重置为1。输入的文本会作为 PixelGridText 编辑传递。

#### 方法

```go
func (g *PixelGrid) Cell(row, col int) (PixelGridCell, bool)
```

Cell 返回一个单元格的副本。

```go
func (g *PixelGrid) CellAt(x, y float64) (PixelGridPoint, PixelGridCell, bool)
```

CellAt 将窗口中的点解析为对应的单元格及其值。

```go
func (g *PixelGrid) CellBounds(p PixelGridPoint) Rect
```

CellBounds 返回单元格在窗口中的矩形区域。对于网格外的点，它返回零值矩形。

```go
func (g *PixelGrid) Cells() []PixelGridCell
```

Cells 返回按行优先排列的单元格缓冲区副本。

```go
func (g *PixelGrid) Cols() int
```

```go
func (g *PixelGrid) Cursor() PixelGridPoint
```

Cursor 返回当前光标所在的单元格。

```go
func (g *PixelGrid) Ink() color.NRGBA
```

Ink 返回配置的绘制颜色。Alpha 为零表示使用主题主色。

```go
func (g *PixelGrid) PointAt(x, y float64) (PixelGridPoint, bool)
```

PointAt 将窗口中的点解析为单元格。位于居中网格周围空白区域内或控件外的点无法标识单元格。

```go
func (g *PixelGrid) Root() *Widget
```

Root 返回网格的保留式控件。

```go
func (g *PixelGrid) Rows() int
```

Rows 和 Cols 返回网格的尺寸。

```go
func (g *PixelGrid) SelectAll()
```

SelectAll 选择所有单元格。它不会调用 OnSelect。

```go
func (g *PixelGrid) Selection() PixelGridRegion
```

Selection 返回当前包含边界的选区。

```go
func (g *PixelGrid) SetCell(row, col int, cell PixelGridCell) error
```

SetCell 替换一个单元格。它不会调用 OnEdit。

```go
func (g *PixelGrid) SetCells(cells []PixelGridCell) error
```

SetCells 替换按行优先排列的缓冲区。切片较短时，会清除其余单元格；单元格数量超过 Rows\*Cols 时会返回错误。它不会调用 OnEdit。

```go
func (g *PixelGrid) SetCursor(p PixelGridPoint) error
```

SetCursor 移动光标并折叠选区。它不会调用 OnSelect。

```go
func (g *PixelGrid) SetInk(c color.NRGBA)
```

SetInk 更改 Space 和应用绘制编辑所使用的颜色。Alpha 为零时选择主题主色。

```go
func (g *PixelGrid) SetSelection(region PixelGridRegion) error
```

SetSelection 应用一个包含边界的区域，并将光标置于其右下角单元格。它不会调用 OnSelect。

```go
func (g *PixelGrid) SetZoom(zoom float64) error
```

SetZoom 更改缩放系数。超出 MinZoom/MaxZoom 范围时，它会返回错误；更改被接受时，会通过 OnZoom 报告。

```go
func (g *PixelGrid) Zoom() float64
```

Zoom 返回请求的缩放系数。间距会与渲染器的设备像素网格对齐，因此实际绘制的单元格大小可能有不到一个像素的差异。

```go
func (g *PixelGrid) ZoomBy(factor float64) error
```

ZoomBy 将当前缩放系数乘以 factor，并将结果限制在配置的范围内，然后通过 OnZoom 报告接受的值。

要在终端中阅读此 API，请使用上面的任意名称运行`go doc github.com/wailsapp/wails/v3/pkg/fluidui NewPixelGrid`。
