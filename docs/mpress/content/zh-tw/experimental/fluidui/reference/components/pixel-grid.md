---
title: "像素網格"
description: "像素網格是由彩色儲存格組成、可縮放的網格，適用於像素畫、精靈編輯器及小型數值表格。無論如何縮放，儲存格都能保持清晰，應用程式也可允許或拒絕編輯。"
slug: "experimental/fluidui/reference/components/pixel-grid"
sourcePath: "experimental/fluidui/reference/components/pixel-grid.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/pixel-grid-dark.webp?theme=dark" alt="一個由儲存格組成的網格，其中紅色儲存格排列成愛心，下方一行文字顯示指標所在的列與欄" width="828" height="415">
<img src="/assets/fluidui/reference/pixel-grid-light.webp?theme=light" alt="一個由儲存格組成的網格，其中紅色儲存格排列成愛心，下方一行文字顯示指標所在的列與欄" width="828" height="415">
</figure>

## 範例

以下是繪製上圖的程式碼。它會傳回一個`Element`，可放在視窗樹中任何接受該項目的位置。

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

NewPixelGrid 是由可繪製儲存格組成的網格。Rows 和 Cols 必須為正數。Options.ID 會由 id 取代。使用 Into 取得其\*PixelGrid。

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

PixelGridOptions 用於設定可縮放的二維儲存格網格。

當內容超出小工具時，網格會從左上角開始繪製；若內容容納得下，則會置中。儲存格的位置與大小會對齊算繪器的裝置像素網格，因此在任何縮放層級及顯示密度下，邊界都能保持清晰，而不會累積小數像素造成的接縫。Cells 採列優先排列，其長度可以小於 Rows\*Cols；其餘儲存格為空。

### PixelGridCell

```go
type PixelGridCell struct {
	Color color.NRGBA
	Text  string
}
```

PixelGridCell 是 PixelGrid 中一個可定址的儲存格。Color 是儲存格的填滿色彩；Alpha 為零時會讓網格背景顯示出來。Text 會置中繪製，也會在檢查時回報，因此同一網格可同時呈現像素畫與小型資料值。

### PixelGridPoint

```go
type PixelGridPoint struct{ Row, Col int }
```

PixelGridPoint 使用以零為起始值的列索引與欄索引來定址儲存格。

### PixelGridSelection

```go
type PixelGridSelection struct {
	Cursor PixelGridPoint
	Region PixelGridRegion
}
```

PixelGridSelection 是回報給回呼函式的游標與選取範圍。游標一律位於該範圍內。

### UI.AddPixelGrid

```go
func (ui *UI) AddPixelGrid(o PixelGridOptions) (*PixelGrid, error)
```

AddPixelGrid 會將像素儲存格網格新增至 UI。PixelGridOptions.Rows 和 Cols 必須為正數；選項無效時，UI 不會變更。

### PixelGrid

```go
type PixelGrid struct {
	// contains filtered or unexported fields
}
```

PixelGrid 是由應用程式控制、採保留模式的儲存格網格。它擁有儲存格緩衝區與選取範圍、使用佈景主題繪製，並透過 OnEdit 傳遞編輯，讓應用程式決定哪些變更會生效。所有方法都必須在應用程式的更新 goroutine 上呼叫。

鍵盤操作：方向鍵移動游標；Shift+方向鍵延伸選取範圍；Home/End 移至列的邊緣（Ctrl/Cmd+Home/End 移至網格角落）；Page Up/Down 以一個檢視區為單位移動；Escape 則將選取範圍摺疊至單一儲存格。Enter 會啟用，Space 會使用目前的繪製色彩塗滿選取範圍，Delete/Backspace 會將其清除，而 Ctrl/Cmd+A 會全選。數字鍵盤的 +/− 可縮放，數字鍵盤的0會將縮放重設為1。輸入的文字會以 PixelGridText 編輯的形式傳遞。

#### 方法

```go
func (g *PixelGrid) Cell(row, col int) (PixelGridCell, bool)
```

Cell 傳回一個儲存格的副本。

```go
func (g *PixelGrid) CellAt(x, y float64) (PixelGridPoint, PixelGridCell, bool)
```

CellAt 會將視窗中的點解析為其所在的儲存格及儲存格值。

```go
func (g *PixelGrid) CellBounds(p PixelGridPoint) Rect
```

CellBounds 傳回儲存格在視窗中的矩形。若點位於網格外，則傳回零值矩形。

```go
func (g *PixelGrid) Cells() []PixelGridCell
```

Cells 傳回列優先儲存格緩衝區的副本。

```go
func (g *PixelGrid) Cols() int
```

```go
func (g *PixelGrid) Cursor() PixelGridPoint
```

Cursor 傳回目前游標所在的儲存格。

```go
func (g *PixelGrid) Ink() color.NRGBA
```

Ink 傳回已設定的繪製色彩。Alpha 為零表示使用佈景主題的主要色彩。

```go
func (g *PixelGrid) PointAt(x, y float64) (PixelGridPoint, bool)
```

PointAt 會將視窗中的點解析為儲存格。位於置中網格周圍邊距內或小工具外的點，無法識別出儲存格。

```go
func (g *PixelGrid) Root() *Widget
```

Root 傳回網格的保留模式小工具。

```go
func (g *PixelGrid) Rows() int
```

Rows 和 Cols 傳回網格的維度。

```go
func (g *PixelGrid) SelectAll()
```

SelectAll 會選取所有儲存格。它不會呼叫 OnSelect。

```go
func (g *PixelGrid) Selection() PixelGridRegion
```

Selection 傳回目前包含邊界的選取區域。

```go
func (g *PixelGrid) SetCell(row, col int, cell PixelGridCell) error
```

SetCell 會取代一個儲存格。它不會叫用 OnEdit。

```go
func (g *PixelGrid) SetCells(cells []PixelGridCell) error
```

SetCells 會取代列優先緩衝區。較短的切片會清除其餘儲存格；儲存格數量超過 Rows\*Cols 會產生錯誤。它不會叫用 OnEdit。

```go
func (g *PixelGrid) SetCursor(p PixelGridPoint) error
```

SetCursor 會移動游標，並將選取範圍摺疊至單一儲存格。它不會呼叫 OnSelect。

```go
func (g *PixelGrid) SetInk(c color.NRGBA)
```

SetInk 會變更 Space 鍵及應用程式繪製編輯所使用的色彩。Alpha 為零時會選用佈景主題的主要色彩。

```go
func (g *PixelGrid) SetSelection(region PixelGridRegion) error
```

SetSelection 會套用包含邊界的區域，並將游標置於其右下角儲存格。它不會呼叫 OnSelect。

```go
func (g *PixelGrid) SetZoom(zoom float64) error
```

SetZoom 會變更縮放倍率。若超出 MinZoom/MaxZoom 範圍，則傳回錯誤；已接受的變更會透過 OnZoom 回報。

```go
func (g *PixelGrid) Zoom() float64
```

Zoom 傳回要求的縮放倍率。間距會對齊算繪器的裝置像素網格，因此實際繪製的儲存格大小可能相差不到一個像素。

```go
func (g *PixelGrid) ZoomBy(factor float64) error
```

ZoomBy 會將目前的縮放倍率乘以 factor，並限制在已設定的範圍內，再透過 OnZoom 回報已接受的值。

若要在終端機中閱讀此 API，請以以上任一名稱執行`go doc github.com/wailsapp/wails/v3/pkg/fluidui NewPixelGrid`。
