---
title: "ピクセルグリッド"
description: "ピクセルグリッドは、色付きセルで構成されるズーム可能なグリッドで、ピクセルアート、スプライトエディター、小規模な値の表に使用できます。どのズーム倍率でもセルは鮮明に保たれ、アプリケーションは編集を許可または拒否できます。"
slug: "experimental/fluidui/reference/components/pixel-grid"
sourcePath: "experimental/fluidui/reference/components/pixel-grid.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/pixel-grid-dark.webp?theme=dark" alt="赤いセルでハート形を描いたセルグリッド。その下の行には、ポインターが置かれている行と列が表示されている" width="828" height="415">
<img src="/assets/fluidui/reference/pixel-grid-light.webp?theme=light" alt="赤いセルでハート形を描いたセルグリッド。その下の行には、ポインターが置かれている行と列が表示されている" width="828" height="415">
</figure>

## 例

上の図を描画したコードです。`Element`を返すため、ウィンドウのツリーがこれを受け取る任意の場所に配置できます。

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

NewPixelGridは、描画可能なセルのグリッドです。RowsとColsは正の値でなければなりません。Options.IDはidに置き換えられます。Intoを使用すると、その\*PixelGridにアクセスできます。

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

PixelGridOptionsは、ズーム可能な2次元セルグリッドを設定します。

グリッドの内容がウィジェットを超える場合は左上を起点に描画され、収まる場合は中央に配置されます。セルの位置とサイズはレンダラーのデバイスピクセルグリッドにスナップされるため、小数ピクセルによる継ぎ目が蓄積することなく、どのズームレベルやディスプレイ密度でも境界が鮮明に保たれます。Cellsは行優先で、Rows\*Colsより短くてもかまいません。残りのセルは空になります。

### PixelGridCell

```go
type PixelGridCell struct {
	Color color.NRGBA
	Text  string
}
```

PixelGridCellは、PixelGrid内のアドレス指定可能な1つのセルです。Colorはセルの塗りつぶし色です。アルファ値がゼロの場合、グリッドの背景が表示されます。Textは中央揃えで描画され、検査時にも報告されるため、同じグリッドにピクセルアートと小規模なデータ値の両方を表示できます。

### PixelGridPoint

```go
type PixelGridPoint struct{ Row, Col int }
```

PixelGridPointは、ゼロ基準の行インデックスと列インデックスでセルを指定します。

### PixelGridSelection

```go
type PixelGridSelection struct {
	Cursor PixelGridPoint
	Region PixelGridRegion
}
```

PixelGridSelectionは、コールバックに報告されるカーソルと選択範囲です。カーソルは常に選択領域内にあります。

### UI.AddPixelGrid

```go
func (ui *UI) AddPixelGrid(o PixelGridOptions) (*PixelGrid, error)
```

AddPixelGridは、ピクセルセルのグリッドをUIに追加します。PixelGridOptions.RowsとColsは正の値でなければなりません。オプションが無効な場合、UIは変更されません。

### PixelGrid

```go
type PixelGrid struct {
	// contains filtered or unexported fields
}
```

PixelGridは、アプリケーションが制御する保持型のセルグリッドです。セルバッファーと選択範囲を所有し、テーマに従って描画し、編集をOnEdit経由で処理することで、どの変更を適用するかをアプリケーションが決定できるようにします。すべてのメソッドは、アプリケーションの更新用goroutineで呼び出す必要があります。

キーボード操作：矢印キーでカーソルを移動し、Shift+矢印キーで選択範囲を拡張します。Home/Endで行の端に移動し、Ctrl/Cmd+Home/Endでグリッドの隅に移動します。Page Up/Downでビューポート単位に移動し、Escapeで選択範囲をカーソル位置に縮小します。Enterでアクティブ化し、Spaceで現在のインクを使って選択範囲を塗り、Delete/Backspaceで選択範囲を消去し、Ctrl/Cmd+Aですべてを選択します。テンキーの+/−でズームし、テンキーの0でズームを1にリセットします。入力したテキストはPixelGridText編集として渡されます。

#### メソッド

```go
func (g *PixelGrid) Cell(row, col int) (PixelGridCell, bool)
```

Cellは、1つのセルのコピーを返します。

```go
func (g *PixelGrid) CellAt(x, y float64) (PixelGridPoint, PixelGridCell, bool)
```

CellAtは、ウィンドウ上の点から、その位置にあるセルとセル値を特定します。

```go
func (g *PixelGrid) CellBounds(p PixelGridPoint) Rect
```

CellBoundsは、セルのウィンドウ座標上の矩形を返します。グリッド外の点に対しては、ゼロ値の矩形を返します。

```go
func (g *PixelGrid) Cells() []PixelGridCell
```

Cellsは、行優先セルバッファーのコピーを返します。

```go
func (g *PixelGrid) Cols() int
```

```go
func (g *PixelGrid) Cursor() PixelGridPoint
```

Cursorは、現在のカーソルセルを返します。

```go
func (g *PixelGrid) Ink() color.NRGBA
```

Inkは、設定された描画色を返します。アルファ値がゼロの場合は、テーマのプライマリカラーを意味します。

```go
func (g *PixelGrid) PointAt(x, y float64) (PixelGridPoint, bool)
```

PointAtは、ウィンドウ上の点からセルを特定します。中央に配置されたグリッドの周囲の余白内、またはウィジェット外にある点は、セルを特定しません。

```go
func (g *PixelGrid) Root() *Widget
```

Rootは、グリッドの保持型ウィジェットを返します。

```go
func (g *PixelGrid) Rows() int
```

RowsとColsは、グリッドの各次元のサイズを返します。

```go
func (g *PixelGrid) SelectAll()
```

SelectAllは、すべてのセルを選択します。OnSelectは呼び出しません。

```go
func (g *PixelGrid) Selection() PixelGridRegion
```

Selectionは、両端を含む現在の選択領域を返します。

```go
func (g *PixelGrid) SetCell(row, col int, cell PixelGridCell) error
```

SetCellは、1つのセルを置き換えます。OnEditは呼び出しません。

```go
func (g *PixelGrid) SetCells(cells []PixelGridCell) error
```

SetCellsは、行優先バッファーを置き換えます。短いスライスを指定すると残りのセルが消去され、セル数がRows\*Colsを超えるとエラーになります。OnEditは呼び出しません。

```go
func (g *PixelGrid) SetCursor(p PixelGridPoint) error
```

SetCursorは、カーソルを移動し、選択範囲をカーソル位置に縮小します。OnSelectは呼び出しません。

```go
func (g *PixelGrid) SetInk(c color.NRGBA)
```

SetInkは、Spaceおよびアプリケーションによる描画編集で使用する色を変更します。アルファ値がゼロの場合は、テーマのプライマリカラーが選択されます。

```go
func (g *PixelGrid) SetSelection(region PixelGridRegion) error
```

SetSelectionは、両端を含む領域を適用し、その右下のセルにカーソルを置きます。OnSelectは呼び出しません。

```go
func (g *PixelGrid) SetZoom(zoom float64) error
```

SetZoomは、ズーム倍率を変更します。MinZoom/MaxZoomの範囲外ではエラーを返し、受け入れた変更をOnZoom経由で報告します。

```go
func (g *PixelGrid) Zoom() float64
```

Zoomは、要求されたズーム倍率を返します。ピッチはレンダラーのデバイスピクセルグリッドにスナップされるため、描画されるセルサイズとの差が1ピクセル未満になることがあります。

```go
func (g *PixelGrid) ZoomBy(factor float64) error
```

ZoomByは、現在のズーム倍率にfactorを乗じ、設定された範囲内に収めたうえで、受け入れられた値をOnZoom経由で報告します。

ターミナルでこのAPIを読むには、上記のいずれかの名前を指定して`go doc github.com/wailsapp/wails/v3/pkg/fluidui NewPixelGrid`を実行します。
